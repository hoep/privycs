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
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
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
//
// The error is RETURNED, never swallowed into an empty slice. An empty result
// is a legitimate state (an interface with no peers yet) and the reconciler
// acts on it: every clone-side entity that pairs with nothing in the SOURCE
// list is clone-only, and on the backstop path clone-only entities are DELETED
// after delete_confirm_passes ticks. So a failed source enumeration that
// reported "no entities" would, after two backstop ticks, delete every entity
// on the clone — and then report last_sync_status='ok', because deleted>0 and
// nothing had failed. The caller must abort the reconcile instead.
func (g *Gateway) listTwinEntities(ctx context.Context, db *sql.DB, protocol string, interfaceID int) ([]twinEntity, error) {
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
		return nil, err
	}
	defer rows.Close()
	var out []twinEntity
	for rows.Next() {
		var e twinEntity
		if err := rows.Scan(&e.id, &e.name, &e.pub); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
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

	// A failed enumeration must NOT be reconciled as "the interface is empty":
	// an empty source list makes every clone entity clone-only, which the
	// backstop deletes after delete_confirm_passes ticks. Abort the tick and
	// report the failure instead of acting on a list we could not read.
	srcEnts, err := g.listTwinEntities(ctx, db, twin.Protocol, twin.SourceInterfaceID)
	if err != nil {
		logger.Warning("[TwinAutosync] twin=%d list %s entities of source interface %d failed: %v",
			twin.ID, twin.Protocol, twin.SourceInterfaceID, err)
		touchTwinSyncStatus(ctx, db, twin.ID, "error",
			fmt.Sprintf("list %s entities of source interface %d: %v", twin.Protocol, twin.SourceInterfaceID, err))
		return
	}
	cloneEnts, err := g.listTwinEntities(ctx, db, twin.Protocol, twin.CloneInterfaceID)
	if err != nil {
		logger.Warning("[TwinAutosync] twin=%d list %s entities of clone interface %d failed: %v",
			twin.ID, twin.Protocol, twin.CloneInterfaceID, err)
		touchTwinSyncStatus(ctx, db, twin.ID, "error",
			fmt.Sprintf("list %s entities of clone interface %d: %v", twin.Protocol, twin.CloneInterfaceID, err))
		return
	}

	added, synced, cloneOnly := 0, 0, 0
	// Failure counters (TIER 3B): real deploy/clone failures must surface as
	// last_sync_status='error'/'partial' instead of being masked as 'ok'.
	// firstErr keeps the first failure reason for the status detail string.
	addFailed, syncFailed, deployFailed := 0, 0, 0
	firstErr := ""
	// Track clone-side OpenVPN client IDs whose fields actually changed,
	// so the post-loop CCD-update sweep only touches what diverged.
	var openvpnSyncedCloneClientIDs []int
	// Same for IPSec: only a connection that actually diverged gets its
	// agent-side bypass/MARK rules re-installed after the clone re-deploy.
	var ipsecSyncedCloneConnIDs []int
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
			// executePeerSync is the SINGLE writer for a matched WG/AWG peer: it
			// re-homes the addressing, syncs every syncable peer column AND
			// reconciles the peer's peer_routing_rules row (the exit policy) in
			// the same pass — the rule sync is part of its plan, and its result is
			// folded into the response status. A second, separate routing-rule
			// call here would therefore rewrite the very same row a second time on
			// every tick, so there is none.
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
				ipsecSyncedCloneConnIDs = append(ipsecSyncedCloneConnIDs, match.id)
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

	// Interface-level reconcile. It runs ONCE per twin, after the entity loop,
	// for every protocol: the interface row and its child tables (hooks, pool
	// assignments, EAP users, push sets) are not per-entity state, and running
	// them inside the loop would issue N identical UPDATEs and N re-deploys.
	//
	// ifaceGaps carries the interface-level state the reconciler deliberately
	// REFUSES to overwrite (operator-curated WireGuard hooks). It is reported,
	// never repaired — see syncWireGuardInterfaceHooks.
	ifaceChanged, ifaceGaps, ifaceErr := g.syncTwinInterfaceLevel(ctx, db, twin, allowDelete)
	// The source was saved: redeploy the clone even if no field differs, so
	// it picks up what a regeneration brings (crl-verify, renewed CRL).
	if takeTwinRedeploy(twin.ID) {
		ifaceChanged = true
	}
	if ifaceErr != nil {
		logger.Warning("[TwinAutosync] twin=%d %s interface sync failed: %v", twin.ID, twin.Protocol, ifaceErr)
		syncFailed++
		if firstErr == "" {
			firstErr = fmt.Sprintf("%s iface sync %d->%d: %v",
				twin.Protocol, twin.SourceInterfaceID, twin.CloneInterfaceID, ifaceErr)
		}
	}

	changedCloneEntityIDs := openvpnSyncedCloneClientIDs
	if twin.Protocol == "ipsec" {
		changedCloneEntityIDs = ipsecSyncedCloneConnIDs
	}
	if err := g.applyTwinInterfaceChange(ctx, db, twin, ifaceChanged,
		added > 0 || synced > 0 || deleted > 0, cloneEnts, changedCloneEntityIDs); err != nil {
		logger.Warning("[TwinAutosync] twin=%d %s clone apply failed: %v", twin.ID, twin.Protocol, err)
		deployFailed++
		if firstErr == "" {
			firstErr = fmt.Sprintf("%s apply iface %d: %v", twin.Protocol, twin.CloneInterfaceID, err)
		}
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
	case len(ifaceGaps) > 0:
		// Not a failure and not repairable: the clone carries operator-curated
		// interface state the reconciler must not clobber. Surfaced as drift so
		// the twin view can show the gap instead of it being silently ignored.
		status = "drift"
		detail = strings.Join(ifaceGaps, "; ")
	}
	touchTwinSyncStatus(ctx, db, twin.ID, status, detail)
	logger.Info("[TwinAutosync] twin=%d (%s) reconciled: +%d added, %d synced, %d clone-only, %d deleted, %d awaiting-confirm (delete=%v)",
		twin.ID, twin.Protocol, added, synced, cloneOnly, deleted, awaitingConfirm, allowDelete)
}

// syncTwinInterfaceLevel reconciles everything that hangs off the INTERFACE row
// rather than off a single entity, for whichever protocol the twin uses. It
// reports changed=true only when a column that is rendered into the clone's
// agent config actually diverged — a converged twin must produce zero writes,
// zero agent commands and zero re-deploys, or the 40-second backstop turns into
// a redeploy storm on a live overlay.
//
// The second return value lists interface-level state the reconciler found
// diverged but deliberately did NOT touch (operator-curated WireGuard hooks).
// Those are gaps to report, not drift to repair.
func (g *Gateway) syncTwinInterfaceLevel(ctx context.Context, db *sql.DB, twin TwinLink, allowDelete bool) (bool, []string, error) {
	switch twin.Protocol {
	case "ipsec":
		changed, err := g.syncIPSecInterfaceFields(ctx, db, twin.SourceInterfaceID, twin.CloneInterfaceID, allowDelete)
		// Read-only classification of the same source secrets the sync just
		// looked at: an EAP credential whose plaintext cannot be recovered was
		// deliberately NOT written onto the clone (see syncIPSecEAPUsers), so it
		// is a reported gap, exactly like a hand-curated WireGuard hook.
		return changed, g.ipsecEAPSyncGaps(ctx, db, twin.SourceInterfaceID), err
	case "openvpn":
		changed, err := g.syncOpenVPNInterfaceFields(ctx, db, twin.SourceInterfaceID, twin.CloneInterfaceID)
		return changed, nil, err
	default: // wireguard / amneziawg
		return g.syncWireGuardInterfaceFields(ctx, db, twin.SourceInterfaceID, twin.CloneInterfaceID)
	}
}

