package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/pgutil"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DATABASE MAINTENANCE API HANDLERS
// ============================================================================
//
// This file implements HTTP handlers for database maintenance operations:
// - DB health analysis (bloat, dead tuples, table sizes)
// - VACUUM operations (standard, full, analyze)
// - pg_repack operations (online table reorganization)
// - Autovacuum configuration viewing
// - pg_repack installation status and installer
//
// All operations require admin role for security.

// DBMaintenanceAPIHandler handles database maintenance API requests
type DBMaintenanceAPIHandler struct {
	getDB func() *sql.DB
}

// NewDBMaintenanceAPIHandler creates a new handler
func NewDBMaintenanceAPIHandler(getDB func() *sql.DB) *DBMaintenanceAPIHandler {
	return &DBMaintenanceAPIHandler{getDB: getDB}
}

// TableHealthInfo contains health metrics for a single table
type TableHealthInfo struct {
	SchemaName      string  `json:"schema_name"`
	TableName       string  `json:"table_name"`
	FullTableName   string  `json:"full_table_name"`
	TotalSizeBytes  int64   `json:"total_size_bytes"`
	TotalSizeHuman  string  `json:"total_size_human"`
	TableSizeBytes  int64   `json:"table_size_bytes"`
	TableSizeHuman  string  `json:"table_size_human"`
	IndexSizeBytes  int64   `json:"index_size_bytes"`
	IndexSizeHuman  string  `json:"index_size_human"`
	LiveTuples      int64   `json:"live_tuples"`
	DeadTuples      int64   `json:"dead_tuples"`
	DeadTupleRatio  float64 `json:"dead_tuple_ratio"`
	LastVacuum      *string `json:"last_vacuum"`
	LastAutoVacuum  *string `json:"last_autovacuum"`
	LastAnalyze     *string `json:"last_analyze"`
	LastAutoAnalyze *string `json:"last_autoanalyze"`
	VacuumCount     int64   `json:"vacuum_count"`
	AutoVacuumCount int64   `json:"autovacuum_count"`
	BloatPercent    float64 `json:"bloat_percent,omitempty"`
	BloatBytes      int64   `json:"bloat_bytes,omitempty"`
}

// DBHealthOverview contains overall database health metrics
type DBHealthOverview struct {
	DatabaseName       string            `json:"database_name"`
	DatabaseSizeBytes  int64             `json:"database_size_bytes"`
	DatabaseSizeHuman  string            `json:"database_size_human"`
	TotalTables        int               `json:"total_tables"`
	TotalDeadTuples    int64             `json:"total_dead_tuples"`
	TablesNeedVacuum   int               `json:"tables_need_vacuum"`
	TablesHighBloat    int               `json:"tables_high_bloat"`
	AvgBloatPercent    float64           `json:"avg_bloat_percent"`
	PgRepackInstalled  bool              `json:"pg_repack_installed"`
	PgStatTupleEnabled bool              `json:"pgstattuple_enabled"`
	PostgresVersion    string            `json:"postgres_version"`
	Tables             []TableHealthInfo `json:"tables"`
	AnalyzedAt         time.Time         `json:"analyzed_at"`
}

// AutovacuumConfig contains autovacuum configuration parameters
// Field names match frontend expectations for easier binding
type AutovacuumConfig struct {
	Enabled                      bool    `json:"enabled"`
	AutovacuumVacuumThreshold    int     `json:"autovacuum_vacuum_threshold"`
	AutovacuumAnalyzeThreshold   int     `json:"autovacuum_analyze_threshold"`
	AutovacuumVacuumScaleFactor  float64 `json:"autovacuum_vacuum_scale_factor"`
	AutovacuumAnalyzeScaleFactor float64 `json:"autovacuum_analyze_scale_factor"`
	AutovacuumNaptime            int     `json:"autovacuum_naptime"`
	VacuumCostDelay              int     `json:"vacuum_cost_delay_ms"`
	VacuumCostLimit              int     `json:"vacuum_cost_limit"`
	FreezeMaxAge                 int64   `json:"freeze_max_age"`
	MultixactFreezeMaxAge        int64   `json:"multixact_freeze_max_age"`
	MaxWorkers                   int     `json:"max_workers"`
	WorkMem                      int     `json:"work_mem_kb"`
	MaintenanceWorkMem           string  `json:"maintenance_work_mem"`
}

