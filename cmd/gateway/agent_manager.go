package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// RegisterAgent adds a new agent connection
func (g *Gateway) RegisterAgent(agent *AgentConnection) {
	var isNewAgent bool

	func() {
		g.agentsMutex.Lock()
		defer g.agentsMutex.Unlock()

		// Check if agent is already registered
		oldAgent, alreadyRegistered := g.agents[agent.ID]

		// If there's an old connection, close it gracefully before replacing
		// CRITICAL: Only close if it's a DIFFERENT connection object to prevent closing the current one
		if alreadyRegistered && oldAgent != nil && oldAgent.Conn != nil && oldAgent.Conn != agent.Conn {
			logger.Debug("Closing old connection for agent %s before registering new one", agent.ID)
			if err := oldAgent.Conn.Close(); err != nil {
				logger.Warning("Failed to close old agent connection: %v", err)
			}
		}

		g.agents[agent.ID] = agent
		agent.registered.Store(true)
		isNewAgent = !alreadyRegistered

		// Invalidate the overlay-routing state cache for this agent on every
		// WS connect, whether truly new or re-auth. The agent's iptables /
		// ip rule / per-client-table state is unknown after a fresh WS
		// handshake — a prior setup_*_overlay_client_routing dispatch may
		// have been buffered server-side but never delivered (WS torn down
		// mid-flight), in which case the agent has nothing while the cache
		// thinks "applied". Without this clear, the next ipsec/peer/ovpn-
		// connected event for an existing client matches the cache, the
		// gateway short-circuits on "auto-routing skip (unchanged)", and
		// the agent never gets the setup it actually needs. Concretely:
		// dual-protocol-flap on 2026-05-09, MacBook IPSec was put on the
		// gateway's main table because routing was never re-installed.
		// Cleared count is logged so we can spot pathological churn.
		if cleared := globalOverlayAppliedState.InvalidateForAgent(agent.ID); cleared > 0 {
			logger.Info("Invalidated %d overlay-routing cache entries for agent %s on (re)connect", cleared, agent.ID)
		}

		// A TERMINAL binary-update state describes an attempt that is over, made by a
		// process that no longer exists — the agent has just (re)connected. Nothing in
		// production ever removed such an entry (delete() on binaryUpdateStates appears
		// only in tests), so /sites kept showing "rollback" for an agent that had long
		// since come back healthy, and — worse — a "rollback" entry counted as an update
		// in flight and locked that agent out of every future rollout until the gateway
		// was restarted. In-flight states are NOT cleared: an agent legitimately
		// reconnects in the middle of its own update, and the awaiting_health handshake
		// depends on that state surviving the reconnect.
		if cleared := clearTerminalBinaryUpdateState(agent.ID); cleared != "" {
			logger.Info("Cleared terminal binary-update state %q for agent %s on (re)connect", cleared, agent.ID)
		}

		// Only log connection event if this is a new agent (not a re-auth)
		if isNewAgent {
			// Enhanced event logging for agent registration
			logger.LogAgentConnected(agent.ID, agent.Location, "unknown")
			logger.Debug("Agent registered - ID=%s, Total agents=%d", agent.ID, len(g.agents))

			// Log system activity event for agent connection
			g.LogAgentConnected(agent.ID, agent.Location)

			// Update SystemMetricsChecker with new agent count
			if g.systemMetricsChecker != nil {
				g.systemMetricsChecker.UpdateConnectedAgents(len(g.agents))
			}
		} else {
			// Agent re-authenticating or updating connection
			logger.Debug("Agent re-registered (already connected) - ID=%s", agent.ID)
		}
	}()

	// Broadcast and send configs AFTER mutex is unlocked to avoid deadlock

	// System-agent detection runs on EVERY (re)connect, deliberately NOT gated on
	// isNewAgent. Registration above REPLACES the map entry with the freshly built
	// AgentConnection, whose IsSystemAgent and DeploymentMode are zero. Gating this
	// on isNewAgent therefore meant every reconnect silently downgraded the
	// co-located agent back to "Remote" -- the classification was set once, then
	// wiped by the next WS reconnect with nothing to restore it. The bug looked like
	// it kept coming back after each fix; in truth the detection simply never ran
	// again. OnAgentConnected is safe to repeat: it returns early for remote agents,
	// its virtual-agent merge is a no-op once that agent is gone, and re-asserting
	// the flags on an already-marked agent changes nothing.
	if g.systemAgentManager != nil {
		g.systemAgentManager.OnAgentConnected(agent)
	}

	if isNewAgent {
		// Broadcast server count update to frontend clients
		g.broadcastServerCount()
	}

	// Settle whatever routing and access rules this agent still owes its clients.
	//
	// The cache invalidation above already anticipates the failure this repairs --
	// a dispatch torn down mid-flight leaves the agent without rules the gateway
	// believes are installed -- but clearing a cache only stops the gateway from
	// skipping the next attempt; it does not re-send what was already lost. The
	// intents recorded before each dispatch do, and a reconnect is both the first
	// moment they can be delivered and a natural rate limit.
	//
	// Runs on every (re)connect, not only for new agents: a re-auth is exactly the
	// case where a command was dropped by the connection that just went away.
	g.ReconcileRoutingIntentsForAgent(agent.ID)

	// ALWAYS distribute encryption key on every connection/reconnection
	// The WireGuard monitor depends on receiving this key to start monitoring
	go func() {
		time.Sleep(200 * time.Millisecond)
		g.distributeEncryptionKeyToAgent(agent)

		// Also send config baselines for drift detection
		time.Sleep(100 * time.Millisecond)
		g.sendConfigBaselinesToAgent(agent)

		// Populate the agent's interface registry on (re)connect (metadata only,
		// no config applied) so name-agnostic consumers have data after a restart.
		time.Sleep(100 * time.Millisecond)
		g.sendInterfaceInventoryToAgent(agent)

		// Push the CrowdSec whitelist (own public IPs + trusted peers) on every
		// (re)connect so an agent that was offline when its entries were reconciled
		// still converges -- the reconciler only syncs on INSERT to a connected
		// agent. Debounced; no-op when the agent has no entries.
		time.Sleep(100 * time.Millisecond)
		g.syncWhitelistOnConnect(agent.ID)
	}()

	// Pre-warm agent backup cache after startup flood settles
	// The agent processes messages sequentially, so we delay the backup list
	// request to avoid it getting stuck behind heavy overlay routing commands.
	go func() {
		time.Sleep(90 * time.Second)
		if agent.Conn == nil {
			return
		}
		handler := NewAgentBackupHandler(g)
		handler.requestAgentBackupList(agent)
		logger.Info("[AgentBackup] Pre-warm: requested backup list from agent %s", agent.ID)
	}()
}

