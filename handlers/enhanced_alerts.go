package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// EnhancedAlert represents an enhanced alert with multiple channels
type EnhancedAlert struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Threshold   float64   `json:"threshold"`
	Status      string    `json:"status"`
	Channels    []string  `json:"channels"`
	Escalation  string    `json:"escalation"`
	Acknowledged bool     `json:"acknowledged"`
	LastTriggered *time.Time `json:"last_triggered"`
	TriggeredCount int     `json:"triggered_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// EnhancedAlertEvent represents an enhanced alert event
type EnhancedAlertEvent struct {
	ID        string    `json:"id"`
	AlertID   string    `json:"alert_id"`
	Message   string    `json:"message"`
	Severity  string    `json:"severity"`
	Timestamp time.Time `json:"timestamp"`
	Status    string    `json:"status"`
	Channels  []string  `json:"channels"`
}

// NotificationChannel represents a notification channel configuration
type NotificationChannel struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	Name     string            `json:"name"`
	Config   map[string]string `json:"config"`
	Enabled  bool              `json:"enabled"`
	CreatedAt time.Time        `json:"created_at"`
}

// SlackConfig represents Slack webhook configuration
type SlackConfig struct {
	WebhookURL string `json:"webhook_url"`
	Channel    string `json:"channel"`
	Username   string `json:"username"`
	IconEmoji  string `json:"icon_emoji"`
}

// TeamsConfig represents Microsoft Teams webhook configuration
type TeamsConfig struct {
	WebhookURL string `json:"webhook_url"`
	Channel    string `json:"channel"`
}

// EmailConfig represents email configuration
type EmailConfig struct {
	SMTPHost     string   `json:"smtp_host"`
	SMTPPort     int      `json:"smtp_port"`
	Username     string   `json:"username"`
	Password     string   `json:"password"`
	FromAddress  string   `json:"from_address"`
	ToAddresses  []string `json:"to_addresses"`
	Template     string   `json:"template"`
}

// EnhancedAlertHandler handles enhanced alerting functionality
type EnhancedAlertHandler struct {
	db *sql.DB
}

// NewEnhancedAlertHandler creates a new enhanced alert handler
func NewEnhancedAlertHandler(db *sql.DB) *EnhancedAlertHandler {
	return &EnhancedAlertHandler{db: db}
}

// CreateAlert creates a new enhanced alert
func (h *EnhancedAlertHandler) CreateAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var alert EnhancedAlert
	if err := json.NewDecoder(r.Body).Decode(&alert); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	alert.ID = fmt.Sprintf("alert-%d", time.Now().Unix())
	alert.CreatedAt = time.Now()
	alert.UpdatedAt = time.Now()
	alert.Status = "active"
	alert.Acknowledged = false
	alert.TriggeredCount = 0

	// Save to database
	channelsJSON, _ := json.Marshal(alert.Channels)
	_, err := h.db.Exec(`
		INSERT INTO enhanced_alerts (id, name, type, threshold, status, channels, escalation, acknowledged, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, alert.ID, alert.Name, alert.Type, alert.Threshold, alert.Status, string(channelsJSON), alert.Escalation, alert.Acknowledged, alert.CreatedAt, alert.UpdatedAt)

	if err != nil {
		http.Error(w, "Failed to create alert", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alert)
}

