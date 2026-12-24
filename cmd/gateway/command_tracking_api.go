package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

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
// - ALL endpoints require authentication (RequireAdmin middleware)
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
					authMiddleware.RequireAdmin(g.handleListCommands))))).Methods("GET", "OPTIONS")

	// Create new command (frontend only)
	router.HandleFunc("/api/v1/commands",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleCreateCommand))))).Methods("POST", "OPTIONS")

	// Command statistics.
	// REGISTRATION ORDER IS LOAD-BEARING: gorilla/mux matches routes in the
	// order they are added, and the by-id route below is a bare {id}. The
	// literal paths (/stats, /agent/...) MUST be registered first, otherwise
	// "stats" would be matched as a command id and the statistics endpoint
	// would 400.
	router.HandleFunc("/api/v1/commands/stats",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetCommandStats))))).Methods("GET", "OPTIONS")

	// Get agent commands
	router.HandleFunc("/api/v1/commands/agent/{agent_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetAgentCommands))))).Methods("GET", "OPTIONS")

	// Get command by ID.
	// The pattern used to be {id:[0-9]+} while commands.id is a uuid, so this
	// route could never match and GET-by-id was unreachable. The handler parses
	// the id as a uuid and returns 400 on a parse failure.
	router.HandleFunc("/api/v1/commands/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetCommand))))).Methods("GET", "OPTIONS")

	logger.Info("Registered command tracking API routes with authentication (5 endpoints)")
}

// handleListCommands returns paginated list of commands with filters
func (g *Gateway) handleListCommands(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	query := r.URL.Query()
	state := query.Get("state")
	agentID := query.Get("agent_id")
	limit := services.ParseIntParam(query.Get("limit"), 100)
	offset := services.ParseIntParam(query.Get("offset"), 0)

	// Build SQL query
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	commands, total, err := g.queryCommands(ctx, state, agentID, limit, offset)
	if err != nil {
		logger.Error("Failed to query commands: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve commands", nil)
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

// handleGetCommand returns details for a specific command.
//
// The in-memory cache is authoritative for commands this gateway process
// created, but it does not survive a restart (only non-terminal commands are
// reloaded). Since this endpoint is how an operator checks whether a tracked
// mutation actually landed, a cache miss falls back to the database rather than
// reporting a real, completed command as "not found".
func (g *Gateway) handleGetCommand(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	commandID, err := uuid.Parse(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid command ID", nil)
		return
	}

	cmd, err := g.commandTracker.GetCommand(commandID)
	if err != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		cmd, err = g.getCommandFromDB(ctx, commandID)
		if err != nil {
			logger.Error("Failed to get command %s: %v", commandID, err)
			respondWithError(w, http.StatusNotFound, "Command not found", nil)
			return
		}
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
		respondWithError(w, http.StatusBadRequest, "Agent ID is required", nil)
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

// handleCreateCommand creates a new command from frontend and dispatches it on
// the TRACKED path (commands row + command_id + acknowledgment + completion).
//
// Disabled on purpose: the route dispatches any command type with any payload
// to an agent and no part of the product calls it. It used to fail with 401
// for every caller because it read a context key nobody set; once the auth
// middleware began storing the user, it would have opened for every admin.
// It stays shut until there is a real use case (owner decision 2026-12-19).
func (g *Gateway) handleCreateCommand(w http.ResponseWriter, r *http.Request) {
	if !createCommandEndpointEnabled {
		respondWithError(w, http.StatusGone, "This endpoint is disabled", nil)
		return
	}
	g.createCommand(w, r)
}

// createCommandEndpointEnabled keeps POST /api/v1/commands shut; see
// handleCreateCommand.
const createCommandEndpointEnabled = false

// createCommand is the original handler body, kept for when the endpoint is
// enabled again.
func (g *Gateway) createCommand(w http.ResponseWriter, r *http.Request) {
	var req CreateCommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Get user from context
	userID, username, err := getUserFromContext(r)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	cmd, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandType(req.CommandType),
		Payload:     req.Payload,
		AgentID:     req.AgentID,
		InterfaceID: req.InterfaceID,
		PeerID:      req.PeerID,
		UserID:      userID,
		Username:    username,
	})

	switch {
	case errors.Is(err, ErrCommandTypeNotTracked):
		// Fail closed at the edge: an unreviewed type never reaches an agent.
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return

	case errors.Is(err, ErrAgentNotFound):
		// The command WAS created and persisted; it simply could not be
		// delivered. Say so instead of returning a green 201 for a command the
		// agent never received. The command_id is returned so the caller can
		// follow its tracked outcome (it will time out on the acknowledgment
		// deadline and be recorded as timed_out).
		logger.Error("Failed to dispatch command %s: %v", cmd.ID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":    false,
			"error":      err.Error(),
			"command_id": cmd.ID,
			"command":    cmd,
		})
		return

	case err != nil:
		logger.Error("Failed to send command: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create command", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"command_id": cmd.ID,
		"command":    cmd,
	})
}

// ============================================================================
// TRACKED DISPATCH SEAM
// ============================================================================
//
// This is the entry point for dispatching a command WITH tracking. It is
// strictly ADDITIVE: SendCommandToAgent / AgentConnection.SendCommand (the
// fire-and-forget path that carries the mutating commands running production
// today) are untouched and keep working byte-for-byte. Callers migrate onto
// this seam one command type at a time.
//
// What tracking buys over fire-and-forget:
//   - a `commands` row exists before the command leaves the gateway, so the
//     attempt is recorded even if the process dies immediately afterwards;
//   - the message carries a command_id, which is what makes the agent route it
//     to its acknowledging handler instead of the legacy switch;
//   - the outcome (acknowledged / executing / success / failed / timed_out) is
//     recorded, which is the precondition for the dead-letter queue: its
//     command_id column has a foreign key to commands(id), so a command with no
//     row can never be dead-lettered.

// ErrCommandTypeNotTracked is returned when a command type is not on the
// tracked-dispatch allowlist. It is a permanent, deterministic rejection.
var ErrCommandTypeNotTracked = errors.New("command type is not dispatchable on the tracked path")

// TrackedDispatchRequest describes a command to dispatch on the tracked path.
type TrackedDispatchRequest struct {
	CommandType CommandType
	Payload     CommandPayload
	AgentID     string
	InterfaceID *uuid.UUID
	PeerID      *uuid.UUID
	UserID      string
	Username    string
}

// DispatchTrackedCommand persists a command and dispatches it to the agent on
// the tracked path, returning the tracked command.
//
// FAILURE SEMANTICS -- read before using:
//
//   - Unknown/unlisted command type: nothing is persisted, nothing is sent,
//     ErrCommandTypeNotTracked is returned.
//   - Persistence failure: nothing is sent. The command is NOT tracked, so the
//     caller owns the failure (and must not assume the agent got anything).
//   - Dispatch failure (agent offline): the command IS persisted and IS
//     returned, together with the error. It stays `pending` and the tracker's
//     timeout monitor moves it to `timed_out` on the acknowledgment deadline,
//     which is what lets the DLQ hook see it. The command is deliberately NOT
//     force-failed here: `pending` -> `failed` is not a legal transition, and
//     inventing one would let a command that is merely slow to acknowledge be
//     buried as failed.
func (g *Gateway) DispatchTrackedCommand(
	ctx context.Context,
	req TrackedDispatchRequest,
) (*Command, error) {
	if !IsTrackedCommandType(req.CommandType) {
		return nil, fmt.Errorf("%w: %s", ErrCommandTypeNotTracked, req.CommandType)
	}

	cmd := NewCommand(req.CommandType, req.Payload, req.AgentID, req.UserID, req.Username)
	cmd.InterfaceID = req.InterfaceID
	cmd.PeerID = req.PeerID

	// Persist BEFORE dispatch. A command that reached the agent but has no row
	// is precisely the fire-and-forget hole this path exists to close.
	if err := g.commandTracker.SendCommand(ctx, cmd); err != nil {
		return nil, fmt.Errorf("failed to persist command: %w", err)
	}

	if err := g.dispatchCommandToAgent(cmd); err != nil {
		return cmd, err
	}

	return cmd, nil
}

// dispatchTrackedPeerRemove dispatches a peer.remove on the TRACKED path,
// replacing the fire-and-forget agent.SendMessage the peer-delete handler used to
// do. Because the command is persisted before it leaves the gateway, a lost or
// timed-out removal becomes a real, dead-letter-eligible outcome (the DLQ's
// command_id FK requires a commands row) and is safely re-tried behind the
// PeerRemoveIntentHolds fence, instead of silently leaving a revoked peer
// authorized on the interface.
//
// The payload carries the exact keys BOTH the agent's remove_wireguard_peer
// handler and the DLQ interface fence read: `interface` (dlqPayloadInterfaceName
// accepts this spelling), `public_key`, and `obfuscation_enabled` (which selects
// the AmneziaWG conf dir + userspace tool). peer_id is stamped into Metadata so
// finalizeTrackedPeerRemove can correlate the completion back to the database row
// to delete. It reuses DispatchTrackedCommand verbatim -- persistence, dispatch
// and failure semantics are unchanged.
func (g *Gateway) dispatchTrackedPeerRemove(
	ctx context.Context,
	agentID, interfaceName, publicKey string,
	obfEnabled bool,
	peerID int,
	userID, username string,
) (*Command, error) {
	cmd, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypePeerRemove,
		Payload: CommandPayload{
			"interface":           interfaceName,
			"public_key":          publicKey,
			"obfuscation_enabled": obfEnabled,
		},
		AgentID:  agentID,
		UserID:   userID,
		Username: username,
	})
	// cmd is non-nil whenever the command was persisted (including the offline-
	// agent error path); it is nil only on a persistence failure.
	if cmd != nil {
		cmd.Metadata["peer_id"] = peerID
	}
	return cmd, err
}

