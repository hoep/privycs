package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OVERLAY-CLIENT ROUTING CLEANUP WORKER (ADR-008)
// ============================================================================
//
// Periodically reconciles the agent's kernel-level overlay-client routing
// state against the gateway's DB-derived expected state. In Phase A of
// the ADR-008 rollout this worker operates in log-only mode: it prints
// WOULD-CLEANUP[<protocol>][<id>] markers for every orphan it finds but
// never sends a removal command. After an observation window confirms
// the marker stream contains only true orphans, a follow-up commit will
// flip the worker into enforcement mode.
//
// Design invariants (see ADR-008):
//   - Gateway owns DB, agent owns system integration. The agent-side
//     query `list_overlay_client_routing` returns only what the agent
//     observes in its own kernel; no DB content ever flows into the
//     agent's state.
//   - A client is only considered a cleanup candidate after a grace
//     period long enough to survive normal reconnect cycles. Default
//     10 minutes.
//   - A candidate is only cleaned up if the peer/client is missing from
//     the DB (deleted) OR has been disconnected for the entire grace
//     period (dormant). Legitimately-offline peers within the grace
//     period are left alone.
//   - IPSec is NOT touched by this worker. IPSec has its own grace-period
//     teardown in websocket_ipsec_client_connected_handler.go and has
//     not shown the same drift pattern as WireGuard and OpenVPN.
//   - Kill switch: PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED. If set to any
//     value that parses as "false", the worker exits its loop cleanly
//     on next tick and waits for the next gateway restart. Default is
//     enabled.

// overlayCleanupWorkerInterval is the period between reconciliation runs.
// 5 minutes is short enough that drift does not compound visibly, long
// enough that the worker never dominates the log noise or the agent
// WebSocket channel.
const overlayCleanupWorkerInterval = 5 * time.Minute

// overlayCleanupGracePeriod is the minimum time a peer/client must have
// been disconnected before its routing artefacts become cleanup
// candidates. 10 minutes chosen in the ADR to survive normal reconnect
// cycles including mobile-network handovers.
const overlayCleanupGracePeriod = 10 * time.Minute

// OverlayCleanupWorker scans connected agents for orphan overlay-client
// routing artefacts. Phase-A behaviour is log-only.
type OverlayCleanupWorker struct {
	gateway  *Gateway
	stopChan chan struct{}
	doneChan chan struct{}
	interval time.Duration
	grace    time.Duration
}

// NewOverlayCleanupWorker constructs a worker with the default cadence
// and grace period. Test code that wants different cadence can patch
// the fields directly before Start().
func NewOverlayCleanupWorker(gateway *Gateway) *OverlayCleanupWorker {
	return &OverlayCleanupWorker{
		gateway:  gateway,
		stopChan: make(chan struct{}),
		doneChan: make(chan struct{}),
		interval: overlayCleanupWorkerInterval,
		grace:    overlayCleanupGracePeriod,
	}
}

// Start runs the reconciliation loop until Stop is called.
func (w *OverlayCleanupWorker) Start() {
	if !overlayCleanupEnabled() {
		logger.Info("[OverlayCleanupWorker] Disabled via PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED — worker not started")
		close(w.doneChan)
		return
	}
	logger.Info("[OverlayCleanupWorker] Started (enforce mode, interval=%v, grace=%v)",
		w.interval, w.grace)

	// First scan after a short delay so startup-time reconnect waves
	// can settle before we observe state.
	firstTick := time.NewTimer(30 * time.Second)
	defer firstTick.Stop()

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-firstTick.C:
			w.runOnce()
		case <-ticker.C:
			w.runOnce()
		case <-w.stopChan:
			logger.Info("[OverlayCleanupWorker] Stopped")
			close(w.doneChan)
			return
		}
	}
}

// Stop gracefully shuts the worker down.
func (w *OverlayCleanupWorker) Stop() {
	close(w.stopChan)
	<-w.doneChan
}

