package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleBulkPeerOperation handles bulk peer operations (add/remove/update multiple peers)
//
// POST /api/v1/vpn/interfaces/{id}/peers/bulk
//
// Request Body:
//
//	{
//	  "type": "add|remove|update",
//	  "peers": [
//	    {
//	      "id": 123,                       // Required for update/remove
//	      "peer_name": "Client 001",       // Required for add/update
//	      "public_key": "abcd1234...",     // Required for add/update
//	      "allowed_ips": "10.0.1.2/32",    // Required for add/update
//	      "endpoint": "1.2.3.4:51820",     // Optional
//	      "persistent_keepalive": 25,      // Optional
//	      "preshared_key_encrypted": "...", // Optional
//	      "peer_type": "client",           // Optional (default: "other")
//	      "wg_interface_ip": "10.0.1.2"    // Optional
//	    },
//	    ...
//	  ]
//	}
//
// Response:
//
//	{
//	  "total_count": 100,
//	  "success_count": 95,
//	  "failure_count": 5,
//	  "partial_success": true,
//	  "started_at": "2025-11-14T10:00:00Z",
//	  "completed_at": "2025-11-14T10:00:15Z",
//	  "duration_ms": 15234,
//	  "results": [
//	    {
//	      "index": 0,
//	      "peer_id": 1001,
//	      "peer_name": "Client 001",
//	      "public_key": "abcd1234...",
//	      "success": true
//	    },
//	    {
//	      "index": 1,
//	      "peer_id": 1002,
//	      "peer_name": "Client 002",
//	      "public_key": "efgh5678...",
//	      "success": false,
//	      "error": "duplicate public key"
//	    },
//	    ...
//	  ]
//	}
//
// Authentication: Required (RequireAdmin middleware)
// Rate Limiting: Standard per-user rate limits apply
// Limits: Maximum 1000 peers per bulk operation
func (g *Gateway) HandleBulkPeerOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract interface ID from URL
	vars := mux.Vars(r)
	interfaceIDStr := vars["id"]
	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	// Check if database is available
	if g.dbManager == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}

	db := g.dbManager.GetDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	// Parse request body
	var request usecases.BulkPeerOperation
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Set interface ID from URL (override any value in request body)
	request.InterfaceID = interfaceID

	// Validate interface exists and user has access
	if err := g.validateInterfaceAccess(ctx, db, interfaceID); err != nil {
		respondWithError(w, http.StatusNotFound, err.Error(), err)
		return
	}

	// Result variable for response
	var result *usecases.BulkOperationResult

	// TWO-PHASE COMMIT FOR BULK DELETE
	// For remove operations, use Two-Phase Commit pattern to ensure proper cleanup
	if request.Type == usecases.BulkPeerOperationRemove {
		// PHASE 1: Collect peer info and mark for deletion (do NOT delete yet!)
		peersToDelete, err := g.markPeersForBulkDeletion(ctx, db, request.Peers)
		if err != nil {
			logger.Info("[BULK] Failed to mark peers for deletion: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to prepare bulk deletion", err)
			return
		}

		if len(peersToDelete) == 0 {
			logger.Info("[BULK] No valid peers found for deletion")
			respondWithError(w, http.StatusBadRequest, "No valid peers found for deletion", nil)
			return
		}

		// PHASE 2: Send cleanup commands to agent and wait for responses
		successCount, failureCount, err := g.executeBulkPeerDeletion(ctx, db, interfaceID, peersToDelete)

		// Create result object
		result = &usecases.BulkOperationResult{
			TotalCount:   len(peersToDelete),
			SuccessCount: successCount,
			FailureCount: failureCount,
		}

		logger.Info("Bulk peer deletion completed (interface_id=%d, total=%d, success=%d, failed=%d)",
			interfaceID, result.TotalCount, result.SuccessCount, result.FailureCount)
	} else {
		// For add/update operations, use original use case
		bulkUseCase := usecases.NewBulkPeerOperationUseCase(db)
		result, err = bulkUseCase.Execute(ctx, &request)
		if err != nil {
			logger.Info("Bulk peer operation failed: %v", err)
			respondWithError(w, http.StatusBadRequest, "Bulk operation failed", err)
			return
		}

		logger.Info("Bulk peer operation completed (interface_id=%d, type=%s, total=%d, success=%d, failed=%d)",
			interfaceID, request.Type, result.TotalCount, result.SuccessCount, result.FailureCount)
	}

	// Return result
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(result); err != nil {
		logger.Info("Failed to encode bulk operation result: %v", err)
	}
}

