package main

import (
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DIGITAL-TWIN AUTOSYNC SETTINGS API (Phase 5)
// ============================================================================
//
// GET  /api/v1/interfaces/twin/settings  -> effective settings group
// PUT  /api/v1/interfaces/twin/settings  -> upsert (clamped) + hot-reload
//
// Single global row (twin_autosync_settings.id=1). The GET returns the
// EFFECTIVE values (DB row, code-default fallback, env kill-switch applied)
// so the UI shows exactly what the engine/worker act on.

// HandleGetTwinAutosyncSettings returns the effective settings group.
func (g *Gateway) HandleGetTwinAutosyncSettings(w http.ResponseWriter, r *http.Request) {
	s := g.twinAutosyncSettings(r.Context())
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":        true,
		"settings":       s,
		"env_forced_off": twinEnvForcedOff(),
	})
}

// twinEnvForcedOff lists the switches an environment kill-switch holds off;
// saving them on has no effect while it is set.
func twinEnvForcedOff() []string {
	out := []string{}
	if envForcedOff("PRIVYCS_TWIN_AUTOSYNC_ENABLED") {
		out = append(out, "autosync")
	}
	if envForcedOff("PRIVYCS_TWIN_BACKSTOP_ENABLED") {
		out = append(out, "backstop")
	}
	return out
}

// HandleUpdateTwinAutosyncSettings upserts the global settings row. Values
// are clamped to the same minimums as the DB CHECK constraints, so a bad
// payload is corrected (and echoed back) rather than 500'd.
func (g *Gateway) HandleUpdateTwinAutosyncSettings(w http.ResponseWriter, r *http.Request) {
	var req TwinAutosyncSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if g.dbManager == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}
	if err := saveTwinAutosyncSettings(r.Context(), db, req); err != nil {
		logger.Warning("[TwinSettings] save failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to save settings", nil)
		return
	}
	notifyTwinBackstopReload()
	// Echo the now-effective (clamped + env-applied) values.
	eff := g.twinAutosyncSettings(r.Context())
	logger.Info("[TwinSettings] updated: autosync=%v backstop=%v interval=%dm debounce=%ds maxPerTick=%d",
		eff.AutosyncEnabled, eff.BackstopEnabled, eff.BackstopIntervalMin,
		eff.EventDebounceS, eff.MaxPerTick)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":        true,
		"settings":       eff,
		"env_forced_off": twinEnvForcedOff(),
	})
}
