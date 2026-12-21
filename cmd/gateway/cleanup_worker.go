package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// CleanupWorker handles automated data retention cleanup
type CleanupWorker struct {
	gateway  *Gateway
	stopChan chan struct{}
}

// NewCleanupWorker creates a new cleanup worker
func NewCleanupWorker(gateway *Gateway) *CleanupWorker {
	return &CleanupWorker{
		gateway:  gateway,
		stopChan: make(chan struct{}),
	}
}

// Start begins the periodic cleanup process reading config from data_retention_config
// cleanupFirstRunDelay is how long a worker that has never cleaned up waits
// after start: long enough for the gateway to settle, short enough that the
// first run happens between updates.
const cleanupFirstRunDelay = 5 * time.Minute

// cleanupInitialDelay decides when the first cleanup after a worker start
// runs. Overdue: run now, then a full interval. Never run before: after
// cleanupFirstRunDelay -- waiting a full interval restarted on every gateway
// restart (each update), so an installation that never cleaned up, the one
// with the largest backlog, could postpone its first run forever. Otherwise
// at the next scheduled time.
func cleanupInitialDelay(lastRun, now time.Time, interval time.Duration) (delay time.Duration, overdue bool) {
	if lastRun.IsZero() {
		return cleanupFirstRunDelay, false
	}
	next := lastRun.Add(interval)
	if now.After(next) {
		return interval, true
	}
	return next.Sub(now), false
}

func (w *CleanupWorker) Start() {
	logger.Info("[CleanupWorker] Starting (configuration-controlled)")

	w.failInterruptedJobs()

	// Load initial config
	enabled, intervalHours := w.loadConfigFromDatabase()
	if !enabled {
		logger.Info("[CleanupWorker] DISABLED in configuration - worker will monitor for config changes")
	}

	// Check if cleanup is overdue based on last job execution
	var initialTickerDuration time.Duration

	if enabled {
		lastJobTime := w.getLastCleanupJobTime()
		interval := time.Duration(intervalHours) * time.Hour
		delay, overdue := cleanupInitialDelay(lastJobTime, time.Now(), interval)
		switch {
		case overdue:
			logger.Info("[CleanupWorker] Cleanup is overdue (last run: %s) - running immediately",
				lastJobTime.Format("2006-01-02 15:04:05"))
			w.runCleanup()
		case lastJobTime.IsZero():
			logger.Info("[CleanupWorker] No previous cleanup job found - first run in %v", delay)
		default:
			logger.Info("[CleanupWorker] Next cleanup scheduled in %v", delay.Round(time.Minute))
		}
		initialTickerDuration = delay
	} else {
		// Cleanup disabled, use default interval for monitoring
		initialTickerDuration = time.Duration(intervalHours) * time.Hour
	}

	// Dynamic ticker based on config
	ticker := time.NewTicker(initialTickerDuration)
	defer ticker.Stop()

	// Config check ticker (every 30 seconds)
	configCheckTicker := time.NewTicker(30 * time.Second)
	defer configCheckTicker.Stop()

	for {
		select {
		case <-ticker.C:
			enabled, intervalHours = w.loadConfigFromDatabase()
			if enabled {
				w.runCleanup()
				// Reset ticker after successful cleanup to maintain consistent intervals
				ticker.Reset(time.Duration(intervalHours) * time.Hour)
			}

		case <-configCheckTicker.C:
			newEnabled, newIntervalHours := w.loadConfigFromDatabase()
			logger.Info("[CleanupWorker] Config check: enabled=%v, interval=%dh", newEnabled, newIntervalHours)
			if newEnabled != enabled {
				enabled = newEnabled
				if enabled {
					logger.Info("[CleanupWorker] ENABLED via configuration change - running immediate cleanup")
					// Run cleanup immediately when enabled
					w.runCleanup()
					// Reset ticker to start fresh interval from now
					ticker.Reset(time.Duration(newIntervalHours) * time.Hour)
				} else {
					logger.Info("[CleanupWorker] DISABLED via configuration change")
				}
			}
			// Check if interval changed
			if newIntervalHours != intervalHours {
				logger.Info("[CleanupWorker] Interval changed from %dh to %dh\n",
					intervalHours, newIntervalHours)
				intervalHours = newIntervalHours
				ticker.Reset(time.Duration(intervalHours) * time.Hour)
			}

		case <-w.stopChan:
			logger.Info("[CleanupWorker] Stopped")
			return
		}
	}
}