// applyTwinInterfaceChange carries this reconcile's DB-side result to the clone
// agent. Each protocol has its own reach:
//
//   - WireGuard: the peers were already deployed by executePeerSync / the clone
//     path, so only an interface-column change still needs the .conf regenerated.
//   - OpenVPN: a DB-only interface change is overwritten by the agent's own
//     config-sync write-back within one cycle, so it MUST be re-applied. The CCD
//     payload embeds the interface-level push sets, which is why an interface
//     change re-CCDs every clone client and not only the diverged ones.
//   - IPSec: no incremental connection command exists — any add, delete, field
//     or interface change only reaches strongSwan via a full swanctl regenerate.
//
// entityChanged reports whether the entity loop added/synced/deleted anything.
func (g *Gateway) applyTwinInterfaceChange(ctx context.Context, db *sql.DB, twin TwinLink,
	ifaceChanged, entityChanged bool, cloneEnts []twinEntity, changedCloneEntityIDs []int) error {
	switch twin.Protocol {
	case "ipsec":
		if !ifaceChanged && !entityChanged {
			return nil
		}
		if err := g.deployIPSecInterfaceToAgent(ctx, twin.CloneInterfaceID); err != nil {
			return fmt.Errorf("ipsec clone re-deploy: %w", err)
		}
		logger.Info("[TwinAutosync] twin=%d IPSec clone interface %d re-deployed", twin.ID, twin.CloneInterfaceID)
		// bypass/excluded and routing-policy changes only become ip rules and
		// MARKs once the swanctl config is on disk — the same follow-up the
		// interface-create path performs after its initial deploy.
		for _, connID := range changedCloneEntityIDs {
			g.syncIPSecBypassNetworksToAgent(ctx, connID)
		}
		return nil

	case "openvpn":
		if !ifaceChanged {
			// Best-effort per client: a failed CCD update is logged inside
			// triggerExcludedNetworkCCDUpdate and must not abort the rest.
			for _, clientID := range changedCloneEntityIDs {
				_ = g.triggerExcludedNetworkCCDUpdate(ctx, clientID)
			}
			return nil
		}
		_, cloneAgentID, err := repository.NewOpenVPNSQL(db).GetInterfaceNameAndAgentByID(ctx, twin.CloneInterfaceID)
		if err != nil {
			return fmt.Errorf("read clone agent of openvpn interface %d: %w", twin.CloneInterfaceID, err)
		}
		if err := NewMigrationService(g).DeployOpenVPNToAgent(ctx, db, cloneAgentID, twin.CloneInterfaceID); err != nil {
			return fmt.Errorf("openvpn clone re-deploy: %w", err)
		}
		for _, c := range cloneEnts {
			_ = g.triggerExcludedNetworkCCDUpdate(ctx, c.id)
		}
		logger.Info("[TwinAutosync] twin=%d OpenVPN clone interface %d re-deployed, %d clone-clients re-CCD'd",
			twin.ID, twin.CloneInterfaceID, len(cloneEnts))
		return nil

	default: // wireguard / amneziawg
		if !ifaceChanged {
			return nil
		}
		cloneAgentID, err := repository.NewWireGuardSQL(db).GetInterfaceAgentID(ctx, twin.CloneInterfaceID)
		if err != nil {
			return fmt.Errorf("read clone agent of wireguard interface %d: %w", twin.CloneInterfaceID, err)
		}
		// Source and target agent are the same here: this is a re-deploy of the
		// clone in place, not a migration, so no key re-encryption is implied.
		if err := NewMigrationService(g).DeployWireguardToAgent(ctx, db, cloneAgentID, cloneAgentID, twin.CloneInterfaceID); err != nil {
			return fmt.Errorf("wireguard clone re-deploy: %w", err)
		}
		logger.Info("[TwinAutosync] twin=%d WireGuard clone interface %d re-deployed", twin.ID, twin.CloneInterfaceID)
		return nil
	}
}

// syncWireGuardInterfaceFields reconciles the WireGuard clone's interface row and
// its interface-scoped child state. Until now WireGuard had NO interface-level
// reconcile at all, so dns, mtu, fw_mark, the hooks, obfuscation and the
// role/mode pair drifted permanently once the twin existed.
//
// The returned flag is the CONF-relevant change only: the plain columns and the
// hooks are rendered into the clone's .conf, so they need a re-deploy. Pool
// assignments are gateway-side routing metadata (no agent artefact), and
// autostart applies itself through its own agent command — reporting either as
// "changed" would re-deploy the clone for nothing.
func (g *Gateway) syncWireGuardInterfaceFields(ctx context.Context, db *sql.DB, srcID, cloneID int) (bool, []string, error) {
	repo := repository.NewWireGuardSQL(db)
	fieldsChanged, err := repo.SyncInterfaceFieldsToClone(ctx, srcID, cloneID)
	if err != nil {
		return false, nil, fmt.Errorf("wireguard interface field sync %d->%d: %w", srcID, cloneID, err)
	}
	hooksChanged, hookGaps, err := g.syncWireGuardInterfaceHooks(ctx, db, srcID, cloneID)
	if err != nil {
		return fieldsChanged, hookGaps, err
	}
	confChanged := fieldsChanged || hooksChanged

	if _, err := repo.SyncInterfacePoolAssignmentsToClone(ctx, srcID, cloneID); err != nil {
		return confChanged, hookGaps, fmt.Errorf("wireguard pool-assignment sync %d->%d: %w", srcID, cloneID, err)
	}
	if _, err := g.syncWireGuardInterfaceAutostart(ctx, db, srcID, cloneID); err != nil {
		return confChanged, hookGaps, err
	}
	return confChanged, hookGaps, nil
}