// overlayCleanupEnabled reads the kill-switch env var.
// Accepts "false"/"0"/"no"/"off" (case-insensitive) as disable. Default
// is enabled (empty var, any other value).
func overlayCleanupEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED")))
	switch v {
	case "false", "0", "no", "off":
		return false
	}
	return true
}

// runOnce executes one reconciliation pass across all currently-connected
// agents. Any agent we cannot reach is skipped silently — it will be
// picked up by the next tick once its heartbeat recovers.
func (w *OverlayCleanupWorker) runOnce() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Snapshot the set of connected agents under the map lock. Matches
	// the pattern used by HandleConnectGetGateways since v0.8.1.139.
	w.gateway.agentsMutex.RLock()
	agentIDs := make([]string, 0, len(w.gateway.agents))
	for id := range w.gateway.agents {
		agentIDs = append(agentIDs, id)
	}
	w.gateway.agentsMutex.RUnlock()

	if len(agentIDs) == 0 {
		logger.Debug("[OverlayCleanupWorker] No agents connected — skipping run")
		return
	}

	for _, agentID := range agentIDs {
		w.reconcileAgent(ctx, agentID)
	}
}

// reconcileAgent issues list_overlay_client_routing to the agent, diffs
// the reply against DB-derived expected state, and logs WOULD-CLEANUP
// markers for every orphan found. No modifying command is sent.
func (w *OverlayCleanupWorker) reconcileAgent(ctx context.Context, agentID string) {
	// Actual-set: agent-side kernel inventory.
	actual, err := w.queryAgentInventory(ctx, agentID)
	if err != nil {
		logger.Debug("[OverlayCleanupWorker] agent=%s inventory unavailable: %v", agentID, err)
		return
	}

	// Expected-set: DB-derived view of which peers/clients legitimately
	// hold overlay-client routing right now.
	expected, err := w.loadExpectedState(ctx, agentID)
	if err != nil {
		logger.Error("[OverlayCleanupWorker] agent=%s failed to load expected state: %v", agentID, err)
		return
	}

	w.cleanupOrphans(ctx, agentID, actual, expected)

	// Independently of the table-name-based orphan pass above, prune
	// priority-500 bypass rules whose source IP is no longer a valid
	// client VIP on this agent (e.g. left behind by a cross-agent clone
	// before the v0.8.4.45 remap fix). Keyed by source IP, not table
	// name, so it is a separate reconcile step.
	w.pruneOrphanBypassRules(ctx, agentID)
}

