package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// BackupScheduler runs automatic backups on a daily schedule
type BackupScheduler struct {
	gateway  *Gateway
	shutdown chan struct{}
	running  bool
}

// NewBackupScheduler creates a new backup scheduler
func NewBackupScheduler(gateway *Gateway) *BackupScheduler {
	return &BackupScheduler{
		gateway:  gateway,
		shutdown: make(chan struct{}),
	}
}

// Start begins the backup scheduler loop
func (bs *BackupScheduler) Start() {
	bs.running = true
	go bs.loop()
	logger.Info("[BackupScheduler] Started")
}

// Stop shuts down the scheduler
func (bs *BackupScheduler) Stop() {
	if bs.running {
		close(bs.shutdown)
		bs.running = false
		logger.Info("[BackupScheduler] Stopped")
	}
}

func (bs *BackupScheduler) loop() {
	// Check every 60 seconds if it's time to run
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	lastRunDate := ""
	var lastSnapshot time.Time

	for {
		select {
		case <-bs.shutdown:
			return
		case now := <-ticker.C:
			// Run scheduled LDAP sync check every 60 seconds
			if bs.gateway != nil {
				go runScheduledLDAPSync(bs.gateway)
			}

			config := bs.getConfig()
			if !config.enabled {
				continue
			}

			// Configuration snapshot, on its own clock. It is deliberately
			// independent of the daily backup: the point is a short recovery-point
			// objective for configuration, which a once-a-day schedule cannot give.
			// It is a COMPLEMENT -- the nightly dump remains the only backup that
			// carries metrics, alerts and the full history.
			if snap := bs.getConfigSnapshotSettings(); snap.intervalMinutes > 0 {
				due := lastSnapshot.IsZero() ||
					now.Sub(lastSnapshot) >= time.Duration(snap.intervalMinutes)*time.Minute
				if due {
					lastSnapshot = now
					go func(location string, retention int) {
						if err := bs.snapshotConfig(location); err != nil {
							logger.Info("[BackupScheduler] Config snapshot failed: %v", err)
							return
						}
						bs.enforceRetentionForPattern(location, "privycs_config_*.sql.gz",
							retention, "Config snapshot")
					}(config.location, snap.retentionDays)
				}
			}

			// Check if we should run now (correct hour:minute, haven't run today)
			today := now.Format("2006-01-02")
			if now.Hour() == config.hour && now.Minute() == config.minute && lastRunDate != today {
				lastRunDate = today
				logger.Info("[BackupScheduler] Starting scheduled backup (DB=%t, Gateway=%t, Agents=%t)",
					config.includeDB, config.includeGateway, config.includeAgents)

				go bs.runBackup(config)
			}
		}
	}
}

type backupConfig struct {
	enabled            bool
	hour               int
	minute             int
	retentionDaysDB    int
	retentionDaysGW    int
	retentionDaysAgent int
	location           string
	includeDB          bool
	includeGateway     bool
	includeAgents      bool
	dbScope            string
}

// configSnapshotSettings are the two knobs of the configuration snapshot, read
// with their own small query rather than widened into GetBackupSchedulerConfigRow.
// That row is shared with other callers; two extra columns there would make every
// one of them depend on a migration this feature owns.
type configSnapshotSettings struct {
	intervalMinutes int
	retentionDays   int
}

// getConfigSnapshotSettings reads the snapshot cadence. Zero minutes means off,
// which is the default: an installation that never enables it behaves exactly as
// before.
func (bs *BackupScheduler) getConfigSnapshotSettings() configSnapshotSettings {
	out := configSnapshotSettings{intervalMinutes: 0, retentionDays: 7}
	if bs.gateway == nil || bs.gateway.connectionPool == nil {
		return out
	}
	db := bs.gateway.connectionPool.GetDB()
	if db == nil {
		return out
	}
	var mins, days sql.NullInt64
	err := db.QueryRowContext(context.Background(), `
		SELECT COALESCE(backup_config_snapshot_minutes, 0),
		       COALESCE(backup_config_retention_days, 7)
		FROM server_settings WHERE id = 1`).Scan(&mins, &days)
	if err != nil {
		// Columns missing (pre-migration) or no row: stay off. Reporting this at
		// Info once per minute would be its own flood, and off is the safe state.
		return out
	}
	if mins.Valid && mins.Int64 > 0 {
		out.intervalMinutes = int(mins.Int64)
	}
	if days.Valid && days.Int64 > 0 {
		out.retentionDays = int(days.Int64)
	}
	return out
}