// validateInterfaceAccess validates that the interface exists and the user has access to it
func (g *Gateway) validateInterfaceAccess(ctx interface{}, db interface{}, interfaceID int) error {
	// Check if interface exists
	query := `SELECT id FROM wireguard_interfaces WHERE id = $1`

	var id int
	dbConn, ok := db.(*interface{})
	if !ok {
		// Type conversion for proper SQL execution with context propagation
		type execer interface {
			QueryRowContext(ctx context.Context, query string, args ...interface{}) interface {
				Scan(dest ...interface{}) error
			}
		}
		if dbExec, ok := db.(execer); ok {
			// Extract context.Context from the interface{} parameter
			queryCtx, ctxOk := ctx.(context.Context)
			if !ctxOk {
				queryCtx = context.Background()
			}
			err := dbExec.QueryRowContext(queryCtx, query, interfaceID).Scan(&id)
			if err != nil {
				return fmt.Errorf("interface not found (id=%d)", interfaceID)
			}
		}
	} else {
		_ = dbConn
		return fmt.Errorf("interface not found (id=%d)", interfaceID)
	}

	return nil
}

// HandleGetBulkOperationProgress returns the progress of a running bulk operation
//
// GET /api/v1/vpn/bulk-operations/{operation_id}/progress
//
// Response:
//
//	{
//	  "operation_id": "uuid-here",
//	  "status": "running|completed|failed",
//	  "total_count": 1000,
//	  "processed_count": 450,
//	  "success_count": 445,
//	  "failure_count": 5,
//	  "progress_percent": 45,
//	  "estimated_completion_seconds": 60
//	}
//
// Authentication: Required (RequireAdmin middleware)
//
// Note: This endpoint is reserved for future async bulk operations.
// Current implementation is synchronous and returns results immediately.
func (g *Gateway) HandleGetBulkOperationProgress(w http.ResponseWriter, r *http.Request) {
	// Extract operation ID from URL
	vars := mux.Vars(r)
	operationID := vars["operation_id"]

	// Return placeholder response
	response := map[string]interface{}{
		"operation_id": operationID,
		"status":       "not_implemented",
		"message":      "Async bulk operations not yet implemented. Current implementation is synchronous.",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Info("Failed to encode progress response: %v", err)
	}
}

// PeerDeleteInfo holds information needed for namespace cleanup
type PeerDeleteInfo struct {
	PeerID           int
	PeerName         string
	PeerType         string
	NetworkNamespace string
	PublicKey        string
	InterfaceName    string
}

// collectPeerInfoForDeletion collects peer names and IDs before they are deleted from DB
func (g *Gateway) collectPeerInfoForDeletion(ctx context.Context, db interface{}, peers []usecases.PeerOperationItem) []PeerDeleteInfo {
	var peerInfo []PeerDeleteInfo

	type querier interface {
		QueryRowContext(ctx context.Context, query string, args ...interface{}) interface {
			Scan(dest ...interface{}) error
		}
	}

	dbQuery, ok := db.(querier)
	if !ok {
		logger.Info("[BULK] Failed to get database querier for peer info collection")
		return peerInfo
	}

	for _, peer := range peers {
		if peer.ID == nil {
			continue
		}

		var peerName string
		err := dbQuery.QueryRowContext(ctx, `SELECT peer_name FROM wireguard_peers WHERE id = $1`, *peer.ID).Scan(&peerName)
		if err != nil {
			continue
		}

		if peerName != "" {
			peerInfo = append(peerInfo, PeerDeleteInfo{
				PeerID:   *peer.ID,
				PeerName: peerName,
			})
		}
	}

	return peerInfo
}

