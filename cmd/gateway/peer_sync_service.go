package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// PER-PEER DIGITAL-TWIN SYNCHRONIZER (Phase 2 — apply)
// ============================================================================
//
// Projects a BASE peer's definition onto an existing TARGET peer:
//   - network definitions copied verbatim (absolute),
//   - the VIP re-homed into the TARGET interface subnet preserving the
//     base host identity (NEVER verbatim — the clone-bug guardrail),
//   - bypass/excluded sets reconciled,
//   - then the TARGET interface conf is regenerated from the corrected
//     DB state and pushed (chosen mechanism B: full conf regen via the
//     proven DeployWireguardToAgent path -> agent wg/awg syncconf, no
//     peer drop).
//
// Reuses the per-peer clone/move building blocks (loadSourcePeer,
// loadTargetInterface, parseInterfacePrefixes, remapPeerIPs,
// collectUsedIPs, DeployWireguardToAgent, triggerBypassNetworkUpdate)
// and the Phase-1 evaluator (BuildPeerSyncPlan) for the
// short-circuit/report.

type PeerSyncRequest struct {
	BasePeerID   int `json:"base_peer_id"`
	TargetPeerID int `json:"target_peer_id"`
}

type PeerSyncResponse struct {
	Status  string                   `json:"status"` // synced | already_twin | ip_conflict | unsupported_protocol | deploy_failed | error
	Applied bool                     `json:"applied"`
	Plan    []services.SyncFieldPlan `json:"plan,omitempty"`
	Error   string                   `json:"error,omitempty"`
}

// loadPeerBypassExcluded returns the peer's bypass and excluded network
// strings, bucketed by network_type. network is a cidr column; lib/pq
// scans it into its text form (e.g. "10.10.10.0/24") directly — no
// COALESCE-on-inet pitfall (cf. the v0.8.4.48 fix).
// An incomplete read is an error: the sync replaces the target's networks.
func (g *Gateway) loadPeerBypassExcluded(ctx context.Context, db *sql.DB, peerID int) (bypass, excluded []string, err error) {
	rows, err := db.QueryContext(ctx,
		`SELECT network, COALESCE(network_type, 'bypass') FROM peer_bypass_networks WHERE peer_id = $1`, peerID)
	if err = readRows(rows, err, func() error {
		var net, nt string
		if err := rows.Scan(&net, &nt); err != nil {
			return err
		}
		net = strings.TrimSpace(net)
		if net == "" {
			return nil
		}
		if strings.EqualFold(nt, "excluded") {
			excluded = append(excluded, net)
		} else {
			bypass = append(bypass, net)
		}
		return nil
	}); err != nil {
		return nil, nil, fmt.Errorf("networks of peer %d: %w", peerID, err)
	}
	return bypass, excluded, nil
}

// splitIfaceAddr splits a comma-separated interface address into its
// first v4 and v6 entries (with CIDR mask preserved, as the evaluator
// expects).
func splitIfaceAddr(addr string) (v4, v6 string) {
	for _, p := range strings.Split(addr, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.Contains(p, ":") {
			if v6 == "" {
				v6 = p
			}
		} else if v4 == "" {
			v4 = p
		}
	}
	return v4, v6
}

// peerSyncShapeOf projects a loaded peer row plus its bypass/excluded sets
// onto the evaluator's shape. SQL NULL maps to the shape's zero value ("" /
// nil), which is how BuildPeerSyncPlan reads "column empty" — and why
// clearing routing_policy / expires_at on the base still produces a plan row.
func peerSyncShapeOf(p *peerSourceData, bypass, excluded []string) services.PeerSyncShape {
	var expiresAt *time.Time
	if p.ExpiresAt.Valid {
		t := p.ExpiresAt.Time
		expiresAt = &t
	}
	return services.PeerSyncShape{
		AllowedIPs:     strings.Split(p.AllowedIPs, ","),
		WgInterfaceIP:  p.WgInterfaceIP,
		PeerNetworks:   p.PeerNetworks,
		ServerNetworks: p.ServerNetworks,
		Bypass:         bypass,
		Excluded:       excluded,

		PeerName:             p.PeerName,
		PeerType:             p.PeerType,
		UserID:               p.UserID,
		ObfuscationOverrides: p.ObfuscationOverrides.String,
		RoutingPolicy:        p.RoutingPolicy,
		CountryCode:          p.CountryCode,
		EncryptionMethod:     p.EncryptionMethod,
		PersistentKeepalive:  p.PersistentKeepalive,
		OverlayAutostart:     p.OverlayAutostart,
		DNSOnly:              p.DNSOnly,
		ExpiresAt:            expiresAt,
	}
}