// syncWireGuardInterfaceHooks SEEDS the clone's PreUp/PostUp/PreDown/PostDown
// from the source and otherwise LEAVES THEM ALONE.
//
// The expected value is the same remap the interface-create path performs: the
// source's hooks name the SOURCE interface device and the SOURCE subnets in their
// iptables/ip rules, so a verbatim copy would point the clone's NAT and forward
// rules at another host's device and network. The transform is therefore
// source-name -> clone-name plus source-prefix -> clone-prefix. PreUp gets the
// name remap only — the create path deliberately leaves its subnets alone, and two
// divergent remap rules would make the twin oscillate.
//
// WHY IT IS NOT AN OVERWRITE (this was a live-data defect):
// the clone's stored hooks are NOT, in general, a mechanical REPLACE() of the
// source's. Live production twins carry HAND-CURATED clone hooks that no
// name+subnet substitution can reproduce — a clone that forwards over a second
// uplink (eth1), that adds conntrack RELATED,ESTABLISHED accepts, that MASQUERADEs
// a /32 where the source MASQUERADEs a /24, or that adds ip6tables FORWARD rules
// the source does not have. Writing the derived value onto such a clone destroys
// hand-written production firewall and routing rules and re-deploys the interface.
//
// The rule, per hook column, is therefore:
//
//	clone == expected  -> converged, write it back unchanged (no-op)
//	clone is empty     -> a fresh clone needs its hooks: SEED the derived value
//	clone differs      -> the operator has customised it. KEEP the operator's
//	                      version, report it as a gap, and never touch it again.
//
// A customised hook is consequently a permanent, reported gap — never a silent
// clobber. This mirrors the standing rule that a routing-state reconciler must
// never auto-delete or auto-overwrite hand-made state. It also means a hook edit
// on the SOURCE does not propagate to an already-customised clone: the reconciler
// cannot tell "the source moved" from "the clone was hand-tuned", and a missing
// sync is a gap while a destructive sync is an outage.
//
// Because a diverged hook is written back as its own current value, the guarded
// UPDATE reports changed=false for it and the clone is not re-deployed.
func (g *Gateway) syncWireGuardInterfaceHooks(ctx context.Context, db *sql.DB, srcID, cloneID int) (bool, []string, error) {
	repo := repository.NewWireGuardSQL(db)
	var srcName, srcAddr, srcPreUp, srcPostUp, srcPreDown, srcPostDown string
	if err := repo.GetInterfaceHookSourceRow(ctx, srcID).Scan(
		&srcName, &srcAddr, &srcPreUp, &srcPostUp, &srcPreDown, &srcPostDown); err != nil {
		return false, nil, fmt.Errorf("read wireguard source hooks %d: %w", srcID, err)
	}
	var cloneName, cloneAddr, curPreUp, curPostUp, curPreDown, curPostDown string
	if err := repo.GetInterfaceHookSourceRow(ctx, cloneID).Scan(
		&cloneName, &cloneAddr, &curPreUp, &curPostUp, &curPreDown, &curPostDown); err != nil {
		return false, nil, fmt.Errorf("read wireguard clone hooks %d: %w", cloneID, err)
	}

	preUp := strings.ReplaceAll(srcPreUp, srcName, cloneName)
	postUp := strings.ReplaceAll(srcPostUp, srcName, cloneName)
	preDown := strings.ReplaceAll(srcPreDown, srcName, cloneName)
	postDown := strings.ReplaceAll(srcPostDown, srcName, cloneName)

	oldV4, newV4 := interfaceV4Prefix(srcAddr), interfaceV4Prefix(cloneAddr)
	if oldV4 != "" && newV4 != "" && oldV4 != newV4 {
		// The /24 CIDR form is replaced first: a bare prefix replace would turn
		// "10.100.110.0/24" into "10.101.110.0/24" anyway, but only the explicit
		// pair keeps this identical to the create path's REPLACE(REPLACE(...)).
		for _, h := range []*string{&postUp, &postDown, &preDown} {
			*h = strings.ReplaceAll(*h, oldV4+"0/24", newV4+"0/24")
			*h = strings.ReplaceAll(*h, oldV4, newV4)
		}
	}
	oldV6, newV6 := interfaceV6Prefix(srcAddr), interfaceV6Prefix(cloneAddr)
	if oldV6 != "" && newV6 != "" && oldV6 != newV6 {
		for _, h := range []*string{&postUp, &postDown, &preDown} {
			*h = strings.ReplaceAll(*h, oldV6, newV6)
		}
	}

	hooks := []struct {
		column   string
		expected string
		current  string
	}{
		{"pre_up", preUp, curPreUp},
		{"post_up", postUp, curPostUp},
		{"pre_down", preDown, curPreDown},
		{"post_down", postDown, curPostDown},
	}
	write := make([]string, len(hooks))
	var seeded, diverged []string
	for i, h := range hooks {
		switch {
		case h.current == h.expected:
			write[i] = h.current // converged — the guarded UPDATE sees no diff
		case strings.TrimSpace(h.current) == "":
			write[i] = h.expected // fresh clone: seed the source-derived hook
			seeded = append(seeded, h.column)
		default:
			write[i] = h.current // operator-curated: KEEP, never clobber
			diverged = append(diverged, h.column)
		}
	}

	var gaps []string
	if len(diverged) > 0 {
		gaps = append(gaps, fmt.Sprintf("clone interface %d hooks diverge from the source-derived value (%s) — operator's version left in place",
			cloneID, strings.Join(diverged, ", ")))
		logger.Info("[TwinAutosync] WireGuard clone interface %d: hook(s) %s diverge from the value derived from source %d; leaving the operator's version in place",
			cloneID, strings.Join(diverged, ", "), srcID)
	}

	changed, err := repo.SetInterfaceHooksIfChanged(ctx, cloneID, write[0], write[1], write[2], write[3])
	if err != nil {
		return false, gaps, fmt.Errorf("wireguard hook sync %d->%d: %w", srcID, cloneID, err)
	}
	if changed {
		logger.Info("[TwinAutosync] WireGuard clone interface %d hooks seeded from source %d (%s)",
			cloneID, srcID, strings.Join(seeded, ", "))
	}
	return changed, gaps, nil
}

// interfaceV4Prefix / interfaceV6Prefix pick one family out of a WireGuard
// interface's comma-separated Address list, which is how the create path reads
// it too (first component = IPv4, first colon-bearing component = IPv6).
func interfaceV4Prefix(address string) string {
	parts := strings.Split(address, ",")
	if len(parts) == 0 {
		return ""
	}
	return services.ExtractSubnetPrefix(strings.TrimSpace(parts[0]))
}

func interfaceV6Prefix(address string) string {
	for _, p := range strings.Split(address, ",") {
		if p = strings.TrimSpace(p); strings.Contains(p, ":") {
			return services.ExtractIPv6Prefix(p)
		}
	}
	return ""
}

// syncWireGuardInterfaceAutostart propagates the source's autostart INTENT to the
// clone via the agent, never by copying the column.
//
// autostart and systemd_enabled are re-asserted from the agent's systemd truth on
// every interface snapshot (reconcileSnapshotAutostart), so a column-only sync is
// reverted within one heartbeat and the reconciler would report changed=true —
// and re-deploy — forever. The command carries the CLONE's interface_name and the
// CLONE's obfuscation_enabled so the agent enables the right unit template
// (wg-quick@ vs awg-quick@); only after the agent confirms is the DB written.
//
// overlay_providers interfaces are skipped: their autostart is per-peer
// (overlay_autostart, carried by the peer sync), and set_interface_autostart has
// no systemd unit to act on there.
func (g *Gateway) syncWireGuardInterfaceAutostart(ctx context.Context, db *sql.DB, srcID, cloneID int) (bool, error) {
	repo := repository.NewWireGuardSQL(db)
	var srcAgentID, srcName, srcRole string
	var srcAutostart, srcSystemd, srcObfuscation bool
	if err := repo.GetInterfaceAutostartSyncRow(ctx, srcID).Scan(
		&srcAgentID, &srcName, &srcRole, &srcAutostart, &srcSystemd, &srcObfuscation); err != nil {
		return false, fmt.Errorf("read wireguard source autostart %d: %w", srcID, err)
	}
	var cloneAgentID, cloneName, cloneRole string
	var cloneAutostart, cloneSystemd, cloneObfuscation bool
	if err := repo.GetInterfaceAutostartSyncRow(ctx, cloneID).Scan(
		&cloneAgentID, &cloneName, &cloneRole, &cloneAutostart, &cloneSystemd, &cloneObfuscation); err != nil {
		return false, fmt.Errorf("read wireguard clone autostart %d: %w", cloneID, err)
	}
	if cloneRole == "overlay_providers" {
		return false, nil
	}
	// systemd_enabled is compared too: an autostart column that matches the source
	// while the agent's unit is NOT enabled is exactly the drift this closes.
	if srcAutostart == cloneAutostart && cloneAutostart == cloneSystemd {
		return false, nil
	}

	if _, err := g.SendCommandAndWait(cloneAgentID, "set_interface_autostart", map[string]interface{}{
		"interface_name":      cloneName,
		"autostart":           srcAutostart,
		"obfuscation_enabled": cloneObfuscation,
	}, 30*time.Second); err != nil {
		return false, fmt.Errorf("set autostart=%v on clone interface %d (agent %s): %w",
			srcAutostart, cloneID, cloneAgentID, err)
	}
	if err := repo.SetInterfaceAutostartState(ctx, cloneID, srcAutostart, srcAutostart); err != nil {
		return false, fmt.Errorf("record autostart state of clone interface %d: %w", cloneID, err)
	}
	logger.Info("[TwinAutosync] WireGuard clone interface %d autostart set to %v (agent %s)",
		cloneID, srcAutostart, cloneAgentID)
	return true, nil
}

// The matched WG/AWG peer's peer_routing_rules row is reconciled by
// executePeerSync (peer_sync_service.go), which calls
// WireGuardSQL.SyncPeerRoutingRuleToClone as part of its plan — the twin engine
// must not call it a second time per tick. Only the user-authored policy columns
// cross over there; the exit bindings (routing_provider_peer_id, openvpn_exit_id)
// are neither re-mapped nor copied, because an exit id is
// interface-scoped and the routing engine re-selects the clone's own exit.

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
	// The exit-selection policy lives in peer_routing_rules, not on the
	// connection row: autoCreateIPSecRoutingRule inherits the twin source's
	// policy when it CREATES the clone's rule, but a later policy change on the
	// source never reaches an already-created rule. Update-only — rule creation
	// and the live exit binding stay owned by the routing engine.
	ruleChanged, err := repo.SyncConnectionRoutingRuleToClone(ctx, srcConnID, cloneConnID)
	if err != nil {
		logger.Warning("[TwinAutosync] IPSec routing-rule sync %d->%d failed: %v", srcConnID, cloneConnID, err)
		return fieldsChanged || bypassChanged, err
	}
	return fieldsChanged || bypassChanged || ruleChanged, nil
}

