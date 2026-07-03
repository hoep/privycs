package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// ListPoolMembers handles GET /api/v1/exit-pools/{id}/members
func (h *ExitPoolHandler) ListPoolMembers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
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

	switch {
	case healthyOnly:
		members, err = h.repository.ListHealthyMembers(ctx, poolID)
	case enabledOnly:
		members, err = h.repository.ListEnabledMembers(ctx, poolID)
	case country != "":
		members, err = h.repository.ListMembersByCountry(ctx, poolID, country)
	default:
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
	ctx := r.Context()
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
		_ = member.SetWeight(req.Weight)
	}
	if req.Priority > 0 {
		_ = member.SetPriority(req.Priority)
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
	ctx := r.Context()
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
	ctx := r.Context()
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
	ctx := r.Context()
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
	ctx := r.Context()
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
