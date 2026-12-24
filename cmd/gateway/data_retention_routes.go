package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/dataretention/application/usecases"
	"github.com/hoep/privycs/internal/dataretention/infrastructure/persistence"
	dataretentionhttp "github.com/hoep/privycs/internal/dataretention/interfaces/http"
)

// DataRetentionAPIHandler wraps the data retention handler for gateway integration
type DataRetentionAPIHandler struct {
	handler        *dataretentionhttp.RetentionHandler
	storageHandler *dataretentionhttp.StorageHandler
	gateway        *Gateway
}

// NewDataRetentionAPIHandler creates a new data retention API handler
func NewDataRetentionAPIHandler(gateway *Gateway) *DataRetentionAPIHandler {
	// Get database connection
	db := gateway.dbManager.GetDB()

	// Initialize persistence layer
	retentionRepo := persistence.NewPostgresRetentionConfigRepository(db)
	tableConfigRepo := persistence.NewPostgresTableConfigRepository(db)
	storageHistoryRepo := persistence.NewPostgresStorageHistoryRepository(db)
	jobLogRepo := persistence.NewPostgresJobLogRepository(db)

	// Initialize use cases
	getConfigUC := usecases.NewGetActiveConfigUseCase(retentionRepo)
	updateConfigUC := usecases.NewUpdateRetentionConfigUseCase(retentionRepo)
	applyPresetUC := usecases.NewApplyPresetUseCase(retentionRepo)
	getStorageStatusUC := usecases.NewGetStorageStatusUseCase(retentionRepo, tableConfigRepo, storageHistoryRepo)
	triggerAggregationUC := usecases.NewTriggerAggregationUseCase(jobLogRepo, db)

	// Create handlers
	handler := dataretentionhttp.NewRetentionHandler(
		getConfigUC,
		applyPresetUC,
		updateConfigUC,
		getStorageStatusUC,
		triggerAggregationUC,
	)

	storageHandler := dataretentionhttp.NewStorageHandler(db)

	return &DataRetentionAPIHandler{
		handler:        handler,
		storageHandler: storageHandler,
		gateway:        gateway,
	}
}

// RegisterDataRetentionRoutes registers all data retention API routes with authentication
func (h *DataRetentionAPIHandler) RegisterDataRetentionRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Configuration endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/config",
		authMiddleware.RequireAdmin(h.handleGetConfig)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/config",
		authMiddleware.RequireAdmin(h.handleUpdateConfig)).Methods("PUT", "OPTIONS")

	// Preset endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/presets",
		authMiddleware.RequireAdmin(h.handleGetPresets)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/presets/apply",
		authMiddleware.RequireAdmin(h.handleApplyPreset)).Methods("POST", "OPTIONS")

	// Storage status endpoint (protected)
	router.HandleFunc("/api/v1/data-retention/storage/status",
		authMiddleware.RequireAdmin(h.handleGetStorageStatus)).Methods("GET", "OPTIONS")

	// Aggregation endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/aggregate",
		authMiddleware.RequireAdmin(h.handleTriggerAggregation)).Methods("POST", "OPTIONS")

	// Storage snapshot endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/storage/snapshot",
		authMiddleware.RequireAdmin(h.handleRecordSnapshot)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/storage/history",
		authMiddleware.RequireAdmin(h.handleGetStorageHistory)).Methods("GET", "OPTIONS")

	// Snapshot configuration endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/storage/snapshot-config",
		authMiddleware.RequireAdmin(h.handleGetSnapshotConfig)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/storage/snapshot-config",
		authMiddleware.RequireAdmin(h.handleUpdateSnapshotConfig)).Methods("PUT", "OPTIONS")

	// Aggregation worker configuration endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/aggregation-config",
		authMiddleware.RequireAdmin(h.handleGetAggregationConfig)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/aggregation-config",
		authMiddleware.RequireAdmin(h.handleUpdateAggregationConfig)).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/aggregation-config/history",
		authMiddleware.RequireAdmin(h.handleGetAggregationConfigHistory)).Methods("GET", "OPTIONS")

	// Job history endpoint (protected)
	router.HandleFunc("/api/v1/data-retention/jobs",
		authMiddleware.RequireAdmin(h.handleGetJobHistory)).Methods("GET", "OPTIONS")

}

// HTTP Handler wrapper methods - these delegate to the internal handlers

func (h *DataRetentionAPIHandler) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	h.handler.GetActiveConfig(w, r)
}

func (h *DataRetentionAPIHandler) handleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	h.handler.UpdateConfig(w, withRetentionActor(r))
}

