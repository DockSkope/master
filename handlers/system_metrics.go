package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// SystemMetrics represents system performance data
type SystemMetrics struct {
	Timestamp time.Time `json:"timestamp"`
	HostID    string    `json:"host_id"`
	CPU       CPUMetrics    `json:"cpu"`
	Memory    MemoryMetrics `json:"memory"`
	Disk      DiskMetrics   `json:"disk"`
	Network   NetworkMetrics `json:"network"`
}

type CPUMetrics struct {
	UsagePercent float64   `json:"usage_percent"`
	CoreCount    int       `json:"core_count"`
	LoadAverage  []float64 `json:"load_average"`
}

type MemoryMetrics struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsagePercent float64 `json:"usage_percent"`
}

type DiskMetrics struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsagePercent float64 `json:"usage_percent"`
	ReadBytes   uint64  `json:"read_bytes"`
	WriteBytes  uint64  `json:"write_bytes"`
}

type NetworkMetrics struct {
	BytesSent   uint64 `json:"bytes_sent"`
	BytesRecv   uint64 `json:"bytes_recv"`
	PacketsSent uint64 `json:"packets_sent"`
	PacketsRecv uint64 `json:"packets_recv"`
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

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

// GetSystemMetricsHistoryHandler returns historical system metrics
func GetSystemMetricsHistoryHandler(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host_id")
	if hostID == "" {
		hostID = "master"
	}

	duration := r.URL.Query().Get("duration")
	if duration == "" {
		duration = "1h"
	}

	// Parse duration (e.g., "1h", "30m", "24h")
	var timeRange time.Duration
	switch {
	case strings.HasSuffix(duration, "h"):
		hours, _ := strconv.Atoi(strings.TrimSuffix(duration, "h"))
		timeRange = time.Duration(hours) * time.Hour
	case strings.HasSuffix(duration, "m"):
		minutes, _ := strconv.Atoi(strings.TrimSuffix(duration, "m"))
		timeRange = time.Duration(minutes) * time.Minute
	default:
		timeRange = time.Hour
	}

	// For now, return current metrics as history
	// In a real implementation, you'd query InfluxDB for historical data
	metrics, err := collectSystemMetrics(hostID)
	if err != nil {
		log.Printf("Error collecting system metrics: %v", err)
		http.Error(w, "Failed to collect system metrics", http.StatusInternalServerError)
		return
	}

	// Create mock historical data (in real implementation, query InfluxDB)
	history := []SystemMetrics{*metrics}
	
	// Add some mock historical points
	for i := 1; i <= 10; i++ {
		mockMetrics := *metrics
		mockMetrics.Timestamp = metrics.Timestamp.Add(-time.Duration(i*6) * time.Minute)
		mockMetrics.CPU.UsagePercent = metrics.CPU.UsagePercent * (1 + float64(i%3-1)*0.1)
		mockMetrics.Memory.UsagePercent = metrics.Memory.UsagePercent * (1 + float64(i%3-1)*0.05)
		history = append(history, mockMetrics)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"host_id": hostID,
		"duration": duration,
		"metrics": history,
	})
}

// collectSystemMetrics gathers current system performance data
func collectSystemMetrics(hostID string) (*SystemMetrics, error) {
	metrics := &SystemMetrics{
		Timestamp: time.Now(),
		HostID:    hostID,
	}

	// CPU metrics
	cpuPercent, err := cpu.Percent(0, false)
	if err != nil {
		log.Printf("Error getting CPU usage: %v", err)
	} else if len(cpuPercent) > 0 {
		metrics.CPU.UsagePercent = cpuPercent[0]
	}

	cpuCount, err := cpu.Counts(false)
	if err != nil {
		log.Printf("Error getting CPU count: %v", err)
	} else {
		metrics.CPU.CoreCount = cpuCount
	}

	// Memory metrics
	memInfo, err := mem.VirtualMemory()
	if err != nil {
		log.Printf("Error getting memory info: %v", err)
	} else {
		metrics.Memory.Total = memInfo.Total
		metrics.Memory.Used = memInfo.Used
		metrics.Memory.Free = memInfo.Free
		metrics.Memory.UsagePercent = memInfo.UsedPercent
	}

	// Disk metrics
	diskInfo, err := disk.Usage("/")
	if err != nil {
		log.Printf("Error getting disk info: %v", err)
	} else {
		metrics.Disk.Total = diskInfo.Total
		metrics.Disk.Used = diskInfo.Used
		metrics.Disk.Free = diskInfo.Free
		metrics.Disk.UsagePercent = diskInfo.UsedPercent
	}

	// Network metrics
	netStats, err := net.IOCounters(false)
	if err != nil {
		log.Printf("Error getting network stats: %v", err)
	} else if len(netStats) > 0 {
		metrics.Network.BytesSent = netStats[0].BytesSent
		metrics.Network.BytesRecv = netStats[0].BytesRecv
		metrics.Network.PacketsSent = netStats[0].PacketsSent
		metrics.Network.PacketsRecv = netStats[0].PacketsRecv
	}

	return metrics, nil
}

// GetAgentSystemMetricsHandler handles system metrics from agents
func GetAgentSystemMetricsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var agentMetrics SystemMetrics
	if err := json.NewDecoder(r.Body).Decode(&agentMetrics); err != nil {
		log.Printf("Error decoding agent metrics: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Store agent metrics in InfluxDB or database
	// For now, just log them
	log.Printf("Received agent metrics from %s: CPU=%.2f%%, Memory=%.2f%%, Disk=%.2f%%", 
		agentMetrics.HostID, 
		agentMetrics.CPU.UsagePercent, 
		agentMetrics.Memory.UsagePercent, 
		agentMetrics.Disk.UsagePercent)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "received"})
} 