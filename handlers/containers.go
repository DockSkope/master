package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

func ListContainersHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		http.Error(w, "Docker client error", http.StatusInternalServerError)
		log.Printf("Docker client error: %v", err)
		return
	}

	// Query Params
	hostIDsFilter := strings.Split(r.URL.Query().Get("host_id"), ",")
	nameFilter := strings.ToLower(r.URL.Query().Get("name"))
	imageFilter := strings.ToLower(r.URL.Query().Get("image"))
	labelFilter := strings.ToLower(r.URL.Query().Get("label"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	sortBy := r.URL.Query().Get("sort_by")   // name, cpu, memory
	order := r.URL.Query().Get("order")      // asc or desc

	var results []ContainerInfo

	// --- Master containers ---
	containers, err := cli.ContainerList(ctx, types.ContainerListOptions{})
	if err != nil {
		http.Error(w, "Failed to list containers", http.StatusInternalServerError)
		log.Printf("List error: %v", err)
		return
	}

	for _, c := range containers {
		name := strings.TrimPrefix(c.Names[0], "/")
		
		// Get real-time stats for the container
		stats, err := cli.ContainerStatsOneShot(ctx, c.ID)
		var cpuPercent, memoryMB float64
		var status string
		
		// Get container status
		containerInfo, err := cli.ContainerInspect(ctx, c.ID)
		if err == nil {
			status = containerInfo.State.Status
		} else {
			status = "unknown"
		}
		
		if err == nil && stats.Body != nil {
			defer stats.Body.Close()
			
			var data types.StatsJSON
			if json.NewDecoder(stats.Body).Decode(&data) == nil {
				// Calculate CPU percentage with better logic
				cpuDelta := float64(data.CPUStats.CPUUsage.TotalUsage - data.PreCPUStats.CPUUsage.TotalUsage)
				systemDelta := float64(data.CPUStats.SystemUsage - data.PreCPUStats.SystemUsage)
				
				if systemDelta > 0 && cpuDelta > 0 {
					// Calculate CPU percentage based on number of CPUs
					numCPUs := len(data.CPUStats.CPUUsage.PercpuUsage)
					if numCPUs == 0 {
						numCPUs = 1
					}
					cpuPercent = (cpuDelta / systemDelta) * float64(numCPUs) * 100
				}
				
				// Clamp CPU percentage to reasonable range
				if cpuPercent < 0 {
					cpuPercent = 0
				} else if cpuPercent > 100 {
					cpuPercent = 100
				}
				
				// Calculate memory usage in MB
				memoryMB = float64(data.MemoryStats.Usage) / 1024 / 1024
			}
		}
		
		info := ContainerInfo{
			ID:         c.ID[:12],
			Name:       name,
			Status:     status,
			Image:      c.Image,
			CPUPercent: cpuPercent,
			MemoryMB:   memoryMB,
			HostID:     "master",
		}
		if matchesFilters(info, hostIDsFilter, nameFilter, imageFilter, labelFilter) {
			results = append(results, info)
		}
	}

	// --- Agent containers ---
	alertsMutex.RLock()
	for hostID, containers := range agentMetrics {
		for _, c := range containers {
			info := ContainerInfo{
				ID:         c.ID,
				Name:       c.Name,
				Image:      c.Image,
				CPUPercent: c.CPUPercent,
				MemoryMB:   c.MemoryMB,
				Logs:       c.Logs,
				HostID:     hostID,
			}
			if matchesFilters(info, hostIDsFilter, nameFilter, imageFilter, labelFilter) {
				results = append(results, info)
			}
		}
	}
	alertsMutex.RUnlock()

	// --- Sorting ---
	sort.Slice(results, func(i, j int) bool {
		switch sortBy {
		case "cpu":
			if order == "desc" {
				return results[i].CPUPercent > results[j].CPUPercent
			}
			return results[i].CPUPercent < results[j].CPUPercent
		case "memory":
			if order == "desc" {
				return results[i].MemoryMB > results[j].MemoryMB
			}
			return results[i].MemoryMB < results[j].MemoryMB
		case "name":
			fallthrough
		default:
			if order == "desc" {
				return results[i].Name > results[j].Name
			}
			return results[i].Name < results[j].Name
		}
	})

	// --- Pagination ---
	if offset > len(results) {
		offset = len(results)
	}
	end := offset + limit
	if limit <= 0 || end > len(results) {
		end = len(results)
	}
	results = results[offset:end]

	// --- Response ---
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func matchesFilters(c ContainerInfo, hostIDs []string, name, image, label string) bool {
	// HostID filter
	if hostIDs[0] != "" && !contains(hostIDs, c.HostID) {
		return false
	}
	// Name filter
	if name != "" && !strings.Contains(strings.ToLower(c.Name), name) {
		return false
	}
	// Image filter
	if image != "" && !strings.Contains(strings.ToLower(c.Image), image) {
		return false
	}
	// Label filtering (placeholder, if you add labels)
	if label != "" && !strings.Contains(strings.ToLower(c.Image), label) {
		return false
	}
	return true
}

func contains(list []string, item string) bool {
	for _, v := range list {
		if strings.TrimSpace(v) == item {
			return true
		}
	}
	return false
}

// ContainerActionsHandler handles container actions (start, stop, restart, pause, unpause)
func ContainerActionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		ContainerID string `json:"container_id"`
		Action      string `json:"action"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if request.ContainerID == "" || request.Action == "" {
		http.Error(w, "Container ID and action are required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		http.Error(w, "Docker client error", http.StatusInternalServerError)
		log.Printf("Docker client error: %v", err)
		return
	}

	var response struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Error   string `json:"error,omitempty"`
	}

	switch request.Action {
	case "start":
		err = cli.ContainerStart(ctx, request.ContainerID, types.ContainerStartOptions{})
		if err == nil {
			response.Success = true
			response.Message = "Container started successfully"
		}
	case "stop":
		err = cli.ContainerStop(ctx, request.ContainerID, container.StopOptions{})
		if err == nil {
			response.Success = true
			response.Message = "Container stopped successfully"
		}
	case "restart":
		err = cli.ContainerRestart(ctx, request.ContainerID, container.StopOptions{})
		if err == nil {
			response.Success = true
			response.Message = "Container restarted successfully"
		}
	case "pause":
		err = cli.ContainerPause(ctx, request.ContainerID)
		if err == nil {
			response.Success = true
			response.Message = "Container paused successfully"
		}
	case "unpause":
		err = cli.ContainerUnpause(ctx, request.ContainerID)
		if err == nil {
			response.Success = true
			response.Message = "Container unpaused successfully"
		}
	case "remove":
		err = cli.ContainerRemove(ctx, request.ContainerID, types.ContainerRemoveOptions{})
		if err == nil {
			response.Success = true
			response.Message = "Container removed successfully"
		}
	default:
		response.Success = false
		response.Error = "Invalid action. Supported actions: start, stop, restart, pause, unpause, remove"
	}

	if err != nil {
		response.Success = false
		response.Error = err.Error()
		log.Printf("Container action error: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

