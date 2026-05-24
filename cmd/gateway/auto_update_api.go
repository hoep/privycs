package main

// Admin REST endpoints for the agent auto-update worker.
//
//   GET  /api/v1/admin/auto-update/config       -- read current config + telemetry
//   PUT  /api/v1/admin/auto-update/config       -- update settings
//   POST /api/v1/admin/auto-update/trigger      -- manual one-shot rollout
//
// All require RequireAdmin middleware (wired in gateway_core_routes_admin.go).

import (
	"context"
	"encoding/json"
	"net/http"
)

// handleGetAutoUpdateConfig returns the current AutoUpdateConfig as JSON
// (including the last-rollout telemetry fields for the UI).
func (g *Gateway) handleGetAutoUpdateConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := loadAutoUpdateConfig(r.Context(), g.dbManager.GetDB())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load auto-update config", nil)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cfg)
}

// handleUpdateAutoUpdateConfig accepts a partial PUT and writes the merged
// result back. Only the 4 user-tweakable knobs are honored from the body
// (Enabled, CanaryAgentID, CanaryTimeoutSeconds, StaggerSeconds,
// StopOnFailure); the LastRollout* telemetry fields are write-only by the
// worker and ignored on PUT to prevent operators from clobbering history.
func (g *Gateway) handleUpdateAutoUpdateConfig(w http.ResponseWriter, r *http.Request) {
	var input AutoUpdateConfig
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	cur, err := loadAutoUpdateConfig(r.Context(), g.dbManager.GetDB())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load existing config", nil)
		return
	}

	// Detect OFF -> ON flip BEFORE we overwrite cur.Enabled. A flip means
	// "operator just enabled auto-update; sweep the connected fleet now"
	// (proactive interview, not wait-for-reconnect).
	flippedToEnabled := !cur.Enabled && input.Enabled

	// Merge only the user-tweakable fields. Defensive: clamp obviously-
	// dangerous values (zero stagger = thundering herd).
	cur.Enabled = input.Enabled
	cur.CanaryAgentID = input.CanaryAgentID
	cur.StopOnFailure = input.StopOnFailure
	if input.CanaryTimeoutSeconds > 0 {
		cur.CanaryTimeoutSeconds = input.CanaryTimeoutSeconds
	}
	if input.StaggerSeconds >= 0 {
		cur.StaggerSeconds = input.StaggerSeconds
	}
	// v0.9.0.14: interval for the periodic interview ticker. Clamp range
	// here for fast UI feedback; loadAutoUpdateConfig clamps again on read
	// as a defence-in-depth against direct DB edits.
	if input.IntervalSeconds > 0 {
		switch {
		case input.IntervalSeconds < 60:
			cur.IntervalSeconds = 60
		case input.IntervalSeconds > 3600:
			cur.IntervalSeconds = 3600
		default:
			cur.IntervalSeconds = input.IntervalSeconds
		}
	}

	if err := saveAutoUpdateConfig(r.Context(), g.dbManager.GetDB(), cur); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to save config", nil)
		return
	}

	// On OFF -> ON, kick off an immediate rollout against currently-
	// connected agents. The PUT response returns before the rollout
	// finishes (rollout runs in its own goroutine inside runRollout).
	if flippedToEnabled && g.autoUpdateWorker != nil {
		go g.autoUpdateWorker.runRolloutIfEnabled("toggle OFF->ON")
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cur)
}

// handleTriggerAutoUpdateRollout fires a one-shot rollout NOW, independent
// of whether AutoUpdateConfig.Enabled is true. Useful for "I just released
// v0.9.0.5, run the auto-rollout once even though my Enabled toggle is
// still off". Still subject to all safety skip rules.
func (g *Gateway) handleTriggerAutoUpdateRollout(w http.ResponseWriter, r *http.Request) {
	if g.autoUpdateWorker == nil {
		respondWithError(w, http.StatusServiceUnavailable, "auto-update worker not initialised", nil)
		return
	}
	// Temporarily force a rollout by mocking the enabled flag for the
	// duration of this trigger. Easiest path: read the config, flip
	// enabled true (in-memory only), run the rollout. Don't persist.
	go func() {
		cfg, err := loadAutoUpdateConfig(context.Background(), g.dbManager.GetDB())
		if err != nil || cfg == nil {
			return
		}
		// Stash the "really enabled" decision in a manual-trigger wrapper:
		// we just call runRolloutIfEnabled, but to make it run regardless
		// of the stored Enabled flag we set it in memory ONLY (not saved).
		// Since runRolloutIfEnabled re-reads from DB, we instead inline
		// the rollout by toggling on temporarily and immediately calling.
		// Simplest correct approach: write Enabled=true, run, restore.
		// To avoid the persisted toggle flapping, use a dedicated method.
		g.autoUpdateWorker.runManualRollout("manual API trigger")
	}()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "rollout triggered"})
}