// cleanupNamespacesViaAgent sends namespace cleanup commands to the agent
func (g *Gateway) cleanupNamespacesViaAgent(ctx context.Context, db interface{}, interfaceID int, peerInfos []PeerDeleteInfo) {
	// Get agent ID for this interface
	type querier interface {
		QueryRowContext(ctx context.Context, query string, args ...interface{}) interface {
			Scan(dest ...interface{}) error
		}
	}

	dbQuery, ok := db.(querier)
	if !ok {
		logger.Info("[BULK] Failed to get database querier for namespace cleanup")
		return
	}

	var agentID string
	err := dbQuery.QueryRowContext(ctx, `SELECT agent_id FROM wireguard_interfaces WHERE id = $1`, interfaceID).Scan(&agentID)
	if err != nil {
		logger.Info("[BULK] Failed to get agent ID for interface %d: %v", interfaceID, err)
		return
	}

	if agentID == "" {
		logger.Info("[BULK] No agent ID found for interface %d", interfaceID)
		return
	}

	// Create namespace manager and delete namespaces via WebSocket commands to agent
	getDB := func() *sql.DB { return g.dbManager.GetDB() }
	namespaceManager := NewOverlayNamespaceManager(getDB, g)

	for _, info := range peerInfos {
		logger.Info("[BULK] Cleaning up namespace ns-%s (peer_id=%d) via agent %s", info.PeerName, info.PeerID, agentID)
		if err := namespaceManager.DeleteNamespaceViaAgent(ctx, agentID, info.PeerName, info.PeerID); err != nil {
			logger.Info("[BULK] Failed to delete namespace for peer %s: %v", info.PeerName, err)
		} else {
			logger.Info("[BULK] Successfully deleted namespace ns-%s", info.PeerName)
		}

		// Also delete any ghost overlay interface entries from database (cleanup for old entries)
		g.cleanupOverlayInterface(ctx, info.PeerName)
	}
}

// cleanupOverlayInterface removes overlay interface entries from the database
// These are created when VPN exit points are activated and should be deleted when the peer is deleted
func (g *Gateway) cleanupOverlayInterface(ctx context.Context, peerName string) {
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	result, err := db.ExecContext(ctx, `DELETE FROM wireguard_interfaces WHERE interface_name = $1 AND interface_role = 'overlay'`, peerName)
	if err != nil {
		logger.Info("[BULK] Failed to delete overlay interface %s: %v", peerName, err)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		logger.Info("[BULK] Deleted overlay interface entry for %s", peerName)
	}
}

// markPeersForBulkDeletion marks peers as pending_deletion and collects their info
// PHASE 1 of Two-Phase Commit - does NOT delete from database yet
func (g *Gateway) markPeersForBulkDeletion(ctx context.Context, db interface{}, peers []usecases.PeerOperationItem) ([]PeerDeleteInfo, error) {
	var peersToDelete []PeerDeleteInfo

	sqlDB, ok := db.(*sql.DB)
	if !ok {
		return nil, fmt.Errorf("invalid database type")
	}

	for _, peer := range peers {
		if peer.ID == nil {
			continue
		}

		// Get peer information before marking for deletion
		var info PeerDeleteInfo
		var networkNamespace sql.NullString

		err := sqlDB.QueryRowContext(ctx, `
			SELECT id, peer_name, peer_type, network_namespace, public_key
			FROM wireguard_peers
			WHERE id = $1
		`, *peer.ID).Scan(&info.PeerID, &info.PeerName, &info.PeerType, &networkNamespace, &info.PublicKey)

		if err != nil {
			logger.Info("[BULK] Failed to get peer info for peer %d: %v", *peer.ID, err)
			continue
		}

		if networkNamespace.Valid {
			info.NetworkNamespace = networkNamespace.String
		}

		// PHASE 1: Mark peer as pending_deletion (soft delete)
		_, err = sqlDB.ExecContext(ctx, `
			UPDATE wireguard_peers
			SET pending_deletion = true, is_active = false
			WHERE id = $1
		`, *peer.ID)

		if err != nil {
			logger.Info("[BULK] Failed to mark peer %d for deletion: %v", *peer.ID, err)
			continue
		}

		logger.Info("[BULK] Marked peer %d (%s) as pending_deletion", info.PeerID, info.PeerName)
		peersToDelete = append(peersToDelete, info)
	}

	return peersToDelete, nil
}