// distributeEncryptionKeyToAgent sends the agent-specific encryption key via WebSocket
func (g *Gateway) distributeEncryptionKeyToAgent(agent *AgentConnection) {
	// Get or generate encryption key for this agent
	encryptionKey, err := g.agentKeyManager.GetOrGenerateAgentKey(agent.ID)
	if err != nil {
		logger.Error("Failed to get encryption key for agent %s: %v", agent.ID, err)
		return
	}

	// Create encryption key distribution message
	keyMessage := GatewayMessage{
		Type:      "encryption_key",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"encryption_key": encryptionKey,
			"distributed_at": time.Now().Unix(),
		},
	}

	// Send key to agent via WebSocket
	err = agent.SendMessage(keyMessage)
	if err != nil {
		logger.Error("Failed to send encryption key to agent %s: %v", agent.ID, err)
		return
	}

	logger.Info("Distributed encryption key to agent %s", agent.ID)
}

// sendInterfaceInventoryToAgent sends the agent's WireGuard interface inventory
// (name/role/protocol/mtu) on every (re)connect so the agent's InterfaceRegistry
// is fully populated even after a restart. WG configs are otherwise only pushed
// on change, so without this the registry would be empty (and name-agnostic
// consumers blind) until the next interface edit. This is metadata only -- no
// config is applied, so no interface is touched/flapped.
// See docs/agent_interface_resolver_plan.md.
func (g *Gateway) sendInterfaceInventoryToAgent(agent *AgentConnection) {
	if agent == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	rows, err := db.Query(`SELECT interface_name, COALESCE(interface_role, ''), COALESCE(mtu, 0), COALESCE(obfuscation_enabled, false)
		FROM wireguard_interfaces WHERE agent_id = $1`, agent.ID)
	if err != nil {
		logger.Warning("[InterfaceInventory] query failed for agent %s: %v", agent.ID, err)
		return
	}
	defer func() { _ = rows.Close() }()

	interfaces := make([]map[string]interface{}, 0)
	for rows.Next() {
		var name, role string
		var mtu int
		var obfuscated bool
		if err := rows.Scan(&name, &role, &mtu, &obfuscated); err != nil {
			continue
		}
		protocol := "wireguard"
		if obfuscated {
			protocol = "amneziawg"
		}
		interfaces = append(interfaces, map[string]interface{}{
			"interface_name": name,
			"interface_role": role,
			"protocol":       protocol,
			"mtu":            mtu,
		})
	}
	if err := rows.Err(); err != nil {
		logger.Warning("[InterfaceInventory] query failed for agent %s: %v", agent.ID, err)
		return
	}
	if len(interfaces) == 0 {
		return
	}
	if err := agent.SendMessage(GatewayMessage{
		Type:      "interface_inventory",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"interfaces": interfaces},
	}); err != nil {
		logger.Warning("[InterfaceInventory] send failed for agent %s: %v", agent.ID, err)
		return
	}
	logger.Info("[InterfaceInventory] sent %d WireGuard interfaces to agent %s", len(interfaces), agent.ID)
}

