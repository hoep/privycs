package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// ============================================================================
// IPSec Overlay Client Routing API
// ============================================================================
//
// REST API for managing IPSec client routing through overlay exit namespaces.
// Handles routing assignment, removal, bypass networks (split tunneling), and
// status queries.
//
// Routes:
//   POST   /api/v1/ipsec/connections/{id}/routing           - Assign routing
//   DELETE /api/v1/ipsec/connections/{id}/routing           - Remove routing
//   GET    /api/v1/ipsec/connections/{id}/routing           - Get routing assignment
//   GET    /api/v1/ipsec/connections/{id}/bypass-networks   - List bypass networks
//   POST   /api/v1/ipsec/connections/{id}/bypass-networks   - Add bypass network
//   DELETE /api/v1/ipsec/connections/{id}/bypass-networks/{networkId} - Remove bypass network
// ============================================================================

// ============================================================================
// REQUEST/RESPONSE TYPES
// ============================================================================

// AssignIPSecRoutingRequest is the body for POST /connections/{id}/routing
type AssignIPSecRoutingRequest struct {
	ExitID        int    `json:"exit_id"`
	RoutingPolicy string `json:"routing_policy,omitempty"` // manual, geo, lowest_latency, round_robin
}

// AddIPSecBypassNetworkRequest is the body for POST /connections/{id}/bypass-networks
type AddIPSecBypassNetworkRequest struct {
	Network     string `json:"network"`
	Description string `json:"description,omitempty"`
	Priority    int    `json:"priority,omitempty"`
}

// IPSecBypassNetworkEntry represents a bypass network row
type IPSecBypassNetworkEntry struct {
	ID           int       `json:"id"`
	ConnectionID int       `json:"connection_id"`
	Network      string    `json:"network"`
	Description  string    `json:"description"`
	Enabled      bool      `json:"enabled"`
	Priority     int       `json:"priority"`
	CreatedAt    time.Time `json:"created_at"`
}

// ============================================================================
// ROUTING ASSIGNMENT HANDLERS
// ============================================================================

