package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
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
	router.HandleFunc("/api/v1/exit-pools", authMiddleware.RequireAuthentication(h.ListPools)).Methods("GET")
	router.HandleFunc("/api/v1/exit-pools", authMiddleware.RequireAuthentication(h.CreatePool)).Methods("POST")
	router.HandleFunc("/api/v1/exit-pools/{id}", authMiddleware.RequireAuthentication(h.GetPool)).Methods("GET")
	router.HandleFunc("/api/v1/exit-pools/{id}", authMiddleware.RequireAuthentication(h.UpdatePool)).Methods("PUT")
	router.HandleFunc("/api/v1/exit-pools/{id}", authMiddleware.RequireAuthentication(h.DeletePool)).Methods("DELETE")

	// Pool member endpoints
	router.HandleFunc("/api/v1/exit-pools/{id}/members", authMiddleware.RequireAuthentication(h.ListPoolMembers)).Methods("GET")
	router.HandleFunc("/api/v1/exit-pools/{id}/members", authMiddleware.RequireAuthentication(h.AddPoolMember)).Methods("POST")
	router.HandleFunc("/api/v1/exit-pools/{id}/members/{memberId}", authMiddleware.RequireAuthentication(h.UpdatePoolMember)).Methods("PUT")
	router.HandleFunc("/api/v1/exit-pools/{id}/members/{memberId}", authMiddleware.RequireAuthentication(h.RemovePoolMember)).Methods("DELETE")

	// Pool member bulk operations
	router.HandleFunc("/api/v1/exit-pools/{id}/members/enable-all", authMiddleware.RequireAuthentication(h.EnableAllMembers)).Methods("POST")
	router.HandleFunc("/api/v1/exit-pools/{id}/members/disable-all", authMiddleware.RequireAuthentication(h.DisableAllMembers)).Methods("POST")

	// Interface assignment endpoints
	router.HandleFunc("/api/v1/exit-pools/assignments/interface/{interfaceId}/{vpnType}", authMiddleware.RequireAuthentication(h.ListAssignmentsByInterface)).Methods("GET")
	router.HandleFunc("/api/v1/exit-pools/assignments", authMiddleware.RequireAuthentication(h.CreateAssignment)).Methods("POST")
	router.HandleFunc("/api/v1/exit-pools/assignments/{id}", authMiddleware.RequireAuthentication(h.UpdateAssignment)).Methods("PUT")
	router.HandleFunc("/api/v1/exit-pools/assignments/{id}", authMiddleware.RequireAuthentication(h.RemoveAssignment)).Methods("DELETE")

	// Pool statistics endpoint
	router.HandleFunc("/api/v1/exit-pools/{id}/stats", authMiddleware.RequireAuthentication(h.GetPoolStats)).Methods("GET")

	// Visualization data endpoint
	router.HandleFunc("/api/v1/exit-pools/visualization/{interfaceId}/{vpnType}", authMiddleware.RequireAuthentication(h.GetVisualizationData)).Methods("GET")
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
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

// ListPools handles GET /api/v1/exit-pools
func (h *ExitPoolHandler) ListPools(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Parse query parameters for filtering
	poolType := r.URL.Query().Get("type")
	enabledOnly := r.URL.Query().Get("enabled") == "true"
	region := r.URL.Query().Get("region")

	var pools []*entities.ExitPool
	var err error

	if poolType != "" {
		pools, err = h.repository.ListByType(ctx, value_objects.PoolType(poolType))
	} else if enabledOnly {
		pools, err = h.repository.ListEnabled(ctx)
	} else if region != "" {
		pools, err = h.repository.ListByRegion(ctx, region)
	} else {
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
	ctx := context.Background()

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
	ctx := context.Background()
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
	ctx := context.Background()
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
	ctx := context.Background()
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

// ListPoolMembers handles GET /api/v1/exit-pools/{id}/members
func (h *ExitPoolHandler) ListPoolMembers(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)

	poolID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid pool ID")
		return
	}

	// Parse filters
	healthyOnly := r.URL.Query().Get("healthy") == "true"
	enabledOnly := r.URL.Query().Get("enabled") == "true"
	country := r.URL.Query().Get("country")

	var members []*entities.ExitPoolMember

	if healthyOnly {
		members, err = h.repository.ListHealthyMembers(ctx, poolID)
	} else if enabledOnly {
		members, err = h.repository.ListEnabledMembers(ctx, poolID)
	} else if country != "" {
		members, err = h.repository.ListMembersByCountry(ctx, poolID, country)
	} else {
		members, err = h.repository.ListMembers(ctx, poolID)
	}

	if err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list members: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status":  "success",
		"count":   len(members),
		"members": members,
	})
}

