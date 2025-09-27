package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"time"

	"dockscope/db"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// SystemMetrics represents system performance data
type SystemMetrics struct {
	Timestamp   time.Time      `json:"timestamp"`
	HostID      string         `json:"host_id"`
	CPU         CPUMetrics     `json:"cpu"`
	Memory      MemoryMetrics  `json:"memory"`
	Disk        DiskMetrics    `json:"disk"`
	Network     NetworkMetrics `json:"network"`
	Containers  int            `json:"containers"`
	System      SystemInfo     `json:"system"`
}

type CPUMetrics struct {
	UsagePercent float64   `json:"usage_percent"`
	CoreCount    int       `json:"core_count"`
	LoadAverage  []float64 `json:"load_average"`
}

type MemoryMetrics struct {
	Total        uint64  `json:"total"`
	Used         uint64  `json:"used"`
	Free         uint64  `json:"free"`
	UsagePercent float64 `json:"usage_percent"`
}

type DiskMetrics struct {
	Total        uint64  `json:"total"`
	Used         uint64  `json:"used"`
	Free         uint64  `json:"free"`
	UsagePercent float64 `json:"usage_percent"`
	ReadBytes    uint64  `json:"read_bytes"`
	WriteBytes   uint64  `json:"write_bytes"`
}

type NetworkMetrics struct {
	BytesSent   uint64 `json:"bytes_sent"`
	BytesRecv   uint64 `json:"bytes_recv"`
	PacketsSent uint64 `json:"packets_sent"`
	PacketsRecv uint64 `json:"packets_recv"`
}

type SystemInfo struct {
	OS       string  `json:"os"`
	Arch     string  `json:"arch"`
	Hostname string  `json:"hostname"`
	Uptime   float64 `json:"uptime"`
}

// AgentInfo represents information about a connected agent
type AgentInfo struct {
	HostID    string    `json:"host_id"`
	Name      string    `json:"name"`
	LastSeen  time.Time `json:"last_seen"`
	Status    string    `json:"status"` // "online", "offline", "error"
	IPAddress string    `json:"ip_address"`
	Version   string    `json:"version"`
}

// MultiAgentResponse represents metrics from multiple agents
type MultiAgentResponse struct {
	Master  *SystemMetrics   `json:"master"`
	Agents  []SystemMetrics  `json:"agents"`
	Summary MultiAgentSummary `json:"summary"`
}

// MultiAgentSummary provides aggregated metrics across all agents
type MultiAgentSummary struct {
	TotalAgents     int     `json:"total_agents"`
	OnlineAgents    int     `json:"online_agents"`
	TotalContainers int     `json:"total_containers"`
	AvgCPUUsage     float64 `json:"avg_cpu_usage"`
	AvgMemoryUsage  float64 `json:"avg_memory_usage"`
	AvgDiskUsage    float64 `json:"avg_disk_usage"`
}

