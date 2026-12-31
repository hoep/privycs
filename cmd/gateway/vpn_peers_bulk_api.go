package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	body, err := io.ReadAll(r.Body)
	if err != nil || json.Unmarshal(body, &request) != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Set interface ID from URL (override any value in request body)
	request.InterfaceID = interfaceID

	// Validate interface exists and user has access
	if err := g.validateInterfaceAccess(ctx, db, interfaceID); err != nil {
		respondWithError(w, http.StatusNotFound, err.Error(), err)
		return
	}
	// Bulk add or remove on a managed twin clone: refused like a single one.
	if !g.enforceNotManagedTwinClone(r.Context(), w, "wireguard", interfaceID) {
		return
	}

	// Result variable for response
	var result *usecases.BulkOperationResult

	keepalives, onlyKeepalive := bulkKeepalives(body)
	switch {
	case request.Type == usecases.BulkPeerOperationRemove:
		if len(request.Peers) == 0 {
			respondWithError(w, http.StatusBadRequest, "No valid peers found for deletion", nil)
			return
		}
		result = runBulkPeers(request.Peers, func(_, peerID int) (string, error) {
			return g.bulkDeletePeer(ctx, db, peerID)
		})
		logger.Info("Bulk peer deletion completed (total=%d, success=%d, failed=%d)",
			result.TotalCount, result.SuccessCount, result.FailureCount)
		if result.SuccessCount > 0 {
			go g.refreshWebPKINginx()
		}
	case request.Type == usecases.BulkPeerOperationUpdate && onlyKeepalive:
		result = runBulkPeers(request.Peers, func(i, peerID int) (string, error) {
			return g.bulkSetPeerKeepalive(ctx, db, peerID, keepalives[i])
		})
		logger.Info("Bulk keepalive update completed (total=%d, success=%d, failed=%d)",
			result.TotalCount, result.SuccessCount, result.FailureCount)
	default:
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

// bulkKeepalives returns the keepalive of each peer when a bulk update sets
// nothing else. 0 (off) counts as a value.
func bulkKeepalives(body []byte) ([]int, bool) {
	var req struct {
		Peers []map[string]json.RawMessage `json:"peers"`
	}
	if json.Unmarshal(body, &req) != nil || len(req.Peers) == 0 {
		return nil, false
	}
	out := make([]int, len(req.Peers))
	for i, p := range req.Peers {
		raw, ok := p["persistent_keepalive"]
		if _, hasID := p["id"]; !ok || !hasID || len(p) != 2 || json.Unmarshal(raw, &out[i]) != nil {
			return nil, false
		}
	}
	return out, true
}

// runBulkPeers applies op to each peer and records what came of it.
func runBulkPeers(peers []usecases.PeerOperationItem, op func(i, peerID int) (peerName string, err error)) *usecases.BulkOperationResult {
	res := &usecases.BulkOperationResult{TotalCount: len(peers), StartedAt: time.Now()}
	for i, p := range peers {
		r := usecases.PeerOperationResult{Index: i, PeerID: p.ID}
		err := errors.New("no peer id given")
		if p.ID != nil {
			r.PeerName, err = op(i, *p.ID)
		}
		if err != nil {
			r.Error = err.Error()
			res.FailureCount++
		} else {
			r.Success = true
			res.SuccessCount++
		}
		res.Results = append(res.Results, r)
	}
	res.CompletedAt = time.Now()
	res.DurationMs = res.CompletedAt.Sub(res.StartedAt).Milliseconds()
	res.PartialSuccess = res.SuccessCount > 0 && res.FailureCount > 0
	return res
}

// loadPeerForBulk loads a peer with its own interface and site: a selection may
// span several interfaces. A peer of a managed twin is refused like in the
// single operations.
func (g *Gateway) loadPeerForBulk(ctx context.Context, db *sql.DB, peerID int) (wgPeerTunnel, string, error) {
	t, err := loadWGPeerTunnel(ctx, db, peerID)
	if errors.Is(err, sql.ErrNoRows) {
		return t, "", errors.New("peer not found")
	}
	if err != nil {
		return t, "", err
	}
	name := t.peerName
	if !isTwinEngineWriter(ctx) && isManagedTwinClone(ctx, db, "wireguard", t.interfaceID) {
		return t, name, errors.New("managed digital-twin clone is read-only, edit the source interface")
	}
	if g.GetAgentByID(t.agentID) == nil {
		return t, name, errors.New("the site is offline")
	}
	return t, name, nil
}

// bulkDeletePeer removes one peer from its site and then from the database. If
// the site does not confirm, the peer stays as it was.
func (g *Gateway) bulkDeletePeer(ctx context.Context, db *sql.DB, peerID int) (string, error) {
	t, name, err := g.loadPeerForBulk(ctx, db, peerID)
	if err != nil {
		return name, err
	}
	if err := exitsInUse(ctx, db, repository.WireGuardExit, peerID); err != nil {
		return name, err
	}
	if err := g.endConnectDeviceClients(ctx, peerID, t.agentID); err != nil {
		return name, err
	}
	wgRepo := repository.NewWireGuardSQL(db)
	if err := wgRepo.MarkPeerPendingDeletionInactive(ctx, peerID); err != nil {
		return name, err
	}

	command, args := "remove_wireguard_peer", map[string]interface{}{
		"interface":           t.interfaceName,
		"public_key":          t.publicKey,
		"obfuscation_enabled": t.obfuscated,
	}
	if t.isExit() {
		namespace := t.namespace
		if namespace == "" {
			namespace = "ns-" + name
		}
		command, args = "delete_overlay_namespace", map[string]interface{}{
			"peer_id":   peerID,
			"peer_name": name,      // Agent derives namespace + config path from peer_name
			"namespace": namespace, // Legacy fallback for backwards compatibility
		}
	}
	if _, err := g.SendCommandAndWait(t.agentID, command, args, 30*time.Second); err != nil {
		if undoErr := wgRepo.UnmarkPeerPendingDeletion(context.WithoutCancel(ctx), peerID); undoErr != nil {
			logger.Error("[BULK] Peer %d stays marked for deletion: %v", peerID, undoErr)
		}
		return name, fmt.Errorf("the site did not remove it: %w", err)
	}
	if _, err := wgRepo.DeletePeer(ctx, peerID); err != nil {
		return name, fmt.Errorf("removed from the site, but not from the database: %w", err)
	}
	g.propagateToTwins(ctx, "wireguard", t.interfaceID)
	return name, nil
}

// bulkSetPeerKeepalive changes one peer's keepalive on its site and in the
// database.
func (g *Gateway) bulkSetPeerKeepalive(ctx context.Context, db *sql.DB, peerID, keepalive int) (string, error) {
	if keepalive < 0 || keepalive > 65535 {
		return "", errors.New("keepalive must be between 0 and 65535")
	}
	defer lockWGPeer(peerID)()
	t, name, err := g.loadPeerForBulk(ctx, db, peerID)
	if err != nil {
		return name, err
	}
	next := t
	next.keepalive = keepalive
	if _, err := g.changeWGPeerOnSite(t, next); err != nil {
		return name, fmt.Errorf("the site did not apply it: %w", err)
	}
	exitBefore, err := readExitTunnelValues(ctx, db, peerID)
	if err != nil {
		return name, err
	}
	if _, err := db.ExecContext(ctx,
		`UPDATE wireguard_peers SET persistent_keepalive = $1, updated_at = NOW() WHERE id = $2`, keepalive, peerID); err != nil {
		return name, err
	}
	if res := g.applyExitTunnelChange(ctx, db, peerID, exitBefore); res.err != nil {
		return name, fmt.Errorf("saved, but the running exit was not updated: %w", res.err)
	}
	g.propagateToTwins(ctx, "wireguard", t.interfaceID)
	return name, nil
}
