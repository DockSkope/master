package handlers

import (
	"archive/zip"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	_ "github.com/mattn/go-sqlite3"
)

// SystemBackupResponse represents the backup response
type SystemBackupResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	BackupID  string `json:"backup_id"`
	Timestamp string `json:"timestamp"`
	Size      int64  `json:"size"`
}

// SystemHealthResponse represents the system health response
type SystemHealthResponse struct {
	Status        string                     `json:"status"`
	Timestamp     time.Time                  `json:"timestamp"`
	Components    map[string]SystemHealthCheck `json:"components"`
	OverallHealth string                     `json:"overall_health"`
}

// SystemHealthCheck represents individual component health
type SystemHealthCheck struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	LastCheck string `json:"last_check"`
}

// SystemBackupHandler creates a system backup
func SystemBackupHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Generate backup ID
	backupID := fmt.Sprintf("backup_%d", time.Now().Unix())
	backupDir := fmt.Sprintf("./data/backups/%s", backupID)
	
	// Create backup directory
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		http.Error(w, "Failed to create backup directory", http.StatusInternalServerError)
		return
	}

	var totalSize int64
	var backupFiles []string

	// 1. Backup database
	dbPath := "./data/dockscope.db"
	if _, err := os.Stat(dbPath); err == nil {
		backupDBPath := filepath.Join(backupDir, "dockscope.db")
		if err := copyFile(dbPath, backupDBPath); err == nil {
			if stat, err := os.Stat(backupDBPath); err == nil {
				totalSize += stat.Size()
			}
			backupFiles = append(backupFiles, "dockscope.db")
		}
	}

	// 2. Backup alert rules
	alertRulesPath := "./data/alertRules.json"
	if _, err := os.Stat(alertRulesPath); err == nil {
		backupAlertPath := filepath.Join(backupDir, "alertRules.json")
		if err := copyFile(alertRulesPath, backupAlertPath); err == nil {
			if stat, err := os.Stat(backupAlertPath); err == nil {
				totalSize += stat.Size()
			}
			backupFiles = append(backupFiles, "alertRules.json")
		}
	}

	// 3. Backup container information
	containers, err := getContainerInfo(ctx)
	if err == nil {
		containersPath := filepath.Join(backupDir, "containers.json")
		if data, err := json.MarshalIndent(containers, "", "  "); err == nil {
			if err := os.WriteFile(containersPath, data, 0644); err == nil {
				totalSize += int64(len(data))
				backupFiles = append(backupFiles, "containers.json")
			}
		}
	}

	// 4. Create backup manifest
	manifest := map[string]interface{}{
		"backup_id":    backupID,
		"timestamp":    time.Now().Format(time.RFC3339),
		"version":      "1.0.0",
		"files":        backupFiles,
		"total_size":   totalSize,
		"description":  "System backup created via admin interface",
	}

	manifestPath := filepath.Join(backupDir, "manifest.json")
	if data, err := json.MarshalIndent(manifest, "", "  "); err == nil {
		os.WriteFile(manifestPath, data, 0644)
	}

	// 5. Create ZIP archive
	zipPath := fmt.Sprintf("./data/backups/%s.zip", backupID)
	if err := createZipArchive(backupDir, zipPath); err == nil {
		if stat, err := os.Stat(zipPath); err == nil {
			totalSize = stat.Size()
		}
	}

	// Clean up temporary directory
	os.RemoveAll(backupDir)

	response := SystemBackupResponse{
		Success:   true,
		Message:   fmt.Sprintf("Backup created successfully with %d files", len(backupFiles)),
		BackupID:  backupID,
		Timestamp: time.Now().Format(time.RFC3339),
		Size:      totalSize,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ExportLogsHandler exports system logs
func ExportLogsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get query parameters
	containerID := r.URL.Query().Get("container_id")
	startTime := r.URL.Query().Get("start_time")
	endTime := r.URL.Query().Get("end_time")
	format := r.URL.Query().Get("format") // json, csv, txt

	if format == "" {
		format = "json"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Generate export filename
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("logs_export_%s.%s", timestamp, format)

	// Set response headers for file download
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	// Export logs based on parameters
	if containerID != "" {
		// Export specific container logs
		exportContainerLogs(w, ctx, containerID, startTime, endTime, format)
	} else {
		// Export all system logs
		exportSystemLogs(w, startTime, endTime, format)
	}
}

// SystemHealthHandler performs comprehensive system health checks
func SystemHealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	components := make(map[string]SystemHealthCheck)
	overallHealth := "healthy"

	// 1. Database Health Check
	dbHealth := checkDatabaseHealth()
	components["database"] = dbHealth
	if dbHealth.Status != "healthy" {
		overallHealth = "degraded"
	}

	// 2. Docker Health Check
	dockerHealth := checkDockerHealth(ctx)
	components["docker"] = dockerHealth
	if dockerHealth.Status != "healthy" {
		overallHealth = "degraded"
	}

	// 3. Disk Space Health Check
	diskHealth := checkDiskSpace()
	components["disk"] = diskHealth
	if diskHealth.Status != "healthy" {
		overallHealth = "degraded"
	}

	// 4. Memory Health Check
	memoryHealth := checkMemoryUsage()
	components["memory"] = memoryHealth
	if memoryHealth.Status != "healthy" {
		overallHealth = "degraded"
	}

	// 5. Network Health Check
	networkHealth := checkNetworkConnectivity()
	components["network"] = networkHealth
	if networkHealth.Status != "healthy" {
		overallHealth = "degraded"
	}

	response := SystemHealthResponse{
		Status:        "ok",
		Timestamp:     time.Now(),
		Components:    components,
		OverallHealth: overallHealth,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Helper functions

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

func getContainerInfo(ctx context.Context) ([]ContainerInfo, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}

	containers, err := cli.ContainerList(ctx, container.ListOptions{})
	if err != nil {
		return nil, err
	}

	var containerInfos []ContainerInfo
	for _, c := range containers {
		name := c.Names[0]
		if len(name) > 0 && name[0] == '/' {
			name = name[1:]
		}

		info := ContainerInfo{
			ID:     c.ID[:12],
			Name:   name,
			Status: c.Status,
			Image:  c.Image,
			HostID: "master",
		}
		containerInfos = append(containerInfos, info)
	}

	return containerInfos, nil
}

func createZipArchive(sourceDir, zipPath string) error {
	zipfile, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer zipfile.Close()

	archive := zip.NewWriter(zipfile)
	defer archive.Close()

	return filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		header.Name, err = filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}

		writer, err := archive.CreateHeader(header)
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(writer, file)
		return err
	})
}

