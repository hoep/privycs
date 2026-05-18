package main

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"sync"
	"time"
)

// ============================================================================
// DIGITAL-TWIN AUTOSYNC — GLOBAL SETTINGS (Phase 5)
// ============================================================================
//
// One authoritative DB row (twin_autosync_settings, id=1) holds the runtime-
// tunable knobs. Code constants are the fallback when the row is unreadable.
// An env kill-switch (PRIVYCS_TWIN_AUTOSYNC_ENABLED / _BACKSTOP_ENABLED)
// mirrors the existing worker idiom for emergency disable without DB access.
//
// delete_confirm_passes is PROVISIONED for the later dedicated delete-
// propagation increment (Option 2). It is carried through here but NOT yet
// acted on — the engine and backstop only add/update and flag clone-only.

// TwinAutosyncSettings is the effective settings group.
type TwinAutosyncSettings struct {
	AutosyncEnabled     bool `json:"autosync_enabled"`
	BackstopEnabled     bool `json:"backstop_enabled"`
	BackstopIntervalMin int  `json:"backstop_interval_min"`
	EventDebounceS      int  `json:"event_debounce_s"`
	MaxPerTick          int  `json:"max_per_tick"`
	DeleteConfirmPasses int  `json:"delete_confirm_passes"`
}

// defaultTwinAutosyncSettings is the code fallback. EventDebounceS=10 aligns
// with the legacy twinAutosyncDebounce const.
func defaultTwinAutosyncSettings() TwinAutosyncSettings {
	return TwinAutosyncSettings{
		AutosyncEnabled:     true,
		BackstopEnabled:     true,
		BackstopIntervalMin: 15,
		EventDebounceS:      10,
		MaxPerTick:          25,
		DeleteConfirmPasses: 2,
	}
}

// clamped enforces the same minimums as the DB CHECK constraints so a bad
// PUT is corrected rather than rejected with a 23514.
func (s TwinAutosyncSettings) clamped() TwinAutosyncSettings {
	if s.BackstopIntervalMin < 5 {
		s.BackstopIntervalMin = 5
	}
	if s.EventDebounceS < 2 {
		s.EventDebounceS = 2
	}
	if s.MaxPerTick < 1 {
		s.MaxPerTick = 1
	}
	if s.DeleteConfirmPasses < 1 {
		s.DeleteConfirmPasses = 1
	}
	return s
}

// envForcedOff returns true if the named kill-switch env var is set to a
// falsey value, mirroring overlayCleanupEnabled().
func envForcedOff(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "false", "0", "no", "off":
		return true
	}
	return false
}

type twinSettingsCache struct {
	mu        sync.RWMutex
	val       TwinAutosyncSettings
	fetchedAt time.Time
	valid     bool
}

const twinSettingsCacheTTL = 15 * time.Second

var twinSettings = &twinSettingsCache{}

// invalidateTwinAutosyncCache forces the next read to hit the DB (called
// after a settings PUT for hot-tuning).
func invalidateTwinAutosyncCache() {
	twinSettings.mu.Lock()
	twinSettings.valid = false
	twinSettings.mu.Unlock()
}

// twinAutosyncSettings returns the effective settings: DB row when readable
// (cached briefly), otherwise code defaults; env kill-switches always win.
func (g *Gateway) twinAutosyncSettings(ctx context.Context) TwinAutosyncSettings {
	twinSettings.mu.RLock()
	if twinSettings.valid && time.Since(twinSettings.fetchedAt) < twinSettingsCacheTTL {
		v := twinSettings.val
		twinSettings.mu.RUnlock()
		return applyTwinEnvOverrides(v)
	}
	twinSettings.mu.RUnlock()

	s := defaultTwinAutosyncSettings()
	if g.dbManager != nil {
		if db := g.dbManager.GetDB(); db != nil {
			if loaded, ok := loadTwinAutosyncSettings(ctx, db); ok {
				s = loaded
			}
		}
	}
	s = s.clamped()

	twinSettings.mu.Lock()
	twinSettings.val = s
	twinSettings.fetchedAt = time.Now()
	twinSettings.valid = true
	twinSettings.mu.Unlock()

	return applyTwinEnvOverrides(s)
}

// applyTwinEnvOverrides lets an operator hard-disable either subsystem
// without DB access (emergency brake). Env can only turn things OFF.
func applyTwinEnvOverrides(s TwinAutosyncSettings) TwinAutosyncSettings {
	if envForcedOff("PRIVYCS_TWIN_AUTOSYNC_ENABLED") {
		s.AutosyncEnabled = false
	}
	if envForcedOff("PRIVYCS_TWIN_BACKSTOP_ENABLED") {
		s.BackstopEnabled = false
	}
	return s
}

func loadTwinAutosyncSettings(ctx context.Context, db *sql.DB) (TwinAutosyncSettings, bool) {
	var s TwinAutosyncSettings
	err := db.QueryRowContext(ctx, `
		SELECT autosync_enabled, backstop_enabled, backstop_interval_min,
		       event_debounce_s, max_per_tick, delete_confirm_passes
		FROM twin_autosync_settings WHERE id = 1`).Scan(
		&s.AutosyncEnabled, &s.BackstopEnabled, &s.BackstopIntervalMin,
		&s.EventDebounceS, &s.MaxPerTick, &s.DeleteConfirmPasses)
	if err != nil {
		return TwinAutosyncSettings{}, false
	}
	return s, true
}

// saveTwinAutosyncSettings upserts the single row (clamped) and invalidates
// the cache so the change takes effect within one read.
func saveTwinAutosyncSettings(ctx context.Context, db *sql.DB, s TwinAutosyncSettings) error {
	s = s.clamped()
	_, err := db.ExecContext(ctx, `
		INSERT INTO twin_autosync_settings
		    (id, autosync_enabled, backstop_enabled, backstop_interval_min,
		     event_debounce_s, max_per_tick, delete_confirm_passes, updated_at)
		VALUES (1, $1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (id) DO UPDATE SET
		    autosync_enabled      = EXCLUDED.autosync_enabled,
		    backstop_enabled      = EXCLUDED.backstop_enabled,
		    backstop_interval_min = EXCLUDED.backstop_interval_min,
		    event_debounce_s      = EXCLUDED.event_debounce_s,
		    max_per_tick          = EXCLUDED.max_per_tick,
		    delete_confirm_passes = EXCLUDED.delete_confirm_passes,
		    updated_at            = now()`,
		s.AutosyncEnabled, s.BackstopEnabled, s.BackstopIntervalMin,
		s.EventDebounceS, s.MaxPerTick, s.DeleteConfirmPasses)
	if err == nil {
		invalidateTwinAutosyncCache()
	}
	return err
}