// failInterruptedJobs closes job-log rows an earlier, stopped gateway left
// in "running"; otherwise the job history shows them running forever.
func (w *CleanupWorker) failInterruptedJobs() {
	repo := repository.NewCleanupWorkerSQL(w.gateway.dbManager.GetDB())
	n, err := repo.FailInterruptedCleanupJobs(context.Background())
	if err != nil {
		logger.Error("[CleanupWorker] Failed to close interrupted job-log rows: %v", err)
		return
	}
	if n > 0 {
		logger.Info("[CleanupWorker] Marked %d interrupted cleanup run(s) as failed", n)
	}
}

// Stop gracefully stops the worker
func (w *CleanupWorker) Stop() {
	close(w.stopChan)
}

// loadConfigFromDatabase loads cleanup configuration from data_retention_config
func (w *CleanupWorker) loadConfigFromDatabase() (bool, int) {
	ctx := context.Background()
	repo := repository.NewCleanupWorkerSQL(w.gateway.dbManager.GetDB())

	var enabled bool
	var intervalHours int

	err := repo.GetCleanupConfigRow(ctx).Scan(&enabled, &intervalHours)
	if err != nil {
		if err == sql.ErrNoRows {
			// Return default config if none exists
			return false, 6
		}
		logger.Error("Failed to load cleanup config: %v", err)
		return false, 6
	}

	return enabled, intervalHours
}

// getLastCleanupJobTime retrieves the start time of the last cleanup job
func (w *CleanupWorker) getLastCleanupJobTime() time.Time {
	ctx := context.Background()
	repo := repository.NewCleanupWorkerSQL(w.gateway.dbManager.GetDB())

	var lastJobTime time.Time
	err := repo.GetLastCleanupJobTimeRow(ctx).Scan(&lastJobTime)
	if err != nil {
		if err == sql.ErrNoRows {
			return time.Time{} // Zero time if no previous cleanup job
		}
		logger.Error("Failed to get last cleanup job time: %v", err)
		return time.Time{}
	}

	return lastJobTime
}

// isDryRunEnabled checks if dry run mode is enabled in configuration
func (w *CleanupWorker) isDryRunEnabled() bool {
	ctx := context.Background()
	repo := repository.NewCleanupWorkerSQL(w.gateway.dbManager.GetDB())

	var dryRun bool
	err := repo.GetDryRunRow(ctx).Scan(&dryRun)
	if err != nil {
		return false
	}

	return dryRun
}

