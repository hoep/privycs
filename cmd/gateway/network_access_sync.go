package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/lib/pq"
)

// ============================================================================
// NETWORK ACCESS ENFORCEMENT SYNC (WebSocket Push to Agent)
// ============================================================================
//
// Resolves effective access control rules per agent and pushes them as
// iptables FORWARD-chain rules. The agent applies a PRIVYCS-ACCESS custom
// chain with per-client-IP accept/deny rules.
//
// Data flow:
//   1. Gateway resolves VPN client IPs assigned to users on this agent
//   2. For each user: merge direct + group-based network access grants
//   3. Push {source_ip, allowed_networks[]} rules via WebSocket
//   4. Agent atomically rebuilds PRIVYCS-ACCESS iptables chain
//
// Message type: "network_access_sync"
// Agent response: "network_access_ack"

// NetworkAccessSyncRule represents a per-client enforcement rule
type NetworkAccessSyncRule struct {
	SourceIP        string                   `json:"source_ip"`
	SourceIPv6      string                   `json:"source_ipv6,omitempty"`
	Protocol        string                   `json:"protocol"`
	UserID          string                   `json:"user_id"`
	UserName        string                   `json:"user_name"`
	PeerName        string                   `json:"peer_name"`
	AllowedNetworks []NetworkAccessSyncEntry `json:"allowed_networks"`
}

// NetworkAccessSyncEntry represents a single allowed network destination
type NetworkAccessSyncEntry struct {
	NetworkCIDR      string   `json:"network_cidr"`
	NetworkName      string   `json:"network_name"`
	AccessType       string   `json:"access_type"`
	AllowedProtocols []string `json:"allowed_protocols,omitempty"`
	AllowedPorts     []int    `json:"allowed_ports,omitempty"`
	DeniedPorts      []int    `json:"denied_ports,omitempty"`
}

// syncNetworkAccessToAgent resolves and pushes network access rules to an agent
func (g *Gateway) syncNetworkAccessToAgent(agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	rules, err := g.resolveAccessRulesForAgent(ctx, agentID)
	if err != nil {
		log.Printf("ERROR: Failed to resolve network access rules for agent %s: %v", agentID, err)
		return
	}

	// Find connected agent
	g.agentsMutex.RLock()
	agent, connected := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !connected {
		log.Printf("WARNING: Agent %s not connected, network access sync deferred", agentID)
		return
	}

	msg := GatewayMessage{
		Type:      "network_access_sync",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"rules": rules,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		log.Printf("ERROR: Failed to send network access sync to agent %s: %v", agentID, err)
		return
	}

	// Cache resolved rules in firewall_rules_cache for the Firewall Rules UI tab
	go g.cacheAccessRulesForAgent(agentID, rules)

	log.Printf("INFO: Sent network access sync to agent %s (%d client rules)", agentID, len(rules))
}

