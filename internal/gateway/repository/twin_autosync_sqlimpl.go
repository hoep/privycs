package repository

import (
	"context"
	"database/sql"
)

// TwinAutosyncSQL is the production *sql.DB-backed TwinAutosyncRepository.
type TwinAutosyncSQL struct {
	db *sql.DB
}

// NewTwinAutosyncSQL returns a TwinAutosyncSQL bound to the given *sql.DB.
func NewTwinAutosyncSQL(db *sql.DB) *TwinAutosyncSQL {
	return &TwinAutosyncSQL{db: db}
}

// GetSettingsRow -- loadTwinAutosyncSettings. SQL preserved verbatim.
func (r *TwinAutosyncSQL) GetSettingsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT autosync_enabled, backstop_enabled, backstop_interval_min,
		       event_debounce_s, max_per_tick, delete_confirm_passes
		FROM twin_autosync_settings WHERE id = 1`)
}

// UpsertSettings -- saveTwinAutosyncSettings. SQL preserved verbatim (6 values
// variadic).
func (r *TwinAutosyncSQL) UpsertSettings(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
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
		    updated_at            = now()`, args...)
	return err
}