// GetSystemMetricsHandler returns current system metrics for the master
func GetSystemMetricsHandler(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host_id")
	if hostID == "" {
		hostID = "master"
	}

	metrics, err := collectSystemMetrics(hostID)
	if err != nil {
		log.Printf("Error collecting system metrics: %v", err)
		http.Error(w, "Failed to collect system metrics", http.StatusInternalServerError)
		return
	}

	// Save metrics to database
	go func() {
		dbMetrics := convertToDBMetrics(metrics)
		dbService := getDatabaseService()
		log.Printf("DEBUG: dbService is nil: %v", dbService == nil)
		if dbService != nil {
			log.Printf("DEBUG: Attempting to save metrics for host: %s", hostID)
			if err := dbService.SaveSystemMetrics(dbMetrics); err != nil {
				log.Printf("Error saving system metrics to database: %v", err)
			} else {
				log.Printf("System metrics saved to database for host: %s", hostID)
			}
		} else {
			log.Printf("DEBUG: Database service is nil, cannot save metrics")
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

// GetMultiAgentMetricsHandler returns metrics from master and all agents
func GetMultiAgentMetricsHandler(w http.ResponseWriter, r *http.Request) {
	// Get master metrics
	masterMetrics, err := collectSystemMetrics("master")
	if err != nil {
		log.Printf("Error collecting master metrics: %v", err)
		http.Error(w, "Failed to collect master metrics", http.StatusInternalServerError)
		return
	}

	// For now, we'll simulate agent data since we don't have real agents connected
	// In a real implementation, this would query connected agents
	agents := []SystemMetrics{}
	
	// Create a mock agent for demonstration
	mockAgent, err := collectSystemMetrics("agent")
	if err == nil {
		agents = append(agents, *mockAgent)
	}

	// Calculate summary
	summary := MultiAgentSummary{
		TotalAgents:     len(agents) + 1, // +1 for master
		OnlineAgents:    len(agents) + 1,
		TotalContainers: masterMetrics.Containers,
		AvgCPUUsage:     masterMetrics.CPU.UsagePercent,
		AvgMemoryUsage:  masterMetrics.Memory.UsagePercent,
		AvgDiskUsage:    masterMetrics.Disk.UsagePercent,
	}

	// If we have agents, calculate averages
	if len(agents) > 0 {
		totalCPU := masterMetrics.CPU.UsagePercent
		totalMemory := masterMetrics.Memory.UsagePercent
		totalDisk := masterMetrics.Disk.UsagePercent
		totalContainers := masterMetrics.Containers

		for _, agent := range agents {
			totalCPU += agent.CPU.UsagePercent
			totalMemory += agent.Memory.UsagePercent
			totalDisk += agent.Disk.UsagePercent
			totalContainers += agent.Containers
		}

		summary.AvgCPUUsage = totalCPU / float64(len(agents)+1)
		summary.AvgMemoryUsage = totalMemory / float64(len(agents)+1)
		summary.AvgDiskUsage = totalDisk / float64(len(agents)+1)
		summary.TotalContainers = totalContainers
	}

	response := MultiAgentResponse{
		Master:  masterMetrics,
		Agents:  agents,
		Summary: summary,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetSystemAgentsHandler returns information about connected agents
func GetSystemAgentsHandler(w http.ResponseWriter, r *http.Request) {
	// For now, return empty list since we don't have real agent management
	// In a real implementation, this would query the database for connected agents
	agents := []AgentInfo{}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(agents)
}

// PostSystemMetricsHandler receives system metrics from agents
func PostSystemMetricsHandler(w http.ResponseWriter, r *http.Request) {
	var metrics SystemMetrics
	if err := json.NewDecoder(r.Body).Decode(&metrics); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// For now, just log the received metrics
	// In a real implementation, this would save to database
	log.Printf("Received system metrics from %s: CPU=%.2f%%, Memory=%.2f%%, Disk=%.2f%%",
		metrics.HostID, metrics.CPU.UsagePercent, metrics.Memory.UsagePercent, metrics.Disk.UsagePercent)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

// GetSystemMetricsHistoryHandler returns historical system metrics
func GetSystemMetricsHistoryHandler(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host_id")
	if hostID == "" {
		hostID = "master"
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 100 // default limit
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if dbService := getDatabaseService(); dbService != nil {
		dbMetrics, err := dbService.GetSystemMetrics(hostID, limit)
		if err != nil {
			log.Printf("Error retrieving system metrics history: %v", err)
			http.Error(w, "Failed to retrieve metrics history", http.StatusInternalServerError)
			return
		}

		// Convert database metrics to API format
		history := make([]SystemMetrics, len(dbMetrics))
		for i, dbMetric := range dbMetrics {
			history[i] = convertFromDBMetrics(&dbMetric)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(history)
		return
	}

	// Fallback to empty history if no database service
	history := []SystemMetrics{}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

// GetMultiAgentMetricsHistoryHandler returns historical multi-agent metrics
func GetMultiAgentMetricsHistoryHandler(w http.ResponseWriter, r *http.Request) {
	// For now, return empty history since we don't have database storage
	// In a real implementation, this would query the database
	history := []MultiAgentResponse{}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

// collectSystemMetrics gathers current system performance data
func collectSystemMetrics(hostID string) (*SystemMetrics, error) {
	metrics := &SystemMetrics{
		Timestamp: time.Now(),
		HostID:    hostID,
	}

	// Get CPU metrics
	cpuPercent, err := cpu.Percent(time.Second, false)
	if err != nil {
		log.Printf("Error getting CPU metrics: %v", err)
		cpuPercent = []float64{0}
	}

	cpuInfo, err := cpu.Info()
	if err != nil {
		log.Printf("Error getting CPU info: %v", err)
		cpuInfo = []cpu.InfoStat{}
	}

	// Load average is not available in gopsutil v3, so we'll use zeros
	metrics.CPU = CPUMetrics{
		UsagePercent: cpuPercent[0],
		CoreCount:    len(cpuInfo),
		LoadAverage:  []float64{0, 0, 0}, // Placeholder values
	}

	// Get memory metrics
	memInfo, err := mem.VirtualMemory()
	if err != nil {
		log.Printf("Error getting memory metrics: %v", err)
		metrics.Memory = MemoryMetrics{}
	} else {
		metrics.Memory = MemoryMetrics{
			Total:        memInfo.Total,
			Used:         memInfo.Used,
			Free:         memInfo.Free,
			UsagePercent: memInfo.UsedPercent,
		}
	}

	// Get disk metrics
	diskInfo, err := disk.Usage("/")
	if err != nil {
		log.Printf("Error getting disk metrics: %v", err)
		metrics.Disk = DiskMetrics{}
	} else {
		metrics.Disk = DiskMetrics{
			Total:        diskInfo.Total,
			Used:         diskInfo.Used,
			Free:         diskInfo.Free,
			UsagePercent: diskInfo.UsedPercent,
		}
	}

	// Get network metrics
	netStats, err := net.IOCounters(false)
	if err != nil {
		log.Printf("Error getting network metrics: %v", err)
		metrics.Network = NetworkMetrics{}
	} else if len(netStats) > 0 {
		metrics.Network = NetworkMetrics{
			BytesSent:   netStats[0].BytesSent,
			BytesRecv:   netStats[0].BytesRecv,
			PacketsSent: netStats[0].PacketsSent,
			PacketsRecv: netStats[0].PacketsRecv,
		}
	}

	// Get container count
	containerCount, err := getContainerCountWithContext(context.Background())
	if err != nil {
		log.Printf("Error getting container count: %v", err)
		containerCount = 0
	}
	metrics.Containers = containerCount

	// Get system information
	hostInfo, err := host.Info()
	if err != nil {
		log.Printf("Error getting host info: %v", err)
		metrics.System = SystemInfo{
			OS:       runtime.GOOS,
			Arch:     runtime.GOARCH,
			Hostname: "unknown",
			Uptime:   0,
		}
	} else {
		hostname, _ := os.Hostname()
		metrics.System = SystemInfo{
			OS:       hostInfo.Platform + " " + hostInfo.PlatformVersion,
			Arch:     hostInfo.KernelArch,
			Hostname: hostname,
			Uptime:   float64(hostInfo.Uptime),
		}
	}

	return metrics, nil
}

// getContainerCountWithContext returns the number of running containers
func getContainerCountWithContext(ctx context.Context) (int, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return 0, err
	}
	defer cli.Close()

	containers, err := cli.ContainerList(ctx, container.ListOptions{})
	if err != nil {
		return 0, err
	}

	return len(containers), nil
}

// Helper functions for database integration

// getDatabaseService returns the global database service instance
func getDatabaseService() *db.DatabaseService {
	return dbService
}

// convertToDBMetrics converts API SystemMetrics to database SystemMetrics
func convertToDBMetrics(metrics *SystemMetrics) *db.SystemMetrics {
	return &db.SystemMetrics{
		HostID:                metrics.HostID,
		Timestamp:             metrics.Timestamp,
		CPUUsagePercent:       metrics.CPU.UsagePercent,
		CPUCoreCount:          metrics.CPU.CoreCount,
		CPULoadAverage1m:      metrics.CPU.LoadAverage[0],
		CPULoadAverage5m:      metrics.CPU.LoadAverage[1],
		CPULoadAverage15m:     metrics.CPU.LoadAverage[2],
		MemoryTotalBytes:      metrics.Memory.Total,
		MemoryUsedBytes:       metrics.Memory.Used,
		MemoryFreeBytes:       metrics.Memory.Free,
		MemoryUsagePercent:    metrics.Memory.UsagePercent,
		MemoryAvailableBytes:  metrics.Memory.Free, // Using free as available
		DiskTotalBytes:        metrics.Disk.Total,
		DiskUsedBytes:         metrics.Disk.Used,
		DiskFreeBytes:         metrics.Disk.Free,
		DiskUsagePercent:      metrics.Disk.UsagePercent,
		DiskReadBytes:         metrics.Disk.ReadBytes,
		DiskWriteBytes:        metrics.Disk.WriteBytes,
		NetworkBytesSent:      metrics.Network.BytesSent,
		NetworkBytesRecv:      metrics.Network.BytesRecv,
		NetworkPacketsSent:    metrics.Network.PacketsSent,
		NetworkPacketsRecv:    metrics.Network.PacketsRecv,
		UptimeSeconds:         0, // Not available in current metrics
		ProcessCount:          metrics.Containers, // Using container count as process count
	}
}

// convertFromDBMetrics converts database SystemMetrics to API SystemMetrics
func convertFromDBMetrics(dbMetrics *db.SystemMetrics) SystemMetrics {
	return SystemMetrics{
		Timestamp: dbMetrics.Timestamp,
		HostID:    dbMetrics.HostID,
		CPU: CPUMetrics{
			UsagePercent: dbMetrics.CPUUsagePercent,
			CoreCount:    dbMetrics.CPUCoreCount,
			LoadAverage:  []float64{dbMetrics.CPULoadAverage1m, dbMetrics.CPULoadAverage5m, dbMetrics.CPULoadAverage15m},
		},
		Memory: MemoryMetrics{
			Total:        dbMetrics.MemoryTotalBytes,
			Used:         dbMetrics.MemoryUsedBytes,
			Free:         dbMetrics.MemoryFreeBytes,
			UsagePercent: dbMetrics.MemoryUsagePercent,
		},
		Disk: DiskMetrics{
			Total:        dbMetrics.DiskTotalBytes,
			Used:         dbMetrics.DiskUsedBytes,
			Free:         dbMetrics.DiskFreeBytes,
			UsagePercent: dbMetrics.DiskUsagePercent,
			ReadBytes:    dbMetrics.DiskReadBytes,
			WriteBytes:   dbMetrics.DiskWriteBytes,
		},
		Network: NetworkMetrics{
			BytesSent:   dbMetrics.NetworkBytesSent,
			BytesRecv:   dbMetrics.NetworkBytesRecv,
			PacketsSent: dbMetrics.NetworkPacketsSent,
			PacketsRecv: dbMetrics.NetworkPacketsRecv,
		},
		Containers: dbMetrics.ProcessCount,
	}
}