// VacuumRequest contains parameters for vacuum operations
type VacuumRequest struct {
	TableName string `json:"table_name,omitempty"` // Empty = all tables
	Full      bool   `json:"full"`
	Analyze   bool   `json:"analyze"`
	Verbose   bool   `json:"verbose"`
}

// RepackRequest contains parameters for pg_repack operations
type RepackRequest struct {
	TableName string `json:"table_name,omitempty"` // Empty = all tables
	IndexOnly bool   `json:"index_only"`
}

// OperationResult contains result of a maintenance operation
type OperationResult struct {
	Success        bool      `json:"success"`
	Operation      string    `json:"operation"`
	TableName      string    `json:"table_name,omitempty"`
	Message        string    `json:"message"`
	DurationMs     int64     `json:"duration_ms"`
	RowsProcessed  int64     `json:"rows_processed,omitempty"`
	SpaceReclaimed string    `json:"space_reclaimed,omitempty"`
	StartedAt      time.Time `json:"started_at"`
	CompletedAt    time.Time `json:"completed_at"`
	Error          string    `json:"error,omitempty"`
}

// PgRepackStatus contains pg_repack installation status
type PgRepackStatus struct {
	Installed        bool   `json:"installed"`
	ExtensionCreated bool   `json:"extension_created"`
	Version          string `json:"version,omitempty"`
	CanInstall       bool   `json:"can_install"`
	OSType           string `json:"os_type"`
	PostgresVersion  string `json:"postgres_version"`
	InstallCommand   string `json:"install_command,omitempty"`
}