// AddPoolMember handles POST /api/v1/exit-pools/{id}/members
func (h *ExitPoolHandler) AddPoolMember(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)

	poolID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid pool ID")
		return
	}

	var req struct {
		ExitID                int     `json:"exit_id"`
		ExitVPNType           string  `json:"exit_vpn_type"`
		ProviderInterfaceID   int     `json:"provider_interface_id"`
		ProviderInterfaceType string  `json:"provider_interface_type"`
		ExitName              string  `json:"exit_name"`
		CountryCode           *string `json:"country_code"`
		City                  *string `json:"city"`
		Endpoint              string  `json:"endpoint"`
		Weight                int     `json:"weight"`
		Priority              int     `json:"priority"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	member, err := entities.NewExitPoolMember(
		poolID,
		req.ExitID,
		req.ExitVPNType,
		req.ProviderInterfaceID,
		req.ProviderInterfaceType,
	)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid member configuration: %v", err))
		return
	}

	// Set optional fields
	member.SetExitMetadata(req.ExitName, req.CountryCode, req.City, req.Endpoint)
	if req.Weight > 0 {
		member.SetWeight(req.Weight)
	}
	if req.Priority > 0 {
		member.SetPriority(req.Priority)
	}

	if err := h.repository.AddMember(ctx, member); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to add member: %v", err))
		return
	}

	w.WriteHeader(http.StatusCreated)
	h.respondJSON(w, map[string]interface{}{
		"status": "success",
		"member": member,
	})
}

// UpdatePoolMember handles PUT /api/v1/exit-pools/{id}/members/{memberId}
func (h *ExitPoolHandler) UpdatePoolMember(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)

	memberID, err := uuid.Parse(vars["memberId"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid member ID")
		return
	}

	// Get existing member
	member, err := h.repository.GetMember(ctx, memberID)
	if err != nil {
		h.respondError(w, http.StatusNotFound, fmt.Sprintf("Member not found: %v", err))
		return
	}

	var req struct {
		Weight   *int  `json:"weight"`
		Priority *int  `json:"priority"`
		Enabled  *bool `json:"enabled"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	// Apply updates
	if req.Weight != nil {
		if err := member.SetWeight(*req.Weight); err != nil {
			h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid weight: %v", err))
			return
		}
	}
	if req.Priority != nil {
		if err := member.SetPriority(*req.Priority); err != nil {
			h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid priority: %v", err))
			return
		}
	}
	if req.Enabled != nil {
		if *req.Enabled {
			member.Enable()
		} else {
			member.Disable()
		}
	}

	if err := h.repository.UpdateMember(ctx, member); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update member: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status": "success",
		"member": member,
	})
}

// RemovePoolMember handles DELETE /api/v1/exit-pools/{id}/members/{memberId}
func (h *ExitPoolHandler) RemovePoolMember(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)

	memberID, err := uuid.Parse(vars["memberId"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid member ID")
		return
	}

	if err := h.repository.RemoveMember(ctx, memberID); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to remove member: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status":  "success",
		"message": "Member removed successfully",
	})
}

// EnableAllMembers handles POST /api/v1/exit-pools/{id}/members/enable-all
func (h *ExitPoolHandler) EnableAllMembers(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)

	poolID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid pool ID")
		return
	}

	if err := h.repository.EnableAllMembers(ctx, poolID); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to enable members: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status":  "success",
		"message": "All members enabled",
	})
}

// DisableAllMembers handles POST /api/v1/exit-pools/{id}/members/disable-all
func (h *ExitPoolHandler) DisableAllMembers(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)

	poolID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid pool ID")
		return
	}

	if err := h.repository.DisableAllMembers(ctx, poolID); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to disable members: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status":  "success",
		"message": "All members disabled",
	})
}

// ListAssignmentsByInterface handles GET /api/v1/exit-pools/assignments/interface/{interfaceId}/{vpnType}
func (h *ExitPoolHandler) ListAssignmentsByInterface(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)

	interfaceID, err := strconv.Atoi(vars["interfaceId"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid interface ID")
		return
	}
	vpnType := vars["vpnType"]

	assignments, err := h.repository.ListAssignmentsByInterface(ctx, interfaceID, vpnType)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list assignments: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status":      "success",
		"count":       len(assignments),
		"assignments": assignments,
	})
}

