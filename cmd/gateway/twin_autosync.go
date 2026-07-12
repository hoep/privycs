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

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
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
	// Per-protocol enumeration: SQL preserved inside each repository
	// so the table-scoped row shape and pending-deletion semantics
	// live with the table. The protocol-switch stays here because the
	// engine's policy (which protocol to enumerate for this twin)
	// belongs to the worker, not the repository.
	var rows *sql.Rows
	var err error
	switch protocol {
	case "openvpn":
		rows, err = repository.NewOpenVPNSQL(db).ListTwinEntitiesByInterfaceRows(ctx, interfaceID)
	case "ipsec":
		rows, err = repository.NewIPSecSQL(db).ListTwinEntitiesByInterfaceRows(ctx, interfaceID)
	default: // wireguard / amneziawg
		rows, err = repository.NewWireGuardSQL(db).ListTwinEntitiesByInterfaceRows(ctx, interfaceID)
	}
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

// matchTwinEntity pairs a source entity with its clone in two tiers:
//
//  1. by name — the steady-state key; clone names mirror the source 1:1
//     and are unique per interface, so this is unambiguous.
//  2. by identity (twinEntity.pub) — the rename-stable fallback. When the
//     admin renames the source, tier 1 no longer matches, but the
//     cryptographic / IKE identity is unchanged and identical on both
//     sides: public_key (WG/AWG), certificate_serial (OpenVPN), remote_id
//     (IPSec). This is what lets a rename propagate instead of orphaning
//     the clone and re-cloning a duplicate (issue #10). It also keeps the
//     clone-only delete sweep from spuriously flagging a just-renamed
//     clone as removable.
//
// Only a simultaneous rename AND identity change defeats both tiers — a
// pathological case that degrades to add+delete, not data loss.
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

