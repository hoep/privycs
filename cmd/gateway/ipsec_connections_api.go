package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// ============================================================================
// IPSec Connection API Handlers (Child SAs / Peers)
// ============================================================================

// HandleGetIPSecConnections returns all IPSec connections with optional filtering.
// GET /api/v1/ipsec/connections
func (g *Gateway) HandleGetIPSecConnections(w http.ResponseWriter, r *http.Request) {
	interfaceIDStr := r.URL.Query().Get("interface_id")
	isConnectedStr := r.URL.Query().Get("is_connected")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100
	offset := 0
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	filter := &IPSecConnectionFilter{
		Limit:  limit,
		Offset: offset,
	}
	if interfaceIDStr != "" {
		if id, err := strconv.Atoi(interfaceIDStr); err == nil {
			filter.InterfaceID = &id
		}
	}
	if isConnectedStr != "" {
		connected := isConnectedStr == "true"
		filter.IsConnected = &connected
	}

	connections, total, err := g.getIPSecConnections(r.Context(), filter)
	if err != nil {
		logger.Error("Failed to get IPSec connections: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve connections", nil)
		return
	}

	response := make([]IPSecConnectionResponse, 0, len(connections))
	for _, conn := range connections {
		response = append(response, convertIPSecConnectionToResponse(conn))
	}

	// Enrich with MTU fragmentation warnings for overlay_clients
	g.enrichIPSecConnectionMtuWarnings(r.Context(), response)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"connections": response,
		"total":       total,
		"limit":       limit,
		"offset":      offset,
	})
}

// HandleGetIPSecConnection returns a single IPSec connection by ID.
// GET /api/v1/ipsec/connections/{id}
func (g *Gateway) HandleGetIPSecConnection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	conn, err := g.getIPSecConnectionByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Connection not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec connection %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve connection", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertIPSecConnectionToResponse(*conn))
}

