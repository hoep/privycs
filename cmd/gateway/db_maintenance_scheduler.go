package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SCHEDULED MAINTENANCE WORKER
// ============================================================================

// ScheduledMaintenanceConfig contains scheduled maintenance settings
type ScheduledMaintenanceConfig struct {
	Enabled           bool      `json:"enabled"`
	IntervalHours     int       `json:"interval_hours"` // 6 or 24
	VacuumEnabled     bool      `json:"vacuum_enabled"`
	AnalyzeEnabled    bool      `json:"analyze_enabled"`
	ReindexEnabled    bool      `json:"reindex_enabled"`
	LastRun           time.Time `json:"last_run,omitempty"`
	NextRun           time.Time `json:"next_run,omitempty"`
	LastRunStatus     string    `json:"last_run_status,omitempty"`
	LastRunMessage    string    `json:"last_run_message,omitempty"`
	LastRunDurationMs int64     `json:"last_run_duration_ms,omitempty"`
}

// ScheduledMaintenanceWorker runs maintenance operations on a schedule
type ScheduledMaintenanceWorker struct {
	db       *sql.DB
	config   ScheduledMaintenanceConfig
	mutex    sync.RWMutex
	stopChan chan struct{}
	running  bool
	// runMu allows one maintenance run at a time: "Run Now" during a
	// scheduled run would otherwise start a second VACUUM and REINDEX.
	runMu sync.Mutex
}

var (
	maintenanceWorker *ScheduledMaintenanceWorker
	workerMutex       sync.Mutex
)

// GetScheduledMaintenanceWorker returns or creates the singleton worker
func GetScheduledMaintenanceWorker(db *sql.DB) *ScheduledMaintenanceWorker {
	workerMutex.Lock()
	defer workerMutex.Unlock()

	if maintenanceWorker == nil {
		maintenanceWorker = &ScheduledMaintenanceWorker{
			db:       db,
			stopChan: make(chan struct{}),
			config: ScheduledMaintenanceConfig{
				Enabled:        false,
				IntervalHours:  24,
				VacuumEnabled:  true,
				AnalyzeEnabled: true,
				ReindexEnabled: false,
			},
		}
		// Load config from database
		maintenanceWorker.loadConfig()
	}
	return maintenanceWorker
}

// loadConfig loads scheduled maintenance config from database
func (w *ScheduledMaintenanceWorker) loadConfig() {
	if w.db == nil {
		return
	}

	var enabled, vacuum, analyze, reindex bool
	var intervalHours int
	var lastRun, nextRun sql.NullTime
	var lastStatus, lastMessage sql.NullString
	var lastDuration sql.NullInt64

	err := w.db.QueryRowContext(context.Background(), `
		SELECT
			COALESCE(enabled, false),
			COALESCE(interval_hours, 24),
			COALESCE(vacuum_enabled, true),
			COALESCE(analyze_enabled, true),
			COALESCE(reindex_enabled, false),
			last_run,
			next_run,
			last_run_status,
			last_run_message,
			last_run_duration_ms
		FROM scheduled_maintenance_config
		WHERE id = 1
	`).Scan(&enabled, &intervalHours, &vacuum, &analyze, &reindex,
		&lastRun, &nextRun, &lastStatus, &lastMessage, &lastDuration)

	if err != nil {
		// Table might not exist, create it
		_, err = w.db.ExecContext(context.Background(), `
			CREATE TABLE IF NOT EXISTS scheduled_maintenance_config (
				id INTEGER PRIMARY KEY DEFAULT 1,
				enabled BOOLEAN DEFAULT false,
				interval_hours INTEGER DEFAULT 24,
				vacuum_enabled BOOLEAN DEFAULT true,
				analyze_enabled BOOLEAN DEFAULT true,
				reindex_enabled BOOLEAN DEFAULT false,
				last_run TIMESTAMPTZ,
				next_run TIMESTAMPTZ,
				last_run_status VARCHAR(50),
				last_run_message TEXT,
				last_run_duration_ms BIGINT,
				CONSTRAINT single_config CHECK (id = 1)
			)
		`)
		if err != nil {
			logger.Error("Failed to create scheduled_maintenance_config table: %v", err)
			return
		}

		// Insert default config
		_, err = w.db.ExecContext(context.Background(), `
			INSERT INTO scheduled_maintenance_config (id, enabled, interval_hours, vacuum_enabled, analyze_enabled, reindex_enabled)
			VALUES (1, false, 24, true, true, false)
			ON CONFLICT (id) DO NOTHING
		`)
		if err != nil {
			logger.Error("Failed to insert default config: %v", err)
		}
		return
	}

	w.mutex.Lock()
	w.config.Enabled = enabled
	w.config.IntervalHours = intervalHours
	w.config.VacuumEnabled = vacuum
	w.config.AnalyzeEnabled = analyze
	w.config.ReindexEnabled = reindex
	if lastRun.Valid {
		w.config.LastRun = lastRun.Time
	}
	if nextRun.Valid {
		w.config.NextRun = nextRun.Time
	}
	if lastStatus.Valid {
		w.config.LastRunStatus = lastStatus.String
	}
	if lastMessage.Valid {
		w.config.LastRunMessage = lastMessage.String
	}
	if lastDuration.Valid {
		w.config.LastRunDurationMs = lastDuration.Int64
	}
	w.mutex.Unlock()
}