// cacheAccessRulesForAgent persists the resolved rules in firewall_rules_cache
// for auditing and the Firewall Rules UI tab. Best-effort, non-blocking.
func (g *Gateway) cacheAccessRulesForAgent(agentID string, rules []NetworkAccessSyncRule) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	now := time.Now()

	// Clear existing rules for all users on this agent
	_, _ = db.ExecContext(ctx, `DELETE FROM firewall_rules_cache WHERE agent_id = $1`, agentID)

	for _, rule := range rules {
		for _, network := range rule.AllowedNetworks {
			action := "ACCEPT"
			if network.AccessType == "deny" {
				action = "DROP"
			}

			ruleContent := fmt.Sprintf("iptables -A PRIVYCS-ACCESS -s %s -d %s -j %s",
				rule.SourceIP, network.NetworkCIDR, action)

			_, err := db.ExecContext(ctx, `
				INSERT INTO firewall_rules_cache (
					user_id, agent_id, rule_chain, rule_type, rule_content,
					source_ip, destination_cidr, protocol, destination_port, action,
					is_applied, applied_at, generated_at, peer_name, vpn_protocol
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
				rule.UserID, agentID, "FORWARD", "iptables", ruleContent,
				rule.SourceIP, network.NetworkCIDR, "all", 0, action,
				true, now, now, rule.PeerName, rule.Protocol,
			)
			if err != nil {
				log.Printf("WARNING: Failed to cache firewall rule for user %s: %v", rule.UserID, err)
			}
		}
	}

	log.Printf("INFO: Cached %d firewall rules for agent %s", len(rules), agentID)
}

// syncNetworkAccessToAllAgents pushes access rules to all connected agents
func (g *Gateway) syncNetworkAccessToAllAgents() {
	g.agentsMutex.RLock()
	agentIDs := make([]string, 0, len(g.agents))
	for id := range g.agents {
		agentIDs = append(agentIDs, id)
	}
	g.agentsMutex.RUnlock()

	for _, agentID := range agentIDs {
		g.syncNetworkAccessToAgent(agentID)
	}

	log.Printf("INFO: Network access sync triggered for %d agents", len(agentIDs))
}

// resolveAccessRulesForAgent builds the per-client enforcement rules for an agent.
// It queries all three VPN protocol tables to find client-to-user mappings,
// then resolves each user's combined (direct + group) network access grants.
func (g *Gateway) resolveAccessRulesForAgent(ctx context.Context, agentID string) ([]NetworkAccessSyncRule, error) {
	db := g.dbManager.GetDB()

	// Step 1: Get all VPN clients on this agent with user assignments.
	// Union across WireGuard peers, OpenVPN clients, and IPSec connections.
	clientMappings, err := getVPNClientUserMappings(ctx, db, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get VPN client mappings: %w", err)
	}

	if len(clientMappings) == 0 {
		return []NetworkAccessSyncRule{}, nil
	}

	// Step 2: For each user, resolve combined network access (direct + group).
	// We cache per-user to avoid duplicate queries when a user has multiple VPN connections.
	userAccessCache := make(map[string][]NetworkAccessSyncEntry)
	userNameCache := make(map[string]string)

	for _, cm := range clientMappings {
		if _, cached := userAccessCache[cm.UserID]; cached {
			continue
		}

		entries, userName, err := resolveUserNetworkAccess(ctx, db, cm.UserID)
		if err != nil {
			log.Printf("WARNING: Failed to resolve access for user %s: %v", cm.UserID, err)
			userAccessCache[cm.UserID] = []NetworkAccessSyncEntry{}
			continue
		}
		userAccessCache[cm.UserID] = entries
		userNameCache[cm.UserID] = userName
	}

	// Step 3: Build per-client rules for assigned peers
	rules := make([]NetworkAccessSyncRule, 0, len(clientMappings))
	for _, cm := range clientMappings {
		allowedNetworks := userAccessCache[cm.UserID]
		rules = append(rules, NetworkAccessSyncRule{
			SourceIP:        cm.VPNIP,
			SourceIPv6:      cm.VPNIPv6,
			Protocol:        cm.Protocol,
			UserID:          cm.UserID,
			UserName:        userNameCache[cm.UserID],
			PeerName:        cm.PeerName,
			AllowedNetworks: allowedNetworks,
		})
	}

	// Step 4: Include unassigned peers from client-facing interfaces.
	// These get empty AllowedNetworks, which causes the agent to apply
	// only the per-client DROP rule (default-deny for unassigned devices).
	unassigned, err := getUnassignedClientPeers(ctx, db, agentID)
	if err != nil {
		log.Printf("WARNING: Failed to get unassigned peers for agent %s: %v", agentID, err)
	} else {
		for _, up := range unassigned {
			rules = append(rules, NetworkAccessSyncRule{
				SourceIP:        up.VPNIP,
				SourceIPv6:      up.VPNIPv6,
				Protocol:        up.Protocol,
				UserID:          "",
				UserName:        "(unassigned)",
				PeerName:        up.PeerName,
				AllowedNetworks: []NetworkAccessSyncEntry{},
			})
		}
		if len(unassigned) > 0 {
			log.Printf("INFO: Including %d unassigned client peers for agent %s (default-deny)", len(unassigned), agentID)
		}
	}

	return rules, nil
}

// vpnClientMapping represents a VPN client's user assignment and IP
type vpnClientMapping struct {
	UserID   string
	VPNIP    string
	VPNIPv6  string
	Protocol string // "wireguard", "openvpn", "ipsec"
	PeerName string
}

// getVPNClientUserMappings returns all VPN client IPs with user assignments on this agent.
// Queries wireguard_peers, openvpn_clients, and ipsec_connections tables.
// For WireGuard: extracts the first IPv4 /32 address from the comma-separated allowed_ips field.
func getVPNClientUserMappings(ctx context.Context, db *sql.DB, agentID string) ([]vpnClientMapping, error) {
	// Extract both IPv4 (/32) and IPv6 (/128) addresses from allowed_ips.
	// WireGuard allowed_ips format: "10.101.110.4/32,fd52:52:52::4/128"
	// The helper function extract_ipv6 finds the /128 entry containing ":"
	query := `
		WITH wg_peers AS (
			SELECT wp.user_id,
			       split_part(split_part(wp.allowed_ips, ',', 1), '/', 1) AS vpn_ip,
			       wp.allowed_ips,
			       'wireguard' AS protocol,
			       COALESCE(wp.peer_name, '') AS peer_name
			FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
			WHERE wi.agent_id = $1
			  AND wp.user_id IS NOT NULL AND wp.user_id != ''
			  AND wp.allowed_ips IS NOT NULL AND wp.allowed_ips != ''
			  AND wp.allowed_ips LIKE '%/32%'
		)
		SELECT user_id, vpn_ip,
		       COALESCE((
		           SELECT split_part(trim(elem), '/', 1)
		           FROM unnest(string_to_array(allowed_ips, ',')) AS elem
		           WHERE trim(elem) LIKE '%:%'
		           LIMIT 1
		       ), '') AS vpn_ipv6,
		       protocol, peer_name
		FROM wg_peers

		UNION ALL

		SELECT oc.user_id,
		       split_part(COALESCE(oc.static_ip::text, oc.assigned_ip::text, ''), '/', 1) AS vpn_ip,
		       '' AS vpn_ipv6,
		       'openvpn' AS protocol,
		       COALESCE(oc.client_name, '') AS peer_name
		FROM openvpn_clients oc
		JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
		WHERE oi.agent_id = $1
		  AND oc.user_id IS NOT NULL AND oc.user_id != ''
		  AND COALESCE(oc.static_ip::text, oc.assigned_ip::text, '') != ''

		UNION ALL

		SELECT ic.user_id, ic.virtual_ip,
		       '' AS vpn_ipv6,
		       'ipsec' AS protocol,
		       COALESCE(ic.connection_name, '') AS peer_name
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.agent_id = $1
		  AND ic.user_id IS NOT NULL AND ic.user_id != ''
		  AND ic.virtual_ip IS NOT NULL AND ic.virtual_ip != ''
	`

	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query VPN client mappings: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	var mappings []vpnClientMapping
	for rows.Next() {
		var m vpnClientMapping
		if err := rows.Scan(&m.UserID, &m.VPNIP, &m.VPNIPv6, &m.Protocol, &m.PeerName); err != nil {
			return nil, fmt.Errorf("failed to scan VPN client mapping: %w", err)
		}
		mappings = append(mappings, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating VPN client mappings: %w", err)
	}

	return mappings, nil
}

// getUnassignedClientPeers returns VPN peers on client-facing interfaces that have
// no user_id assignment. These must receive a DROP rule to enforce default-deny.
// Excludes overlay_providers and site-to-site (wgRouter*) interfaces.
func getUnassignedClientPeers(ctx context.Context, db *sql.DB, agentID string) ([]vpnClientMapping, error) {
	query := `
		WITH unassigned AS (
			SELECT '' AS user_id,
			       split_part(split_part(wp.allowed_ips, ',', 1), '/', 1) AS vpn_ip,
			       wp.allowed_ips,
			       'wireguard' AS protocol,
			       COALESCE(wp.peer_name, '') AS peer_name
			FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
			WHERE wi.agent_id = $1
			  AND (wp.user_id IS NULL OR wp.user_id = '')
			  AND wp.allowed_ips IS NOT NULL AND wp.allowed_ips != ''
			  AND wp.allowed_ips LIKE '%/32%'
			  AND wi.interface_role != 'overlay_providers'
			  AND wi.interface_name NOT LIKE 'wgRouter%'
			  AND wi.interface_name NOT LIKE 'wgVPNProviders%'
		)
		SELECT user_id, vpn_ip,
		       COALESCE((
		           SELECT split_part(trim(elem), '/', 1)
		           FROM unnest(string_to_array(allowed_ips, ',')) AS elem
		           WHERE trim(elem) LIKE '%:%'
		           LIMIT 1
		       ), '') AS vpn_ipv6,
		       protocol, peer_name
		FROM unassigned
	`

	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query unassigned peers: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	var mappings []vpnClientMapping
	for rows.Next() {
		var m vpnClientMapping
		if err := rows.Scan(&m.UserID, &m.VPNIP, &m.VPNIPv6, &m.Protocol, &m.PeerName); err != nil {
			return nil, fmt.Errorf("failed to scan unassigned peer: %w", err)
		}
		mappings = append(mappings, m)
	}

	return mappings, rows.Err()
}

// resolveUserNetworkAccess returns the combined direct + group network access for a user
func resolveUserNetworkAccess(ctx context.Context, db *sql.DB, userID string) ([]NetworkAccessSyncEntry, string, error) {
	// Get user email for logging/display
	var userName string
	err := db.QueryRowContext(ctx, `SELECT COALESCE(email, '') FROM users WHERE id = $1`, userID).Scan(&userName)
	if err != nil && err != sql.ErrNoRows {
		return nil, "", fmt.Errorf("failed to get user email: %w", err)
	}

	// Query direct user-to-network access grants
	directQuery := `
		SELECT n.network_cidr, n.network_name, una.access_type,
		       una.allowed_protocols, una.allowed_ports, una.denied_ports
		FROM user_network_access una
		JOIN networks n ON una.network_id = n.id
		WHERE una.user_id = $1 AND una.is_active = true
		  AND (una.starts_at IS NULL OR una.starts_at <= NOW())
		  AND (una.expires_at IS NULL OR una.expires_at > NOW())
		  AND n.is_active = true
	`

	entries, err := scanNetworkAccessEntries(ctx, db, directQuery, userID)
	if err != nil {
		return nil, userName, fmt.Errorf("failed to query direct access: %w", err)
	}

	// Query group-based network access grants (simple group_network_access table)
	groupQuery := `
		SELECT DISTINCT n.network_cidr, n.network_name, gna.access_type,
		       gna.allowed_protocols, gna.allowed_ports, gna.denied_ports
		FROM group_network_access gna
		JOIN user_group_members ugm ON gna.user_group_id = ugm.user_group_id
		JOIN networks n ON gna.network_id = n.id
		WHERE ugm.user_id = $1 AND ugm.is_active = true
		  AND gna.is_active = true
		  AND (gna.starts_at IS NULL OR gna.starts_at <= NOW())
		  AND (gna.expires_at IS NULL OR gna.expires_at > NOW())
		  AND n.is_active = true
	`

	groupEntries, err := scanNetworkAccessEntries(ctx, db, groupQuery, userID)
	if err != nil {
		return nil, userName, fmt.Errorf("failed to query group access: %w", err)
	}

	// Query access_control_matrix grants (supports User Group -> Network Group mappings)
	// This covers all 4 matrix variants:
	//   1. Direct user + direct network
	//   2. Direct user + network group -> network group members
	//   3. User group (via membership) + direct network
	//   4. User group (via membership) + network group -> network group members
	matrixQuery := `
		SELECT DISTINCT n.network_cidr, n.network_name, acm.access_type,
		       acm.allowed_protocols, acm.allowed_ports, acm.denied_ports
		FROM access_control_matrix acm
		LEFT JOIN user_group_members ugm
		     ON acm.user_group_id IS NOT NULL
		    AND acm.user_group_id = ugm.user_group_id
		    AND ugm.is_active = true
		LEFT JOIN network_group_members ngm
		     ON acm.network_group_id IS NOT NULL
		    AND acm.network_group_id::text = ngm.network_group_id::text
		JOIN networks n
		     ON n.id = COALESCE(ngm.network_id, acm.network_id)
		WHERE acm.is_active = true
		  AND (acm.starts_at IS NULL OR acm.starts_at <= NOW())
		  AND (acm.expires_at IS NULL OR acm.expires_at > NOW())
		  AND n.is_active = true
		  AND (
		       acm.user_id = $1
		    OR ugm.user_id = $1
		    OR acm.applies_to_all_users = true
		  )
		  AND (
		       acm.network_id IS NOT NULL
		    OR acm.network_group_id IS NOT NULL
		    OR acm.applies_to_all_networks = true
		  )
	`

	matrixEntries, err := scanNetworkAccessEntries(ctx, db, matrixQuery, userID)
	if err != nil {
		return nil, userName, fmt.Errorf("failed to query matrix access: %w", err)
	}

	// Merge all sources: de-duplicate by network CIDR (direct grants take priority)
	seen := make(map[string]bool)
	for _, e := range entries {
		seen[e.NetworkCIDR] = true
	}
	for _, e := range groupEntries {
		if !seen[e.NetworkCIDR] {
			entries = append(entries, e)
			seen[e.NetworkCIDR] = true
		}
	}
	for _, e := range matrixEntries {
		if !seen[e.NetworkCIDR] {
			entries = append(entries, e)
			seen[e.NetworkCIDR] = true
		}
	}

	return entries, userName, nil
}

// scanNetworkAccessEntries executes a query and scans results into NetworkAccessSyncEntry
func scanNetworkAccessEntries(ctx context.Context, db *sql.DB, query, userID string) ([]NetworkAccessSyncEntry, error) {
	rows, err := db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	var entries []NetworkAccessSyncEntry
	for rows.Next() {
		var e NetworkAccessSyncEntry
		var allowedProtocols pq.StringArray
		var allowedPorts pq.Int64Array
		var deniedPorts pq.Int64Array

		if err := rows.Scan(
			&e.NetworkCIDR, &e.NetworkName, &e.AccessType,
			&allowedProtocols, &allowedPorts, &deniedPorts,
		); err != nil {
			return nil, fmt.Errorf("failed to scan network access entry: %w", err)
		}

		e.AllowedProtocols = []string(allowedProtocols)
		for _, p := range allowedPorts {
			e.AllowedPorts = append(e.AllowedPorts, int(p))
		}
		for _, p := range deniedPorts {
			e.DeniedPorts = append(e.DeniedPorts, int(p))
		}

		entries = append(entries, e)
	}

	return entries, rows.Err()
}
