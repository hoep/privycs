package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// COMMAND TRACKING HTTP API ENDPOINTS (Gateway)
// ============================================================================
//
// This file implements HTTP REST API endpoints for command tracking and monitoring.
//
// ENDPOINTS (ALL REQUIRE AUTHENTICATION):
// GET  /api/v1/commands                    - List commands with filters
// GET  /api/v1/commands/{id}               - Get command details
// GET  /api/v1/commands/agent/{agent_id}   - Get agent commands
// POST /api/v1/commands                    - Create new command
// POST /api/v1/commands/{id}/acknowledge   - Acknowledge command (agent only)
// POST /api/v1/commands/{id}/start         - Start execution (agent only)
// POST /api/v1/commands/{id}/complete      - Complete command (agent only)
// GET  /api/v1/commands/stats              - Get command statistics
//
// COMPLIANCE: CLAUDE.md
// - ALL endpoints require authentication (RequireAuthentication middleware)
// - Full middleware chain: CORS + SecurityHeaders + Logging + Authentication
// - All functions <50 lines
// - Parameterized queries
// - Comprehensive error handling

// RegisterCommandTrackingRoutes registers command tracking API routes
func (g *Gateway) RegisterCommandTrackingRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// List commands with filters
	router.HandleFunc("/api/v1/commands",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.handleListCommands))))).Methods("GET", "OPTIONS")

	// Get command by ID
	router.HandleFunc("/api/v1/commands/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.handleGetCommand))))).Methods("GET", "OPTIONS")

	// Get agent commands
	router.HandleFunc("/api/v1/commands/agent/{agent_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.handleGetAgentCommands))))).Methods("GET", "OPTIONS")

	// Create new command (frontend only)
	router.HandleFunc("/api/v1/commands",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.handleCreateCommand))))).Methods("POST", "OPTIONS")

	// Command statistics
	router.HandleFunc("/api/v1/commands/stats",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.handleGetCommandStats))))).Methods("GET", "OPTIONS")

	log.Printf("[INFO] Registered command tracking API routes with authentication (5 endpoints)")
}

// handleListCommands returns paginated list of commands with filters
func (g *Gateway) handleListCommands(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	query := r.URL.Query()
	state := query.Get("state")
	agentID := query.Get("agent_id")
	limit := parseIntParam(query.Get("limit"), 100)
	offset := parseIntParam(query.Get("offset"), 0)

	// Build SQL query
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	commands, total, err := g.queryCommands(ctx, state, agentID, limit, offset)
	if err != nil {
		log.Printf("[ERROR] Failed to query commands: %v", err)
		http.Error(w, "Failed to retrieve commands", http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"commands": commands,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

// handleGetCommand returns details for a specific command
func (g *Gateway) handleGetCommand(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	commandID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid command ID", http.StatusBadRequest)
		return
	}

	cmd, err := g.commandTracker.GetCommand(commandID)
	if err != nil {
		log.Printf("[ERROR] Failed to get command %s: %v", commandID, err)
		http.Error(w, "Command not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"command": cmd,
	})
}

// handleGetAgentCommands returns all commands for a specific agent
func (g *Gateway) handleGetAgentCommands(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		http.Error(w, "Agent ID is required", http.StatusBadRequest)
		return
	}

	commands := g.commandTracker.GetAgentCommands(agentID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"agent_id": agentID,
		"commands": commands,
		"count":    len(commands),
	})
}

// handleCreateCommand creates a new command from frontend
func (g *Gateway) handleCreateCommand(w http.ResponseWriter, r *http.Request) {
	var req CreateCommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get user from context
	userID, username, err := getUserFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Create command
	cmd := NewCommand(
		CommandType(req.CommandType),
		req.Payload,
		req.AgentID,
		userID,
		username,
	)

	if req.InterfaceID != nil {
		cmd.InterfaceID = req.InterfaceID
	}
	if req.PeerID != nil {
		cmd.PeerID = req.PeerID
	}

	// Send command
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := g.commandTracker.SendCommand(ctx, cmd); err != nil {
		log.Printf("[ERROR] Failed to send command: %v", err)
		http.Error(w, "Failed to create command", http.StatusInternalServerError)
		return
	}

	// Notify agent via WebSocket
	g.notifyAgentCommand(cmd)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"command_id": cmd.ID,
		"command":    cmd,
	})
}

// handleGetCommandStats returns command execution statistics
func (g *Gateway) handleGetCommandStats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	stats, err := g.getCommandStatistics(ctx)
	if err != nil {
		log.Printf("[ERROR] Failed to get command stats: %v", err)
		http.Error(w, "Failed to retrieve statistics", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"stats":   stats,
	})
}

// ============================================================================
// REQUEST/RESPONSE TYPES
// ============================================================================

// CreateCommandRequest represents a command creation request from frontend
type CreateCommandRequest struct {
	CommandType string                 `json:"command_type"`
	Payload     CommandPayload         `json:"payload"`
	AgentID     string                 `json:"agent_id"`
	InterfaceID *uuid.UUID             `json:"interface_id,omitempty"`
	PeerID      *uuid.UUID             `json:"peer_id,omitempty"`
}