// dispatchCommandToAgent sends a tracked command over the agent WebSocket.
// It reports an error when the agent is not connected, which the fire-and-forget
// broadcast could only log.
func (g *Gateway) dispatchCommandToAgent(cmd *Command) error {
	if g.GetAgentByID(cmd.AgentID) == nil {
		return fmt.Errorf("%w: %s", ErrAgentNotFound, cmd.AgentID)
	}

	msg, err := createCommandMessage(cmd)
	if err != nil {
		return fmt.Errorf("failed to create command message: %w", err)
	}

	g.broadcastToAgent(cmd.AgentID, msg)
	return nil
}

// handleGetCommandStats returns command execution statistics
func (g *Gateway) handleGetCommandStats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	stats, err := g.getCommandStatistics(ctx)
	if err != nil {
		logger.Error("Failed to get command stats: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve statistics", nil)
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
	CommandType string         `json:"command_type"`
	Payload     CommandPayload `json:"payload"`
	AgentID     string         `json:"agent_id"`
	InterfaceID *uuid.UUID     `json:"interface_id,omitempty"`
	PeerID      *uuid.UUID     `json:"peer_id,omitempty"`
}

// CommandStatistics represents command execution statistics
type CommandStatistics struct {
	TotalCommands      int            `json:"total_commands"`
	ActiveCommands     int            `json:"active_commands"`
	SuccessfulCommands int            `json:"successful_commands"`
	FailedCommands     int            `json:"failed_commands"`
	TimedOutCommands   int            `json:"timed_out_commands"`
	AverageLatencyMs   float64        `json:"average_latency_ms"`
	AverageDurationMs  float64        `json:"average_duration_ms"`
	SuccessRate        float64        `json:"success_rate"`
	CommandsByType     map[string]int `json:"commands_by_type"`
	CommandsByAgent    map[string]int `json:"commands_by_agent"`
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
			state, COALESCE(initiated_by_user_id, ''), initiated_by_username,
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
			logger.Error("Failed to scan command row: %v", err)
			continue
		}
		commands = append(commands, cmd)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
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
			COALESCE(AVG(EXTRACT(EPOCH FROM (acknowledged_at - created_at)) * 1000), 0) as avg_latency,
			COALESCE(AVG(EXTRACT(EPOCH FROM (completed_at - created_at)) * 1000), 0) as avg_duration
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