// HandleGetDBHealth returns comprehensive database health analysis
func (h *DBMaintenanceAPIHandler) HandleGetDBHealth(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	overview := DBHealthOverview{
		AnalyzedAt: time.Now(),
		Tables:     []TableHealthInfo{},
	}

	// Get database name and size
	err := db.QueryRowContext(r.Context(), `SELECT current_database(), pg_database_size(current_database())`).Scan(
		&overview.DatabaseName, &overview.DatabaseSizeBytes)
	if err != nil {
		logger.Error("Failed to get database info: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get database info", nil)
		return
	}
	overview.DatabaseSizeHuman = services.FormatBytes(overview.DatabaseSizeBytes)

	// Get PostgreSQL version
	err = db.QueryRowContext(r.Context(), `SELECT version()`).Scan(&overview.PostgresVersion)
	if err != nil {
		overview.PostgresVersion = "Unknown"
	}

	// Check if pg_repack extension is installed
	var pgRepackCount int
	err = db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM pg_extension WHERE extname = 'pg_repack'`).Scan(&pgRepackCount)
	overview.PgRepackInstalled = err == nil && pgRepackCount > 0

	// Check if pgstattuple extension is available
	var pgStatTupleCount int
	err = db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM pg_extension WHERE extname = 'pgstattuple'`).Scan(&pgStatTupleCount)
	overview.PgStatTupleEnabled = err == nil && pgStatTupleCount > 0

	// Get table statistics
	rows, err := db.QueryContext(r.Context(), `
		SELECT
			schemaname,
			relname,
			pg_total_relation_size(quote_ident(schemaname) || '.' || quote_ident(relname)) as total_size,
			pg_table_size(quote_ident(schemaname) || '.' || quote_ident(relname)) as table_size,
			pg_indexes_size(quote_ident(schemaname) || '.' || quote_ident(relname)) as index_size,
			COALESCE(n_live_tup, 0) as live_tuples,
			COALESCE(n_dead_tup, 0) as dead_tuples,
			last_vacuum,
			last_autovacuum,
			last_analyze,
			last_autoanalyze,
			COALESCE(vacuum_count, 0) as vacuum_count,
			COALESCE(autovacuum_count, 0) as autovacuum_count
		FROM pg_stat_user_tables
		WHERE schemaname = 'public'
		ORDER BY pg_total_relation_size(quote_ident(schemaname) || '.' || quote_ident(relname)) DESC
	`)
	if err != nil {
		logger.Error("Failed to get table stats: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get table statistics", nil)
		return
	}
	defer rows.Close()

	var totalDeadTuples int64
	var tablesNeedVacuum int
	var totalBloatPercent float64
	var tablesWithBloat int

	for rows.Next() {
		var table TableHealthInfo
		var lastVacuum, lastAutoVacuum, lastAnalyze, lastAutoAnalyze sql.NullTime

		err := rows.Scan(
			&table.SchemaName,
			&table.TableName,
			&table.TotalSizeBytes,
			&table.TableSizeBytes,
			&table.IndexSizeBytes,
			&table.LiveTuples,
			&table.DeadTuples,
			&lastVacuum,
			&lastAutoVacuum,
			&lastAnalyze,
			&lastAutoAnalyze,
			&table.VacuumCount,
			&table.AutoVacuumCount,
		)
		if err != nil {
			logger.Error("Failed to scan table row: %v", err)
			continue
		}

		table.FullTableName = fmt.Sprintf("%s.%s", table.SchemaName, table.TableName)
		table.TotalSizeHuman = services.FormatBytes(table.TotalSizeBytes)
		table.TableSizeHuman = services.FormatBytes(table.TableSizeBytes)
		table.IndexSizeHuman = services.FormatBytes(table.IndexSizeBytes)

		// Calculate dead tuple ratio
		if table.LiveTuples > 0 {
			table.DeadTupleRatio = float64(table.DeadTuples) / float64(table.LiveTuples+table.DeadTuples) * 100
		}

		// Format timestamps
		if lastVacuum.Valid {
			t := lastVacuum.Time.Format(time.RFC3339)
			table.LastVacuum = &t
		}
		if lastAutoVacuum.Valid {
			t := lastAutoVacuum.Time.Format(time.RFC3339)
			table.LastAutoVacuum = &t
		}
		if lastAnalyze.Valid {
			t := lastAnalyze.Time.Format(time.RFC3339)
			table.LastAnalyze = &t
		}
		if lastAutoAnalyze.Valid {
			t := lastAutoAnalyze.Time.Format(time.RFC3339)
			table.LastAutoAnalyze = &t
		}

		// Estimate bloat using dead tuple ratio as proxy (actual bloat requires pgstattuple)
		// Dead tuple ratio > 10% is often considered high
		table.BloatPercent = table.DeadTupleRatio
		if table.DeadTupleRatio > 0 {
			table.BloatBytes = int64(float64(table.TableSizeBytes) * (table.DeadTupleRatio / 100))
		}

		totalDeadTuples += table.DeadTuples
		if table.DeadTupleRatio > 10 {
			tablesNeedVacuum++
		}
		if table.BloatPercent > 20 {
			overview.TablesHighBloat++
		}
		if table.BloatPercent > 0 {
			totalBloatPercent += table.BloatPercent
			tablesWithBloat++
		}

		overview.Tables = append(overview.Tables, table)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to get table stats: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get table statistics", nil)
		return
	}

	overview.TotalTables = len(overview.Tables)
	overview.TotalDeadTuples = totalDeadTuples
	overview.TablesNeedVacuum = tablesNeedVacuum
	if tablesWithBloat > 0 {
		overview.AvgBloatPercent = totalBloatPercent / float64(tablesWithBloat)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(overview)
}

