// Package http provides HTTP handlers for data retention configuration endpoints.
package http

import (
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/internal/dataretention/application/usecases"
	"github.com/hoep/privycs/internal/dataretention/domain/entities"
)

// GetActiveConfig handles GET /api/v1/data-retention/config
//
// Returns the currently active retention configuration.
//
// Response 200:
//   - Active RetentionConfig as JSON
//
// Response 404:
//   - No active configuration found
//
// Response 500:
//   - Internal server error
func (h *RetentionHandler) GetActiveConfig(w http.ResponseWriter, r *http.Request) {
	// Handle OPTIONS for CORS preflight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	config, err := h.getActiveConfigUC.Execute(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	agentLogsDays, err := h.getActiveConfigUC.AgentLogsRetentionDays(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := struct {
		*entities.RetentionConfig
		AgentLogsRetentionDays int `json:"agent_logs_retention_days"`
	}{config, agentLogsDays}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// UpdateConfig handles PUT /api/v1/data-retention/config
//
// Updates retention configuration with custom values.
//
// Request Body:
//   - raw_retention_hours: Hours to retain raw data (6-48)
//   - one_min_retention_days: Days to retain 1-min aggregates (3-14)
//   - five_min_retention_days: Days to retain 5-min aggregates (7-90)
//   - hourly_retention_days: Days to retain hourly aggregates (0-730)
//   - updated_by: User performing the change
//   - change_reason: Reason for change
//
// Response 200:
//   - Updated config
//
// Response 400:
//   - Invalid request body or validation failure
//
// Response 500:
//   - Internal server error
func (h *RetentionHandler) UpdateConfig(w http.ResponseWriter, r *http.Request) {
	// Handle OPTIONS for CORS preflight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input usecases.UpdateRetentionConfigInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	input.UpdatedBy = actorOr(r, input.UpdatedBy)

	output, err := h.updateConfigUC.Execute(r.Context(), &input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(output); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
