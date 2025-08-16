package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"bytes"
)

// NotificationPreferences represents user notification preferences
type NotificationPreferences struct {
	EmailAlerts EmailAlertPreferences `json:"emailAlerts"`
	Slack       SlackPreferences      `json:"slack"`
	Teams       TeamsPreferences      `json:"teams"`
}

// EmailAlertPreferences represents email alert configuration
type EmailAlertPreferences struct {
	Enabled    bool     `json:"enabled"`
	Recipients []string `json:"recipients"`
	AlertTypes struct {
		ContainerDown  bool `json:"containerDown"`
		HighCPU        bool `json:"highCpu"`
		HighMemory     bool `json:"highMemory"`
		SecurityBreach bool `json:"securityBreach"`
	} `json:"alertTypes"`
	Frequency string `json:"frequency"`
	QuietHours struct {
		Enabled bool   `json:"enabled"`
		Start   string `json:"start"`
		End     string `json:"end"`
	} `json:"quietHours"`
}

// SlackPreferences represents Slack integration configuration
type SlackPreferences struct {
	Enabled    bool   `json:"enabled"`
	WebhookURL string `json:"webhookUrl"`
	Channel    string `json:"channel"`
	AlertTypes struct {
		ContainerDown  bool `json:"containerDown"`
		HighCPU        bool `json:"highCpu"`
		HighMemory     bool `json:"highMemory"`
		SecurityBreach bool `json:"securityBreach"`
	} `json:"alertTypes"`
}

// TeamsPreferences represents Teams integration configuration
type TeamsPreferences struct {
	Enabled    bool   `json:"enabled"`
	WebhookURL string `json:"webhookUrl"`
	Channel    string `json:"channel"`
	AlertTypes struct {
		ContainerDown  bool `json:"containerDown"`
		HighCPU        bool `json:"highCpu"`
		HighMemory     bool `json:"highMemory"`
		SecurityBreach bool `json:"securityBreach"`
	} `json:"alertTypes"`
}

