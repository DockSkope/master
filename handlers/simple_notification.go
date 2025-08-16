package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
)

// SimpleNotificationPreferences represents basic notification preferences
type SimpleNotificationPreferences struct {
	EmailAlerts struct {
		Enabled    bool     `json:"enabled"`
		Recipients []string `json:"recipients"`
		AlertTypes struct {
			ContainerDown  bool `json:"containerDown"`
			HighCPU        bool `json:"highCpu"`
			HighMemory     bool `json:"highMemory"`
			SecurityBreach bool `json:"securityBreach"`
		} `json:"alertTypes"`
		Frequency string `json:"frequency"`
	} `json:"emailAlerts"`
}

const simplePrefsPath = "./data/notification_preferences.json"

func ensureDataDir() error {
    dir := filepath.Dir(simplePrefsPath)
    if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
        return os.MkdirAll(dir, 0o755)
    }
    return nil
}

func loadSimpleNotificationPreferences() (SimpleNotificationPreferences, error) {
    var prefs SimpleNotificationPreferences
    if _, err := os.Stat(simplePrefsPath); err == nil {
        data, err := os.ReadFile(simplePrefsPath)
        if err != nil {
            return prefs, err
        }
        if err := json.Unmarshal(data, &prefs); err != nil {
            return prefs, err
        }
        return prefs, nil
    }
    // default
    prefs.EmailAlerts.Enabled = true
    prefs.EmailAlerts.Recipients = []string{"admin@example.com"}
    prefs.EmailAlerts.AlertTypes.ContainerDown = true
    prefs.EmailAlerts.AlertTypes.HighCPU = true
    prefs.EmailAlerts.AlertTypes.HighMemory = true
    prefs.EmailAlerts.AlertTypes.SecurityBreach = true
    prefs.EmailAlerts.Frequency = "immediate"
    return prefs, nil
}

func saveSimpleNotificationPreferences(prefs SimpleNotificationPreferences) error {
    if err := ensureDataDir(); err != nil {
        return err
    }
    data, err := json.MarshalIndent(prefs, "", "  ")
    if err != nil {
        return err
    }
    return os.WriteFile(simplePrefsPath, data, 0o644)
}

// SimpleGetNotificationPreferencesHandler returns basic notification preferences
func SimpleGetNotificationPreferencesHandler(w http.ResponseWriter, r *http.Request) {
    preferences, _ := loadSimpleNotificationPreferences()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(preferences)
}

// SimpleSaveNotificationPreferencesHandler saves notification preferences to disk
func SimpleSaveNotificationPreferencesHandler(w http.ResponseWriter, r *http.Request) {
    var prefs SimpleNotificationPreferences
    if err := json.NewDecoder(r.Body).Decode(&prefs); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }
    if err := saveSimpleNotificationPreferences(prefs); err != nil {
        http.Error(w, "Failed to save preferences", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]any{"success": true})
}
// SimpleTestNotificationHandler tests email notifications
func SimpleTestNotificationHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Type    string                 `json:"type"`
		Settings map[string]interface{} `json:"settings"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if request.Type == "emailAlerts" {
		// Extract recipients
		recipients, ok := request.Settings["recipients"].([]interface{})
		if !ok || len(recipients) == 0 {
			http.Error(w, "No recipients specified", http.StatusBadRequest)
			return
		}

		// Send test email to each recipient
		for _, recipient := range recipients {
			if email, ok := recipient.(string); ok {
				err := SendHTMLEmailNotification(
					email,
					"[DockScope Test] Email Notification Test",
					createTestHTMLEmail("This is a test notification from DockScope."),
				)
				if err != nil {
					http.Error(w, "Failed to send test email", http.StatusInternalServerError)
					return
				}
			}
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Test notification sent successfully"))
	} else {
		http.Error(w, "Unknown notification type", http.StatusBadRequest)
	}
} 