// snapshotConfig writes a configuration-only dump.
//
// The filename prefix is privycs_config_, NOT privycs_backup_, and that is not
// cosmetic. Retention globs on privycs_backup_*.sql.gz with the DB retention days
// (1 on this installation). Snapshots sharing that prefix would land in the same
// bucket as the nightly full dump, and at 96 snapshots a day the one file the
// "always keep at least one" guard preserves would almost certainly be a snapshot
// rather than the full dump. Separate prefix, separate bucket, separate retention.
func (bs *BackupScheduler) snapshotConfig(location string) error {
	// The destination is checked FIRST: it is a cheap local test, and there is no
	// point asking the database for anything when the result cannot be written.
	//
	// A configured remote location that is NOT mounted must make the snapshot
	// SKIP, not fall back to local disk.
	//
	// This is the opposite of what runBackup does, deliberately. The nightly dump
	// falls back because one local copy beats none. A snapshot every 15 minutes
	// falls back into 3.7 GB a day on a container filesystem with roughly 33 GB
	// free -- so working around a broken mount would fill the disk that carries
	// the database itself within days, to protect against a risk far smaller than
	// the one it creates. An unmounted share is a reason to stop writing, not to
	// write somewhere worse.
	if location != gatewayBackupDir {
		// #nosec G204 -- command name is a constant; location comes from settings
		if err := exec.Command("mountpoint", "-q", location).Run(); err != nil {
			return fmt.Errorf("backup location %s is not mounted; snapshot skipped "+
				"rather than written to local disk", location)
		}
	}

	if bs.gateway == nil || bs.gateway.connectionPool == nil {
		return fmt.Errorf("no database connection")
	}
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("privycs_config_%s.sql.gz", timestamp)
	outputPath := filepath.Join(location, filename)

	dbCfg := bs.gateway.connectionPool.GetConfig()
	script, err := buildDBBackupCommand(context.Background(), bs.gateway.connectionPool.GetDB(),
		dbCfg, backupScopeConfig, outputPath)
	if err != nil {
		return fmt.Errorf("build command: %w", err)
	}

	// #nosec G204 -- script is assembled from constants and validated identifiers
	cmd := exec.Command("bash", "-c", script)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+dbCfg.Password)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		return fmt.Errorf("snapshot not written: %w", err)
	}
	if info.Size() == 0 {
		return fmt.Errorf("snapshot is empty: %s", filename)
	}
	logger.Info("[BackupScheduler] Config snapshot: %s (%.1f MB)",
		filename, float64(info.Size())/(1024*1024))
	return nil
}

func (bs *BackupScheduler) getConfig() backupConfig {
	config := backupConfig{
		enabled:            true,
		hour:               3,
		minute:             0,
		retentionDaysDB:    30,
		retentionDaysGW:    30,
		retentionDaysAgent: 30,
		location:           gatewayBackupDir,
		includeDB:          true,
		includeGateway:     true,
		includeAgents:      true,
		dbScope:            backupScopeFull,
	}

	var enabled bool
	var retDB, retGW, retAgent, location sql.NullString
	var hour, minute sql.NullInt64
	var inclDB, inclGW, inclAgent sql.NullBool
	var dbScope sql.NullString

	err := repository.NewServerSettingsSQL(bs.gateway.connectionPool.GetDB()).
		GetBackupSchedulerConfigRow(context.Background()).Scan(
		&enabled, &retDB, &retGW, &retAgent, &location, &hour, &minute, &inclDB, &inclGW, &inclAgent, &dbScope)
	if err != nil {
		logger.Info("[BackupScheduler] Failed to read config: %v", err)
		return config
	}

	config.enabled = enabled
	if retDB.Valid {
		if d, err := strconv.Atoi(retDB.String); err == nil {
			config.retentionDaysDB = d
		}
	}
	if retGW.Valid {
		if d, err := strconv.Atoi(retGW.String); err == nil {
			config.retentionDaysGW = d
		}
	}
	if retAgent.Valid {
		if d, err := strconv.Atoi(retAgent.String); err == nil {
			config.retentionDaysAgent = d
		}
	}
	if location.Valid && location.String != "" {
		config.location = location.String
	}
	if hour.Valid {
		config.hour = int(hour.Int64)
	}
	if minute.Valid {
		config.minute = int(minute.Int64)
	}
	if inclDB.Valid {
		config.includeDB = inclDB.Bool
	}
	if inclGW.Valid {
		config.includeGateway = inclGW.Bool
	}
	if inclAgent.Valid {
		config.includeAgents = inclAgent.Bool
	}
	if dbScope.Valid && dbScope.String != "" {
		config.dbScope = dbScope.String
	}

	return config
}

