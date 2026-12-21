package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// grantScheduleInterval is how often the worker looks for grants that
// started or expired. An expired grant stays enforced at most this long.
const grantScheduleInterval = time.Minute

// GrantScheduleWorker re-syncs the access rules when a grant's starts_at or
// expires_at passes. Without it an expired ACCEPT rule stayed on the agents
// until an unrelated change triggered a sync, and a future start never took
// effect on its own.
type GrantScheduleWorker struct {
	gateway  *Gateway
	stopChan chan struct{}
	last     time.Time
}

// NewGrantScheduleWorker creates the worker; Start runs it.
func NewGrantScheduleWorker(g *Gateway) *GrantScheduleWorker {
	return &GrantScheduleWorker{gateway: g, stopChan: make(chan struct{}), last: time.Now()}
}

// Start runs the check every grantScheduleInterval until Stop.
func (w *GrantScheduleWorker) Start() {
	ticker := time.NewTicker(grantScheduleInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			w.check(time.Now())
		case <-w.stopChan:
			return
		}
	}
}

// Stop ends the loop.
func (w *GrantScheduleWorker) Stop() { close(w.stopChan) }

// check re-syncs when a grant started or expired since the last check.
func (w *GrantScheduleWorker) check(now time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	changed, err := repository.NewNetworkAccessSyncSQL(w.gateway.dbManager.GetDB()).
		GrantScheduleChanged(ctx, w.last, now)
	if err != nil {
		logger.Warning("[GrantSchedule] Check failed: %v", err)
		return // keep w.last, so the window is checked again next time
	}
	w.last = now
	if changed {
		logger.Info("[GrantSchedule] A grant started or expired; pushing access rules")
		w.gateway.resyncUserAccess()
	}
}
