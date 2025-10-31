package main

import (
	"net/http"

	"github.com/gorilla/mux"
	dataretentionhttp "github.com/hoep/privycs/internal/dataretention/interfaces/http"
	"github.com/hoep/privycs/internal/dataretention/infrastructure/persistence"
	"github.com/hoep/privycs/internal/dataretention/application/usecases"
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
		authMiddleware.RequireAuthentication(h.handleGetConfig)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/config",
		authMiddleware.RequireAuthentication(h.handleUpdateConfig)).Methods("PUT", "OPTIONS")

	// Preset endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/presets",
		authMiddleware.RequireAuthentication(h.handleGetPresets)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/presets/apply",
		authMiddleware.RequireAuthentication(h.handleApplyPreset)).Methods("POST", "OPTIONS")

	// Storage status endpoint (protected)
	router.HandleFunc("/api/v1/data-retention/storage/status",
		authMiddleware.RequireAuthentication(h.handleGetStorageStatus)).Methods("GET", "OPTIONS")

	// Aggregation endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/aggregate",
		authMiddleware.RequireAuthentication(h.handleTriggerAggregation)).Methods("POST", "OPTIONS")

	// Storage snapshot endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/storage/snapshot",
		authMiddleware.RequireAuthentication(h.handleRecordSnapshot)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/storage/history",
		authMiddleware.RequireAuthentication(h.handleGetStorageHistory)).Methods("GET", "OPTIONS")

	// Snapshot configuration endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/storage/snapshot-config",
		authMiddleware.RequireAuthentication(h.handleGetSnapshotConfig)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/storage/snapshot-config",
		authMiddleware.RequireAuthentication(h.handleUpdateSnapshotConfig)).Methods("PUT", "OPTIONS")

	// Aggregation worker configuration endpoints (protected)
	router.HandleFunc("/api/v1/data-retention/aggregation-config",
		authMiddleware.RequireAuthentication(h.handleGetAggregationConfig)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/aggregation-config",
		authMiddleware.RequireAuthentication(h.handleUpdateAggregationConfig)).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/data-retention/aggregation-config/history",
		authMiddleware.RequireAuthentication(h.handleGetAggregationConfigHistory)).Methods("GET", "OPTIONS")

}

// HTTP Handler wrapper methods - these delegate to the internal handlers

func (h *DataRetentionAPIHandler) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	h.handler.GetActiveConfig(w, r)
}

func (h *DataRetentionAPIHandler) handleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	h.handler.UpdateConfig(w, r)
}

func (h *DataRetentionAPIHandler) handleGetPresets(w http.ResponseWriter, r *http.Request) {
	h.handler.GetPresetList(w, r)
}

func (h *DataRetentionAPIHandler) handleApplyPreset(w http.ResponseWriter, r *http.Request) {
	h.handler.ApplyPreset(w, r)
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
	h.storageHandler.UpdateSnapshotConfig(w, r)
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
