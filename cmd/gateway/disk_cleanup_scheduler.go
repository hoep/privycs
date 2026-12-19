package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// diskCleanupSchedulerEnabled keeps the daily scheduler off under go test:
// a run deletes and truncates real files under /var/log and /var/www.
var diskCleanupSchedulerEnabled = !testing.Testing()

// diskCleanupCheckInterval is how often the scheduler looks at the clock.
const diskCleanupCheckInterval = time.Minute

// diskCleanupDue reports whether the daily cleanup should run now. The slot
// is today at autoHour:00 in server local time. It is due once now has
// reached the slot and no run (scheduled or manual) happened since. A
// gateway that was down at that hour catches up on its next check the same
// day.
func diskCleanupDue(now time.Time, autoHour int, lastRun time.Time) bool {
	if autoHour < 0 || autoHour > 23 {
		return false
	}
	slot := time.Date(now.Year(), now.Month(), now.Day(), autoHour, 0, 0, 0, now.Location())
	if now.Before(slot) {
		return false
	}
	return lastRun.IsZero() || lastRun.Before(slot)
}

// startDiskCleanupScheduler runs the automatic disk cleanup daily at the
// configured hour. It used to run only right after the scheduled backup,
// which ignored the configured hour and never ran when backups were off.
func (g *Gateway) startDiskCleanupScheduler() {
	if !diskCleanupSchedulerEnabled {
		return
	}
	go func() {
		ticker := time.NewTicker(diskCleanupCheckInterval)
		defer ticker.Stop()
		for range ticker.C {
			if g.diskCleanupDueNow() {
				g.runScheduledDiskCleanup()
			}
		}
	}()
	logger.Info("[DiskCleanup] Daily scheduler started")
}

// diskCleanupDueNow reads the schedule from the database and applies
// diskCleanupDue to the current time.
func (g *Gateway) diskCleanupDueNow() bool {
	if g.connectionPool == nil {
		return false
	}
	db := g.connectionPool.GetDB()
	if db == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var enabled bool
	var hour int
	var lastRun sql.NullTime
	if err := repository.NewServerSettingsSQL(db).GetCleanupScheduleRow(ctx).Scan(&enabled, &hour, &lastRun); err != nil {
		logger.Error("[DiskCleanup] Failed to read schedule: %v", err)
		return false
	}
	if !enabled {
		return false
	}
	var last time.Time
	if lastRun.Valid {
		last = lastRun.Time
	}
	return diskCleanupDue(time.Now(), hour, last)
}