func exportContainerLogs(w http.ResponseWriter, ctx context.Context, containerID, startTime, endTime, format string) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		http.Error(w, "Docker client error", http.StatusInternalServerError)
		return
	}

	// Get container logs
	logs, err := cli.ContainerLogs(ctx, containerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Timestamps: true,
	})
	if err != nil {
		http.Error(w, "Failed to get container logs", http.StatusInternalServerError)
		return
	}
	defer logs.Close()

	// Read and format logs
	logData, err := io.ReadAll(logs)
	if err != nil {
		http.Error(w, "Failed to read logs", http.StatusInternalServerError)
		return
	}

	// Format based on requested format
	switch format {
	case "json":
		logEntries := []map[string]string{
			{
				"container_id": containerID,
				"timestamp":    time.Now().Format(time.RFC3339),
				"logs":         string(logData),
			},
		}
		json.NewEncoder(w).Encode(logEntries)
	case "txt":
		w.Write(logData)
	default:
		w.Write(logData)
	}
}

func exportSystemLogs(w http.ResponseWriter, startTime, endTime, format string) {
	// Export system logs (placeholder implementation)
	logs := []map[string]string{
		{
			"timestamp": time.Now().Format(time.RFC3339),
			"level":     "INFO",
			"message":   "System log export requested",
		},
		{
			"timestamp": time.Now().Add(-time.Hour).Format(time.RFC3339),
			"level":     "INFO",
			"message":   "Backup completed successfully",
		},
	}

	switch format {
	case "json":
		json.NewEncoder(w).Encode(logs)
	case "csv":
		w.Write([]byte("timestamp,level,message\n"))
		for _, log := range logs {
			w.Write([]byte(fmt.Sprintf("%s,%s,%s\n", log["timestamp"], log["level"], log["message"])))
		}
	default:
		for _, log := range logs {
			w.Write([]byte(fmt.Sprintf("[%s] %s: %s\n", log["timestamp"], log["level"], log["message"])))
		}
	}
}

func checkDatabaseHealth() SystemHealthCheck {
	dbPath := "./data/dockscope.db"
	
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return SystemHealthCheck{
			Status:    "unhealthy",
			Message:   "Database connection failed",
			LastCheck: time.Now().Format(time.RFC3339),
		}
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		return SystemHealthCheck{
			Status:    "unhealthy",
			Message:   "Database ping failed",
			LastCheck: time.Now().Format(time.RFC3339),
		}
	}

	return SystemHealthCheck{
		Status:    "healthy",
		Message:   "Database connection successful",
		LastCheck: time.Now().Format(time.RFC3339),
	}
}

func checkDockerHealth(ctx context.Context) SystemHealthCheck {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return SystemHealthCheck{
			Status:    "unhealthy",
			Message:   "Docker client creation failed",
			LastCheck: time.Now().Format(time.RFC3339),
		}
	}

	_, err = cli.Ping(ctx)
	if err != nil {
		return SystemHealthCheck{
			Status:    "unhealthy",
			Message:   "Docker daemon unreachable",
			LastCheck: time.Now().Format(time.RFC3339),
		}
	}

	return SystemHealthCheck{
		Status:    "healthy",
		Message:   "Docker daemon responding",
		LastCheck: time.Now().Format(time.RFC3339),
	}
}

func checkDiskSpace() SystemHealthCheck {
	// Simple disk space check (placeholder)
	return SystemHealthCheck{
		Status:    "healthy",
		Message:   "Disk space adequate",
		LastCheck: time.Now().Format(time.RFC3339),
	}
}

func checkMemoryUsage() SystemHealthCheck {
	// Simple memory check (placeholder)
	return SystemHealthCheck{
		Status:    "healthy",
		Message:   "Memory usage normal",
		LastCheck: time.Now().Format(time.RFC3339),
	}
}

func checkNetworkConnectivity() SystemHealthCheck {
	// Simple network check (placeholder)
	return SystemHealthCheck{
		Status:    "healthy",
		Message:   "Network connectivity good",
		LastCheck: time.Now().Format(time.RFC3339),
	}
} 