// CreateAssignment handles POST /api/v1/exit-pools/assignments
func (h *ExitPoolHandler) CreateAssignment(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	var req struct {
		InterfaceID      int      `json:"interface_id"`
		InterfaceVPNType string   `json:"interface_vpn_type"`
		PoolID           string   `json:"pool_id"`
		Priority         int      `json:"priority"`
		Weight           int      `json:"weight"`
		TrafficPercent   float64  `json:"traffic_percent"`
		MatchSourceNets  []string `json:"match_source_nets"`
		MatchDestNets    []string `json:"match_dest_nets"`
		MatchProtocols   []string `json:"match_protocols"`
		MatchDescription string   `json:"match_description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	poolID, err := uuid.Parse(req.PoolID)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid pool ID")
		return
	}

	assignment, err := entities.NewInterfacePoolAssignment(
		req.InterfaceID,
		req.InterfaceVPNType,
		poolID,
	)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid assignment configuration: %v", err))
		return
	}

	// Set optional fields
	if req.Priority > 0 {
		assignment.SetPriority(req.Priority)
	}
	if req.Weight > 0 {
		assignment.SetWeight(req.Weight)
	}
	if req.TrafficPercent > 0 {
		assignment.SetTrafficPercent(req.TrafficPercent)
	}
	if len(req.MatchSourceNets) > 0 || len(req.MatchDestNets) > 0 || len(req.MatchProtocols) > 0 {
		assignment.SetMatchRules(req.MatchSourceNets, req.MatchDestNets, req.MatchProtocols, req.MatchDescription)
	}

	if err := h.repository.AssignInterface(ctx, assignment); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create assignment: %v", err))
		return
	}

	w.WriteHeader(http.StatusCreated)
	h.respondJSON(w, map[string]interface{}{
		"status":     "success",
		"assignment": assignment,
	})
}

// UpdateAssignment handles PUT /api/v1/exit-pools/assignments/{id}
func (h *ExitPoolHandler) UpdateAssignment(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)

	assignmentID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid assignment ID")
		return
	}

	// Get existing assignment
	assignment, err := h.repository.GetAssignment(ctx, assignmentID)
	if err != nil {
		h.respondError(w, http.StatusNotFound, fmt.Sprintf("Assignment not found: %v", err))
		return
	}

	var req struct {
		Priority         *int     `json:"priority"`
		Weight           *int     `json:"weight"`
		TrafficPercent   *float64 `json:"traffic_percent"`
		Enabled          *bool    `json:"enabled"`
		MatchSourceNets  []string `json:"match_source_nets"`
		MatchDestNets    []string `json:"match_dest_nets"`
		MatchProtocols   []string `json:"match_protocols"`
		MatchDescription *string  `json:"match_description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	// Apply updates
	if req.Priority != nil {
		if err := assignment.SetPriority(*req.Priority); err != nil {
			h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid priority: %v", err))
			return
		}
	}
	if req.Weight != nil {
		if err := assignment.SetWeight(*req.Weight); err != nil {
			h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid weight: %v", err))
			return
		}
	}
	if req.TrafficPercent != nil {
		if err := assignment.SetTrafficPercent(*req.TrafficPercent); err != nil {
			h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid traffic percent: %v", err))
			return
		}
	}
	if req.Enabled != nil {
		if *req.Enabled {
			assignment.Enable()
		} else {
			assignment.Disable()
		}
	}
	if req.MatchSourceNets != nil || req.MatchDestNets != nil || req.MatchProtocols != nil {
		desc := ""
		if req.MatchDescription != nil {
			desc = *req.MatchDescription
		}
		if err := assignment.SetMatchRules(req.MatchSourceNets, req.MatchDestNets, req.MatchProtocols, desc); err != nil {
			h.respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid match rules: %v", err))
			return
		}
	}

	if err := h.repository.UpdateAssignment(ctx, assignment); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update assignment: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status":     "success",
		"assignment": assignment,
	})
}

// RemoveAssignment handles DELETE /api/v1/exit-pools/assignments/{id}
func (h *ExitPoolHandler) RemoveAssignment(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)

	assignmentID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid assignment ID")
		return
	}

	if err := h.repository.RemoveAssignment(ctx, assignmentID); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to remove assignment: %v", err))
		return
	}

	h.respondJSON(w, map[string]interface{}{
		"status":  "success",
		"message": "Assignment removed successfully",
	})
}

