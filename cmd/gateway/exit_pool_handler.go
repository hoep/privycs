package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
)

// ExitPoolHandler manages exit pool-related HTTP endpoints
type ExitPoolHandler struct {
	repository repositories.ExitPoolRepository
}

// NewExitPoolHandler creates a new exit pool handler
func NewExitPoolHandler(getDB func() *sql.DB) *ExitPoolHandler {
	return &ExitPoolHandler{
		repository: persistence.NewPostgresExitPoolRepository(getDB()),
	}
}

// RegisterRoutes registers all exit pool-related routes
func (h *ExitPoolHandler) RegisterRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Pool CRUD endpoints
	router.HandleFunc("/api/v1/exit-pools", authMiddleware.RequireAdmin(h.ListPools)).Methods("GET")
	router.HandleFunc("/api/v1/exit-pools", authMiddleware.RequireAdmin(h.CreatePool)).Methods("POST")
	router.HandleFunc("/api/v1/exit-pools/{id:[0-9]+}", authMiddleware.RequireAdmin(h.GetPool)).Methods("GET")
	router.HandleFunc("/api/v1/exit-pools/{id:[0-9]+}", authMiddleware.RequireAdmin(h.UpdatePool)).Methods("PUT")
	router.HandleFunc("/api/v1/exit-pools/{id:[0-9]+}", authMiddleware.RequireAdmin(h.DeletePool)).Methods("DELETE")

	// Pool member endpoints
	router.HandleFunc("/api/v1/exit-pools/{id}/members", authMiddleware.RequireAdmin(h.ListPoolMembers)).Methods("GET")
	router.HandleFunc("/api/v1/exit-pools/{id}/members", authMiddleware.RequireAdmin(h.AddPoolMember)).Methods("POST")
	router.HandleFunc("/api/v1/exit-pools/{id:[0-9]+}/members/{memberId:[0-9]+}", authMiddleware.RequireAdmin(h.UpdatePoolMember)).Methods("PUT")
	router.HandleFunc("/api/v1/exit-pools/{id:[0-9]+}/members/{memberId:[0-9]+}", authMiddleware.RequireAdmin(h.RemovePoolMember)).Methods("DELETE")

	// Pool member bulk operations
	router.HandleFunc("/api/v1/exit-pools/{id}/members/enable-all", authMiddleware.RequireAdmin(h.EnableAllMembers)).Methods("POST")
	router.HandleFunc("/api/v1/exit-pools/{id}/members/disable-all", authMiddleware.RequireAdmin(h.DisableAllMembers)).Methods("POST")

	// Interface assignment endpoints
	router.HandleFunc("/api/v1/exit-pools/assignments/interface/{interfaceId}/{vpnType}", authMiddleware.RequireAdmin(h.ListAssignmentsByInterface)).Methods("GET")
	router.HandleFunc("/api/v1/exit-pools/assignments", authMiddleware.RequireAdmin(h.CreateAssignment)).Methods("POST")
	router.HandleFunc("/api/v1/exit-pools/assignments/{id}", authMiddleware.RequireAdmin(h.UpdateAssignment)).Methods("PUT")
	router.HandleFunc("/api/v1/exit-pools/assignments/{id}", authMiddleware.RequireAdmin(h.RemoveAssignment)).Methods("DELETE")

	// Pool statistics endpoint
	router.HandleFunc("/api/v1/exit-pools/{id}/stats", authMiddleware.RequireAPIAccess(h.GetPoolStats)).Methods("GET")

	// Visualization data endpoint
	router.HandleFunc("/api/v1/exit-pools/visualization/{interfaceId}/{vpnType}", authMiddleware.RequireAdmin(h.GetVisualizationData)).Methods("GET")
}

// respondJSON encodes and sends JSON response
func (h *ExitPoolHandler) respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		fmt.Printf("ERROR: Failed to encode JSON response: %v\n", err)
	}
}

// respondError sends an error response
func (h *ExitPoolHandler) respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

// ListPools handles GET /api/v1/exit-pools
func (h *ExitPoolHandler) ListPools(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters for filtering
	poolType := r.URL.Query().Get("type")
	enabledOnly := r.URL.Query().Get("enabled") == "true"
	region := r.URL.Query().Get("region")

	var pools []*entities.ExitPool
	var err error

	switch {
	case poolType != "":
		pools, err = h.repository.ListByType(ctx, value_objects.PoolType(poolType))
	case enabledOnly:
		pools, err = h.repository.ListEnabled(ctx)
	case region != "":
		pools, err = h.repository.ListByRegion(ctx, region)
	default:
		pools, err = h.repository.ListAll(ctx)
	}

	if err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list pools: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status": "success",
		"count":  len(pools),
		"pools":  pools,
	})
}

