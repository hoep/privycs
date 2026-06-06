package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// GLOBAL MAINTENANCE OPERATION TRACKER
// ============================================================================
// Tracks running maintenance operations so status persists across page reloads

var (
	runningOperations = make(map[string]*RunningOperation)
	operationsMutex   sync.RWMutex
)

// RunningOperation tracks a long-running maintenance operation
type RunningOperation struct {
	ID          string    `json:"id"`
	Operation   string    `json:"operation"`
	TableName   string    `json:"table_name,omitempty"`
	Status      string    `json:"status"` // "running", "completed", "failed"
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
	Progress    string    `json:"progress,omitempty"`
	Message     string    `json:"message,omitempty"`
	Error       string    `json:"error,omitempty"`
}

// setOperationRunning marks an operation as running
func setOperationRunning(opType, tableName string) string {
	operationsMutex.Lock()
	defer operationsMutex.Unlock()

	id := fmt.Sprintf("%s-%d", opType, time.Now().UnixNano())
	runningOperations[opType] = &RunningOperation{
		ID:        id,
		Operation: opType,
		TableName: tableName,
		Status:    "running",
		StartedAt: time.Now(),
		Progress:  "Starting...",
	}
	return id
}

// setOperationCompleted marks an operation as completed
func setOperationCompleted(opType string, success bool, message, errMsg string) {
	operationsMutex.Lock()
	defer operationsMutex.Unlock()

	if op, exists := runningOperations[opType]; exists {
		if success {
			op.Status = "completed"
		} else {
			op.Status = "failed"
		}
		op.CompletedAt = time.Now()
		op.Message = message
		op.Error = errMsg
		op.Progress = ""

		// Keep completed operations for 5 minutes for UI to poll
		go func(opType string) {
			time.Sleep(5 * time.Minute)
			operationsMutex.Lock()
			delete(runningOperations, opType)
			operationsMutex.Unlock()
		}(opType)
	}
}

// getRunningOperations returns all current operations
func getRunningOperations() map[string]*RunningOperation {
	operationsMutex.RLock()
	defer operationsMutex.RUnlock()

	result := make(map[string]*RunningOperation)
	for k, v := range runningOperations {
		result[k] = v
	}
	return result
}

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
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPartialContent)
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
		if !isValidTableName(req.TableName) {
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

		_, err := db.ExecContext(r.Context(), cmdStr)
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
		if !isValidTableName(req.TableName) {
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
		cmd := exec.Command("sudo", sudoArgs...)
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
		if !isValidTableName(tableName) {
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
		cmd := exec.Command("sudo", "-u", "postgres", "psql", "-d", dbName, "-c", sqlCmd)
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
		status.PostgresVersion = extractPgVersion(fullVersion)
	}

	// Check if pg_repack extension is created in database
	var extCount int
	err = db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM pg_extension WHERE extname = 'pg_repack'`).Scan(&extCount)
	status.ExtensionCreated = err == nil && extCount > 0

	// Check if pg_repack binary is available
	cmd := exec.Command("which", "pg_repack")
	if err := cmd.Run(); err == nil {
		status.Installed = true
		// Get version
		versionCmd := exec.Command("pg_repack", "--version")
		if output, err := versionCmd.Output(); err == nil {
			status.Version = strings.TrimSpace(string(output))
		}
	}

	// Determine install command based on OS
	status.CanInstall = true
	pgMajorVersion := extractMajorVersion(status.PostgresVersion)

	switch runtime.GOOS {
	case "linux":
		// Check if it's Debian/Ubuntu based
		if _, err := exec.Command("which", "apt-get").Output(); err == nil {
			status.InstallCommand = fmt.Sprintf("sudo apt-get update && sudo apt-get install -y postgresql-%s-repack", pgMajorVersion)
		} else if _, err := exec.Command("which", "dnf").Output(); err == nil {
			// Fedora/RHEL 8+
			status.InstallCommand = fmt.Sprintf("sudo dnf install -y pg_repack_%s", pgMajorVersion)
		} else if _, err := exec.Command("which", "yum").Output(); err == nil {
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
	cmd := exec.Command("which", "pg_repack")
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
		if !isValidTableName(tableName) {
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

		_, err := db.ExecContext(r.Context(), cmd)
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

func isValidTableName(name string) bool {
	// Allow schema.table format and prevent SQL injection
	// Only allow alphanumeric, underscore, and dot
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '.') {
			return false
		}
	}
	return len(name) > 0 && len(name) < 128
}

func extractPgVersion(fullVersion string) string {
	// Extract version from "PostgreSQL 17.0 on x86_64-pc-linux-gnu..."
	parts := strings.Fields(fullVersion)
	if len(parts) >= 2 {
		return parts[1]
	}
	return "unknown"
}

func extractMajorVersion(version string) string {
	// Extract major version from "17.0" -> "17"
	parts := strings.Split(version, ".")
	if len(parts) >= 1 {
		return parts[0]
	}
	return "17" // Default to 17 if unknown
}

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
func (w *ScheduledMaintenanceWorker) runMaintenance() {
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

	// Run REINDEX if enabled (via sudo -u postgres psql for permissions)
	if reindex {
		logger.Info("Scheduled maintenance: Running REINDEX CONCURRENTLY")
		var dbName string
		_ = w.db.QueryRowContext(context.Background(), `SELECT current_database()`).Scan(&dbName)

		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd := exec.Command("sudo", "-u", "postgres", "psql", "-d", dbName, "-c",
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
	w.config.Enabled = cfg.Enabled
	w.config.IntervalHours = cfg.IntervalHours
	w.config.VacuumEnabled = cfg.VacuumEnabled
	w.config.AnalyzeEnabled = cfg.AnalyzeEnabled
	w.config.ReindexEnabled = cfg.ReindexEnabled

	// Calculate next run time
	if cfg.Enabled && !wasEnabled {
		w.config.NextRun = time.Now().Add(time.Duration(cfg.IntervalHours) * time.Hour)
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

	go worker.runMaintenance()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Scheduled maintenance started in background",
	})
}