func (h *DataRetentionAPIHandler) handleGetPresets(w http.ResponseWriter, r *http.Request) {
	h.handler.GetPresetList(w, r)
}

func (h *DataRetentionAPIHandler) handleApplyPreset(w http.ResponseWriter, r *http.Request) {
	h.handler.ApplyPreset(w, withRetentionActor(r))
}

func (h *DataRetentionAPIHandler) handleGetStorageStatus(w http.ResponseWriter, r *http.Request) {
	h.handler.GetStorageStatus(w, r)
}

func (h *DataRetentionAPIHandler) handleTriggerAggregation(w http.ResponseWriter, r *http.Request) {
	h.handler.TriggerAggregation(w, r)
}

func (h *DataRetentionAPIHandler) handleRecordSnapshot(w http.ResponseWriter, r *http.Request) {
	h.storageHandler.RecordSnapshot(w, r)
}

func (h *DataRetentionAPIHandler) handleGetStorageHistory(w http.ResponseWriter, r *http.Request) {
	h.storageHandler.GetStorageHistory(w, r)
}

func (h *DataRetentionAPIHandler) handleGetSnapshotConfig(w http.ResponseWriter, r *http.Request) {
	h.storageHandler.GetSnapshotConfig(w, r)
}

func (h *DataRetentionAPIHandler) handleUpdateSnapshotConfig(w http.ResponseWriter, r *http.Request) {
	h.storageHandler.UpdateSnapshotConfig(w, withRetentionActor(r))
}

func (h *DataRetentionAPIHandler) handleGetAggregationConfig(w http.ResponseWriter, r *http.Request) {
	h.gateway.GetAggregationConfig(w, r)
}

func (h *DataRetentionAPIHandler) handleUpdateAggregationConfig(w http.ResponseWriter, r *http.Request) {
	h.gateway.UpdateAggregationConfig(w, r)
}

func (h *DataRetentionAPIHandler) handleGetAggregationConfigHistory(w http.ResponseWriter, r *http.Request) {
	h.gateway.GetAggregationConfigHistory(w, r)
}

func (h *DataRetentionAPIHandler) handleGetJobHistory(w http.ResponseWriter, r *http.Request) {
	// Get query parameters for filtering
	jobType := r.URL.Query().Get("job_type")
	status := r.URL.Query().Get("status")
	limit := 50 // default limit

	// Build query
	query := `
		SELECT id, job_name, job_type, tier, start_time, end_time, duration_ms,
		       status, rows_deleted, rows_processed, triggered_by, is_dry_run, error_message
		FROM data_retention_job_log
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 1

	if jobType != "" {
		query += fmt.Sprintf(" AND job_type = $%d", argCount)
		args = append(args, jobType)
		argCount++
	}

	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, status)
		argCount++
	}

	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY start_time DESC LIMIT $%d", argCount)
	args = append(args, limit)

	// Execute query
	db := h.gateway.dbManager.GetDB()
	rows, err := db.QueryContext(r.Context(), query, args...)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}
	defer rows.Close()

	// Parse results
	type JobLog struct {
		ID            int64   `json:"id"`
		JobName       string  `json:"job_name"`
		JobType       string  `json:"job_type"`
		Tier          string  `json:"tier"`
		StartTime     string  `json:"start_time"`
		EndTime       *string `json:"end_time"`
		DurationMs    *int    `json:"duration_ms"`
		Status        string  `json:"status"`
		RowsDeleted   *int    `json:"rows_deleted"`
		RowsProcessed *int    `json:"rows_processed"`
		TriggeredBy   string  `json:"triggered_by"`
		IsDryRun      bool    `json:"is_dry_run"`
		ErrorMessage  *string `json:"error_message"`
	}

	var jobs []JobLog
	for rows.Next() {
		var job JobLog
		err := rows.Scan(
			&job.ID, &job.JobName, &job.JobType, &job.Tier, &job.StartTime,
			&job.EndTime, &job.DurationMs, &job.Status, &job.RowsDeleted,
			&job.RowsProcessed, &job.TriggeredBy, &job.IsDryRun, &job.ErrorMessage,
		)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error(), err)
			return
		}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(jobs)
}

// withRetentionActor records the logged-in admin as the author of a retention
// change. The settings page used to send updated_by "admin" for every user.
func withRetentionActor(r *http.Request) *http.Request {
	_, username := auditActorFromRequest(r)
	return dataretentionhttp.WithActor(r, username)
}