// HandleAssignIPSecConnectionRouting assigns an IPSec connection to an overlay exit.
// POST /api/v1/ipsec/connections/{id}/routing
func (g *Gateway) HandleAssignIPSecConnectionRouting(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	var req AssignIPSecRoutingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.ExitID == 0 {
		respondWithError(w, http.StatusBadRequest, "exit_id is required", nil)
		return
	}

	ctx := r.Context()

	// Step 1: Get connection details (virtual_ip, virtual_ip_ipv6, interface, agent).
	// virtual_ip_ipv6 is required so IPv6 bypass rules match the client's
	// dual-stack VIP — sending only IPv4 would cause the agent to silently
	// drop all v6 bypass networks (family mismatch in ip rule).
	var virtualIP, virtualIPv6 sql.NullString
	var interfaceName, agentID string
	var interfaceRole string
	var ifacePushDNS pq.StringArray
	err = g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.interface_name, ii.agent_id, ii.interface_role,
		       COALESCE(ii.push_dns, '{}')
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
	`, connectionID).Scan(&virtualIP, &virtualIPv6, &interfaceName, &agentID, &interfaceRole, &ifacePushDNS)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Connection not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// Validate interface role
	if interfaceRole != "overlay_clients" {
		respondWithError(w, http.StatusBadRequest, "Connection interface must have role 'overlay_clients'", nil)
		return
	}

	if !virtualIP.Valid || virtualIP.String == "" {
		respondWithError(w, http.StatusBadRequest, "Connection has no virtual IP assigned (client must connect first)", nil)
		return
	}

	// Step 2: Get exit details (namespace, veth info)
	var exitNamespace sql.NullString
	var exitName string
	var exitActive bool
	err = g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT exit_name, network_namespace, is_active
		FROM ipsec_overlay_exits
		WHERE id = $1
	`, req.ExitID).Scan(&exitName, &exitNamespace, &exitActive)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Exit not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec exit %d: %v", req.ExitID, err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	if !exitNamespace.Valid || exitNamespace.String == "" {
		respondWithError(w, http.StatusBadRequest, "Exit has no namespace (create exit first)", nil)
		return
	}

	// Step 3: Remove existing routing rule for this connection (if any)
	_, _ = g.dbManager.GetDB().ExecContext(ctx, `
		DELETE FROM peer_routing_rules
		WHERE ipsec_connection_id = $1 AND client_protocol = 'ipsec'
	`, connectionID)

	// Step 4: Insert routing rule
	routingPolicy := req.RoutingPolicy
	if routingPolicy == "" {
		routingPolicy = "manual"
	}

	var ruleID int
	err = g.dbManager.GetDB().QueryRowContext(ctx, `
		INSERT INTO peer_routing_rules (
			server_interface_id, ipsec_connection_id, ipsec_overlay_exit_id,
			client_protocol, routing_policy, enabled, created_at, updated_at
		)
		SELECT ii.overlay_provider_interface_id, $1, $2,
			'ipsec', $3, true, NOW(), NOW()
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
		RETURNING id
	`, connectionID, req.ExitID, routingPolicy).Scan(&ruleID)

	if err != nil {
		// Fallback: insert with a default server_interface_id
		err = g.dbManager.GetDB().QueryRowContext(ctx, `
			INSERT INTO peer_routing_rules (
				server_interface_id, ipsec_connection_id, ipsec_overlay_exit_id,
				client_protocol, routing_policy, enabled, created_at, updated_at
			)
			SELECT wi.id, $1, $2, 'ipsec', $3, true, NOW(), NOW()
			FROM wireguard_interfaces wi
			LIMIT 1
			RETURNING id
		`, connectionID, req.ExitID, routingPolicy).Scan(&ruleID)

		if err != nil {
			logger.Error("Failed to insert routing rule: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to create routing rule", nil)
			return
		}
	}

	// Step 5: Send routing command to agent
	// Extract namespace name (remove ns-ipsec- prefix for command)
	nsName := exitNamespace.String
	exitNameForCmd := exitName

	clientIP := virtualIP.String
	if idx := len(clientIP) - 1; idx >= 0 {
		// Strip /32 or any CIDR suffix
		if slashIdx := findSlash(clientIP); slashIdx != -1 {
			clientIP = clientIP[:slashIdx]
		}
	}

	// Strip CIDR from v6 VIP too. Empty string is fine — agent will
	// simply skip v6 bypass networks when no v6 VIP is present.
	clientIPv6 := ""
	if virtualIPv6.Valid {
		clientIPv6 = virtualIPv6.String
		if slashIdx := findSlash(clientIPv6); slashIdx != -1 {
			clientIPv6 = clientIPv6[:slashIdx]
		}
	}

	// Always include v6 VIP when the connection has one. Without this the
	// agent can't install the v6 source rule for the client, and (pre-fix)
	// would also skip the v6 default-route update — leaving stale state
	// from a previous re-route. See ipsec_overlay_client_routing.go fix
	// dated 2026-05-06 for the full failure mode.
	cmdArgs := map[string]interface{}{
		"connection_id":     connectionID,
		"client_virtual_ip": clientIP,
		"exit_namespace":    exitNameForCmd,
		"exit_id":           req.ExitID,
		"client_interface":  interfaceName,
		"pushed_dns":        []string(ifacePushDNS), // v0.8.2.1 DNS /32 pin
	}
	if clientIPv6 != "" {
		cmdArgs["client_virtual_ip_ipv6"] = clientIPv6
	}
	cmd := map[string]interface{}{
		"command": "setup_ipsec_overlay_client_routing",
		"args":    cmdArgs,
	}

	g.sendOverlayRoutingCommand(agentID, cmd)
	logger.Info("IPSec routing assigned: connection %d -> exit %s (namespace: %s)", connectionID, exitName, nsName)

	// Step 6: Send bypass networks if any exist
	g.sendIPSecBypassNetworksToAgent(ctx, connectionID, clientIP, clientIPv6, agentID)

	g.respondJSON(w, map[string]interface{}{
		"success":        true,
		"rule_id":        ruleID,
		"connection_id":  connectionID,
		"exit_id":        req.ExitID,
		"exit_name":      exitName,
		"namespace":      nsName,
		"routing_policy": routingPolicy,
	})
}