func (bs *BackupScheduler) runBackup(config backupConfig) {
	start := time.Now()
	var errors []string

	// Verify remote mount is still active if using non-default location
	if config.location != gatewayBackupDir {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		if err := exec.Command("mountpoint", "-q", config.location).Run(); err != nil {
			logger.Info("[BackupScheduler] Remote mount unavailable at %s, falling back to local", config.location)
			config.location = gatewayBackupDir
		}
	}

	// Ensure the backup directory exists and the gateway can write the dump.
	if err := ensureBackupDirWritable(config.location); err != nil {
		logger.Info("[BackupScheduler] %v", err)
	}

	// 1. Database backup
	if config.includeDB {
		if err := bs.backupDatabase(config.location, config.dbScope); err != nil {
			errors = append(errors, fmt.Sprintf("DB: %v", err))
			logger.Info("[BackupScheduler] DB backup failed: %v", err)
		} else {
			logger.Info("[BackupScheduler] DB backup completed")
		}
	}

	// 2. Gateway config backup
	if config.includeGateway {
		if err := bs.backupGatewayConfig(config.location); err != nil {
			errors = append(errors, fmt.Sprintf("Gateway: %v", err))
			logger.Info("[BackupScheduler] Gateway config backup failed: %v", err)
		} else {
			logger.Info("[BackupScheduler] Gateway config backup completed")
		}
	}

	// 3. Agent config backup (trigger via WebSocket)
	if config.includeAgents {
		bs.triggerAgentBackups()
	}

	// 4. Enforce retention policy (per type) - local files
	bs.enforceRetentionForPattern(config.location, "privycs_backup_*.sql.gz", config.retentionDaysDB, "DB")
	bs.enforceRetentionForPattern(config.location, "gateway_backup_*.tar.gz", config.retentionDaysGW, "Gateway")
	bs.enforceRetentionForPattern(config.location, "agent_backup_*.tar.gz", config.retentionDaysAgent, "Agent (local)")

	// 5. Enforce retention on remote agents via WebSocket delete commands
	bs.enforceRemoteAgentRetention(config.retentionDaysAgent)

	// Update status
	duration := time.Since(start)
	status := "success"
	errMsg := ""
	if len(errors) > 0 {
		status = "partial_failure"
		errMsg = strings.Join(errors, "; ")
	}

	bs.updateStatus(status, errMsg)

	logger.Info("[BackupScheduler] Backup completed in %s (status=%s, errors=%d)",
		duration.Round(time.Second), status, len(errors))

	// Disk cleanup no longer runs here: it has its own daily schedule at the
	// configured hour (startDiskCleanupScheduler).

	// Send notification
	if bs.gateway.notificationDispatcher != nil {
		severity := SeveritySuccess
		title := "Scheduled backup completed"
		message := fmt.Sprintf("Backup completed in %s", duration.Round(time.Second))
		if len(errors) > 0 {
			severity = SeverityWarning
			title = "Scheduled backup completed with errors"
			message = fmt.Sprintf("Backup completed in %s with %d error(s): %s",
				duration.Round(time.Second), len(errors), errMsg)
		}
		bs.gateway.notificationDispatcher.Dispatch(NotificationEvent{
			Type:     "backup_completed",
			Title:    title,
			Message:  message,
			Severity: severity,
			Category: "maintenance",
		})
	}
}

