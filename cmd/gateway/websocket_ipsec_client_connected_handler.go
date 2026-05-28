package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// loadIPSecConnectionPushDNS returns the pushed-DNS list (from the parent
// ipsec_interfaces row) for the given IPSec connection ID. Used to feed the
// v0.8.2.1 DNS /32 pin into setup_ipsec_overlay_client_routing args. Empty
// list (nil) is fine — the agent silently skips pinning. Errors are logged
// at debug level and yield nil so a failed lookup never blocks routing setup.
func (g *Gateway) loadIPSecConnectionPushDNS(ctx context.Context, connectionID int) []string {
	var dns pq.StringArray
	err := g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT COALESCE(ii.push_dns, '{}')
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
	`, connectionID).Scan(&dns)
	if err != nil {
		logger.Debug("loadIPSecConnectionPushDNS: lookup for connection %d failed: %v", connectionID, err)
		return nil
	}
	return []string(dns)
}

// ============================================================================
// IPSEC CLIENT CONNECTED / DISCONNECTED HANDLERS
// ============================================================================
//
// Handles ipsec_client_connected and ipsec_client_disconnected events sent by
// the agent's SA monitor goroutine. These events mirror WireGuard's
// peer_connected flow but for IPSec/IKEv2 clients.
//
// Flow:
//   Agent SA monitor detects new SA → sends ipsec_client_connected
//   → Gateway matches connection in DB → updates virtual_ip + is_connected
//   → Gateway checks peer_routing_rules → sends setup_ipsec_overlay_client_routing
//   → Agent creates ip rules + routing table for client traffic through exit
// ============================================================================

// handleIPSecClientConnected processes an ipsec_client_connected event from agent
func (g *Gateway) handleIPSecClientConnected(agent *AgentConnection, msg GatewayMessage) {
	connectionName, _ := msg.Data["connection_name"].(string)
	remoteID, _ := msg.Data["remote_id"].(string)
	clientVirtualIP, _ := msg.Data["client_virtual_ip"].(string)
	clientVirtualIPv6, _ := msg.Data["client_virtual_ip_ipv6"].(string)
	remoteAddress, _ := msg.Data["remote_address"].(string)

	if connectionName == "" || clientVirtualIP == "" {
		logger.Error("Invalid ipsec_client_connected message from agent %s: missing connection_name or client_virtual_ip", agent.ID)
		return
	}

	ipv6Info := ""
	if clientVirtualIPv6 != "" {
		ipv6Info = fmt.Sprintf(", vip6=%s", clientVirtualIPv6)
	}
	logger.Info("IPSec client connected: agent=%s, connection=%s, remote=%s, vip=%s%s, addr=%s",
		agent.ID, connectionName, remoteID, clientVirtualIP, ipv6Info, remoteAddress)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Step 0: Resolve bypass connection names back to the base interface name.
	// When a client matches a per-identity bypass TS override connection block
	// (e.g., "ipsShield1-bypass-user-example-com"), the SA monitor reports that
	// name as the connection_name. But the DB stores the base interface name
	// ("ipsShield1"). Strip the "-bypass-*" suffix for DB lookups.
	interfaceLookupName := connectionName
	if idx := strings.Index(connectionName, "-bypass-"); idx > 0 {
		interfaceLookupName = connectionName[:idx]
		logger.Info("IPSec: Resolved bypass connection '%s' to base interface '%s'", connectionName, interfaceLookupName)
	}

	// Step 1: Match connection in DB.
	// The SA name from strongSwan (connection_name) maps to the interface name
	// in our DB, not the connection_name. Each interface can have multiple
	// connections (one per client). We use remote_id to identify the specific
	// connection, with fallback to interface-level matching.
	var connectionID, interfaceID int
	var interfaceRole string

	// Strategy 1: Match by interface_name + remote_id (most precise)
	err := db.QueryRowContext(ctx, `
		SELECT ic.id, ic.interface_id, ii.interface_role
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND ic.remote_id = $3
		LIMIT 1
	`, interfaceLookupName, agent.ID, remoteID).Scan(&connectionID, &interfaceID, &interfaceRole)

	if err == sql.ErrNoRows && remoteID != "" {
		// Strategy 2: Match by interface_name + connection_name containing remote_id prefix
		// (connection_name might be the username part of the remote_id)
		remoteUser := remoteID
		if atIdx := strings.Index(remoteID, "@"); atIdx > 0 {
			remoteUser = remoteID[:atIdx]
		}
		err = db.QueryRowContext(ctx, `
			SELECT ic.id, ic.interface_id, ii.interface_role
			FROM ipsec_connections ic
			JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
			WHERE ii.interface_name = $1 AND ii.agent_id = $2
			  AND LOWER(ic.connection_name) = LOWER($3)
			LIMIT 1
		`, interfaceLookupName, agent.ID, remoteUser).Scan(&connectionID, &interfaceID, &interfaceRole)
	}

	if err == sql.ErrNoRows && remoteID != "" {
		// Strategy 2b: Match by certificate CN extracted from DN.
		// When a client authenticates with a machine certificate, strongSwan
		// reports the remote_id as the certificate's DN, e.g.:
		//   "O=Privycs, CN=workstation-shielded"
		// But the DB stores the email SAN as remote_id, e.g.:
		//   "workstation-shielded@privycs.com"
		// Extract the CN from the DN and match via the certificate table.
		cn := extractCNFromDN(remoteID)
		if cn != "" {
			err = db.QueryRowContext(ctx, `
				SELECT ic.id, ic.interface_id, ii.interface_role
				FROM ipsec_connections ic
				JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
				JOIN ipsec_certificates cert ON ic.remote_cert_id = cert.id
				WHERE ii.interface_name = $1 AND ii.agent_id = $2
				  AND cert.common_name = $3
				LIMIT 1
			`, interfaceLookupName, agent.ID, cn).Scan(&connectionID, &interfaceID, &interfaceRole)
		}
	}

	if err == sql.ErrNoRows {
		// Strategy 3: Match any connection on this interface (single-client case)
		err = db.QueryRowContext(ctx, `
			SELECT ic.id, ic.interface_id, ii.interface_role
			FROM ipsec_connections ic
			JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
			WHERE ii.interface_name = $1 AND ii.agent_id = $2
			LIMIT 1
		`, interfaceLookupName, agent.ID).Scan(&connectionID, &interfaceID, &interfaceRole)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			logger.Warning("IPSec connection not found in DB: interface_name=%s, remote_id=%s, agent=%s",
				connectionName, remoteID, agent.ID)
		} else {
			logger.Error("Failed to query IPSec connection: %v", err)
		}
		return
	}

	// Step 1b: Cancel any pending disconnect timer for this connection.
	// If the client reconnected within the 30s grace window, routing may still be intact --
	// but only if the VIP hasn't changed. strongSwan pools often alternate VIPs on reconnect.
	routingStillIntact := false
	g.ipsecDisconnectMu.Lock()
	if pending, exists := g.ipsecDisconnectTimers[connectionID]; exists {
		pending.Timer.Stop()
		oldVIP := pending.VIP
		delete(g.ipsecDisconnectTimers, connectionID)
		if oldVIP == clientVirtualIP {
			routingStillIntact = true
			logger.Info("IPSec reconnect within grace window (same VIP %s): cancelled routing teardown for connection %d", clientVirtualIP, connectionID)
		} else {
			// VIP changed -- old routing rules won't work for new VIP.
			// Clean up old VIP routing on agent, then let full routing setup run for new VIP.
			logger.Info("IPSec reconnect within grace window but VIP changed (%s -> %s): will re-setup routing for connection %d", oldVIP, clientVirtualIP, connectionID)
			cleanupCmd := map[string]interface{}{
				"command": "remove_ipsec_overlay_client_routing",
				"args": map[string]interface{}{
					"connection_id":     connectionID,
					"client_virtual_ip": oldVIP,
				},
			}
			g.sendOverlayRoutingCommand(agent.ID, cleanupCmd)
		}
	}
	g.ipsecDisconnectMu.Unlock()

	// Step 2: Read old VIP from DB before updating. If VIP changed (e.g., from rekey
	// or pool reassignment), we need to clean up old routing rules for the previous VIP.
	var oldVIP sql.NullString
	_ = db.QueryRowContext(ctx, `SELECT virtual_ip FROM ipsec_connections WHERE id = $1`, connectionID).Scan(&oldVIP)
	vipChanged := oldVIP.Valid && oldVIP.String != "" && oldVIP.String != clientVirtualIP
	if vipChanged {
		logger.Info("IPSec connection %d VIP changed: %s -> %s, will clean up old routing", connectionID, oldVIP.String, clientVirtualIP)
	}

	// Step 2b: Clear stale VIP claims from OTHER connections.
	// strongSwan VIP pools guarantee uniqueness at the SA level, but the DB can
	// have stale entries if a disconnect event was lost (e.g., gateway restart
	// during the 30s grace period). A stale connection with the same VIP causes
	// routing table overwrites and false border-crossing reroutes.
	// SYMMETRIC v4+v6: also match and clear v6, since pruneOrphanBypassRules
	// reads BOTH columns when building the valid-VIP set — stale v6 left
	// behind keeps an otherwise-orphan bypass rule alive across pool reuse.
	staleResult, staleErr := db.ExecContext(ctx, `
		UPDATE ipsec_connections
		SET virtual_ip = NULL, virtual_ip_ipv6 = NULL, is_connected = false, updated_at = NOW()
		WHERE id != $3 AND is_connected = true
		  AND ((virtual_ip = $1 AND $1 <> '') OR (virtual_ip_ipv6 = $2 AND $2 <> ''))
	`, clientVirtualIP, clientVirtualIPv6, connectionID)
	if staleErr == nil {
		if staleRows, _ := staleResult.RowsAffected(); staleRows > 0 {
			logger.Warning("Cleared stale VIPs (v4=%s, v6=%s) from %d other connection(s) (VIP uniqueness enforcement)", clientVirtualIP, clientVirtualIPv6, staleRows)
		}
	}

	// Step 3: Update virtual_ip, virtual_ip_ipv6, remote_address, and connection
	// status in DB. Persisting v6 is critical: downstream code paths (the
	// HandleAssignIPSecConnectionRouting handler, bypass-network sync, removal
	// commands) read v6 from this column to pass it back to the agent. If v6
	// isn't persisted, those paths send commands without v6, the agent (pre-
	// 2026-05-06) silently skipped v6 setup, and v6 default routes drifted
	// stale — see ipsec_overlay_client_routing.go fix for the failure mode.
	// strongSwan can assign a v6 from a pool not configured in our interface
	// (observed: fd0a:647e::1 from an OpenVPN pool); we store whatever it
	// actually allocated, not what we configured.
	var v6Param interface{}
	if clientVirtualIPv6 != "" {
		v6Param = clientVirtualIPv6
	} else {
		v6Param = nil
	}
	if remoteAddress != "" {
		_, err = db.ExecContext(ctx, `
			UPDATE ipsec_connections
			SET virtual_ip = $1, virtual_ip_ipv6 = $2, remote_address = $3, is_connected = true, connected_since = NOW(), updated_at = NOW()
			WHERE id = $4
		`, clientVirtualIP, v6Param, remoteAddress, connectionID)
	} else {
		_, err = db.ExecContext(ctx, `
			UPDATE ipsec_connections
			SET virtual_ip = $1, virtual_ip_ipv6 = $2, is_connected = true, connected_since = NOW(), updated_at = NOW()
			WHERE id = $3
		`, clientVirtualIP, v6Param, connectionID)
	}

	if err != nil {
		logger.Error("Failed to update IPSec connection %d virtual_ip: %v", connectionID, err)
		return
	}

	logger.Info("IPSec connection %d updated: vip=%s, addr=%s, is_connected=true", connectionID, clientVirtualIP, remoteAddress)

	// Store event audit record
	go g.storeIPSecConnectionEvent("connected", connectionID, interfaceID, interfaceLookupName, agent.ID, remoteID, connectionName, remoteAddress, clientVirtualIP)

	// Step 3b: Re-sync network access rules when VIP changes or client connects.
	// IPSec VIPs are dynamic (pool-assigned) and iptables rules reference specific IPs.
	// Without re-sync, rules target the old VIP while traffic arrives from the new one.
	go g.syncNetworkAccessToAgent(agent.ID)

	// Step 4: Broadcast to frontend WebSocket for Live Activity
	g.broadcastIPSecClientConnected(connectionID, connectionName, remoteID, clientVirtualIP, agent.ID)

	// Step 5: Check if this is an overlay_clients interface with a routing rule
	if interfaceRole != "overlay_clients" {
		logger.Debug("IPSec connection %d interface role is '%s', not overlay_clients - skipping auto-routing", connectionID, interfaceRole)
		return
	}

	// Step 6: Set up routing for new VIP, but handle old VIP carefully.
	// IPSec VIPs are dynamic (pool-assigned) and can change on every reconnect or rekey.
	// IMPORTANT: When VIP changes, do NOT tear down old VIP routing immediately.
	// The old SA may still be active (e.g., client connects via both IPv4 and IPv6,
	// or during rekey overlap). Tearing down old VIP routing while the old SA still
	// carries traffic causes that traffic to fall through to eth0, exposing the
	// server's public IP. The old VIP routing is cleaned up naturally when the
	// old SA disconnects and the disconnect handler fires.
	if vipChanged {
		// VIP changed: set up routing for NEW VIP, keep old VIP routing intact.
		// Old routing will be cleaned up by the disconnect handler when the old SA dies.
		logger.Info("IPSec connection %d: VIP changed %s -> %s, setting up routing for new VIP (old VIP routing stays until old SA disconnects)", connectionID, oldVIP.String, clientVirtualIP)
	} else if !routingStillIntact {
		// Same VIP but routing might be stale (e.g., after system restart or
		// previous cleanup failure). Skip the remove step because setup is
		// idempotent (checks before insert, deletes before add in ip rules).
		// Sending remove+setup causes a routing gap where the client has no
		// routing, especially during startup when many commands are sent
		// simultaneously and the agent processes them slowly (~1-4s each).
		logger.Info("IPSec connection %d: will re-setup routing for VIP %s (idempotent, no remove needed)", connectionID, clientVirtualIP)
	}

	// Step 7: Set up routing for the current VIP.
	// Even if routingStillIntact=true (same VIP, reconnect within grace window),
	// we still verify routing is correct by running setup (it's idempotent).
	g.processIPSecAutoRouting(ctx, agent.ID, connectionID, clientVirtualIP, clientVirtualIPv6, connectionName)
}

// handleIPSecClientDisconnected processes an ipsec_client_disconnected event from agent
func (g *Gateway) handleIPSecClientDisconnected(agent *AgentConnection, msg GatewayMessage) {
	connectionName, _ := msg.Data["connection_name"].(string)
	remoteID, _ := msg.Data["remote_id"].(string)
	clientVirtualIP, _ := msg.Data["client_virtual_ip"].(string)
	clientVirtualIPv6, _ := msg.Data["client_virtual_ip_ipv6"].(string)

	if connectionName == "" {
		logger.Error("Invalid ipsec_client_disconnected message from agent %s: missing connection_name", agent.ID)
		return
	}

	logger.Info("IPSec client disconnected: agent=%s, connection=%s, remote=%s, vip=%s",
		agent.ID, connectionName, remoteID, clientVirtualIP)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Resolve bypass connection names back to base interface name (same as connect handler)
	interfaceLookupName := connectionName
	if idx := strings.Index(connectionName, "-bypass-"); idx > 0 {
		interfaceLookupName = connectionName[:idx]
	}

	// Step 1: Match connection in DB using same multi-strategy lookup as connect handler.
	// We avoid matching on virtual_ip because the SA monitor may report a different VIP
	// than what's stored in DB (e.g., after re-key events or parser edge cases).
	var connectionID int
	var storedVIP sql.NullString

	// Strategy 1: Match by interface_name + remote_id (most precise)
	err := db.QueryRowContext(ctx, `
		SELECT ic.id, ic.virtual_ip
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND ic.remote_id = $3
		LIMIT 1
	`, interfaceLookupName, agent.ID, remoteID).Scan(&connectionID, &storedVIP)

	if err == sql.ErrNoRows && remoteID != "" {
		// Strategy 2: Match by connection_name containing remote_id prefix
		remoteUser := remoteID
		if atIdx := strings.Index(remoteID, "@"); atIdx > 0 {
			remoteUser = remoteID[:atIdx]
		}
		err = db.QueryRowContext(ctx, `
			SELECT ic.id, ic.virtual_ip
			FROM ipsec_connections ic
			JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
			WHERE ii.interface_name = $1 AND ii.agent_id = $2
			  AND LOWER(ic.connection_name) = LOWER($3)
			LIMIT 1
		`, interfaceLookupName, agent.ID, remoteUser).Scan(&connectionID, &storedVIP)
	}

	if err == sql.ErrNoRows && remoteID != "" {
		// Strategy 2b: Match by certificate CN extracted from DN.
		// See connect handler for full explanation.
		cn := extractCNFromDN(remoteID)
		if cn != "" {
			err = db.QueryRowContext(ctx, `
				SELECT ic.id, ic.virtual_ip
				FROM ipsec_connections ic
				JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
				JOIN ipsec_certificates cert ON ic.remote_cert_id = cert.id
				WHERE ii.interface_name = $1 AND ii.agent_id = $2
				  AND cert.common_name = $3
				LIMIT 1
			`, interfaceLookupName, agent.ID, cn).Scan(&connectionID, &storedVIP)
		}
	}

	if err == sql.ErrNoRows {
		// Strategy 3: Match any connection on this interface (single-client case)
		err = db.QueryRowContext(ctx, `
			SELECT ic.id, ic.virtual_ip
			FROM ipsec_connections ic
			JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
			WHERE ii.interface_name = $1 AND ii.agent_id = $2
			LIMIT 1
		`, interfaceLookupName, agent.ID).Scan(&connectionID, &storedVIP)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			logger.Warning("IPSec connection not found for disconnect: interface_name=%s, remote=%s, agent=%s", connectionName, remoteID, agent.ID)
		} else {
			logger.Error("Failed to query IPSec connection for disconnect: %v", err)
		}
		return
	}

	// Determine the VIP for routing cleanup.
	// Use the SA monitor's reported VIP (clientVirtualIP) since that's the actual VIP
	// of the SA that disconnected. The stored VIP in DB might be different if a newer
	// SA connected with a different VIP (e.g., client connected via both IPv4 and IPv6).
	// We need to clean up routing for the DISCONNECTED SA's VIP, not the latest stored one.
	effectiveVIP := clientVirtualIP
	if effectiveVIP == "" && storedVIP.Valid && storedVIP.String != "" {
		// Fallback to stored VIP if SA monitor didn't report one
		effectiveVIP = storedVIP.String
	}

	// Step 2: Update DB - mark as disconnected immediately (UI accuracy),
	// but KEEP virtual_ip intact so reconnect handler can detect routing-still-intact.
	_, err = db.ExecContext(ctx, `
		UPDATE ipsec_connections
		SET is_connected = false, connected_since = NULL, updated_at = NOW()
		WHERE id = $1
	`, connectionID)

	if err != nil {
		logger.Error("Failed to update IPSec connection %d on disconnect: %v", connectionID, err)
	}

	logger.Info("IPSec connection %d updated: is_connected=false (routing teardown delayed 30s)", connectionID)

	// Store event audit record
	go g.storeIPSecConnectionEvent("disconnected", connectionID, 0, interfaceLookupName, agent.ID, remoteID, connectionName, "", effectiveVIP)

	// Step 3: Broadcast to frontend WebSocket for Live Activity
	g.broadcastIPSecClientDisconnected(connectionID, connectionName, effectiveVIP, agent.ID)

	// Step 4: Delay routing teardown by 30 seconds.
	// If the client reconnects within this window, the timer is cancelled and routing stays intact.
	// This prevents the traffic leak to eth0 during reconnect cycles.
	capturedAgentID := agent.ID
	capturedConnID := connectionID
	capturedVIP := effectiveVIP
	capturedVIPv6 := clientVirtualIPv6

	g.ipsecDisconnectMu.Lock()
	// Cancel any existing timer for this connection (shouldn't happen, but be safe)
	if existing, ok := g.ipsecDisconnectTimers[connectionID]; ok {
		existing.Timer.Stop()
	}
	g.ipsecDisconnectTimers[connectionID] = &ipsecPendingDisconnect{
		VIP:   effectiveVIP,
		VIPv6: clientVirtualIPv6,
		Timer: time.AfterFunc(30*time.Second, func() {
			g.ipsecDisconnectMu.Lock()
			delete(g.ipsecDisconnectTimers, capturedConnID)
			g.ipsecDisconnectMu.Unlock()

			logger.Info("IPSec disconnect grace period expired for connection %d, tearing down routing (vip=%s)", capturedConnID, capturedVIP)

			// Now clear virtual_ip in DB
			cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cleanupCancel()

			// SYMMETRIC v4+v6 clear: pruneOrphanBypassRules computes the
			// valid-VIP set from both columns. Clearing only v4 leaves
			// virtual_ip_ipv6 stale, which keeps IPv6 bypass rules alive
			// across pool reuse while v4 rules get pruned — observable
			// as "v4 internal-bypass breaks after disconnect, v6 still
			// works against a stale destination".
			_, dbErr := g.dbManager.GetDB().ExecContext(cleanupCtx, `
			UPDATE ipsec_connections
			SET virtual_ip = NULL, virtual_ip_ipv6 = NULL, updated_at = NOW()
			WHERE id = $1 AND is_connected = false
		`, capturedConnID)
			if dbErr != nil {
				logger.Error("Failed to clear virtual_ip for connection %d after grace period: %v", capturedConnID, dbErr)
			}

			// Send remove routing command to agent (includes IPv6 VIP for dual-stack cleanup)
			removeArgs := map[string]interface{}{
				"connection_id":     capturedConnID,
				"client_virtual_ip": capturedVIP,
			}
			if capturedVIPv6 != "" {
				removeArgs["client_virtual_ip_ipv6"] = capturedVIPv6
			}
			cmd := map[string]interface{}{
				"command": "remove_ipsec_overlay_client_routing",
				"args":    removeArgs,
			}
			g.sendOverlayRoutingCommand(capturedAgentID, cmd)
			// Invalidate the no-op skip cache so the next ipsec_client_connected
			// runs a full setup against a known-empty agent state.
			globalOverlayAppliedState.invalidate(fmt.Sprintf("ipsec:%d", capturedConnID))
			logger.Info("Sent remove_ipsec_overlay_client_routing for connection %d (vip=%s) after grace period", capturedConnID, capturedVIP)
		}),
	}
	g.ipsecDisconnectMu.Unlock()
	logger.Info("IPSec disconnect timer started (30s) for connection %d (vip=%s)", connectionID, effectiveVIP)
}

// processIPSecAutoRouting checks for routing rules and triggers overlay routing setup.
// This is the IPSec equivalent of processAutoRouting for WireGuard peers.
func (g *Gateway) processIPSecAutoRouting(ctx context.Context, agentID string, connectionID int, clientVirtualIP, clientVirtualIPv6, connectionName string) {
	db := g.dbManager.GetDB()

	// Query routing rule for this IPSec connection
	var ruleID int
	var routingPolicy string
	var routingProviderPeerID sql.NullInt64 // WireGuard exit
	var openvpnExitID sql.NullInt64         // OpenVPN exit
	var ipsecOverlayExitID sql.NullInt64    // IPSec exit
	var enabled bool

	err := db.QueryRowContext(ctx, `
		SELECT id, routing_policy, routing_provider_peer_id, openvpn_exit_id, ipsec_overlay_exit_id, enabled
		FROM peer_routing_rules
		WHERE ipsec_connection_id = $1 AND client_protocol = 'ipsec' AND enabled = true
		LIMIT 1
	`, connectionID).Scan(&ruleID, &routingPolicy, &routingProviderPeerID, &openvpnExitID, &ipsecOverlayExitID, &enabled)

	if err != nil {
		if err == sql.ErrNoRows {
			// No routing rule exists yet. Auto-create one with lowest_latency as default
			// so that new IPSec clients on overlay_clients interfaces always get routed.
			logger.Info("No routing rule found for IPSec connection %d - auto-creating with default policy lowest_latency", connectionID)
			g.autoCreateIPSecRoutingRule(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, connectionName)
		} else {
			logger.Error("Failed to query routing rule for IPSec connection %d: %v", connectionID, err)
		}
		return
	}

	logger.Info("Found routing rule %d for IPSec connection %d (policy=%s)", ruleID, connectionID, routingPolicy)

	// For dynamic policies (geo, lowest_latency, round_robin), re-select the best exit
	// rather than just using the pre-stored one. This ensures the client always gets
	// the optimal exit based on current conditions (latency, geo proximity, load).
	if routingPolicy != "" && routingPolicy != "manual" {
		g.applyDynamicIPSecRouting(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, connectionName, routingPolicy, ruleID)
		return
	}

	// Manual policy: use the pre-stored exit from the routing rule
	if routingProviderPeerID.Valid && routingProviderPeerID.Int64 > 0 {
		// WireGuard exit - cross-protocol routing
		g.setupIPSecRoutingViaWireGuardExit(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, int(routingProviderPeerID.Int64), connectionName)
	} else if ipsecOverlayExitID.Valid && ipsecOverlayExitID.Int64 > 0 {
		// IPSec exit - same-protocol routing
		g.setupIPSecRoutingViaIPSecExit(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, int(ipsecOverlayExitID.Int64), connectionName)
	} else if openvpnExitID.Valid && openvpnExitID.Int64 > 0 {
		// OpenVPN exit - cross-protocol routing (similar to WireGuard)
		g.setupIPSecRoutingViaOpenVPNExit(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, int(openvpnExitID.Int64), connectionName)
	} else {
		logger.Warning("Routing rule %d for IPSec connection %d has no exit assigned", ruleID, connectionID)
	}
}

// setupIPSecRoutingViaWireGuardExit sets up cross-protocol routing: IPSec client -> WireGuard exit
func (g *Gateway) setupIPSecRoutingViaWireGuardExit(ctx context.Context, agentID string, connectionID int, clientVirtualIP, clientVirtualIPv6 string, exitPeerID int, connectionName string) {
	db := g.dbManager.GetDB()

	// Query WireGuard exit peer details
	var peerName string
	var networkNamespace sql.NullString
	var overlayVethSubnet sql.NullString

	err := db.QueryRowContext(ctx, `
		SELECT peer_name, network_namespace, overlay_veth_subnet::text
		FROM wireguard_peers
		WHERE id = $1
	`, exitPeerID).Scan(&peerName, &networkNamespace, &overlayVethSubnet)

	if err != nil {
		logger.Error("Failed to query WireGuard exit peer %d: %v", exitPeerID, err)
		return
	}

	if !networkNamespace.Valid || networkNamespace.String == "" {
		logger.Error("WireGuard exit peer %d (%s) has no namespace - cannot route IPSec client through it", exitPeerID, peerName)
		return
	}

	// Calculate veth gateway IP from overlay_veth_subnet
	// The namespace-side IP is base+2 in the allocated subnet
	var vethGatewayIP string
	if overlayVethSubnet.Valid && overlayVethSubnet.String != "" {
		vethGatewayIP = calculateNamespaceIPFromSubnet(overlayVethSubnet.String)
	}

	if vethGatewayIP == "" {
		logger.Error("Cannot calculate veth gateway IP for WireGuard exit peer %d (subnet=%s)", exitPeerID, overlayVethSubnet.String)
		return
	}

	// Skip dispatch when nothing changed since the last setup. Prevents
	// teardown+rebuild churn that interrupts active TCP sessions for 2-10 s
	// while the routing table is half-built. See overlay_routing_state_cache.go
	// for the full failure mode.
	cacheKey := fmt.Sprintf("ipsec:%d", connectionID)
	proposed := appliedRoutingDecision{
		AgentID:      agentID,
		ExitProtocol: "wireguard",
		ExitID:       exitPeerID,
		VIPv4:        clientVirtualIP,
		VIPv6:        clientVirtualIPv6,
	}
	if globalOverlayAppliedState.matchesAndApply(cacheKey, proposed) {
		logger.Debug("IPSec auto-routing skip (unchanged): connection %d -> WG peer %d (%s)", connectionID, exitPeerID, peerName)
		return
	}

	logger.Info("IPSec auto-routing: connection %d (vip=%s) -> WG peer %d (%s) via %s, veth_gw=%s",
		connectionID, clientVirtualIP, exitPeerID, peerName, networkNamespace.String, vethGatewayIP)

	// Send routing command with veth_gateway_ip (cross-protocol bridge)
	cmdArgs := map[string]interface{}{
		"connection_id":     connectionID,
		"client_virtual_ip": clientVirtualIP,
		"exit_namespace":    networkNamespace.String, // Full namespace name (e.g., ns-DE-FRA-MV-403)
		"exit_id":           exitPeerID,
		"veth_gateway_ip":   vethGatewayIP, // Cross-protocol: pre-calculated WG veth IP
		"client_interface":  connectionName,
		"pushed_dns":        g.loadIPSecConnectionPushDNS(ctx, connectionID),
	}
	if clientVirtualIPv6 != "" {
		cmdArgs["client_virtual_ip_ipv6"] = clientVirtualIPv6
	}
	cmd := map[string]interface{}{
		"command": "setup_ipsec_overlay_client_routing",
		"args":    cmdArgs,
	}

	g.sendOverlayRoutingCommand(agentID, cmd)

	// Also send bypass networks if any exist
	g.sendIPSecBypassNetworksToAgent(ctx, connectionID, clientVirtualIP, clientVirtualIPv6, agentID)

	// Log routing event
	g.logIPSecAutoRoutingEvent(ctx, agentID, connectionID, exitPeerID, "wireguard", "manual")
}

// setupIPSecRoutingViaIPSecExit sets up same-protocol routing: IPSec client -> IPSec exit
func (g *Gateway) setupIPSecRoutingViaIPSecExit(ctx context.Context, agentID string, connectionID int, clientVirtualIP, clientVirtualIPv6 string, exitID int, connectionName string) {
	db := g.dbManager.GetDB()

	var exitName string
	var networkNamespace sql.NullString

	err := db.QueryRowContext(ctx, `
		SELECT exit_name, network_namespace
		FROM ipsec_overlay_exits
		WHERE id = $1
	`, exitID).Scan(&exitName, &networkNamespace)

	if err != nil {
		logger.Error("Failed to query IPSec exit %d: %v", exitID, err)
		return
	}

	if !networkNamespace.Valid || networkNamespace.String == "" {
		logger.Error("IPSec exit %d (%s) has no namespace", exitID, exitName)
		return
	}

	// Skip dispatch when nothing changed since the last setup.
	cacheKeyIPSec := fmt.Sprintf("ipsec:%d", connectionID)
	if globalOverlayAppliedState.matchesAndApply(cacheKeyIPSec, appliedRoutingDecision{
		AgentID:      agentID,
		ExitProtocol: "ipsec",
		ExitID:       exitID,
		VIPv4:        clientVirtualIP,
		VIPv6:        clientVirtualIPv6,
	}) {
		logger.Debug("IPSec auto-routing skip (unchanged): connection %d -> IPSec exit %d (%s)", connectionID, exitID, exitName)
		return
	}

	logger.Info("IPSec auto-routing: connection %d (vip=%s) -> IPSec exit %d (%s) via %s",
		connectionID, clientVirtualIP, exitID, exitName, networkNamespace.String)

	// For IPSec-to-IPSec, let the agent look up the veth gateway IP itself
	ipsecCmdArgs := map[string]interface{}{
		"connection_id":     connectionID,
		"client_virtual_ip": clientVirtualIP,
		"exit_namespace":    exitName, // Exit name (agent prepends ns-ipsec- prefix)
		"exit_id":           exitID,
		"client_interface":  connectionName,
		"pushed_dns":        g.loadIPSecConnectionPushDNS(ctx, connectionID),
	}
	if clientVirtualIPv6 != "" {
		ipsecCmdArgs["client_virtual_ip_ipv6"] = clientVirtualIPv6
	}
	cmd := map[string]interface{}{
		"command": "setup_ipsec_overlay_client_routing",
		"args":    ipsecCmdArgs,
	}

	g.sendOverlayRoutingCommand(agentID, cmd)
	g.sendIPSecBypassNetworksToAgent(ctx, connectionID, clientVirtualIP, clientVirtualIPv6, agentID)
	g.logIPSecAutoRoutingEvent(ctx, agentID, connectionID, exitID, "ipsec", "manual")
}

// setupIPSecRoutingViaOpenVPNExit sets up cross-protocol routing: IPSec client -> OpenVPN exit
func (g *Gateway) setupIPSecRoutingViaOpenVPNExit(ctx context.Context, agentID string, connectionID int, clientVirtualIP, clientVirtualIPv6 string, exitID int, connectionName string) {
	db := g.dbManager.GetDB()

	var exitName string
	var networkNamespace sql.NullString
	var vethSubnet sql.NullString

	err := db.QueryRowContext(ctx, `
		SELECT exit_name, network_namespace, veth_subnet
		FROM openvpn_overlay_exits
		WHERE id = $1
	`, exitID).Scan(&exitName, &networkNamespace, &vethSubnet)

	if err != nil {
		logger.Error("Failed to query OpenVPN exit %d: %v", exitID, err)
		return
	}

	if !networkNamespace.Valid || networkNamespace.String == "" {
		logger.Error("OpenVPN exit %d (%s) has no namespace", exitID, exitName)
		return
	}

	var vethGatewayIP string
	if vethSubnet.Valid && vethSubnet.String != "" {
		vethGatewayIP = calculateNamespaceIPFromSubnet(vethSubnet.String)
	}

	if vethGatewayIP == "" {
		logger.Error("Cannot calculate veth gateway IP for OpenVPN exit %d (subnet=%s)", exitID, vethSubnet.String)
		return
	}

	// Skip dispatch when nothing changed since the last setup.
	cacheKeyOvpn := fmt.Sprintf("ipsec:%d", connectionID)
	if globalOverlayAppliedState.matchesAndApply(cacheKeyOvpn, appliedRoutingDecision{
		AgentID:      agentID,
		ExitProtocol: "openvpn",
		ExitID:       exitID,
		VIPv4:        clientVirtualIP,
		VIPv6:        clientVirtualIPv6,
	}) {
		logger.Debug("IPSec auto-routing skip (unchanged): connection %d -> OVPN exit %d (%s)", connectionID, exitID, exitName)
		return
	}

	logger.Info("IPSec auto-routing: connection %d (vip=%s) -> OVPN exit %d (%s) via %s, veth_gw=%s",
		connectionID, clientVirtualIP, exitID, exitName, networkNamespace.String, vethGatewayIP)

	ovpnCmdArgs := map[string]interface{}{
		"connection_id":     connectionID,
		"client_virtual_ip": clientVirtualIP,
		"exit_namespace":    networkNamespace.String,
		"exit_id":           exitID,
		"veth_gateway_ip":   vethGatewayIP,
		"client_interface":  connectionName,
		"pushed_dns":        g.loadIPSecConnectionPushDNS(ctx, connectionID),
	}
	if clientVirtualIPv6 != "" {
		ovpnCmdArgs["client_virtual_ip_ipv6"] = clientVirtualIPv6
	}
	cmd := map[string]interface{}{
		"command": "setup_ipsec_overlay_client_routing",
		"args":    ovpnCmdArgs,
	}

	g.sendOverlayRoutingCommand(agentID, cmd)
	g.sendIPSecBypassNetworksToAgent(ctx, connectionID, clientVirtualIP, clientVirtualIPv6, agentID)
	g.logIPSecAutoRoutingEvent(ctx, agentID, connectionID, exitID, "openvpn", "manual")
}

// calculateNamespaceIPFromSubnet calculates the namespace-side IP from a veth subnet CIDR.
// For subnet 10.200.130.32/28, the namespace IP is base+2 = 10.200.130.34
func calculateNamespaceIPFromSubnet(subnetCIDR string) string {
	subnetCIDR = strings.TrimSpace(subnetCIDR)
	if subnetCIDR == "" {
		return ""
	}

	ip, _, err := net.ParseCIDR(subnetCIDR)
	if err != nil {
		logger.Error("Failed to parse veth subnet CIDR %s: %v", subnetCIDR, err)
		return ""
	}

	ipv4 := ip.To4()
	if ipv4 == nil {
		return ""
	}

	// Namespace-side IP is network address + 2
	nsIP := net.IPv4(ipv4[0], ipv4[1], ipv4[2], ipv4[3]+2)
	return nsIP.String()
}

// applyDynamicIPSecRouting uses the routing manager to dynamically select the best exit
// based on the stored routing policy (geo, lowest_latency, round_robin).
func (g *Gateway) applyDynamicIPSecRouting(ctx context.Context, agentID string, connectionID int, clientVirtualIP, clientVirtualIPv6, connectionName, routingPolicy string, ruleID int) {
	db := g.dbManager.GetDB()

	// Get the IPSec interface's overlay_provider_interface_id (WireGuard provider)
	var providerInterfaceID int
	var clientInterfaceID int
	err := db.QueryRowContext(ctx, `
		SELECT ic.interface_id, ii.overlay_provider_interface_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1 AND ii.overlay_provider_interface_id IS NOT NULL
	`, connectionID).Scan(&clientInterfaceID, &providerInterfaceID)

	if err != nil {
		logger.Error("Failed to get IPSec overlay provider for dynamic routing (connection=%d): %v", connectionID, err)
		return
	}

	// Use the routing manager to select the best exit
	routingManager := NewOverlayClientRoutingManager(g)
	exit, err := routingManager.SelectExitForPeerWithPool(ctx, connectionID, RoutingPolicy(routingPolicy), providerInterfaceID, clientInterfaceID, "ipsec")

	if err != nil {
		logger.Error("Dynamic exit selection failed for IPSec connection %d (policy=%s): %v", connectionID, routingPolicy, err)
		return
	}

	logger.Info("Dynamic exit selected for IPSec connection %d (policy=%s): exit=%d (%s), reason=%s",
		connectionID, routingPolicy, exit.ExitPeerID, exit.ExitPeerName, exit.SelectionReason)

	// Update the routing rule with the newly selected exit
	exitProtocol := exit.ExitProtocol
	if exitProtocol == "" {
		exitProtocol = "wireguard"
	}

	if exitProtocol == "openvpn" {
		_, _ = db.ExecContext(ctx, `
			UPDATE peer_routing_rules
			SET openvpn_exit_id = $1, routing_provider_peer_id = NULL, exit_protocol = 'openvpn', updated_at = NOW()
			WHERE id = $2
		`, exit.ExitPeerID, ruleID)
		g.setupIPSecRoutingViaOpenVPNExit(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, exit.ExitPeerID, connectionName)
	} else {
		// Default to WireGuard exit
		_, _ = db.ExecContext(ctx, `
			UPDATE peer_routing_rules
			SET routing_provider_peer_id = $1, openvpn_exit_id = NULL, exit_protocol = 'wireguard', updated_at = NOW()
			WHERE id = $2
		`, exit.ExitPeerID, ruleID)
		g.setupIPSecRoutingViaWireGuardExit(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, exit.ExitPeerID, connectionName)
	}
}

// broadcastIPSecClientConnected broadcasts IPSec client connection to frontend WebSocket for Live Activity
func (g *Gateway) broadcastIPSecClientConnected(connectionID int, connectionName, remoteID, clientVirtualIP, agentID string) {
	message := map[string]interface{}{
		"type": "ipsec_client_connected",
		"data": map[string]interface{}{
			"connection_id":   connectionID,
			"connection_name": connectionName,
			"remote_id":       remoteID,
			"virtual_ip":      clientVirtualIP,
			"agent_id":        agentID,
			"timestamp":       time.Now().UTC().Format(time.RFC3339),
		},
	}

	g.BroadcastToFrontendClients(message)
	logger.Info("Broadcast ipsec_client_connected: %s (vip=%s)", remoteID, clientVirtualIP)
}

// broadcastIPSecClientDisconnected broadcasts IPSec client disconnection to frontend WebSocket for Live Activity
func (g *Gateway) broadcastIPSecClientDisconnected(connectionID int, connectionName, clientVirtualIP, agentID string) {
	message := map[string]interface{}{
		"type": "ipsec_client_disconnected",
		"data": map[string]interface{}{
			"connection_id":   connectionID,
			"connection_name": connectionName,
			"virtual_ip":      clientVirtualIP,
			"agent_id":        agentID,
			"timestamp":       time.Now().UTC().Format(time.RFC3339),
		},
	}

	g.BroadcastToFrontendClients(message)
	logger.Info("Broadcast ipsec_client_disconnected: connection=%s (vip=%s)", connectionName, clientVirtualIP)
}

// logIPSecAutoRoutingEvent logs an IPSec auto-routing event to the database
func (g *Gateway) logIPSecAutoRoutingEvent(ctx context.Context, agentID string, connectionID, exitID int, exitProtocol, routingPolicy string) {
	_, err := g.dbManager.GetDB().ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id, event_type, peer_id, exit_peer_id,
			routing_policy, trigger_type, success, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
	`, agentID,
		fmt.Sprintf("ipsec_routing_via_%s", exitProtocol),
		connectionID,
		exitID,
		routingPolicy,
		"ipsec_client_connected",
		true,
	)

	if err != nil {
		logger.Error("Failed to log IPSec auto-routing event: %v", err)
	}
}