// syncIPSecInterfaceFields copies the source IPSec interface's syncable
// crypto/timing config onto the clone interface row, and mirrors the
// interface-scoped EAP user table. Agent-, network- and PKI-specific columns
// (agent_id, interface_name, listen addrs, virtual_ip_pool, ca_id/local_cert_id,
// local_id) are deliberately NOT synced — the clone keeps its own re-homed
// identity. Guarded by IS DISTINCT FROM: returns true only when a field actually
// diverged.
//
// The error is returned rather than logged-and-dropped: a failing interface sync
// used to leave last_sync_status='ok' while the clone kept diverging.
//
// A credential the EAP sync REFUSED to write (its plaintext could not be
// recovered, so re-sealing it for the clone is impossible) is not an error and
// not a change: it is a gap, reported separately by ipsecEAPSyncGaps.
func (g *Gateway) syncIPSecInterfaceFields(ctx context.Context, db *sql.DB, srcID, cloneID int, allowDelete bool) (bool, error) {
	repo := repository.NewIPSecSQL(db)
	fieldsChanged, err := repo.SyncInterfaceFieldsToClone(ctx, srcID, cloneID)
	if err != nil {
		return false, fmt.Errorf("ipsec interface field sync %d->%d: %w", srcID, cloneID, err)
	}
	// EAP credentials are interface-scoped and only reach charon through the
	// interface re-deploy this changed flag triggers. A credential deleted on the
	// source has to stop authenticating against the twin, so the removal is real --
	// but it runs only under allowDelete (the backstop, after the confirm passes),
	// never on the event path, where one transient empty source read would wipe
	// every credential the clone has.
	eapChanged, err := g.syncIPSecEAPUsers(ctx, db, srcID, cloneID, allowDelete)
	if err != nil {
		return fieldsChanged, fmt.Errorf("ipsec eap-user sync %d->%d: %w", srcID, cloneID, err)
	}
	return fieldsChanged || eapChanged, nil
}

// ============================================================================
// IPSec EAP credentials — the re-seal seam
// ============================================================================
//
// SyncEAPUsersToCloneWithReseal takes a repository.SecretResealer so the caller
// (the only layer that owns the crypto) decides what ciphertext the CLONE stores.
// Both production callers used to pass nil, i.e. the SOURCE row's stored blob was
// copied VERBATIM onto a clone that lives on a different agent. That seam was
// therefore dead, and a copied blob that the clone cannot open does not error —
// it silently authenticates nobody.
//
// WHAT THE CLONE MUST BE ABLE TO OPEN — and who "the clone" is here:
// ipsec_eap_users.password_encrypted is NOT agent-bound key material. It is a
// MASTER-key field-encryption column (EncryptedString): the create API writes it
// with EncryptedString.Value() -> AgentKeyManager.EncryptKey (master key), the
// encryption backfill lists it in masterKeyEncryptedColumns, and the ONLY reader
// of the secret — getIPSecEAPUsers, which builds the eap_users block of the
// ipsec_start_interface payload — reads it through EncryptedString.Scan, whose
// tolerant decrypt tries the MASTER key and NOTHING else. The agent never
// decrypts anything: buildIPSecStartPayload sends the PLAINTEXT password, and
// cmd/agent writes it straight into swanctl's eap secret.
//
// Consequently the value written onto the clone must be openable BY THE GATEWAY
// WITH THE MASTER KEY. An agent-key envelope (EncryptWithAgentKey) is opened by
// no reader in this path at all: EncryptedString.Scan fails, passes the raw
// base64 through verbatim, and strongSwan is handed a base64 blob as the EAP
// secret — every EAP-MSCHAPv2 login fails with "credentials invalid".
//
// So the re-seal this seam needs is: recover the plaintext with the tolerant
// accessor (master envelope, or an agent-key envelope left behind by an older
// clone, or legacy plaintext), then seal it the way the column's OWN write path
// seals it — with the master key. That is what makes the clone's row openable,
// and it also normalises a source blob that is itself agent-key sealed.
//
// REFUSAL: if the plaintext cannot be recovered, the sync writes NOTHING. The
// clone keeps its existing password, a Warning is logged and the condition is
// returned as a gap for the twin view / Gap Analyzer. Writing an un-openable
// secret is strictly worse than not syncing it.
//
// STORM SAFETY: the seam is only invoked for a username the clone lacks (add) or
// whose source row is newer than the clone's (restamp) — both marker-driven, both
// stamping the clone updated_at = now(), so a converged twin performs zero writes
// even though a fresh seal of the same plaintext is never byte-equal to the old
// one. No ciphertext is ever compared.
func (g *Gateway) syncIPSecEAPUsers(ctx context.Context, db *sql.DB, srcID, cloneID int, allowDelete bool) (bool, error) {
	repo := repository.NewIPSecSQL(db)
	srcAgentID, err := ipsecInterfaceAgentID(ctx, db, srcID)
	if err != nil {
		return false, fmt.Errorf("read agent of ipsec interface %d: %w", srcID, err)
	}
	cloneAgentID, err := ipsecInterfaceAgentID(ctx, db, cloneID)
	if err != nil {
		return false, fmt.Errorf("read agent of ipsec interface %d: %w", cloneID, err)
	}

	// Repair pass first: a clone row that ALREADY holds an un-openable secret is
	// invisible to the marker diff (its updated_at is newer than the source's, so
	// nothing would ever rewrite it). See repairCloneEAPSecrets.
	repaired, err := g.repairCloneEAPSecrets(ctx, db, cloneID, cloneAgentID, srcAgentID)
	if err != nil {
		return false, err
	}

	// Pre-compute the value the seam will write for every SOURCE secret. Doing it
	// up front is what makes refusal possible: the seam itself cannot decline a
	// write, so a secret we cannot re-seal must stop the EAP sync BEFORE the
	// repository starts writing.
	resealed, gaps, err := g.resealSourceEAPSecrets(ctx, db, srcID, srcAgentID)
	if err != nil {
		return repaired, err
	}
	if len(gaps) > 0 {
		// Do not write the table at all this tick: the clone keeps its current
		// credentials rather than receiving one it can never open. The condition
		// is reported by ipsecEAPSyncGaps, which classifies the same rows.
		for _, gap := range gaps {
			logger.Warning("[TwinAutosync] IPSec twin %d->%d: EAP sync SKIPPED — %s (writing a secret the deploy path cannot open would authenticate nobody)",
				srcID, cloneID, gap)
		}
		return repaired, nil
	}

	changed, err := repo.SyncEAPUsersToCloneWithReseal(ctx, srcID, cloneID,
		func(stored string) string {
			if v, ok := resealed[stored]; ok {
				return v
			}
			return stored // source row appeared after the pre-compute: copy as-is
		}, allowDelete)
	if err != nil {
		return repaired, err
	}
	if changed {
		logger.Info("[TwinAutosync] IPSec clone interface %d: EAP credentials reconciled from source %d (secrets re-sealed for the clone)",
			cloneID, srcID)
	}
	return repaired || changed, nil
}

// ipsecEAPSyncGaps reports the source EAP credentials the sync refused to write.
// Read-only: it classifies exactly the rows resealSourceEAPSecrets classifies, so
// what it reports is what the sync skipped. In steady state (every secret
// re-sealable) it returns nil and the twin's status is unaffected.
func (g *Gateway) ipsecEAPSyncGaps(ctx context.Context, db *sql.DB, srcID int) []string {
	srcAgentID, err := ipsecInterfaceAgentID(ctx, db, srcID)
	if err != nil {
		return nil
	}
	_, gaps, err := g.resealSourceEAPSecrets(ctx, db, srcID, srcAgentID)
	if err != nil {
		return nil
	}
	return gaps
}

