package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// partitionCache tracks which monthly partitions have been verified/created
// to avoid checking on every log insert
var (
	partitionCache   = make(map[string]bool)
	partitionCacheMu sync.Mutex
)

// ensureAgentLogsPartition creates the monthly partition for agent_logs if it doesn't exist.
// Uses an in-memory cache so we only check once per month per process lifetime.
func ensureAgentLogsPartition(db *sql.DB, t time.Time) {
	key := t.Format("2006_01")
	partitionCacheMu.Lock()
	if partitionCache[key] {
		partitionCacheMu.Unlock()
		return
	}
	partitionCacheMu.Unlock()

	tableName := fmt.Sprintf("agent_logs_%s", key)
	startDate := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0)

	// #nosec G201 -- partition name and FROM/TO bounds are derived from a time.Time, not user input
	query := fmt.Sprintf(
		`CREATE TABLE IF NOT EXISTS %s PARTITION OF agent_logs FOR VALUES FROM ('%s') TO ('%s')`,
		tableName,
		startDate.Format("2006-01-02"),
		endDate.Format("2006-01-02"),
	)

	if _, err := db.ExecContext(context.Background(), query); err != nil {
		logger.Error("Failed to create agent_logs partition %s: %v", tableName, err)
		return
	}

	partitionCacheMu.Lock()
	partitionCache[key] = true
	partitionCacheMu.Unlock()

	logger.Info("Created agent_logs partition: %s", tableName)
}

// isPartitionError checks if an error is a missing partition error
func isPartitionError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "no partition of relation")
}

// handleAgentLog processes a single log entry from an agent
// CLAUDE.md Compliance: Gateway-only database access, WebSocket-only communication
func (g *Gateway) handleAgentLog(agent *AgentConnection, msg GatewayMessage) {
	// Parse log data from message
	logData, ok := msg.Data["log"].(map[string]interface{})
	if !ok {
		logger.Error("Invalid agent_log format from %s", agent.ID)
		return
	}

	// Store in database
	if err := g.storeAgentLog(agent.ID, logData); err != nil {
		logger.Error("Failed to store agent log from %s: %v", agent.ID, err)
		return
	}

	// Broadcast to connected frontend clients for real-time display
	g.broadcastAgentLog(agent.ID, logData)
}

// handleAgentLogBatch processes a batch of log entries from an agent
// This is the primary method for log ingestion to reduce WebSocket overhead
func (g *Gateway) handleAgentLogBatch(agent *AgentConnection, msg GatewayMessage) {
	logs, ok := msg.Data["logs"].([]interface{})
	if !ok {
		logger.Error("Invalid agent_log_batch format from %s", agent.ID)
		return
	}

	count, _ := msg.Data["count"].(float64)
	if count == 0 {
		return
	}

	// Batch insert for performance
	if err := g.storeAgentLogBatch(agent.ID, logs); err != nil {
		logger.Error("Failed to store agent log batch from %s: %v", agent.ID, err)
		return
	}

	logger.Debug("Stored %d logs from agent %s", len(logs), agent.ID)

	// Broadcast batch to frontend
	g.broadcastAgentLogBatch(agent.ID, logs)
}