// sendConfigBaselinesToAgent sends all applied config baselines to agent for drift detection
func (g *Gateway) sendConfigBaselinesToAgent(agent *AgentConnection) {
	db := g.dbManager.GetDB()

	// Load all config modules with applied_state for this agent
	rows, err := repository.NewAgentConfigEndpointsSQL(db).ListConfigModulesWithAppliedStateRows(context.Background(), agent.ID)
	if err != nil {
		logger.Error("Failed to load config baselines for agent %s: %v", agent.ID, err)
		return
	}
	defer func() {
		_ = rows.Close()
	}()

	baselinesSent := 0
	for rows.Next() {
		var moduleName string
		var appliedStateJSON []byte

		if err := rows.Scan(&moduleName, &appliedStateJSON); err != nil {
			logger.Error("Failed to scan baseline for agent %s: %v", agent.ID, err)
			continue
		}

		// Parse applied_state JSON
		var appliedState map[string]interface{}
		if err := json.Unmarshal(appliedStateJSON, &appliedState); err != nil {
			logger.Error("Failed to parse baseline JSON for agent %s module %s: %v", agent.ID, moduleName, err)
			continue
		}

		// Send config_applied message to restore baseline in agent memory
		baselineMessage := GatewayMessage{
			Type:      "config_applied",
			AgentID:   agent.ID,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"module_name":    moduleName,
				"applied_config": appliedState,
				"status":         "success",
				"message":        "Baseline restored from database after agent reconnect",
			},
		}

		if err := agent.SendMessage(baselineMessage); err != nil {
			logger.Error("Failed to send baseline for module %s to agent %s: %v", moduleName, agent.ID, err)
			continue
		}

		baselinesSent++
		logger.Info("Sent config baseline for module '%s' to agent %s", moduleName, agent.ID)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to load config baselines for agent %s: %v", agent.ID, err)
		return
	}

	if baselinesSent > 0 {
		logger.Info("Sent %d config baseline(s) to agent %s for drift detection", baselinesSent, agent.ID)
	} else {
		logger.Info("No config baselines found for agent %s (first-time agent or no configs applied yet)", agent.ID)
	}
}