// isCloneAlreadyExistsOnTarget recognises the clone path's duplicate-guard
// rejection across all three protocols (WG public key / OpenVPN client name /
// IPSec connection name). The guards count rows the twin listing hides, so a
// clone-side entity awaiting its agent-side delete looks "missing" to the
// engine and "present" to the guard.
func isCloneAlreadyExistsOnTarget(reason string) bool {
	return strings.Contains(reason, "already exists on target")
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
	ctx = context.WithValue(ctx, ctxKeyUserEmail, "system:twin-autosync")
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
	// Failure counters (TIER 3B): real deploy/clone failures must surface as
	// last_sync_status='error'/'partial' instead of being masked as 'ok'.
	// firstErr keeps the first failure reason for the status detail string.
	addFailed, syncFailed, deployFailed := 0, 0, 0
	firstErr := ""
	// Track clone-side OpenVPN client IDs whose fields actually changed,
	// so the post-loop CCD-update sweep only touches what diverged.
	var openvpnSyncedCloneClientIDs []int
	for _, s := range srcEnts {
		match := matchTwinEntity(s, cloneEnts)
		if match == nil {
			// Create on the clone (re-homed) via the multi-protocol
			// clone path.
			resp, err := g.executePeerCloneMoveMultiProtocol(ctx, PeerCloneMoveAPIRequest{
				PeerIDs:           []int{s.id},
				TargetInterfaceID: twin.CloneInterfaceID,
				Mode:              "clone",
				Protocol:          twin.Protocol,
				AllowReassign:     true,
			})
			// The clone path reports per-peer failures in the response and
			// returns err==nil (the HTTP handler renders them as 200 + results).
			// The engine must therefore inspect the response too: a clone that
			// produced no successful result is an add failure, not an add.
			if err == nil && (resp == nil || resp.Summary.Success == 0) {
				reason := "clone returned no successful result"
				if resp != nil && len(resp.Results) > 0 && resp.Results[0].Error != "" {
					reason = resp.Results[0].Error
				}
				err = fmt.Errorf("%s", reason)
			}
			if err != nil && isCloneAlreadyExistsOnTarget(err.Error()) {
				// The clone-side entity is pending deletion: the twin listing
				// filters pending_deletion rows, the clone path's duplicate
				// guards do not — so the engine re-clones an entity that is
				// still physically there and the clone path rejects it. Benign
				// transient state (it resolves once the delete lands), not an
				// add failure.
				logger.Info("[TwinAutosync] twin=%d add %s/%d skipped: clone entity still present (delete in flight)",
					twin.ID, twin.Protocol, s.id)
				continue
			}
			if err != nil {
				logger.Warning("[TwinAutosync] twin=%d add %s/%d failed: %v", twin.ID, twin.Protocol, s.id, err)
				addFailed++
				if firstErr == "" {
					firstErr = fmt.Sprintf("add %s/%d: %v", twin.Protocol, s.id, err)
				}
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
		switch twin.Protocol {
		case "wireguard":
			resp := g.executePeerSync(ctx, PeerSyncRequest{BasePeerID: s.id, TargetPeerID: match.id})
			// "already_twin" means the clone was already in sync (Applied:false,
			// no change) — a success, not a failure. Any other non-"synced"
			// status (including "deploy_failed" with Applied:true, where the DB
			// row was updated but the agent deploy failed) is a real failure.
			switch {
			case resp == nil:
				syncFailed++
				if firstErr == "" {
					firstErr = fmt.Sprintf("wg sync %d: nil response", s.id)
				}
			case resp.Status == "synced":
				synced++
			case resp.Status == "already_twin":
				// already in sync, nothing to do
			default:
				syncFailed++
				if firstErr == "" {
					reason := resp.Error
					if reason == "" {
						reason = resp.Status
					}
					firstErr = fmt.Sprintf("wg sync %d: %s", s.id, reason)
				}
			}
		case "ipsec":
			changed, serr := g.syncIPSecConnectionFields(ctx, db, s.id, match.id)
			switch {
			case serr != nil:
				syncFailed++
				if firstErr == "" {
					firstErr = fmt.Sprintf("ipsec sync %d: %v", s.id, serr)
				}
			case changed:
				synced++
			}
		case "openvpn":
			changed, serr := g.syncOpenVPNClientFields(ctx, db, s.id, match.id)
			switch {
			case serr != nil:
				syncFailed++
				if firstErr == "" {
					firstErr = fmt.Sprintf("openvpn sync %d: %v", s.id, serr)
				}
			case changed:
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
				deployFailed++
				if firstErr == "" {
					firstErr = fmt.Sprintf("ipsec redeploy iface %d: %v", twin.CloneInterfaceID, err)
				}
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
	case addFailed > 0 || syncFailed > 0 || deployFailed > 0:
		// Real failure(s) this reconcile — surface instead of masking as 'ok'.
		// "error" when NOTHING succeeded, "partial" when some work landed.
		if added == 0 && synced == 0 && deleted == 0 {
			status = "error"
		} else {
			status = "partial"
		}
		detail = fmt.Sprintf("addFailed=%d syncFailed=%d deployFailed=%d: %s",
			addFailed, syncFailed, deployFailed, firstErr)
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
// (non-secret) fields onto the matched clone connection, INCLUDING
// connection_name (display-name propagation, issue #10 — pairing is now
// by remote_id, so the name is no longer the immutable match key).
// remote_cert_id (the clone owns its own mirrored cert) and psk/eap secrets
// (agent-key sealed) are deliberately left alone. user_id (the assigned
// self-service user) IS synced so the twin stays owned by the same user. The UPDATE
// is guarded by IS DISTINCT FROM so it touches the row — and reports true
// — only on an actual divergence, keeping a steady-state reconcile from
// triggering a needless re-deploy.
// The error is returned, not swallowed: a failing sync must reach the caller's
// syncFailed counter, otherwise the reconcile reports last_sync_status='ok'
// while the clone keeps diverging.
func (g *Gateway) syncIPSecConnectionFields(ctx context.Context, db *sql.DB, srcConnID, cloneConnID int) (bool, error) {
	repo := repository.NewIPSecSQL(db)
	fieldsChanged, err := repo.SyncConnectionFieldsToClone(ctx, srcConnID, cloneConnID)
	if err != nil {
		logger.Warning("[TwinAutosync] IPSec connection field sync %d->%d failed: %v", srcConnID, cloneConnID, err)
		return false, err
	}
	// Also mirror per-client bypass/excluded networks (ipsec_bypass_networks),
	// which the field-only sync above does not touch — without this, bypass/
	// excluded edits on a twinned IPSec client never reach the clone.
	bypassChanged, err := repo.SyncBypassNetworksToClone(ctx, srcConnID, cloneConnID)
	if err != nil {
		logger.Warning("[TwinAutosync] IPSec bypass/excluded sync %d->%d failed: %v", srcConnID, cloneConnID, err)
		return fieldsChanged, err
	}
	return fieldsChanged || bypassChanged, nil
}

// syncIPSecInterfaceFields copies the source IPSec interface's syncable
// crypto/timing config onto the clone interface row. Agent-, network-
// and PKI-specific columns (agent_id, interface_name, listen addrs,
// virtual_ip_pool, ca_id/local_cert_id, local_id) are deliberately NOT
// synced — the clone keeps its own re-homed identity. Guarded by
// IS DISTINCT FROM: returns true only when a field actually diverged.
func (g *Gateway) syncIPSecInterfaceFields(ctx context.Context, db *sql.DB, srcID, cloneID int) bool {
	changed, err := repository.NewIPSecSQL(db).SyncInterfaceFieldsToClone(ctx, srcID, cloneID)
	if err != nil {
		logger.Warning("[TwinAutosync] IPSec interface field sync %d->%d failed: %v", srcID, cloneID, err)
		return false
	}
	return changed
}

// syncOpenVPNClientFields copies the source OpenVPN client's syncable
// per-client configuration onto the clone client row. Pairing is by
// certificate_serial (rename-stable identity, see listTwinEntities), so
// client_name is now a SYNCED display field rather than the immutable
// match key (issue #10).
//
// Synced (admin-changeable, source-of-truth fields):
//
//	client_name                           — display name (propagates renames)
//	push_routes, iroute, ccd_config       — split-tunnel + per-client overrides
//	push_reset, ifconfig_push_netmask     — option flags
//	persistent_tunnel                     — keepalive option
//	user_id, client_country_code, client_type, static_ip, expires_at
//	certificate_revoked, certificate_revoked_at, certificate_revoked_reason
//
// NOT synced (clone keeps its own re-homed identity / per-side state):
//
//	assigned_ip, assigned_ip_ipv6, assigned_ipv6   — re-homed onto the clone's own
//	                                                 pools: rehomeOpenVPNClone on the
//	                                                 initial twin, and
//	                                                 rehomeOpenVPNClientToTarget for
//	                                                 every client cloned afterwards.
//	                                                 Syncing them from the source would
//	                                                 drag the clone back onto the
//	                                                 source's subnet.
//	certificate_pem, private_key_encrypted          — agent-encrypted PKI per side
//	certificate_cn/serial/fingerprint/issued_at/expires_at — propagate via the
//	                                                 separate PKI-re-issue path
//	config_file, runtime stats, openvpn_*_id, *_address, byte counters — per side
//	interface_id, client_name, id                   — match-key / clone-side identity
//	created_at, updated_at, template_id             — timestamps / interface-scoped
//
// Guarded by IS DISTINCT FROM: returns true only when a field actually
// diverged. NULL-safe (text[] columns + nullable timestamps + nullable
// strings all handled by IS DISTINCT FROM). The error is returned, not
// swallowed, so a failing sync surfaces as last_sync_status != 'ok'.
func (g *Gateway) syncOpenVPNClientFields(ctx context.Context, db *sql.DB, srcClientID, cloneClientID int) (bool, error) {
	changed, err := repository.NewOpenVPNSQL(db).SyncClientFieldsToClone(ctx, srcClientID, cloneClientID)
	if err != nil {
		logger.Warning("[TwinAutosync] OpenVPN client field sync %d->%d failed: %v", srcClientID, cloneClientID, err)
		return false, err
	}
	return changed, nil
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
	ovRepo := repository.NewOpenVPNSQL(db)
	var sourceInterfaceID int
	var clientName, certPEM, privKeyEnc string
	var serial, fingerprint sql.NullString
	var issuedAt, expiresAt sql.NullTime
	err := ovRepo.GetClientCertPropagationDetailsRow(ctx, srcClientID).Scan(
		&sourceInterfaceID, &clientName, &certPEM, &privKeyEnc,
		&serial, &fingerprint, &issuedAt, &expiresAt,
	)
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
		err := ovRepo.FindClientIDByInterfaceAndNameRow(ctx, t.CloneInterfaceID, clientName).Scan(&cloneClientID)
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
		err = ovRepo.CopyClientCertColumns(ctx, certPEM, privKeyEnc, serial, fingerprint, issuedAt, expiresAt, cloneClientID)
		if err != nil {
			logger.Warning("[TwinCertPropagation] OpenVPN twin=%d clone UPDATE %d failed: %v", t.ID, cloneClientID, err)
			continue
		}
		logger.Info("[TwinCertPropagation] OpenVPN twin=%d: cert propagated src=%d -> clone=%d (client_name=%q, serial=%s)",
			t.ID, srcClientID, cloneClientID, clientName, serial.String)
	}
}

// propagateOpenVPNRevokeToTwins sends openvpn_revoke_cert to every clone
// agent matched to a twin of the source client's interface. The DB-side
// revoked flag is already synced by syncOpenVPNClientFields (v0.9.0.50)
// when the autosync field engine reconciles. The agent-side action —
// adding the cert to the agent's local revocation list — is the missing
// piece this helper covers, so the clone-side OpenVPN server actually
// stops accepting the revoked cert.
//
// Best-effort async: a failed propagation never fails the source-side
// revoke. Idempotent: re-issuing the same revoke command on the clone
// is a no-op on the agent.
func (g *Gateway) propagateOpenVPNRevokeToTwins(ctx context.Context, srcClientID int) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("[TwinCertPropagation] OpenVPN revoke propagate %d panicked: %v", srcClientID, r)
		}
	}()
	if g.dbManager == nil || srcClientID == 0 {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	ovRepo := repository.NewOpenVPNSQL(db)
	sourceInterfaceID, clientName, err := ovRepo.GetClientInterfaceIDAndName(ctx, srcClientID)
	if err != nil || clientName == "" {
		return
	}

	twins, err := listTwinsBySource(ctx, db, "openvpn", sourceInterfaceID)
	if err != nil || len(twins) == 0 {
		return
	}

	for _, t := range twins {
		// Look up clone interface name + agent_id for the revoke command.
		cloneIfaceName, cloneAgentID, err := ovRepo.GetInterfaceNameAndAgentByID(ctx, t.CloneInterfaceID)
		if err != nil {
			logger.Warning("[TwinCertPropagation] OpenVPN revoke twin=%d clone iface lookup failed: %v", t.ID, err)
			continue
		}
		agent := g.GetAgentByID(cloneAgentID)
		if agent == nil {
			logger.Warning("[TwinCertPropagation] OpenVPN revoke twin=%d clone agent %s not connected — will reconcile on next backstop tick once it returns", t.ID, cloneAgentID)
			continue
		}
		msg := GatewayMessage{
			Type:      "openvpn_revoke_cert",
			AgentID:   cloneAgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"interface_name": cloneIfaceName,
				"client_name":    clientName,
			},
		}
		if _, err := g.sendCommandWithTimeout(agent, msg, 30*time.Second); err != nil {
			logger.Warning("[TwinCertPropagation] OpenVPN revoke twin=%d clone agent %s revoke failed: %v", t.ID, cloneAgentID, err)
			continue
		}
		logger.Info("[TwinCertPropagation] OpenVPN twin=%d: revoke propagated for client_name=%q to clone agent=%s", t.ID, clientName, cloneAgentID)
	}
}

// propagateOpenVPNCRLToTwins triggers openvpn_update_crl on every clone
// agent whose interface(s) twin to a source interface using the given
// source CA. The CRL file on the clone agent's filesystem is regenerated
// to reflect the current revocation list, so the clone-side OpenVPN
// server enforces revocations even when no cert is presented (the agent
// builds the CRL from its own local revocation state, populated by the
// per-revoke openvpn_revoke_cert command above).
//
// Twin chain: source CA → source openvpn_interfaces using this CA → twin
// pairs → clone openvpn_interfaces → clone ca_id → clone CA name. Each
// distinct clone agent gets one openvpn_update_crl per clone CA.
func (g *Gateway) propagateOpenVPNCRLToTwins(ctx context.Context, srcCAID int) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("[TwinCertPropagation] OpenVPN CRL propagate %d panicked: %v", srcCAID, r)
		}
	}()
	if g.dbManager == nil || srcCAID == 0 {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	// Walk: source CA → source interfaces → twin → clone interfaces → clone CAs.
	rows, err := repository.NewOpenVPNSQL(db).EnumerateCloneCAsByTwinChainRows(ctx, srcCAID)
	if err != nil {
		logger.Warning("[TwinCertPropagation] OpenVPN CRL: clone-CA enumeration failed: %v", err)
		return
	}
	defer rows.Close()
	type cloneCA struct {
		caID    int
		agentID string
		name    string
	}
	var targets []cloneCA
	for rows.Next() {
		var c cloneCA
		if rows.Scan(&c.caID, &c.agentID, &c.name) == nil {
			targets = append(targets, c)
		}
	}
	if len(targets) == 0 {
		return
	}

	for _, c := range targets {
		agent := g.GetAgentByID(c.agentID)
		if agent == nil {
			logger.Warning("[TwinCertPropagation] OpenVPN CRL: clone agent %s not connected — clone CA %d will sync on next backstop tick", c.agentID, c.caID)
			continue
		}
		msg := GatewayMessage{
			Type:      "openvpn_update_crl",
			AgentID:   c.agentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"ca_name": c.name,
			},
		}
		if _, err := g.sendCommandWithTimeout(agent, msg, 30*time.Second); err != nil {
			logger.Warning("[TwinCertPropagation] OpenVPN CRL: clone agent %s update failed: %v", c.agentID, err)
			continue
		}
		logger.Info("[TwinCertPropagation] OpenVPN CRL: propagated to clone CA %d (agent=%s, name=%s) from source CA %d", c.caID, c.agentID, c.name, srcCAID)
	}
}