// HandleGetAutovacuumConfig returns current autovacuum configuration
func (h *DBMaintenanceAPIHandler) HandleGetAutovacuumConfig(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	config := AutovacuumConfig{}

	// Query autovacuum settings
	rows, err := db.QueryContext(r.Context(), `
		SELECT name, setting FROM pg_settings
		WHERE name IN (
			'autovacuum',
			'autovacuum_vacuum_threshold',
			'autovacuum_vacuum_scale_factor',
			'autovacuum_vacuum_cost_delay',
			'autovacuum_vacuum_cost_limit',
			'autovacuum_analyze_threshold',
			'autovacuum_analyze_scale_factor',
			'autovacuum_freeze_max_age',
			'autovacuum_multixact_freeze_max_age',
			'autovacuum_naptime',
			'autovacuum_max_workers',
			'autovacuum_work_mem',
			'maintenance_work_mem'
		)
	`)
	if err != nil {
		logger.Error("Failed to get autovacuum config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get autovacuum configuration", nil)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var name, setting string
		if err := rows.Scan(&name, &setting); err != nil {
			continue
		}

		switch name {
		case "autovacuum":
			config.Enabled = setting == "on"
		case "autovacuum_vacuum_threshold":
			_, _ = fmt.Sscanf(setting, "%d", &config.AutovacuumVacuumThreshold)
		case "autovacuum_vacuum_scale_factor":
			_, _ = fmt.Sscanf(setting, "%f", &config.AutovacuumVacuumScaleFactor)
		case "autovacuum_vacuum_cost_delay":
			_, _ = fmt.Sscanf(setting, "%d", &config.VacuumCostDelay)
		case "autovacuum_vacuum_cost_limit":
			_, _ = fmt.Sscanf(setting, "%d", &config.VacuumCostLimit)
		case "autovacuum_analyze_threshold":
			_, _ = fmt.Sscanf(setting, "%d", &config.AutovacuumAnalyzeThreshold)
		case "autovacuum_analyze_scale_factor":
			_, _ = fmt.Sscanf(setting, "%f", &config.AutovacuumAnalyzeScaleFactor)
		case "autovacuum_freeze_max_age":
			_, _ = fmt.Sscanf(setting, "%d", &config.FreezeMaxAge)
		case "autovacuum_multixact_freeze_max_age":
			_, _ = fmt.Sscanf(setting, "%d", &config.MultixactFreezeMaxAge)
		case "autovacuum_naptime":
			_, _ = fmt.Sscanf(setting, "%d", &config.AutovacuumNaptime)
		case "autovacuum_max_workers":
			_, _ = fmt.Sscanf(setting, "%d", &config.MaxWorkers)
		case "autovacuum_work_mem":
			_, _ = fmt.Sscanf(setting, "%d", &config.WorkMem)
		case "maintenance_work_mem":
			config.MaintenanceWorkMem = setting
		}
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to get autovacuum config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get autovacuum configuration", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(config)
}

// HandleUpdateAutovacuumConfig updates autovacuum configuration using ALTER SYSTEM
// Note: Changes require a PostgreSQL configuration reload (pg_reload_conf()) to take effect
func (h *DBMaintenanceAPIHandler) HandleUpdateAutovacuumConfig(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	var config AutovacuumConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate parameters
	if config.AutovacuumVacuumThreshold < 0 {
		respondWithError(w, http.StatusBadRequest, "autovacuum_vacuum_threshold must be >= 0", nil)
		return
	}
	if config.AutovacuumAnalyzeThreshold < 0 {
		respondWithError(w, http.StatusBadRequest, "autovacuum_analyze_threshold must be >= 0", nil)
		return
	}
	if config.AutovacuumVacuumScaleFactor < 0 || config.AutovacuumVacuumScaleFactor > 1 {
		respondWithError(w, http.StatusBadRequest, "autovacuum_vacuum_scale_factor must be between 0 and 1", nil)
		return
	}
	if config.AutovacuumAnalyzeScaleFactor < 0 || config.AutovacuumAnalyzeScaleFactor > 1 {
		respondWithError(w, http.StatusBadRequest, "autovacuum_analyze_scale_factor must be between 0 and 1", nil)
		return
	}
	if config.AutovacuumNaptime < 1 {
		respondWithError(w, http.StatusBadRequest, "autovacuum_naptime must be >= 1", nil)
		return
	}

	// Apply settings using ALTER SYSTEM (requires superuser)
	var errors []string

	// Update vacuum threshold
	_, err := db.ExecContext(r.Context(), fmt.Sprintf("ALTER SYSTEM SET autovacuum_vacuum_threshold = %d", config.AutovacuumVacuumThreshold))
	if err != nil {
		errors = append(errors, fmt.Sprintf("vacuum_threshold: %v", err))
	}

	// Update analyze threshold
	_, err = db.ExecContext(r.Context(), fmt.Sprintf("ALTER SYSTEM SET autovacuum_analyze_threshold = %d", config.AutovacuumAnalyzeThreshold))
	if err != nil {
		errors = append(errors, fmt.Sprintf("analyze_threshold: %v", err))
	}

	// Update vacuum scale factor
	_, err = db.ExecContext(r.Context(), fmt.Sprintf("ALTER SYSTEM SET autovacuum_vacuum_scale_factor = %f", config.AutovacuumVacuumScaleFactor))
	if err != nil {
		errors = append(errors, fmt.Sprintf("vacuum_scale_factor: %v", err))
	}

	// Update analyze scale factor
	_, err = db.ExecContext(r.Context(), fmt.Sprintf("ALTER SYSTEM SET autovacuum_analyze_scale_factor = %f", config.AutovacuumAnalyzeScaleFactor))
	if err != nil {
		errors = append(errors, fmt.Sprintf("analyze_scale_factor: %v", err))
	}

	// Update naptime
	_, err = db.ExecContext(r.Context(), fmt.Sprintf("ALTER SYSTEM SET autovacuum_naptime = '%ds'", config.AutovacuumNaptime))
	if err != nil {
		errors = append(errors, fmt.Sprintf("naptime: %v", err))
	}

	// Reload PostgreSQL configuration to apply changes
	_, err = db.ExecContext(r.Context(), "SELECT pg_reload_conf()")
	if err != nil {
		errors = append(errors, fmt.Sprintf("pg_reload_conf: %v", err))
	}

	if len(errors) > 0 {
		logger.Error("Failed to update some autovacuum settings: %v", errors)
		// Not 206: a 2xx made the page report "saved" although some of
		// the settings were rejected.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Some settings could not be updated",
			"errors":  errors,
		})
		return
	}

	logger.Info("Autovacuum configuration updated successfully")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Autovacuum configuration updated and reloaded",
	})
}