// UnregisterAgentConn removes an agent's entry ONLY IF the given connection is still
// the registered one. A connection tearing itself down must use this.
//
// THE BUG THIS EXISTS FOR. RegisterAgent replaces the map entry on a reconnect and
// closes the old connection to free it. The old connection's read loop then fails
// with "use of closed network connection" and runs its teardown -- which used to call
// UnregisterAgent(agent.ID) and delete the entry belonging to its SUCCESSOR. The
// whole sequence on 2026-09-17, inside one second:
//
//	15:34:22 Closing old connection for agent agent-privycs-us before registering new one
//	15:34:22 WebSocket normal close ... use of closed network connection
//	15:34:22 Agent re-registered (already connected) - ID=agent-privycs-us
//	15:34:22 EVENT [AGENT_DISCONNECTED] reason=unregistered
//	15:34:22 Agent unregistered - ID=agent-privycs-us, Total agents=4
//
// The new connection survived and kept READING -- metrics and logs arrived normally
// for the next three and a half hours, so last_seen stayed fresh and every dashboard
// showed the agent online. But it was absent from the map that SendCommandAndWait
// consults, so nothing could be sent to it: every Suricata auto-ban aimed at that
// agent failed instantly with "agent not connected", 82 of them, and the operator's
// only hint was a bans view filling with failures.
//
// Inbound working while outbound is dead is the worst shape of this failure, because
// every liveness signal the system has keeps saying "fine".
//
// The guard this replaces was a time heuristic -- "skip the unregister if the agent
// was active in the last 30 seconds" -- which fails in BOTH directions. It cannot
// save a successor when the dying connection's own LastHeartbeat is stale, which is
// exactly when a connection dies; and it leaves a genuinely dead connection
// registered when its heartbeat happens to be recent, so commands vanish into a
// closed socket. Identity answers the question the heuristic was approximating.
func (g *Gateway) UnregisterAgentConn(agent *AgentConnection) {
	if agent == nil {
		return
	}

	g.agentsMutex.RLock()
	current, exists := g.agents[agent.ID]
	g.agentsMutex.RUnlock()

	if !exists {
		return // already gone
	}
	if current != agent {
		// A newer connection owns this agent. Leaving it alone is the entire
		// point: this teardown belongs to the connection that was replaced.
		logger.Debug("Agent %s already re-registered on a newer connection; not unregistering", agent.ID)
		return
	}

	g.UnregisterAgent(agent.ID)
}

