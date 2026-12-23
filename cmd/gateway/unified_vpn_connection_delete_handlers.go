package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleDeleteUnifiedConnection handles DELETE /api/v1/vpn/connections/{protocol}/{id}
func (g *Gateway) HandleDeleteUnifiedConnection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid connection ID", nil)
		return
	}

	// Get connection to find interface and agent
	conn, err := g.unifiedVPNRepo.GetConnection(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleDeleteUnifiedConnection get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}
	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	// Twin-clone guard: managed digital-twin clones are read-only.
	// Per-protocol single-delete handlers (HandleDeleteIPSecConnection,
	// HandleDeletePeer, HandleDeleteOpenVPNClient) all enforce this; this
	// unified route bypassed the check and let clone connections be
	// deleted without unlinking the twin.
	if !g.enforceNotManagedTwinClone(ctx, w, protocol, conn.InterfaceID) {
		return
	}

	// Dispatch to protocol-specific delete
	switch protocol {
	case "wireguard":
		// obfuscation_enabled selects the AWG conf dir + tool on the agent
		// (issue #10) so the peer is removed from the obfuscated interface's
		// real config, not the vanilla /etc/wireguard/ path.
		obfEnabled, _ := repository.NewWireGuardSQL(g.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, conn.InterfaceID)
		cmdData := map[string]interface{}{
			"interface_name":      conn.InterfaceName,
			"peer_id":             id,
			"obfuscation_enabled": obfEnabled,
		}
		if conn.Identifier != nil {
			cmdData["public_key"] = *conn.Identifier
		}

		if err := g.sendUnifiedVPNCommand(conn.AgentID, "remove_wireguard_peer", cmdData); err != nil {
			logger.Error("HandleDeleteUnifiedConnection sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

	case "openvpn":
		// Revoke the certificate first; deleting only removed files and the
		// client's configuration kept working (revokeOpenVPNClientForRemoval).
		if _, err := g.revokeOpenVPNClientForRemoval(ctx, id); err != nil {
			respondWithError(w, http.StatusBadGateway, "The client was not deleted: "+err.Error(), nil)
			return
		}
		cmdData := map[string]interface{}{
			"interface_id":   conn.InterfaceID,
			"interface_name": conn.InterfaceName,
			"client_id":      id,
			"client_name":    conn.ConnectionName,
		}

		if err := g.sendUnifiedVPNCommand(conn.AgentID, "openvpn_delete_client", cmdData); err != nil {
			logger.Error("HandleDeleteUnifiedConnection sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

		// The agent deletes the .ovpn / CCD files but does NOT touch the
		// DB. Without this row delete the client survives and re-appears
		// on the next list fetch — the "delete does nothing" symptom.
		// Same pattern as the ipsec branch below.
		ovRepo := repository.NewOpenVPNSQL(g.dbManager.GetDB())
		_ = ovRepo.DeleteClientRoutingRules(ctx, id)
		if dbErr := ovRepo.DeleteClient(ctx, id); dbErr != nil {
			logger.Error("HandleDeleteUnifiedConnection DB delete (openvpn): %v", dbErr)
		}

	case "ipsec":
		// Agent's ipsecRemoveConnectionCommand at cmd/agent/ipsec_commands.go:901
		// requires interface_name + child_name (NOT connection_id).
		// child_name in swanctl.conf is what we store as connection_name
		// in the DB — it's the per-child-SA identifier inside the IKE
		// SA tunnel. v0.8.1.163's first cut sent connection_id and the
		// agent rejected with "interface_name and child_name are
		// required" (HTTP 500: "failed to send command to agent" in
		// the user's console).
		cmdData := map[string]interface{}{
			"interface_name": conn.InterfaceName,
			"child_name":     conn.ConnectionName,
		}

		if err := g.sendUnifiedVPNCommand(conn.AgentID, "ipsec_remove_connection", cmdData); err != nil {
			logger.Error("HandleDeleteUnifiedConnection sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

		// Backend agent only tears down the SA — does NOT delete the
		// row from the ipsec_connections table. Without this DB cleanup
		// the just-deleted connection re-appears on the next list
		// fetch (the unified view query reads from ipsec_connections
		// directly). Mirror what the OpenVPN delete chain does:
		// the agent deletes the .ovpn file and the gateway side handles
		// the DB row in a separate path. For IPSec we have no such
		// secondary path, so do the row delete here, atomically with
		// the agent dispatch.
		if dbErr := repository.NewIPSecSQL(g.dbManager.GetDB()).DeleteConnection(ctx, id); dbErr != nil {
			logger.Error("HandleDeleteUnifiedConnection DB delete (ipsec): %v", dbErr)
			// Don't 500 — the SA is already torn down on the agent.
			// The orphaned DB row is a separate cleanup concern.
		}

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "deleting"}); err != nil {
		logger.Error("HandleDeleteUnifiedConnection encode: %v", err)
	}
}

// HandleBulkDeleteUnifiedConnections handles POST /api/v1/vpn/connections/bulk-delete
// Deletes multiple connections across protocols. Orphaned connections (not in config file)
// are deleted directly from DB without contacting the agent.
//
// Request: {"connection_ids": [{"protocol": "wireguard", "id": 123}, ...]}
// Response: {"total": 5, "success": 4, "failed": 1, "results": [...]}
func (g *Gateway) HandleBulkDeleteUnifiedConnections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		ConnectionIDs []struct {
			Protocol string `json:"protocol"`
			ID       int    `json:"id"`
		} `json:"connection_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if len(req.ConnectionIDs) == 0 {
		respondWithError(w, http.StatusBadRequest, "no connections specified", nil)
		return
	}
	if len(req.ConnectionIDs) > 500 {
		respondWithError(w, http.StatusBadRequest, "maximum 500 connections per batch", nil)
		return
	}

	type result struct {
		Protocol string `json:"protocol"`
		ID       int    `json:"id"`
		Success  bool   `json:"success"`
		Error    string `json:"error,omitempty"`
		Method   string `json:"method,omitempty"` // "agent" or "db_direct" (orphan)
	}

	results := make([]result, 0, len(req.ConnectionIDs))
	successCount := 0

	for _, connRef := range req.ConnectionIDs {
		conn, err := g.unifiedVPNRepo.GetConnection(ctx, connRef.Protocol, connRef.ID)
		if err != nil || conn == nil {
			results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: false, Error: "not found"})
			continue
		}

		// Twin-clone guard: managed digital-twin clones are read-only.
		// Per-protocol single-delete handlers all call enforceNotManagedTwinClone
		// before touching the row; this bulk path bypassed that check and
		// silently let a clone's connections be deleted without unlinking
		// the twin first. Use the lower-level isManagedTwinClone() so we
		// can record a per-row failure instead of writing a single 409
		// response that would abort the whole batch.
		if conn.InterfaceID != 0 && isManagedTwinClone(ctx, g.dbManager.GetDB(), connRef.Protocol, conn.InterfaceID) {
			results = append(results, result{
				Protocol: connRef.Protocol, ID: connRef.ID, Success: false,
				Error: "managed digital-twin clone is read-only — unlink the twin or edit the source interface",
			})
			continue
		}

		// Check if connection is an orphan (not in config file on agent).
		// Orphaned connections can be deleted directly from DB without agent.
		// WireGuard: in_config_file column. OpenVPN: certificate_revoked or missing CCD.
		// IPSec: connections are always agent-managed (no orphan detection yet).
		isOrphan := false
		if connRef.Protocol == "wireguard" {
			var inConfig bool
			_ = g.dbManager.GetDB().QueryRowContext(ctx,
				"SELECT COALESCE(in_config_file, false) FROM wireguard_peers WHERE id = $1",
				connRef.ID).Scan(&inConfig)
			isOrphan = !inConfig
		} else if connRef.Protocol == "openvpn" {
			var revoked bool
			_ = g.dbManager.GetDB().QueryRowContext(ctx,
				"SELECT COALESCE(certificate_revoked, false) FROM openvpn_clients WHERE id = $1",
				connRef.ID).Scan(&revoked)
			// Revoked clients can be safely deleted from DB (cert already invalidated)
			isOrphan = revoked
		}

		if isOrphan {
			// Direct DB delete — no agent needed
			deleteTable := "wireguard_peers"
			if connRef.Protocol == "openvpn" {
				deleteTable = "openvpn_clients"
			}
			_, dbErr := g.dbManager.GetDB().ExecContext(ctx,
				fmt.Sprintf("DELETE FROM %s WHERE id = $1", deleteTable), connRef.ID)
			if dbErr != nil {
				results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: false, Error: dbErr.Error(), Method: "db_direct"})
			} else {
				results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: true, Method: "db_direct"})
				successCount++
			}
			continue
		}

		// Send delete to agent
		var cmdErr error
		switch connRef.Protocol {
		case "wireguard":
			// obfuscation_enabled selects the AWG conf dir + tool on the
			// agent (issue #10) for obfuscated interfaces.
			obfEnabled, _ := repository.NewWireGuardSQL(g.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, conn.InterfaceID)
			cmdData := map[string]interface{}{
				"interface_name":      conn.InterfaceName,
				"peer_id":             connRef.ID,
				"obfuscation_enabled": obfEnabled,
			}
			if conn.Identifier != nil {
				cmdData["public_key"] = *conn.Identifier
			}
			cmdErr = g.sendUnifiedVPNCommand(conn.AgentID, "remove_wireguard_peer", cmdData)

		case "openvpn":
			cmdData := map[string]interface{}{
				"interface_id":   conn.InterfaceID,
				"interface_name": conn.InterfaceName,
				"client_id":      connRef.ID,
				"client_name":    conn.ConnectionName,
			}
			// Revoke the certificate first (see the single delete above).
			if _, revokeErr := g.revokeOpenVPNClientForRemoval(ctx, connRef.ID); revokeErr != nil {
				cmdErr = revokeErr
			} else {
				cmdErr = g.sendUnifiedVPNCommand(conn.AgentID, "openvpn_delete_client", cmdData)
			}
			// Agent deletes the .ovpn/CCD files only — remove the DB row
			// here too, same as the ipsec branch.
			if cmdErr == nil {
				ovRepo := repository.NewOpenVPNSQL(g.dbManager.GetDB())
				_ = ovRepo.DeleteClientRoutingRules(ctx, connRef.ID)
				if dbErr := ovRepo.DeleteClient(ctx, connRef.ID); dbErr != nil {
					logger.Error("HandleBulkDeleteUnifiedConnections DB delete (openvpn): %v", dbErr)
				}
			}

		case "ipsec":
			// Agent expects interface_name + child_name; child_name maps
			// to the swanctl child SA identifier which we store as
			// connection_name in the DB. See HandleDeleteUnifiedConnection's
			// ipsec branch for the full rationale.
			cmdData := map[string]interface{}{
				"interface_name": conn.InterfaceName,
				"child_name":     conn.ConnectionName,
			}
			cmdErr = g.sendUnifiedVPNCommand(conn.AgentID, "ipsec_remove_connection", cmdData)
			// Best-effort row delete after agent SA-teardown — same
			// reason as in single-delete: agent doesn't manage the DB row.
			if cmdErr == nil {
				if dbErr := repository.NewIPSecSQL(g.dbManager.GetDB()).DeleteConnection(ctx, connRef.ID); dbErr != nil {
					logger.Error("HandleBulkDeleteUnifiedConnections DB delete (ipsec): %v", dbErr)
				}
			}

		default:
			results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: false, Error: "unsupported protocol"})
			continue
		}

		if cmdErr != nil {
			results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: false, Error: cmdErr.Error(), Method: "agent"})
		} else {
			results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: true, Method: "agent"})
			successCount++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"total":   len(req.ConnectionIDs),
		"success": successCount,
		"failed":  len(req.ConnectionIDs) - successCount,
		"results": results,
	})
}

// HandleDisconnectUnifiedConnection handles POST /api/v1/vpn/connections/{protocol}/{id}/disconnect
// Note: Only applicable to OpenVPN clients. WireGuard peers cannot be forcibly disconnected.
func (g *Gateway) HandleDisconnectUnifiedConnection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid connection ID", nil)
		return
	}

	// Get connection
	conn, err := g.unifiedVPNRepo.GetConnection(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleDisconnectUnifiedConnection get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}
	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	// Only OpenVPN supports active disconnection
	switch protocol {
	case "wireguard":
		// WireGuard peers cannot be disconnected - they are stateless
		respondWithError(w, http.StatusBadRequest, "WireGuard peers cannot be forcibly disconnected", nil)
		return

	case "openvpn":
		if !conn.IsConnected {
			respondWithError(w, http.StatusBadRequest, "client is not connected", nil)
			return
		}

		cmdData := map[string]interface{}{
			"interface_name": conn.InterfaceName,
			"client_id":      id,
			"client_name":    conn.ConnectionName,
		}
		if conn.CertificateCN != nil {
			cmdData["common_name"] = *conn.CertificateCN
		}

		if err := g.sendUnifiedVPNCommand(conn.AgentID, "openvpn_disconnect_client", cmdData); err != nil {
			logger.Error("HandleDisconnectUnifiedConnection sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "disconnecting"}); err != nil {
		logger.Error("HandleDisconnectUnifiedConnection encode: %v", err)
	}
}