// HandleRunVacuum executes a VACUUM operation
func (h *DBMaintenanceAPIHandler) HandleRunVacuum(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	var req VacuumRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Build operation key for tracking
	opKey := "vacuum"
	if req.Full {
		opKey = "vacuum_full"
	}

	// Check if vacuum is already running
	ops := getRunningOperations()
	if op, exists := ops[opKey]; exists && op.Status == "running" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":   false,
			"message":   "VACUUM is already running",
			"operation": op,
		})
		return
	}

	// Build VACUUM command
	var cmd strings.Builder
	var opName string
	cmd.WriteString("VACUUM")
	if req.Full {
		cmd.WriteString(" FULL")
		opName = "VACUUM FULL"
	} else {
		opName = "VACUUM"
	}
	if req.Analyze {
		cmd.WriteString(" ANALYZE")
		opName += " ANALYZE"
	}
	if req.Verbose {
		cmd.WriteString(" VERBOSE")
	}

	tableName := ""
	if req.TableName != "" {
		// Validate table name to prevent SQL injection
		if !pgutil.IsValidTableName(req.TableName) {
			respondWithError(w, http.StatusBadRequest, "Invalid table name", nil)
			return
		}
		cmd.WriteString(" ")
		cmd.WriteString(req.TableName)
		tableName = req.TableName
	}

	cmdStr := cmd.String()

	// Mark operation as running
	opID := setOperationRunning(opKey, tableName)

	// Execute VACUUM ASYNCHRONOUSLY
	go func() {
		logger.Info("Starting async %s: %s", opName, cmdStr)
		startTime := time.Now()

		// Own context: r.Context() is cancelled as soon as this handler
		// returns, which made lib/pq cancel the VACUUM right after it began.
		_, err := db.ExecContext(context.Background(), cmdStr)
		duration := time.Since(startTime)

		if err != nil {
			errMsg := fmt.Sprintf("%s failed: %v", opName, err)
			logger.Error("%s", errMsg)
			setOperationCompleted(opKey, false, "", errMsg)
		} else {
			msg := fmt.Sprintf("%s completed successfully in %s", opName, duration.Round(time.Millisecond))
			logger.Info("%s", msg)
			setOperationCompleted(opKey, true, msg, "")
		}
	}()

	// Return immediately with operation ID
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"message":      fmt.Sprintf("%s started in background", opName),
		"operation_id": opID,
		"async":        true,
	})
}

