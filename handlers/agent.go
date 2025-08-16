package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// ReceiveAgentMetricsHandler stores metrics data received from agents
func ReceiveAgentMetricsHandler(w http.ResponseWriter, r *http.Request) {
	// Validate authentication
	token, err := ExtractTokenFromRequest(r)
	if err != nil {
		log.Printf("[ERROR] Agent authentication failed: %v", err)
		http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
		return
	}

	tokenInfo, err := ValidateToken(token)
	if err != nil {
		log.Printf("[ERROR] Agent token validation failed: %v", err)
		http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
		return
	}

	var payload AgentPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Use token's host ID if payload doesn't have one
	if payload.HostID == "" {
		payload.HostID = tokenInfo.HostID
	}

	PrintAgentMetricsLog(r, payload.HostID, len(payload.Containers))

	// ✅ Keep for alerts to work
	agentMetrics[payload.HostID] = payload.Containers

	for _, c := range payload.Containers {
		err := WriteMetricToInflux(
			payload.HostID,
			c.ID,
			c.Name,
			c.Image,
			c.CPUPercent,
			c.MemoryMB,
			c.RestartCount,
			time.Now(),
		)
		if err != nil {
			log.Printf("❌ Failed to write to InfluxDB for container %s: %v", c.ID, err)
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