// runCleanup executes all cleanup functions
func (w *CleanupWorker) runCleanup() {
	isDryRun := w.isDryRunEnabled()
	mode := "PRODUCTION"
	if isDryRun {
		mode = "DRY RUN"
	}

	logger.Info("[CleanupWorker] Starting cleanup cycle (%s mode)\n", mode)
	startTime := time.Now()

	ctx := context.Background()
	repo := repository.NewCleanupWorkerSQL(w.gateway.dbManager.GetDB())

	// Create job log entry
	var jobID int64
	err := repo.InsertCleanupJobLogRow(ctx,
		"Automatic Cleanup", "cleanup", "all", startTime, "running",
		"cron", isDryRun,
	).Scan(&jobID)
	if err != nil {
		logger.Error("Failed to create job log entry: %v", err)
	}

	totalRowsDeleted := 0

	// Cleanup functions to call (78 total; migration 001 added the 5 crowdsec_metrics
	// tier-cleanup functions + service_health_history, migration 20260925060000
	// added six missing rollup tiers and picked up four that were never called,
	// 20260925140000 added cleanup_expired_partitions).
	cleanupFunctions := []string{
		// Partitions first. cleanup_expired_partitions drops whole partitions
		// that lie entirely past retention, which is the cheap case -- on
		// agent_logs a full month came off in zero seconds and returned 9.5 GB
		// to the filesystem, where deleting its 9.8 million rows would have
		// taken ten minutes and returned nothing. It used to run near the end,
		// after cleanup_agent_logs: on an installation with a months-long
		// backlog that function then spent over 40 minutes deleting rows of
		// partitions about to be dropped anyway.
		"cleanup_expired_partitions",
		// Peer Traffic (4)
		"cleanup_peer_traffic_raw",
		"cleanup_peer_traffic_1min",
		"cleanup_peer_traffic_5min",
		"cleanup_peer_traffic_hourly",
		// WireGuard (4)
		"cleanup_wireguard_raw",
		"cleanup_wireguard_1min",
		"cleanup_wireguard_5min",
		"cleanup_wireguard_hourly",
		// OpenVPN (4)
		"cleanup_openvpn_traffic_timeseries",
		"cleanup_openvpn_traffic_1min",
		"cleanup_openvpn_traffic_5min",
		"cleanup_openvpn_traffic_hourly",
		// IPSec (4)
		"cleanup_ipsec_traffic_timeseries",
		"cleanup_ipsec_traffic_1min",
		"cleanup_ipsec_traffic_5min",
		"cleanup_ipsec_traffic_hourly",
		// Network (4)
		"cleanup_network_raw",
		"cleanup_network_1min",
		"cleanup_network_5min",
		"cleanup_network_hourly",
		// System (4)
		"cleanup_system_raw",
		"cleanup_system_1min",
		"cleanup_system_5min",
		"cleanup_system_hourly",
		// Site Gateway Latency (5) - NEW
		"cleanup_site_gateway_latency_raw",
		"cleanup_site_gateway_latency_1min",
		"cleanup_site_gateway_latency_5min",
		"cleanup_site_gateway_latency_hourly",
		"cleanup_site_gateway_latency_daily",
		// Server Metrics (1)
		"cleanup_old_server_metrics",
		// Security & Logs (6)
		"cleanup_old_security_metrics",
		"cleanup_agent_logs",
		"cleanup_suricata_alerts",
		"cleanup_system_activity_events", // migration 20261218210000 (was never cleaned)
		"cleanup_suricata_auto_bans",
		"cleanup_crowdsec_decisions",
		"cleanup_agent_health_status",
		// Expired data (4)
		"cleanup_expired_audit_events",
		"cleanup_expired_oauth_states",
		"cleanup_stale_agent_routes",
		"cleanup_stale_shield_connections",
		// OpenVPN Interface Metrics (1)
		"cleanup_openvpn_interface_metrics_timeseries",
		// IPSec Interface Metrics (1)
		"cleanup_ipsec_interface_metrics_timeseries",
		// Daily tables (2)
		"cleanup_security_metrics_common_daily",
		"cleanup_security_metrics_source_specific_daily",
		// Event Audit (3)
		"cleanup_openvpn_client_events",
		"cleanup_wireguard_peer_events",
		"cleanup_ipsec_connection_events",
		// Fragmentation Metrics (4)
		"cleanup_fragmentation_raw",
		"cleanup_fragmentation_1min",
		"cleanup_fragmentation_5min",
		"cleanup_fragmentation_hourly",
		// Posture Reports (1)
		"cleanup_posture_report_history",
		// Traffic Flows (4)
		"cleanup_traffic_flows_raw",
		"cleanup_traffic_flows_1min",
		"cleanup_traffic_flows_5min",
		"cleanup_traffic_flows_hourly",
		// CrowdSec Metrics tier ladder (5) -- added by migration 001 to close
		// the retention gap. cleanup_crowdsec_decisions above only handles
		// the decisions table; the *_metrics* family had no cleanup until now.
		"cleanup_crowdsec_metrics_raw",
		"cleanup_crowdsec_metrics_1min",
		"cleanup_crowdsec_metrics_5min",
		"cleanup_crowdsec_metrics_hourly",
		"cleanup_crowdsec_metrics_daily",
		// Service Health History (1) -- added by migration 001.
		"cleanup_service_health_history",
		// Security and server metrics tier ladders (6) -- added by migration
		// 20260925060000. Only the *_daily variants of these three families had a
		// cleanup function; the 1min and 5min tiers below them had none at all and
		// accumulated 1.6 GB, almost entirely past retention. Found while tracing
		// disk usage at 81 percent.
		"cleanup_security_metrics_common_1min",
		"cleanup_security_metrics_common_5min",
		"cleanup_security_metrics_source_specific_1min",
		"cleanup_security_metrics_source_specific_5min",
		"cleanup_server_metrics_1min",
		"cleanup_server_metrics_5min",
		// Alert auto-resolution (1) -- added by migration 20260925220000, which also
		// created the function. Nothing resolved an alert before: the function did
		// not exist, so POST /api/v1/alerts/auto-resolve failed with "function does
		// not exist" and the active-alert list grew without bound -- 9729 entries in
		// 4.3 MB reaching back to October 2025 when the operator reported it. Closing
		// non-critical alerts older than 24 hours is cleanup work and belongs on this
		// schedule rather than behind an endpoint nobody calls. Critical alerts are
		// left open for a person.
		"auto_resolve_old_alerts",
		// SSL observability tables (3) -- added by migration 20260926120000. The
		// tables themselves arrived a day earlier with no retention at all; periods
		// come from data_retention_policies (365 / 90 / 30 days).
		"cleanup_ssl_events",
		"cleanup_ssl_deployment_logs",
		"cleanup_ssl_health_metrics",
		// Four functions that existed in the schema and were never called (4).
		// Nothing referenced them, so their tables aged out only by chance.
		"cleanup_notification_event_history",
		"cleanup_old_dns_audit",
		"cleanup_old_dns_metrics",
		"cleanup_resolved_dlq_entries",
		// Last: partitions the row-deleting functions above have emptied.
		"cleanup_empty_partitions",
	}

	for _, fn := range cleanupFunctions {
		rowsDeleted := w.callCleanupFunction(ctx, repo, fn, isDryRun)
		totalRowsDeleted += rowsDeleted
	}

	// Drift rows had no retention: a flapping rule is auto-resolved and
	// re-detected every 30 s (about 2,880 rows a day). Auto-resolved rows
	// older than 30 days go; ignored and accepted ones stay, they keep the
	// same drift from being reported again.
	if !isDryRun {
		if res, err := w.gateway.dbManager.GetDB().ExecContext(ctx,
			`DELETE FROM agent_config_drift WHERE resolution = 'auto_resolved' AND resolved_at < NOW() - INTERVAL '30 days'`); err != nil {
			logger.Warning("[CleanupWorker] drift retention failed: %v", err)
		} else if n, _ := res.RowsAffected(); n > 0 {
			totalRowsDeleted += int(n)
		}
	}

	duration := time.Since(startTime)
	durationMs := int(duration.Milliseconds())

	// Update job log entry
	err = repo.UpdateCleanupJobLog(ctx,
		time.Now(), durationMs, "succeeded", totalRowsDeleted, jobID,
	)
	if err != nil {
		logger.Error("Failed to update job log entry: %v", err)
	}

	if isDryRun {
		logger.Info("[CleanupWorker] DRY RUN completed: %d rows WOULD BE deleted in %v (no data actually deleted)\n",
			totalRowsDeleted, duration)
	} else {
		logger.Info("[CleanupWorker] Cleanup cycle completed: %d rows deleted in %v\n",
			totalRowsDeleted, duration)
	}
}