// propagateIPSecCertRevocationToTwins sets revoked=true on every clone-
// side ipsec_certificates row that mirrors a freshly-revoked source cert.
// Match key: certificate CN scoped to the matched clone CA (found via the
// twin chain: source cert.ca_id → source interfaces using that CA → twin
// → clone interfaces → clone.ca_id). IPSec has no agent-side CRL push
// command — strongSwan resolves revocation from the DB-driven cert state
// at swanctl reload time, so flipping the clone DB flag is sufficient.
//
// Used by both standalone HandleRevokeIPSecCertificate and by the
// regenerate flow (which revokes the old cert before issuing the new
// one). When called from regenerate, propagateIPSecCertRegenToTwins
// runs immediately after and adds the new cert on the clone — so the
// clone is never left with no valid cert.
func (g *Gateway) propagateIPSecCertRevocationToTwins(ctx context.Context, srcCertID int, reason string) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("[TwinCertPropagation] IPSec revoke propagate %d panicked: %v", srcCertID, r)
		}
	}()
	if g.dbManager == nil || srcCertID == 0 {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	ipsecRepo := repository.NewIPSecSQL(db)
	srcCAID, commonName, err := ipsecRepo.GetCertificateCAAndCN(ctx, srcCertID)
	if err != nil || commonName == "" {
		return
	}

	// Find clone CAs via twin chain.
	rows, err := ipsecRepo.EnumerateCloneCAIDsByTwinChainRows(ctx, srcCAID)
	if err != nil {
		logger.Warning("[TwinCertPropagation] IPSec revoke: clone-CA enumeration failed: %v", err)
		return
	}
	defer rows.Close()
	var cloneCAIDs []int
	for rows.Next() {
		var caID int
		if rows.Scan(&caID) == nil {
			cloneCAIDs = append(cloneCAIDs, caID)
		}
	}
	if len(cloneCAIDs) == 0 {
		return
	}

	for _, cloneCAID := range cloneCAIDs {
		n, err := ipsecRepo.RevokeCertsOnCloneCAByCN(ctx, cloneCAID, commonName, reason)
		if err != nil {
			logger.Warning("[TwinCertPropagation] IPSec revoke: clone CA %d cert %q UPDATE failed: %v", cloneCAID, commonName, err)
			continue
		}
		if n > 0 {
			logger.Info("[TwinCertPropagation] IPSec revoke: propagated CN=%q to clone CA %d (rows=%d, reason=%s)", commonName, cloneCAID, n, reason)
		}
	}
}

