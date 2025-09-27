package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"dockscope/db"
)

type EmailAlertHandler struct {
	db *sql.DB
}

func NewEmailAlertHandler(db *sql.DB) *EmailAlertHandler {
	return &EmailAlertHandler{db: db}
}

// EmailAlertEvent represents an alert that has been triggered for email notifications
type EmailAlertEvent struct {
	ID          string                 `json:"id"`
	RuleID      string                 `json:"rule_id"`
	Type        string                 `json:"type"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Severity    string                 `json:"severity"`
	ContainerID string                 `json:"container_id"`
	ContainerName string               `json:"container_name"`
	Value       float64                `json:"value"`
	Threshold   float64                `json:"threshold"`
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// SendEmailAlert sends an email alert when an alert rule is triggered
func (h *EmailAlertHandler) SendEmailAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var alertEvent EmailAlertEvent
	if err := json.NewDecoder(r.Body).Decode(&alertEvent); err != nil {
		log.Printf("[EMAIL] Invalid request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get the alert rule to check for email notifications
	alertRules, err := dbService.GetAlertRules("", "")
	if err != nil {
		log.Printf("[EMAIL] Failed to load alert rules: %v", err)
		http.Error(w, "Failed to load alert rules", http.StatusInternalServerError)
		return
	}

	// Find the matching alert rule
	var matchingRule *db.AlertRule
	ruleIDInt, err := strconv.Atoi(alertEvent.RuleID)
	if err != nil {
		log.Printf("[EMAIL] Invalid rule ID: %s", alertEvent.RuleID)
		http.Error(w, "Invalid rule ID", http.StatusBadRequest)
		return
	}
	
	for _, rule := range alertRules {
		if rule.ID == ruleIDInt {
			matchingRule = &rule
			break
		}
	}

	if matchingRule == nil {
		log.Printf("[EMAIL] Alert rule not found: %s", alertEvent.RuleID)
		http.Error(w, "Alert rule not found", http.StatusNotFound)
		return
	}

	// Check if email notifications are enabled for this rule
	var emailAddr string
	if matchingRule.NotificationChannels != "" {
		var notificationChannels map[string]string
		if err := json.Unmarshal([]byte(matchingRule.NotificationChannels), &notificationChannels); err == nil {
			emailAddr = notificationChannels["email"]
		}
	}
	
	if emailAddr == "" {
		log.Printf("[EMAIL] No email configured for alert rule: %s", alertEvent.RuleID)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "No email notifications configured for this alert rule"}`))
		return
	}

	// Get SMTP settings from database
	smtpSettings, err := dbService.LoadSmtpSettings()
	if err != nil {
		log.Printf("[EMAIL] Failed to load SMTP settings: %v", err)
		http.Error(w, "Failed to load SMTP settings", http.StatusInternalServerError)
		return
	}

	if !smtpSettings.Enabled {
		log.Printf("[EMAIL] SMTP is not enabled")
		http.Error(w, "SMTP is not enabled", http.StatusBadRequest)
		return
	}

	// Create email content
	subject := fmt.Sprintf("[DockScope Alert] %s", alertEvent.Title)
	body := h.createEmailBody(alertEvent, matchingRule)

	// Send email
	smtpHandler := NewSmtpHandler(h.db)
	err = smtpHandler.SendEmail([]string{emailAddr}, subject, body)
	if err != nil {
		log.Printf("[EMAIL] Failed to send email alert: %v", err)
		http.Error(w, fmt.Sprintf("Failed to send email alert: %v", err), http.StatusInternalServerError)
		return
	}

	// Log the alert event (commented out due to missing db.Activity type)
	// activity := db.Activity{
	// 	ID:          fmt.Sprintf("alert_%d", time.Now().Unix()),
	// 	Type:        "alert_triggered",
	// 	Title:       alertEvent.Title,
	// 	Description: alertEvent.Description,
	// 	Timestamp:   time.Now(),
	// 	ContainerID: alertEvent.ContainerID,
	// 	Severity:    alertEvent.Severity,
	// 	Metadata: map[string]interface{}{
	// 		"rule_id":    alertEvent.RuleID,
	// 		"value":      alertEvent.Value,
	// 		"threshold":  alertEvent.Threshold,
	// 		"email_sent": true,
	// 	},
	// }

	// if err := dbService.SaveActivity(activity); err != nil {
	// 	log.Printf("[EMAIL] Failed to save activity: %v", err)
	// }

	log.Printf("[EMAIL] Email alert sent successfully to %s", emailAddr)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Email alert sent successfully",
		"email":   emailAddr,
	})
}