// pruneOrphanBypassRules computes the authoritative set of valid client
// VIPs for this agent (every WireGuard peer and OpenVPN client address
// on the agent's interfaces -- existence-based, NOT liveness-filtered,
// so a merely-offline-but-valid client is never treated as an orphan)
// and asks the agent to drop any priority-500 bypass rule whose source
// is not in that set.
//
// Fail-safe: if ANY of the DB lookups errors the prune is skipped
// entirely (an incomplete valid set must never drive deletions), and
// an empty valid set is never sent (the agent also refuses it).
func (w *OverlayCleanupWorker) pruneOrphanBypassRules(ctx context.Context, agentID string) {
	db := w.gateway.dbManager.GetDB()
	valid := map[string]struct{}{}
	add := func(s string) {
		for _, part := range strings.Split(s, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if idx := strings.Index(part, "/"); idx != -1 {
				part = part[:idx]
			}
			if part != "" {
				valid[part] = struct{}{}
			}
		}
	}

	wgRows, err := db.QueryContext(ctx, `
		SELECT COALESCE(p.wg_interface_ip, ''), COALESCE(p.allowed_ips, '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
	`, agentID)
	if err != nil {
		logger.Warning("[OverlayCleanupWorker] agent=%s bypass-prune skipped (wg query: %v)", agentID, err)
		return
	}
	for wgRows.Next() {
		var wgIP, allowed string
		if err := wgRows.Scan(&wgIP, &allowed); err != nil {
			_ = wgRows.Close()
			logger.Warning("[OverlayCleanupWorker] agent=%s bypass-prune skipped (wg scan: %v)", agentID, err)
			return
		}
		add(wgIP)
		add(allowed)
	}
	_ = wgRows.Close()

	// OpenVPN client addresses. Over-include every address-bearing
	// column: over-inclusion only ever leaves an orphan in place
	// (inert); under-inclusion could drop a legitimate rule.
	// NOTE: assigned_ip/assigned_ip_ipv6/assigned_ipv6/virtual_address/
	// virtual_address_ipv6 are PostgreSQL `inet`; they must be rendered
	// with host() before COALESCE -- COALESCE(inet, '') fails with
	// "invalid input syntax for type inet", and host() also strips the
	// prefix (what add() wants). static_ip is character varying, so it
	// takes a plain COALESCE (host() rejects non-inet input).
	ovpnRows, err := db.QueryContext(ctx, `
		SELECT COALESCE(host(c.assigned_ip), ''), COALESCE(host(c.assigned_ip_ipv6), ''),
		       COALESCE(host(c.assigned_ipv6), ''), COALESCE(host(c.virtual_address), ''),
		       COALESCE(host(c.virtual_address_ipv6), ''), COALESCE(c.static_ip, '')
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.agent_id = $1
	`, agentID)
	if err != nil {
		logger.Warning("[OverlayCleanupWorker] agent=%s bypass-prune skipped (ovpn query: %v)", agentID, err)
		return
	}
	for ovpnRows.Next() {
		var a, b, c, d, e, f string
		if err := ovpnRows.Scan(&a, &b, &c, &d, &e, &f); err != nil {
			_ = ovpnRows.Close()
			logger.Warning("[OverlayCleanupWorker] agent=%s bypass-prune skipped (ovpn scan: %v)", agentID, err)
			return
		}
		add(a)
		add(b)
		add(c)
		add(d)
		add(e)
		add(f)
	}
	_ = ovpnRows.Close()

	// IPSec connection VIPs. Previously omitted from the valid set, which
	// meant every priority-500 bypass rule installed for an IPSec client
	// (via addBypassNetworkRule from the agent's
	// updateIPSecBypassNetworksCommand path) was treated as an orphan and
	// pruned within ~5 minutes. End-user symptom: bypass-LAN access on an
	// IPSec shielded client appears to work right after connect, then
	// stops working. virtual_ip / virtual_ip_ipv6 are `character varying`,
	// not `inet`, so plain COALESCE is fine (no host() needed).
	ipsRows, err := db.QueryContext(ctx, `
		SELECT COALESCE(c.virtual_ip, ''), COALESCE(c.virtual_ip_ipv6, '')
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE i.agent_id = $1
	`, agentID)
	if err != nil {
		logger.Warning("[OverlayCleanupWorker] agent=%s bypass-prune skipped (ipsec query: %v)", agentID, err)
		return
	}
	for ipsRows.Next() {
		var v4, v6 string
		if err := ipsRows.Scan(&v4, &v6); err != nil {
			_ = ipsRows.Close()
			logger.Warning("[OverlayCleanupWorker] agent=%s bypass-prune skipped (ipsec scan: %v)", agentID, err)
			return
		}
		add(v4)
		add(v6)
	}
	_ = ipsRows.Close()

	if len(valid) == 0 {
		// No clients at all on this agent -> nothing authoritative to
		// diff against. Never send an empty set.
		return
	}

	ips := make([]string, 0, len(valid))
	for ip := range valid {
		ips = append(ips, ip)
	}

	resp, err := w.gateway.SendCommandAndWait(agentID, "prune_orphan_bypass_rules",
		map[string]interface{}{"valid_ips": ips}, 30*time.Second)
	if err != nil {
		logger.Debug("[OverlayCleanupWorker] agent=%s prune_orphan_bypass_rules: %v", agentID, err)
		return
	}
	if resp != nil {
		if removed, ok := resp["removed"].(float64); ok && removed > 0 {
			logger.Warning("CLEANUP[bypass] agent=%s pruned %d orphan bypass source IP(s)", agentID, int(removed))
		}
	}
}

