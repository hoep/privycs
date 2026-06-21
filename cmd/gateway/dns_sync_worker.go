package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DNS SYNC PULL WORKER
// ============================================================================
//
// Periodically pulls custom DNS records from each enabled dns_sync_sources
// source (AdGuard Home / Pi-hole) when it is due, i.e. when
//
//     now - last_sync_at >= sync_interval_seconds
//
// (a source that has never synced -- last_sync_at IS NULL -- is always due).
// The actual per-source pull is delegated to Gateway.pullDNSSyncSource, the
// same function the /sync-now endpoint uses, which: decrypts the credential,
// fetches+maps the records, replaces the source's stored records, records
// sync status, and pushes the merged set to the agent via dns_config_sync.
//
// The ticker fires more often than the shortest practical sync interval so the
// per-source due-check is the real cadence control.

// dnsSyncWorkerTickInterval is how often the worker re-evaluates which sources
// are due. The per-source sync_interval_seconds (>= 30s) is the real cadence.
const dnsSyncWorkerTickInterval = 30 * time.Second

// DNSSyncWorker pulls custom DNS records from external sources on a schedule.
type DNSSyncWorker struct {
	gateway  *Gateway
	interval time.Duration
	stopChan chan struct{}
}

// NewDNSSyncWorker creates a new DNS sync pull worker.
func NewDNSSyncWorker(gateway *Gateway) *DNSSyncWorker {
	return &DNSSyncWorker{
		gateway:  gateway,
		interval: dnsSyncWorkerTickInterval,
		stopChan: make(chan struct{}),
	}
}

// Start begins the periodic pull loop. Blocks until Stop; run in a goroutine.
func (w *DNSSyncWorker) Start() {
	logger.Info("[DNSSyncWorker] Starting (tick %v)", w.interval)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.runOnce()
		case <-w.stopChan:
			logger.Info("[DNSSyncWorker] Stopped")
			return
		}
	}
}

// Stop gracefully stops the worker.
func (w *DNSSyncWorker) Stop() {
	close(w.stopChan)
}

// runOnce pulls every enabled source that is due for a refresh.
func (w *DNSSyncWorker) runOnce() {
	if w.gateway.dbManager == nil {
		return
	}
	db := w.gateway.dbManager.GetDB()
	if db == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	repo := repository.NewDNSSyncRepository(db)
	sources, err := repo.ListEnabledSources(ctx)
	if err != nil {
		logger.Error("[DNSSyncWorker] Failed to list enabled sources: %v", err)
		return
	}

	now := time.Now()
	for _, source := range sources {
		if !dnsSyncSourceDue(source, now) {
			continue
		}

		// Per-source timeout so one slow/unreachable source cannot stall the
		// rest of the sweep.
		srcCtx, srcCancel := context.WithTimeout(ctx, 25*time.Second)
		fetched, pullErr := w.gateway.pullDNSSyncSource(srcCtx, source)
		srcCancel()

		if pullErr != nil {
			logger.Warning("[DNSSyncWorker] Source %d (%s, agent %s) failed: %v",
				source.ID, source.Type, source.AgentID, pullErr)
			continue
		}
		logger.Debug("[DNSSyncWorker] Source %d (%s, agent %s): %d records",
			source.ID, source.Type, source.AgentID, fetched)
	}
}

// dnsSyncSourceDue reports whether a source is due for a refresh: never-synced
// sources are always due; otherwise the elapsed time since last_sync_at must be
// at least the configured interval.
func dnsSyncSourceDue(source repository.DNSSyncSource, now time.Time) bool {
	if source.LastSyncAt == nil {
		return true
	}
	interval := time.Duration(source.SyncIntervalSeconds) * time.Second
	if interval <= 0 {
		interval = 900 * time.Second
	}
	return now.Sub(*source.LastSyncAt) >= interval
}
