package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// AGENT GROUP HANDLERS
// ============================================================================

func handleListAgentGroups(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	activeOnly := r.URL.Query().Get("active") != "false"

	groups, err := repo.ListAgentGroups(ctx, activeOnly)
	if err != nil {
		logger.Info("[RoutingAPI] Failed to list agent groups: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list agent groups", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    groups,
		"count":   len(groups),
	})
}

func handleGetAgentGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid agent group ID", nil)
		return
	}

	group, err := repo.GetAgentGroupByID(ctx, id)
	if err != nil {
		logger.Info("[RoutingAPI] Failed to get agent group %s: %v", id, err)
		respondWithError(w, http.StatusNotFound, "Agent group not found", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    group,
	})
}

func handleCreateAgentGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var group AgentGroup
	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// TODO: Extract user ID from JWT for created_by
	// group.CreatedBy = &userID

	if err := repo.CreateAgentGroup(ctx, &group); err != nil {
		logger.Info("[RoutingAPI] Failed to create agent group: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create agent group", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    group,
		"message": "Agent group created successfully",
	})
}

func handleUpdateAgentGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid agent group ID", nil)
		return
	}

	var group AgentGroup
	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	group.ID = id
	// TODO: Extract user ID from JWT for updated_by
	// group.UpdatedBy = &userID

	if err := repo.UpdateAgentGroup(ctx, &group); err != nil {
		logger.Info("[RoutingAPI] Failed to update agent group %s: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update agent group", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    group,
		"message": "Agent group updated successfully",
	})
}

func handleDeleteAgentGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid agent group ID", nil)
		return
	}

	if err := repo.DeleteAgentGroup(ctx, id); err != nil {
		logger.Info("[RoutingAPI] Failed to delete agent group %s: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete agent group", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"message": "Agent group deleted successfully",
	})
}

func handleGetGroupMembers(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid agent group ID", nil)
		return
	}

	members, err := repo.GetGroupMembers(ctx, id)
	if err != nil {
		logger.Info("[RoutingAPI] Failed to get group members for %s: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get group members", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    members,
		"count":   len(members),
	})
}

func handleAddAgentToGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid agent group ID", nil)
		return
	}

	var request struct {
		AgentID string `json:"agent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if request.AgentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	// TODO: Extract user ID from JWT for added_by
	// var addedBy *uuid.UUID = &userID

	if err := repo.AddAgentToGroup(ctx, groupID, request.AgentID, nil); err != nil {
		logger.Info("[RoutingAPI] Failed to add agent to group: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to add agent to group", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"message": "Agent added to group successfully",
	})
}

func handleRemoveAgentFromGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["groupId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid agent group ID", nil)
		return
	}

	agentID := vars["agentId"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	if err := repo.RemoveAgentFromGroup(ctx, groupID, agentID); err != nil {
		logger.Info("[RoutingAPI] Failed to remove agent from group: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to remove agent from group", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"message": "Agent removed from group successfully",
	})
}

// ============================================================================
// ROUTE ASSIGNMENT HANDLERS
// ============================================================================
// Moved to routing_api_assignments.go for file size compliance

// ============================================================================
// AGENT ROUTE QUERY HANDLERS
// ============================================================================

func handleGetAgentRoutes(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agentId"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	routes, err := repo.GetRoutesForAgent(ctx, agentID)
	if err != nil {
		logger.Info("[RoutingAPI] Failed to get routes for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get agent routes", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success":  true,
		"agent_id": agentID,
		"data":     routes,
		"count":    len(routes),
	})
}

// ============================================================================
// STATISTICS HANDLERS
// ============================================================================

func handleGetRoutingStatistics(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	stats, err := repo.GetRoutingStatistics(ctx)
	if err != nil {
		logger.Info("[RoutingAPI] Failed to get routing statistics: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get routing statistics", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    stats,
	})
}
