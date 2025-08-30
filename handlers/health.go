package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

type HealthResponse struct {
	Status        string    `json:"status"`
	Time          time.Time `json:"time"`
	Message       string    `json:"message"`
	DockerHealthy bool      `json:"docker_healthy"`
	DBHealthy     bool      `json:"db_healthy"`
	Version       string    `json:"version"`
	Uptime        string    `json:"uptime"`
	Containers    int       `json:"containers"`
	Alerts        int       `json:"alerts"`
	Users         int       `json:"users"`
}

var startTime = time.Now()

// HealthHandler performs health checks for Docker and DB
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dockerHealthy := checkDocker(ctx)
	dbHealthy := checkDB()
	
	// Get additional system information
	containerCount := getContainerCount(ctx)
	alertCount := getAlertCount()
	userCount := getUserCount()
	uptime := getUptime()

	status := "ok"
	message := "Dockscope backend is healthy"
	if !dockerHealthy || !dbHealthy {
		status = "degraded"
		message = "One or more dependencies are unhealthy"
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	resp := HealthResponse{
		Status:        status,
		Time:          time.Now(),
		Message:       message,
		DockerHealthy: dockerHealthy,
		DBHealthy:     dbHealthy,
		Version:       "1.0.0",
		Uptime:        uptime,
		Containers:    containerCount,
		Alerts:        alertCount,
		Users:         userCount,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// checkDocker verifies Docker daemon is reachable
func checkDocker(ctx context.Context) bool {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return false
	}
	_, err = cli.Ping(ctx)
	return err == nil
}

// checkDB verifies database connectivity (SQLite)
func checkDB() bool {
	// Use the same database path as in db.go
	dbPath := "./data/dockscope.db"

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return false
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	return err == nil
}

// getContainerCount returns the number of running containers
func getContainerCount(ctx context.Context) int {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return 0
	}
	
	containers, err := cli.ContainerList(ctx, container.ListOptions{})
	if err != nil {
		return 0
	}
	
	return len(containers)
}

// getAlertCount returns the number of active alert rules
func getAlertCount() int {
	// Use the database to get alert count
	dbPath := "./data/dockscope.db"
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return 0
	}
	defer db.Close()

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM alert_rules WHERE status = 'active'").Scan(&count)
	if err != nil {
		return 0
	}
	
	return count
}

// getUptime returns a formatted uptime string
func getUptime() string {
	uptime := time.Since(startTime)
	
	days := int(uptime.Hours()) / 24
	hours := int(uptime.Hours()) % 24
	minutes := int(uptime.Minutes()) % 60
	
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	} else {
		return fmt.Sprintf("%dm", minutes)
	}
}

// getUserCount returns the number of active users
func getUserCount() int {
	dbPath := "./data/dockscope.db"
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return 0
	}
	defer db.Close()

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM users WHERE status = 'active'").Scan(&count)
	if err != nil {
		return 0
	}
	
	return count
}
