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
		// row would re-fire the delete every reconcile.
		q = `SELECT id, COALESCE(common_name, name, ''), '' FROM openvpn_clients
		      WHERE interface_id = $1 AND COALESCE(pending_deletion, false) = false`
	case "ipsec":
		// IPSec delete is synchronous (no pending flag) — once the
		// handler returns the row is gone, so no exclusion is needed.
		q = `SELECT id, COALESCE(name, remote_id, ''), '' FROM ipsec_connections WHERE interface_id = $1`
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
		// sync. OpenVPN/IPSec in-place update is deferred (their config
		// models differ) — presence is reconciled, content parity for
		// those protocols comes with the delete+recreate increment.
		if twin.Protocol == "wireguard" {
			resp := g.executePeerSync(ctx, PeerSyncRequest{BasePeerID: s.id, TargetPeerID: match.id})
			if resp != nil && resp.Status == "synced" {
				synced++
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
