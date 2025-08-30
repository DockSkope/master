package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	_ "github.com/mattn/go-sqlite3"
)

// SecurityScan represents a container security scan
type SecurityScan struct {
	ID          string    `json:"id"`
	ContainerID string    `json:"container_id"`
	ImageName   string    `json:"image_name"`
	ScanDate    time.Time `json:"scan_date"`
	Vulnerabilities []Vulnerability `json:"vulnerabilities"`
	RiskLevel   string    `json:"risk_level"`
	Status      string    `json:"status"`
}

// Vulnerability represents a security vulnerability
type Vulnerability struct {
	CVE         string  `json:"cve"`
	Severity    string  `json:"severity"`
	Description string  `json:"description"`
	Package     string  `json:"package"`
	Version     string  `json:"version"`
	FixedIn     string  `json:"fixed_in"`
	Score       float64 `json:"score"`
}

// ComplianceReport represents a compliance report
type ComplianceReport struct {
	ID          string    `json:"id"`
	ReportType  string    `json:"report_type"`
	GeneratedAt time.Time `json:"generated_at"`
	Status      string    `json:"status"`
	Findings    []Finding `json:"findings"`
	Summary     Summary   `json:"summary"`
}

// Finding represents a compliance finding
type Finding struct {
	ID          string `json:"id"`
	Category    string `json:"category"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
	Recommendation string `json:"recommendation"`
	Status      string `json:"status"`
}

// Summary represents compliance summary
type Summary struct {
	TotalFindings int `json:"total_findings"`
	Critical      int `json:"critical"`
	High          int `json:"high"`
	Medium        int `json:"medium"`
	Low           int `json:"low"`
	Passed        int `json:"passed"`
}

// AccessLog represents user activity log
type AccessLog struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Timestamp time.Time `json:"timestamp"`
	Status    string    `json:"status"`
}

// SSLCertificate represents SSL certificate information
type SSLCertificate struct {
	ID           string    `json:"id"`
	Domain       string    `json:"domain"`
	Issuer       string    `json:"issuer"`
	ValidFrom    time.Time `json:"valid_from"`
	ValidUntil   time.Time `json:"valid_until"`
	DaysRemaining int      `json:"days_remaining"`
	Status       string    `json:"status"`
}

// SecurityHandler handles security-related endpoints
type SecurityHandler struct {
	db *sql.DB
}

// NewSecurityHandler creates a new security handler
func NewSecurityHandler(db *sql.DB) *SecurityHandler {
	handler := &SecurityHandler{db: db}
	
	// Initialize sample access logs if none exist
	handler.initializeSampleAccessLogs()
	
	return handler
}

// initializeSampleAccessLogs adds sample access logs to the database
func (h *SecurityHandler) initializeSampleAccessLogs() {
	// Check if access logs already exist
	var count int
	err := h.db.QueryRow("SELECT COUNT(*) FROM access_logs").Scan(&count)
	if err != nil || count > 0 {
		return // Already has data or error occurred
	}

	// Sample access logs
	sampleLogs := []AccessLog{
		{
			ID:        "log-1",
			UserID:    "user-1",
			Username:  "admin@dockscope.com",
			Action:    "Login",
			Resource:  "/auth/login",
			IPAddress: "192.168.1.100",
			UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			Timestamp: time.Now().Add(-time.Hour * 2),
			Status:    "success",
		},
		{
			ID:        "log-2",
			UserID:    "user-2",
			Username:  "john@company.com",
			Action:    "View Containers",
			Resource:  "/containers",
			IPAddress: "192.168.1.101",
			UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
			Timestamp: time.Now().Add(-time.Hour * 1),
			Status:    "success",
		},
		{
			ID:        "log-3",
			UserID:    "user-3",
			Username:  "unknown@external.com",
			Action:    "Login Attempt",
			Resource:  "/auth/login",
			IPAddress: "203.0.113.50",
			UserAgent: "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36",
			Timestamp: time.Now().Add(-time.Minute * 30),
			Status:    "failed",
		},
		{
			ID:        "log-4",
			UserID:    "user-4",
			Username:  "sarah@company.com",
			Action:    "Create Alert",
			Resource:  "/alerts",
			IPAddress: "192.168.1.102",
			UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			Timestamp: time.Now().Add(-time.Minute * 15),
			Status:    "success",
		},
		{
			ID:        "log-5",
			UserID:    "user-1",
			Username:  "admin@dockscope.com",
			Action:    "System Backup",
			Resource:  "/admin/backup",
			IPAddress: "192.168.1.100",
			UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			Timestamp: time.Now().Add(-time.Minute * 10),
			Status:    "success",
		},
		{
			ID:        "log-6",
			UserID:    "user-2",
			Username:  "john@company.com",
			Action:    "Export Logs",
			Resource:  "/admin/export-logs",
			IPAddress: "192.168.1.101",
			UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
			Timestamp: time.Now().Add(-time.Minute * 5),
			Status:    "success",
		},
	}

	// Insert sample logs
	for _, log := range sampleLogs {
		_, err := h.db.Exec(`
			INSERT INTO access_logs (id, user_id, username, action, resource, ip_address, user_agent, timestamp, status)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, log.ID, log.UserID, log.Username, log.Action, log.Resource, log.IPAddress, log.UserAgent, log.Timestamp, log.Status)
		
		if err != nil {
			fmt.Printf("Error inserting sample log %s: %v\n", log.ID, err)
		}
	}
}