// createEmailBody creates the HTML email body for the alert
func (h *EmailAlertHandler) createEmailBody(event EmailAlertEvent, rule *db.AlertRule) string {
	severityColor := "#dc2626" // red
	severityText := "CRITICAL"
	if event.Severity == "warning" {
		severityColor = "#ea580c" // orange
		severityText = "WARNING"
	} else if event.Severity == "info" {
		severityColor = "#2563eb" // blue
		severityText = "INFO"
	}

	html := fmt.Sprintf(`
<html>
<head>
    <meta http-equiv="Content-Type" content="text/html; charset=UTF-8">
    <title>DockScope Alert</title>
</head>
<body style="font-family: Arial, Helvetica, sans-serif; margin: 0; padding: 20px; background-color: #f4f4f4;">
    <table width="100%%" cellpadding="0" cellspacing="0" style="max-width: 600px; margin: 0 auto; background-color: white; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 10px rgba(0,0,0,0.1);">
        <!-- Header -->
        <tr>
            <td style="background-color: %s; color: white; padding: 20px; text-align: center;">
                <h1 style="margin: 0; font-size: 24px; font-weight: bold;">🚨 DockScope Alert</h1>
                <p style="margin: 10px 0 0 0; font-size: 16px; font-weight: bold;">%s</p>
            </td>
        </tr>
        
        <!-- Content -->
        <tr>
            <td style="padding: 20px;">
                <!-- Alert Info -->
                <div style="background-color: #f8f9fa; padding: 15px; border-radius: 5px; margin-bottom: 15px; border-left: 4px solid %s;">
                    <h2 style="margin: 0 0 10px 0; color: #1f2937; font-size: 18px;">%s</h2>
                    <p style="margin: 0; color: #6b7280; font-size: 14px;">%s</p>
                </div>
                
                <!-- Alert Details -->
                <div style="background-color: #f8f9fa; padding: 15px; border-radius: 5px; margin-bottom: 15px;">
                    <h3 style="margin: 0 0 10px 0; color: #1f2937; font-size: 16px;">Alert Details</h3>
                    <table width="100%%" cellpadding="5" cellspacing="0">
                        <tr>
                            <td style="font-weight: bold; color: #374151; width: 40%%;">Container:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Current Value:</td>
                            <td style="color: #1f2937; font-weight: bold;">%.2f</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Threshold:</td>
                            <td style="color: #1f2937;">%.2f</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: %s;">Severity:</td>
                            <td style="color: %s; font-weight: bold;">%s</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Time:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                    </table>
                </div>
                
                <!-- Alert Rule -->
                <div style="background-color: #f8f9fa; padding: 15px; border-radius: 5px;">
                    <h3 style="margin: 0 0 10px 0; color: #1f2937; font-size: 16px;">Alert Rule</h3>
                    <table width="100%%" cellpadding="5" cellspacing="0">
                        <tr>
                            <td style="font-weight: bold; color: #374151; width: 40%%;">Rule Name:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Type:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Status:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                    </table>
                </div>
            </td>
        </tr>
        
        <!-- Footer -->
        <tr>
            <td style="background-color: #f9fafb; padding: 15px; text-align: center;">
                <p style="margin: 0; color: #6b7280; font-size: 12px;">This alert was sent by DockScope monitoring system</p>
                <p style="margin: 5px 0 0 0; color: #9ca3af; font-size: 11px;">Time: %s</p>
            </td>
        </tr>
    </table>
</body>
</html>
`, 
		severityColor,
		severityText,
		severityColor,
		event.Title,
		event.Description,
		event.ContainerName,
		event.Value,
		event.Threshold,
		severityColor,
		severityColor,
		severityText,
		event.Timestamp.Format("2006-01-02 15:04:05"),
		rule.Name,
		rule.MetricType,
		func() string { if rule.Enabled { return "Active" } else { return "Inactive" } }(),
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return html
}

// TriggerAlert manually triggers an alert for testing
func (h *EmailAlertHandler) TriggerAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var testAlert EmailAlertEvent
	if err := json.NewDecoder(r.Body).Decode(&testAlert); err != nil {
		log.Printf("[EMAIL] Invalid test alert body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Set default values if not provided
	if testAlert.Timestamp.IsZero() {
		testAlert.Timestamp = time.Now()
	}
	if testAlert.Severity == "" {
		testAlert.Severity = "critical"
	}

	// Create a new request body with the test alert data
	alertJSON, err := json.Marshal(testAlert)
	if err != nil {
		log.Printf("[EMAIL] Failed to marshal test alert: %v", err)
		http.Error(w, "Failed to marshal test alert", http.StatusInternalServerError)
		return
	}

	// Create a new request with the proper body
	newReq, err := http.NewRequest("POST", "/alerts/email", bytes.NewBuffer(alertJSON))
	if err != nil {
		log.Printf("[EMAIL] Failed to create test request: %v", err)
		http.Error(w, "Failed to create test request", http.StatusInternalServerError)
		return
	}
	newReq.Header.Set("Content-Type", "application/json")

	// Call the email alert handler with the new request
	h.SendEmailAlert(w, newReq)
} 