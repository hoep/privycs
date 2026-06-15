package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ensureSecurityEventsIndexes adds the dedicated timestamp index used by the
// unified security-events endpoint (handleGetUnifiedSecurityEvents).
//
// suricata_alerts (the largest security table by far) only had composite
// (column, timestamp DESC) indexes, so a global "newest N by time" query had to
// read and sort a large slice on every dashboard load. A plain (timestamp DESC)
// index turns that into a cheap index-ordered scan.
//
// Built CONCURRENTLY so the one-time creation does not take a write lock on the
// large table; IF NOT EXISTS makes it a no-op on every subsequent startup. Run
// in a goroutine by the caller so a slow first build never blocks startup.
func ensureSecurityEventsIndexes(db *sql.DB) {
	if db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	const stmt = `CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_suricata_alerts_timestamp ON suricata_alerts ("timestamp" DESC)`
	if _, err := db.ExecContext(ctx, stmt); err != nil {
		logger.Error("ensureSecurityEventsIndexes: failed to create idx_suricata_alerts_timestamp: %v", err)
		return
	}
	logger.Info("ensureSecurityEventsIndexes: idx_suricata_alerts_timestamp ready")
}