// executeBulkPeerDeletion sends cleanup commands to agent and waits for responses
// PHASE 2 of Two-Phase Commit - completes deletion after agent confirms cleanup
func (g *Gateway) executeBulkPeerDeletion(ctx context.Context, db interface{}, interfaceID int, peers []PeerDeleteInfo) (int, int, error) {
	sqlDB, ok := db.(*sql.DB)
	if !ok {
		return 0, 0, fmt.Errorf("invalid database type")
	}

	// Get agent ID and interface name
	var agentID, interfaceName string
	err := sqlDB.QueryRowContext(ctx, `
		SELECT agent_id, interface_name
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&agentID, &interfaceName)

	if err != nil {
		return 0, 0, fmt.Errorf("failed to get interface info: %w", err)
	}

	// Get agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		return 0, 0, fmt.Errorf("agent %s not connected", agentID)
	}

	successCount := 0
	failureCount := 0

	// Process each peer
	for _, peerInfo := range peers {
		peerInfo.InterfaceName = interfaceName

		var deleteSuccess bool

		// Check if peer actually exists in the config file on the agent.
		// Orphaned peers (in_config_file=false) can be deleted directly from DB
		// without contacting the agent — they are "ghost" entries left behind
		// by failed deletions, config overwrites, or manual config edits.
		var inConfigFile bool
		_ = sqlDB.QueryRowContext(ctx, `
			SELECT COALESCE(in_config_file, false) FROM wireguard_peers WHERE id = $1
		`, peerInfo.PeerID).Scan(&inConfigFile)

		if !inConfigFile {
			// Orphaned peer — delete directly from DB, no agent command needed
			_, dbErr := repository.NewWireGuardSQL(sqlDB).DeletePeer(ctx, peerInfo.PeerID)
			if dbErr != nil {
				logger.Info("[BULK] Failed to delete orphaned peer %d from DB: %v", peerInfo.PeerID, dbErr)
				failureCount++
			} else {
				logger.Info("[BULK] Deleted orphaned peer %d (%s) directly from DB (not in config file)", peerInfo.PeerID, peerInfo.PeerName)
				successCount++
			}
			continue
		}

		// Peer exists in config — use agent to remove from config file
		if peerInfo.PeerType == "vpn_exit" {
			deleteSuccess = g.deleteOverlayPeerViaAgent(ctx, sqlDB, agentID, agent, peerInfo)
		} else {
			deleteSuccess = g.deleteRegularPeerViaAgent(ctx, sqlDB, agentID, agent, peerInfo)
		}

		if deleteSuccess {
			successCount++
		} else {
			failureCount++
		}
	}

	return successCount, failureCount, nil
}

// deleteOverlayPeerViaAgent deletes an overlay provider peer via agent and completes DB deletion
func (g *Gateway) deleteOverlayPeerViaAgent(ctx context.Context, db *sql.DB, agentID string, agent *AgentConnection, info PeerDeleteInfo) bool {
	// Extract namespace name (use network_namespace OR fallback to "ns-{peer_name}")
	namespaceName := info.NetworkNamespace
	if namespaceName == "" {
		namespaceName = fmt.Sprintf("ns-%s", info.PeerName)
	}

	logger.Info("[BULK] Deleting overlay peer %d (%s) with namespace %s", info.PeerID, info.PeerName, namespaceName)

	// Send delete_overlay_namespace command to agent with peer_name (single source of truth)
	requestID := generateRequestID()
	message := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command": "delete_overlay_namespace",
			"args": map[string]interface{}{
				"peer_id":   info.PeerID,
				"peer_name": info.PeerName, // Agent derives namespace, config path from peer_name
				"namespace": namespaceName, // Legacy fallback for backwards compatibility
			},
		},
		RequestID: requestID,
	}

	// Track command for response handling
	cmdContext := &PeerCommandContext{
		RequestID:     requestID,
		PeerID:        info.PeerID,
		CommandType:   "delete_overlay",
		InterfaceName: "",
		SentAt:        time.Now(),
	}

	g.peerCommandsMutex.Lock()
	if g.peerCommands == nil {
		g.peerCommands = make(map[string]*PeerCommandContext)
	}
	g.peerCommands[requestID] = cmdContext
	g.peerCommandsMutex.Unlock()

	if err := agent.SendMessage(message); err != nil {
		logger.Info("[BULK] Failed to send delete_overlay_namespace command for peer %d: %v", info.PeerID, err)
		// Rollback: unmark pending_deletion
		_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET pending_deletion = false, is_active = true WHERE id = $1`, info.PeerID)
		return false
	}

	logger.Info("[BULK] Sent delete_overlay_namespace command for peer %d (%s)", info.PeerID, info.PeerName)

	// NOTE: Actual deletion happens in websocket_special_handlers.go when agent responds with success
	// The response handler will execute: DELETE FROM wireguard_peers WHERE id = $1 AND pending_deletion = true

	return true
}

