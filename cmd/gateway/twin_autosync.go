package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// INTERFACE DIGITAL-TWIN AUTOSYNC — EVENT ENGINE (Phase 4, step A)
// ============================================================================
//
// Event-driven convergence of an autosync twin (strictly source -> clone;
// the clone is locked elsewhere so there is no clone-side drift).
//
// THIS STEP: ADD + UPDATE only, via verified reuse:
//   - WG/AWG matched peer  -> executePeerSync (in-place re-home + verbatim)
//   - source entity w/o clone counterpart (any protocol)
//                          -> executePeerCloneMoveMultiProtocol (mode=clone)
//
// DELETE propagation (decision #2) is deliberately NOT here: there is no
// safe reusable per-protocol "delete incl. agent" primitive yet (it is
// inlined in the HTTP delete handlers). It lands in its own verified
// increment that first extracts those primitives. Until then, clone-only
// extras are logged, not removed.
//
// The whole module is DORMANT until propagateToTwins is wired into the
// source mutation sites (next increment) / the backstop worker (Phase 5).
// Building it changes no behaviour.

// debounce window for coalescing bursts (e.g. a 100-peer import -> one
// reconcile). Settings-driven in Phase 5; constant for now.
const twinAutosyncDebounce = 10 * time.Second

type twinDebouncer struct {
	mu     sync.Mutex
	timers map[int]*time.Timer // keyed by interface_twins.id
}

var twinSched = &twinDebouncer{timers: map[int]*time.Timer{}}

// twinReconcileGate serialises reconciliation per twin so the event engine
// and the backstop worker never run the same twin concurrently (and the
// backstop never overlaps itself). Non-blocking: a busy twin is skipped,
// not queued — the next event/tick will pick it up.
type twinReconcileGate struct {
	mu   sync.Mutex
	busy map[int]bool
}

var twinGate = &twinReconcileGate{busy: map[int]bool{}}

func (g *twinReconcileGate) tryAcquire(twinID int) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.busy[twinID] {
		return false
	}
	g.busy[twinID] = true
	return true
}

func (g *twinReconcileGate) release(twinID int) {
	g.mu.Lock()
	delete(g.busy, twinID)
	g.mu.Unlock()
}