// HandleCreateIPSecConnection creates a new IPSec connection (child SA).
// POST /api/v1/ipsec/interfaces/{id}/connections
func (g *Gateway) HandleCreateIPSecConnection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "ipsec", interfaceID) {
		return
	}

	var req CreateIPSecConnectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Override interface_id from path
	req.InterfaceID = interfaceID

	// Validate required fields
	if ve := services.ValidateIPSecConnectionCreate(req.ConnectionName); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}
	if ve := services.ValidateExpiresAtFuture(req.ExpiresAt, time.Now()); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}

	// Get parent interface
	iface, err := g.getIPSecInterfaceByID(r.Context(), interfaceID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Site-to-site IPSec connections have no human owner; assign the built-in
	// 'system' user so the network-access layer treats them as an owned peer
	// (same ownership model as WireGuard site-to-site peers -- see
	// SiteToSiteSQL.UpsertS2SPeer). Scoped to s2s interfaces and only when no
	// explicit user was supplied, so road-warrior and overlay connections keep
	// their real owner.
	req.UserID = resolveS2SConnectionOwner(req.UserID, iface.InterfaceType)

	// A client that signs in with a certificate needs an identity: the
	// certificate is issued for it, and the site recognises the client by it.
	issuesCert := iface.issuesClientCerts()
	if issuesCert && (req.RemoteID == nil || strings.TrimSpace(*req.RemoteID) == "") {
		derived := deriveIPSecRemoteIDFromConnectionName(req.ConnectionName, derefString(iface.LocalID))
		req.RemoteID = &derived
	}
	if msg, err := g.checkIPSecClientFree(r.Context(), interfaceID, 0, req.ConnectionName, derefString(req.RemoteID)); err != nil {
		logger.Error("Check for an existing IPSec client on interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to check the existing clients", nil)
		return
	} else if msg != "" {
		respondWithError(w, http.StatusConflict, msg, nil)
		return
	}

	if req.RemoteCertID != nil {
		if msg, err := g.checkIPSecClientCertificate(r.Context(), interfaceID, *req.RemoteCertID); err != nil {
			logger.Error("Check of IPSec certificate %d: %v", *req.RemoteCertID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to check the certificate", nil)
			return
		} else if msg != "" {
			respondWithError(w, http.StatusBadRequest, msg, nil)
			return
		}
	}

	// Verify agent is connected
	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		respondSiteOffline(w)
		return
	}

	// Send command to agent to add connection
	msg := GatewayMessage{
		Type:      "ipsec_add_connection",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name":  iface.InterfaceName,
			"interface_id":    interfaceID,
			"connection_name": req.ConnectionName,
			"child_name":      req.ConnectionName,
			"remote_id":       req.RemoteID,
			"remote_address":  req.RemoteAddress,
			"local_ts":        req.LocalTS,
			"remote_ts":       services.ResolveConnectionRemoteTS(req.RemoteTS, req.PeerNetworks),
		},
	}

	logger.Info("Sending ipsec_add_connection command for connection %s on interface %s", req.ConnectionName, iface.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Failed to add IPSec connection on agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to add connection on agent", err)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			respondWithError(w, http.StatusInternalServerError, "Connection creation failed: "+errMsg, nil)
			return
		}
	}

	// Create connection in database
	created, err := g.createIPSecConnection(r.Context(), &req)
	if err != nil {
		logger.Error("Failed to create IPSec connection in DB: %v", err)
		if _, undoErr := g.SendCommandAndWait(iface.AgentID, "ipsec_remove_connection", map[string]interface{}{
			"interface_name": iface.InterfaceName, "child_name": req.ConnectionName,
		}, ipsecCommandTimeout); undoErr != nil {
			logger.Warning("IPSec client %q stays configured on %s without a database entry: %v", req.ConnectionName, iface.InterfaceName, undoErr)
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to create connection", nil)
		return
	}

	// Auto-generate the client certificate, unless one was chosen
	if issuesCert && req.RemoteCertID == nil {
		g.autoIssueClientCert(r.Context(), iface, created)
	}

	// Re-fetch to include the updated remote_cert_id
	created, _ = g.getIPSecConnectionByID(r.Context(), created.ID)

	// With post-quantum PPKs on, the new client's key must reach strongSwan.
	g.afterIPSecClientChange(r.Context(), interfaceID)

	// Rebuild NGINX access control (new IPSec connection may affect allowed IPs)
	go g.refreshWebPKINginx()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertIPSecConnectionToResponse(*created))
}

// HandleDeleteIPSecConnection deletes an IPSec connection.
// DELETE /api/v1/ipsec/connections/{id}
func (g *Gateway) HandleDeleteIPSecConnection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "ipsec", resolveIPSecConnInterface(r.Context(), g.dbManager.GetDB(), id)) {
		return
	}

	if err := g.removeIPSecClient(r.Context(), id); err != nil {
		respondIPSecClientNotRemoved(w, id, err)
		return
	}

	// Rebuild NGINX access control (deleted IPSec connection may affect allowed IPs)
	go g.refreshWebPKINginx()

	w.WriteHeader(http.StatusNoContent)
}

