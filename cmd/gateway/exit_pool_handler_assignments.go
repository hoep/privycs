package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// ListAssignmentsByInterface handles GET /api/v1/exit-pools/assignments/interface/{interfaceId}/{vpnType}
func (h *ExitPoolHandler) ListAssignmentsByInterface(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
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
	ctx := r.Context()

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
		_ = assignment.SetPriority(req.Priority)
	}
	if req.Weight > 0 {
		_ = assignment.SetWeight(req.Weight)
	}
	if req.TrafficPercent > 0 {
		_ = assignment.SetTrafficPercent(req.TrafficPercent)
	}
	if len(req.MatchSourceNets) > 0 || len(req.MatchDestNets) > 0 || len(req.MatchProtocols) > 0 {
		_ = assignment.SetMatchRules(req.MatchSourceNets, req.MatchDestNets, req.MatchProtocols, req.MatchDescription)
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
	ctx := r.Context()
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
	ctx := r.Context()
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