func (bs *BackupScheduler) backupDatabase(location, scope string) error {
	if !isValidBackupScope(scope) {
		scope = backupScopeFull
	}
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("privycs_backup_%s_%s.sql.gz", timestamp, scope)
	outputPath := filepath.Join(location, filename)

	dbCfg := bs.gateway.connectionPool.GetConfig()
	script, err := buildDBBackupCommand(context.Background(), bs.gateway.connectionPool.GetDB(), dbCfg, scope, outputPath)
	if err != nil {
		return fmt.Errorf("build backup command: %w", err)
	}
	// #nosec G204 -- script is built from a constant pg_dump/psql pipeline plus
	// allowlisted internal schema identifiers (safeSQLIdent), never user input
	cmd := exec.Command("bash", "-c", script)
	// Supply the DB password out-of-band (env, not argv) for the remote-primary
	// path; ignored by the local sudo/peer-auth path (sudo resets env).
	cmd.Env = append(os.Environ(), "PGPASSWORD="+dbCfg.Password)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pg_dump failed: %v: %s", err, string(output))
	}

	// Verify file exists and has size
	info, err := os.Stat(outputPath)
	if err != nil || info.Size() < 1000 {
		return fmt.Errorf("backup file too small or missing: %s", outputPath)
	}

	logger.Info("[BackupScheduler] DB backup: %s (%.1f MB)", filename, float64(info.Size())/(1024*1024))
	return nil
}

func (bs *BackupScheduler) backupGatewayConfig(location string) error {
	hostname, _ := os.Hostname()
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("gateway_backup_%s_%s.tar.gz", hostname, timestamp)
	outputPath := filepath.Join(location, filename)

	// Same paths as gateway_backup_api.go
	paths := []string{
		"/etc/nginx/sites-enabled",
		"/etc/letsencrypt/live", "/etc/letsencrypt/renewal", "/etc/letsencrypt/accounts",
		"/etc/privycs",
		"/etc/coredns", "/etc/dnsmasq.d",
		"/etc/systemd/system/privycs*",
	}

	var existingPaths []string
	for _, p := range paths {
		matches, _ := filepath.Glob(p)
		existingPaths = append(existingPaths, matches...)
	}

	if len(existingPaths) == 0 {
		return fmt.Errorf("no config paths found")
	}

	args := append([]string{"tar", "czf", outputPath}, existingPaths...)
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", args...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("tar failed: %v: %s", err, string(output))
	}

	logger.Info("[BackupScheduler] Gateway config: %s", filename)
	return nil
}

func (bs *BackupScheduler) triggerAgentBackups() {
	// Send backup command as typed message (not legacy command)
	bs.gateway.agentsMutex.RLock()
	agents := make([]*AgentConnection, 0, len(bs.gateway.agents))
	for _, agent := range bs.gateway.agents {
		agents = append(agents, agent)
	}
	bs.gateway.agentsMutex.RUnlock()

	for _, agent := range agents {
		msg := GatewayMessage{
			Type:      "agent_backup.create",
			Timestamp: time.Now(),
			Data:      map[string]interface{}{},
		}
		if err := agent.SendCommand(msg); err != nil {
			logger.Info("[BackupScheduler] Failed to trigger backup for agent %s: %v", agent.ID, err)
		} else {
			logger.Info("[BackupScheduler] Triggered backup for agent %s", agent.ID)
		}
	}
}

func (bs *BackupScheduler) enforceRetention(location string, retentionDays int) {
	// Legacy wrapper -- uses same retention for all types
	bs.enforceRetentionForPattern(location, "privycs_backup_*.sql.gz", retentionDays, "DB")
	bs.enforceRetentionForPattern(location, "gateway_backup_*.tar.gz", retentionDays, "Gateway")
	bs.enforceRetentionForPattern(location, "agent_backup_*.tar.gz", retentionDays, "Agent")
}

