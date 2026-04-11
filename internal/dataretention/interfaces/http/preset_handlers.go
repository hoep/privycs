// Package http provides HTTP handlers for retention preset endpoints.
package http

import (
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/internal/dataretention/application/usecases"
	"github.com/hoep/privycs/internal/dataretention/domain/entities"
)

// ApplyPreset handles POST /api/v1/data-retention/preset
//
// Applies a predefined retention policy preset.
//
// Request Body:
//   - preset: Preset name (minimal_storage, balanced, compliance_365, extended_730)
//   - updated_by: User performing the change
//   - change_reason: Reason for change (audit trail)
//
// Response 200:
//   - New config with impact metrics
//
// Response 400:
//   - Invalid request body or preset
//
// Response 500:
//   - Internal server error
func (h *RetentionHandler) ApplyPreset(w http.ResponseWriter, r *http.Request) {
	// Handle OPTIONS for CORS preflight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input usecases.ApplyPresetInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	output, err := h.applyPresetUC.Execute(r.Context(), &input)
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

// GetPresetList handles GET /api/v1/data-retention/presets
//
// Returns list of available retention policy presets with descriptions.
//
// Response 200:
//   - Array of preset descriptions
func (h *RetentionHandler) GetPresetList(w http.ResponseWriter, r *http.Request) {
	// Handle OPTIONS for CORS preflight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	presets := getAvailablePresets()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(presets); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// getAvailablePresets returns list of available presets.
func getAvailablePresets() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"preset":                    entities.PresetMinimalStorage,
			"name":                      "Minimal Storage",
			"description":               "Aggressive retention for cost optimization",
			"raw_hours":                 6,
			"one_min_days":              3,
			"five_min_days":             7,
			"hourly_days":               0,
			"non_aggregated_days":       30,
			"estimated_size_mb":         168,
			"estimated_savings_percent": 99.0,
		},
		{
			"preset":                    entities.PresetBalanced,
			"name":                      "Balanced",
			"description":               "Default balanced retention strategy",
			"raw_hours":                 6,
			"one_min_days":              7,
			"five_min_days":             30,
			"hourly_days":               0,
			"non_aggregated_days":       90,
			"estimated_size_mb":         280,
			"estimated_savings_percent": 98.3,
		},
		{
			"preset":                    entities.PresetCompliance365,
			"name":                      "Compliance (365 days)",
			"description":               "1-year retention for compliance requirements",
			"raw_hours":                 24,
			"one_min_days":              7,
			"five_min_days":             30,
			"hourly_days":               365,
			"non_aggregated_days":       365,
			"estimated_size_mb":         356,
			"estimated_savings_percent": 97.8,
		},
		{
			"preset":                    entities.PresetExtended730,
			"name":                      "Extended (730 days)",
			"description":               "2-year retention for long-term analysis",
			"raw_hours":                 24,
			"one_min_days":              14,
			"five_min_days":             90,
			"hourly_days":               730,
			"non_aggregated_days":       730,
			"estimated_size_mb":         702,
			"estimated_savings_percent": 95.6,
		},
	}
}