// queryAgentInventory sends the read-only list_overlay_client_routing
// command and returns the parsed inventory.
//
// The 30-second timeout is generous; the agent-side command typically
// returns in well under one second even on a large agent. A slow
// response is more likely a sign of a loaded agent or WebSocket
// backpressure than a genuine command failure.
func (w *OverlayCleanupWorker) queryAgentInventory(ctx context.Context, agentID string) (*agentOverlayInventory, error) {
	_ = ctx // timeout passed explicitly below; SendCommandAndWait runs its own
	raw, err := w.gateway.SendCommandAndWait(
		agentID,
		"list_overlay_client_routing",
		map[string]interface{}{},
		30*time.Second,
	)
	if err != nil {
		return nil, fmt.Errorf("SendCommandAndWait: %w", err)
	}

	// Re-marshal and decode so we have a typed struct for the diff.
	blob, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("marshal agent reply: %w", err)
	}

	var inv agentOverlayInventory
	if err := json.Unmarshal(blob, &inv); err != nil {
		return nil, fmt.Errorf("unmarshal agent reply: %w", err)
	}
	return &inv, nil
}

// agentOverlayInventory mirrors the payload returned by
// listOverlayClientRoutingCommand in the agent.
type agentOverlayInventory struct {
	CollectedAt string                   `json:"collected_at"`
	IPRules     []agentOverlayRuleEntry  `json:"ip_rules"`
	Tables      []agentOverlayTableEntry `json:"tables"`
	ExecMs      int64                    `json:"execution_time_ms"`
}

type agentOverlayRuleEntry struct {
	Family  string `json:"family"`
	Source  string `json:"source"`
	Fwmark  string `json:"fwmark"`
	Table   string `json:"table"`
	RawLine string `json:"raw_line"`
}

type agentOverlayTableEntry struct {
	Name    string `json:"name"`
	Family  string `json:"family"`
	Body    string `json:"body"`
	Default string `json:"default"`
}

// expectedOverlayState is the DB-derived set of legitimate routing
// artefacts for one agent at reconciliation time.
type expectedOverlayState struct {
	// wgLiveTableNames are overlay_client_<N> names that correspond to
	// live WireGuard peers on this agent that either are currently
	// connected or whose last handshake falls within the grace period.
	wgLiveTableNames map[string]struct{}

	// ovpnLiveTableNames are xproto_client_<N> names that correspond to
	// live OpenVPN clients on this agent that either are currently
	// connected or whose last connection falls within the grace period.
	ovpnLiveTableNames map[string]struct{}

	// ipsecTableNames are IPSec-owned tables (ipsecOverlayClientTableBase + N).
	// The worker must not touch these; IPSec has its own cleanup path.
	ipsecTableNames map[string]struct{}
}

