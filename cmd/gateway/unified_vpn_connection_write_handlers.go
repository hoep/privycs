package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleCreateUnifiedConnection handles POST /api/v1/vpn/interfaces/{protocol}/{id}/connections
func (g *Gateway) HandleCreateUnifiedConnection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	// Get interface to find agent_id
	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, interfaceID)
	if err != nil {
		logger.Error("HandleCreateUnifiedConnection get interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get interface", nil)
		return
	}
	if iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	var req CreateUnifiedConnectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Basic validation
	if req.ConnectionName == "" {
		respondWithError(w, http.StatusBadRequest, "connection_name is required", nil)
		return
	}

	// Dispatch to protocol-specific handler
	switch protocol {
	case "wireguard":
		g.createWireGuardConnectionUnified(w, r, iface, req)
	case "openvpn":
		g.createOpenVPNConnectionUnified(w, r, req)
	case "ipsec":
		respondWithError(w, http.StatusNotImplemented, "IPSec connections not yet implemented", nil)
	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
	}
}

// systemAccountUserID owns infrastructure peers (site-to-site, routers); the
// network-access ACL grants it unconditional access.
const systemAccountUserID = "system"

// HandleUpdateUnifiedConnection handles PUT /api/v1/vpn/connections/{protocol}/{id}
func (g *Gateway) HandleUpdateUnifiedConnection(w http.ResponseWriter, r *http.Request) {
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
		logger.Error("HandleUpdateUnifiedConnection get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}
	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	var req UpdateUnifiedConnectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Only client devices are owned by users. A site-to-site or router peer
	// belongs to the system account (its access rules depend on it), and an
	// owner that does not exist was stored as is for OpenVPN and IPsec.
	if req.UserID != nil {
		if (conn.UserID != nil && *conn.UserID == systemAccountUserID) || *req.UserID == systemAccountUserID ||
			(conn.InterfaceRole != "" && conn.InterfaceRole != "server" && conn.InterfaceRole != "overlay_clients") {
			respondWithError(w, http.StatusConflict, "only client devices can be assigned to a user", nil)
			return
		}
		if *req.UserID != "" {
			var exists bool
			if err := g.dbManager.GetDB().QueryRowContext(ctx,
				"SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)", *req.UserID).Scan(&exists); err != nil || !exists {
				respondWithError(w, http.StatusBadRequest, "user not found", nil)
				return
			}
		}
	}

	// Handle user_id assignment (DB-only, no agent command needed)
	if req.UserID != nil {
		tableName := ""
		idColumn := ""
		switch protocol {
		case "wireguard":
			tableName = "wireguard_peers"
			idColumn = "id"
		case "openvpn":
			tableName = "openvpn_clients"
			idColumn = "id"
		case "ipsec":
			tableName = "ipsec_connections"
			idColumn = "id"
		}
		if tableName != "" {
			userID := *req.UserID
			var dbErr error
			if userID == "" {
				dbErr = g.dbManager.GetDB().QueryRowContext(ctx,
					"UPDATE "+tableName+" SET user_id = NULL WHERE "+idColumn+" = $1 RETURNING "+idColumn, id).Err()
			} else {
				dbErr = g.dbManager.GetDB().QueryRowContext(ctx,
					"UPDATE "+tableName+" SET user_id = $1 WHERE "+idColumn+" = $2 RETURNING "+idColumn, userID, id).Err()
			}
			if dbErr != nil {
				logger.Error("HandleUpdateUnifiedConnection user_id update: %v", dbErr)
				respondWithError(w, http.StatusInternalServerError, "failed to update user assignment", nil)
				return
			}
			logger.Info("Updated %s connection %d user_id to %q", protocol, id, userID)
			// The device now has its new owner's grants.
			if !testing.Testing() {
				go g.syncNetworkAccessToAllAgents()
			}
		}
	}

	// Check if there are protocol-specific fields to update (beyond user_id)
	hasProtocolFields := req.ConnectionName != nil || req.AllowedIPs != nil ||
		req.Endpoint != nil || req.PersistentKeepalive != nil ||
		req.RoutingProviderPeerID != nil || req.RoutingPolicy != nil ||
		req.ProtocolConfig != nil

	// Dispatch to protocol-specific update (skip if only user_id was changed)
	if hasProtocolFields {
		switch protocol {
		case "wireguard", "openvpn":
			g.updateConnectionUnified(w, r, conn, req)
			return

		case "ipsec":
			// IPSec connections are managed via swanctl; user_id is DB-only
			logger.Info("IPSec connection %d updated (DB fields only)", id)

		default:
			respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
			return
		}
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "updating"}); err != nil {
		logger.Error("HandleUpdateUnifiedConnection encode: %v", err)
	}
}