// saveConfig saves the config to database
func (w *ScheduledMaintenanceWorker) saveConfig() error {
	w.mutex.RLock()
	cfg := w.config
	w.mutex.RUnlock()

	_, err := w.db.ExecContext(context.Background(), `
		UPDATE scheduled_maintenance_config SET
			enabled = $1,
			interval_hours = $2,
			vacuum_enabled = $3,
			analyze_enabled = $4,
			reindex_enabled = $5,
			next_run = $6
		WHERE id = 1
	`, cfg.Enabled, cfg.IntervalHours, cfg.VacuumEnabled, cfg.AnalyzeEnabled,
		cfg.ReindexEnabled, cfg.NextRun)
	return err
}

// saveRunResult saves the result of a maintenance run
func (w *ScheduledMaintenanceWorker) saveRunResult(status, message string, duration int64) {
	w.mutex.Lock()
	w.config.LastRun = time.Now()
	w.config.LastRunStatus = status
	w.config.LastRunMessage = message
	w.config.LastRunDurationMs = duration
	w.config.NextRun = time.Now().Add(time.Duration(w.config.IntervalHours) * time.Hour)
	w.mutex.Unlock()

	_, err := w.db.ExecContext(context.Background(), `
		UPDATE scheduled_maintenance_config SET
			last_run = $1,
			next_run = $2,
			last_run_status = $3,
			last_run_message = $4,
			last_run_duration_ms = $5
		WHERE id = 1
	`, w.config.LastRun, w.config.NextRun, status, message, duration)
	if err != nil {
		logger.Error("Failed to save maintenance run result: %v", err)
	}
}

// Start starts the scheduled maintenance worker
func (w *ScheduledMaintenanceWorker) Start() {
	w.mutex.Lock()
	if w.running {
		w.mutex.Unlock()
		return
	}
	w.running = true
	w.stopChan = make(chan struct{})
	w.mutex.Unlock()

	go w.runScheduler()
	logger.Info("Scheduled maintenance worker started")
}

// Stop stops the scheduled maintenance worker
func (w *ScheduledMaintenanceWorker) Stop() {
	w.mutex.Lock()
	if !w.running {
		w.mutex.Unlock()
		return
	}
	w.running = false
	close(w.stopChan)
	w.mutex.Unlock()
	logger.Info("Scheduled maintenance worker stopped")
}

// runScheduler is the main scheduler loop
func (w *ScheduledMaintenanceWorker) runScheduler() {
	ticker := time.NewTicker(1 * time.Minute) // Check every minute
	defer ticker.Stop()

	for {
		select {
		case <-w.stopChan:
			return
		case <-ticker.C:
			w.mutex.RLock()
			enabled := w.config.Enabled
			nextRun := w.config.NextRun
			w.mutex.RUnlock()

			if !enabled {
				continue
			}

			// Check if it's time to run
			if time.Now().After(nextRun) {
				w.runMaintenance()
			}
		}
	}
}

// runMaintenance executes the scheduled maintenance operations
// runMaintenance runs one maintenance pass unless one is already running.
func (w *ScheduledMaintenanceWorker) runMaintenance() {
	if !w.runMu.TryLock() {
		logger.Info("Scheduled maintenance skipped: a run is already in progress")
		return
	}
	defer w.runMu.Unlock()
	w.doMaintenance()
}