// callCleanupFunction calls a specific cleanup function and returns rows deleted
func (w *CleanupWorker) callCleanupFunction(ctx context.Context, repo *repository.CleanupWorkerSQL, functionName string, dryRun bool) int {
	// call runs the function and scans its row. In test mode it runs in a
	// rolled-back transaction: many functions ignore dry_run and would
	// otherwise delete for real.
	call := func(dest ...interface{}) error {
		if dryRun {
			return repo.CallCleanupFunctionRolledBack(ctx, functionName, dest...)
		}
		return repo.CallCleanupFunctionRow(ctx, functionName).Scan(dest...)
	}

	// Functions that return TABLE(rows_deleted integer, time_taken interval)
	tableFunctions := map[string]bool{
		// Added by migration 20260925060000. These follow the sibling pattern and
		// return TABLE(rows_deleted, time_taken); the four never-called functions
		// added alongside them return a plain integer and are deliberately absent.
		"cleanup_security_metrics_common_1min":          true,
		"cleanup_security_metrics_common_5min":          true,
		"cleanup_security_metrics_source_specific_1min": true,
		"cleanup_security_metrics_source_specific_5min": true,
		"cleanup_server_metrics_1min":                   true,
		"cleanup_server_metrics_5min":                   true,
		// Added by migration 20260925140000.
		"cleanup_expired_partitions": true,
		// Added by migration 20260925220000.
		"auto_resolve_old_alerts": true,
		// Added by migration 20260926120000.
		"cleanup_ssl_events":                             true,
		"cleanup_ssl_deployment_logs":                    true,
		"cleanup_ssl_health_metrics":                     true,
		"cleanup_peer_traffic_raw":                       true,
		"cleanup_peer_traffic_1min":                      true,
		"cleanup_peer_traffic_5min":                      true,
		"cleanup_peer_traffic_hourly":                    true,
		"cleanup_wireguard_raw":                          true,
		"cleanup_wireguard_1min":                         true,
		"cleanup_wireguard_5min":                         true,
		"cleanup_wireguard_hourly":                       true,
		"cleanup_openvpn_traffic_timeseries":             true,
		"cleanup_openvpn_traffic_1min":                   true,
		"cleanup_openvpn_traffic_5min":                   true,
		"cleanup_openvpn_traffic_hourly":                 true,
		"cleanup_ipsec_traffic_timeseries":               true,
		"cleanup_ipsec_traffic_1min":                     true,
		"cleanup_ipsec_traffic_5min":                     true,
		"cleanup_ipsec_traffic_hourly":                   true,
		"cleanup_network_raw":                            true,
		"cleanup_network_1min":                           true,
		"cleanup_network_5min":                           true,
		"cleanup_network_hourly":                         true,
		"cleanup_system_raw":                             true,
		"cleanup_system_1min":                            true,
		"cleanup_system_5min":                            true,
		"cleanup_system_hourly":                          true,
		"cleanup_site_gateway_latency_raw":               true,
		"cleanup_site_gateway_latency_1min":              true,
		"cleanup_site_gateway_latency_5min":              true,
		"cleanup_site_gateway_latency_hourly":            true,
		"cleanup_site_gateway_latency_daily":             true,
		"cleanup_old_security_metrics":                   true,
		"cleanup_agent_logs":                             true,
		"cleanup_suricata_alerts":                        true,
		"cleanup_system_activity_events":                 true,
		"cleanup_suricata_auto_bans":                     true,
		"cleanup_crowdsec_decisions":                     true,
		"cleanup_agent_health_status":                    true,
		"cleanup_openvpn_interface_metrics_timeseries":   true,
		"cleanup_ipsec_interface_metrics_timeseries":     true,
		"cleanup_security_metrics_common_daily":          true,
		"cleanup_security_metrics_source_specific_daily": true,
		"cleanup_openvpn_client_events":                  true,
		"cleanup_wireguard_peer_events":                  true,
		"cleanup_ipsec_connection_events":                true,
		"cleanup_empty_partitions":                       true,
	}

	var rowsDeleted int

	if tableFunctions[functionName] {
		// TABLE return type: (rows_deleted integer, time_taken interval)
		var timeTaken string
		err := call(&rowsDeleted, &timeTaken)
		if err != nil {
			logger.Error("Failed to call %s: %v", functionName, err)
			return 0
		}

		if rowsDeleted > 0 {
			logger.Info("[CleanupWorker] %s: deleted %d rows (took %s)\n",
				functionName, rowsDeleted, timeTaken)
		}
	} else {
		// INTEGER return type
		err := call(&rowsDeleted)
		if err != nil {
			logger.Error("Failed to call %s: %v", functionName, err)
			return 0
		}

		if rowsDeleted > 0 {
			logger.Info("[CleanupWorker] %s: deleted %d rows\n",
				functionName, rowsDeleted)
		}
	}

	return rowsDeleted
}