// loadExpectedState queries the gateway DB for every peer/client
// currently entitled to an overlay-client routing table on this agent.
// Entitlement = row exists AND (is_connected OR last-handshake/connection
// within grace period).
func (w *OverlayCleanupWorker) loadExpectedState(ctx context.Context, agentID string) (*expectedOverlayState, error) {
	db := w.gateway.dbManager.GetDB()
	state := &expectedOverlayState{
		wgLiveTableNames:   map[string]struct{}{},
		ovpnLiveTableNames: map[string]struct{}{},
		ipsecTableNames:    map[string]struct{}{},
	}

	graceCutoff := time.Now().Add(-w.grace)

	// WireGuard peers whose interface is on this agent. Include both
	// currently-connected and within-grace peers so we never mark a
	// legitimately-dormant peer as orphan.
	wgRows, err := db.QueryContext(ctx, `
		SELECT p.id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND (p.is_connected = true
		       OR (p.last_handshake IS NOT NULL AND p.last_handshake > $2))
	`, agentID, graceCutoff)
	if err != nil {
		return nil, fmt.Errorf("query wireguard_peers: %w", err)
	}
	for wgRows.Next() {
		var peerID int
		if err := wgRows.Scan(&peerID); err != nil {
			continue
		}
		// Agent-side naming: overlay_client_<peer_id + 100>.
		tableName := fmt.Sprintf("overlay_client_%d", peerID+100)
		state.wgLiveTableNames[tableName] = struct{}{}
	}
	_ = wgRows.Close()
	if err := wgRows.Err(); err != nil {
		logger.Warning("[OverlayCleanupWorker] wireguard_peers row iteration error: %v", err)
	}

	// OpenVPN clients whose interface is on this agent. Liveness signal
	// mirrors the WireGuard one: currently connected OR disconnected
	// within the grace period. A row whose is_connected is true but
	// last_connection is NULL (fresh client, never had a disconnect
	// timestamp written) still counts as live on the strength of the
	// connected flag alone. This is the shared "disconnected peer with
	// grace period" semantics of ADR-008, not a deleted-only check.
	ovpnRows, err := db.QueryContext(ctx, `
		SELECT c.id
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.agent_id = $1
		  AND (c.is_connected = true
		       OR (c.last_connection IS NOT NULL AND c.last_connection > $2))
	`, agentID, graceCutoff)
	if err != nil {
		return nil, fmt.Errorf("query openvpn_clients: %w", err)
	}
	for ovpnRows.Next() {
		var clientID int
		if err := ovpnRows.Scan(&clientID); err != nil {
			continue
		}
		// Agent-side naming: xproto_client_<client_id + 5000>.
		tableName := fmt.Sprintf("xproto_client_%d", clientID+5000)
		state.ovpnLiveTableNames[tableName] = struct{}{}
	}
	_ = ovpnRows.Close()
	if err := ovpnRows.Err(); err != nil {
		logger.Warning("[OverlayCleanupWorker] openvpn_clients row iteration error: %v", err)
	}

	// IPSec: we enumerate the table names derived from
	// ipsec_connections so the worker knows to SKIP them. Agent-side
	// naming: xproto_client_<connection_id + 300> (ipsecOverlayClientTableBase
	// in the agent is 300). IPSec's own grace-period teardown handles
	// cleanup; we must not race it.
	ipsecRows, err := db.QueryContext(ctx, `
		SELECT ic.id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.agent_id = $1
	`, agentID)
	if err != nil {
		return nil, fmt.Errorf("query ipsec_connections: %w", err)
	}
	for ipsecRows.Next() {
		var connID int
		if err := ipsecRows.Scan(&connID); err != nil {
			continue
		}
		tableName := fmt.Sprintf("xproto_client_%d", connID+300)
		state.ipsecTableNames[tableName] = struct{}{}
	}
	_ = ipsecRows.Close()
	if err := ipsecRows.Err(); err != nil {
		logger.Warning("[OverlayCleanupWorker] ipsec_connections row iteration error: %v", err)
	}

	return state, nil
}