// notifyAgentCommand sends command to agent via WebSocket.
//
// The signature is fixed by the dlqCommandDispatcher interface (the DLQ retry
// worker dispatches its retries through it), so it cannot return an error: a
// dispatch failure is logged, and the command's acknowledgment deadline is what
// turns it into a recorded outcome. Callers that CAN handle an error should use
// DispatchTrackedCommand instead.
func (g *Gateway) notifyAgentCommand(cmd *Command) {
	if err := g.dispatchCommandToAgent(cmd); err != nil {
		logger.Error("Failed to dispatch tracked command %s (type=%s agent=%s): %v",
			cmd.ID, cmd.CommandType, cmd.AgentID, err)
	}
}

// getCommandFromDB loads a single command by id from the database.
// Used as the fallback for GET /api/v1/commands/{id} when the in-memory cache
// does not have it (e.g. a command that completed before a gateway restart).
func (g *Gateway) getCommandFromDB(ctx context.Context, commandID uuid.UUID) (*Command, error) {
	query := `
		SELECT
			id, command_type, command_payload, agent_id, interface_id, peer_id,
			state, COALESCE(initiated_by_user_id, ''), initiated_by_username,
			created_at, acknowledged_at, executing_at, completed_at,
			acknowledgment_timeout_ms, execution_timeout_ms,
			success, error_message, result_data, pre_state, post_state,
			retry_count, max_retries, parent_command_id, metadata,
			deleted_at, updated_at
		FROM commands
		WHERE id = $1 AND deleted_at IS NULL
	`

	rows, err := g.dbManager.GetDB().QueryContext(ctx, query, commandID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("command not found: %s", commandID)
	}

	return g.commandTracker.scanCommandRow(rows)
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

// parseIntParam moved to internal/gateway/services.ParseIntParam

// getUserFromContext extracts user ID and username from request context
func getUserFromContext(r *http.Request) (string, string, error) {
	userID, ok := r.Context().Value(ctxKeyUserID).(string)
	if !ok {
		return "", "", fmt.Errorf("user_id not found in context")
	}

	username, ok := r.Context().Value(ctxKeyUsername).(string)
	if !ok {
		return "", "", fmt.Errorf("username not found in context")
	}

	if userID == "" {
		return "", "", fmt.Errorf("user_id is empty")
	}

	return userID, username, nil
}