// resealSourceEAPSecrets maps every DISTINCT stored source secret to the value the
// clone must hold for it. The map is keyed by the stored blob because that is
// exactly what repository.SecretResealer receives.
//
// A secret whose plaintext cannot be recovered produces NO map entry and a gap
// string instead — the caller then skips the whole EAP sync.
func (g *Gateway) resealSourceEAPSecrets(ctx context.Context, db *sql.DB, srcID int, srcAgentID string) (map[string]string, []string, error) {
	rows, err := repository.NewIPSecSQL(db).ListEAPUserSecretsRows(ctx, srcID)
	if err != nil {
		return nil, nil, fmt.Errorf("list eap secrets of ipsec interface %d: %w", srcID, err)
	}
	defer func() { _ = rows.Close() }()

	out := map[string]string{}
	var gaps []string
	for rows.Next() {
		var id int
		var stored string
		if err := rows.Scan(&id, &stored); err != nil {
			return nil, nil, fmt.Errorf("scan eap secret of ipsec interface %d: %w", srcID, err)
		}
		if _, done := out[stored]; done {
			continue
		}
		value, ok := g.resealEAPSecretForClone(srcAgentID, stored)
		if !ok {
			// Reported (and logged) by the caller: this pass is also run
			// read-only by ipsecEAPSyncGaps, which must not log twice.
			gaps = append(gaps, fmt.Sprintf("EAP credential (user id %d) of source interface %d could not be re-sealed for the clone — clone credentials left untouched",
				id, srcID))
			continue
		}
		out[stored] = value
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("read eap secrets of ipsec interface %d: %w", srcID, err)
	}
	return out, gaps, nil
}

// resealEAPSecretForClone turns one stored source secret into the value the clone
// must store: the same plaintext, sealed with the MASTER key — the one envelope
// the deploy-time reader (EncryptedString.Scan) can open, on any agent.
//
// ok=false means the plaintext could not be recovered or could not be re-sealed.
// The caller must then write nothing.
func (g *Gateway) resealEAPSecretForClone(srcAgentID, stored string) (string, bool) {
	if stored == "" || g.agentKeyManager == nil {
		// No secret, or no crypto wired (early boot / tests): a verbatim copy is
		// exactly what the reader sees on the source side too.
		return stored, true
	}
	plain, recovered := g.recoverEAPSecret(srcAgentID, stored)
	if !recovered {
		// No key in the system opens it, so it is not an envelope: legacy
		// plaintext. EncryptedString.Scan passes it through verbatim on BOTH
		// sides, so copying it reproduces the source's behaviour exactly.
		return stored, true
	}
	sealed, err := g.agentKeyManager.EncryptKey(plain)
	if err != nil {
		return "", false
	}
	return sealed, true
}

// recoverEAPSecret returns the plaintext behind a stored EAP secret. It mirrors
// the tolerant accessor in key_material.go, with the master key tried FIRST
// because that is the envelope this column is written with; an agent-key envelope
// (produced by the cross-agent create path) is opened next, so an older clone's
// secret can still be recovered and normalised.
func (g *Gateway) recoverEAPSecret(agentID, stored string) (string, bool) {
	km := g.agentKeyManager
	if km == nil || stored == "" {
		return "", false
	}
	if plain, err := km.decryptKey(stored); err == nil {
		return plain, true
	}
	if agentID != "" && km.getDB != nil && km.getDB() != nil {
		if plain, err := km.DecryptWithAnyAgentKey(agentID, stored); err == nil {
			return plain, true
		}
	}
	return "", false
}

// repairCloneEAPSecrets re-seals a clone credential that is provably UN-OPENABLE
// by the deploy-time reader.
//
// This is live damage, not a hypothetical: the cross-agent create path
// (reEncryptIPSecConnectionSecretsForAgent) hands ipsec_eap_users.password_encrypted
// through reEncryptKeyMaterial, which converts the column's master-key envelope
// into an AGENT-KEY envelope for the clone's agent. Nothing in the EAP read path
// opens an agent-key envelope — EncryptedString.Scan is master-only — so charon
// on those clones receives a base64 blob as the EAP secret.
//
// The marker diff can never fix this: the clone's row is NEWER than the source's,
// so it is neither added nor restamped. Hence this content-level pass.
//
// It only fires on an unambiguous defect — the master key fails AND an agent key
// succeeds, i.e. the value IS an envelope and it is the wrong kind. The plaintext
// is then taken from the CLONE's own blob (never from the source), so the stored
// password is preserved exactly; only the envelope changes. Anything else — a
// master envelope, or legacy plaintext that no key opens — is left untouched.
//
// STORM SAFETY: after the repair the value opens with the master key, so the
// condition is false forever after. Steady state is two SELECTs and zero writes.
// updated_at is deliberately not touched, so the marker semantics of the
// source->clone diff are unaffected.
func (g *Gateway) repairCloneEAPSecrets(ctx context.Context, db *sql.DB, cloneID int, cloneAgentID, srcAgentID string) (bool, error) {
	km := g.agentKeyManager
	if km == nil || km.getDB == nil || km.getDB() == nil {
		return false, nil // no crypto wired: nothing can be classified, so nothing is touched
	}
	repo := repository.NewIPSecSQL(db)
	rows, err := repo.ListEAPUserSecretsRows(ctx, cloneID)
	if err != nil {
		return false, fmt.Errorf("list eap secrets of ipsec clone interface %d: %w", cloneID, err)
	}
	type brokenSecret struct {
		id    int
		plain string
	}
	var broken []brokenSecret
	for rows.Next() {
		var id int
		var stored string
		if err := rows.Scan(&id, &stored); err != nil {
			_ = rows.Close()
			return false, fmt.Errorf("scan eap secret of ipsec clone interface %d: %w", cloneID, err)
		}
		if stored == "" {
			continue
		}
		if _, err := km.decryptKey(stored); err == nil {
			continue // master-openable: the reader can use it
		}
		// Not a master envelope. Only an AGENT-key envelope is a proven defect;
		// try the clone's own agent first, then the source's (a verbatim copy of a
		// source-sealed blob). Anything neither opens is legacy plaintext, which
		// the reader passes through — leave it alone.
		plain, ok := "", false
		for _, agentID := range []string{cloneAgentID, srcAgentID} {
			if agentID == "" {
				continue
			}
			if p, derr := km.DecryptWithAnyAgentKey(agentID, stored); derr == nil {
				plain, ok = p, true
				break
			}
		}
		if !ok {
			continue
		}
		broken = append(broken, brokenSecret{id: id, plain: plain})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return false, fmt.Errorf("read eap secrets of ipsec clone interface %d: %w", cloneID, err)
	}
	_ = rows.Close()

	changed := false
	for _, b := range broken {
		sealed, err := km.EncryptKey(b.plain)
		if err != nil {
			logger.Warning("[TwinAutosync] IPSec clone interface %d: EAP secret of user %d is agent-key sealed and could not be re-sealed for the reader: %v",
				cloneID, b.id, err)
			continue
		}
		if err := repo.SetEAPUserEncryptedPassword(ctx, b.id, sealed); err != nil {
			return changed, fmt.Errorf("re-seal eap secret %d of ipsec clone interface %d: %w", b.id, cloneID, err)
		}
		changed = true
		logger.Info("[TwinAutosync] IPSec clone interface %d: EAP secret of user %d was agent-key sealed (unreadable by the deploy path, so EAP could never succeed) — re-sealed with the same password so the clone can authenticate again",
			cloneID, b.id)
	}
	return changed, nil
}