// HandleRunRepack executes a pg_repack operation ASYNCHRONOUSLY
// Returns immediately with operation ID, client polls /maintenance/db/operations for status
func (h *DBMaintenanceAPIHandler) HandleRunRepack(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	// Check if pg_repack is already running
	ops := getRunningOperations()
	if op, exists := ops["repack"]; exists && op.Status == "running" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":   false,
			"message":   "pg_repack is already running",
			"operation": op,
		})
		return
	}

	// First check if pg_repack is installed
	var count int
	err := db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM pg_extension WHERE extname = 'pg_repack'`).Scan(&count)
	if err != nil || count == 0 {
		respondWithError(w, http.StatusBadRequest, "pg_repack extension not installed. Please install it first.", nil)
		return
	}

	var req RepackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Get database name
	var dbName string
	_ = db.QueryRowContext(r.Context(), `SELECT current_database()`).Scan(&dbName)

	// Build pg_repack command
	args := []string{"-d", dbName}
	tableName := ""
	if req.TableName != "" {
		if !pgutil.IsValidTableName(req.TableName) {
			respondWithError(w, http.StatusBadRequest, "Invalid table name", nil)
			return
		}
		args = append(args, "-t", req.TableName)
		tableName = req.TableName
	}
	if req.IndexOnly {
		args = append(args, "--only-indexes")
	}

	// Mark operation as running
	opID := setOperationRunning("repack", tableName)

	// Execute pg_repack ASYNCHRONOUSLY in a goroutine
	go func() {
		logger.Info("Starting async pg_repack: sudo -u postgres pg_repack %s", strings.Join(args, " "))

		startTime := time.Now()

		// Execute pg_repack with sudo -u postgres (required for superuser access)
		sudoArgs := append([]string{"-u", "postgres", "pg_repack"}, args...)
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd := execCommand("sudo", sudoArgs...)
		output, err := cmd.CombinedOutput()

		duration := time.Since(startTime)

		if err != nil {
			errMsg := fmt.Sprintf("pg_repack failed: %v - %s", err, string(output))
			logger.Error("%s", errMsg)
			setOperationCompleted("repack", false, "", errMsg)
		} else {
			msg := fmt.Sprintf("pg_repack completed successfully in %s", duration.Round(time.Second))
			logger.Info("%s", msg)
			setOperationCompleted("repack", true, msg, "")
		}
	}()

	// Return immediately with operation ID
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"message":      "pg_repack started in background",
		"operation_id": opID,
		"async":        true,
	})
}

// HandleGetMaintenanceOperations returns status of all running/recent maintenance operations
func (h *DBMaintenanceAPIHandler) HandleGetMaintenanceOperations(w http.ResponseWriter, r *http.Request) {
	ops := getRunningOperations()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"operations": ops,
	})
}

// HandleRunReindex executes a REINDEX operation ASYNCHRONOUSLY
// Uses sudo -u postgres psql to run with database owner privileges
func (h *DBMaintenanceAPIHandler) HandleRunReindex(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	// Check if reindex is already running
	ops := getRunningOperations()
	if op, exists := ops["reindex"]; exists && op.Status == "running" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":   false,
			"message":   "REINDEX is already running",
			"operation": op,
		})
		return
	}

	tableName := r.URL.Query().Get("table")

	// Get current database name
	var dbName string
	_ = db.QueryRowContext(r.Context(), `SELECT current_database()`).Scan(&dbName)

	var sqlCmd string
	if tableName != "" {
		if !pgutil.IsValidTableName(tableName) {
			respondWithError(w, http.StatusBadRequest, "Invalid table name", nil)
			return
		}
		sqlCmd = fmt.Sprintf("REINDEX TABLE CONCURRENTLY %s", tableName)
	} else {
		sqlCmd = fmt.Sprintf("REINDEX DATABASE CONCURRENTLY %s", dbName)
	}

	// Mark operation as running
	opID := setOperationRunning("reindex", tableName)

	// Execute REINDEX ASYNCHRONOUSLY via sudo -u postgres psql
	// This is required because REINDEX DATABASE needs database owner privileges
	go func() {
		logger.Info("Starting async REINDEX via psql: %s", sqlCmd)
		startTime := time.Now()

		// Execute via sudo -u postgres psql (required for owner privileges)
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd := execCommand("sudo", "-u", "postgres", "psql", "-d", dbName, "-c", sqlCmd)
		output, err := cmd.CombinedOutput()

		duration := time.Since(startTime)

		if err != nil {
			errMsg := fmt.Sprintf("REINDEX failed: %v - %s", err, string(output))
			logger.Error("%s", errMsg)
			setOperationCompleted("reindex", false, "", errMsg)
		} else {
			msg := fmt.Sprintf("REINDEX completed successfully in %s", duration.Round(time.Millisecond))
			logger.Info("%s - Output: %s", msg, string(output))
			setOperationCompleted("reindex", true, msg, "")
		}
	}()

	// Return immediately with operation ID
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"message":      "REINDEX started in background",
		"operation_id": opID,
		"async":        true,
	})
}

// HandleGetPgRepackStatus returns pg_repack installation status and install command
func (h *DBMaintenanceAPIHandler) HandleGetPgRepackStatus(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	status := PgRepackStatus{
		OSType: runtime.GOOS,
	}

	// Get PostgreSQL version
	var fullVersion string
	err := db.QueryRowContext(r.Context(), `SELECT version()`).Scan(&fullVersion)
	if err == nil {
		status.PostgresVersion = pgutil.ExtractPgVersion(fullVersion)
	}

	// Check if pg_repack extension is created in database
	var extCount int
	err = db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM pg_extension WHERE extname = 'pg_repack'`).Scan(&extCount)
	status.ExtensionCreated = err == nil && extCount > 0

	// Check if pg_repack binary is available
	cmd := execCommand("which", "pg_repack")
	if err := cmd.Run(); err == nil {
		status.Installed = true
		// Get version
		versionCmd := execCommand("pg_repack", "--version")
		if output, err := versionCmd.Output(); err == nil {
			status.Version = strings.TrimSpace(string(output))
		}
	}

	// Determine install command based on OS
	status.CanInstall = true
	pgMajorVersion := pgutil.ExtractMajorVersion(status.PostgresVersion)

	switch runtime.GOOS {
	case "linux":
		// Check if it's Debian/Ubuntu based
		if _, err := execCommand("which", "apt-get").Output(); err == nil {
			status.InstallCommand = fmt.Sprintf("sudo apt-get update && sudo apt-get install -y postgresql-%s-repack", pgMajorVersion)
		} else if _, err := execCommand("which", "dnf").Output(); err == nil {
			// Fedora/RHEL 8+
			status.InstallCommand = fmt.Sprintf("sudo dnf install -y pg_repack_%s", pgMajorVersion)
		} else if _, err := execCommand("which", "yum").Output(); err == nil {
			// CentOS/RHEL 7
			status.InstallCommand = fmt.Sprintf("sudo yum install -y pg_repack_%s", pgMajorVersion)
		} else {
			status.InstallCommand = "# Manual installation required - check https://reorg.github.io/pg_repack/"
			status.CanInstall = false
		}
	case "darwin":
		status.InstallCommand = "brew install pg_repack"
	default:
		status.InstallCommand = "# Platform not supported for automatic installation"
		status.CanInstall = false
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(status)
}