// HandleUpdateIPSecConnection updates an IPSec connection's metadata (name, device_type).
// PUT /api/v1/ipsec/connections/{id}
func (g *Gateway) HandleUpdateIPSecConnection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "ipsec", resolveIPSecConnInterface(r.Context(), g.dbManager.GetDB(), id)) {
		return
	}

	var req UpdateIPSecConnectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	defer lockChange("ipsec-connection", id)()

	// Get existing connection
	conn, err := g.getIPSecConnectionByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Connection not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec connection %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve connection", nil)
		return
	}

	// Build dynamic UPDATE query
	db := g.dbManager.GetDB()
	setClauses := []string{"updated_at = NOW()"}
	args := []interface{}{}
	argIdx := 1

	if ve := services.ValidateExpiresAtFuture(req.ExpiresAt, time.Now()); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}

	// The name is only a label. The identity (remote_id) is what the client
	// signs in with: its certificate and its profile carry it. A rename leaves
	// both alone, so a renamed client stays connected; a new identity needs a
	// new certificate and a new profile.
	newName := conn.ConnectionName
	if req.ConnectionName != nil && strings.TrimSpace(*req.ConnectionName) != "" {
		newName = strings.TrimSpace(*req.ConnectionName)
	}
	identityChanged := req.RemoteID != nil && strings.TrimSpace(*req.RemoteID) != derefString(conn.RemoteID)
	newRemoteID := derefString(conn.RemoteID)
	if identityChanged {
		newRemoteID = strings.TrimSpace(*req.RemoteID)
		if newRemoteID == "" && conn.RemoteCertID != nil {
			respondWithError(w, http.StatusBadRequest, "The client signs in with a certificate and needs a remote ID", nil)
			return
		}
		req.RemoteID = &newRemoteID
	}
	if newName != conn.ConnectionName || identityChanged {
		if msg, err := g.checkIPSecClientFree(r.Context(), conn.InterfaceID, id, newName, newRemoteID); err != nil {
			logger.Error("Check for an existing IPSec client on interface %d: %v", conn.InterfaceID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to check the existing clients", nil)
			return
		} else if msg != "" {
			respondWithError(w, http.StatusConflict, msg, nil)
			return
		}
	}
	if req.RemoteCertID != nil {
		if msg, err := g.checkIPSecClientCertificate(r.Context(), conn.InterfaceID, *req.RemoteCertID); err != nil {
			logger.Error("Check of IPSec certificate %d: %v", *req.RemoteCertID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to check the certificate", nil)
			return
		} else if msg != "" {
			respondWithError(w, http.StatusBadRequest, msg, nil)
			return
		}
	}
	before, err := g.loadIPSecClientSession(r.Context(), id)
	if err != nil {
		logger.Error("Failed to load IPSec client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve connection", nil)
		return
	}

	// Reissue the certificate before anything is stored, so a failure leaves
	// the client as it was. A client without a certificate (pre-shared key,
	// EAP) has nothing to reissue; one that gets another certificate assigned
	// in the same step keeps that one.
	if identityChanged && conn.RemoteCertID != nil && req.RemoteCertID == nil {
		newCN := newRemoteID
		if at := strings.Index(newCN, "@"); at > 0 {
			newCN = newCN[:at]
		}
		sans := services.BuildIPSecClientCertSANs(newCN, g.ipsecInterfaceLocalID(r.Context(), conn.InterfaceID), newRemoteID)
		if err := g.reissueIPSecCertForConnection(r.Context(), conn.ID, *conn.RemoteCertID, newCN, sans); err != nil {
			logger.Error("Cert reissue failed for connection %d: %v", conn.ID, err)
			respondWithError(w, http.StatusInternalServerError,
				"The client was not changed: no certificate could be issued for the new identity", nil)
			return
		}
	}

	if newName != conn.ConnectionName {
		setClauses = append(setClauses, fmt.Sprintf("connection_name = $%d", argIdx))
		args = append(args, newName)
		argIdx++
	}
	if req.DeviceType != nil && *req.DeviceType != "" {
		// Validate device_type against whitelist
		validTypes := map[string]bool{
			"mobile": true, "laptop": true, "desktop": true, "server": true,
			"router": true, "iot": true, "vpn_exit": true, "other": true,
		}
		deviceType := *req.DeviceType
		if !validTypes[deviceType] {
			deviceType = "other"
		}
		setClauses = append(setClauses, fmt.Sprintf("device_type = $%d", argIdx))
		args = append(args, deviceType)
		argIdx++
	}
	if req.RemoteID != nil {
		setClauses = append(setClauses, fmt.Sprintf("remote_id = $%d", argIdx))
		args = append(args, *req.RemoteID)
		argIdx++
	}
	if req.RemoteAddress != nil {
		setClauses = append(setClauses, fmt.Sprintf("remote_address = $%d", argIdx))
		args = append(args, *req.RemoteAddress)
		argIdx++
	}
	if req.RemoteCertID != nil {
		setClauses = append(setClauses, fmt.Sprintf("remote_cert_id = $%d", argIdx))
		args = append(args, *req.RemoteCertID)
		argIdx++
	}
	if req.PeerNetworks != nil {
		setClauses = append(setClauses, fmt.Sprintf("peer_networks = $%d", argIdx))
		args = append(args, pq.Array(*req.PeerNetworks))
		argIdx++
	}
	if req.ServerNetworks != nil {
		setClauses = append(setClauses, fmt.Sprintf("server_networks = $%d", argIdx))
		args = append(args, pq.Array(*req.ServerNetworks))
		argIdx++
	}

	if req.ClearExpiry || req.ExpiresAt != nil {
		var expiresAt *time.Time
		if !req.ClearExpiry {
			expiresAt = req.ExpiresAt
		}
		setClauses = append(setClauses, fmt.Sprintf("expires_at = $%d", argIdx))
		args = append(args, expiresAt)
		argIdx++
	}

	if len(args) == 0 {
		// Nothing to update
		g.respondJSON(w, convertIPSecConnectionToResponse(*conn))
		return
	}

	// #nosec G201 -- SET clause column names are hardcoded string literals above, not user input
	query := fmt.Sprintf("UPDATE ipsec_connections SET %s WHERE id = $%d",
		strings.Join(setClauses, ", "), argIdx)
	args = append(args, id)

	if _, err := db.ExecContext(r.Context(), query, args...); err != nil {
		logger.Error("Failed to update IPSec connection %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update connection", nil)
		return
	}

	// Return updated connection
	updated, err := g.getIPSecConnectionByID(r.Context(), id)
	if err != nil {
		logger.Error("Failed to get updated IPSec connection %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve updated connection", nil)
		return
	}

	// The old identity, its certificate and an expired access stop or start
	// counting on the site.
	warning := ""
	if identityChanged || req.RemoteCertID != nil || req.ClearExpiry || req.ExpiresAt != nil {
		warning = g.applyIPSecClientAccess(r.Context(), before, identityChanged || req.RemoteCertID != nil)
	}

	// If peer_networks, server_networks or the identity changed, regenerate the
	// interface config so the agent picks up the new selectors.
	if req.PeerNetworks != nil || req.ServerNetworks != nil || identityChanged {
		if updated.InterfaceID > 0 {
			go g.regenerateIPSecInterfaceConfig(r.Context(), updated.InterfaceID)
			logger.Info("peer_networks/server_networks changed on connection %d, regenerating interface %d config", id, updated.InterfaceID)
		}
	}

	response := convertIPSecConnectionToResponse(*updated)
	response.Warning = warning
	g.respondJSON(w, response)
}

// HandleInitiateIPSecConnection initiates an IPSec connection (child SA).
// POST /api/v1/ipsec/connections/{id}/initiate
func (g *Gateway) HandleInitiateIPSecConnection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	// Get existing connection
	conn, err := g.getIPSecConnectionByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Connection not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec connection %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve connection", nil)
		return
	}

	// Get parent interface
	iface, err := g.getIPSecInterfaceByID(r.Context(), conn.InterfaceID)
	if err != nil {
		logger.Error("Failed to get parent interface for connection %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve parent interface", nil)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		respondSiteOffline(w)
		return
	}

	// Send initiate command to agent
	msg := GatewayMessage{
		Type:      "ipsec_initiate",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name":  iface.InterfaceName,
			"interface_id":    conn.InterfaceID,
			"connection_name": conn.ConnectionName,
			"connection_id":   id,
		},
	}

	logger.Info("Sending ipsec_initiate command for connection %s", conn.ConnectionName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Failed to initiate IPSec connection on agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to initiate connection on agent", err)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			respondWithError(w, http.StatusInternalServerError, "Connection initiation failed: "+errMsg, nil)
			return
		}
	}

	// Update connection status in database
	if err := g.updateIPSecConnectionStatus(r.Context(), id, true); err != nil {
		logger.Warning("Failed to update connection status: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Connection initiated successfully",
	})
}

