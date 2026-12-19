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
	input.UpdatedBy = actorOr(r, input.UpdatedBy)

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

// presetListing holds the descriptive fields of one preset; the retention
// values come from entities.ApplyPreset so the list shows what applying the
// preset really sets.
type presetListing struct {
	preset          entities.Preset
	name            string
	description     string
	estimatedSizeMB int
	savingsPercent  float64
}

var presetListings = []presetListing{
	{entities.PresetMinimalStorage, "Minimal Storage", "Aggressive retention for cost optimization", 168, 99.0},
	{entities.PresetBalanced, "Balanced", "Default balanced retention strategy", 280, 98.3},
	{entities.PresetCompliance365, "Compliance (365 days)", "1-year retention for compliance requirements", 356, 97.8},
	{entities.PresetExtended730, "Extended (730 days)", "2-year retention for long-term analysis", 702, 95.6},
}

// getAvailablePresets returns list of available presets.
func getAvailablePresets() []map[string]interface{} {
	presets := make([]map[string]interface{}, 0, len(presetListings))
	for _, l := range presetListings {
		var rc entities.RetentionConfig
		if err := rc.ApplyPreset(l.preset); err != nil {
			continue
		}
		presets = append(presets, map[string]interface{}{
			"preset":                    l.preset,
			"name":                      l.name,
			"description":               l.description,
			"raw_hours":                 rc.RawRetentionHours,
			"one_min_days":              rc.OneMinRetentionDays,
			"five_min_days":             rc.FiveMinRetentionDays,
			"hourly_days":               rc.HourlyRetentionDays,
			"daily_days":                rc.DailyRetentionDays,
			"non_aggregated_days":       rc.NonAggregatedRetentionDays,
			"agent_logs_days":           entities.PresetAgentLogsDays(l.preset),
			"cleanup_interval_hours":    rc.CleanupIntervalHours,
			"estimated_size_mb":         l.estimatedSizeMB,
			"estimated_savings_percent": l.savingsPercent,
		})
	}
	return presets
}