// peerSyncSettingsSet is the SET list both apply paths share: every plain
// settings column BuildPeerSyncPlan diffs, plus the two absolute network
// definitions. $1 is the target peer id.
//
// routing_policy / country_code / encryption_method are written back as SQL
// NULL when the base carries none — an empty string is NOT equivalent: the
// unified_vpn_connections projection falls back to the interface rule via
// COALESCE(wp.routing_policy, prr.routing_policy), which an empty string would
// defeat instead of inheriting.
const peerSyncSettingsSet = `
		peer_name = $2, peer_type = $3, obfuscation_overrides = $4::jsonb, user_id = $5,
		routing_policy = NULLIF($6, ''), country_code = NULLIF($7, ''),
		encryption_method = NULLIF($8, ''), persistent_keepalive = $9,
		overlay_autostart = $10, dns_only = $11, expires_at = $12,
		peer_networks = $13, server_networks = $14,
		updated_at = CURRENT_TIMESTAMP`

// peerSyncSettingsArgs are the bind values for peerSyncSettingsSet, in order.
func peerSyncSettingsArgs(targetPeerID int, base *peerSourceData) []interface{} {
	return []interface{}{
		targetPeerID,
		base.PeerName, base.PeerType, base.ObfuscationOverrides, base.UserID,
		base.RoutingPolicy, base.CountryCode,
		base.EncryptionMethod, base.PersistentKeepalive,
		base.OverlayAutostart, base.DNSOnly, base.ExpiresAt,
		base.PeerNetworks, base.ServerNetworks,
	}
}

// planTouchesBypass reports whether the bypass/excluded sets diverged. Only
// then is the peer_bypass_networks DELETE+re-INSERT run: rewriting an
// unchanged set would churn the rows (and the agent ip rules that follow) on
// every reconcile tick.
func planTouchesBypass(plan []services.SyncFieldPlan) bool {
	for _, p := range plan {
		if p.Field == "bypass_networks" || p.Field == "excluded_networks" {
			return true
		}
	}
	return false
}

