package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"dockscope/db"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

// SlackMessage represents a Slack message payload
type SlackMessage struct {
	Text        string       `json:"text,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

// Attachment represents a Slack message attachment
type Attachment struct {
	Color     string   `json:"color,omitempty"`
	Title     string   `json:"title,omitempty"`
	Text      string   `json:"text,omitempty"`
	Fields    []Field  `json:"fields,omitempty"`
	Timestamp int64    `json:"ts,omitempty"`
}

// Field represents a field in a Slack attachment
type Field struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

// StartMonitoring starts background monitoring
func StartMonitoring() {
	go monitorLoop()
}

func monitorLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			checkAllAlerts()
		}
	}
}

func checkAllAlerts() {
	// Load alert rules from database
	rules, err := db.LoadAlertRules(dbInstance)
	if err != nil {
		log.Printf("Failed to load alert rules: %v", err)
		return
	}

	for _, rule := range rules {
		if rule.Status != "active" {
			continue
		}

		switch rule.Type {
		case "high_cpu", "high_memory":
			checkContainerResource(rule)
		}
	}
}

func checkContainerResource(rule db.AlertRule) {
	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv)
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
		return
	}
	defer cli.Close()

	stats, err := cli.ContainerStatsOneShot(ctx, rule.ContainerID)
	if err != nil {
		log.Printf("Failed to get container stats: %v", err)
		return
	}
	defer stats.Body.Close()

	var data container.StatsResponse
	if err := json.NewDecoder(stats.Body).Decode(&data); err != nil {
		log.Printf("Failed to decode stats: %v", err)
		return
	}

	var currentValue float64
	var message string

	switch rule.Type {
	case "high_cpu":
		currentValue = calculateCPUPercent(data)
		if currentValue > rule.Threshold {
			message = fmt.Sprintf("CPU usage %.2f%% exceeds threshold %.2f%%", currentValue, rule.Threshold)
		}
	case "high_memory":
		currentValue = float64(data.MemoryStats.Usage) / 1024 / 1024 // MB
		if currentValue > rule.Threshold {
			message = fmt.Sprintf("Memory usage %.2f MB exceeds threshold %.2f MB", currentValue, rule.Threshold)
		}
	}

	if message != "" {
		sendAlert(rule, message)
	}
}

func calculateCPUPercent(stats container.StatsResponse) float64 {
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage - stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage - stats.PreCPUStats.SystemUsage)

	if systemDelta > 0 && cpuDelta > 0 {
		return (cpuDelta / systemDelta) * float64(len(stats.CPUStats.CPUUsage.PercpuUsage)) * 100.0
	}
	return 0.0
}

func sendAlert(rule db.AlertRule, message string) {
	log.Printf("[ALERT] %s => %s", rule.ContainerID, message)

	// Load notification preferences
	preferences, err := LoadNotificationPreferences()
	if err != nil {
		log.Printf("[ERROR] Failed to load notification preferences: %v", err)
		// Fallback to old method
		sendAlertLegacy(rule, message)
		return
	}

	// Send email notifications based on preferences
	if preferences.EmailAlerts.Enabled && len(preferences.EmailAlerts.Recipients) > 0 {
		// Check if this alert type is enabled
		alertType := getAlertTypeFromRule(rule.Type)
		if isAlertTypeEnabled(preferences.EmailAlerts.AlertTypes, alertType) {
			// Send to all configured recipients
			for _, recipient := range preferences.EmailAlerts.Recipients {
				htmlBody := createHTMLAlertEmail(rule, message)
				err := SendHTMLEmailNotification(
					recipient,
					"[DockScope Alert] "+rule.Type,
					htmlBody,
				)
				if err != nil {
					log.Printf("Failed to send email alert to %s: %v", recipient, err)
				} else {
					log.Printf("Email alert sent successfully to %s", recipient)
				}
			}
		}
	}

	// Send Slack notifications if configured
	if preferences.Slack.Enabled && preferences.Slack.WebhookURL != "" {
		alertType := getAlertTypeFromRule(rule.Type)
		if isAlertTypeEnabled(preferences.Slack.AlertTypes, alertType) {
			sendSlackNotification(preferences.Slack.WebhookURL, message, rule)
		}
	}

	// Send Teams notifications if configured
	if preferences.Teams.Enabled && preferences.Teams.WebhookURL != "" {
		alertType := getAlertTypeFromRule(rule.Type)
		if isAlertTypeEnabled(preferences.Teams.AlertTypes, alertType) {
			sendTeamsNotification(preferences.Teams.WebhookURL, message, rule)
		}
	}
}

// sendAlertLegacy is the old method for backward compatibility
func sendAlertLegacy(rule db.AlertRule, message string) {
	if rule.SlackWebhook != "" {
		sendSlackNotification(rule.SlackWebhook, message, rule)
	}

	if rule.Email != "" {
		// Split email addresses by comma and send to each
		emails := strings.Split(rule.Email, ",")
		for _, email := range emails {
			email = strings.TrimSpace(email)
			if email != "" {
				// Create HTML email content
				htmlBody := createHTMLAlertEmail(rule, message)
				err := SendHTMLEmailNotification(
					email,
					"[DockScope Alert] "+rule.Type,
					htmlBody,
				)
				if err != nil {
					log.Printf("Failed to send email alert to %s: %v", email, err)
				} else {
					log.Printf("Email alert sent successfully to %s", email)
				}
			}
		}
	}
}

// sendSlackNotification sends a notification to Slack
func sendSlackNotification(webhookURL string, message string, rule db.AlertRule) {
	// Create Slack message with rich formatting
	attachment := Attachment{
		Color:     getSeverityColor(rule.Type),
		Title:     fmt.Sprintf("DockScope Alert: %s", rule.Type),
		Text:      message,
		Timestamp: time.Now().Unix(),
		Fields: []Field{
			{
				Title: "Container ID",
				Value: rule.ContainerID,
				Short: true,
			},
			{
				Title: "Threshold",
				Value: fmt.Sprintf("%.2f", rule.Threshold),
				Short: true,
			},
			{
				Title: "Alert Rule",
				Value: rule.Name,
				Short: false,
			},
		},
	}

	slackMessage := SlackMessage{
		Attachments: []Attachment{attachment},
	}

	// Convert to JSON
	jsonData, err := json.Marshal(slackMessage)
	if err != nil {
		log.Printf("Failed to marshal Slack message: %v", err)
		return
	}

	// Send HTTP POST request to Slack webhook
	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Failed to send Slack notification: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Slack webhook returned error: %s - %s", resp.Status, string(body))
		return
	}

	log.Printf("Slack notification sent successfully to %s", webhookURL)
}

// getSeverityColor returns the appropriate color for the alert type
func getSeverityColor(alertType string) string {
	switch alertType {
	case "high_cpu", "high_memory":
		return "danger" // Red
	default:
		return "good" // Green
	}
}

// sendEmailNotification sends an email notification
func sendEmailNotification(email string, message string) {
	log.Printf("[Email Alert] To: %s | Message: %s", email, message)
	// This function is already implemented in email.go
}

// getAlertTypeFromRule converts rule type to alert type
func getAlertTypeFromRule(ruleType string) string {
	switch ruleType {
	case "high_cpu":
		return "highCpu"
	case "high_memory":
		return "highMemory"
	case "container_down":
		return "containerDown"
	case "security_breach":
		return "securityBreach"
	default:
		return ruleType
	}
}

// isAlertTypeEnabled checks if an alert type is enabled in preferences
func isAlertTypeEnabled(alertTypes struct {
	ContainerDown  bool `json:"containerDown"`
	HighCPU        bool `json:"highCpu"`
	HighMemory     bool `json:"highMemory"`
	SecurityBreach bool `json:"securityBreach"`
}, alertType string) bool {
	switch alertType {
	case "containerDown":
		return alertTypes.ContainerDown
	case "highCpu":
		return alertTypes.HighCPU
	case "highMemory":
		return alertTypes.HighMemory
	case "securityBreach":
		return alertTypes.SecurityBreach
	default:
		return true // Default to enabled if type not found
	}
}

// sendTeamsNotification sends a notification to Microsoft Teams
func sendTeamsNotification(webhookURL string, message string, rule db.AlertRule) {
	// Create Teams message
	teamsMessage := map[string]interface{}{
		"@type": "MessageCard",
		"@context": "http://schema.org/extensions",
		"themeColor": getSeverityColor(rule.Type),
		"summary": fmt.Sprintf("DockScope Alert: %s", rule.Type),
		"sections": []map[string]interface{}{
			{
				"activityTitle": fmt.Sprintf("DockScope Alert: %s", rule.Type),
				"activitySubtitle": time.Now().Format("2006-01-02 15:04:05"),
				"text": message,
				"facts": []map[string]interface{}{
					{
						"name": "Container ID",
						"value": rule.ContainerID,
					},
					{
						"name": "Threshold",
						"value": fmt.Sprintf("%.2f", rule.Threshold),
					},
					{
						"name": "Alert Rule",
						"value": rule.Name,
					},
				},
			},
		},
	}

	// Send to Teams
	jsonData, err := json.Marshal(teamsMessage)
	if err != nil {
		log.Printf("Failed to marshal Teams message: %v", err)
		return
	}

	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Failed to send Teams notification: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Teams webhook returned error: %s - %s", resp.Status, string(body))
		return
	}

	log.Printf("Teams notification sent successfully to %s", webhookURL)
}