// storeAgentLog stores a single log entry in the database
func (g *Gateway) storeAgentLog(agentID string, logData map[string]interface{}) error {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return nil // Skip if database unavailable
	}

	// Ensure partition exists for current month
	ensureAgentLogsPartition(g.dbManager.GetDB(), time.Now())

	// Extract log fields with type assertions
	sentAt, _ := logData["timestamp"].(string)
	timestamp, err := time.Parse(time.RFC3339, sentAt)
	if err != nil {
		timestamp = time.Now()
	}
	level, _ := logData["level"].(string)
	component, _ := logData["component"].(string)
	message, _ := logData["message"].(string)
	source, _ := logData["source"].(string)

	// Serialize context to JSONB
	var contextJSON []byte
	if context, ok := logData["context"].(map[string]interface{}); ok {
		contextJSON, _ = json.Marshal(context)
	}

	// Get stack trace if present
	var stackTrace sql.NullString
	if trace, ok := logData["stack_trace"].(string); ok && trace != "" {
		stackTrace = sql.NullString{String: trace, Valid: true}
	}

	// Insert into database
	query := `
		INSERT INTO agent_logs (agent_id, timestamp, level, component, message, context, stack_trace, source)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err = g.dbManager.GetDB().ExecContext(context.Background(), query,
		agentID,
		timestamp,
		level,
		component,
		message,
		contextJSON,
		stackTrace,
		source,
	)

	return err
}

// storeAgentLogBatch stores multiple log entries in a single transaction
// CLAUDE.md Compliance: Batched database writes for efficiency
func (g *Gateway) storeAgentLogBatch(agentID string, logs []interface{}) error {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return nil // Skip if database unavailable
	}

	// Ensure partition exists for current and next month (prevents midnight edge case)
	db := g.dbManager.GetDB()
	now := time.Now()
	ensureAgentLogsPartition(db, now)
	ensureAgentLogsPartition(db, now.AddDate(0, 1, 0))

	// Begin transaction
	tx, err := g.dbManager.GetDB().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Prepare statement
	stmt, err := tx.Prepare(`
		INSERT INTO agent_logs (agent_id, timestamp, level, component, message, context, stack_trace, source)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	// Insert all logs in batch
	successCount := 0
	for _, logInterface := range logs {
		logData, ok := logInterface.(map[string]interface{})
		if !ok {
			continue
		}

		// Parse timestamp
		timestampStr, _ := logData["timestamp"].(string)
		timestamp, err := time.Parse(time.RFC3339, timestampStr)
		if err != nil {
			logger.Warning("Invalid timestamp in log batch: %v", err)
			continue
		}

		// Extract fields
		level, _ := logData["level"].(string)
		component, _ := logData["component"].(string)
		message, _ := logData["message"].(string)
		source, _ := logData["source"].(string)

		// Serialize context as JSON string for JSONB column
		var contextJSON sql.NullString
		if context, ok := logData["context"].(map[string]interface{}); ok && len(context) > 0 {
			if bytes, err := json.Marshal(context); err == nil {
				contextJSON = sql.NullString{String: string(bytes), Valid: true}
			}
		}

		// Get stack trace
		var stackTrace sql.NullString
		if trace, ok := logData["stack_trace"].(string); ok && trace != "" {
			stackTrace = sql.NullString{String: trace, Valid: true}
		}

		// Execute insert
		_, err = stmt.ExecContext(context.Background(),
			agentID,
			timestamp,
			level,
			component,
			message,
			contextJSON,
			stackTrace,
			source,
		)

		if err != nil {
			// Transaction failed - rollback will happen via defer
			logger.Error("Failed to insert log entry, rolling back transaction: %v", err)
			logger.Debug("Failed log data: agent=%s, level=%s, component=%s, source=%s, ctx_valid=%v",
				agentID, level, component, source, contextJSON.Valid)
			return fmt.Errorf("failed to insert log entry: %w", err)
		}

		successCount++
	}

	// Commit transaction (rollback via defer if we returned early)
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info("Stored %d/%d logs from agent %s", successCount, len(logs), agentID)
	return nil
}

// broadcastAgentLog broadcasts a single log to connected frontend clients
func (g *Gateway) broadcastAgentLog(agentID string, logData map[string]interface{}) {
	message := map[string]interface{}{
		"type":      "agent_log_update",
		"agent_id":  agentID,
		"timestamp": time.Now().Unix(),
		"data": map[string]interface{}{
			"log": logData,
		},
	}

	g.BroadcastToFrontendClients(message)
}

// broadcastAgentLogBatch broadcasts multiple logs to connected frontend clients
func (g *Gateway) broadcastAgentLogBatch(agentID string, logs []interface{}) {
	message := map[string]interface{}{
		"type":      "agent_logs_batch_update",
		"agent_id":  agentID,
		"timestamp": time.Now().Unix(),
		"data": map[string]interface{}{
			"logs":  logs,
			"count": len(logs),
		},
	}

	g.BroadcastToFrontendClients(message)
}