// UnregisterAgent removes an agent by ID, whatever connection currently holds it.
//
// PREFER UnregisterAgentConn. This form cannot tell a dying connection from the one
// that replaced it, and calling it from a connection's own teardown is what produced
// the 2026-09-17 outage described there. It remains for callers that genuinely mean
// "remove this agent, whoever is holding it" -- an administrative eviction -- and for
// the no-op-on-missing contract its test pins.
func (g *Gateway) UnregisterAgent(agentID string) {
	// All agentsMutex-guarded work is scoped into this closure so the lock is
	// released BEFORE broadcastServerCount() (which RLocks the same non-reentrant
	// mutex). Calling it under the write lock is a self-deadlock -- the same rule
	// RegisterAgent follows ("Broadcast ... AFTER mutex is unlocked to avoid
	// deadlock"). unregistered is true only when the agent existed and was removed.
	unregistered := func() bool {
		g.agentsMutex.Lock()
		defer g.agentsMutex.Unlock()

		agent, exists := g.agents[agentID]
		if !exists {
			return false
		}

		// Calculate connection duration
		connectedDuration := time.Since(agent.ConnectedAt)

		// Enhanced event logging for agent disconnection
		logger.LogAgentDisconnected(agent.ID, "unregistered", connectedDuration)
		logger.Debug("Agent unregistered - ID=%s, Total agents=%d", agentID, len(g.agents)-1)

		// Log system activity event for agent disconnection
		g.LogAgentDisconnected(agent.ID, agent.Location, "connection closed")

		// Mark this agent's real WireGuard interfaces as 'unknown' (stale) so an
		// offline agent stops showing 'active'. We do NOT delete and do NOT hard
		// down-flip to 'inactive' — an interface may still be up on the host; we
		// simply no longer have live confirmation. When the agent reconnects, its
		// first live snapshot reconciles the true state.
		g.markAgentInterfacesStale(agentID)

		// Flip this agent's WireGuard/AmneziaWG peers to disconnected. Peer
		// is_connected is otherwise only ever written by the agent's live reports,
		// so a dead agent would freeze every one of its peers on their last value
		// -- the interfaces count would keep counting the dead as connected until
		// the agent returns. Same stance as the interface stale-marker: no delete,
		// reconciled by the agent's first live snapshot on reconnect.
		g.markAgentPeersDisconnected(agentID)

		// Flush any remaining metrics
		metrics := agent.GetAndClearMetrics()
		g.flushMetrics(agentID, metrics)
		delete(g.agents, agentID)

		// Update SystemMetricsChecker with new agent count
		if g.systemMetricsChecker != nil {
			g.systemMetricsChecker.UpdateConnectedAgents(len(g.agents))
		}
		return true
	}()

	// Broadcast server count update to frontend clients -- OUTSIDE the lock.
	if unregistered {
		g.broadcastServerCount()
	}
}

// markAgentInterfacesStale flips the reporting agent's real WireGuard
// interfaces from 'active'/'pending' to 'unknown' when the agent disconnects.
// Virtual provider/overlay grouping rows are DB containers, not host
// interfaces, so they are left untouched. Nothing is deleted and nothing is
// hard-flipped to 'inactive' — 'unknown' means "no live confirmation", which
// the agent's next live snapshot reconciles on reconnect.
func (g *Gateway) markAgentInterfacesStale(agentID string) {
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	ctx := context.Background()

	const staleFilter = `
		agent_id = $1
		AND COALESCE(interface_role, '') NOT IN ('overlay_providers', 'overlay')
		AND COALESCE(status, '') IN ('active', 'pending')`

	rows, err := db.QueryContext(ctx, `SELECT interface_name FROM wireguard_interfaces WHERE`+staleFilter, agentID)
	if err != nil {
		logger.Error("gateway: failed to query interfaces for stale-marking on agent %s disconnect: %v", agentID, err)
		return
	}
	var names []string
	for rows.Next() {
		var name string
		if scanErr := rows.Scan(&name); scanErr == nil {
			names = append(names, name)
		}
	}
	if err := rows.Err(); err != nil {
		logger.Error("gateway: failed to query interfaces for stale-marking on agent %s disconnect: %v", agentID, err)
		return
	}
	_ = rows.Close()

	if len(names) == 0 {
		return
	}

	if _, err := db.ExecContext(ctx,
		`UPDATE wireguard_interfaces SET status = 'unknown', updated_at = NOW() WHERE`+staleFilter, agentID); err != nil {
		logger.Error("gateway: failed to mark interfaces stale for agent %s: %v", agentID, err)
		return
	}

	for _, name := range names {
		g.broadcastInterfaceStatusChange(name, agentID, "unknown", "unknown")
	}
	logger.Info("gateway: marked %d interface(s) 'unknown' (stale) for disconnected agent %s", len(names), agentID)
}