// startRunInBackground starts a maintenance pass in the background and
// reports false when one is already running.
func (w *ScheduledMaintenanceWorker) startRunInBackground() bool {
	if !w.runMu.TryLock() {
		return false
	}
	go func() {
		defer w.runMu.Unlock()
		w.doMaintenance()
	}()
	return true
}

func (w *ScheduledMaintenanceWorker) doMaintenance() {
	w.mutex.RLock()
	vacuum := w.config.VacuumEnabled
	analyze := w.config.AnalyzeEnabled
	reindex := w.config.ReindexEnabled
	w.mutex.RUnlock()

	startTime := time.Now()
	var messages []string
	var hadError bool

	logger.Info("Starting scheduled maintenance run")

	// Run VACUUM if enabled
	if vacuum {
		logger.Info("Scheduled maintenance: Running VACUUM ANALYZE")
		_, err := w.db.ExecContext(context.Background(), "VACUUM ANALYZE")
		if err != nil {
			messages = append(messages, fmt.Sprintf("VACUUM ANALYZE failed: %v", err))
			hadError = true
		} else {
			messages = append(messages, "VACUUM ANALYZE completed")
		}
	}

	// Run ANALYZE if enabled (separate from vacuum)
	if analyze && !vacuum { // Only run separately if vacuum didn't include analyze
		logger.Info("Scheduled maintenance: Running ANALYZE")
		_, err := w.db.ExecContext(context.Background(), "ANALYZE")
		if err != nil {
			messages = append(messages, fmt.Sprintf("ANALYZE failed: %v", err))
			hadError = true
		} else {
			messages = append(messages, "ANALYZE completed")
		}
	}

	// Every run, also without REINDEX: an interrupted one is noticed here.
	n, err := dropReindexLeftovers(context.Background(), w.db, psqlAsAdmin)
	if err != nil {
		messages = append(messages, fmt.Sprintf("removing leftovers of an interrupted REINDEX failed: %v", err))
		hadError = true
	}
	if n > 0 {
		messages = append(messages, fmt.Sprintf("%d leftover index(es) of an interrupted REINDEX removed", n))
	}

	// Run REINDEX if enabled (via sudo -u postgres psql for permissions)
	if reindex {
		logger.Info("Scheduled maintenance: Running REINDEX CONCURRENTLY")
		var dbName string
		_ = w.db.QueryRowContext(context.Background(), `SELECT current_database()`).Scan(&dbName)

		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd := execCommand("sudo", "-u", "postgres", "psql", "-d", dbName, "-c",
			fmt.Sprintf("REINDEX DATABASE CONCURRENTLY %s", dbName))
		output, err := cmd.CombinedOutput()
		if err != nil {
			messages = append(messages, fmt.Sprintf("REINDEX failed: %v - %s", err, string(output)))
			hadError = true
		} else {
			messages = append(messages, "REINDEX completed")
		}
	}

	duration := time.Since(startTime).Milliseconds()
	status := "success"
	if hadError {
		status = "partial_failure"
	}
	if len(messages) == 0 {
		messages = append(messages, "No operations configured")
		status = "skipped"
	}

	message := strings.Join(messages, "; ")
	logger.Info("Scheduled maintenance completed: %s - %s (%dms)", status, message, duration)
	w.saveRunResult(status, message, duration)
}

// reindexLeftoversSQL lists the DROP statements for the half-built indexes an
// interrupted REINDEX CONCURRENTLY leaves behind. No query uses them, but every
// write maintains them, and PostgreSQL never removes them itself. While an index
// is being built, by whomever, nothing is listed: its new index looks the same.
const reindexLeftoversSQL = `
	SELECT format('DROP INDEX CONCURRENTLY IF EXISTS %I.%I', n.nspname, c.relname)
	  FROM pg_index i
	  JOIN pg_class c ON c.oid = i.indexrelid
	  JOIN pg_namespace n ON n.oid = c.relnamespace
	 WHERE NOT i.indisvalid
	   AND n.nspname IN ('public', 'pg_toast')
	   AND c.relname ~ '_cc(new|old)[0-9]*$'
	   AND NOT EXISTS (SELECT 1 FROM pg_stat_progress_create_index)
	   AND NOT EXISTS (SELECT 1 FROM pg_stat_activity WHERE state = 'active' AND query ILIKE 'reindex%')
	 ORDER BY 1`