// cleanupOrphans diffs actual kernel state against the DB-derived
// expected set and sends remove_orphan_routing_artefacts to the agent
// for every artefact that is not accounted for.
//
// The operation is organised by table name: for each orphan table we
// also pass every ip rule that pointed at it (usually one source IP
// per family, sometimes none if the rule has already been removed by
// a partial-cleanup upstream). The agent's command is idempotent and
// flushes the table regardless of whether a rule is present.
//
// Rule-only orphans (a priority-1000 rule pointing at a table that no
// longer exists in the inventory) are reported in the same way, with
// the table name the rule refers to. The agent will find nothing to
// flush for the table but will still drop the dangling rule.
func (w *OverlayCleanupWorker) cleanupOrphans(ctx context.Context, agentID string, actual *agentOverlayInventory, expected *expectedOverlayState) {
	if actual == nil {
		return
	}

	// First pass: group orphan rules by the table they reference, so we
	// can pass the source IP to the agent along with the table flush.
	// A table may have both IPv4 and IPv6 rules; we track per-family
	// sources so the agent can delete each independently.
	type orphanBundle struct {
		tableName string
		protocol  string
		family    string
		source    string // may be empty if no rule found for this table+family
	}
	rulesByTable := map[string][]agentOverlayRuleEntry{}
	for _, r := range actual.IPRules {
		if r.Table == "" {
			continue
		}
		if _, isIPSec := expected.ipsecTableNames[r.Table]; isIPSec {
			continue
		}
		var expectedSet map[string]struct{}
		switch {
		case strings.HasPrefix(r.Table, "overlay_client_"):
			expectedSet = expected.wgLiveTableNames
		case strings.HasPrefix(r.Table, "xproto_client_"):
			expectedSet = expected.ovpnLiveTableNames
		default:
			continue
		}
		if _, live := expectedSet[r.Table]; live {
			continue
		}
		rulesByTable[r.Table] = append(rulesByTable[r.Table], r)
	}

	bundles := []orphanBundle{}

	// Tables that exist in the kernel but are not in the expected-set
	// contribute one bundle per table (optionally with the rule source
	// IP for each family, if such a rule was also reported).
	for _, t := range actual.Tables {
		if t.Name == "" {
			continue
		}
		if _, isIPSec := expected.ipsecTableNames[t.Name]; isIPSec {
			continue
		}
		var protocol string
		var expectedSet map[string]struct{}
		switch {
		case strings.HasPrefix(t.Name, "overlay_client_"):
			protocol = "wireguard"
			expectedSet = expected.wgLiveTableNames
		case strings.HasPrefix(t.Name, "xproto_client_"):
			protocol = "openvpn"
			expectedSet = expected.ovpnLiveTableNames
		default:
			continue
		}
		if _, live := expectedSet[t.Name]; live {
			continue
		}
		// Pair with any rule source for the same family. If no matching
		// rule was observed, send an empty source — the agent will just
		// flush the table without touching a rule.
		matches := rulesByTable[t.Name]
		if len(matches) == 0 {
			bundles = append(bundles, orphanBundle{tableName: t.Name, protocol: protocol, family: t.Family})
		} else {
			for _, r := range matches {
				bundles = append(bundles, orphanBundle{tableName: t.Name, protocol: protocol, family: r.Family, source: r.Source})
			}
		}
		// Mark these rules as handled so the second pass doesn't
		// duplicate them.
		delete(rulesByTable, t.Name)
	}

	// Second pass: rules that point at a table not present in the
	// kernel inventory at all. The table is already gone; we still ask
	// the agent to drop the dangling rule.
	for tableName, rs := range rulesByTable {
		var protocol string
		switch {
		case strings.HasPrefix(tableName, "overlay_client_"):
			protocol = "wireguard"
		case strings.HasPrefix(tableName, "xproto_client_"):
			protocol = "openvpn"
		default:
			continue
		}
		for _, r := range rs {
			bundles = append(bundles, orphanBundle{tableName: tableName, protocol: protocol, family: r.Family, source: r.Source})
		}
	}

	if len(bundles) == 0 {
		logger.Debug("[OverlayCleanupWorker] agent=%s reconciled clean: 0 orphans", agentID)
		return
	}

	cleaned := 0
	failed := 0
	for _, b := range bundles {
		logger.Warning("CLEANUP[%s] agent=%s table=%s source=%s family=%s — sending remove_orphan_routing_artefacts",
			b.protocol, agentID, b.tableName, b.source, b.family)

		args := map[string]interface{}{
			"table_name": b.tableName,
			"protocol":   b.protocol,
		}
		if b.source != "" {
			args["source_ip"] = b.source
		}

		_, err := w.gateway.SendCommandAndWait(agentID, "remove_orphan_routing_artefacts", args, 30*time.Second)
		if err != nil {
			failed++
			logger.Warning("[OverlayCleanupWorker] agent=%s cleanup of %s failed: %v", agentID, b.tableName, err)
			continue
		}
		cleaned++
	}

	logger.Info("[OverlayCleanupWorker] agent=%s cleanup done: %d cleaned, %d failed, %d total",
		agentID, cleaned, failed, len(bundles))
	_ = ctx
}
