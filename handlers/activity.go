package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"dockscope/backend/db"
)

// Activity represents a system activity
type Activity struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Timestamp   time.Time              `json:"timestamp"`
	UserID      string                 `json:"user_id,omitempty"`
	ContainerID string                 `json:"container_id,omitempty"`
	Severity    string                 `json:"severity,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type ActivityHandler struct {
	db *sql.DB
}

func NewActivityHandler(db *sql.DB) *ActivityHandler {
	return &ActivityHandler{db: db}
}

// GetActivitiesHandler returns recent system activities
func (h *ActivityHandler) GetActivitiesHandler(w http.ResponseWriter, r *http.Request) {
	// Get limit from query parameter, default to 50
	limit := 50
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	// Load activities from database
	activities, err := db.LoadActivities(h.db, limit)
	if err != nil {
		http.Error(w, "Failed to load activities", http.StatusInternalServerError)
		return
	}

	// If no activities in database, return some sample activities
	if len(activities) == 0 {
		activities = []db.Activity{
			{
				ID:          "activity-1",
				Type:        "container_start",
				Title:       "nginx container started",
				Description: "Container nginx is now running",
				Timestamp:   time.Now().Add(-2 * time.Minute),
				ContainerID: "nginx-1",
				Severity:    "info",
			},
			{
				ID:          "activity-2",
				Type:        "resource_alert",
				Title:       "High CPU usage on db-influxdb-1",
				Description: "85.2% CPU usage detected",
				Timestamp:   time.Now().Add(-5 * time.Minute),
				ContainerID: "db-influxdb-1",
				Severity:    "warning",
			},
			{
				ID:          "activity-3",
				Type:        "user_action",
				Title:       "User logged in",
				Description: "Admin user accessed the dashboard",
				Timestamp:   time.Now().Add(-10 * time.Minute),
				UserID:      "user-1",
				Severity:    "info",
			},
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(activities)
}

// LogActivityHandler logs a new activity
func (h *ActivityHandler) LogActivityHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var activity Activity
	if err := json.NewDecoder(r.Body).Decode(&activity); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Set timestamp if not provided
	if activity.Timestamp.IsZero() {
		activity.Timestamp = time.Now()
	}

	// Generate ID if not provided
	if activity.ID == "" {
		activity.ID = "activity-" + time.Now().Format("20060102150405")
	}

	// Set default severity if not provided
	if activity.Severity == "" {
		activity.Severity = "info"
	}

	// Convert to db.Activity
	dbActivity := db.Activity{
		ID:          activity.ID,
		Type:        activity.Type,
		Title:       activity.Title,
		Description: activity.Description,
		Timestamp:   activity.Timestamp,
		UserID:      activity.UserID,
		ContainerID: activity.ContainerID,
		Severity:    activity.Severity,
		Metadata:    activity.Metadata,
	}

	// Save to database
	if err := db.SaveActivity(h.db, dbActivity); err != nil {
		http.Error(w, "Failed to save activity", http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"message": "Activity logged successfully",
		"id":      activity.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
} 