// GetNotificationPreferencesHandler returns current notification preferences
func GetNotificationPreferencesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	preferences, err := LoadNotificationPreferences()
	if err != nil {
		log.Printf("[ERROR] Failed to load notification preferences: %v", err)
		http.Error(w, "Failed to load preferences", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(preferences)
}

// SaveNotificationPreferencesHandler saves notification preferences
func SaveNotificationPreferencesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var preferences NotificationPreferences
	if err := json.NewDecoder(r.Body).Decode(&preferences); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := SaveNotificationPreferences(preferences); err != nil {
		log.Printf("[ERROR] Failed to save notification preferences: %v", err)
		http.Error(w, "Failed to save preferences", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Notification preferences saved successfully"))
}

// TestNotificationHandler tests notification channels
func TestNotificationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		Type    string                 `json:"type"`
		Settings map[string]interface{} `json:"settings"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Send test notification based on type
	switch request.Type {
	case "emailAlerts":
		err := sendTestEmailNotification(request.Settings)
		if err != nil {
			log.Printf("[ERROR] Failed to send test email: %v", err)
			http.Error(w, "Failed to send test email", http.StatusInternalServerError)
			return
		}
	case "slack":
		err := sendTestSlackNotification(request.Settings)
		if err != nil {
			log.Printf("[ERROR] Failed to send test Slack notification: %v", err)
			http.Error(w, "Failed to send test Slack notification", http.StatusInternalServerError)
			return
		}
	case "teams":
		err := sendTestTeamsNotification(request.Settings)
		if err != nil {
			log.Printf("[ERROR] Failed to send test Teams notification: %v", err)
			http.Error(w, "Failed to send test Teams notification", http.StatusInternalServerError)
			return
		}
	default:
		http.Error(w, "Unknown notification type", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Test notification sent successfully"))
}

// LoadNotificationPreferences loads preferences from file
func LoadNotificationPreferences() (*NotificationPreferences, error) {
	// Try to load from file first
	filePath := "./data/notification_preferences.json"
	
	if _, err := os.Stat(filePath); err == nil {
		// File exists, load from it
		data, err := os.ReadFile(filePath)
		if err != nil {
			log.Printf("[WARN] Failed to read preferences file: %v", err)
		} else {
			var preferences NotificationPreferences
			if err := json.Unmarshal(data, &preferences); err != nil {
				log.Printf("[WARN] Failed to parse preferences file: %v", err)
			} else {
				return &preferences, nil
			}
		}
	}

	// Return default preferences if file doesn't exist or is invalid
	preferences := &NotificationPreferences{
		EmailAlerts: EmailAlertPreferences{
			Enabled:    true,
			Recipients: []string{"admin@example.com"},
			AlertTypes: struct {
				ContainerDown  bool `json:"containerDown"`
				HighCPU        bool `json:"highCpu"`
				HighMemory     bool `json:"highMemory"`
				SecurityBreach bool `json:"securityBreach"`
			}{
				ContainerDown:  true,
				HighCPU:        true,
				HighMemory:     true,
				SecurityBreach: true,
			},
			Frequency: "immediate",
			QuietHours: struct {
				Enabled bool   `json:"enabled"`
				Start   string `json:"start"`
				End     string `json:"end"`
			}{
				Enabled: false,
				Start:   "22:00",
				End:     "08:00",
			},
		},
		Slack: SlackPreferences{
			Enabled:    false,
			WebhookURL: "",
			Channel:    "#alerts",
			AlertTypes: struct {
				ContainerDown  bool `json:"containerDown"`
				HighCPU        bool `json:"highCpu"`
				HighMemory     bool `json:"highMemory"`
				SecurityBreach bool `json:"securityBreach"`
			}{
				ContainerDown:  true,
				HighCPU:        true,
				HighMemory:     true,
				SecurityBreach: true,
			},
		},
		Teams: TeamsPreferences{
			Enabled:    false,
			WebhookURL: "",
			Channel:    "General",
			AlertTypes: struct {
				ContainerDown  bool `json:"containerDown"`
				HighCPU        bool `json:"highCpu"`
				HighMemory     bool `json:"highMemory"`
				SecurityBreach bool `json:"securityBreach"`
			}{
				ContainerDown:  true,
				HighCPU:        true,
				HighMemory:     true,
				SecurityBreach: true,
			},
		},
	}

	return preferences, nil
}

// SaveNotificationPreferences saves preferences to file
func SaveNotificationPreferences(preferences NotificationPreferences) error {
	// Ensure data directory exists
	if err := os.MkdirAll("./data", 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	// Save to file
	filePath := "./data/notification_preferences.json"
	data, err := json.MarshalIndent(preferences, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal preferences: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write preferences file: %w", err)
	}

	log.Printf("[INFO] Notification preferences saved successfully")
	return nil
}

// sendTestEmailNotification sends a test email notification
func sendTestEmailNotification(settings map[string]interface{}) error {
	// Extract recipients from settings
	recipients, ok := settings["recipients"].([]interface{})
	if !ok || len(recipients) == 0 {
		return fmt.Errorf("no recipients specified")
	}

	// Convert to string slice
	var emailRecipients []string
	for _, recipient := range recipients {
		if email, ok := recipient.(string); ok {
			emailRecipients = append(emailRecipients, email)
		}
	}

	// Send test email
	testMessage := "This is a test notification from DockScope. If you receive this, your email notification system is working correctly."
	
	for _, recipient := range emailRecipients {
		err := SendHTMLEmailNotification(
			recipient,
			"[DockScope Test] Email Notification Test",
			createTestHTMLEmail(testMessage),
		)
		if err != nil {
			log.Printf("[ERROR] Failed to send test email to %s: %v", recipient, err)
			return err
		}
		log.Printf("[INFO] Test email sent successfully to %s", recipient)
	}

	return nil
}

// sendTestSlackNotification sends a test Slack notification
func sendTestSlackNotification(settings map[string]interface{}) error {
	webhookURL, ok := settings["webhookUrl"].(string)
	if !ok || webhookURL == "" {
		return fmt.Errorf("no webhook URL specified")
	}

	testMessage := "This is a test notification from DockScope. If you receive this, your Slack integration is working correctly."
	
	// Create test Slack message
	attachment := Attachment{
		Color:     "good",
		Title:     "DockScope Test Notification",
		Text:      testMessage,
		Timestamp: time.Now().Unix(),
		Fields: []Field{
			{
				Title: "Status",
				Value: "Test Successful",
				Short: true,
			},
			{
				Title: "Time",
				Value: time.Now().Format("2006-01-02 15:04:05"),
				Short: true,
			},
		},
	}

	slackMessage := SlackMessage{
		Attachments: []Attachment{attachment},
	}

	// Send to Slack
	jsonData, err := json.Marshal(slackMessage)
	if err != nil {
		return fmt.Errorf("failed to marshal Slack message: %w", err)
	}

	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send Slack notification: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Slack webhook returned error: %s - %s", resp.Status, string(body))
	}

	log.Printf("[INFO] Test Slack notification sent successfully")
	return nil
}

// sendTestTeamsNotification sends a test Teams notification
func sendTestTeamsNotification(settings map[string]interface{}) error {
	webhookURL, ok := settings["webhookUrl"].(string)
	if !ok || webhookURL == "" {
		return fmt.Errorf("no webhook URL specified")
	}

	testMessage := "This is a test notification from DockScope. If you receive this, your Teams integration is working correctly."
	
	// Create Teams message (similar to Slack but with Teams format)
	teamsMessage := map[string]interface{}{
		"@type": "MessageCard",
		"@context": "http://schema.org/extensions",
		"themeColor": "0076D7",
		"summary": "DockScope Test Notification",
		"sections": []map[string]interface{}{
			{
				"activityTitle": "DockScope Test Notification",
				"activitySubtitle": time.Now().Format("2006-01-02 15:04:05"),
				"text": testMessage,
				"facts": []map[string]interface{}{
					{
						"name": "Status",
						"value": "Test Successful",
					},
					{
						"name": "Time",
						"value": time.Now().Format("2006-01-02 15:04:05"),
					},
				},
			},
		},
	}

	// Send to Teams
	jsonData, err := json.Marshal(teamsMessage)
	if err != nil {
		return fmt.Errorf("failed to marshal Teams message: %w", err)
	}

	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send Teams notification: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Teams webhook returned error: %s - %s", resp.Status, string(body))
	}

	log.Printf("[INFO] Test Teams notification sent successfully")
	return nil
}

// createTestHTMLEmail is defined in email.go to avoid duplicate definitions