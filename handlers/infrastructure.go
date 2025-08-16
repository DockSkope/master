package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// DockerHost represents a Docker host
type DockerHost struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	IPAddress   string    `json:"ip_address"`
	Port        int       `json:"port"`
	Status      string    `json:"status"`
	Version     string    `json:"version"`
	OS          string    `json:"os"`
	Architecture string   `json:"architecture"`
	CPUCount    int       `json:"cpu_count"`
	MemoryTotal int64     `json:"memory_total"`
	DiskTotal   int64     `json:"disk_total"`
	LastSeen    time.Time `json:"last_seen"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// HostHealth represents host health metrics
type HostHealth struct {
	ID          string    `json:"id"`
	HostID      string    `json:"host_id"`
	CPUUsage    float64   `json:"cpu_usage"`
	MemoryUsage float64   `json:"memory_usage"`
	DiskUsage   float64   `json:"disk_usage"`
	NetworkIn   int64     `json:"network_in"`
	NetworkOut  int64     `json:"network_out"`
	LoadAverage []float64 `json:"load_average"`
	Temperature float64   `json:"temperature"`
	Timestamp   time.Time `json:"timestamp"`
}

// Service represents a discovered service
type Service struct {
	ID          string    `json:"id"`
	HostID      string    `json:"host_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Port        int       `json:"port"`
	Protocol    string    `json:"protocol"`
	Status      string    `json:"status"`
	Version     string    `json:"version"`
	Endpoints   []string  `json:"endpoints"`
	DiscoveredAt time.Time `json:"discovered_at"`
}

// LoadBalancer represents a load balancer
type LoadBalancer struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Status      string    `json:"status"`
	Algorithm   string    `json:"algorithm"`
	Backends    []Backend `json:"backends"`
	HealthCheck HealthCheck `json:"health_check"`
	CreatedAt   time.Time `json:"created_at"`
}

// Backend represents a load balancer backend
type Backend struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	Port     int    `json:"port"`
	Weight   int    `json:"weight"`
	Status   string `json:"status"`
	Health   string `json:"health"`
}

// HealthCheck represents a health check configuration
type HealthCheck struct {
	Path     string `json:"path"`
	Interval int    `json:"interval"`
	Timeout  int    `json:"timeout"`
	Retries  int    `json:"retries"`
}