// ipsecInterfaceAgentID reads the agent an IPSec interface is deployed on. The
// EAP re-seal needs both sides' agent ids to open an envelope left behind by an
// older cross-agent clone.
func ipsecInterfaceAgentID(ctx context.Context, db *sql.DB, interfaceID int) (string, error) {
	var agentID string
	err := db.QueryRowContext(ctx,
		`SELECT agent_id FROM ipsec_interfaces WHERE id = $1`, interfaceID).Scan(&agentID)
	return agentID, err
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
//	push_routes, iroute                   — split-tunnel overrides
//	push_reset, ifconfig_push_netmask     — option flags
//	persistent_tunnel                     — keepalive option
//	user_id, client_country_code, client_type, expires_at
//	certificate_revoked, certificate_revoked_at, certificate_revoked_reason
//	static_ip, ccd_config                 — address-bearing: RE-HOMED onto the
//	                                        clone's subnet, never copied verbatim
//	peer_bypass_networks, peer_routing_rules — child tables (see below)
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
//	interface_id, id                                — clone-side identity
//	created_at, updated_at, template_id             — timestamps / interface-scoped
//
// Guarded by IS DISTINCT FROM: returns true only when a field actually
// diverged. NULL-safe (text[] columns + nullable timestamps + nullable
// strings all handled by IS DISTINCT FROM). The error is returned, not
// swallowed, so a failing sync surfaces as last_sync_status != 'ok'.
func (g *Gateway) syncOpenVPNClientFields(ctx context.Context, db *sql.DB, srcClientID, cloneClientID int) (bool, error) {
	repo := repository.NewOpenVPNSQL(db)
	fieldsChanged, err := repo.SyncClientFieldsToClone(ctx, srcClientID, cloneClientID)
	if err != nil {
		logger.Warning("[TwinAutosync] OpenVPN client field sync %d->%d failed: %v", srcClientID, cloneClientID, err)
		return false, err
	}
	cloneInterfaceID, _, err := repo.GetClientInterfaceIDAndName(ctx, cloneClientID)
	if err != nil {
		return fieldsChanged, fmt.Errorf("read clone interface of openvpn client %d: %w", cloneClientID, err)
	}
	rehomedChanged, err := g.syncOpenVPNClientRehomedFields(ctx, db, srcClientID, cloneClientID, cloneInterfaceID)
	if err != nil {
		return fieldsChanged, err
	}
	// peer_bypass_networks is what turns into the client's CCD route set. It was
	// copied at clone time and never reconciled, so a bypass/excluded edit on a
	// twinned client stayed on the source and stale clone rows were never removed.
	bypassChanged, err := repo.SyncBypassNetworksToClone(ctx, srcClientID, cloneClientID)
	if err != nil {
		logger.Warning("[TwinAutosync] OpenVPN bypass/excluded sync %d->%d failed: %v", srcClientID, cloneClientID, err)
		return fieldsChanged || rehomedChanged, err
	}
	// Upsert-only: the clone's exit BINDING (openvpn_exit_id,
	// routing_provider_peer_id) is a per-agent selection result and is neither
	// copied nor re-mapped — an exit id from the source names a row that does not
	// exist on the clone's agent.
	ruleChanged, err := repo.SyncRoutingRuleToClone(ctx, srcClientID, cloneClientID, cloneInterfaceID)
	if err != nil {
		logger.Warning("[TwinAutosync] OpenVPN routing-rule sync %d->%d failed: %v", srcClientID, cloneClientID, err)
		return fieldsChanged || rehomedChanged || bypassChanged, err
	}
	return fieldsChanged || rehomedChanged || bypassChanged || ruleChanged, nil
}

// syncOpenVPNClientRehomedFields reconciles the two address-bearing per-client
// text fields (static_ip, ccd_config) that must NOT be copied verbatim: both
// carry addresses out of the SOURCE interface's pool, while the clone serves its
// own subnet. It applies the same rebase rehomeOpenVPNClientToTarget performs at
// clone time, so the value written is what the clone already holds when nothing
// diverged — the guarded UPDATE then reports changed=false and no CCD is rewritten.
//
// Best-effort, exactly like the clone path: when an interface has no network of a
// family, or the address does not sit inside the source pool, the source value is
// carried unchanged rather than dropped — stripping a client's static IP is worse
// than leaving it where it was.
func (g *Gateway) syncOpenVPNClientRehomedFields(ctx context.Context, db *sql.DB,
	srcClientID, cloneClientID, cloneInterfaceID int) (bool, error) {
	var srcInterfaceID int
	var staticIP, ccdConfig sql.NullString
	if err := db.QueryRowContext(ctx,
		`SELECT interface_id, static_ip, ccd_config FROM openvpn_clients WHERE id = $1`,
		srcClientID).Scan(&srcInterfaceID, &staticIP, &ccdConfig); err != nil {
		return false, fmt.Errorf("read source openvpn client %d re-homed fields: %w", srcClientID, err)
	}

	if srcInterfaceID != cloneInterfaceID {
		srcV4, srcV6, err := loadOpenVPNInterfaceNetworks(ctx, db, srcInterfaceID)
		if err != nil {
			return false, fmt.Errorf("read source openvpn interface %d networks: %w", srcInterfaceID, err)
		}
		dstV4, dstV6, err := loadOpenVPNInterfaceNetworks(ctx, db, cloneInterfaceID)
		if err != nil {
			return false, fmt.Errorf("read clone openvpn interface %d networks: %w", cloneInterfaceID, err)
		}
		for _, fam := range []struct{ src, dst, label string }{
			{srcV4, dstV4, "IPv4"},
			{srcV6, dstV6, "IPv6"},
		} {
			if fam.src == "" || fam.dst == "" || fam.src == fam.dst {
				continue
			}
			if ccdConfig.Valid {
				ccdConfig.String = rebaseAddrsInText(ccdConfig.String, fam.src, fam.dst)
			}
			if !staticIP.Valid || staticIP.String == "" {
				continue
			}
			moved := rebaseAddr(staticIP.String, fam.src, fam.dst)
			if moved == "" {
				logger.Warning("[TwinAutosync] OpenVPN client %d: %s static_ip %s is outside the source network %s — carried verbatim",
					srcClientID, fam.label, staticIP.String, fam.src)
				continue
			}
			staticIP.String = moved
		}
	}

	changed, err := repository.NewOpenVPNSQL(db).SetClientRehomedFields(ctx, cloneClientID, staticIP, ccdConfig)
	if err != nil {
		return false, fmt.Errorf("openvpn re-homed field sync %d->%d: %w", srcClientID, cloneClientID, err)
	}
	return changed, nil
}

// syncOpenVPNInterfaceFields reconciles the clone's openvpn_interfaces row, its
// agent-DNS-normalized push sets and its exit-pool assignments.
//
// The returned flag is the AGENT-relevant change only: the interface columns and
// the push sets are rendered into the clone's server conf and its clients' CCDs,
// so they require a re-apply. Pool assignments are gateway-side routing metadata
// with no agent artefact — reporting them as changed would re-deploy (and thus
// restart) the clone's OpenVPN server for nothing.
func (g *Gateway) syncOpenVPNInterfaceFields(ctx context.Context, db *sql.DB, srcID, cloneID int) (bool, error) {
	repo := repository.NewOpenVPNSQL(db)
	fieldsChanged, err := repo.SyncInterfaceFieldsToClone(ctx, srcID, cloneID)
	if err != nil {
		return false, fmt.Errorf("openvpn interface field sync %d->%d: %w", srcID, cloneID, err)
	}
	pushChanged, err := g.syncOpenVPNInterfacePushSets(ctx, db, srcID, cloneID)
	if err != nil {
		return fieldsChanged, err
	}
	agentChanged := fieldsChanged || pushChanged

	if _, err := repo.SyncPoolAssignmentsToClone(ctx, srcID, cloneID); err != nil {
		return agentChanged, fmt.Errorf("openvpn pool-assignment sync %d->%d: %w", srcID, cloneID, err)
	}
	return agentChanged, nil
}

// syncOpenVPNInterfacePushSets reconciles push_dns / push_routes ADDITIVELY: it
// may add a resolver (and its generated host route) to the clone, it may move the
// clone agent's own resolver to the front, but it NEVER removes an entry the clone
// already pushes.
//
// Neither set can be compared verbatim: the gateway prepends the OWNING agent's
// resolver (resolveOpenVPNPushDNS), the agent's generator emits a matching /32
// (v4) or /128 (v6) host route for it, and the agent's config-sync writes both
// back into these columns. Source and clone therefore differ by construction, and
// a verbatim sync would flip the clone back on every tick while the agent flipped
// it forward again — a permanent redeploy loop.
//
// WHY IT IS ADDITIVE (this was a live-data defect):
// the previous normalisation rebuilt the clone's list as "clone agent's resolver +
// the source's list with BOTH agents' resolvers stripped". On a live twin whose
// clone legitimately pushes its own agent's resolver AND the shared one (the clone
// path copies the source's list, then the clone agent's resolver is prepended),
// that computation DELETES the shared resolver — it removes a working resolver
// from a production OpenVPN interface and restarts the server to do it.
//
// The gateway cannot distinguish "the operator authored this resolver" from "this
// is the source agent's resolver, carried over at clone time": both are just an
// address in the source's push_dns. So it must not remove either. What it can do
// safely is ensure the clone's OWN resolver is present and first, keep everything
// the clone already pushes, and append source entries the clone does not have yet.
//
// Steady state is a genuine no-op: the merged value of a converged clone is
// byte-identical to what the clone already stores (proven against all live
// OpenVPN twins), so SetInterfacePushSets reports changed=false, no re-deploy is
// issued and the server is not restarted. The result is also the fixed point of
// resolveOpenVPNPushDNS ("agent resolver first, then the explicit entries"), so
// the agent's config-sync write-back reproduces it instead of fighting it.
//
// The cost is a gap, not an outage: a resolver REMOVED on the source stays on the
// clone. That is the deliberate trade — a missing sync is a gap, a destructive
// sync is an outage.
func (g *Gateway) syncOpenVPNInterfacePushSets(ctx context.Context, db *sql.DB, srcID, cloneID int) (bool, error) {
	repo := repository.NewOpenVPNSQL(db)
	srcDNS, srcRoutes, srcAgentID, err := repo.GetInterfacePushSets(ctx, srcID)
	if err != nil {
		return false, fmt.Errorf("read source openvpn push sets %d: %w", srcID, err)
	}
	cloneDNS, cloneRoutes, cloneAgentID, err := repo.GetInterfacePushSets(ctx, cloneID)
	if err != nil {
		return false, fmt.Errorf("read clone openvpn push sets %d: %w", cloneID, err)
	}
	srcAgentDNS, err := agentPrimaryDNS(ctx, db, srcAgentID)
	if err != nil {
		return false, fmt.Errorf("read dns of agent %s: %w", srcAgentID, err)
	}
	cloneAgentDNS, err := agentPrimaryDNS(ctx, db, cloneAgentID)
	if err != nil {
		return false, fmt.Errorf("read dns of agent %s: %w", cloneAgentID, err)
	}

	expectedDNS := mergedPushDNS(srcDNS, cloneDNS, srcAgentDNS, cloneAgentDNS)
	expectedRoutes := mergedPushRoutes(srcRoutes, cloneRoutes, srcAgentDNS, cloneAgentDNS)
	if pushSetsEqual(expectedDNS, cloneDNS) && pushSetsEqual(expectedRoutes, cloneRoutes) {
		return false, nil
	}
	changed, err := repo.SetInterfacePushSets(ctx, cloneID, expectedDNS, expectedRoutes)
	if err != nil {
		return false, fmt.Errorf("openvpn push-set sync %d->%d: %w", srcID, cloneID, err)
	}
	return changed, nil
}

// agentPrimaryDNS returns an agent's own resolver (agent_configurations.
// dns_ipv4_primary), empty when the agent runs no CoreDNS.
func agentPrimaryDNS(ctx context.Context, db *sql.DB, agentID string) (string, error) {
	dns, err := repository.NewAgentSQL(db).GetDNSIPv4Primary(ctx, agentID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !dns.Valid {
		return "", nil
	}
	return strings.TrimSpace(dns.String), nil
}

// mergedPushDNS builds the clone's push_dns as an ADDITIVE merge. It is the only
// place that decides what a twinned OpenVPN interface pushes as resolvers, so its
// three invariants are the safety contract of the whole push-set sync:
//
//  1. NON-DESTRUCTIVE — every entry the clone already pushes survives. The clone
//     agent's resolver, the shared resolver it inherited at clone time and any
//     operator addition all stay. Nothing this function returns is ever shorter in
//     content than what went in.
//  2. THE CLONE AGENT'S OWN RESOLVER COMES FIRST — that is the order
//     resolveOpenVPNPushDNS and the agent's config-sync write-back produce, so the
//     merged value is their fixed point and the two cannot fight each other.
//  3. SOURCE ENTRIES ARE APPENDED, NOT SUBSTITUTED — a resolver the operator adds
//     on the source reaches the clone. The source AGENT's own resolver is skipped
//     as an artefact of the source's own prepend, but only when the clone has a
//     resolver of its own to use instead: a clone whose agent runs no CoreDNS
//     keeps/receives the source's, because substituting an empty resolver would
//     leave that clone's clients with no DNS at all.
//
// Consequence: a converged clone merges to exactly what it already stores, so the
// guarded UPDATE writes nothing and the OpenVPN server is not restarted.
func mergedPushDNS(srcDNS, cloneDNS []string, srcAgentDNS, cloneAgentDNS string) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(v string) {
		if v == "" || seen[v] {
			return
		}
		seen[v] = true
		out = append(out, v)
	}
	add(cloneAgentDNS)           // invariant 2 (no-op when the clone agent has none)
	for _, d := range cloneDNS { // invariant 1: never drop what the clone pushes
		add(d)
	}
	for _, d := range srcDNS { // invariant 3
		if cloneAgentDNS != "" && d == srcAgentDNS {
			continue // source-side prepend artefact; the clone has its own
		}
		add(d)
	}
	return out
}

// mergedPushRoutes does the same for the /32 (v4) and /128 (v6) host routes the
// agent's template emits per pushed resolver. Same three invariants: the clone's
// existing routes are never dropped, the clone agent's own generated route comes
// first, and the source's routes are appended — minus the route generated for the
// SOURCE agent's resolver, and only when the clone has a resolver of its own (so
// the route set stays in step with mergedPushDNS above).
func mergedPushRoutes(srcRoutes, cloneRoutes []string, srcAgentDNS, cloneAgentDNS string) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(v string) {
		if v == "" || seen[v] {
			return
		}
		seen[v] = true
		out = append(out, v)
	}
	for _, r := range dnsHostRouteForms(cloneAgentDNS) {
		add(r)
	}
	for _, r := range cloneRoutes {
		add(r)
	}
	srcGenerated := map[string]bool{}
	if cloneAgentDNS != "" {
		for _, r := range dnsHostRouteForms(srcAgentDNS) {
			srcGenerated[r] = true
		}
	}
	for _, r := range srcRoutes {
		if srcGenerated[r] {
			continue
		}
		add(r)
	}
	return out
}