// HandleTerminateIPSecConnection terminates an IPSec connection (child SA).
// POST /api/v1/ipsec/connections/{id}/terminate
func (g *Gateway) HandleTerminateIPSecConnection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	session, err := g.loadIPSecClientSession(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Connection not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec connection %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve connection", nil)
		return
	}
	if !session.identifiable() {
		respondWithError(w, http.StatusConflict,
			"This client has neither an identity nor a certificate, so its session cannot be told from those of other clients", nil)
		return
	}

	// Only this client's sessions: every client of the interface runs under
	// the interface's name in strongSwan.
	if err := g.endIPSecClientSession(session); err != nil {
		logger.Error("Failed to terminate IPSec connection %d: %v", id, err)
		respondAgentCommandError(w, err)
		return
	}

	// Update connection status in database
	if err := g.updateIPSecConnectionStatus(r.Context(), id, false); err != nil {
		logger.Warning("Failed to update connection status: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Connection terminated successfully",
	})
}

// ============================================================================
// Database Operations
// ============================================================================

func (g *Gateway) getIPSecConnections(ctx context.Context, filter *IPSecConnectionFilter) ([]IPSecConnection, int, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT c.id, c.interface_id, c.connection_name, c.remote_id, c.remote_address,
		       c.local_ts, c.remote_ts, c.peer_networks, c.server_networks,
		       c.is_connected, c.connected_since, c.last_byte_delta_at,
		       c.bytes_in, c.bytes_out, c.packets_in, c.packets_out,
		       c.ike_sa_state, c.child_sa_state, c.rekey_time, c.user_id,
		       COALESCE(c.device_type, 'mobile') as device_type,
		       c.created_at, c.updated_at,
		       i.interface_name, i.agent_id,
		       c.virtual_ip, COALESCE(i.interface_role, '') as interface_role,
		       c.virtual_ip_ipv6, c.remote_cert_id, c.expires_at
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if filter.InterfaceID != nil {
		query += fmt.Sprintf(" AND c.interface_id = $%d", argIdx)
		args = append(args, *filter.InterfaceID)
		argIdx++
	}
	if filter.IsConnected != nil {
		query += fmt.Sprintf(" AND c.is_connected = $%d", argIdx)
		args = append(args, *filter.IsConnected)
		argIdx++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM ipsec_connections c WHERE 1=1"
	countArgs := []interface{}{}
	countIdx := 1
	if filter.InterfaceID != nil {
		countQuery += fmt.Sprintf(" AND c.interface_id = $%d", countIdx)
		countArgs = append(countArgs, *filter.InterfaceID)
		countIdx++
	}
	if filter.IsConnected != nil {
		countQuery += fmt.Sprintf(" AND c.is_connected = $%d", countIdx)
		countArgs = append(countArgs, *filter.IsConnected)
	}

	var total int
	if err := db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Add pagination
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY c.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	connections := []IPSecConnection{}
	err = readRows(rows, nil, func() error {
		var conn IPSecConnection
		err := rows.Scan(
			&conn.ID, &conn.InterfaceID, &conn.ConnectionName, &conn.RemoteID, &conn.RemoteAddress,
			pq.Array(&conn.LocalTS), pq.Array(&conn.RemoteTS), pq.Array(&conn.PeerNetworks), pq.Array(&conn.ServerNetworks),
			&conn.IsConnected, &conn.ConnectedSince, &conn.LastByteDeltaAt,
			&conn.BytesIn, &conn.BytesOut, &conn.PacketsIn, &conn.PacketsOut,
			&conn.IKESAState, &conn.ChildSAState, &conn.RekeyTime, &conn.UserID,
			&conn.DeviceType,
			&conn.CreatedAt, &conn.UpdatedAt,
			&conn.InterfaceName, &conn.AgentID,
			&conn.VirtualIP, &conn.InterfaceRole,
			&conn.VirtualIPv6, &conn.RemoteCertID, &conn.ExpiresAt,
		)
		connections = append(connections, conn)
		return err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("read IPSec connections: %w", err)
	}

	return connections, total, nil
}

func (g *Gateway) getIPSecConnectionByID(ctx context.Context, id int) (*IPSecConnection, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT c.id, c.interface_id, c.connection_name, c.remote_id, c.remote_address,
		       c.local_ts, c.remote_ts, c.peer_networks, c.server_networks,
		       c.is_connected, c.connected_since, c.last_byte_delta_at,
		       c.bytes_in, c.bytes_out, c.packets_in, c.packets_out,
		       c.ike_sa_state, c.child_sa_state, c.rekey_time, c.user_id,
		       COALESCE(c.device_type, 'mobile') as device_type,
		       c.created_at, c.updated_at,
		       i.interface_name, i.agent_id,
		       c.virtual_ip, COALESCE(i.interface_role, '') as interface_role,
		       c.virtual_ip_ipv6, c.remote_cert_id, c.expires_at
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1
	`

	var conn IPSecConnection
	err := db.QueryRowContext(ctx, query, id).Scan(
		&conn.ID, &conn.InterfaceID, &conn.ConnectionName, &conn.RemoteID, &conn.RemoteAddress,
		pq.Array(&conn.LocalTS), pq.Array(&conn.RemoteTS), pq.Array(&conn.PeerNetworks), pq.Array(&conn.ServerNetworks),
		&conn.IsConnected, &conn.ConnectedSince, &conn.LastByteDeltaAt,
		&conn.BytesIn, &conn.BytesOut, &conn.PacketsIn, &conn.PacketsOut,
		&conn.IKESAState, &conn.ChildSAState, &conn.RekeyTime, &conn.UserID,
		&conn.DeviceType,
		&conn.CreatedAt, &conn.UpdatedAt,
		&conn.InterfaceName, &conn.AgentID,
		&conn.VirtualIP, &conn.InterfaceRole,
		&conn.VirtualIPv6, &conn.RemoteCertID, &conn.ExpiresAt,
	)
	if err != nil {
		return nil, err
	}

	return &conn, nil
}

func (g *Gateway) getIPSecConnectionsByInterfaceID(ctx context.Context, interfaceID int) ([]IPSecConnection, error) {
	filter := &IPSecConnectionFilter{
		InterfaceID: &interfaceID,
		Limit:       1000,
		Offset:      0,
	}
	connections, _, err := g.getIPSecConnections(ctx, filter)
	return connections, err
}

// resolveS2SConnectionOwner assigns the built-in 'system' user as the owner of a
// site-to-site IPSec connection that has no explicit user, mirroring the
// WireGuard s2s ownership model (SiteToSiteSQL.UpsertS2SPeer). The network-access
// ACL generator resolves a peer's allowed-destination whitelist from its owner's
// grants; a site-to-site connection with a NULL owner would be treated as
// unassigned. Road-warrior and overlay connections (any non-s2s interface type),
// and any connection that already carries a real user, are returned unchanged.
// Extracted as a pure function so the ownership rule has a data-plane regression
// guard (Plan §3.1) without needing a live agent WebSocket.
func resolveS2SConnectionOwner(userID *string, interfaceType string) *string {
	isUnowned := userID == nil || *userID == ""
	isS2S := interfaceType == "site-to-site" || interfaceType == "site_to_site"
	if isUnowned && isS2S {
		systemOwner := "system"
		return &systemOwner
	}
	return userID
}

func (g *Gateway) createIPSecConnection(ctx context.Context, req *CreateIPSecConnectionRequest) (*IPSecConnection, error) {
	db := g.dbManager.GetDB()

	// Default device_type to 'mobile' if not specified
	deviceType := req.DeviceType
	if deviceType == "" {
		deviceType = "mobile"
	}

	query := `
		INSERT INTO ipsec_connections (
			interface_id, connection_name, device_type, remote_id, remote_address,
			local_ts, remote_ts, peer_networks, server_networks, user_id, remote_cert_id, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at
	`

	var id int
	var createdAt, updatedAt time.Time
	err := db.QueryRowContext(ctx, query,
		req.InterfaceID, req.ConnectionName, deviceType, req.RemoteID, req.RemoteAddress,
		pq.Array(req.LocalTS), pq.Array(req.RemoteTS), pq.Array(req.PeerNetworks), pq.Array(req.ServerNetworks), req.UserID, req.RemoteCertID, req.ExpiresAt,
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	return g.getIPSecConnectionByID(ctx, id)
}

func (g *Gateway) deleteIPSecConnection(ctx context.Context, id int) error {
	return repository.NewIPSecSQL(g.dbManager.GetDB()).DeleteConnection(ctx, id)
}

func (g *Gateway) updateIPSecConnectionStatus(ctx context.Context, id int, isConnected bool) error {
	db := g.dbManager.GetDB()

	if isConnected {
		_, err := db.ExecContext(ctx,
			"UPDATE ipsec_connections SET is_connected = true, connected_since = NOW(), updated_at = NOW() WHERE id = $1", id)
		return err
	}

	_, err := db.ExecContext(ctx,
		"UPDATE ipsec_connections SET is_connected = false, connected_since = NULL, updated_at = NOW() WHERE id = $1", id)
	return err
}

// ============================================================================
// Helper Functions
// ============================================================================

// resolveConnectionRemoteTS moved to internal/gateway/services.ResolveConnectionRemoteTS

func convertIPSecConnectionToResponse(conn IPSecConnection) IPSecConnectionResponse {
	return IPSecConnectionResponse{
		ID:              conn.ID,
		InterfaceID:     conn.InterfaceID,
		InterfaceName:   conn.InterfaceName,
		ConnectionName:  conn.ConnectionName,
		RemoteID:        conn.RemoteID,
		RemoteAddress:   conn.RemoteAddress,
		LocalTS:         conn.LocalTS,
		RemoteTS:        conn.RemoteTS,
		PeerNetworks:    conn.PeerNetworks,
		ServerNetworks:  conn.ServerNetworks,
		IsConnected:     conn.IsConnected,
		ConnectedSince:  conn.ConnectedSince,
		LastByteDeltaAt: conn.LastByteDeltaAt,
		BytesIn:         conn.BytesIn,
		BytesOut:        conn.BytesOut,
		IKESAState:      conn.IKESAState,
		ChildSAState:    conn.ChildSAState,
		UserID:          conn.UserID,
		DeviceType:      conn.DeviceType,
		VirtualIP:       conn.VirtualIP,
		VirtualIPv6:     conn.VirtualIPv6,
		RemoteCertID:    conn.RemoteCertID,
		ExpiresAt:       conn.ExpiresAt,
		InterfaceRole:   conn.InterfaceRole,
		CreatedAt:       conn.CreatedAt,
		UpdatedAt:       conn.UpdatedAt,
	}
}

// buildIPSecClientCertSANs constructs the standard Subject Alternative
// Names for an IPSec client cert: a DNS SAN (<cn>.<localID>) plus an
// Email SAN when the remote_id looks like an email address. Single
// source of truth for autoIssueClientCert and the regenerate-handler
// fallback. Windows IKEv2 rejects a cert without a SAN matching the
// IKE-ID with error 13801 ("the certificate's CN does not match the
// passed value"); this helper produces the SANs that satisfy it.
// buildIPSecClientCertSANs moved to internal/gateway/services.BuildIPSecClientCertSANs

// autoIssueClientCert automatically generates a client certificate when a new
// connection is created on a pubkey-authenticated interface with a CA.
// The certificate CN is derived from the connection's remote_id (the client identity),
// and SANs include both a DNS name and an email matching the remote_id.
func (g *Gateway) autoIssueClientCert(ctx context.Context, iface *IPSecInterface, conn *IPSecConnection) {
	if iface.CAID == nil || *iface.CAID <= 0 {
		return
	}
	caID := *iface.CAID

	// Determine the client identity (CN) from the connection's remote_id
	// remote_id is from the SERVER's perspective = the client's identity
	clientID := ""
	if conn.RemoteID != nil {
		clientID = *conn.RemoteID
	}
	if clientID == "" {
		logger.Warning("Auto-cert: connection %d has no remote_id, skipping cert generation", conn.ID)
		return
	}

	// Extract CN from the identity: "user@domain.com" -> "user", "CN=user" -> "user"
	cn := clientID
	if idx := strings.Index(cn, "@"); idx > 0 {
		cn = cn[:idx]
	}

	localID := ""
	if iface.LocalID != nil {
		localID = *iface.LocalID
	}
	sans := services.BuildIPSecClientCertSANs(cn, localID, clientID)

	// Load CA
	ca, err := g.getIPSecCAByID(ctx, caID)
	if err != nil {
		logger.Warning("Auto-cert: failed to load CA %d for connection %d: %v", caID, conn.ID, err)
		return
	}
	if ca.CACertificate == "" || ca.CAKeyEncrypted == "" {
		logger.Warning("Auto-cert: CA %d has no certificate data, skipping", caID)
		return
	}

	// Get next serial
	serial, err := g.getAndIncrementCASerial(ctx, caID)
	if err != nil {
		logger.Warning("Auto-cert: failed to get serial for CA %d: %v", caID, err)
		return
	}

	// Build certificate request
	certReq := &CreateIPSecCertificateRequest{
		CAID:                  caID,
		CommonName:            cn,
		CertificateType:       "client",
		ValidityDays:          g.deviceCertDays(ctx, ca.CACertificate),
		SubjectAltNames:       sans,
		CRLDistributionPoints: ca.CRLDistributionPoints,
	}

	// Generate certificate (CA key decrypted at use)
	caKeyPlain, caKeyErr := g.decryptIPSecKey(ca.AgentID, ca.CAKeyEncrypted)
	if caKeyErr != nil {
		logger.Warning("Auto-cert: failed to decrypt CA key for connection %d: %v", conn.ID, caKeyErr)
		return
	}
	certPEM, keyPEM, err := generateIPSecCertKeyPair(ca.CACertificate, caKeyPlain, certReq, serial)
	if err != nil {
		logger.Warning("Auto-cert: failed to generate client cert for connection %d: %v", conn.ID, err)
		return
	}

	// Store in database
	cert, err := g.createIPSecCertificate(ctx, certReq, certPEM, keyPEM)
	if err != nil {
		logger.Warning("Auto-cert: failed to store client cert for connection %d: %v", conn.ID, err)
		return
	}

	// Link certificate to connection
	db := g.dbManager.GetDB()
	_, err = db.ExecContext(ctx,
		"UPDATE ipsec_connections SET remote_cert_id = $1, updated_at = NOW() WHERE id = $2",
		cert.ID, conn.ID,
	)
	if err != nil {
		logger.Warning("Auto-cert: failed to link cert %d to connection %d: %v", cert.ID, conn.ID, err)
		return
	}

	logger.Info("Auto-cert: issued client cert %q (id=%d, SANs=%v) for connection %q (id=%d)",
		cn, cert.ID, sans, conn.ConnectionName, conn.ID)
}