// markAgentPeersDisconnected flips the reporting agent's WireGuard/AmneziaWG
// peers to is_connected=false when the agent disconnects. This is the server-side
// stale reaper: without it a dead agent leaves is_connected frozen on its last
// live value, because the column is otherwise written ONLY by the agent's own
// live reports (agent_metrics / peer_traffic). Virtual provider/overlay grouping
// interfaces are DB containers, not host interfaces, and their peers are excluded
// with the same filter markAgentInterfacesStale uses. Nothing is deleted; the
// agent's first live snapshot on reconnect reconciles the true state.
// It returns true if it flipped at least one peer, so the caller can broadcast a
// count update AFTER releasing agentsMutex. It must NOT broadcast itself: its
// caller (UnregisterAgent) holds agentsMutex, and broadcastServerCount RLocks the
// same non-reentrant mutex -> self-deadlock.
func (g *Gateway) markAgentPeersDisconnected(agentID string) bool {
	if g.dbManager == nil {
		return false
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return false
	}
	ctx := context.Background()

	// Only currently-connected, non-virtual-interface peers of THIS agent. The
	// interface_id -> wireguard_interfaces.agent_id join scopes it to the agent
	// (peers carry no agent_id of their own).
	res, err := db.ExecContext(ctx, `
		UPDATE wireguard_peers SET is_connected = false, updated_at = NOW()
		WHERE is_connected = true
		AND interface_id IN (
			SELECT id FROM wireguard_interfaces
			WHERE agent_id = $1
			AND COALESCE(interface_role, '') NOT IN ('overlay_providers', 'overlay')
		)`, agentID)
	if err != nil {
		logger.Error("gateway: failed to mark peers disconnected for agent %s: %v", agentID, err)
		return false
	}
	if n, _ := res.RowsAffected(); n > 0 {
		logger.Info("gateway: marked %d peer(s) disconnected for offline agent %s", n, agentID)
		return true
	}
	return false
}

// SendCommandToAgent sends a command to a specific agent
func (g *Gateway) SendCommandToAgent(agentID string, command map[string]interface{}) error {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		return ErrAgentNotFound
	}

	msg := GatewayMessage{
		Type:      MessageTypeCommand,
		Timestamp: time.Now(),
		Data:      command,
		RequestID: fmt.Sprintf("cmd-%d", time.Now().UnixNano()),
	}

	return agent.SendCommand(msg)
}