// propagateIPSecCertRegenToTwins fully propagates a freshly-issued IPSec
// cert to every clone CA across twin pairs. Because IPSec cert regen is
// "revoke old + issue new + repoint connection", a partial propagation
// would break the clone — the old cert would be revoked on the clone but
// no new cert would be there to replace it, so connections to the clone
// would fail.
//
// This helper does the full job:
//  1. Find clone CAs via twin chain (source CA → source interfaces → twin
//     → clone interfaces → clone.ca_id).
//  2. For each clone CA:
//     a. Look up the old clone-side cert by CN (the cert currently
//     revoked by propagateIPSecCertRevocationToTwins running just
//     before this in the regen handler).
//     b. INSERT a new clone-side cert row with the new cert PEM + key
//     (re-encrypted for the clone CA's agent), pointing at clone CA.
//     c. Repoint clone-side ipsec_connections.remote_cert_id from the
//     old clone cert to the new clone cert (matched by connection_name).
//     d. Deploy the new cert + key to the clone agent's filesystem via
//     deployIPSecCertToAgent.
//
// Crypto: source cert is signed by source CA private key. Clone CA cert
// and key are byte-identical to source's (cloned at initial twin time
// via cloneIPSecPKIForInterface), so the same cert PEM validates on the
// clone without re-issuance. Only the at-rest key envelope needs re-
// sealing for the clone agent (existing reEncryptIPSecKey helper).
func (g *Gateway) propagateIPSecCertRegenToTwins(ctx context.Context, srcNewCertID int) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("[TwinCertPropagation] IPSec regen propagate %d panicked: %v", srcNewCertID, r)
		}
	}()
	if g.dbManager == nil || srcNewCertID == 0 {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	ipsecRepo := repository.NewIPSecSQL(db)

	// Load the source-side NEW cert row.
	var srcCAID int
	var commonName, certType, certPEM, srcPrivKeyEnc, serial string
	var fingerprint sql.NullString
	var issuedAt, expiresAt sql.NullTime
	var srcCAAgentID string
	err := ipsecRepo.GetCertificateForRegenPropagationRow(ctx, srcNewCertID).Scan(
		&srcCAID, &commonName, &certType, &certPEM, &srcPrivKeyEnc, &serial,
		&fingerprint, &issuedAt, &expiresAt, &srcCAAgentID,
	)
	if err != nil || certPEM == "" {
		return
	}

	// Find clone CAs via twin chain.
	rows, err := ipsecRepo.EnumerateCloneCAsWithAgentByTwinChainRows(ctx, srcCAID)
	if err != nil {
		logger.Warning("[TwinCertPropagation] IPSec regen: clone-CA enumeration failed: %v", err)
		return
	}
	type cloneTarget struct {
		caID    int
		agentID string
	}
	var targets []cloneTarget
	for rows.Next() {
		var t cloneTarget
		if rows.Scan(&t.caID, &t.agentID) == nil {
			targets = append(targets, t)
		}
	}
	if err := rows.Close(); err != nil {
		logger.Warning("[TwinCertPropagation] IPSec regen: rows.Close failed: %v", err)
	}
	if len(targets) == 0 {
		return
	}

	for _, t := range targets {
		// Re-encrypt the private key for the clone agent. Source's at-rest
		// envelope may be agent-key-sealed; reEncryptIPSecKey is tolerant
		// (handles plaintext PEM, master-key, and agent-key envelopes via
		// decryptIPSecKey, then re-encrypts with the clone agent's key).
		cloneKey, kerr := g.reEncryptIPSecKey(srcCAAgentID, t.agentID, srcPrivKeyEnc)
		if kerr != nil {
			logger.Warning("[TwinCertPropagation] IPSec regen: clone CA %d key re-seal failed: %v", t.caID, kerr)
			continue
		}

		// Find the old clone-side cert (the one currently revoked by
		// the revocation propagation step running just before this).
		// We need its id so we can repoint connections from it.
		var oldCloneCertID sql.NullInt64
		_ = ipsecRepo.FindLastRevokedCloneCertRow(ctx, t.caID, commonName).Scan(&oldCloneCertID)

		// Insert the new clone-side cert row.
		var cloneCertID int
		err := ipsecRepo.InsertCloneCertificateRow(ctx,
			t.caID, commonName, certType, serial, certPEM, cloneKey,
			fingerprint, issuedAt, expiresAt,
		).Scan(&cloneCertID)
		if err != nil {
			logger.Warning("[TwinCertPropagation] IPSec regen: clone CA %d INSERT new cert failed: %v", t.caID, err)
			continue
		}

		// Repoint clone connections whose old remote_cert_id was the
		// previous clone-side cert. The autosync field engine already
		// matches connections by connection_name, but the explicit
		// repoint here ensures swanctl picks the new cert immediately
		// without waiting for the next reconcile.
		if oldCloneCertID.Valid {
			rn, repointErr := ipsecRepo.RepointConnectionsToCloneCert(ctx, cloneCertID, oldCloneCertID.Int64)
			if repointErr != nil {
				logger.Warning("[TwinCertPropagation] IPSec regen: clone CA %d repoint connections failed: %v", t.caID, repointErr)
			} else if rn > 0 {
				logger.Info("[TwinCertPropagation] IPSec regen: clone CA %d repointed %d connection(s) to new cert %d", t.caID, rn, cloneCertID)
			}
		}

		// Deploy the new cert + key to the clone agent. Fire-and-forget:
		// the agent retries on next sync if the push fails now (same
		// semantics as the source-side deploy in HandleRegenerateIPSecCertificate).
		// We need the plaintext key for deployment; decrypt the clone-
		// envelope value we just inserted.
		clonePlainKey, pkErr := g.decryptIPSecKey(t.agentID, cloneKey)
		if pkErr != nil {
			logger.Warning("[TwinCertPropagation] IPSec regen: clone CA %d key decrypt for deploy failed: %v", t.caID, pkErr)
			// Still continue — the DB row is in place; agent can fetch later.
		}
		if dpErr := g.deployIPSecCertToAgent(t.agentID, cloneCertID, commonName, certPEM, clonePlainKey); dpErr != nil {
			logger.Warning("[TwinCertPropagation] IPSec regen: clone CA %d agent deploy failed: %v", t.caID, dpErr)
			// Don't continue — DB state is correct; agent will pick up
			// on next reload or backstop tick.
		}
		logger.Info("[TwinCertPropagation] IPSec regen: propagated src_cert=%d -> clone CA %d new cert %d (CN=%q, agent=%s)", srcNewCertID, t.caID, cloneCertID, commonName, t.agentID)
	}
}
