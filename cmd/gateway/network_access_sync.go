package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/netip"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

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

// networkAccessSyncLocks holds one mutex per agent. Every grant change
// starts a sync for all agents in a goroutine, so a grant followed by a quick
// revoke ran two syncs at once: both rewrote the agent's rule cache, and the
// rules resolved first could be sent last. Under the lock each sync resolves,
// caches and sends before the next one starts.
var networkAccessSyncLocks sync.Map // agentID -> *sync.Mutex

func networkAccessSyncLock(agentID string) *sync.Mutex {
	m, _ := networkAccessSyncLocks.LoadOrStore(agentID, &sync.Mutex{})
	return m.(*sync.Mutex)
}

// syncNetworkAccessToAgent resolves and pushes network access rules to an agent
func (g *Gateway) syncNetworkAccessToAgent(agentID string) {
	lock := networkAccessSyncLock(agentID)
	lock.Lock()
	defer lock.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	rules, err := g.resolveAccessRulesForAgent(ctx, agentID)
	if err != nil {
		logger.Error("Failed to resolve network access rules for agent %s: %v", agentID, err)
		return
	}

	// Find connected agent
	g.agentsMutex.RLock()
	agent, connected := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !connected {
		logger.Warning("Agent %s not connected, network access sync deferred", agentID)
		return
	}

	// Cache the resolved rules as PENDING (is_applied=false) BEFORE dispatch. The rows
	// must exist when the agent's network_access_ack arrives to promote them, and
	// writing them here -- not in a detached goroutine -- removes the race where a late
	// ack could promote rows that a slower caching goroutine then overwrote back to
	// pending. They are marked applied only once the agent confirms (see the
	// network_access_ack case in websocket_message_router.go).
	g.cacheAccessRulesForAgent(agentID, rules)

	msg := GatewayMessage{
		Type:      "network_access_sync",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"rules": rules,
			// Client networks of this agent. The agent drops traffic from them
			// that no per-client rule matched, so a client the rules above do
			// not know (no owner row, an address the database does not have)
			// is denied instead of falling through to the FORWARD policy.
			"client_subnets": g.clientSubnetsForAgent(ctx, agentID),
			// The agent handles each message in its own goroutine, so two
			// syncs can be applied out of order; it skips one older than the
			// last it applied. Taken under the per-agent lock, so it grows.
			"sequence": time.Now().UnixNano(),
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		// The rules never left the gateway. They are already cached as pending, so the
		// UI correctly shows them as not-applied; nothing to unwind.
		logger.Error("Failed to send network access sync to agent %s: %v", agentID, err)
		return
	}

	logger.Info("Dispatched network access sync to agent %s (%d client rules, awaiting ack)", agentID, len(rules))
}

// cacheAccessRulesForAgent persists the resolved rules in firewall_rules_cache
// for auditing and the Firewall Rules UI tab. Rules are written as PENDING
// (is_applied=false, applied_at=NULL): they are the desired state, not a
// confirmed one, until the agent acknowledges applying them.
func (g *Gateway) cacheAccessRulesForAgent(agentID string, rules []NetworkAccessSyncRule) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows := []repository.FirewallRuleCacheRow{}
	for _, rule := range rules {
		for _, network := range rule.AllowedNetworks {
			if !isIPOrCIDR(rule.SourceIP) || !isIPOrCIDR(network.NetworkCIDR) {
				logger.Warning("Firewall rule for user %s not cached: %q -> %q is not a network", rule.UserID, rule.SourceIP, network.NetworkCIDR)
				continue
			}
			action := "ACCEPT"
			if network.AccessType == "deny" {
				action = "DROP"
			}
			rows = append(rows, repository.FirewallRuleCacheRow{
				UserID: rule.UserID,
				Content: fmt.Sprintf("iptables -A PRIVYCS-ACCESS -s %s -d %s -j %s",
					rule.SourceIP, network.NetworkCIDR, action),
				SourceIP:        rule.SourceIP,
				DestinationCIDR: network.NetworkCIDR,
				Action:          action,
				PeerName:        rule.PeerName,
				VPNProtocol:     rule.Protocol,
			})
		}
	}
	if err := repository.NewNetworkAccessSyncSQL(g.dbManager.GetDB()).ReplaceAgentFirewallRulesCache(ctx, agentID, rows); err != nil {
		logger.Warning("Failed to cache the firewall rules of agent %s: %v", agentID, err)
		return
	}

	logger.Info("Cached %d firewall rules for agent %s as pending (awaiting agent ack)", len(rules), agentID)
}