// GetConnectedAgents returns list of connected agents
func (g *Gateway) GetConnectedAgents() []map[string]interface{} {
	g.agentsMutex.RLock()
	agentIDs := make([]string, 0, len(g.agents))
	agentMap := make(map[string]*AgentConnection)
	for id, agent := range g.agents {
		// Exclude the virtual standalone pseudo-agent (privycs-system, no WebSocket
		// connection). It is not a selectable agent, so it must never surface in
		// /api/agents -- which feeds every agent picker (s2s quick-link, external
		// link, VPN interface create, routing, ...). A real hybrid gateway-host
		// agent (Conn != nil) is kept. This is the single source of truth so new
		// pickers cannot regress by forgetting a client-side is_system_agent filter.
		if agent.IsSystemAgent && agent.Conn == nil {
			continue
		}
		agentIDs = append(agentIDs, id)
		agentMap[id] = agent
	}
	g.agentsMutex.RUnlock()

	// GetConnectedAgents called. This method doubles as the no-database
	// fallback for getConfiguredAgentsFromDB, so it must tolerate a nil
	// dbManager / nil *sql.DB: when there is no DB it returns the in-memory
	// connected agents without the per-agent DNS/capability enrichment rather
	// than dereferencing a nil receiver (previously a SIGSEGV).
	var db *sql.DB
	if g.dbManager != nil {
		db = g.dbManager.GetDB()
	}

	agents := make([]map[string]interface{}, 0, len(agentIDs))
	for _, agentID := range agentIDs {
		agent := agentMap[agentID]

		// Load DNS servers + AmneziaWG capability from agent_configurations table.
		// awg_capable feeds the frontend's interface-create wizard which
		// disables the "DPI Bypass Mode (AmneziaWG)" toggle for agents whose
		// host has no AmneziaWG kernel module loaded.
		var dnsIPv4Primary, dnsIPv4Secondary, dnsIPv6Primary, dnsIPv6Secondary sql.NullString
		var awgCapable, isContainer, dnsRoutingCapable, coreDNSInstalled sql.NullBool
		var coreDNSVersion string
		var err error
		if db != nil {
			err = repository.NewAgentSQL(db).GetAgentDNSAndCapabilityRow(context.Background(), agentID).Scan(&dnsIPv4Primary, &dnsIPv4Secondary, &dnsIPv6Primary, &dnsIPv6Secondary, &awgCapable, &isContainer, &dnsRoutingCapable, &coreDNSInstalled, &coreDNSVersion)
		}

		// Build DNS servers string (comma-separated)
		dnsServers := ""
		if err == nil {
			if dnsIPv4Primary.Valid && dnsIPv4Primary.String != "" {
				dnsServers = dnsIPv4Primary.String
				if dnsIPv4Secondary.Valid && dnsIPv4Secondary.String != "" {
					dnsServers += ", " + dnsIPv4Secondary.String
				}
			}
		}

		// awg_capable defaults to false if the row is missing or column is NULL
		awgCapableVal := false
		if err == nil && awgCapable.Valid {
			awgCapableVal = awgCapable.Bool
		}

		// is_container defaults to false (host/VM) if missing/NULL — the
		// frontend uses it to disable the kernel-module install option on
		// containers (LXC/docker share the host kernel).
		isContainerVal := false
		if err == nil && isContainer.Valid {
			isContainerVal = isContainer.Bool
		}

		// dns_routing_capable / coredns_installed default false when the row is
		// missing or the column is NULL. The frontend uses dns_routing_capable
		// to filter valid copy-to-agent / deploy-stack targets.
		dnsRoutingCapableVal := false
		if err == nil && dnsRoutingCapable.Valid {
			dnsRoutingCapableVal = dnsRoutingCapable.Bool
		}
		coreDNSInstalledVal := false
		if err == nil && coreDNSInstalled.Valid {
			coreDNSInstalledVal = coreDNSInstalled.Bool
		}

		// Determine connection status
		status := "disconnected"
		if agent.Authenticated {
			status = "connected"
		}

		agents = append(agents, map[string]interface{}{
			"id":                  agent.ID,
			"location":            agent.Location,
			"connected_at":        agent.ConnectedAt,
			"last_heartbeat":      agent.LastHeartbeat,
			"authenticated":       agent.Authenticated,
			"remote_addr":         agent.RemoteAddr,
			"is_system_agent":     agent.IsSystemAgent,
			"deployment_mode":     agent.DeploymentMode,
			"hostname":            agent.Hostname,
			"version":             agent.Version,
			"build_number":        agent.BuildNumber,
			"status":              status,
			"dns_servers":         dnsServers,
			"awg_capable":         awgCapableVal,
			"is_container":        isContainerVal,
			"dns_routing_capable": dnsRoutingCapableVal,
			"coredns_installed":   coreDNSInstalledVal,
			"coredns_version":     coreDNSVersion,
		})
	}
	// Returning connected agents
	return agents
}

// isProductionAgent determines if an agent is a production agent (not a test agent)
func (g *Gateway) isProductionAgent(agent map[string]interface{}) bool {
	// Only guard against malformed rows. Every active agent in
	// agent_configurations is a real site.
	//
	// A name-based test-agent blacklist used to live here (strings.Contains on
	// "test-", "location-", "lifecycle-", ...). It filtered by SUBSTRING and so
	// wrongly excluded legitimate hosts whose name merely contained one of those
	// fragments -- e.g. a box named "privycs-test-rhel" (agent id
	// "agent-privycs-test-rhel-local" contains "test-") vanished from /sites,
	// while "privycs-test" did not. Automated tests no longer write synthetic
	// agents into a shared database (they use sqlmock / isolated testcontainers),
	// so the heuristic had no production purpose and only produced false
	// negatives on real hostnames. Removed.
	if _, ok := agent["id"].(string); !ok {
		return false
	}
	if _, ok := agent["location"].(string); !ok {
		return false
	}
	return true
}