// propagateToTwins is the central dispatch. Call it AFTER a successful
// mutation of a source interface's peers/clients/connections/networks.
// It coalesces per-twin and triggers an add/update reconcile.
func (g *Gateway) propagateToTwins(ctx context.Context, protocol string, sourceInterfaceID int) {
	if g.dbManager == nil || sourceInterfaceID == 0 {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	settings := g.twinAutosyncSettings(ctx)
	if !settings.AutosyncEnabled {
		return // event engine master-switched off (DB or env)
	}
	debounce := time.Duration(settings.EventDebounceS) * time.Second
	if debounce <= 0 {
		debounce = twinAutosyncDebounce
	}
	twins, err := listTwinsBySource(ctx, db, protocol, sourceInterfaceID)
	if err != nil || len(twins) == 0 {
		return
	}
	for _, t := range twins {
		if !t.Autosync {
			continue
		}
		twin := t // capture
		twinSched.mu.Lock()
		if existing := twinSched.timers[twin.ID]; existing != nil {
			existing.Stop()
		}
		twinSched.timers[twin.ID] = time.AfterFunc(debounce, func() {
			twinSched.mu.Lock()
			delete(twinSched.timers, twin.ID)
			twinSched.mu.Unlock()
			g.reconcileTwinAddUpdate(context.Background(), twin, false) // event path: add/update + flag only, never delete
		})
		twinSched.mu.Unlock()
	}
}

type twinEntity struct {
	id   int
	name string
	pub  string
}

// listTwinEntities returns the pairing keys for one interface, per
// protocol (WG peers / OVPN clients / IPSec connections).
func (g *Gateway) listTwinEntities(ctx context.Context, db *sql.DB, protocol string, interfaceID int) []twinEntity {
	var q string
	switch protocol {
	case "openvpn":
		// Exclude in-flight deletes: the async two-phase handler marks
		// pending_deletion before the agent confirms; counting such a
		// row would re-fire the delete every reconcile. Match key is
		// client_name (the per-interface unique name the clone path
		// collision-checks on) — NOT common_name/name, which do not
		// exist on openvpn_clients and made this query error out.
		q = `SELECT id, COALESCE(client_name, ''), '' FROM openvpn_clients
		      WHERE interface_id = $1 AND COALESCE(pending_deletion, false) = false`
	case "ipsec":
		// IPSec delete is synchronous (no pending flag) — once the
		// handler returns the row is gone, so no exclusion is needed.
		// Match key is connection_name; "name" is not a column and
		// previously made this query error out (autosync saw zero
		// connections and silently did nothing).
		q = `SELECT id, COALESCE(connection_name, remote_id, ''), '' FROM ipsec_connections WHERE interface_id = $1`
	default: // wireguard / amneziawg
		q = `SELECT id, COALESCE(peer_name, ''), COALESCE(public_key, '') FROM wireguard_peers
		      WHERE interface_id = $1 AND COALESCE(pending_deletion, false) = false`
	}
	rows, err := db.QueryContext(ctx, q, interfaceID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []twinEntity
	for rows.Next() {
		var e twinEntity
		if rows.Scan(&e.id, &e.name, &e.pub) == nil {
			out = append(out, e)
		}
	}
	return out
}

func matchTwinEntity(src twinEntity, clones []twinEntity) *twinEntity {
	for i := range clones {
		if src.name != "" && clones[i].name == src.name {
			return &clones[i]
		}
	}
	if src.pub != "" {
		for i := range clones {
			if clones[i].pub == src.pub {
				return &clones[i]
			}
		}
	}
	return nil
}

// twinDeleteConfirm tracks consecutive observations of a clone-only
// entity. It is only advanced from the backstop (time-separated, stale-
// only ticks), so delete_confirm_passes means N independent confirmations
// over time, not N bursty event reconciles.
var twinDeleteConfirm = struct {
	mu sync.Mutex
	n  map[string]int
}{n: map[string]int{}}

func twinConfirmKey(twinID int, protocol string, cloneEntityID int) string {
	return fmt.Sprintf("%d|%s|%d", twinID, protocol, cloneEntityID)
}

// twinInvokeDelete calls the existing, tested per-protocol delete handler
// in-process for a clone-only entity. Engine-writer context exempts it
// from the clone-lock guard and suppresses the guard's recursive
// propagate; a synthetic actor is set for the handlers' audit log.
// 2xx (accepted), 404 (already gone) and 409 (delete already in flight)
// are all "handled"; anything else is a retryable failure.
func (g *Gateway) twinInvokeDelete(ctx context.Context, protocol string, cloneEntityID int) bool {
	ctx = WithTwinEngineWriter(ctx)
	ctx = context.WithValue(ctx, "user_email", "system:twin-autosync")
	req := httptest.NewRequest(http.MethodDelete, "/internal/twin-autosync/delete", nil).WithContext(ctx)
	req = mux.SetURLVars(req, map[string]string{"id": strconv.Itoa(cloneEntityID)})
	rec := httptest.NewRecorder()
	switch protocol {
	case "openvpn":
		g.HandleDeleteOpenVPNClient(rec, req)
	case "ipsec":
		g.HandleDeleteIPSecConnection(rec, req)
	default:
		g.HandleDeletePeer(rec, req)
	}
	code := rec.Code
	return (code >= 200 && code < 300) || code == http.StatusNotFound || code == http.StatusConflict
}

// reconcileTwinAddUpdate brings the clone's entities up to the source
// (add missing, update matched) and, when allowDelete is set (backstop
// only), removes confirmed clone-only entities via the tested delete
// handlers. Source -> clone only; engine-writer context so the clone-
// lock guard never blocks the engine.
func (g *Gateway) reconcileTwinAddUpdate(ctx context.Context, twin TwinLink, allowDelete bool) {
	if !twinGate.tryAcquire(twin.ID) {
		return // event engine or backstop already reconciling this twin
	}
	defer twinGate.release(twin.ID)
	ctx = WithTwinEngineWriter(ctx)
	if g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	srcEnts := g.listTwinEntities(ctx, db, twin.Protocol, twin.SourceInterfaceID)
	cloneEnts := g.listTwinEntities(ctx, db, twin.Protocol, twin.CloneInterfaceID)

	added, synced, cloneOnly := 0, 0, 0
	// Track clone-side OpenVPN client IDs whose fields actually changed,
	// so the post-loop CCD-update sweep only touches what diverged.
	var openvpnSyncedCloneClientIDs []int
	for _, s := range srcEnts {
		match := matchTwinEntity(s, cloneEnts)
		if match == nil {
			// Create on the clone (re-homed) via the multi-protocol
			// clone path.
			_, err := g.executePeerCloneMoveMultiProtocol(ctx, PeerCloneMoveAPIRequest{
				PeerIDs:           []int{s.id},
				TargetInterfaceID: twin.CloneInterfaceID,
				Mode:              "clone",
				Protocol:          twin.Protocol,
				AllowReassign:     true,
			})
			if err != nil {
				logger.Warning("[TwinAutosync] twin=%d add %s/%d failed: %v", twin.ID, twin.Protocol, s.id, err)
				continue
			}
			added++
			continue
		}
		// Matched: WG/AWG gets the rich in-place re-home + verbatim
		// sync via executePeerSync. IPSec connections get a field-level
		// update of the clone row, then the whole clone interface is
		// re-deployed once after the loop (the agent has no incremental
		// connection command). OpenVPN matched-client gets a field-level
		// update too, then triggerExcludedNetworkCCDUpdate per matched
		// clone-client to push the new CCD to the agent (incremental,
		// no full restart needed unlike IPSec).
		if twin.Protocol == "wireguard" {
			resp := g.executePeerSync(ctx, PeerSyncRequest{BasePeerID: s.id, TargetPeerID: match.id})
			if resp != nil && resp.Status == "synced" {
				synced++
			}
		} else if twin.Protocol == "ipsec" {
			if g.syncIPSecConnectionFields(ctx, db, s.id, match.id) {
				synced++
			}
		} else if twin.Protocol == "openvpn" {
			if g.syncOpenVPNClientFields(ctx, db, s.id, match.id) {
				synced++
				openvpnSyncedCloneClientIDs = append(openvpnSyncedCloneClientIDs, match.id)
			}
		}
	}
	confirmPasses := 2
	if s := g.twinAutosyncSettings(ctx); s.DeleteConfirmPasses > 0 {
		confirmPasses = s.DeleteConfirmPasses
	}

	cloneOnly, deleted, awaitingConfirm := 0, 0, 0
	seen := map[string]bool{}
	for _, c := range cloneEnts {
		if matchTwinEntity(c, srcEnts) != nil {
			continue
		}
		cloneOnly++
		if !allowDelete {
			continue // event path: flag only, never delete
		}
		key := twinConfirmKey(twin.ID, twin.Protocol, c.id)
		seen[key] = true
		twinDeleteConfirm.mu.Lock()
		twinDeleteConfirm.n[key]++
		passes := twinDeleteConfirm.n[key]
		twinDeleteConfirm.mu.Unlock()
		if passes < confirmPasses {
			awaitingConfirm++
			continue
		}
		if g.twinInvokeDelete(ctx, twin.Protocol, c.id) {
			deleted++
			twinDeleteConfirm.mu.Lock()
			delete(twinDeleteConfirm.n, key)
			twinDeleteConfirm.mu.Unlock()
		} else {
			awaitingConfirm++
			logger.Warning("[TwinAutosync] twin=%d delete %s/%d failed — retry next backstop",
				twin.ID, twin.Protocol, c.id)
		}
	}
	// Prune confirm counters for this twin whose entity is no longer
	// clone-only (re-matched or already deleted) so a re-added entity
	// restarts the confirm count from zero.
	if allowDelete {
		prefix := fmt.Sprintf("%d|%s|", twin.ID, twin.Protocol)
		twinDeleteConfirm.mu.Lock()
		for k := range twinDeleteConfirm.n {
			if strings.HasPrefix(k, prefix) && !seen[k] {
				delete(twinDeleteConfirm.n, k)
			}
		}
		twinDeleteConfirm.mu.Unlock()
	}

	// IPSec has no working incremental agent command — a connection add,
	// delete or field change, and any interface-level config change,
	// only reaches strongSwan when the clone's whole swanctl config is
	// regenerated. Sync the interface-level fields, then re-deploy the
	// clone interface once if anything actually changed this reconcile.
	if twin.Protocol == "ipsec" {
		ifaceChanged := g.syncIPSecInterfaceFields(ctx, db, twin.SourceInterfaceID, twin.CloneInterfaceID)
		if added > 0 || synced > 0 || deleted > 0 || ifaceChanged {
			if err := g.deployIPSecInterfaceToAgent(ctx, twin.CloneInterfaceID); err != nil {
				logger.Warning("[TwinAutosync] twin=%d IPSec clone re-deploy failed: %v", twin.ID, err)
			} else {
				logger.Info("[TwinAutosync] twin=%d IPSec clone interface %d re-deployed", twin.ID, twin.CloneInterfaceID)
			}
		}
	}

	// OpenVPN has an incremental CCD-update command (no full restart
	// needed). For each clone-client whose fields actually diverged,
	// trigger the standard CCD-update path so the per-client config
	// (push_routes, iroute, ccd_config etc.) reaches the agent's
	// /etc/openvpn/server/<iface>/ ccd dir. Best-effort per client —
	// a failed update is logged inside triggerExcludedNetworkCCDUpdate
	// and does not abort the rest. We do NOT touch unchanged clients
	// to avoid pointless CCD-rewrite-storms on backstop ticks.
	if twin.Protocol == "openvpn" && len(openvpnSyncedCloneClientIDs) > 0 {
		for _, cloneClientID := range openvpnSyncedCloneClientIDs {
			g.triggerExcludedNetworkCCDUpdate(ctx, cloneClientID)
		}
		logger.Info("[TwinAutosync] twin=%d OpenVPN: %d clone-clients re-CCD'd", twin.ID, len(openvpnSyncedCloneClientIDs))
	}

	status, detail := "ok", ""
	switch {
	case awaitingConfirm > 0:
		status = "drift"
		detail = fmt.Sprintf("%d clone-only awaiting delete confirm", awaitingConfirm)
	case cloneOnly > 0 && !allowDelete:
		status = "drift"
		detail = fmt.Sprintf("%d clone-only (removed on backstop)", cloneOnly)
	}
	touchTwinSyncStatus(ctx, db, twin.ID, status, detail)
	logger.Info("[TwinAutosync] twin=%d (%s) reconciled: +%d added, %d synced, %d clone-only, %d deleted, %d awaiting-confirm (delete=%v)",
		twin.ID, twin.Protocol, added, synced, cloneOnly, deleted, awaitingConfirm, allowDelete)
}

// syncIPSecConnectionFields copies the source connection's syncable
// (non-secret, non-identity) fields onto the matched clone connection.
// connection_name (the match key), remote_cert_id (the clone owns its
// own mirrored cert), psk/eap secrets (agent-key sealed) and user_id are
// deliberately left alone. The UPDATE is guarded by IS DISTINCT FROM so
// it touches the row — and reports true — only on an actual divergence,
// keeping a steady-state reconcile from triggering a needless re-deploy.
func (g *Gateway) syncIPSecConnectionFields(ctx context.Context, db *sql.DB, srcConnID, cloneConnID int) bool {
	res, err := db.ExecContext(ctx, `
		UPDATE ipsec_connections AS c SET
			remote_id          = s.remote_id,
			remote_id_type     = s.remote_id_type,
			remote_address     = s.remote_address,
			remote_port        = s.remote_port,
			local_ts           = s.local_ts,
			remote_ts          = s.remote_ts,
			connection_type    = s.connection_type,
			start_action       = s.start_action,
			close_action       = s.close_action,
			dpd_action         = s.dpd_action,
			auth_method        = s.auth_method,
			eap_identity       = s.eap_identity,
			virtual_ip         = s.virtual_ip,
			virtual_ip_ipv6    = s.virtual_ip_ipv6,
			request_virtual_ip = s.request_virtual_ip,
			peer_networks      = s.peer_networks,
			updated_at         = now()
		FROM ipsec_connections AS s
		WHERE c.id = $1 AND s.id = $2 AND (
			c.remote_id          IS DISTINCT FROM s.remote_id          OR
			c.remote_id_type     IS DISTINCT FROM s.remote_id_type     OR
			c.remote_address     IS DISTINCT FROM s.remote_address     OR
			c.remote_port        IS DISTINCT FROM s.remote_port        OR
			c.local_ts           IS DISTINCT FROM s.local_ts           OR
			c.remote_ts          IS DISTINCT FROM s.remote_ts          OR
			c.connection_type    IS DISTINCT FROM s.connection_type    OR
			c.start_action       IS DISTINCT FROM s.start_action       OR
			c.close_action       IS DISTINCT FROM s.close_action       OR
			c.dpd_action         IS DISTINCT FROM s.dpd_action         OR
			c.auth_method        IS DISTINCT FROM s.auth_method        OR
			c.eap_identity       IS DISTINCT FROM s.eap_identity       OR
			c.virtual_ip         IS DISTINCT FROM s.virtual_ip         OR
			c.virtual_ip_ipv6    IS DISTINCT FROM s.virtual_ip_ipv6    OR
			c.request_virtual_ip IS DISTINCT FROM s.request_virtual_ip OR
			c.peer_networks      IS DISTINCT FROM s.peer_networks
		)`, cloneConnID, srcConnID)
	if err != nil {
		logger.Warning("[TwinAutosync] IPSec connection field sync %d->%d failed: %v", srcConnID, cloneConnID, err)
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// syncIPSecInterfaceFields copies the source IPSec interface's syncable
// crypto/timing config onto the clone interface row. Agent-, network-
// and PKI-specific columns (agent_id, interface_name, listen addrs,
// virtual_ip_pool, ca_id/local_cert_id, local_id) are deliberately NOT
// synced — the clone keeps its own re-homed identity. Guarded by
// IS DISTINCT FROM: returns true only when a field actually diverged.
func (g *Gateway) syncIPSecInterfaceFields(ctx context.Context, db *sql.DB, srcID, cloneID int) bool {
	res, err := db.ExecContext(ctx, `
		UPDATE ipsec_interfaces AS c SET
			auth_method       = s.auth_method,
			ike_proposals     = s.ike_proposals,
			esp_proposals     = s.esp_proposals,
			ike_lifetime      = s.ike_lifetime,
			child_sa_lifetime = s.child_sa_lifetime,
			rekey_margin      = s.rekey_margin,
			rekey_fuzz        = s.rekey_fuzz,
			dpd_delay         = s.dpd_delay,
			dpd_timeout       = s.dpd_timeout,
			nat_traversal     = s.nat_traversal,
			push_dns          = s.push_dns,
			push_routes       = s.push_routes,
			psk_encrypted     = s.psk_encrypted,
			updated_at        = now()
		FROM ipsec_interfaces AS s
		WHERE c.id = $1 AND s.id = $2 AND (
			c.auth_method       IS DISTINCT FROM s.auth_method       OR
			c.ike_proposals     IS DISTINCT FROM s.ike_proposals     OR
			c.esp_proposals     IS DISTINCT FROM s.esp_proposals     OR
			c.ike_lifetime      IS DISTINCT FROM s.ike_lifetime      OR
			c.child_sa_lifetime IS DISTINCT FROM s.child_sa_lifetime OR
			c.rekey_margin      IS DISTINCT FROM s.rekey_margin      OR
			c.rekey_fuzz        IS DISTINCT FROM s.rekey_fuzz        OR
			c.dpd_delay         IS DISTINCT FROM s.dpd_delay         OR
			c.dpd_timeout       IS DISTINCT FROM s.dpd_timeout       OR
			c.nat_traversal     IS DISTINCT FROM s.nat_traversal     OR
			c.push_dns          IS DISTINCT FROM s.push_dns          OR
			c.push_routes       IS DISTINCT FROM s.push_routes       OR
			c.psk_encrypted     IS DISTINCT FROM s.psk_encrypted
		)`, cloneID, srcID)
	if err != nil {
		logger.Warning("[TwinAutosync] IPSec interface field sync %d->%d failed: %v", srcID, cloneID, err)
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// syncOpenVPNClientFields copies the source OpenVPN client's syncable
// per-client configuration onto the clone client row. Match key is
// client_name (the join is performed by the caller via listTwinEntities).
//
// Synced (admin-changeable, source-of-truth fields):
//
//	push_routes, iroute, ccd_config       — split-tunnel + per-client overrides
//	push_reset, ifconfig_push_netmask     — option flags
//	persistent_tunnel                     — keepalive option
//	user_id, client_country_code, client_type, static_ip, expires_at
//	certificate_revoked, certificate_revoked_at, certificate_revoked_reason
//
// NOT synced (clone keeps its own re-homed identity / per-side state):
//
//	assigned_ip, assigned_ip_ipv6, assigned_ipv6   — re-homed via rehomeOpenVPNClone
//	                                                 on initial twin; ongoing re-home
//	                                                 requires host-part preservation
//	                                                 arithmetic, deferred
//	certificate_pem, private_key_encrypted          — agent-encrypted PKI per side
//	certificate_cn/serial/fingerprint/issued_at/expires_at — propagate via the
//	                                                 separate PKI-re-issue path
//	config_file, runtime stats, openvpn_*_id, *_address, byte counters — per side
//	interface_id, client_name, id                   — match-key / clone-side identity
//	created_at, updated_at, template_id             — timestamps / interface-scoped
//
// Guarded by IS DISTINCT FROM: returns true only when a field actually
// diverged. NULL-safe (text[] columns + nullable timestamps + nullable
// strings all handled by IS DISTINCT FROM).
func (g *Gateway) syncOpenVPNClientFields(ctx context.Context, db *sql.DB, srcClientID, cloneClientID int) bool {
	res, err := db.ExecContext(ctx, `
		UPDATE openvpn_clients AS c SET
			push_routes               = s.push_routes,
			iroute                    = s.iroute,
			ccd_config                = s.ccd_config,
			push_reset                = s.push_reset,
			ifconfig_push_netmask     = s.ifconfig_push_netmask,
			persistent_tunnel         = s.persistent_tunnel,
			user_id                   = s.user_id,
			client_country_code       = s.client_country_code,
			client_type               = s.client_type,
			static_ip                 = s.static_ip,
			expires_at                = s.expires_at,
			certificate_revoked       = s.certificate_revoked,
			certificate_revoked_at    = s.certificate_revoked_at,
			certificate_revoked_reason = s.certificate_revoked_reason,
			updated_at                = now()
		FROM openvpn_clients AS s
		WHERE c.id = $1 AND s.id = $2 AND (
			c.push_routes               IS DISTINCT FROM s.push_routes               OR
			c.iroute                    IS DISTINCT FROM s.iroute                    OR
			c.ccd_config                IS DISTINCT FROM s.ccd_config                OR
			c.push_reset                IS DISTINCT FROM s.push_reset                OR
			c.ifconfig_push_netmask     IS DISTINCT FROM s.ifconfig_push_netmask     OR
			c.persistent_tunnel         IS DISTINCT FROM s.persistent_tunnel         OR
			c.user_id                   IS DISTINCT FROM s.user_id                   OR
			c.client_country_code       IS DISTINCT FROM s.client_country_code       OR
			c.client_type               IS DISTINCT FROM s.client_type               OR
			c.static_ip                 IS DISTINCT FROM s.static_ip                 OR
			c.expires_at                IS DISTINCT FROM s.expires_at                OR
			c.certificate_revoked       IS DISTINCT FROM s.certificate_revoked       OR
			c.certificate_revoked_at    IS DISTINCT FROM s.certificate_revoked_at    OR
			c.certificate_revoked_reason IS DISTINCT FROM s.certificate_revoked_reason
		)`, cloneClientID, srcClientID)
	if err != nil {
		logger.Warning("[TwinAutosync] OpenVPN client field sync %d->%d failed: %v", srcClientID, cloneClientID, err)
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// propagateOpenVPNClientCertToTwins copies a freshly-issued client cert
// blob from the source openvpn_clients row onto every matched clone-side
// row across all twin pairs of the source interface.
//
// This is the "ongoing PKI rotation" path — distinct from the initial
// twin-time clone (migrateOpenVPN + reEncryptOpenVPNKeysForTargetAgent),
// which only runs once at Twin creation. When the admin regenerates a
// client cert on the source (HandleRegenerateOpenVPNClientCert),
// without this function the clone's openvpn_clients row keeps the stale
// cert/key blob. Connect-time validation still works (CA is shared from
// initial twin), but the clone's download endpoint serves the stale
// cert. With this function the clone DB is brought current.
//
// Encryption envelope: HandleRegenerateOpenVPNClientCert encrypts the
// fresh key via EncryptKey, which uses the gateway's master key (NOT
// agent-specific). That envelope is universally decryptable across
// agents via decryptKeyMaterial (the tolerant decrypt path), so a
// verbatim copy of certificate_pem + private_key_encrypted works on
// the clone agent without re-sealing. If a future code path produces
// agent-key envelopes, the decrypt side is still tolerant — no caller
// of the cert blob in the clone-side download flow is brittle to the
// envelope variant.
//
// Match key: client_name (per-interface unique). Clones that do not
// yet have a row for this client_name are skipped — the next autosync
// reconcile will add them via executePeerCloneMoveMultiProtocol, and
// that path already copies the cert columns verbatim from source.
//
// Best-effort: invoked async (goroutine) from the HTTP handler so a
// failed propagation never fails the source-side regenerate. Errors
// are logged for the operator to act on; the source-side action is
// unaffected.
func (g *Gateway) propagateOpenVPNClientCertToTwins(ctx context.Context, srcClientID int) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("[TwinCertPropagation] OpenVPN propagate %d panicked: %v", srcClientID, r)
		}
	}()
	if g.dbManager == nil || srcClientID == 0 {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	// Load the source-side cert blob and the source interface id.
	var sourceInterfaceID int
	var clientName, certPEM, privKeyEnc string
	var serial, fingerprint sql.NullString
	var issuedAt, expiresAt sql.NullTime
	err := db.QueryRowContext(ctx, `
		SELECT interface_id, client_name,
		       COALESCE(certificate_pem, ''), COALESCE(private_key_encrypted, ''),
		       certificate_serial, certificate_fingerprint,
		       certificate_issued_at, certificate_expires_at
		FROM openvpn_clients WHERE id = $1`,
		srcClientID).Scan(&sourceInterfaceID, &clientName, &certPEM, &privKeyEnc, &serial, &fingerprint, &issuedAt, &expiresAt)
	if err != nil {
		logger.Warning("[TwinCertPropagation] OpenVPN: load source client %d failed: %v", srcClientID, err)
		return
	}
	if certPEM == "" || clientName == "" {
		return // no cert to propagate (e.g. row in middle of creation)
	}

	twins, err := listTwinsBySource(ctx, db, "openvpn", sourceInterfaceID)
	if err != nil || len(twins) == 0 {
		return // no twin pairs — nothing to do
	}

	for _, t := range twins {
		// Find matched clone-client by client_name on the clone interface.
		var cloneClientID int
		err := db.QueryRowContext(ctx, `
			SELECT id FROM openvpn_clients
			WHERE interface_id = $1 AND client_name = $2
			LIMIT 1`,
			t.CloneInterfaceID, clientName).Scan(&cloneClientID)
		if err == sql.ErrNoRows {
			// No matched clone row yet — next reconcile adds it and
			// copies the cert columns verbatim then. Skip silently.
			continue
		}
		if err != nil {
			logger.Warning("[TwinCertPropagation] OpenVPN twin=%d match lookup failed for %q: %v", t.ID, clientName, err)
			continue
		}

		// Verbatim copy of the cert columns. The encryption envelope is
		// universal (master-key for the new regen path; tolerant decrypt
		// handles all variants), so no re-sealing is required.
		_, err = db.ExecContext(ctx, `
			UPDATE openvpn_clients SET
				certificate_pem         = $1,
				private_key_encrypted   = $2,
				certificate_serial      = $3,
				certificate_fingerprint = $4,
				certificate_issued_at   = $5,
				certificate_expires_at  = $6,
				updated_at              = NOW()
			WHERE id = $7`,
			certPEM, privKeyEnc, serial, fingerprint, issuedAt, expiresAt, cloneClientID)
		if err != nil {
			logger.Warning("[TwinCertPropagation] OpenVPN twin=%d clone UPDATE %d failed: %v", t.ID, cloneClientID, err)
			continue
		}
		logger.Info("[TwinCertPropagation] OpenVPN twin=%d: cert propagated src=%d -> clone=%d (client_name=%q, serial=%s)",
			t.ID, srcClientID, cloneClientID, clientName, serial.String)
	}
}
