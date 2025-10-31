// Package http provides HTTP handlers for aggregation endpoints.
package http

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/hoep/privycs/internal/dataretention/application/usecases"
)

// TriggerAggregation handles POST /api/v1/data-retention/aggregate
//
// Manually triggers data aggregation for a specific tier.
//
// Request Body:
//   - tier: Aggregation tier (1min, 5min, hourly, all)
//   - triggered_by_user: User triggering aggregation
//   - dry_run: Preview without executing (optional)
//
// Response 200:
//   - Job log with execution results
//
// Response 400:
//   - Invalid request body or tier
//
// Response 409:
//   - Job already running for this tier
//
// Response 500:
//   - Internal server error
func (h *RetentionHandler) TriggerAggregation(w http.ResponseWriter, r *http.Request) {
	// Handle OPTIONS for CORS preflight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input usecases.TriggerAggregationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Debug logging
	log.Printf("[DEBUG] TriggerAggregation - Tier: %s, User: %s, DryRun: %v", string(input.Tier), input.TriggeredByUser, input.DryRun)

	output, err := h.triggerAggregationUC.Execute(r.Context(), &input)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if stringContains(err.Error(), "already running") {
			statusCode = http.StatusConflict
		} else if stringContains(err.Error(), "invalid") {
			statusCode = http.StatusBadRequest
		}
		log.Printf("[ERROR] TriggerAggregation failed: %v", err)
		http.Error(w, err.Error(), statusCode)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(output); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GetStorageStatus handles GET /api/v1/data-retention/status
//
// Returns comprehensive storage status and metrics.
//
// Response 200:
//   - Current size, target size, savings, per-table breakdown
//
// Response 500:
//   - Internal server error
func (h *RetentionHandler) GetStorageStatus(w http.ResponseWriter, r *http.Request) {
	// Handle OPTIONS for CORS preflight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	status, err := h.getStorageStatusUC.Execute(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(status); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// stringContains checks if a string contains a substring.
func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