// GetPoolStats handles GET /api/v1/exit-pools/{id}/stats
func (h *ExitPoolHandler) GetPoolStats(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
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

	members, err := h.repository.ListMembers(ctx, poolID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get members: %v", err))
		return
	}

	// Calculate statistics
	healthyCount := 0
	degradedCount := 0
	offlineCount := 0
	totalLatency := 0
	latencyCount := 0
	totalTraffic := int64(0)

	for _, m := range members {
		switch m.HealthStatus {
		case value_objects.Healthy:
			healthyCount++
		case value_objects.Degraded:
			degradedCount++
		case value_objects.Unreachable:
			offlineCount++
		}
		if m.LatencyMs != nil {
			totalLatency += *m.LatencyMs
			latencyCount++
		}
		totalTraffic += m.TotalTrafficBytes
	}

	var avgLatency *int
	if latencyCount > 0 {
		avg := totalLatency / latencyCount
		avgLatency = &avg
	}

	stats := map[string]interface{}{
		"pool_id":            pool.ID,
		"pool_name":          pool.PoolName,
		"total_members":      len(members),
		"healthy_count":      healthyCount,
		"degraded_count":     degradedCount,
		"offline_count":      offlineCount,
		"average_latency_ms": avgLatency,
		"total_traffic":      totalTraffic,
		"health_percentage":  pool.GetHealthPercentage(),
		"is_healthy":         pool.IsHealthy(),
		"last_health_check":  pool.LastHealthCheckTime,
	}

	h.respondJSON(w, map[string]interface{}{
		"status": "success",
		"stats":  stats,
	})
}

// GetVisualizationData handles GET /api/v1/exit-pools/visualization/{interfaceId}/{vpnType}
// This endpoint provides data formatted for the Sankey diagram visualization
func (h *ExitPoolHandler) GetVisualizationData(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)

	interfaceID, err := strconv.Atoi(vars["interfaceId"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid interface ID")
		return
	}
	vpnType := vars["vpnType"]

	// Get all pools assigned to this interface
	pools, err := h.repository.GetPoolsForInterface(ctx, interfaceID, vpnType)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get pools: %v", err))
		return
	}

	// Get all available pools for selection
	allPools, err := h.repository.ListEnabled(ctx)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list pools: %v", err))
		return
	}

	// Get assignments
	assignments, err := h.repository.ListAssignmentsByInterface(ctx, interfaceID, vpnType)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get assignments: %v", err))
		return
	}

	// Build nodes and links for Sankey diagram
	nodes := []map[string]interface{}{}
	links := []map[string]interface{}{}

	// Add interface node
	interfaceNode := map[string]interface{}{
		"id":       fmt.Sprintf("interface-%d-%s", interfaceID, vpnType),
		"name":     fmt.Sprintf("Interface %d", interfaceID),
		"category": "interface",
		"vpnType":  vpnType,
	}
	nodes = append(nodes, interfaceNode)

	// Add pool nodes and their members
	poolIndex := map[uuid.UUID]int{}
	for i, pool := range pools {
		poolIndex[pool.ID] = i

		poolNode := map[string]interface{}{
			"id":            pool.ID.String(),
			"name":          pool.PoolName,
			"category":      "pool",
			"type":          pool.PoolType.String(),
			"memberCount":   pool.MemberCount,
			"healthyCount":  pool.HealthyExitCount,
			"avgLatency":    pool.AverageLatencyMs,
			"regionCodes":   pool.RegionCodes,
			"enabled":       pool.Enabled,
		}
		nodes = append(nodes, poolNode)

		// Add link from interface to pool
		for _, assignment := range assignments {
			if assignment.PoolID == pool.ID {
				links = append(links, map[string]interface{}{
					"source":         fmt.Sprintf("interface-%d-%s", interfaceID, vpnType),
					"target":         pool.ID.String(),
					"value":          assignment.Weight,
					"priority":       assignment.Priority,
					"trafficPercent": assignment.TrafficPercent,
					"assignmentId":   assignment.ID.String(),
				})
				break
			}
		}

		// Get pool members and add as nodes
		members, err := h.repository.ListMembers(ctx, pool.ID)
		if err == nil {
			for _, member := range members {
				memberNode := map[string]interface{}{
					"id":           member.ID.String(),
					"name":         member.GetDisplayName(),
					"category":     "exit",
					"vpnType":      member.ExitVPNType,
					"countryCode":  member.CountryCode,
					"city":         member.City,
					"healthStatus": member.HealthStatus.String(),
					"latency":      member.LatencyMs,
					"enabled":      member.Enabled,
					"weight":       member.Weight,
					"priority":     member.Priority,
				}
				nodes = append(nodes, memberNode)

				// Add link from pool to member
				links = append(links, map[string]interface{}{
					"source":       pool.ID.String(),
					"target":       member.ID.String(),
					"value":        member.GetEffectiveWeight(),
					"healthStatus": member.HealthStatus.String(),
				})
			}
		}
	}

	h.respondJSON(w, map[string]interface{}{
		"status":           "success",
		"interface_id":     interfaceID,
		"vpn_type":         vpnType,
		"nodes":            nodes,
		"links":            links,
		"assigned_pools":   pools,
		"available_pools":  allPools,
		"assignments":      assignments,
	})
}