// psqlAsAdmin runs one statement as the database administrator, like the
// REINDEX itself: the gateway's own database user may not touch pg_toast.
func psqlAsAdmin(ctx context.Context, db *sql.DB, statement string) error {
	var dbName string
	if err := db.QueryRowContext(ctx, `SELECT current_database()`).Scan(&dbName); err != nil {
		return err
	}
	// #nosec G204 -- constant command; the statement is built by the database with quoted identifiers
	output, err := execCommand("sudo", "-u", "postgres", "psql", "-d", dbName, "-v", "ON_ERROR_STOP=1", "-c", statement).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w - %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// dropReindexLeftovers removes them with run and returns how many. One that
// cannot be removed does not keep the others.
func dropReindexLeftovers(ctx context.Context, db *sql.DB, run func(context.Context, *sql.DB, string) error) (int, error) {
	var drops []string
	rows, err := db.QueryContext(ctx, reindexLeftoversSQL)
	if err := readRows(rows, err, func() error {
		var drop string
		if err := rows.Scan(&drop); err != nil {
			return err
		}
		drops = append(drops, drop)
		return nil
	}); err != nil {
		return 0, fmt.Errorf("list them: %w", err)
	}
	removed := 0
	var errs []error
	for _, drop := range drops {
		if err := run(ctx, db, drop); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", drop, err))
			continue
		}
		removed++
	}
	return removed, errors.Join(errs...)
}

// GetConfig returns the current config
func (w *ScheduledMaintenanceWorker) GetConfig() ScheduledMaintenanceConfig {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.config
}

// UpdateConfig updates the scheduled maintenance config
func (w *ScheduledMaintenanceWorker) UpdateConfig(cfg ScheduledMaintenanceConfig) error {
	w.mutex.Lock()
	wasEnabled := w.config.Enabled
	oldInterval := w.config.IntervalHours
	w.config.Enabled = cfg.Enabled
	w.config.IntervalHours = cfg.IntervalHours
	w.config.VacuumEnabled = cfg.VacuumEnabled
	w.config.AnalyzeEnabled = cfg.AnalyzeEnabled
	w.config.ReindexEnabled = cfg.ReindexEnabled

	// Calculate next run time
	if cfg.Enabled && !wasEnabled {
		w.config.NextRun = time.Now().Add(time.Duration(cfg.IntervalHours) * time.Hour)
	} else if cfg.Enabled && cfg.IntervalHours != oldInterval {
		// A changed interval applies from the last run; it used to wait for
		// the next run planned with the old interval.
		base := w.config.LastRun
		if base.IsZero() {
			base = time.Now()
		}
		w.config.NextRun = base.Add(time.Duration(cfg.IntervalHours) * time.Hour)
	}
	w.mutex.Unlock()

	if err := w.saveConfig(); err != nil {
		return err
	}

	// Start or stop worker based on enabled state
	if cfg.Enabled && !wasEnabled {
		w.Start()
	} else if !cfg.Enabled && wasEnabled {
		w.Stop()
	}

	return nil
}

// HandleGetScheduledConfig returns the scheduled maintenance configuration
func (h *DBMaintenanceAPIHandler) HandleGetScheduledConfig(w http.ResponseWriter, r *http.Request) {
	worker := GetScheduledMaintenanceWorker(h.getDB())
	cfg := worker.GetConfig()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cfg)
}

// HandleUpdateScheduledConfig updates the scheduled maintenance configuration
func (h *DBMaintenanceAPIHandler) HandleUpdateScheduledConfig(w http.ResponseWriter, r *http.Request) {
	var cfg ScheduledMaintenanceConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate interval (1-168 hours = 1 hour to 1 week)
	if cfg.IntervalHours < 1 || cfg.IntervalHours > 168 {
		respondWithError(w, http.StatusBadRequest, "interval_hours must be between 1 and 168", nil)
		return
	}

	worker := GetScheduledMaintenanceWorker(h.getDB())
	if err := worker.UpdateConfig(cfg); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update config", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Scheduled maintenance configuration updated",
		"config":  worker.GetConfig(),
	})
}

// HandleRunScheduledNow runs scheduled maintenance immediately
func (h *DBMaintenanceAPIHandler) HandleRunScheduledNow(w http.ResponseWriter, r *http.Request) {
	worker := GetScheduledMaintenanceWorker(h.getDB())

	if !worker.startRunInBackground() {
		respondWithError(w, http.StatusConflict, "Maintenance is already running", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Scheduled maintenance started in background",
	})
}