// HandleRemoveIPSecConnectionRouting removes routing for an IPSec connection.
// DELETE /api/v1/ipsec/connections/{id}/routing
func (g *Gateway) HandleRemoveIPSecConnectionRouting(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	ctx := r.Context()

	// Get connection info for agent command. Both VIPs are needed so the
	// agent can tear down v4 AND v6 source rules / VIP-MASQ symmetrically.
	var virtualIP, virtualIPv6 sql.NullString
	var agentID string
	err = g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.agent_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
	`, connectionID).Scan(&virtualIP, &virtualIPv6, &agentID)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Connection not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// Delete routing rule from DB
	result, err := g.dbManager.GetDB().ExecContext(ctx, `
		DELETE FROM peer_routing_rules
		WHERE ipsec_connection_id = $1 AND client_protocol = 'ipsec'
	`, connectionID)
	if err != nil {
		logger.Error("Failed to delete routing rule: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete routing rule", nil)
		return
	}

	rowsDeleted, _ := result.RowsAffected()

	// Send remove command to agent. Pass both v4 and v6 VIPs so the agent
	// removes the matching pair of source rules / VIP-MASQ entries; without
	// the v6 VIP, the agent leaves the v6 source rule pointing at a deleted
	// table — orphaned rule that misroutes the next reused VIP.
	clientIP := ""
	if virtualIP.Valid {
		clientIP = virtualIP.String
		if slashIdx := findSlash(clientIP); slashIdx != -1 {
			clientIP = clientIP[:slashIdx]
		}
	}
	clientIPv6 := ""
	if virtualIPv6.Valid {
		clientIPv6 = virtualIPv6.String
		if slashIdx := findSlash(clientIPv6); slashIdx != -1 {
			clientIPv6 = clientIPv6[:slashIdx]
		}
	}

	removeArgs := map[string]interface{}{
		"connection_id":     connectionID,
		"client_virtual_ip": clientIP,
	}
	if clientIPv6 != "" {
		removeArgs["client_virtual_ip_ipv6"] = clientIPv6
	}
	cmd := map[string]interface{}{
		"command": "remove_ipsec_overlay_client_routing",
		"args":    removeArgs,
	}

	g.sendOverlayRoutingCommand(agentID, cmd)
	logger.Info("IPSec routing removed: connection %d", connectionID)

	g.respondJSON(w, map[string]interface{}{
		"success":       true,
		"connection_id": connectionID,
		"rows_deleted":  rowsDeleted,
	})
}

// HandleGetIPSecConnectionRouting returns the current routing assignment for a connection.
// GET /api/v1/ipsec/connections/{id}/routing
func (g *Gateway) HandleGetIPSecConnectionRouting(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	ctx := r.Context()

	// Query routing assignment using the unified function
	var exitProtocol, exitName, routingPolicy sql.NullString
	var exitID sql.NullInt64
	var namespace, vethHost, vethNs sql.NullString

	err = g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT exit_protocol, exit_id, exit_name, routing_policy, namespace, veth_host, veth_ns
		FROM get_client_routing_assignment($1, 'ipsec')
	`, connectionID).Scan(&exitProtocol, &exitID, &exitName, &routingPolicy, &namespace, &vethHost, &vethNs)

	if err == sql.ErrNoRows || !exitID.Valid {
		g.respondJSON(w, map[string]interface{}{
			"success":       true,
			"connection_id": connectionID,
			"assigned":      false,
		})
		return
	}
	if err != nil {
		logger.Error("Failed to get routing assignment for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":        true,
		"connection_id":  connectionID,
		"assigned":       true,
		"exit_protocol":  nullStringValue(exitProtocol),
		"exit_id":        nullInt64Value(exitID),
		"exit_name":      nullStringValue(exitName),
		"routing_policy": nullStringValue(routingPolicy),
		"namespace":      nullStringValue(namespace),
		"veth_host":      nullStringValue(vethHost),
		"veth_ns":        nullStringValue(vethNs),
	})
}

// ============================================================================
// BYPASS NETWORK HANDLERS
// ============================================================================

