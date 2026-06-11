package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"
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

// parseTimeRange converts time range string to duration
func parseTimeRange(timeRange string) (time.Duration, error) {
	switch timeRange {
	case "1h":
		return 1 * time.Hour, nil
	case "24h":
		return 24 * time.Hour, nil
	case "7d":
		return 7 * 24 * time.Hour, nil
	case "30d":
		return 30 * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("invalid time range: %s", timeRange)
	}
}

// buildAgentLogsQuery constructs the SQL query with filters
func buildAgentLogsQuery(timeThreshold time.Time, agentID, level string) (string, []interface{}) {
	query := `
		SELECT id, agent_id, timestamp, level, component, message, context, stack_trace, source
		FROM agent_logs
		WHERE timestamp >= $1`

	args := []interface{}{timeThreshold}
	argIndex := 2

	if agentID != "" {
		query += fmt.Sprintf(` AND agent_id = $%d`, argIndex)
		args = append(args, agentID)
		argIndex++
	}

	if level != "" {
		query += fmt.Sprintf(` AND level = $%d`, argIndex)
		args = append(args, level)
	}

	query += ` ORDER BY timestamp DESC LIMIT 1000`
	return query, args
}

// parseAgentLogRow scans a single log row into AgentLogEntry
func parseAgentLogRow(rows *sql.Rows) (AgentLogEntry, error) {
	var entry AgentLogEntry
	var contextJSON []byte
	var stackTrace sql.NullString

	err := rows.Scan(&entry.ID, &entry.AgentID, &entry.Timestamp, &entry.Level,
		&entry.Component, &entry.Message, &contextJSON, &stackTrace, &entry.Source)
	if err != nil {
		return entry, err
	}

	if len(contextJSON) > 0 {
		var context map[string]interface{}
		if err := json.Unmarshal(contextJSON, &context); err == nil {
			entry.Context = context
		}
	}

	if stackTrace.Valid {
		entry.StackTrace = &stackTrace.String
	}

	return entry, nil
}

// queryAndParseAgentLogs executes the query and parses all log rows
func queryAndParseAgentLogs(ctx context.Context, db *sql.DB, query string, args []interface{}) ([]AgentLogEntry, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	logs := []AgentLogEntry{}
	for rows.Next() {
		entry, err := parseAgentLogRow(rows)
		if err != nil {
			logger.Error("Failed to scan agent log entry: %v", err)
			continue
		}
		logs = append(logs, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration failed: %w", err)
	}

	return logs, nil
}

// sendLogsResponse builds and sends the HTTP response with logs
func sendLogsResponse(w http.ResponseWriter, logs []AgentLogEntry, timeRange, agentID string) error {
	response := AgentLogsResponse{
		Logs:       logs,
		TotalCount: len(logs),
		TimeRange:  timeRange,
		AgentID:    agentID,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		return fmt.Errorf("failed to encode response: %w", err)
	}

	logger.Debug("Retrieved %d agent logs (time_range=%s, agent_id=%s)",
		len(logs), timeRange, agentID)
	return nil
}

// HandleGetAgentLogs retrieves agent logs from the database
// Query parameters: agent_id, time_range (1h/24h/7d/30d), level (DEBUG/INFO/WARNING/ERROR)
func (g *Gateway) HandleGetAgentLogs(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	timeRange := r.URL.Query().Get("time_range")
	if timeRange == "" {
		timeRange = "1h"
	}
	level := r.URL.Query().Get("level")

	duration, err := parseTimeRange(timeRange)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid time_range parameter", nil)
		return
	}

	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		logger.Error("Database not available for agent logs query")
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	timeThreshold := time.Now().Add(-duration)
	query, args := buildAgentLogsQuery(timeThreshold, agentID, level)

	logs, err := queryAndParseAgentLogs(r.Context(), g.dbManager.GetDB(), query, args)
	if err != nil {
		logger.Error("Failed to retrieve logs: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve logs", nil)
		return
	}

	if err := sendLogsResponse(w, logs, timeRange, agentID); err != nil {
		logger.Error("Failed to send response: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to encode response", nil)
	}
}
