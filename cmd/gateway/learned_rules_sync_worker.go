package main

import (
	"context"
	"errors"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// LEARNED-RULES SYNC WORKER
// ============================================================================
//
// Periodically propagates learned IPs from a source domain-routing group to its
// synced copies. When a group is copied to another agent with keep_synced=true,
// the copy's source_group_id points back at the source. The agent's ipset
// bridge on the SOURCE agent continuously resolves the group's domains and
// reports the discovered IPs (handleDomainRoutingLearnedIPs -> learned_ips). The
// synced copies on other agents would otherwise have to re-resolve everything
// from scratch; this worker merges the source's learned_ips into each copy on a
// fixed interval and re-syncs the affected agent so geo-unblock targets stay
// consistent fleet-wide.
//
// The worker also forgets addresses that have not been seen for a month.
//
// Merge is a set-union (dedup). When a copy's learned addresses actually change
// the worker bumps learned_ips_synced_at and triggers syncDomainRoutingToAgent
// for that copy's agent (the same async sync create/copy use). Copies whose set
// did not change are left untouched (no needless re-sync).

// learnedRulesSyncInterval is how often the worker scans synced target groups.
// Operator-relevant range is ~2-5 min; 3 min balances freshness against churn.
const learnedRulesSyncInterval = 3 * time.Minute

// LearnedRulesSyncWorker merges source learned_ips into synced copy groups.
type LearnedRulesSyncWorker struct {
	gateway  *Gateway
	interval time.Duration
	stopChan chan struct{}
}

// NewLearnedRulesSyncWorker creates a new learned-rules sync worker.
func NewLearnedRulesSyncWorker(gateway *Gateway) *LearnedRulesSyncWorker {
	return &LearnedRulesSyncWorker{
		gateway:  gateway,
		interval: learnedRulesSyncInterval,
		stopChan: make(chan struct{}),
	}
}

// Start begins the periodic learned-rules sync loop. Blocks until Stop; run in a
// goroutine.
func (w *LearnedRulesSyncWorker) Start() {
	logger.Info("[LearnedRulesSyncWorker] Starting (interval %v)", w.interval)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.runOnce()
		case <-w.stopChan:
			logger.Info("[LearnedRulesSyncWorker] Stopped")
			return
		}
	}
}

// Stop gracefully stops the worker.
func (w *LearnedRulesSyncWorker) Stop() {
	close(w.stopChan)
}

// runOnce performs a single sweep: for every synced target group, merge the
// source's learned_ips and re-sync the target agent when the set changed.
func (w *LearnedRulesSyncWorker) runOnce() {
	if w.gateway.dbManager == nil {
		return
	}
	db := w.gateway.dbManager.GetDB()
	if db == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if n, err := repository.NewDomainRoutingSyncSQL(db).DeleteExpiredLearnedIPs(ctx); err != nil {
		logger.Error("[LearnedRulesSyncWorker] Failed to delete expired learned addresses: %v", err)
	} else if n > 0 {
		logger.Info("[LearnedRulesSyncWorker] Forgot %d learned addresses that were no longer in use", n)
	}

	repo := repository.NewDomainRoutingRepository(db)
	targets, err := repo.ListSyncedTargetGroups(ctx)
	if err != nil {
		logger.Error("[LearnedRulesSyncWorker] Failed to list synced target groups: %v", err)
		return
	}
	if len(targets) == 0 {
		return
	}

	// Collect agents whose copies changed so we re-sync each agent once even if
	// it has several synced groups.
	changedAgents := make(map[string]struct{})
	for _, t := range targets {
		changed, mergedCount, err := repo.MergeLearnedIPsFromSource(ctx, t.ID)
		if errors.Is(err, repository.ErrDomainsDiffer) {
			logger.Debug("[LearnedRulesSyncWorker] Group %d: %v", t.ID, err)
			continue
		}
		if err != nil {
			logger.Warning("[LearnedRulesSyncWorker] Merge failed for group %d (source %d): %v",
				t.ID, t.SourceGroupID, err)
			continue
		}
		if changed {
			logger.Info("[LearnedRulesSyncWorker] Group %d (agent %s) updated from source %d -> %d learned IPs",
				t.ID, t.AgentID, t.SourceGroupID, mergedCount)
			changedAgents[t.AgentID] = struct{}{}
		}
	}

	for agentID := range changedAgents {
		_ = w.gateway.syncDomainRoutingToAgent(agentID) // logs its errors
	}
}