// Backup represents a container backup
type Backup struct {
	ID          string    `json:"id"`
	ContainerID string    `json:"container_id"`
	HostID      string    `json:"host_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Size        int64     `json:"size"`
	Status      string    `json:"status"`
	Path        string    `json:"path"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// InfrastructureHandler handles infrastructure management
type InfrastructureHandler struct {
	db *sql.DB
}

// NewInfrastructureHandler creates a new infrastructure handler
func NewInfrastructureHandler(db *sql.DB) *InfrastructureHandler {
	return &InfrastructureHandler{db: db}
}

// RegisterHost registers a new Docker host
func (h *InfrastructureHandler) RegisterHost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var host DockerHost
	if err := json.NewDecoder(r.Body).Decode(&host); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	host.ID = fmt.Sprintf("host-%d", time.Now().Unix())
	host.CreatedAt = time.Now()
	host.UpdatedAt = time.Now()
	host.LastSeen = time.Now()
	host.Status = "online"

	_, err := h.db.Exec(`
		INSERT INTO docker_hosts (id, name, ip_address, port, status, version, os, architecture, cpu_count, memory_total, disk_total, last_seen, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, host.ID, host.Name, host.IPAddress, host.Port, host.Status, host.Version, host.OS, host.Architecture, host.CPUCount, host.MemoryTotal, host.DiskTotal, host.LastSeen, host.CreatedAt, host.UpdatedAt)

	if err != nil {
		http.Error(w, "Failed to register host", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(host)
}

// GetHosts returns all Docker hosts
func (h *InfrastructureHandler) GetHosts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := h.db.Query(`
		SELECT id, name, ip_address, port, status, version, os, architecture, cpu_count, memory_total, disk_total, last_seen, created_at, updated_at
		FROM docker_hosts
		ORDER BY created_at DESC
	`)
	if err != nil {
		http.Error(w, "Failed to fetch hosts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var hosts []DockerHost
	for rows.Next() {
		var host DockerHost
		err := rows.Scan(&host.ID, &host.Name, &host.IPAddress, &host.Port, &host.Status, &host.Version, &host.OS, &host.Architecture, &host.CPUCount, &host.MemoryTotal, &host.DiskTotal, &host.LastSeen, &host.CreatedAt, &host.UpdatedAt)
		if err != nil {
			continue
		}
		hosts = append(hosts, host)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(hosts)
}

// UpdateHostHealth updates host health metrics
func (h *InfrastructureHandler) UpdateHostHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var health HostHealth
	if err := json.NewDecoder(r.Body).Decode(&health); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	health.ID = fmt.Sprintf("health-%d", time.Now().Unix())
	health.Timestamp = time.Now()

	loadAverageJSON, _ := json.Marshal(health.LoadAverage)
	_, err := h.db.Exec(`
		INSERT INTO host_health (id, host_id, cpu_usage, memory_usage, disk_usage, network_in, network_out, load_average, temperature, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, health.ID, health.HostID, health.CPUUsage, health.MemoryUsage, health.DiskUsage, health.NetworkIn, health.NetworkOut, string(loadAverageJSON), health.Temperature, health.Timestamp)

	if err != nil {
		http.Error(w, "Failed to update health", http.StatusInternalServerError)
		return
	}

	// Update host last seen
	h.db.Exec("UPDATE docker_hosts SET last_seen = ?, updated_at = ? WHERE id = ?", time.Now(), time.Now(), health.HostID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

// GetHostHealth returns host health metrics
func (h *InfrastructureHandler) GetHostHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	hostID := r.URL.Query().Get("host_id")
	if hostID == "" {
		http.Error(w, "Host ID required", http.StatusBadRequest)
		return
	}

	rows, err := h.db.Query(`
		SELECT id, host_id, cpu_usage, memory_usage, disk_usage, network_in, network_out, load_average, temperature, timestamp
		FROM host_health
		WHERE host_id = ?
		ORDER BY timestamp DESC
		LIMIT 100
	`, hostID)
	if err != nil {
		http.Error(w, "Failed to fetch health data", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var healthData []HostHealth
	for rows.Next() {
		var health HostHealth
		var loadAverageJSON string
		
		err := rows.Scan(&health.ID, &health.HostID, &health.CPUUsage, &health.MemoryUsage, &health.DiskUsage, &health.NetworkIn, &health.NetworkOut, &loadAverageJSON, &health.Temperature, &health.Timestamp)
		if err != nil {
			continue
		}

		json.Unmarshal([]byte(loadAverageJSON), &health.LoadAverage)
		healthData = append(healthData, health)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(healthData)
}

// DiscoverServices discovers services on a host
func (h *InfrastructureHandler) DiscoverServices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		HostID string `json:"host_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Mock service discovery
	services := []Service{
		{
			ID:          "service-1",
			HostID:      req.HostID,
			Name:        "nginx",
			Type:        "web-server",
			Port:        80,
			Protocol:    "http",
			Status:      "running",
			Version:     "1.21.0",
			Endpoints:   []string{"http://localhost:80", "https://localhost:443"},
			DiscoveredAt: time.Now(),
		},
		{
			ID:          "service-2",
			HostID:      req.HostID,
			Name:        "mysql",
			Type:        "database",
			Port:        3306,
			Protocol:    "tcp",
			Status:      "running",
			Version:     "8.0.28",
			Endpoints:   []string{"localhost:3306"},
			DiscoveredAt: time.Now(),
		},
		{
			ID:          "service-3",
			HostID:      req.HostID,
			Name:        "redis",
			Type:        "cache",
			Port:        6379,
			Protocol:    "tcp",
			Status:      "running",
			Version:     "6.2.6",
			Endpoints:   []string{"localhost:6379"},
			DiscoveredAt: time.Now(),
		},
	}

	// Save discovered services
	for _, service := range services {
		endpointsJSON, _ := json.Marshal(service.Endpoints)
		h.db.Exec(`
			INSERT INTO services (id, host_id, name, type, port, protocol, status, version, endpoints, discovered_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, service.ID, service.HostID, service.Name, service.Type, service.Port, service.Protocol, service.Status, service.Version, string(endpointsJSON), service.DiscoveredAt)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services)
}

// GetServices returns discovered services
func (h *InfrastructureHandler) GetServices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	hostID := r.URL.Query().Get("host_id")
	var query string
	var args []interface{}

	if hostID != "" {
		query = "SELECT id, host_id, name, type, port, protocol, status, version, endpoints, discovered_at FROM services WHERE host_id = ? ORDER BY discovered_at DESC"
		args = append(args, hostID)
	} else {
		query = "SELECT id, host_id, name, type, port, protocol, status, version, endpoints, discovered_at FROM services ORDER BY discovered_at DESC"
	}

	rows, err := h.db.Query(query, args...)
	if err != nil {
		http.Error(w, "Failed to fetch services", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var service Service
		var endpointsJSON string
		
		err := rows.Scan(&service.ID, &service.HostID, &service.Name, &service.Type, &service.Port, &service.Protocol, &service.Status, &service.Version, &endpointsJSON, &service.DiscoveredAt)
		if err != nil {
			continue
		}

		json.Unmarshal([]byte(endpointsJSON), &service.Endpoints)
		services = append(services, service)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services)
}

// CreateLoadBalancer creates a new load balancer
func (h *InfrastructureHandler) CreateLoadBalancer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var lb LoadBalancer
	if err := json.NewDecoder(r.Body).Decode(&lb); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	lb.ID = fmt.Sprintf("lb-%d", time.Now().Unix())
	lb.CreatedAt = time.Now()
	lb.Status = "active"

	backendsJSON, _ := json.Marshal(lb.Backends)
	healthCheckJSON, _ := json.Marshal(lb.HealthCheck)

	_, err := h.db.Exec(`
		INSERT INTO load_balancers (id, name, type, status, algorithm, backends, health_check, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, lb.ID, lb.Name, lb.Type, lb.Status, lb.Algorithm, string(backendsJSON), string(healthCheckJSON), lb.CreatedAt)

	if err != nil {
		http.Error(w, "Failed to create load balancer", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lb)
}

// GetLoadBalancers returns all load balancers
func (h *InfrastructureHandler) GetLoadBalancers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := h.db.Query(`
		SELECT id, name, type, status, algorithm, backends, health_check, created_at
		FROM load_balancers
		ORDER BY created_at DESC
	`)
	if err != nil {
		http.Error(w, "Failed to fetch load balancers", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var loadBalancers []LoadBalancer
	for rows.Next() {
		var lb LoadBalancer
		var backendsJSON, healthCheckJSON string
		
		err := rows.Scan(&lb.ID, &lb.Name, &lb.Type, &lb.Status, &lb.Algorithm, &backendsJSON, &healthCheckJSON, &lb.CreatedAt)
		if err != nil {
			continue
		}

		json.Unmarshal([]byte(backendsJSON), &lb.Backends)
		json.Unmarshal([]byte(healthCheckJSON), &lb.HealthCheck)
		loadBalancers = append(loadBalancers, lb)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(loadBalancers)
}

// CreateBackup creates a container backup
func (h *InfrastructureHandler) CreateBackup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var backup Backup
	if err := json.NewDecoder(r.Body).Decode(&backup); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	backup.ID = fmt.Sprintf("backup-%d", time.Now().Unix())
	backup.CreatedAt = time.Now()
	backup.ExpiresAt = time.Now().AddDate(0, 1, 0) // 1 month retention
	backup.Status = "creating"

	_, err := h.db.Exec(`
		INSERT INTO backups (id, container_id, host_id, name, type, size, status, path, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, backup.ID, backup.ContainerID, backup.HostID, backup.Name, backup.Type, backup.Size, backup.Status, backup.Path, backup.CreatedAt, backup.ExpiresAt)

	if err != nil {
		http.Error(w, "Failed to create backup", http.StatusInternalServerError)
		return
	}

	// Simulate backup creation
	go func() {
		time.Sleep(5 * time.Second) // Simulate backup time
		h.db.Exec("UPDATE backups SET status = 'completed', size = ? WHERE id = ?", 1024*1024*50, backup.ID) // 50MB mock size
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(backup)
}

// GetBackups returns all backups
func (h *InfrastructureHandler) GetBackups(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	containerID := r.URL.Query().Get("container_id")
	var query string
	var args []interface{}

	if containerID != "" {
		query = "SELECT id, container_id, host_id, name, type, size, status, path, created_at, expires_at FROM backups WHERE container_id = ? ORDER BY created_at DESC"
		args = append(args, containerID)
	} else {
		query = "SELECT id, container_id, host_id, name, type, size, status, path, created_at, expires_at FROM backups ORDER BY created_at DESC"
	}

	rows, err := h.db.Query(query, args...)
	if err != nil {
		http.Error(w, "Failed to fetch backups", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var backups []Backup
	for rows.Next() {
		var backup Backup
		err := rows.Scan(&backup.ID, &backup.ContainerID, &backup.HostID, &backup.Name, &backup.Type, &backup.Size, &backup.Status, &backup.Path, &backup.CreatedAt, &backup.ExpiresAt)
		if err != nil {
			continue
		}
		backups = append(backups, backup)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(backups)
} 