// peerSyncApplyTx writes the peer-row side of the sync in ONE transaction: every
// syncable column, the re-homed address pair (only when the plan computed one)
// and the bypass/excluded set. Either all of it lands or none of it does.
//
// Called ONLY after the re-home conflict check has passed — see executePeerSync:
// a write that a later rejection cannot undo must never precede the checks.
func (g *Gateway) peerSyncApplyTx(ctx context.Context, db *sql.DB, req PeerSyncRequest,
	base *peerSourceData, needsRehome, needsBypass bool, newAllowedIPs, newWgIP string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	// One UPDATE for every syncable column of the peer row. The address columns
	// are appended only on a re-home: allowed_ips / wg_interface_ip are the two
	// values that are NEVER copied verbatim, so they must not be written when
	// the plan did not compute a re-homed pair for them.
	updateSQL := `UPDATE wireguard_peers SET` + peerSyncSettingsSet
	args := peerSyncSettingsArgs(req.TargetPeerID, base)
	if needsRehome {
		updateSQL += `, allowed_ips = $15, wg_interface_ip = $16`
		args = append(args, newAllowedIPs, newWgIP)
	}
	updateSQL += ` WHERE id = $1`
	if _, err := tx.ExecContext(ctx, updateSQL, args...); err != nil {
		return fmt.Errorf("update target peer: %w", err)
	}

	// Reconcile bypass/excluded: clear target's, copy base's verbatim
	// (column->column, network_type preserved — no inet/COALESCE pitfall).
	if needsBypass {
		if _, err := tx.ExecContext(ctx, `DELETE FROM peer_bypass_networks WHERE peer_id = $1`, req.TargetPeerID); err != nil {
			return fmt.Errorf("clear target bypass: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority, network_type, created_at)
			SELECT $1, network, enabled, priority, network_type, CURRENT_TIMESTAMP
			FROM peer_bypass_networks WHERE peer_id = $2`,
			req.TargetPeerID, req.BasePeerID); err != nil {
			return fmt.Errorf("copy base bypass: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	committed = true
	return nil
}

func (g *Gateway) executePeerSync(ctx context.Context, req PeerSyncRequest) *PeerSyncResponse {
	db := g.dbManager.GetDB()

	base, err := g.loadSourcePeer(ctx, db, req.BasePeerID)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("load base peer %d: %v", req.BasePeerID, err)}
	}
	target, err := g.loadSourcePeer(ctx, db, req.TargetPeerID)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("load target peer %d: %v", req.TargetPeerID, err)}
	}
	tIface, err := g.loadTargetInterface(ctx, db, target.InterfaceID)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("load target interface %d: %v", target.InterfaceID, err)}
	}

	// Phase-1 scope: WireGuard / AmneziaWG only. IPSec uses TS-narrowing,
	// OpenVPN uses push directives — different mechanisms, rejected here.
	if tIface.Protocol != "" && tIface.Protocol != "wireguard" {
		return &PeerSyncResponse{Status: "unsupported_protocol",
			Error: fmt.Sprintf("peer sync supports WireGuard/AmneziaWG only (target is %s)", tIface.Protocol)}
	}

	baseBypass, baseExcluded, err := g.loadPeerBypassExcluded(ctx, db, req.BasePeerID)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Error: err.Error()}
	}
	tgtBypass, tgtExcluded, err := g.loadPeerBypassExcluded(ctx, db, req.TargetPeerID)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Error: err.Error()}
	}

	ifaceV4, ifaceV6 := splitIfaceAddr(tIface.Address)
	plan := services.BuildPeerSyncPlan(
		peerSyncShapeOf(base, baseBypass, baseExcluded),
		peerSyncShapeOf(target, tgtBypass, tgtExcluded),
		ifaceV4, ifaceV6)

	needsRehome := services.PeerSyncPlanNeedsRehome(plan)
	needsBypass := planTouchesBypass(plan)

	// Re-home base addressing into the TARGET interface subnet (host
	// preserved). Same transform clone/move uses. Skipped entirely when the
	// plan carries no addressing delta: a settings-only drift (routing_policy,
	// a rename, ...) must not drag the conflict detection along.
	var newAllowedIPs, newWgIP string
	if needsRehome {
		tgtV4Prefix, tgtV6Prefix := parseInterfacePrefixes(tIface.Address)
		baseWgIP := base.WgInterfaceIP
		if baseWgIP == "" {
			for _, part := range strings.Split(base.AllowedIPs, ",") {
				p := strings.TrimSpace(part)
				if strings.HasSuffix(p, "/32") || strings.HasSuffix(p, "/128") {
					baseWgIP = p
					break
				}
			}
		}
		usedIPs, usedIPv6s, cerr := g.collectUsedIPs(ctx, db, target.InterfaceID)
		if cerr != nil {
			return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("collect used IPs: %v", cerr)}
		}
		// The target peer's own current IPs must not count as conflicts when
		// we re-home it (re-homing onto base's host that equals the target's
		// current host is a no-op, not a collision).
		for _, part := range strings.Split(target.AllowedIPs, ",") {
			ip := strings.TrimSpace(strings.Split(strings.TrimSpace(part), "/")[0])
			if ip == "" {
				continue
			}
			if strings.Contains(ip, ":") {
				delete(usedIPv6s, ip)
			} else {
				delete(usedIPs, ip)
			}
		}

		var conflicts []string
		newAllowedIPs, newWgIP, conflicts = remapPeerIPs(base.AllowedIPs, baseWgIP, tgtV4Prefix, tgtV6Prefix, usedIPs, usedIPv6s)
		if len(conflicts) > 0 {
			return &PeerSyncResponse{Status: "ip_conflict",
				Error: fmt.Sprintf("re-homed VIP collides on target interface: %s", strings.Join(conflicts, ", "))}
		}
	}

	// --- Apply (DB) ---
	//
	// Every check that can ABORT the sync (collectUsedIPs, the re-home VIP
	// conflict) has now run, so no write below can be orphaned by a later
	// rejection. Ordering matters: the peer_routing_rules upsert used to run
	// BEFORE the conflict check, so an ip_conflict returned "nothing happened"
	// on top of an already-rewritten routing rule — a partially applied sync the
	// caller could not see.
	//
	// The peer row, its re-homed address pair and its bypass/excluded set land
	// together in ONE transaction (peerSyncApplyTx) — all of it or none of it.
	if len(plan) > 0 {
		if err := g.peerSyncApplyTx(ctx, db, req, base, needsRehome, needsBypass, newAllowedIPs, newWgIP); err != nil {
			return &PeerSyncResponse{Status: "error", Error: err.Error()}
		}
	}

	// peer_routing_rules is per-peer state OUTSIDE wireguard_peers, so the plan
	// cannot see it. Reconcile it here and treat its result as drift of its own,
	// otherwise a policy change on a rule row would never reach the clone. The
	// repository call is upsert-only (it never deletes a clone rule the source
	// lacks), reports changed=false when nothing diverged, and is a single
	// self-contained statement, so it cannot half-apply on its own.
	//
	// It runs on its own connection (WireGuardSQL binds a *sql.DB, not a *sql.Tx),
	// so it is a second commit, not part of the one above — it is deliberately the
	// LAST write: everything that can reject the sync has already run, and if this
	// statement alone fails the peer row is correct and the twin reconciler's
	// identical upsert converges the rule on its next tick. The reverse order is
	// the defect this replaced.
	ruleChanged, err := repository.NewWireGuardSQL(db).SyncPeerRoutingRuleToClone(ctx,
		req.BasePeerID, req.TargetPeerID, tIface.ID)
	if err != nil {
		// Applied tells the caller the truth instead of "nothing happened": when a
		// plan was committed above, the peer row IS synced and only the rule lags —
		// the twin reconciler's identical upsert converges it on the next tick.
		return &PeerSyncResponse{Status: "error", Applied: len(plan) > 0, Plan: plan,
			Error: fmt.Sprintf("sync peer routing rule: %v", err)}
	}

	if len(plan) == 0 {
		if !ruleChanged {
			return &PeerSyncResponse{Status: "already_twin", Applied: false}
		}
		// The routing rule lives in the DB only — the routing engine reads it on
		// exit selection, nothing of it is rendered into the wg/awg conf.
		logger.Info("[PeerSync] Peer %d routing rule synced to base %d (no column drift)",
			req.TargetPeerID, req.BasePeerID)
		return &PeerSyncResponse{Status: "synced", Applied: true}
	}

	// --- Regenerate + push the TARGET interface conf from the corrected
	// DB state (mechanism B). Same path as clone/move deploy; agent does
	// wg/awg syncconf, so the existing peer is updated in place. Only fields
	// that are actually rendered into the conf (or into the agent's policy
	// routing) warrant this: a pure rename/retype or a routing_policy change
	// is DB-only and must cost zero agent traffic. ---
	if services.PeerSyncPlanNeedsRedeploy(plan) {
		ms := &MigrationService{gateway: g}
		if err := ms.DeployWireguardToAgent(ctx, db, tIface.AgentID, tIface.AgentID, tIface.ID); err != nil {
			logger.Warning("[PeerSync] CRITICAL: DB synced for peer %d but interface %d redeploy failed: %v (state is correct in DB; next reconcile/redeploy converges)",
				req.TargetPeerID, tIface.ID, err)
			return &PeerSyncResponse{Status: "deploy_failed", Applied: true, Plan: plan,
				Error: fmt.Sprintf("DB synced but agent redeploy failed: %v", err)}
		}

		// Re-apply per-client bypass policy routing for the changed peer.
		if needsRehome || needsBypass {
			_ = g.triggerBypassNetworkUpdate(ctx, tIface.ID)
		}
	}

	logger.Info("[PeerSync] Peer %d synced to base %d on interface %s (%d field(s), rehome=%v, routing_rule=%v)",
		req.TargetPeerID, req.BasePeerID, tIface.InterfaceName, len(plan), needsRehome, ruleChanged)
	return &PeerSyncResponse{Status: "synced", Applied: true, Plan: plan}
}

// HandlePeerSync — POST /api/v1/peers/sync (admin). Mirrors
// HandlePeerCloneMoveExecute. The Gap-Analyzer is the preview/diff; this
// is the apply (no server dry-run).
func (g *Gateway) HandlePeerSync(w http.ResponseWriter, r *http.Request) {
	var req PeerSyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.BasePeerID == 0 || req.TargetPeerID == 0 || req.BasePeerID == req.TargetPeerID {
		respondWithError(w, http.StatusBadRequest, "base_peer_id and target_peer_id required and must differ", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	logger.Info("[PeerSync] Sync target peer %d to base peer %d", req.TargetPeerID, req.BasePeerID)
	resp := g.executePeerSync(ctx, req)

	code := http.StatusOK
	switch resp.Status {
	case "error":
		code = http.StatusInternalServerError
	case "ip_conflict", "unsupported_protocol":
		code = http.StatusConflict
	case "deploy_failed":
		code = http.StatusBadGateway
	}
	respondWithJSON(w, code, resp)
}