// HandleInstallPgRepack attempts to install pg_repack
func (h *DBMaintenanceAPIHandler) HandleInstallPgRepack(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	result := OperationResult{
		Operation: "Install pg_repack",
		StartedAt: time.Now(),
	}

	// First check if extension is already created
	var extCount int
	_ = db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM pg_extension WHERE extname = 'pg_repack'`).Scan(&extCount)
	if extCount > 0 {
		result.Success = true
		result.Message = "pg_repack extension already installed"
		result.CompletedAt = time.Now()
		result.DurationMs = result.CompletedAt.Sub(result.StartedAt).Milliseconds()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
		return
	}

	// Check if pg_repack package is installed
	cmd := execCommand("which", "pg_repack")
	if err := cmd.Run(); err != nil {
		result.Success = false
		result.Error = "pg_repack binary not found"
		result.Message = "Please install the pg_repack package first using your system package manager"
		result.CompletedAt = time.Now()
		result.DurationMs = result.CompletedAt.Sub(result.StartedAt).Milliseconds()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
		return
	}

	// Create extension in database
	_, err := db.ExecContext(r.Context(), `CREATE EXTENSION IF NOT EXISTS pg_repack`)
	result.CompletedAt = time.Now()
	result.DurationMs = result.CompletedAt.Sub(result.StartedAt).Milliseconds()

	if err != nil {
		result.Success = false
		result.Error = err.Error()
		result.Message = fmt.Sprintf("Failed to create pg_repack extension: %v", err)
		logger.Error("Failed to create pg_repack extension: %v", err)
	} else {
		result.Success = true
		result.Message = "pg_repack extension created successfully"
		logger.Info("pg_repack extension created successfully")
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

// HandleRunAnalyze executes ANALYZE to update statistics
func (h *DBMaintenanceAPIHandler) HandleRunAnalyze(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	// Check if analyze is already running
	ops := getRunningOperations()
	if op, exists := ops["analyze"]; exists && op.Status == "running" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":   false,
			"message":   "ANALYZE is already running",
			"operation": op,
		})
		return
	}

	tableName := r.URL.Query().Get("table")

	var cmd string
	if tableName != "" {
		if !pgutil.IsValidTableName(tableName) {
			respondWithError(w, http.StatusBadRequest, "Invalid table name", nil)
			return
		}
		cmd = fmt.Sprintf("ANALYZE %s", tableName)
	} else {
		cmd = "ANALYZE"
	}

	// Mark operation as running
	opID := setOperationRunning("analyze", tableName)

	// Execute ANALYZE ASYNCHRONOUSLY
	go func() {
		logger.Info("Starting async ANALYZE: %s", cmd)
		startTime := time.Now()

		// Own context: r.Context() is cancelled as soon as this handler
		// returns, which made lib/pq cancel the ANALYZE right after it began.
		_, err := db.ExecContext(context.Background(), cmd)
		duration := time.Since(startTime)

		if err != nil {
			errMsg := fmt.Sprintf("ANALYZE failed: %v", err)
			logger.Error("%s", errMsg)
			setOperationCompleted("analyze", false, "", errMsg)
		} else {
			msg := fmt.Sprintf("ANALYZE completed successfully in %s", duration.Round(time.Millisecond))
			logger.Info("%s", msg)
			setOperationCompleted("analyze", true, msg, "")
		}
	}()

	// Return immediately with operation ID
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"message":      "ANALYZE started in background",
		"operation_id": opID,
		"async":        true,
	})
}

// Helper functions
// Note: formatBytes is defined in database_data_converters.go
// Note: isValidTableName, extractPgVersion, extractMajorVersion moved to
// internal/gateway/pgutil.