// extractCNFromDN extracts the Common Name from an X.509 Distinguished Name string.
// Examples:
//
//	"O=Privycs, CN=workstation-shielded"  -> "workstation-shielded"
//	"CN=my-client"                           -> "my-client"
//	"C=AT, O=Privycs, CN=server"            -> "server"
//	"not-a-dn"                               -> ""
func extractCNFromDN(dn string) string {
	for _, part := range strings.Split(dn, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "CN=") || strings.HasPrefix(part, "cn=") {
			return strings.TrimSpace(part[3:])
		}
	}
	return ""
}

// storeIPSecConnectionEvent stores an event in the ipsec_connection_events audit table
func (g *Gateway) storeIPSecConnectionEvent(eventType string, connectionID, interfaceID int, interfaceName, agentID, remoteID, connectionName, remoteAddress, virtualIP string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// If interfaceID is 0, try to look it up
	var ifaceIDPtr *int
	if interfaceID > 0 {
		ifaceIDPtr = &interfaceID
	} else {
		var lookupID int
		err := db.QueryRowContext(ctx, `
			SELECT id FROM ipsec_interfaces WHERE interface_name = $1 AND agent_id = $2 LIMIT 1
		`, interfaceName, agentID).Scan(&lookupID)
		if err == nil {
			ifaceIDPtr = &lookupID
		}
	}

	_, err := db.ExecContext(ctx, `
		INSERT INTO ipsec_connection_events (
			connection_id, interface_id, interface_name, agent_id,
			remote_id, connection_name, event_type,
			remote_address, virtual_ip, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
	`, connectionID, ifaceIDPtr, interfaceName, agentID,
		remoteID, connectionName, eventType,
		remoteAddress, virtualIP)

	if err != nil {
		logger.Warning("Failed to store ipsec_connection_events: %v", err)
	}
}

