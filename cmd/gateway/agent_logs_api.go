package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// AgentLogEntry represents a single log entry from an agent
type AgentLogEntry struct {
	ID         int64                  `json:"id"`
	AgentID    string                 `json:"agent_id"`
	Timestamp  time.Time              `json:"timestamp"`
	Level      string                 `json:"level"`
	Component  string                 `json:"component"`
	Message    string                 `json:"message"`
	Context    map[string]interface{} `json:"context,omitempty"`
	StackTrace *string                `json:"stack_trace,omitempty"`
	Source     string                 `json:"source,omitempty"`
}

// AgentLogsResponse represents the API response for agent logs
type AgentLogsResponse struct {
	Logs       []AgentLogEntry `json:"logs"`
	TotalCount int             `json:"total_count"`
	TimeRange  string          `json:"time_range"`
	AgentID    string          `json:"agent_id,omitempty"`
}

// HandleGetAgentLogs retrieves agent logs from the database
// Query parameters:
// - agent_id: filter by specific agent (optional)
// - time_range: 1h, 24h, 7d, 30d (default: 1h)
// - level: DEBUG, INFO, WARN, ERROR (optional)
// - limit: max number of logs to return (default: 1000, max: 10000)
func (g *Gateway) HandleGetAgentLogs(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	agentID := r.URL.Query().Get("agent_id")
	timeRange := r.URL.Query().Get("time_range")
	level := r.URL.Query().Get("level")

	// Default time range to 1 hour
	if timeRange == "" {
		timeRange = "1h"
	}

	// Convert time range to duration
	var duration time.Duration
	switch timeRange {
	case "1h":
		duration = 1 * time.Hour
	case "24h":
		duration = 24 * time.Hour
	case "7d":
		duration = 7 * 24 * time.Hour
	case "30d":
		duration = 30 * 24 * time.Hour
	default:
		http.Error(w, "Invalid time_range parameter", http.StatusBadRequest)
		return
	}

	// Calculate time threshold
	timeThreshold := time.Now().Add(-duration)

	// Check database availability
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		log.Printf("[ERROR] Database not available for agent logs query")
		http.Error(w, "Database not available", http.StatusServiceUnavailable)
		return
	}

	// Build query
	query := `
		SELECT
			id,
			agent_id,
			timestamp,
			level,
			component,
			message,
			context,
			stack_trace,
			source
		FROM agent_logs
		WHERE timestamp >= $1
	`
	args := []interface{}{timeThreshold}
	argIndex := 2

	// Add agent_id filter if specified
	if agentID != "" {
		query += fmt.Sprintf(` AND agent_id = $%d`, argIndex)
		args = append(args, agentID)
		argIndex++
	}

	// Add level filter if specified
	if level != "" {
		query += fmt.Sprintf(` AND level = $%d`, argIndex)
		args = append(args, level)
		argIndex++
	}

	// Order by timestamp descending (newest first) and limit
	query += ` ORDER BY timestamp DESC LIMIT 1000`

	// Execute query
	rows, err := g.dbManager.GetDB().Query(query, args...)
	if err != nil {
		log.Printf("[ERROR] Failed to query agent logs: %v", err)
		http.Error(w, "Failed to retrieve logs", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Parse results
	logs := []AgentLogEntry{}
	for rows.Next() {
		var entry AgentLogEntry
		var contextJSON []byte
		var stackTrace sql.NullString

		err := rows.Scan(
			&entry.ID,
			&entry.AgentID,
			&entry.Timestamp,
			&entry.Level,
			&entry.Component,
			&entry.Message,
			&contextJSON,
			&stackTrace,
			&entry.Source,
		)
		if err != nil {
			log.Printf("[ERROR] Failed to scan agent log entry: %v", err)
			continue
		}

		// Parse context JSON if present
		if len(contextJSON) > 0 {
			var context map[string]interface{}
			if err := json.Unmarshal(contextJSON, &context); err == nil {
				entry.Context = context
			}
		}

		// Set stack trace if present
		if stackTrace.Valid {
			entry.StackTrace = &stackTrace.String
		}

		logs = append(logs, entry)
	}

	if err := rows.Err(); err != nil {
		log.Printf("[ERROR] Error iterating agent log rows: %v", err)
		http.Error(w, "Failed to retrieve logs", http.StatusInternalServerError)
		return
	}

	// Build response
	response := AgentLogsResponse{
		Logs:       logs,
		TotalCount: len(logs),
		TimeRange:  timeRange,
		AgentID:    agentID,
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] Failed to encode agent logs response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	log.Printf("[DEBUG] Retrieved %d agent logs (time_range=%s, agent_id=%s, level=%s)",
		len(logs), timeRange, agentID, level)
}
