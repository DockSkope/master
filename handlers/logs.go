package handlers

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/gorilla/websocket"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// GetContainerLogsHandler returns recent logs for a container (last 500 lines).
func GetContainerLogsHandler(w http.ResponseWriter, r *http.Request) {
	containerID := r.URL.Query().Get("id")
	if containerID == "" {
		http.Error(w, "Container ID is required", http.StatusBadRequest)
		return
	}

	log.Printf("[DEBUG] Logs request for container: %s", containerID)

	search := r.URL.Query().Get("search")

	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 1000 // Increased from 100 to 1000

	if pageStr != "" {
		fmt.Sscanf(pageStr, "%d", &page)
		if page < 1 {
			page = 1
		}
	}
	if limitStr != "" {
		fmt.Sscanf(limitStr, "%d", &limit)
		if limit < 1 {
			limit = 1000 // Increased default
		}
		if limit > 10000 { // Add maximum limit to prevent abuse
			limit = 10000
		}
	}

	// Use docker logs command directly for better compatibility
	log.Printf("[DEBUG] Using docker logs command for container: %s", containerID)
	cmd := exec.Command("docker", "logs", containerID)
	output, err := cmd.Output()
	if err != nil {
		log.Printf("[ERROR] Docker logs command error: %v", err)
		http.Error(w, "Could not get container logs", http.StatusInternalServerError)
		return
	}

	log.Printf("[DEBUG] Docker logs command output length: %d", len(output))
	log.Printf("[DEBUG] First 100 chars of output: %s", string(output[:min(100, len(output))]))

	// Split logs into lines
	lines := strings.Split(string(output), "\n")
	
	// Filter lines based on search
	var filtered []string
	for _, line := range lines {
		if line == "" {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(line), strings.ToLower(search)) {
			continue
		}
		filtered = append(filtered, line)
	}

	log.Printf("[DEBUG] Total lines: %d, Filtered lines: %d", len(lines), len(filtered))

	// Pagination - but if limit is large enough, return all logs
	start := (page - 1) * limit
	end := start + limit
	if start > len(filtered) {
		start = len(filtered)
	}
	if end > len(filtered) {
		end = len(filtered)
	}

	// If user requests a large number of lines, return all logs
	var paged []string
	if limit >= len(filtered) {
		paged = filtered
	} else {
		paged = filtered[start:end]
	}

	log.Printf("[DEBUG] Returning %d lines", len(paged))

	w.Header().Set("Content-Type", "text/plain")
	for _, line := range paged {
		fmt.Fprintln(w, line)
	}
}


// Upgrader for WebSocket connections
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// WSLogsHandler streams logs to the frontend over WebSocket.
func WSLogsHandler(w http.ResponseWriter, r *http.Request) {
	containerID := r.URL.Query().Get("id")
	filter := r.URL.Query().Get("filter")

	log.Printf("[DEBUG] WebSocket request received for container: %s, filter: %s", containerID, filter)

	if containerID == "" {
		log.Printf("[ERROR] WebSocket: Container ID is required")
		http.Error(w, "Container ID is required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[ERROR] WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	log.Printf("[DEBUG] WebSocket connection established for container: %s", containerID)

	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Printf("[ERROR] WebSocket: Docker client error: %v", err)
		conn.WriteMessage(websocket.TextMessage, []byte("Docker client error"))
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logOptions := container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Timestamps: false,
		Tail:       "1000", // Increased from 100 to 1000 for initial logs
	}

	reader, err := cli.ContainerLogs(ctx, containerID, logOptions)
	if err != nil {
		log.Printf("[ERROR] WebSocket: Log stream error: %v", err)
		conn.WriteMessage(websocket.TextMessage, []byte("Log stream error"))
		return
	}
	defer reader.Close()

	log.Printf("[DEBUG] WebSocket: Starting log stream for container: %s", containerID)

	for {
		// Docker log multiplexed header is 8 bytes
		header := make([]byte, 8)
		_, err := io.ReadFull(reader, header)
		if err != nil {
			log.Printf("[DEBUG] WebSocket: Log stream ended for container: %s", containerID)
			break // done reading
		}

		frameSize := int(header[4])<<24 | int(header[5])<<16 | int(header[6])<<8 | int(header[7])
		if frameSize <= 0 {
			continue
		}

		frame := make([]byte, frameSize)
		_, err = io.ReadFull(reader, frame)
		if err != nil {
			log.Printf("[DEBUG] WebSocket: Error reading frame: %v", err)
			break
		}

		line := string(frame)

		if filter != "" && !strings.Contains(strings.ToLower(line), strings.ToLower(filter)) {
			continue
		}

		if err := conn.WriteMessage(websocket.TextMessage, []byte(line)); err != nil {
			log.Printf("[DEBUG] WebSocket: Error writing message: %v", err)
			break
		}
	}
}

/*
func SearchLogsHandler(w http.ResponseWriter, r *http.Request) {
	containerID := r.URL.Query().Get("id")
	since := r.URL.Query().Get("since")
	until := r.URL.Query().Get("until")

	if containerID == "" {
		http.Error(w, "Container ID is required", http.StatusBadRequest)
		return
	}

	var sinceTime, untilTime time.Time
	var err error

	if since != "" {
		sinceTime, err = time.Parse(time.RFC3339, since)
		if err != nil {
			http.Error(w, "Invalid 'since' time format", http.StatusBadRequest)
			return
		}
	} else {
		sinceTime = time.Now().Add(-1 * time.Hour)
	}

	if until != "" {
		untilTime, err = time.Parse(time.RFC3339, until)
		if err != nil {
			http.Error(w, "Invalid 'until' time format", http.StatusBadRequest)
			return
		}
	} else {
		untilTime = time.Now()
	}

	logs, err := logstore.QueryLogs(containerID, sinceTime, untilTime)
	if err != nil {
		http.Error(w, "Failed to query logs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}
	*/

func sanitizeLog(raw string) string {
	// Docker logs have an 8-byte header: [stream type (1 byte)] [reserved (3 bytes)] [size (4 bytes)]
	// The first byte indicates the stream: 1 for stdout, 2 for stderr
	if len(raw) >= 8 {
		// Check if the first byte is a control character (indicating Docker header)
		if raw[0] == 1 || raw[0] == 2 {
			// Remove the 8-byte header
			return raw[8:]
		}
	}
	return raw
}