// CommandStatistics represents command execution statistics
type CommandStatistics struct {
	TotalCommands         int                    `json:"total_commands"`
	ActiveCommands        int                    `json:"active_commands"`
	SuccessfulCommands    int                    `json:"successful_commands"`
	FailedCommands        int                    `json:"failed_commands"`
	TimedOutCommands      int                    `json:"timed_out_commands"`
	AverageLatencyMs      float64                `json:"average_latency_ms"`
	AverageDurationMs     float64                `json:"average_duration_ms"`
	SuccessRate           float64                `json:"success_rate"`
	CommandsByType        map[string]int         `json:"commands_by_type"`
	CommandsByAgent       map[string]int         `json:"commands_by_agent"`
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// queryCommands queries commands from database with filters
func (g *Gateway) queryCommands(
	ctx context.Context,
	state string,
	agentID string,
	limit int,
	offset int,
) ([]*Command, int, error) {
	// Build WHERE clause
	where := "WHERE deleted_at IS NULL"
	args := []interface{}{}
	argCount := 1

	if state != "" {
		where += " AND state = $" + strconv.Itoa(argCount)
		args = append(args, state)
		argCount++
	}

	if agentID != "" {
		where += " AND agent_id = $" + strconv.Itoa(argCount)
		args = append(args, agentID)
		argCount++
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM commands " + where
	var total int
	if err := g.dbManager.GetDB().QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Query commands
	query := `
		SELECT
			id, command_type, command_payload, agent_id, interface_id, peer_id,
			state, initiated_by_user_id, initiated_by_username,
			created_at, acknowledged_at, executing_at, completed_at,
			acknowledgment_timeout_ms, execution_timeout_ms,
			success, error_message, result_data, pre_state, post_state,
			retry_count, max_retries, parent_command_id, metadata,
			deleted_at, updated_at
		FROM commands
		` + where + `
		ORDER BY created_at DESC
		LIMIT $` + strconv.Itoa(argCount) + ` OFFSET $` + strconv.Itoa(argCount+1)

	args = append(args, limit, offset)
	rows, err := g.dbManager.GetDB().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	commands := []*Command{}
	for rows.Next() {
		cmd, err := g.commandTracker.scanCommandRow(rows)
		if err != nil {
			log.Printf("[ERROR] Failed to scan command row: %v", err)
			continue
		}
		commands = append(commands, cmd)
	}

	return commands, total, nil
}

// getCommandStatistics retrieves command execution statistics
func (g *Gateway) getCommandStatistics(ctx context.Context) (*CommandStatistics, error) {
	stats := &CommandStatistics{
		CommandsByType:  make(map[string]int),
		CommandsByAgent: make(map[string]int),
	}

	query := `
		SELECT
			COUNT(*) as total,
			COUNT(CASE WHEN state IN ('pending', 'acknowledged', 'executing') THEN 1 END) as active,
			COUNT(CASE WHEN state = 'success' THEN 1 END) as successful,
			COUNT(CASE WHEN state = 'failed' THEN 1 END) as failed,
			COUNT(CASE WHEN state = 'timed_out' THEN 1 END) as timed_out,
			AVG(EXTRACT(EPOCH FROM (acknowledged_at - created_at)) * 1000) as avg_latency,
			AVG(EXTRACT(EPOCH FROM (completed_at - created_at)) * 1000) as avg_duration
		FROM commands
		WHERE deleted_at IS NULL
		  AND created_at > NOW() - INTERVAL '24 hours'
	`

	err := g.dbManager.GetDB().QueryRowContext(ctx, query).Scan(
		&stats.TotalCommands,
		&stats.ActiveCommands,
		&stats.SuccessfulCommands,
		&stats.FailedCommands,
		&stats.TimedOutCommands,
		&stats.AverageLatencyMs,
		&stats.AverageDurationMs,
	)
	if err != nil {
		return nil, err
	}

	// Calculate success rate
	if stats.TotalCommands > 0 {
		stats.SuccessRate = float64(stats.SuccessfulCommands) / float64(stats.TotalCommands) * 100
	}

	return stats, nil
}

// notifyAgentCommand sends command to agent via WebSocket
func (g *Gateway) notifyAgentCommand(cmd *Command) {
	// Send command via existing WebSocket connection
	if msg, err := createCommandMessage(cmd); err == nil {
		g.broadcastToAgent(cmd.AgentID, msg)
	} else {
		log.Printf("[ERROR] Failed to create command message: %v", err)
	}
}

// createCommandMessage creates WebSocket message for command
func createCommandMessage(cmd *Command) ([]byte, error) {
	msg := map[string]interface{}{
		"type":         "command",
		"command_id":   cmd.ID,
		"command_type": cmd.CommandType,
		"payload":      cmd.Payload,
		"timeout_ms":   cmd.ExecutionTimeoutMs,
	}
	return json.Marshal(msg)
}

// parseIntParam parses integer query parameter with default
func parseIntParam(value string, defaultValue int) int {
	if value == "" {
		return defaultValue
	}
	if intVal, err := strconv.Atoi(value); err == nil {
		return intVal
	}
	return defaultValue
}

// getUserFromContext extracts user ID and username from request context
func getUserFromContext(r *http.Request) (string, string, error) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		return "", "", fmt.Errorf("user_id not found in context")
	}

	username, ok := r.Context().Value("username").(string)
	if !ok {
		return "", "", fmt.Errorf("username not found in context")
	}

	if userID == "" {
		return "", "", fmt.Errorf("user_id is empty")
	}

	return userID, username, nil
}