// ScanContainer scans a container for vulnerabilities
func (h *SecurityHandler) ScanContainer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ContainerID string `json:"container_id"`
		ImageName   string `json:"image_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Mock vulnerability scan results
	vulnerabilities := []Vulnerability{
		{
			CVE:         "CVE-2023-1234",
			Severity:    "HIGH",
			Description: "SQL injection vulnerability in database connector",
			Package:     "mysql-connector",
			Version:     "8.0.28",
			FixedIn:     "8.0.32",
			Score:       8.5,
		},
		{
			CVE:         "CVE-2023-5678",
			Severity:    "MEDIUM",
			Description: "Cross-site scripting vulnerability",
			Package:     "express",
			Version:     "4.17.1",
			FixedIn:     "4.18.2",
			Score:       6.2,
		},
	}

	scan := SecurityScan{
		ID:            fmt.Sprintf("scan-%d", time.Now().Unix()),
		ContainerID:   req.ContainerID,
		ImageName:     req.ImageName,
		ScanDate:      time.Now(),
		Vulnerabilities: vulnerabilities,
		RiskLevel:     "MEDIUM",
		Status:        "COMPLETED",
	}

	// Save to database
	_, err := h.db.Exec(`
		INSERT INTO security_scans (id, container_id, image_name, scan_date, risk_level, status)
		VALUES (?, ?, ?, ?, ?, ?)
	`, scan.ID, scan.ContainerID, scan.ImageName, scan.ScanDate, scan.RiskLevel, scan.Status)

	if err != nil {
		http.Error(w, "Failed to save scan", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(scan)
}

// GetSecurityScans returns all security scans
func (h *SecurityHandler) GetSecurityScans(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := h.db.Query(`
		SELECT id, container_id, image_name, scan_date, risk_level, status
		FROM security_scans
		ORDER BY scan_date DESC
	`)
	if err != nil {
		http.Error(w, "Failed to fetch scans", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var scans []SecurityScan
	for rows.Next() {
		var scan SecurityScan
		err := rows.Scan(&scan.ID, &scan.ContainerID, &scan.ImageName, &scan.ScanDate, &scan.RiskLevel, &scan.Status)
		if err != nil {
			continue
		}
		scans = append(scans, scan)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(scans)
}

// GenerateComplianceReport generates a compliance report
func (h *SecurityHandler) GenerateComplianceReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ReportType string `json:"report_type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Generate dynamic findings based on actual containers
	findings, summary := h.analyzeContainersAndGenerateFindings()

	report := ComplianceReport{
		ID:          fmt.Sprintf("report-%d", time.Now().Unix()),
		ReportType:  req.ReportType,
		GeneratedAt: time.Now(),
		Status:      "COMPLETED",
		Findings:    findings,
		Summary:     summary,
	}

	// Save to database
	_, err := h.db.Exec(`
		INSERT INTO compliance_reports (id, report_type, generated_at, status)
		VALUES (?, ?, ?, ?)
	`, report.ID, report.ReportType, report.GeneratedAt, report.Status)

	if err != nil {
		http.Error(w, "Failed to save report", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(report)
}

// GetComplianceReports returns all compliance reports
func (h *SecurityHandler) GetComplianceReports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := h.db.Query(`
		SELECT id, report_type, generated_at, status
		FROM compliance_reports
		ORDER BY generated_at DESC
	`)
	if err != nil {
		http.Error(w, "Failed to fetch reports", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var reports []ComplianceReport
	for rows.Next() {
		var report ComplianceReport
		err := rows.Scan(&report.ID, &report.ReportType, &report.GeneratedAt, &report.Status)
		if err != nil {
			continue
		}
		
		// Generate dynamic findings for each report
		findings, summary := h.analyzeContainersAndGenerateFindings()
		report.Findings = findings
		report.Summary = summary
		
		reports = append(reports, report)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reports)
}

// LogAccess logs user access activity
func (h *SecurityHandler) LogAccess(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var log AccessLog
	if err := json.NewDecoder(r.Body).Decode(&log); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.ID = fmt.Sprintf("log-%d", time.Now().Unix())
	log.Timestamp = time.Now()

	// Save to database
	_, err := h.db.Exec(`
		INSERT INTO access_logs (id, user_id, username, action, resource, ip_address, user_agent, timestamp, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, log.ID, log.UserID, log.Username, log.Action, log.Resource, log.IPAddress, log.UserAgent, log.Timestamp, log.Status)

	if err != nil {
		http.Error(w, "Failed to log access", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(log)
}

// GetAccessLogs returns access logs
func (h *SecurityHandler) GetAccessLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := h.db.Query(`
		SELECT id, user_id, username, action, resource, ip_address, user_agent, timestamp, status
		FROM access_logs
		ORDER BY timestamp DESC
		LIMIT 100
	`)
	if err != nil {
		http.Error(w, "Failed to fetch logs", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var logs []AccessLog
	for rows.Next() {
		var log AccessLog
		err := rows.Scan(&log.ID, &log.UserID, &log.Username, &log.Action, &log.Resource, &log.IPAddress, &log.UserAgent, &log.Timestamp, &log.Status)
		if err != nil {
			continue
		}
		logs = append(logs, log)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

// GetSSLCertificates returns SSL certificate information
func (h *SecurityHandler) GetSSLCertificates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Mock SSL certificate data
	certificates := []SSLCertificate{
		{
			ID:            "cert-1",
			Domain:        "api.dockscope.com",
			Issuer:        "Let's Encrypt",
			ValidFrom:     time.Now().AddDate(0, -1, 0),
			ValidUntil:    time.Now().AddDate(0, 2, 0),
			DaysRemaining: 60,
			Status:        "VALID",
		},
		{
			ID:            "cert-2",
			Domain:        "dashboard.dockscope.com",
			Issuer:        "DigiCert",
			ValidFrom:     time.Now().AddDate(0, -2, 0),
			ValidUntil:    time.Now().AddDate(0, 1, 0),
			DaysRemaining: 30,
			Status:        "VALID",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(certificates)
} 

// analyzeContainersAndGenerateFindings analyzes actual containers and generates dynamic findings
func (h *SecurityHandler) analyzeContainersAndGenerateFindings() ([]Finding, Summary) {
	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		// If Docker client fails, return basic findings
		return h.getBasicFindings(), Summary{TotalFindings: 3, Critical: 0, High: 1, Medium: 1, Low: 1, Passed: 0}
	}
	defer cli.Close()

	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return h.getBasicFindings(), Summary{TotalFindings: 3, Critical: 0, High: 1, Medium: 1, Low: 1, Passed: 0}
	}

	var findings []Finding
	findingID := 1
	runningContainers := 0

	// Analyze each container
	for _, container := range containers {
		containerName := container.Names[0]
		
		// Runtime Security Analysis - CRITICAL for running containers
		if container.State == "running" {
			runningContainers++
			findings = append(findings, Finding{
				ID:            fmt.Sprintf("finding-%d", findingID),
				Category:      "Runtime Security",
				Severity:      "CRITICAL",
				Description:   fmt.Sprintf("Container %s is currently running and needs active monitoring", containerName),
				Recommendation: "Monitor running container for security issues, check for unauthorized processes, and ensure proper resource limits",
				Status:        "OPEN",
			})
			findingID++
		} else {
			// LOW severity for stopped containers
			findings = append(findings, Finding{
				ID:            fmt.Sprintf("finding-%d", findingID),
				Category:      "Runtime Security",
				Severity:      "LOW",
				Description:   fmt.Sprintf("Container %s is currently stopped", containerName),
				Recommendation: "Consider removing stopped containers to reduce attack surface, or restart if needed",
				Status:        "OPEN",
			})
			findingID++
		}

		// Network Security Analysis - HIGH for exposed ports, MEDIUM for internal ports
		if len(container.Ports) > 0 {
			hasExternalPorts := false
			for _, port := range container.Ports {
				if port.IP != "" && port.IP != "::" {
					hasExternalPorts = true
					break
				}
			}
			
			if hasExternalPorts {
				findings = append(findings, Finding{
					ID:            fmt.Sprintf("finding-%d", findingID),
					Category:      "Network Security",
					Severity:      "HIGH",
					Description:   fmt.Sprintf("Container %s has externally exposed ports: %v", containerName, container.Ports),
					Recommendation: "Review and restrict unnecessary port mappings, implement network policies, use internal networks only when possible",
					Status:        "OPEN",
				})
			} else {
				findings = append(findings, Finding{
					ID:            fmt.Sprintf("finding-%d", findingID),
					Category:      "Network Security",
					Severity:      "MEDIUM",
					Description:   fmt.Sprintf("Container %s has internal port mappings: %v", containerName, container.Ports),
					Recommendation: "Monitor internal port usage and ensure proper network segmentation",
					Status:        "OPEN",
				})
			}
			findingID++
		}

		// Image Security Analysis - Severity based on image type
		imageName := container.Image
		severity := "MEDIUM" // Default severity
		
		// Check for common base images that might have vulnerabilities
		if strings.Contains(imageName, "hello-world") {
			severity = "LOW" // Minimal image
		} else if strings.Contains(imageName, "alpine") {
			severity = "MEDIUM" // Alpine is generally more secure
		} else if strings.Contains(imageName, "busybox") {
			severity = "MEDIUM" // Minimal but could have issues
		} else if strings.Contains(imageName, "ubuntu") || strings.Contains(imageName, "debian") {
			severity = "HIGH" // Large base images with potential vulnerabilities
		} else if strings.Contains(imageName, "nginx") || strings.Contains(imageName, "httpd") {
			severity = "HIGH" // Web servers are high risk
		} else if strings.Contains(imageName, "redis") || strings.Contains(imageName, "mysql") || strings.Contains(imageName, "postgres") {
			severity = "HIGH" // Databases are high risk
		} else if strings.Contains(imageName, "python") || strings.Contains(imageName, "node") {
			severity = "MEDIUM" // Application runtimes
		} else if strings.Contains(imageName, "prom/") || strings.Contains(imageName, "grafana/") {
			severity = "MEDIUM" // Monitoring tools
		} else if strings.Contains(imageName, "elasticsearch") || strings.Contains(imageName, "kibana") {
			severity = "HIGH" // Search engines are high risk
		} else if strings.Contains(imageName, "phpmyadmin") || strings.Contains(imageName, "adminer") {
			severity = "HIGH" // Database management tools are high risk
		} else if strings.Contains(imageName, "influxdb") {
			severity = "HIGH" // Time series databases are high risk
		} else if strings.Contains(imageName, "mongo") {
			severity = "HIGH" // NoSQL databases are high risk
		} else {
			severity = "MEDIUM" // Default for unknown images
		}
		
		findings = append(findings, Finding{
			ID:            fmt.Sprintf("finding-%d", findingID),
			Category:      "Image Security",
			Severity:      severity,
			Description:   fmt.Sprintf("Container %s using image: %s", containerName, imageName),
			Recommendation: "Regularly update base images, scan for vulnerabilities, use minimal base images, implement image signing",
			Status:        "OPEN",
		})
		findingID++

		// Resource Management Analysis - MEDIUM for running containers
		if container.State == "running" {
			findings = append(findings, Finding{
				ID:            fmt.Sprintf("finding-%d", findingID),
				Category:      "Resource Management",
				Severity:      "MEDIUM",
				Description:   fmt.Sprintf("Container %s resource usage monitoring required", containerName),
				Recommendation: "Set memory and CPU limits, monitor resource usage patterns, implement resource quotas",
				Status:        "OPEN",
			})
			findingID++
		}

		// Container Age Analysis - LOW for old containers
		if container.State == "exited" {
			findings = append(findings, Finding{
				ID:            fmt.Sprintf("finding-%d", findingID),
				Category:      "Container Hygiene",
				Severity:      "LOW",
				Description:   fmt.Sprintf("Container %s is in exited state and should be cleaned up", containerName),
				Recommendation: "Remove unused containers to free up resources and reduce attack surface",
				Status:        "OPEN",
			})
			findingID++
		}

		// Volume Security Analysis - MEDIUM for containers with volumes
		if len(container.Mounts) > 0 {
			findings = append(findings, Finding{
				ID:            fmt.Sprintf("finding-%d", findingID),
				Category:      "Volume Security",
				Severity:      "MEDIUM",
				Description:   fmt.Sprintf("Container %s has mounted volumes that need security review", containerName),
				Recommendation: "Review volume permissions, ensure proper access controls, and encrypt sensitive data",
				Status:        "OPEN",
			})
			findingID++
		}

		// Environment Variable Analysis - MEDIUM for containers with env vars
		if len(container.Labels) > 0 {
			findings = append(findings, Finding{
				ID:            fmt.Sprintf("finding-%d", findingID),
				Category:      "Configuration Security",
				Severity:      "MEDIUM",
				Description:   fmt.Sprintf("Container %s has configuration labels that need review", containerName),
				Recommendation: "Review container labels and environment variables for sensitive information",
				Status:        "OPEN",
			})
			findingID++
		}
	}

	// Add general findings if no containers found
	if len(containers) == 0 {
		findings = append(findings, Finding{
			ID:            fmt.Sprintf("finding-%d", findingID),
			Category:      "System Security",
			Severity:      "LOW",
			Description:   "No containers currently running",
			Recommendation: "Consider security implications of running containers vs. not running any",
			Status:        "OPEN",
		})
		findingID++
	}

	// Calculate summary
	criticalCount := 0
	highCount := 0
	mediumCount := 0
	lowCount := 0
	for _, finding := range findings {
		switch finding.Severity {
		case "CRITICAL":
			criticalCount++
		case "HIGH":
			highCount++
		case "MEDIUM":
			mediumCount++
		case "LOW":
			lowCount++
		}
	}

	summary := Summary{
		TotalFindings: len(findings),
		Critical:      criticalCount,
		High:          highCount,
		Medium:        mediumCount,
		Low:           lowCount,
		Passed:        0,
	}

	return findings, summary
}

// getBasicFindings returns basic findings when Docker analysis fails
func (h *SecurityHandler) getBasicFindings() []Finding {
	return []Finding{
		{
			ID:            "finding-1",
			Category:      "System Security",
			Severity:      "MEDIUM",
			Description:   "Unable to analyze containers - Docker connection failed",
			Recommendation: "Ensure Docker daemon is running and accessible",
			Status:        "OPEN",
		},
		{
			ID:            "finding-2",
			Category:      "Network Security",
			Severity:      "HIGH",
			Description:   "Container network security assessment required",
			Recommendation: "Review and restrict unnecessary port mappings, implement network policies",
			Status:        "OPEN",
		},
		{
			ID:            "finding-3",
			Category:      "Image Security",
			Severity:      "HIGH",
			Description:   "Container image security assessment required",
			Recommendation: "Regularly update base images, scan for vulnerabilities",
			Status:        "OPEN",
		},
	}
} 