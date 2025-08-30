package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"io"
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
	containers, err := cli.ContainerList(ctx, container.ListOptions{})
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
		
		// Get container status and details
		containerInfo, err := cli.ContainerInspect(ctx, c.ID)
		var fullImageName string
		if err == nil {
			status = containerInfo.State.Status
			// Get the full image name with tag
			fullImageName = containerInfo.Config.Image
			// If it's just the base name without tag, append latest
			if !strings.Contains(fullImageName, ":") && !strings.Contains(fullImageName, "@") {
				fullImageName = fullImageName + ":latest"
			}
		} else {
			status = "unknown"
			fullImageName = c.Image
			if !strings.Contains(fullImageName, ":") && !strings.Contains(fullImageName, "@") {
				fullImageName = fullImageName + ":latest"
			}
		}
		
		if err == nil && stats.Body != nil {
			defer stats.Body.Close()
			
			var data container.StatsResponse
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

		// Extract port information
		var ports []string
		for _, port := range c.Ports {
			if port.PublicPort > 0 {
				portStr := fmt.Sprintf("%d:%d/%s", port.PublicPort, port.PrivatePort, port.Type)
				ports = append(ports, portStr)
			} else {
				portStr := fmt.Sprintf("%d/%s", port.PrivatePort, port.Type)
				ports = append(ports, portStr)
			}
		}
		log.Printf("DEBUG: Container %s ports: %v", name, ports)

		// Extract timing information
		var startedAt, finishedAt *time.Time
		if err == nil {
			if containerInfo.State.StartedAt != "" {
				if t, err := time.Parse(time.RFC3339Nano, containerInfo.State.StartedAt); err == nil {
					startedAt = &t
					log.Printf("DEBUG: Container %s started at: %v", name, startedAt)
				}
			}
			if containerInfo.State.FinishedAt != "" {
				if t, err := time.Parse(time.RFC3339Nano, containerInfo.State.FinishedAt); err == nil {
					finishedAt = &t
					log.Printf("DEBUG: Container %s finished at: %v", name, finishedAt)
				}
			}
		}
		
		info := ContainerInfo{
			ID:         c.ID[:12],
			Name:       name,
			Status:     status,
			Image:      fullImageName,
			CPUPercent: cpuPercent,
			MemoryMB:   memoryMB,
			HostID:     "master",
			// New fields
			Ports:       ports,
			StartedAt:   startedAt,
			FinishedAt:  finishedAt,
			State:       status,
		}
		log.Printf("DEBUG: Container %s info: %+v", name, info)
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
				// New fields from agent
				Ports:       c.Ports,
				StartedAt:   c.StartedAt,
				FinishedAt:  c.FinishedAt,
				State:       c.State,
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
		err = cli.ContainerStart(ctx, request.ContainerID, container.StartOptions{})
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
		err = cli.ContainerRemove(ctx, request.ContainerID, container.RemoveOptions{})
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

// StopContainerHandler handles stopping a container
func StopContainerHandler(w http.ResponseWriter, r *http.Request, containerID string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		http.Error(w, "Failed to connect to Docker", http.StatusInternalServerError)
		return
	}
	defer cli.Close()

	// Stop the container
	timeout := 10
	err = cli.ContainerStop(ctx, containerID, container.StopOptions{
		Timeout: &timeout,
	})
	if err != nil {
		log.Printf("Error stopping container %s: %v", containerID, err)
		http.Error(w, "Failed to stop container", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Container stopped successfully",
		"id":      containerID,
	})
}

// StartContainerHandler handles starting a container
func StartContainerHandler(w http.ResponseWriter, r *http.Request, containerID string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		http.Error(w, "Failed to connect to Docker", http.StatusInternalServerError)
		return
	}
	defer cli.Close()

	// Start the container
	err = cli.ContainerStart(ctx, containerID, container.StartOptions{})
	if err != nil {
		log.Printf("Error starting container %s: %v", containerID, err)
		http.Error(w, "Failed to start container", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Container started successfully",
		"id":      containerID,
	})
}

// RemoveContainerHandler handles removing a container
func RemoveContainerHandler(w http.ResponseWriter, r *http.Request, containerID string) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		http.Error(w, "Failed to connect to Docker", http.StatusInternalServerError)
		return
	}
	defer cli.Close()

	// Remove the container
	err = cli.ContainerRemove(ctx, containerID, container.RemoveOptions{
		RemoveVolumes: false,
		RemoveLinks:   false,
		Force:         false,
	})
	if err != nil {
		log.Printf("Error removing container %s: %v", containerID, err)
		http.Error(w, "Failed to remove container", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Container removed successfully",
		"id":      containerID,
	})
}

// ExecContainerHandler handles executing commands in a container
func ExecContainerHandler(w http.ResponseWriter, r *http.Request, containerID string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var request struct {
		Command string `json:"command"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.Command == "" {
		http.Error(w, "Command is required", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		http.Error(w, "Failed to connect to Docker", http.StatusInternalServerError)
		return
	}
	defer cli.Close()

	// Create exec configuration
	execConfig := container.ExecOptions{
		Cmd:          []string{"sh", "-c", request.Command},
		AttachStdout: true,
		AttachStderr: true,
		AttachStdin:  false,
		Tty:          false,
	}

	// Create exec instance
	execResp, err := cli.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		log.Printf("Error creating exec instance for container %s: %v", containerID, err)
		http.Error(w, "Failed to create exec instance", http.StatusInternalServerError)
		return
	}

	// Attach to exec instance
	execAttachResp, err := cli.ContainerExecAttach(ctx, execResp.ID, container.ExecStartOptions{})
	if err != nil {
		log.Printf("Error attaching to exec instance: %v", err)
		http.Error(w, "Failed to attach to exec instance", http.StatusInternalServerError)
		return
	}
	defer execAttachResp.Close()

	// Read output
	output, err := io.ReadAll(execAttachResp.Reader)
	if err != nil {
		log.Printf("Error reading exec output: %v", err)
		http.Error(w, "Failed to read exec output", http.StatusInternalServerError)
		return
	}

	// Get exit code
	inspectResp, err := cli.ContainerExecInspect(ctx, execResp.ID)
	exitCode := 0
	if err == nil {
		exitCode = inspectResp.ExitCode
	} else {
		log.Printf("Error inspecting exec instance: %v", err)
		// Don't return error here as we already have output
	}

	// Prepare response
	response := map[string]interface{}{
		"output":   string(output),
		"exitCode": exitCode,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}