// handleLogConfigUpdate handles log configuration updates from frontend
// Forwards the configuration to the specified agent via WebSocket
func (g *Gateway) handleLogConfigUpdate(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req struct {
		AgentID         string            `json:"agent_id"`
		GlobalLevel     string            `json:"global_level"`
		ComponentLevels map[string]string `json:"component_levels"`
		EnableRemote    bool              `json:"enable_remote_logging"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request", nil)
		return
	}
	switch req.GlobalLevel {
	case "debug", "info", "warning", "error":
	default:
		respondWithError(w, http.StatusBadRequest, "global_level must be debug, info, warning or error", nil)
		return
	}

	// Get agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[req.AgentID]
	g.agentsMutex.RUnlock()

	if !exists {
		respondSiteOffline(w)
		return
	}

	// Send config update to agent via WebSocket
	msg := GatewayMessage{
		Type:      "log_config_update",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"global_level":          req.GlobalLevel,
			"component_levels":      req.ComponentLevels,
			"enable_remote_logging": req.EnableRemote,
		},
	}

	// Persist first: the agent gets the stored setting again on every connect,
	// so a setting that was applied but not saved would silently revert.
	if g.dbManager != nil {
		if _, err := g.dbManager.GetDB().ExecContext(r.Context(),
			// Upsert: a plain UPDATE changed nothing for an agent without an
			// agent_configurations row and still reported success.
			`INSERT INTO agent_configurations (agent_id, log_level, remote_logging_enabled, updated_at)
			 VALUES ($3, $1, $2, NOW())
			 ON CONFLICT (agent_id) DO UPDATE
			 SET log_level = EXCLUDED.log_level, remote_logging_enabled = EXCLUDED.remote_logging_enabled, updated_at = NOW()`,
			req.GlobalLevel, req.EnableRemote, req.AgentID); err != nil {
			logger.Error("Failed to save log config for agent %s: %v", req.AgentID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to save log configuration", nil)
			return
		}
	}

	if err := agent.TrySendCommand(msg); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to send config to agent", err)
		return
	}
	// Store on agent connection
	agent.LogLevel = req.GlobalLevel
	agent.RemoteLogging = req.EnableRemote

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Log configuration updated",
	})
}

// handleGetLogConfig returns the current log config for an agent
func (g *Gateway) handleGetLogConfig(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id required", nil)
		return
	}

	level := "info"
	remoteLogging := true
	connected := false

	// Check in-memory first (most current)
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if exists {
		connected = true
		if agent.LogLevel != "" {
			level = agent.LogLevel
		}
		remoteLogging = agent.RemoteLogging
	}

	// Fall back to DB if agent has no in-memory config (fresh connect)
	if level == "info" && g.dbManager != nil {
		var dbLevel sql.NullString
		var dbRemote sql.NullBool
		err := g.dbManager.GetDB().QueryRowContext(r.Context(),
			`SELECT log_level, remote_logging_enabled FROM agent_configurations WHERE agent_id = $1`, agentID,
		).Scan(&dbLevel, &dbRemote)
		if err == nil {
			if dbLevel.Valid && dbLevel.String != "" {
				level = dbLevel.String
			}
			if dbRemote.Valid {
				remoteLogging = dbRemote.Bool
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id":              agentID,
		"global_level":          level,
		"enable_remote_logging": remoteLogging,
		"agent_connected":       connected,
	})
}

// pushLogConfigToAgent sends the persisted log config to an agent after it connects.
// Called from the auth handler after successful agent authentication.
func (g *Gateway) pushLogConfigToAgent(agent *AgentConnection) {
	if g.dbManager == nil {
		return
	}

	var dbLevel sql.NullString
	var dbRemote sql.NullBool
	err := g.dbManager.GetDB().QueryRowContext(context.Background(),
		`SELECT log_level, remote_logging_enabled FROM agent_configurations WHERE agent_id = $1`, agent.ID,
	).Scan(&dbLevel, &dbRemote)
	if err != nil || !dbLevel.Valid {
		return // No custom config, use agent defaults
	}

	level := dbLevel.String
	remoteLogging := true
	if dbRemote.Valid {
		remoteLogging = dbRemote.Bool
	}

	// Always push: "info + remote on" is the agent's built-in default only
	// when its local config does not switch remote logging off, so skipping
	// it left such an agent with the gateway setting never applied.

	// Store on connection
	agent.LogLevel = level
	agent.RemoteLogging = remoteLogging

	// Push to agent
	msg := GatewayMessage{
		Type:      "log_config_update",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"global_level":          level,
			"enable_remote_logging": remoteLogging,
		},
	}

	if err := agent.TrySendCommand(msg); err != nil {
		logger.Warning("Failed to push log config to agent %s: %v", agent.ID, err)
		return
	}
	logger.Info("Pushed persisted log config to agent %s: level=%s, remote=%v", agent.ID, level, remoteLogging)
}

// LogStatsResult represents log statistics for a time period
type LogStatsResult struct {
	AgentID   string `json:"agent_id"`
	Level     string `json:"level"`
	Component string `json:"component"`
	Count     int    `json:"count"`
	FirstLog  string `json:"first_log"`
	LastLog   string `json:"last_log"`
	Hour      string `json:"hour"`
}

// getLogStats retrieves log statistics from the database view
func (g *Gateway) getLogStats(agentID string, hours int) ([]LogStatsResult, error) {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return nil, nil
	}

	query := `
		SELECT agent_id, level, component, count, first_log, last_log, hour
		FROM agent_logs_stats
		WHERE hour > NOW() - INTERVAL '1 hour' * $1
	`

	args := []interface{}{hours}
	if agentID != "" {
		query += " AND agent_id = $2"
		args = append(args, agentID)
	}

	query += " ORDER BY hour DESC, count DESC"

	rows, err := g.dbManager.GetDB().QueryContext(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []LogStatsResult
	for rows.Next() {
		var result LogStatsResult
		var firstLog, lastLog, hour time.Time

		err := rows.Scan(
			&result.AgentID,
			&result.Level,
			&result.Component,
			&result.Count,
			&firstLog,
			&lastLog,
			&hour,
		)

		if err != nil {
			continue
		}

		result.FirstLog = firstLog.Format(time.RFC3339)
		result.LastLog = lastLog.Format(time.RFC3339)
		result.Hour = hour.Format(time.RFC3339)

		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}