// dnsHostRouteForms renders the push_routes entries the agent's config generator
// emits for one resolver (openvpn_config_generator.go).
func dnsHostRouteForms(dns string) []string {
	if dns == "" {
		return nil
	}
	if strings.Contains(dns, ":") {
		return []string{dns + "/128 vpn_gateway"}
	}
	return []string{dns + " 255.255.255.255 vpn_gateway"}
}

// pushSetsEqual compares two push sets order-sensitively: the order IS the
// resolver priority the client applies, so a reordering is a real change.
func pushSetsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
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
//
// With blockOld the certificate each clone had stops working there; otherwise
// it stays valid until it expires (automatic renewal).
func (g *Gateway) propagateOpenVPNClientCertToTwins(ctx context.Context, srcClientID int, blockOld bool) {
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

		var before *OpenVPNClient
		if blockOld {
			if before, err = NewOpenVPNClientsRepository(db).GetByID(ctx, cloneClientID); err != nil {
				logger.Warning("[TwinCertPropagation] OpenVPN twin=%d: clone client %d not readable, skipped: %v", t.ID, cloneClientID, err)
				continue
			}
		} else if err := repository.NewCertificateRenewalSQL(db).CopyPreviousOpenVPNCertificate(ctx, srcClientID, cloneClientID); err != nil {
			logger.Warning("[TwinCertPropagation] OpenVPN twin=%d: previous certificate of clone client %d not kept, skipped: %v", t.ID, cloneClientID, err)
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
		if before != nil {
			g.blockReplacedOpenVPNCertOnClone(ctx, t.CloneInterfaceID, before)
		}
		logger.Info("[TwinCertPropagation] OpenVPN twin=%d: cert propagated src=%d -> clone=%d (client_name=%q, serial=%s)",
			t.ID, srcClientID, cloneClientID, clientName, serial.String)
	}
}