// GetAlerts returns all enhanced alerts
func (h *EnhancedAlertHandler) GetAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := h.db.Query(`
		SELECT id, name, type, threshold, status, channels, escalation, acknowledged, last_triggered, triggered_count, created_at, updated_at
		FROM enhanced_alerts
		ORDER BY created_at DESC
	`)
	if err != nil {
		http.Error(w, "Failed to fetch alerts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var alerts []EnhancedAlert
	for rows.Next() {
		var alert EnhancedAlert
		var channelsJSON string
		var lastTriggered sql.NullTime
		
		err := rows.Scan(&alert.ID, &alert.Name, &alert.Type, &alert.Threshold, &alert.Status, &channelsJSON, &alert.Escalation, &alert.Acknowledged, &lastTriggered, &alert.TriggeredCount, &alert.CreatedAt, &alert.UpdatedAt)
		if err != nil {
			continue
		}

		json.Unmarshal([]byte(channelsJSON), &alert.Channels)
		if lastTriggered.Valid {
			alert.LastTriggered = &lastTriggered.Time
		}

		alerts = append(alerts, alert)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alerts)
}

// UpdateAlert updates an enhanced alert
func (h *EnhancedAlertHandler) UpdateAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var alert EnhancedAlert
	if err := json.NewDecoder(r.Body).Decode(&alert); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	alert.UpdatedAt = time.Now()
	channelsJSON, _ := json.Marshal(alert.Channels)

	_, err := h.db.Exec(`
		UPDATE enhanced_alerts 
		SET name = ?, type = ?, threshold = ?, status = ?, channels = ?, escalation = ?, acknowledged = ?, updated_at = ?
		WHERE id = ?
	`, alert.Name, alert.Type, alert.Threshold, alert.Status, string(channelsJSON), alert.Escalation, alert.Acknowledged, alert.UpdatedAt, alert.ID)

	if err != nil {
		http.Error(w, "Failed to update alert", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alert)
}

// DeleteAlert deletes an enhanced alert
func (h *EnhancedAlertHandler) DeleteAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	alertID := r.URL.Query().Get("id")
	if alertID == "" {
		http.Error(w, "Alert ID required", http.StatusBadRequest)
		return
	}

	_, err := h.db.Exec("DELETE FROM enhanced_alerts WHERE id = ?", alertID)
	if err != nil {
		http.Error(w, "Failed to delete alert", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// AcknowledgeAlert acknowledges an alert
func (h *EnhancedAlertHandler) AcknowledgeAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		AlertID string `json:"alert_id"`
		Acknowledged bool `json:"acknowledged"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	_, err := h.db.Exec("UPDATE enhanced_alerts SET acknowledged = ? WHERE id = ?", req.Acknowledged, req.AlertID)
	if err != nil {
		http.Error(w, "Failed to acknowledge alert", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// SendNotification sends a notification through configured channels
func (h *EnhancedAlertHandler) SendNotification(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		AlertID   string   `json:"alert_id"`
		Message   string   `json:"message"`
		Severity  string   `json:"severity"`
		Channels  []string `json:"channels"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Create alert event
	event := EnhancedAlertEvent{
		ID:        fmt.Sprintf("event-%d", time.Now().Unix()),
		AlertID:   req.AlertID,
		Message:   req.Message,
		Severity:  req.Severity,
		Timestamp: time.Now(),
		Status:    "sent",
		Channels:  req.Channels,
	}

	// Save event to database
	channelsJSON, _ := json.Marshal(event.Channels)
	_, err := h.db.Exec(`
		INSERT INTO alert_events (id, alert_id, message, severity, timestamp, status, channels)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, event.ID, event.AlertID, event.Message, event.Severity, event.Timestamp, event.Status, string(channelsJSON))

	if err != nil {
		http.Error(w, "Failed to save event", http.StatusInternalServerError)
		return
	}

	// Send notifications through channels
	for _, channel := range req.Channels {
		switch channel {
		case "slack":
			h.sendSlackNotification(event)
		case "teams":
			h.sendTeamsNotification(event)
		case "email":
			h.sendEmailNotification(event)
		case "webhook":
			h.sendWebhookNotification(event)
		}
	}

	// Update alert triggered count
	h.db.Exec("UPDATE enhanced_alerts SET triggered_count = triggered_count + 1, last_triggered = ? WHERE id = ?", time.Now(), req.AlertID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(event)
}

// sendSlackNotification sends a notification to Slack
func (h *EnhancedAlertHandler) sendSlackNotification(event EnhancedAlertEvent) {
	// Mock Slack notification
	payload := map[string]interface{}{
		"text": fmt.Sprintf("🚨 *Alert: %s*\n%s\nSeverity: %s\nTime: %s", 
			event.AlertID, event.Message, event.Severity, event.Timestamp.Format("2006-01-02 15:04:05")),
		"channel": "#alerts",
		"username": "DockScope Bot",
		"icon_emoji": ":warning:",
	}

	// In real implementation, send HTTP POST to Slack webhook
	fmt.Printf("Slack notification sent: %+v\n", payload)
}

// sendTeamsNotification sends a notification to Microsoft Teams
func (h *EnhancedAlertHandler) sendTeamsNotification(event EnhancedAlertEvent) {
	// Mock Teams notification
	payload := map[string]interface{}{
		"@type": "MessageCard",
		"@context": "http://schema.org/extensions",
		"themeColor": "0076D7",
		"summary": "DockScope Alert",
		"sections": []map[string]interface{}{
			{
				"activityTitle": "🚨 Alert Triggered",
				"activitySubtitle": event.Timestamp.Format("2006-01-02 15:04:05"),
				"facts": []map[string]string{
					{"name": "Alert ID", "value": event.AlertID},
					{"name": "Severity", "value": event.Severity},
					{"name": "Message", "value": event.Message},
				},
			},
		},
	}

	// In real implementation, send HTTP POST to Teams webhook
	fmt.Printf("Teams notification sent: %+v\n", payload)
}

// sendEmailNotification sends an email notification
func (h *EnhancedAlertHandler) sendEmailNotification(event EnhancedAlertEvent) {
	// Mock email notification
	subject := fmt.Sprintf("DockScope Alert: %s", event.AlertID)
	body := fmt.Sprintf(`
Alert Details:
- Alert ID: %s
- Severity: %s
- Message: %s
- Time: %s

This is an automated notification from DockScope.
	`, event.AlertID, event.Severity, event.Message, event.Timestamp.Format("2006-01-02 15:04:05"))

	// In real implementation, send email via SMTP
	fmt.Printf("Email notification sent:\nSubject: %s\nBody: %s\n", subject, body)
}

// sendWebhookNotification sends a webhook notification
func (h *EnhancedAlertHandler) sendWebhookNotification(event EnhancedAlertEvent) {
	// Mock webhook notification
	payload := map[string]interface{}{
		"alert_id": event.AlertID,
		"message": event.Message,
		"severity": event.Severity,
		"timestamp": event.Timestamp,
		"source": "dockscope",
	}

	// In real implementation, send HTTP POST to configured webhook URL
	fmt.Printf("Webhook notification sent: %+v\n", payload)
}

// GetAlertEvents returns alert events
func (h *EnhancedAlertHandler) GetAlertEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := h.db.Query(`
		SELECT id, alert_id, message, severity, timestamp, status, channels
		FROM alert_events
		ORDER BY timestamp DESC
		LIMIT 100
	`)
	if err != nil {
		http.Error(w, "Failed to fetch events", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var events []EnhancedAlertEvent
	for rows.Next() {
		var event EnhancedAlertEvent
		var channelsJSON string
		
		err := rows.Scan(&event.ID, &event.AlertID, &event.Message, &event.Severity, &event.Timestamp, &event.Status, &channelsJSON)
		if err != nil {
			continue
		}

		json.Unmarshal([]byte(channelsJSON), &event.Channels)
		events = append(events, event)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

// CreateNotificationChannel creates a new notification channel
func (h *EnhancedAlertHandler) CreateNotificationChannel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var channel NotificationChannel
	if err := json.NewDecoder(r.Body).Decode(&channel); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	channel.ID = fmt.Sprintf("channel-%d", time.Now().Unix())
	channel.CreatedAt = time.Now()

	configJSON, _ := json.Marshal(channel.Config)
	_, err := h.db.Exec(`
		INSERT INTO notification_channels (id, type, name, config, enabled, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, channel.ID, channel.Type, channel.Name, string(configJSON), channel.Enabled, channel.CreatedAt)

	if err != nil {
		http.Error(w, "Failed to create channel", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(channel)
}

// GetNotificationChannels returns all notification channels
func (h *EnhancedAlertHandler) GetNotificationChannels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := h.db.Query(`
		SELECT id, type, name, config, enabled, created_at
		FROM notification_channels
		ORDER BY created_at DESC
	`)
	if err != nil {
		http.Error(w, "Failed to fetch channels", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var channels []NotificationChannel
	for rows.Next() {
		var channel NotificationChannel
		var configJSON string
		
		err := rows.Scan(&channel.ID, &channel.Type, &channel.Name, &configJSON, &channel.Enabled, &channel.CreatedAt)
		if err != nil {
			continue
		}

		json.Unmarshal([]byte(configJSON), &channel.Config)
		channels = append(channels, channel)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(channels)
} 