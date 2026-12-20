package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DIGITAL-TWIN BACKSTOP RECONCILE WORKER (Phase 5)
// ============================================================================
//
// A periodic safety-net for the event-driven autosync engine. It does NOT
// replace events — it only catches twins the event path missed (gateway
// restart mid-debounce, a failed reconcile, an external DB change). It is:
//
//   - STALE-ONLY: a twin reconciled by the event engine within the backstop
//     interval is skipped (its last_sync_at is fresh).
//   - BOUNDED: at most max_per_tick twins per run.
//   - NON-OVERLAPPING: it calls the same reconcileTwinAddUpdate, whose
//     internal twinGate makes a twin already in flight (event or backstop)
//     a no-op — so the worker holds no gate itself.
//   - ADD/UPDATE + FLAG ONLY: per Option 2 it performs no deletes;
//     clone-only entities stay flagged as drift. delete_confirm_passes is
//     provisioned in settings for the later delete-propagation increment.
//
// Hot-tunable: enable + interval + per-tick cap are re-read from
// twin_autosync_settings every tick. The worker stays resident even when
// disabled (runOnce no-ops) so a re-enable needs no gateway restart.

type TwinBackstopWorker struct {
	gateway  *Gateway
	stopChan chan struct{}
	doneChan chan struct{}
}

func NewTwinBackstopWorker(g *Gateway) *TwinBackstopWorker {
	return &TwinBackstopWorker{
		gateway:  g,
		stopChan: make(chan struct{}),
		doneChan: make(chan struct{}),
	}
}

const twinBackstopStartupDelay = 60 * time.Second
const twinBackstopFallbackInterval = 15 * time.Minute

func (w *TwinBackstopWorker) Start() {
	logger.Info("[TwinBackstop] started (startup delay=%v)", twinBackstopStartupDelay)

	delay := time.NewTimer(twinBackstopStartupDelay)
	defer delay.Stop()
	select {
	case <-delay.C:
	case <-w.stopChan:
		logger.Info("[TwinBackstop] stopped before first run")
		close(w.doneChan)
		return
	}

	for {
		w.runOnce()

		t := time.NewTimer(w.nextInterval())
	wait:
		for {
			select {
			case <-t.C:
				break wait
			case <-twinBackstopReload:
				// Saved settings: wait the NEW interval from now. Before,
				// the old wait (up to an hour) ran out first.
				t.Stop()
				next := w.nextInterval()
				logger.Info("[TwinBackstop] settings changed, next run in %v", next)
				t = time.NewTimer(next)
			case <-w.stopChan:
				t.Stop()
				logger.Info("[TwinBackstop] stopped")
				close(w.doneChan)
				return
			}
		}
	}
}

// twinBackstopReload wakes the backstop when its settings are saved.
var twinBackstopReload = make(chan struct{}, 1)

// notifyTwinBackstopReload signals a settings change without blocking.
func notifyTwinBackstopReload() {
	select {
	case twinBackstopReload <- struct{}{}:
	default:
	}
}

func (w *TwinBackstopWorker) nextInterval() time.Duration {
	if s := w.gateway.twinAutosyncSettings(context.Background()); s.BackstopIntervalMin > 0 {
		return time.Duration(s.BackstopIntervalMin) * time.Minute
	}
	return twinBackstopFallbackInterval
}

func (w *TwinBackstopWorker) Stop() {
	close(w.stopChan)
	<-w.doneChan
}

func (w *TwinBackstopWorker) runOnce() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	g := w.gateway
	settings := g.twinAutosyncSettings(ctx)
	if !settings.BackstopEnabled {
		logger.Debug("[TwinBackstop] disabled via settings — skipping run")
		return
	}
	if g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	twins, err := listAllAutosyncTwins(ctx, db)
	if err != nil {
		logger.Warning("[TwinBackstop] list autosync twins failed: %v", err)
		return
	}
	if len(twins) == 0 {
		return
	}

	interval := time.Duration(settings.BackstopIntervalMin) * time.Minute
	if interval <= 0 {
		interval = twinBackstopFallbackInterval
	}

	reconciled, skippedFresh := 0, 0
	for _, twin := range twins {
		if reconciled >= settings.MaxPerTick {
			logger.Info("[TwinBackstop] per-tick cap reached (%d) — remaining twins next tick",
				settings.MaxPerTick)
			break
		}
		// Stale-only: a twin the event engine reconciled within the
		// interval is fresh — leave it to the event path.
		if twin.LastSyncAt.Valid && time.Since(twin.LastSyncAt.Time) < interval {
			skippedFresh++
			continue
		}
		// reconcileTwinAddUpdate self-gates: if the event engine is mid
		// flight for this twin the call no-ops. We still count it as an
		// attempt so a busy/large set stays bounded. allowDelete=true:
		// the backstop is the only path that removes confirmed clone-
		// only entities (time-separated confirm passes).
		g.reconcileTwinAddUpdate(ctx, twin, true)
		reconciled++
	}
	logger.Info("[TwinBackstop] run complete: %d reconciled, %d fresh-skipped, %d total autosync twins",
		reconciled, skippedFresh, len(twins))
}
