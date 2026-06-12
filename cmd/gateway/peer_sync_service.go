package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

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
func (g *Gateway) loadPeerBypassExcluded(ctx context.Context, db *sql.DB, peerID int) (bypass, excluded []string) {
	rows, err := db.QueryContext(ctx,
		`SELECT network, COALESCE(network_type, 'bypass') FROM peer_bypass_networks WHERE peer_id = $1`, peerID)
	if err != nil {
		return nil, nil
	}
	defer rows.Close()
	for rows.Next() {
		var net, nt string
		if err := rows.Scan(&net, &nt); err != nil {
			continue
		}
		net = strings.TrimSpace(net)
		if net == "" {
			continue
		}
		if strings.EqualFold(nt, "excluded") {
			excluded = append(excluded, net)
		} else {
			bypass = append(bypass, net)
		}
	}
	return bypass, excluded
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

	baseBypass, baseExcluded := g.loadPeerBypassExcluded(ctx, db, req.BasePeerID)
	tgtBypass, tgtExcluded := g.loadPeerBypassExcluded(ctx, db, req.TargetPeerID)

	ifaceV4, ifaceV6 := splitIfaceAddr(tIface.Address)
	baseShape := services.PeerSyncShape{
		AllowedIPs: strings.Split(base.AllowedIPs, ","), WgInterfaceIP: base.WgInterfaceIP,
		PeerNetworks: base.PeerNetworks, ServerNetworks: base.ServerNetworks,
		Bypass: baseBypass, Excluded: baseExcluded,
	}
	targetShape := services.PeerSyncShape{
		AllowedIPs: strings.Split(target.AllowedIPs, ","), WgInterfaceIP: target.WgInterfaceIP,
		PeerNetworks: target.PeerNetworks, ServerNetworks: target.ServerNetworks,
		Bypass: tgtBypass, Excluded: tgtExcluded,
	}

	plan := services.BuildPeerSyncPlan(baseShape, targetShape, ifaceV4, ifaceV6)

	// Metadata diff: peer_name (display name), peer_type (the client-type
	// classification — the frontend's type label AND its derived device
	// icon both read from this) and obfuscation_overrides (per-peer
	// AmneziaWG Jc/Jmin/Jmax). None are part of the routing plan, so a
	// pure rename / retype / obfuscation tweak produces an empty plan;
	// without this the sync used to short-circuit to "already_twin" and
	// the change never reached the clone (issue #10).
	// user_id (the assigned self-service user) must follow the source onto the
	// clone. An auto-sync that renamed/retyped but dropped the owner left the
	// twin orphaned in the user's portal (the assigned user was not synced).
	userChanged := (base.UserID == nil) != (target.UserID == nil) ||
		(base.UserID != nil && target.UserID != nil && *base.UserID != *target.UserID)
	metaChanged := base.PeerName != target.PeerName ||
		base.PeerType != target.PeerType ||
		userChanged ||
		base.ObfuscationOverrides.Valid != target.ObfuscationOverrides.Valid ||
		base.ObfuscationOverrides.String != target.ObfuscationOverrides.String

	if len(plan) == 0 && !metaChanged {
		return &PeerSyncResponse{Status: "already_twin", Applied: false}
	}

	// Fast path: only metadata diverged (no routing delta). Sync the
	// display columns without the IP re-home machinery. peer_name and
	// peer_type never appear in the wg/awg conf (the tunnel is keyed by
	// public_key), so a pure rename/retype needs no agent redeploy; an
	// obfuscation_overrides change DOES alter the rendered Jc/Jmin/Jmax,
	// so redeploy only in that case.
	if len(plan) == 0 {
		obfChanged := base.ObfuscationOverrides.Valid != target.ObfuscationOverrides.Valid ||
			base.ObfuscationOverrides.String != target.ObfuscationOverrides.String
		if _, err := db.ExecContext(ctx, `
			UPDATE wireguard_peers
			SET peer_name = $1, peer_type = $2, obfuscation_overrides = $3::jsonb, user_id = $4, updated_at = CURRENT_TIMESTAMP
			WHERE id = $5`,
			base.PeerName, base.PeerType, base.ObfuscationOverrides, base.UserID, req.TargetPeerID); err != nil {
			return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("update target peer metadata: %v", err)}
		}
		if obfChanged {
			ms := &MigrationService{gateway: g}
			if err := ms.DeployWireguardToAgent(ctx, db, tIface.AgentID, tIface.AgentID, tIface.ID); err != nil {
				logger.Warning("[PeerSync] peer %d metadata synced but interface %d redeploy failed: %v (DB correct; next reconcile converges)",
					req.TargetPeerID, tIface.ID, err)
				return &PeerSyncResponse{Status: "deploy_failed", Applied: true,
					Error: fmt.Sprintf("metadata synced but agent redeploy failed: %v", err)}
			}
		}
		logger.Info("[PeerSync] Peer %d metadata synced to base %d (name/type/obfuscation; obfChanged=%v)",
			req.TargetPeerID, req.BasePeerID, obfChanged)
		return &PeerSyncResponse{Status: "synced", Applied: true}
	}

	// Re-home base addressing into the TARGET interface subnet (host
	// preserved). Same transform clone/move uses.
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
	usedIPs, usedIPv6s, err := g.collectUsedIPs(ctx, db, target.InterfaceID)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("collect used IPs: %v", err)}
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

	newAllowedIPs, newWgIP, conflicts := remapPeerIPs(base.AllowedIPs, baseWgIP, tgtV4Prefix, tgtV6Prefix, usedIPs, usedIPv6s)
	if len(conflicts) > 0 {
		return &PeerSyncResponse{Status: "ip_conflict",
			Error: fmt.Sprintf("re-homed VIP collides on target interface: %s", strings.Join(conflicts, ", "))}
	}

	// --- Apply (DB) ---
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("begin tx: %v", err)}
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	// Routing + metadata in one UPDATE: when a routing delta exists we also
	// carry peer_name, peer_type and obfuscation_overrides (issue #10) so a
	// combined rename/retype+re-home propagates in a single pass.
	if _, err := tx.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET allowed_ips = $1, wg_interface_ip = $2,
		    peer_networks = $3, server_networks = $4,
		    peer_name = $6, peer_type = $7, obfuscation_overrides = $8::jsonb,
		    user_id = $9,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $5`,
		newAllowedIPs, newWgIP, base.PeerNetworks, base.ServerNetworks, req.TargetPeerID,
		base.PeerName, base.PeerType, base.ObfuscationOverrides, base.UserID); err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("update target peer: %v", err)}
	}

	// Reconcile bypass/excluded: clear target's, copy base's verbatim
	// (column->column, network_type preserved — no inet/COALESCE pitfall).
	if _, err := tx.ExecContext(ctx, `DELETE FROM peer_bypass_networks WHERE peer_id = $1`, req.TargetPeerID); err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("clear target bypass: %v", err)}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority, network_type, created_at)
		SELECT $1, network, enabled, priority, network_type, CURRENT_TIMESTAMP
		FROM peer_bypass_networks WHERE peer_id = $2`,
		req.TargetPeerID, req.BasePeerID); err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("copy base bypass: %v", err)}
	}

	if err := tx.Commit(); err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("commit: %v", err)}
	}
	committed = true

	// --- Regenerate + push the TARGET interface conf from the corrected
	// DB state (mechanism B). Same path as clone/move deploy; agent does
	// wg/awg syncconf, so the existing peer is updated in place. ---
	ms := &MigrationService{gateway: g}
	if err := ms.DeployWireguardToAgent(ctx, db, tIface.AgentID, tIface.AgentID, tIface.ID); err != nil {
		logger.Warning("[PeerSync] CRITICAL: DB synced for peer %d but interface %d redeploy failed: %v (state is correct in DB; next reconcile/redeploy converges)",
			req.TargetPeerID, tIface.ID, err)
		return &PeerSyncResponse{Status: "deploy_failed", Applied: true, Plan: plan,
			Error: fmt.Sprintf("DB synced but agent redeploy failed: %v", err)}
	}

	// Re-apply per-client bypass policy routing for the changed peer.
	g.triggerBypassNetworkUpdate(ctx, tIface.ID)

	logger.Info("[PeerSync] Peer %d synced to base %d on interface %s (%d field(s))",
		req.TargetPeerID, req.BasePeerID, tIface.InterfaceName, len(plan))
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