// blockReplacedOpenVPNCertOnClone revokes the certificate a clone's client had
// before; the clone has a revocation list of its own.
func (g *Gateway) blockReplacedOpenVPNCertOnClone(ctx context.Context, cloneInterfaceID int, before *OpenVPNClient) {
	iface, err := NewOpenVPNInterfacesRepository(g.dbManager.GetDB()).GetByID(ctx, cloneInterfaceID)
	if err != nil {
		logger.Error("[TwinCertPropagation] OpenVPN clone interface %d not readable, its old certificate is not blocked: %v", cloneInterfaceID, err)
		return
	}
	if warning := g.revokeReplacedOpenVPNCert(ctx, iface, before); warning != "" {
		logger.Warning("[TwinCertPropagation] OpenVPN clone %s: %s", iface.InterfaceName, warning)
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

	// Revoke the clone's copy of the client and publish the clone CA's
	// revocation list. This used to send the clone site a revoke command
	// that lacked what the site needed, so the clone kept accepting it.
	clientRepo := NewOpenVPNClientsRepository(db)
	ifaceRepo := NewOpenVPNInterfacesRepository(db)
	for _, t := range twins {
		cloneIface, err := ifaceRepo.GetByID(ctx, t.CloneInterfaceID)
		if err != nil || cloneIface.CAID == nil {
			logger.Warning("[TwinCertPropagation] OpenVPN revoke twin=%d: clone interface %d not usable: %v", t.ID, t.CloneInterfaceID, err)
			continue
		}
		cloneClient, err := clientRepo.GetByName(ctx, t.CloneInterfaceID, clientName)
		if err != nil || cloneClient == nil {
			continue // the clone has no copy of this client (yet)
		}
		if !cloneClient.CertificateRevoked {
			if err := clientRepo.RevokeClient(ctx, cloneClient.ID, "Revoked on the twin source"); err != nil {
				logger.Warning("[TwinCertPropagation] OpenVPN revoke twin=%d: clone client %d not revoked: %v", t.ID, cloneClient.ID, err)
				continue
			}
		}
		if err := g.publishOpenVPNCRL(ctx, *cloneIface.CAID); err != nil {
			logger.Warning("[TwinCertPropagation] OpenVPN revoke twin=%d: clone CRL not applied: %v", t.ID, err)
			continue
		}
		_ = g.disconnectOpenVPNClient(cloneIface.AgentID, cloneIface.InterfaceName, openvpnClientCommonName(cloneClient))
		logger.Info("[TwinCertPropagation] OpenVPN twin=%d: revoke propagated for client_name=%q to clone interface %s", t.ID, clientName, cloneIface.InterfaceName)
	}
}

// propagateOpenVPNCRLToTwins republishes the revocation list of every clone
// CA whose interfaces twin to a source interface using the given source CA
// (publishOpenVPNCRL: built and signed on the gateway with the clone CA's
// own key, installed on the clone servers).
//
// Twin chain: source CA → source openvpn_interfaces using this CA → twin
// pairs → clone openvpn_interfaces → clone ca_id.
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
	// A revocation still goes to every authority that was read.
	logIncompleteRead("the clone authorities for an OpenVPN revocation", rows, nil)
	if len(targets) == 0 {
		return
	}

	// Each clone CA publishes its own revocation list (it signs with its own
	// key). This used to send the clone site only the CA name.
	for _, c := range targets {
		if err := g.publishOpenVPNCRL(ctx, c.caID); err != nil {
			logger.Warning("[TwinCertPropagation] OpenVPN CRL: clone CA %d (agent=%s) not applied: %v", c.caID, c.agentID, err)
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
	srcCAID, serial, err := ipsecRepo.GetCertificateSerial(ctx, srcCertID)
	if err != nil || serial == "" {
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
	// A revocation still goes to every authority that was read.
	logIncompleteRead("the clone authorities for an IPSec revocation", rows, nil)
	if len(cloneCAIDs) == 0 {
		return
	}

	for _, cloneCAID := range cloneCAIDs {
		n, err := ipsecRepo.RevokeCertsOnCloneCABySerial(ctx, cloneCAID, serial, reason)
		if err != nil {
			logger.Warning("[TwinCertPropagation] IPSec revoke: clone CA %d cert %s UPDATE failed: %v", cloneCAID, serial, err)
			continue
		}
		if n > 0 {
			logger.Info("[TwinCertPropagation] IPSec revoke: propagated cert %s to clone CA %d (rows=%d, reason=%s)", serial, cloneCAID, n, reason)
			g.endRevokedIPSecCertOnTwin(ctx, cloneCAID, serial)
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
//     a. Find the clone's copy of the old cert by serial number. It is
//     revoked afterwards (replaceIPSecCertOnTwins).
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
func (g *Gateway) propagateIPSecCertRegenToTwins(ctx context.Context, srcOldCertID, srcNewCertID int) {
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

	_, oldSerial, err := ipsecRepo.GetCertificateSerial(ctx, srcOldCertID)
	if err != nil {
		logger.Warning("[TwinCertPropagation] IPSec regen: old cert %d: %v", srcOldCertID, err)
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
	if err := rows.Err(); err != nil {
		logger.Warning("[TwinCertPropagation] IPSec regen: clone-CA enumeration failed: %v", err)
		return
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

		// Find the clone's copy of the old cert: its connections are
		// repointed to the new one below.
		var oldCloneCertID sql.NullInt64
		_ = ipsecRepo.FindCloneCertBySerialRow(ctx, t.caID, oldSerial).Scan(&oldCloneCertID)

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
			if linkErr := repository.NewCertificateRenewalSQL(db).LinkRenewedIPSecCertificate(ctx, int(oldCloneCertID.Int64), cloneCertID); linkErr != nil {
				logger.Warning("[TwinCertPropagation] IPSec regen: clone CA %d: old cert not linked, clients keep it: %v", t.caID, linkErr)
				continue
			}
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

// twinRedeploy holds the twins whose clone is redeployed on the next
// reconcile although no field differs: saving an OpenVPN source regenerates
// its own configuration, and the clones (read-only, so they cannot be saved
// themselves) follow it. Without this, an unchanged save of the source left
// the clones without what a regeneration brings, such as crl-verify.
var twinRedeploy = struct {
	mu  sync.Mutex
	ids map[int]bool
}{ids: map[int]bool{}}

// requestOpenVPNTwinRedeploy marks every twin of OpenVPN source interface
// sourceID for a clone redeploy on its next reconcile (which the save
// schedules through propagateToTwins).
func (g *Gateway) requestOpenVPNTwinRedeploy(ctx context.Context, sourceID int) {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return
	}
	twins, err := listTwinsBySource(ctx, g.dbManager.GetDB(), "openvpn", sourceID)
	if err != nil {
		return
	}
	twinRedeploy.mu.Lock()
	defer twinRedeploy.mu.Unlock()
	for _, t := range twins {
		twinRedeploy.ids[t.ID] = true
	}
}

// takeTwinRedeploy reports whether twinID was marked, and clears the mark.
func takeTwinRedeploy(twinID int) bool {
	twinRedeploy.mu.Lock()
	defer twinRedeploy.mu.Unlock()
	marked := twinRedeploy.ids[twinID]
	delete(twinRedeploy.ids, twinID)
	return marked
}