// isIPOrCIDR reports whether PostgreSQL takes the value as a cidr.
func isIPOrCIDR(value string) bool {
	if prefix, err := netip.ParsePrefix(value); err == nil {
		return prefix == prefix.Masked()
	}
	addr, err := netip.ParseAddr(value)
	return err == nil && addr.Zone() == ""
}

// syncNetworkAccessToAllAgents pushes access rules to all connected agents
// resyncUserAccess pushes access again after users were activated,
// deactivated or deleted: the agents' per-client firewall rules and the nginx
// web-access rules both follow users.is_active, and so do their devices
// (PeerExpiryWorker).
func (g *Gateway) resyncUserAccess() {
	g.requestAccessSweep()
	go g.syncNetworkAccessToAllAgents()
	go g.refreshWebPKINginx()
}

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

	logger.Info("Network access sync triggered for %d agents", len(agentIDs))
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
			logger.Warning("Failed to resolve access for user %s: %v", cm.UserID, err)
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
		logger.Warning("Failed to get unassigned peers for agent %s: %v", agentID, err)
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
			logger.Info("Including %d unassigned client peers for agent %s (default-deny)", len(unassigned), agentID)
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
	rows, err := repository.NewNetworkAccessSyncSQL(db).ListVPNClientUserMappingsRows(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query VPN client mappings: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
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
	rows, err := repository.NewNetworkAccessSyncSQL(db).ListUnassignedClientPeersRows(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query unassigned peers: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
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
	repo := repository.NewNetworkAccessSyncSQL(db)

	// Get user email for logging/display, and whether the account is active.
	// A deactivated or deleted user keeps no access: their devices get only
	// the per-client DROP, like an unassigned peer. Without this, grants to
	// "all users" and the user's own grants kept working after deactivation.
	var userName string
	var active bool
	err := repo.GetUserEmailRow(ctx, userID).Scan(&userName, &active)
	if err == sql.ErrNoRows {
		return []NetworkAccessSyncEntry{}, "", nil
	}
	if err != nil {
		return nil, "", fmt.Errorf("failed to get user email: %w", err)
	}
	if !active {
		return []NetworkAccessSyncEntry{}, userName, nil
	}

	// Query direct user-to-network access grants
	entries, err := scanNetworkAccessEntries(repo.ListDirectNetworkAccessRows(ctx, userID))
	if err != nil {
		return nil, userName, fmt.Errorf("failed to query direct access: %w", err)
	}

	// Query group-based network access grants (simple group_network_access table)
	groupEntries, err := scanNetworkAccessEntries(repo.ListGroupNetworkAccessRows(ctx, userID))
	if err != nil {
		return nil, userName, fmt.Errorf("failed to query group access: %w", err)
	}

	// Query access_control_matrix grants (supports User Group -> Network Group mappings)
	// This covers all 4 matrix variants:
	//   1. Direct user + direct network
	//   2. Direct user + network group -> network group members
	//   3. User group (via membership) + direct network
	//   4. User group (via membership) + network group -> network group members
	matrixEntries, err := scanNetworkAccessEntries(repo.ListMatrixNetworkAccessRows(ctx, userID))
	if err != nil {
		return nil, userName, fmt.Errorf("failed to query matrix access: %w", err)
	}

	return mergeNetworkAccessEntries(entries, groupEntries, matrixEntries), userName, nil
}

// mergeNetworkAccessEntries keeps one entry per network CIDR. A deny from any
// source wins: before, the first entry won (direct, then group, then matrix,
// and the matrix rows came in no fixed order), so a group's allow could hide
// a user's deny and the network stayed open. Among allows the first source
// wins (direct grants take priority).
func mergeNetworkAccessEntries(sources ...[]NetworkAccessSyncEntry) []NetworkAccessSyncEntry {
	merged := []NetworkAccessSyncEntry{}
	index := make(map[string]int)
	for _, source := range sources {
		for _, e := range source {
			i, seen := index[e.NetworkCIDR]
			if !seen {
				index[e.NetworkCIDR] = len(merged)
				merged = append(merged, e)
				continue
			}
			if e.AccessType == "deny" && merged[i].AccessType != "deny" {
				merged[i] = e
			}
		}
	}
	return merged
}

// scanNetworkAccessEntries scans the rows of a network-access-grant query
// into NetworkAccessSyncEntry. It accepts the (rows, err) tuple straight from
// a repository reader so the three grant queries (direct/group/matrix) share
// one scan path.
func scanNetworkAccessEntries(rows *sql.Rows, err error) ([]NetworkAccessSyncEntry, error) {
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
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