// HandleListIPSecBypassNetworks returns bypass networks for a connection.
// GET /api/v1/ipsec/connections/{id}/bypass-networks
func (g *Gateway) HandleListIPSecBypassNetworks(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	networkType := r.URL.Query().Get("network_type")
	if networkType == "" {
		networkType = "bypass"
	}
	rows, err := g.dbManager.GetDB().QueryContext(r.Context(), `
		SELECT id, connection_id, network, COALESCE(description, ''), enabled, priority, created_at
		FROM ipsec_bypass_networks
		WHERE connection_id = $1 AND COALESCE(network_type, 'bypass') = $2
		ORDER BY priority ASC, created_at ASC
	`, connectionID, networkType)
	if err != nil {
		logger.Error("Failed to list bypass networks: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}
	defer rows.Close()

	networks := []IPSecBypassNetworkEntry{}
	for rows.Next() {
		var entry IPSecBypassNetworkEntry
		if err := rows.Scan(&entry.ID, &entry.ConnectionID, &entry.Network, &entry.Description, &entry.Enabled, &entry.Priority, &entry.CreatedAt); err != nil {
			logger.Error("Failed to scan bypass network: %v", err)
			continue
		}
		networks = append(networks, entry)
	}

	g.respondJSON(w, map[string]interface{}{
		"success":       true,
		"connection_id": connectionID,
		"networks":      networks,
		"count":         len(networks),
	})
}

// HandleAddIPSecBypassNetwork adds a bypass network to a connection.
// POST /api/v1/ipsec/connections/{id}/bypass-networks
func (g *Gateway) HandleAddIPSecBypassNetwork(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "ipsec", resolveIPSecConnInterface(r.Context(), g.dbManager.GetDB(), connectionID)) {
		return
	}

	var req AddIPSecBypassNetworkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Network == "" {
		respondWithError(w, http.StatusBadRequest, "network is required (CIDR notation, e.g. 192.168.1.0/24)", nil)
		return
	}

	ctx := r.Context()
	priority := req.Priority
	if priority == 0 {
		priority = 100
	}

	// Insert bypass/excluded network
	networkType := r.URL.Query().Get("network_type")
	if networkType == "" {
		networkType = "bypass"
	}
	var entryID int
	err = g.dbManager.GetDB().QueryRowContext(ctx, `
		INSERT INTO ipsec_bypass_networks (connection_id, network, description, priority, network_type)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, connectionID, req.Network, req.Description, priority, networkType).Scan(&entryID)

	if err != nil {
		logger.Error("Failed to add bypass network: %v", err)
		respondWithError(w, http.StatusBadRequest, "Failed to add bypass network (check for duplicates)", nil)
		return
	}

	// Send updated bypass networks to agent
	g.syncIPSecBypassNetworksToAgent(ctx, connectionID)

	g.respondJSON(w, map[string]interface{}{
		"success":       true,
		"id":            entryID,
		"connection_id": connectionID,
		"network":       req.Network,
		"description":   req.Description,
	})
}

// HandleDeleteIPSecBypassNetwork removes a bypass network from a connection.
// DELETE /api/v1/ipsec/connections/{id}/bypass-networks/{networkId}
func (g *Gateway) HandleDeleteIPSecBypassNetwork(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "ipsec", resolveIPSecConnInterface(r.Context(), g.dbManager.GetDB(), connectionID)) {
		return
	}
	networkID, err := strconv.Atoi(vars["networkId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid network ID", nil)
		return
	}

	ctx := r.Context()

	result, err := g.dbManager.GetDB().ExecContext(ctx, `
		DELETE FROM ipsec_bypass_networks
		WHERE id = $1 AND connection_id = $2
	`, networkID, connectionID)
	if err != nil {
		logger.Error("Failed to delete bypass network: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	rowsDeleted, _ := result.RowsAffected()
	if rowsDeleted == 0 {
		respondWithError(w, http.StatusNotFound, "Bypass network not found", nil)
		return
	}

	// Sync updated bypass networks to agent
	g.syncIPSecBypassNetworksToAgent(ctx, connectionID)

	g.respondJSON(w, map[string]interface{}{
		"success":       true,
		"connection_id": connectionID,
		"network_id":    networkID,
		"deleted":       true,
	})
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// sendIPSecBypassNetworksToAgent sends current bypass and excluded networks for a connection to the agent.
func (g *Gateway) sendIPSecBypassNetworksToAgent(ctx context.Context, connectionID int, clientIP string, clientIPv6 string, agentID string) {
	bypassNetworks, err := g.getIPSecNetworksByType(ctx, connectionID, "bypass")
	if err != nil {
		bypassNetworks = []string{}
	}
	excludedNetworks, err := g.getIPSecNetworksByType(ctx, connectionID, "excluded")
	if err != nil {
		excludedNetworks = []string{}
	}

	if len(bypassNetworks) == 0 && len(excludedNetworks) == 0 {
		return
	}

	// clientIPv6 is passed so the agent can install bypass rules for
	// IPv6 destinations with a matching v6 source. Without it the agent
	// would silently drop any v6 networks because ip rule requires the
	// source and destination families to match.
	cmd := map[string]interface{}{
		"command": "update_ipsec_bypass_networks",
		"args": map[string]interface{}{
			"connection_id":          connectionID,
			"client_virtual_ip":      clientIP,
			"client_virtual_ip_ipv6": clientIPv6,
			"networks":               bypassNetworks,
			"excluded_networks":      excludedNetworks,
		},
	}

	g.sendOverlayRoutingCommand(agentID, cmd)
	logger.Info("Sent IPSec networks for connection %d: %d bypass, %d excluded (v4=%s, v6=%s)", connectionID, len(bypassNetworks), len(excludedNetworks), clientIP, clientIPv6)
}

// getIPSecNetworksByType returns enabled networks of a specific type for a connection.
func (g *Gateway) getIPSecNetworksByType(ctx context.Context, connectionID int, networkType string) ([]string, error) {
	rows, err := g.dbManager.GetDB().QueryContext(ctx, `
		SELECT network
		FROM ipsec_bypass_networks
		WHERE connection_id = $1 AND enabled = true AND COALESCE(network_type, 'bypass') = $2
		ORDER BY priority ASC
	`, connectionID, networkType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var networks []string
	for rows.Next() {
		var network string
		if err := rows.Scan(&network); err == nil {
			networks = append(networks, network)
		}
	}
	return networks, nil
}

// syncIPSecBypassNetworksToAgent fetches connection info and syncs bypass networks.
func (g *Gateway) syncIPSecBypassNetworksToAgent(ctx context.Context, connectionID int) {
	var virtualIP, virtualIPv6 sql.NullString
	var agentID string
	var interfaceID int
	err := g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.agent_id, ic.interface_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
	`, connectionID).Scan(&virtualIP, &virtualIPv6, &agentID, &interfaceID)

	if err != nil {
		logger.Warning("Failed to get connection info for bypass sync: %v", err)
		return
	}

	// Send bypass networks to agent for server-side routing (existing behavior).
	// Pass both v4 and v6 VIPs so the agent can install rules in the
	// correct family for each configured bypass network.
	if virtualIP.Valid && virtualIP.String != "" {
		clientIP := virtualIP.String
		if slashIdx := findSlash(clientIP); slashIdx != -1 {
			clientIP = clientIP[:slashIdx]
		}
		clientIPv6 := ""
		if virtualIPv6.Valid {
			clientIPv6 = virtualIPv6.String
			if slashIdx := findSlash(clientIPv6); slashIdx != -1 {
				clientIPv6 = clientIPv6[:slashIdx]
			}
		}
		g.sendIPSecBypassNetworksToAgent(ctx, connectionID, clientIP, clientIPv6, agentID)
	}

	// Trigger swanctl config regeneration with updated TS overrides.
	// This ensures the server-side TS narrowing stays in sync when bypass networks
	// are added/removed while the interface is running.
	go g.regenerateIPSecInterfaceConfig(ctx, interfaceID)
}

// getIPSecBypassNetworkStrings returns enabled bypass-type network CIDR strings
// for a connection. Filtered to network_type='bypass' so callers (server-side
// ip-rule installation, mobile-profile rendering) get only the rows that match
// their semantic.
//
// Historical caveat: before 2026-05-06 this function returned ALL rows from
// ipsec_bypass_networks regardless of network_type. The DB schema had carried
// the network_type column since inception (with default 'bypass') but the
// agent-side routing API was the only consumer that actually filtered on it.
// All other call sites (mobile profiles, interface restart, etc.) treated
// every row as bypass — which meant `network_type='excluded'` rows were
// silently mis-routed: a row meant "exclude from VPN tunnel" got installed
// server-side as "bypass overlay namespace, route via LAN" instead, and a
// "bypass" row got pushed to the phone as "exclude from VPN" — exactly
// inverted of intent. Symptom: Android-Shielded clients had LAN-targeted
// pings dropped at the phone (split-tunneling exclude) instead of being
// tunneled and bypassed at the gateway. Now strict filtering enforces that
// each row only takes effect on its intended side.
func (g *Gateway) getIPSecBypassNetworkStrings(ctx context.Context, connectionID int) ([]string, error) {
	return g.getIPSecNetworksByType(ctx, connectionID, "bypass")
}

// getIPSecExcludedNetworkStrings returns enabled excluded-type network CIDR
// strings for a connection. These are the networks that should bypass the VPN
// tunnel entirely on the client side — pushed to mobile profiles as the
// SplitTunneling field for Android (.sswan) and the equivalent exclude list
// for iOS/macOS (.mobileconfig). Distinct from bypass networks, which are a
// SERVER-side concept (route via LAN interface instead of overlay namespace,
// after decap).
func (g *Gateway) getIPSecExcludedNetworkStrings(ctx context.Context, connectionID int) ([]string, error) {
	return g.getIPSecNetworksByType(ctx, connectionID, "excluded")
}

// findSlash returns the index of '/' in a string, or -1 if not found.
func findSlash(s string) int {
	for i, c := range s {
		if c == '/' {
			return i
		}
	}
	return -1
}

// nullStringValue returns the string value or empty string for NULL.
func nullStringValue(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// nullInt64Value returns the int64 value or 0 for NULL.
func nullInt64Value(ni sql.NullInt64) int64 {
	if ni.Valid {
		return ni.Int64
	}
	return 0
}