func (bs *BackupScheduler) enforceRetentionForPattern(location, pattern string, retentionDays int, label string) {
	if retentionDays <= 0 {
		return
	}

	cutoff := time.Now().AddDate(0, 0, -retentionDays)
	matches, _ := filepath.Glob(filepath.Join(location, pattern))
	if len(matches) <= 1 {
		return // Always keep at least one backup
	}

	// Sort by modification time (newest first)
	sort.Slice(matches, func(i, j int) bool {
		infoI, _ := os.Stat(matches[i])
		infoJ, _ := os.Stat(matches[j])
		if infoI == nil || infoJ == nil {
			return false
		}
		return infoI.ModTime().After(infoJ.ModTime())
	})

	deleted := 0
	// Delete old files (skip the newest one)
	for i := 1; i < len(matches); i++ {
		info, err := os.Stat(matches[i])
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			// Use sudo rm because backup files may be owned by root
			// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
			rmCmd := exec.Command("sudo", "rm", "-f", matches[i])
			if err := rmCmd.Run(); err != nil {
				logger.Info("[BackupScheduler] Failed to delete old %s backup %s: %v", label, matches[i], err)
			} else {
				deleted++
				logger.Info("[BackupScheduler] Deleted old %s backup: %s", label, filepath.Base(matches[i]))
			}
		}
	}

	if deleted > 0 {
		logger.Info("[BackupScheduler] %s retention: deleted %d backup(s) older than %d days", label, deleted, retentionDays)
	}
}

func (bs *BackupScheduler) updateStatus(status, errMsg string) {
	_ = repository.NewServerSettingsSQL(bs.gateway.connectionPool.GetDB()).
		SetBackupLastRunStatus(context.Background(), status, errMsg)
}

// enforceRemoteAgentRetention deletes old agent backups on remote agents via WebSocket
func (bs *BackupScheduler) enforceRemoteAgentRetention(retentionDays int) {
	if retentionDays <= 0 {
		return
	}

	cutoff := time.Now().AddDate(0, 0, -retentionDays)

	bs.gateway.agentsMutex.RLock()
	agents := make([]*AgentConnection, 0, len(bs.gateway.agents))
	for _, agent := range bs.gateway.agents {
		agents = append(agents, agent)
	}
	bs.gateway.agentsMutex.RUnlock()

	for _, agent := range agents {
		// Get backup list from package-level agent cache
		agentBackupCacheMutex.RLock()
		cache, exists := agentBackupCaches[agent.ID]
		agentBackupCacheMutex.RUnlock()

		if !exists || cache == nil || len(cache.Backups) <= 1 {
			continue // Keep at least one backup
		}

		cachedBackups := cache.Backups

		// Find old backups to delete
		var toDelete []string
		for _, raw := range cachedBackups {
			backup, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			// Parse timestamp from backup metadata
			createdAt, ok := backup["created_at"].(string)
			if !ok {
				continue
			}
			t, err := time.Parse(time.RFC3339, createdAt)
			if err != nil {
				// Try alternative format
				t, err = time.Parse("2006-01-02T15:04:05Z", createdAt)
				if err != nil {
					continue
				}
			}
			if t.Before(cutoff) {
				if name, ok := backup["name"].(string); ok {
					toDelete = append(toDelete, name)
				} else if filename, ok := backup["filename"].(string); ok {
					toDelete = append(toDelete, filename)
				}
			}
		}

		// Keep at least one backup even if all are old
		if len(toDelete) >= len(cachedBackups) {
			toDelete = toDelete[:len(toDelete)-1]
		}

		// Send delete commands
		for _, name := range toDelete {
			msg := GatewayMessage{
				Type:      "agent_backup.delete",
				Timestamp: time.Now(),
				Data: map[string]interface{}{
					"filename": name,
				},
			}
			if err := agent.SendCommand(msg); err != nil {
				logger.Info("[BackupScheduler] Failed to delete old backup %s on agent %s: %v", name, agent.ID, err)
			} else {
				logger.Info("[BackupScheduler] Deleted old backup %s on agent %s", name, agent.ID)
			}
		}

		if len(toDelete) > 0 {
			logger.Info("[BackupScheduler] Agent %s retention: deleted %d backup(s) older than %d days", agent.ID, len(toDelete), retentionDays)
		}
	}
}
