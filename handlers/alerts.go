package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"dockscope/db"
	"dockscope/logger"
)

var dbInstance *sql.DB
var dbService *db.DatabaseService

// SetDB sets the database instance for alerts
func SetDB(db *sql.DB) {
	dbInstance = db
}

// SetDatabaseService sets the database service for handlers
func SetDatabaseService(service *db.DatabaseService) {
	dbService = service
}

// CreateAlertRuleHandler handles creation of new alert rules
func CreateAlertRuleHandler(w http.ResponseWriter, r *http.Request) {
	var rule db.AlertRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if rule.Name == "" || rule.MetricType == "" || rule.Condition == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Save to database
	if err := dbService.CreateAlertRule(&rule); err != nil {
		log.Printf("[ERROR] Failed to save alert rule: %v", err)
		http.Error(w, "Failed to save alert rule", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Alert rule created"))
}

// ListAlertRulesHandler returns current alert rules
func ListAlertRulesHandler(w http.ResponseWriter, r *http.Request) {
	if dbInstance == nil {
		log.Printf("[ERROR] Database instance is nil")
		http.Error(w, "Database not initialized", http.StatusInternalServerError)
		return
	}
	
	// Initialize empty rules array as default
	rules := []db.AlertRule{}
	
	// Try to get rules from database if dbService is available
	if dbService != nil {
		var err error
		rules, err = dbService.GetAlertRules("", "")
		if err != nil {
			log.Printf("[ERROR] Failed to load alert rules: %v", err)
			// Continue with empty array instead of failing
		}
		
		// Ensure we have a valid array
		if rules == nil {
			rules = []db.AlertRule{}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rules)
}

// UpdateAlertRuleHandler updates an existing alert rule
func UpdateAlertRuleHandler(w http.ResponseWriter, r *http.Request) {
	var rule db.AlertRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if rule.ID == 0 {
		http.Error(w, "Alert rule ID is required", http.StatusBadRequest)
		return
	}

	// Save to database
	if err := dbService.UpdateAlertRule(&rule); err != nil {
		log.Printf("[ERROR] Failed to update alert rule: %v", err)
		http.Error(w, "Failed to update alert rule", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Alert rule updated"))
}

// DeleteAlertRuleHandler deletes an alert rule
func DeleteAlertRuleHandler(w http.ResponseWriter, r *http.Request) {
	var ruleID string
	
	// Try to get ID from query parameter first
	if r.URL.Query().Get("id") != "" {
		ruleID = r.URL.Query().Get("id")
	} else {
		// Try to get ID from request body
		var requestBody struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
			http.Error(w, "Invalid JSON or missing ID", http.StatusBadRequest)
			return
		}
		ruleID = requestBody.ID
	}
	
	if ruleID == "" {
		http.Error(w, "Alert rule ID is required", http.StatusBadRequest)
		return
	}

	// Convert string ID to int for database service
	ruleIDInt, err := strconv.Atoi(ruleID)
	if err != nil {
		http.Error(w, "Invalid alert rule ID", http.StatusBadRequest)
		return
	}
	
	if err := dbService.DeleteAlertRule(ruleIDInt); err != nil {
		log.Printf("[ERROR] Failed to delete alert rule: %v", err)
		http.Error(w, "Failed to delete alert rule", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Alert rule deleted"))
}

func SaveAlertRulesToFile(filename string, rules []AlertRule) {
	data, err := json.MarshalIndent(rules, "", "  ")
	if err != nil {
		log.Printf("[ERROR] Failed to marshal alert rules: %v\n", err)
		return
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		log.Printf("[ERROR] Failed to write alert rules to file: %v\n", err)
	}
}

// EvaluateAlerts checks if any alert rules are triggered by the incoming metrics
func EvaluateAlerts(payload AgentPayload) {
	for _, container := range payload.Containers {
		for _, alert := range alertDefinitions {
			if !alert.Enabled || alert.HostID != payload.HostID || alert.ContainerID != container.ID {
				continue
			}

			triggered := false
			message := ""

			avg, err := QueryAverageMetric(alert.Type, container.ID, payload.HostID, 5*time.Minute)
			if err != nil {
				logger.Error("Failed to fetch metric from InfluxDB: %v", err)
				continue
			}

			switch alert.Type {
			case "high_cpu":
				if avg > alert.Threshold {
					triggered = true
					message = "CPU usage exceeded threshold"
				}
			case "high_memory":
				if avg > alert.Threshold {
					triggered = true
					message = "Memory usage exceeded threshold"
				}
			}

			if triggered {
				logger.Warn("[ALERT] %s (%s) triggered on container %s: %s", alert.Type, alert.ID, container.ID, message)

				event := AlertEvent{
					AlertID:     alert.ID,
					HostID:      payload.HostID,
					ContainerID: container.ID,
					Type:        alert.Type,
					Message:     message,
					Timestamp:   time.Now(),
				}

				alertEvents = append(alertEvents, event)
				SaveAlertEventsToFile()

				if alert.Email != "" {
					subject := "[DockScope Alert] " + alert.Type + " on " + container.Name
					body := "Alert ID: " + alert.ID + "\nContainer: " + container.Name + "\nType: " + alert.Type + "\n\nMessage:\n" + message
					go SendEmailNotification(alert.Email, subject, body)
				}
			}
		}
	}
}

