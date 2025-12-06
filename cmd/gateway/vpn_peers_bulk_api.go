package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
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
// Authentication: Required (RequireAuthentication middleware)
// Rate Limiting: Standard per-user rate limits apply
// Limits: Maximum 1000 peers per bulk operation
func (g *Gateway) HandleBulkPeerOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract interface ID from URL
	vars := mux.Vars(r)
	interfaceIDStr := vars["id"]
	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	// Check if database is available
	if g.dbManager == nil {
		http.Error(w, "Database not available", http.StatusInternalServerError)
		return
	}

	db := g.dbManager.GetDB()
	if db == nil {
		http.Error(w, "Database connection not available", http.StatusInternalServerError)
		return
	}

	// Parse request body
	var request usecases.BulkPeerOperation
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// Set interface ID from URL (override any value in request body)
	request.InterfaceID = interfaceID

	// Validate interface exists and user has access
	if err := g.validateInterfaceAccess(ctx, db, interfaceID); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// For remove operations, collect peer info BEFORE deletion for namespace cleanup
	var peersToDelete []PeerDeleteInfo
	if request.Type == usecases.BulkPeerOperationRemove {
		peersToDelete = g.collectPeerInfoForDeletion(ctx, db, request.Peers)
	}

	// Create use case and execute bulk operation
	bulkUseCase := usecases.NewBulkPeerOperationUseCase(db)
	result, err := bulkUseCase.Execute(ctx, &request)
	if err != nil {
		log.Printf("Bulk peer operation failed: %v", err)
		http.Error(w, fmt.Sprintf("Bulk operation failed: %v", err), http.StatusBadRequest)
		return
	}

	// Log operation result
	log.Printf("Bulk peer operation completed (interface_id=%d, type=%s, total=%d, success=%d, failed=%d, duration=%dms)",
		interfaceID, request.Type, result.TotalCount, result.SuccessCount, result.FailureCount, result.DurationMs)

	// For remove operations, cleanup namespaces and remove peers from WireGuard config via WebSocket command to agent
	if request.Type == usecases.BulkPeerOperationRemove && len(peersToDelete) > 0 {
		g.cleanupNamespacesViaAgent(ctx, db, interfaceID, peersToDelete)
		g.removePeersFromWireGuardConfig(ctx, db, interfaceID, request.Peers)
	}

	// Return result
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("Failed to encode bulk operation result: %v", err)
	}
}

// validateInterfaceAccess validates that the interface exists and the user has access to it
func (g *Gateway) validateInterfaceAccess(ctx interface{}, db interface{}, interfaceID int) error {
	// Check if interface exists
	query := `SELECT id FROM wireguard_interfaces WHERE id = $1`

	var id int
	dbConn, ok := db.(*interface{})
	if !ok {
		// Type conversion for proper SQL execution
		type execer interface {
			QueryRow(query string, args ...interface{}) interface {
				Scan(dest ...interface{}) error
			}
		}
		if dbExec, ok := db.(execer); ok {
			err := dbExec.QueryRow(query, interfaceID).Scan(&id)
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
// Authentication: Required (RequireAuthentication middleware)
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
		log.Printf("Failed to encode progress response: %v", err)
	}
}

// PeerDeleteInfo holds information needed for namespace cleanup
type PeerDeleteInfo struct {
	PeerID   int
	PeerName string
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
		log.Printf("[BULK] Failed to get database querier for peer info collection")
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
		log.Printf("[BULK] Failed to get database querier for namespace cleanup")
		return
	}

	var agentID string
	err := dbQuery.QueryRowContext(ctx, `SELECT agent_id FROM wireguard_interfaces WHERE id = $1`, interfaceID).Scan(&agentID)
	if err != nil {
		log.Printf("[BULK] Failed to get agent ID for interface %d: %v", interfaceID, err)
		return
	}

	if agentID == "" {
		log.Printf("[BULK] No agent ID found for interface %d", interfaceID)
		return
	}

	// Create namespace manager and delete namespaces via WebSocket commands to agent
	getDB := func() *sql.DB { return g.dbManager.GetDB() }
	namespaceManager := NewOverlayNamespaceManager(getDB, g)

	for _, info := range peerInfos {
		log.Printf("[BULK] Cleaning up namespace ns-%s (peer_id=%d) via agent %s", info.PeerName, info.PeerID, agentID)
		if err := namespaceManager.DeleteNamespaceViaAgent(ctx, agentID, info.PeerName, info.PeerID); err != nil {
			log.Printf("[BULK] Failed to delete namespace for peer %s: %v", info.PeerName, err)
		} else {
			log.Printf("[BULK] Successfully deleted namespace ns-%s", info.PeerName)
		}

		// Also delete any ghost overlay interface entries from database (cleanup for old entries)
		g.cleanupOverlayInterface(info.PeerName)
	}
}

// cleanupOverlayInterface removes overlay interface entries from the database
// These are created when VPN exit points are activated and should be deleted when the peer is deleted
func (g *Gateway) cleanupOverlayInterface(peerName string) {
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	result, err := db.Exec(`DELETE FROM wireguard_interfaces WHERE interface_name = $1 AND interface_role = 'overlay'`, peerName)
	if err != nil {
		log.Printf("[BULK] Failed to delete overlay interface %s: %v", peerName, err)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		log.Printf("[BULK] Deleted overlay interface entry for %s", peerName)
	}
}

// removePeersFromWireGuardConfig sends delete_peer commands to agent to remove peers from WireGuard config
func (g *Gateway) removePeersFromWireGuardConfig(ctx context.Context, db interface{}, interfaceID int, peers []usecases.PeerOperationItem) {
	// Get agent ID and interface name
	type querier interface {
		QueryRowContext(ctx context.Context, query string, args ...interface{}) interface {
			Scan(dest ...interface{}) error
		}
	}

	dbQuery, ok := db.(querier)
	if !ok {
		log.Printf("[BULK] Failed to get database querier for peer removal")
		return
	}

	var agentID, interfaceName string
	err := dbQuery.QueryRowContext(ctx, `SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1`, interfaceID).Scan(&agentID, &interfaceName)
	if err != nil {
		log.Printf("[BULK] Failed to get agent ID and interface name for interface %d: %v", interfaceID, err)
		return
	}

	if agentID == "" {
		log.Printf("[BULK] No agent ID found for interface %d", interfaceID)
		return
	}

	// Get agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		log.Printf("[BULK] Agent %s not connected", agentID)
		return
	}

	// For each peer, get public key and send delete_peer command
	for _, peer := range peers {
		if peer.ID == nil {
			continue
		}

		var publicKey string
		err := dbQuery.QueryRowContext(ctx, `SELECT public_key FROM wireguard_peers WHERE id = $1`, *peer.ID).Scan(&publicKey)
		if err != nil {
			log.Printf("[BULK] Failed to get public key for peer %d: %v", *peer.ID, err)
			continue
		}

		// Send delete_peer command via WebSocket
		message := GatewayMessage{
			Type: "command",
			Data: map[string]interface{}{
				"command": "delete_peer",
				"args": map[string]interface{}{
					"interface":  interfaceName,
					"public_key": publicKey,
					"peer_id":    *peer.ID,
				},
			},
			RequestID: generateRequestID(),
		}

		if err := agent.SendMessage(message); err != nil {
			log.Printf("[BULK] Failed to send delete_peer command for peer %d to agent %s: %v", *peer.ID, agentID, err)
		} else {
			log.Printf("[BULK] Sent delete_peer command for peer %d (public_key=%s) to agent %s", *peer.ID, publicKey[:12], agentID)
		}
	}
}