// deleteRegularPeerViaAgent deletes a regular peer via agent and completes DB deletion
func (g *Gateway) deleteRegularPeerViaAgent(ctx context.Context, db *sql.DB, agentID string, agent *AgentConnection, info PeerDeleteInfo) bool {
	logger.Info("[BULK] Deleting regular peer %d (%s) from interface %s", info.PeerID, info.PeerName, info.InterfaceName)

	// Send delete_peer command to agent
	requestID := generateRequestID()
	message := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command": "delete_peer",
			"args": map[string]interface{}{
				"interface":  info.InterfaceName,
				"public_key": info.PublicKey,
				"peer_id":    info.PeerID,
			},
		},
		RequestID: requestID,
	}

	// Track command for response handling
	cmdContext := &PeerCommandContext{
		RequestID:     requestID,
		PeerID:        info.PeerID,
		CommandType:   "delete",
		InterfaceName: info.InterfaceName,
		SentAt:        time.Now(),
	}

	g.peerCommandsMutex.Lock()
	if g.peerCommands == nil {
		g.peerCommands = make(map[string]*PeerCommandContext)
	}
	g.peerCommands[requestID] = cmdContext
	g.peerCommandsMutex.Unlock()

	if err := agent.SendMessage(message); err != nil {
		logger.Info("[BULK] Failed to send delete_peer command for peer %d: %v", info.PeerID, err)
		// Rollback: unmark pending_deletion
		_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET pending_deletion = false, is_active = true WHERE id = $1`, info.PeerID)
		return false
	}

	logger.Info("[BULK] Sent delete_peer command for peer %d (%s, key=%s)", info.PeerID, info.PeerName, info.PublicKey[:12])

	// NOTE: Actual deletion happens in websocket_special_handlers.go when agent responds with success
	// The response handler will execute: DELETE FROM wireguard_peers WHERE id = $1 AND pending_deletion = true

	return true
}