// CreatePool handles POST /api/v1/exit-pools
func (h *ExitPoolHandler) CreatePool(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		PoolName              string   `json:"pool_name"`
		Description           string   `json:"description"`
		PoolType              string   `json:"pool_type"`
		RoutingStrategy       string   `json:"routing_strategy"`
		RegionCodes           []string `json:"region_codes"`
		ProviderInterfaceID   *int     `json:"provider_interface_id"`
		ProviderInterfaceType *string  `json:"provider_interface_type"`
		MaxLatencyMs          int      `json:"max_latency_ms"`
		HealthCheckInterval   int      `json:"health_check_interval"`
		EnableAutoFailover    bool     `json:"enable_auto_failover"`
		FailoverThresholdMs   int      `json:"failover_threshold_ms"`
		EnableLoadBalancing   bool     `json:"enable_load_balancing"`
		MaxConcurrentExits    int      `json:"max_concurrent_exits"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	// Create pool based on type
	var pool *entities.ExitPool
	var err error

	poolType := value_objects.PoolType(req.PoolType)
	routingStrategy := value_objects.PoolRoutingStrategy(req.RoutingStrategy)

	switch poolType {
	case value_objects.PoolTypeRegional:
		pool, err = entities.NewRegionalExitPool(req.PoolName, req.RegionCodes, routingStrategy)
	case value_objects.PoolTypeProvider:
		if req.ProviderInterfaceID == nil || req.ProviderInterfaceType == nil {
			h.respondError(w, http.StatusBadRequest, "Provider pool requires provider_interface_id and provider_interface_type")
			return
		}
		pool, err = entities.NewProviderExitPool(req.PoolName, *req.ProviderInterfaceID, *req.ProviderInterfaceType, routingStrategy)
	default:
		pool, err = entities.NewExitPool(req.PoolName, poolType, routingStrategy)
	}

	if err != nil {
		h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid pool configuration: %v", err))
		return
	}

	// Set optional fields
	pool.Description = req.Description
	if req.MaxLatencyMs > 0 {
		pool.MaxLatencyMs = req.MaxLatencyMs
	}
	if req.HealthCheckInterval > 0 {
		pool.HealthCheckInterval = req.HealthCheckInterval
	}
	pool.EnableAutoFailover = req.EnableAutoFailover
	pool.FailoverThresholdMs = req.FailoverThresholdMs
	pool.EnableLoadBalancing = req.EnableLoadBalancing
	pool.MaxConcurrentExits = req.MaxConcurrentExits

	if err := h.repository.Create(ctx, pool); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create pool: %v", err))
		return
	}

	w.WriteHeader(http.StatusCreated)
	h.respondJSON(w, map[string]interface{}{
		"status": "success",
		"pool":   pool,
	})
}

// GetPool handles GET /api/v1/exit-pools/{id}
func (h *ExitPoolHandler) GetPool(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	poolID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid pool ID")
		return
	}

	pool, err := h.repository.GetByID(ctx, poolID)
	if err != nil {
		h.respondError(w, http.StatusNotFound, fmt.Sprintf("Pool not found: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status": "success",
		"pool":   pool,
	})
}

// UpdatePool handles PUT /api/v1/exit-pools/{id}
func (h *ExitPoolHandler) UpdatePool(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	poolID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid pool ID")
		return
	}

	// Get existing pool
	pool, err := h.repository.GetByID(ctx, poolID)
	if err != nil {
		h.respondError(w, http.StatusNotFound, fmt.Sprintf("Pool not found: %v", err))
		return
	}

	// Parse update request
	var req struct {
		PoolName            *string  `json:"pool_name"`
		Description         *string  `json:"description"`
		RoutingStrategy     *string  `json:"routing_strategy"`
		RegionCodes         []string `json:"region_codes"`
		MaxLatencyMs        *int     `json:"max_latency_ms"`
		HealthCheckInterval *int     `json:"health_check_interval"`
		EnableAutoFailover  *bool    `json:"enable_auto_failover"`
		FailoverThresholdMs *int     `json:"failover_threshold_ms"`
		EnableLoadBalancing *bool    `json:"enable_load_balancing"`
		MaxConcurrentExits  *int     `json:"max_concurrent_exits"`
		Enabled             *bool    `json:"enabled"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	// Apply updates
	if req.PoolName != nil {
		pool.PoolName = *req.PoolName
	}
	if req.Description != nil {
		pool.Description = *req.Description
	}
	if req.RoutingStrategy != nil {
		if err := pool.SetRoutingStrategy(value_objects.PoolRoutingStrategy(*req.RoutingStrategy)); err != nil {
			h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid routing strategy: %v", err))
			return
		}
	}
	if req.RegionCodes != nil {
		if err := pool.SetRegionCodes(req.RegionCodes); err != nil {
			h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid region codes: %v", err))
			return
		}
	}
	if req.MaxLatencyMs != nil {
		pool.MaxLatencyMs = *req.MaxLatencyMs
	}
	if req.HealthCheckInterval != nil {
		pool.HealthCheckInterval = *req.HealthCheckInterval
	}
	if req.EnableAutoFailover != nil {
		pool.EnableAutoFailover = *req.EnableAutoFailover
	}
	if req.FailoverThresholdMs != nil {
		pool.FailoverThresholdMs = *req.FailoverThresholdMs
	}
	if req.EnableLoadBalancing != nil {
		pool.EnableLoadBalancing = *req.EnableLoadBalancing
	}
	if req.MaxConcurrentExits != nil {
		pool.MaxConcurrentExits = *req.MaxConcurrentExits
	}
	if req.Enabled != nil {
		if *req.Enabled {
			pool.Enable()
		} else {
			pool.Disable()
		}
	}

	pool.UpdatedAt = time.Now()

	if err := h.repository.Update(ctx, pool); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update pool: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status": "success",
		"pool":   pool,
	})
}

// DeletePool handles DELETE /api/v1/exit-pools/{id}
func (h *ExitPoolHandler) DeletePool(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	poolID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid pool ID")
		return
	}

	if err := h.repository.Delete(ctx, poolID); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to delete pool: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status":  "success",
		"message": "Pool deleted successfully",
	})
}
