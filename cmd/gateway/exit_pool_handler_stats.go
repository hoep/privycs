package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// GetPoolStats handles GET /api/v1/exit-pools/{id}/stats
func (h *ExitPoolHandler) GetPoolStats(w http.ResponseWriter, r *http.Request) {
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
	ctx := r.Context()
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
			"id":           pool.ID.String(),
			"name":         pool.PoolName,
			"category":     "pool",
			"type":         pool.PoolType.String(),
			"memberCount":  pool.MemberCount,
			"healthyCount": pool.HealthyExitCount,
			"avgLatency":   pool.AverageLatencyMs,
			"regionCodes":  pool.RegionCodes,
			"enabled":      pool.Enabled,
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
		"status":          "success",
		"interface_id":    interfaceID,
		"vpn_type":        vpnType,
		"nodes":           nodes,
		"links":           links,
		"assigned_pools":  pools,
		"available_pools": allPools,
		"assignments":     assignments,
	})
}
