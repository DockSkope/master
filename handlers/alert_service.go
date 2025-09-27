package handlers

import (
	"fmt"
	"log"
	"time"

	"dockscope/db"
)

// AlertService handles real-time alert monitoring and notifications
type AlertService struct {
	dbService *db.DatabaseService
	lastCheck time.Time
}

// AlertThreshold represents alert thresholds for different metrics
type AlertThreshold struct {
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryPercent float64 `json:"memory_percent"`
	RestartCount  int     `json:"restart_count"`
	DiskPercent   float64 `json:"disk_percent"`
}

// ContainerAlert represents an alert for a specific container
type ContainerAlert struct {
	ContainerID   string    `json:"container_id"`
	ContainerName string    `json:"container_name"`
	HostID        string    `json:"host_id"`
	AlertType     string    `json:"alert_type"`
	Severity      string    `json:"severity"`
	Message       string    `json:"message"`
	Value         float64   `json:"value"`
	Threshold     float64   `json:"threshold"`
	Timestamp     time.Time `json:"timestamp"`
}

// Default alert thresholds
var defaultThresholds = AlertThreshold{
	CPUPercent:    80.0,
	MemoryPercent: 80.0,
	RestartCount:  5,
	DiskPercent:   90.0,
}

// NewAlertService creates a new alert service
func NewAlertService(dbService *db.DatabaseService) *AlertService {
	return &AlertService{
		dbService: dbService,
		lastCheck: time.Now(),
	}
}

// CheckContainerAlerts checks all containers for alert conditions
func (as *AlertService) CheckContainerAlerts(containers []db.ContainerDB, containerMetrics map[string]interface{}) []ContainerAlert {
	var alerts []ContainerAlert
	
	for _, container := range containers {
		// For now, we'll create a simple test alert for demonstration
		// In a real implementation, you would check actual metrics
		alerts = append(alerts, ContainerAlert{
			ContainerID:   container.ContainerID,
			ContainerName: container.Name,
			HostID:        container.HostID,
			AlertType:     "test_alert",
			Severity:      "warning",
			Message:       fmt.Sprintf("Test alert for container %s", container.Name),
			Value:         85.0,
			Threshold:     80.0,
			Timestamp:     time.Now(),
		})
	}
	
	return alerts
}

// SendAlertNotifications sends notifications for triggered alerts
func (as *AlertService) SendAlertNotifications(alerts []ContainerAlert) error {
	for _, alert := range alerts {
		// Create alert rule for notification
		alertRule := db.AlertRule{
			ID:           0, // Will be set by database
			Name:         fmt.Sprintf("Auto-generated alert for %s", alert.ContainerName),
			Description:  alert.Message,
			HostID:       alert.HostID,
			ContainerID:  alert.ContainerID,
			MetricType:   alert.AlertType,
			Condition:    fmt.Sprintf("%s > %.1f", alert.AlertType, alert.Threshold),
			Threshold:    &alert.Threshold,
			Operator:     ">",
			Duration:     "1m",
			Severity:     alert.Severity,
			Enabled:      true,
			NotificationChannels: `{"email": "ranawatapplication@gmail.com"}`,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		
		// Send notification using existing infrastructure
		message := fmt.Sprintf("Container %s: %s", alert.ContainerName, alert.Message)
		sendAlert(alertRule, message)
		
		// Log the alert
		log.Printf("[ALERT SERVICE] %s - %s: %s", alert.Severity, alert.ContainerName, alert.Message)
	}
	
	return nil
}

// ProcessAlerts is the main method to check and process alerts
func (as *AlertService) ProcessAlerts() error {
	// Get all containers from master host
	containers, err := as.dbService.LoadContainers("master")
	if err != nil {
		return fmt.Errorf("failed to get containers: %v", err)
	}
	
	// Get container metrics (this would need to be implemented)
	// For now, we'll use a placeholder
	containerMetrics := make(map[string]interface{})
	
	// Check for alerts
	alerts := as.CheckContainerAlerts(containers, containerMetrics)
	
	// Send notifications if there are alerts
	if len(alerts) > 0 {
		err := as.SendAlertNotifications(alerts)
		if err != nil {
			return fmt.Errorf("failed to send notifications: %v", err)
		}
	}
	
	as.lastCheck = time.Now()
	return nil
}

// GetAlertStatus returns the current alert status for the frontend
func (as *AlertService) GetAlertStatus() map[string]interface{} {
	// This would return current alert status
	// For now, return a placeholder
	return map[string]interface{}{
		"last_check": as.lastCheck,
		"status":     "monitoring",
		"alerts":     []ContainerAlert{},
	}
}

// TriggerTestAlert sends a test alert for demonstration
func (as *AlertService) TriggerTestAlert() error {
	// Create test alert rule
	threshold := 80.0
	alertRule := db.AlertRule{
		ID:           999,
		Name:         "Test Alert",
		Description:  "Test alert for demonstration",
		HostID:       "master",
		ContainerID:  "test-container",
		MetricType:   "test_alert",
		Condition:    "test_alert > 80",
		Threshold:    &threshold,
		Operator:     ">",
		Duration:     "1m",
		Severity:     "warning",
		Enabled:      true,
		NotificationChannels: `{"email": "ranawatapplication@gmail.com"}`,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	
	// Send test notification
	message := "Test alert: This is a demonstration alert from DockScope monitoring system"
	sendAlert(alertRule, message)
	
	log.Printf("[ALERT SERVICE] Test alert sent successfully")
	return nil
}