// autoCreateIPSecRoutingRule creates a default routing rule (lowest_latency) for an IPSec
// connection that has no routing rule yet. This ensures that new clients on overlay_clients
// interfaces are always routed through an exit point, even if the user hasn't explicitly
// configured routing yet.
func (g *Gateway) autoCreateIPSecRoutingRule(ctx context.Context, agentID string, connectionID int, clientVirtualIP, clientVirtualIPv6, connectionName string) {
	db := g.dbManager.GetDB()

	// Get the overlay_provider_interface_id AND interface-level policy.
	// The WG autoCreate has been reading overlay_routing_policy off the
	// interface for ages; the IPSec equivalent was missing that read and
	// hard-coded lowest_latency, so twin clones whose source had a
	// different operator-set policy (e.g. geo_nearest) came up wearing
	// lowest_latency after the first auto-create fired.
	var providerInterfaceID int
	var clientInterfaceID int
	var interfacePolicy sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT ic.interface_id, ii.overlay_provider_interface_id, ii.overlay_routing_policy
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1 AND ii.overlay_provider_interface_id IS NOT NULL
	`, connectionID).Scan(&clientInterfaceID, &providerInterfaceID, &interfacePolicy)

	if err != nil {
		logger.Error("Cannot auto-create routing rule for IPSec connection %d: no overlay provider configured: %v", connectionID, err)
		return
	}

	// If a routing rule already exists for this connection (e.g. inserted
	// by remapIPSecConnectionRoutingRules during a Twin-clone migration),
	// honor it — return without touching it. The previous code used
	// ON CONFLICT DO UPDATE which silently overwrote a twin's source-
	// cloned geo_nearest with lowest_latency the moment the first client
	// connected. processIPSecAutoRouting's normal "found rule" path
	// would have run instead if it had matched here on entry.
	var existingRuleID int
	var existingPolicy sql.NullString
	var existingExitPeerID sql.NullInt64
	_ = db.QueryRowContext(ctx, `
		SELECT id, routing_policy, routing_provider_peer_id
		FROM peer_routing_rules
		WHERE ipsec_connection_id = $1 AND enabled = true
		LIMIT 1
	`, connectionID).Scan(&existingRuleID, &existingPolicy, &existingExitPeerID)
	if existingRuleID > 0 && existingPolicy.Valid && strings.TrimSpace(existingPolicy.String) != "" {
		logger.Info("autoCreateIPSec: existing rule %d found for connection %d (policy=%s) — keeping it",
			existingRuleID, connectionID, existingPolicy.String)
		// Resolve the exit. If the existing rule already pins an exit
		// (manual policy), use it. Otherwise dynamically re-select using
		// the rule's policy so re-connects don't get stuck on a stale
		// exit choice from a long-ago session.
		if existingExitPeerID.Valid && existingExitPeerID.Int64 > 0 {
			g.setupIPSecRoutingViaWireGuardExit(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, int(existingExitPeerID.Int64), connectionName)
		} else {
			g.applyDynamicIPSecRouting(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, connectionName, existingPolicy.String, existingRuleID)
		}
		return
	}

	// Determine policy: interface override > twin-source policy > default.
	policy := RoutingPolicyLowestLatency
	if interfacePolicy.Valid && strings.TrimSpace(interfacePolicy.String) != "" {
		policy = RoutingPolicy(interfacePolicy.String)
	} else {
		// Twin clone: inherit the source connection's routing policy when
		// the clone interface has no own overlay_routing_policy set. This
		// preserves the operator's geo_nearest / round_robin / manual
		// choice across cross-agent twin creation even when the source
		// connection-level rule wasn't successfully remap-copied (e.g.
		// because a previous twin instance got deleted with cascade).
		var srcPolicy sql.NullString
		_ = db.QueryRowContext(ctx, `
			SELECT src_prr.routing_policy
			FROM interface_twins it
			JOIN ipsec_connections cur_conn ON cur_conn.id = $1
			JOIN ipsec_connections src_conn
			  ON src_conn.interface_id = it.source_interface_id
			 AND src_conn.connection_name = cur_conn.connection_name
			JOIN peer_routing_rules src_prr
			  ON src_prr.ipsec_connection_id = src_conn.id
			WHERE it.clone_interface_id = cur_conn.interface_id
			  AND it.protocol = 'ipsec'
			  AND src_prr.enabled = true
			LIMIT 1
		`, connectionID).Scan(&srcPolicy)
		if srcPolicy.Valid && strings.TrimSpace(srcPolicy.String) != "" {
			policy = RoutingPolicy(srcPolicy.String)
			logger.Info("autoCreateIPSec: connection %d inherits policy %q from twin source",
				connectionID, srcPolicy.String)
		}
	}

	// Use the routing manager to select the best exit with the resolved policy
	routingManager := NewOverlayClientRoutingManager(g)
	exit, err := routingManager.SelectExitForPeerWithPool(ctx, connectionID, policy, providerInterfaceID, clientInterfaceID, "ipsec")

	if err != nil {
		logger.Error("Auto-create routing: failed to select exit for IPSec connection %d (policy=%s): %v", connectionID, policy, err)
		return
	}

	// Store the routing rule. DO NOTHING on conflict — the existing-rule
	// short-circuit above is the primary defense; this is the second-line
	// guard against an INSERT race.
	var ruleID int
	err = db.QueryRowContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, ipsec_connection_id, routing_provider_peer_id, routing_policy, client_protocol, enabled)
		VALUES ($1, $2, $3, $4, 'ipsec', true)
		ON CONFLICT (ipsec_connection_id) WHERE ipsec_connection_id IS NOT NULL AND enabled = true
		DO NOTHING
		RETURNING id
	`, providerInterfaceID, connectionID, exit.ExitPeerID, string(policy)).Scan(&ruleID)

	if err == sql.ErrNoRows {
		logger.Info("autoCreateIPSec: lost INSERT race for connection %d — using existing rule", connectionID)
	} else if err != nil {
		logger.Error("Auto-create routing: failed to store rule for IPSec connection %d: %v", connectionID, err)
		return
	} else {
		logger.Info("Auto-created routing rule %d for IPSec connection %d (policy=%s, exit=%d %s)",
			ruleID, connectionID, policy, exit.ExitPeerID, exit.ExitPeerName)
	}

	// Now apply the routing via the selected exit
	g.setupIPSecRoutingViaWireGuardExit(ctx, agentID, connectionID, clientVirtualIP, clientVirtualIPv6, exit.ExitPeerID, connectionName)
}
