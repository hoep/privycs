package repository

import (
	"context"
	"database/sql"
)

// CrowdSecSettingsSQL is the production *sql.DB-backed
// CrowdSecSettingsRepository.
type CrowdSecSettingsSQL struct {
	db *sql.DB
}

// NewCrowdSecSettingsSQL returns a CrowdSecSettingsSQL bound to the given
// *sql.DB.
func NewCrowdSecSettingsSQL(db *sql.DB) *CrowdSecSettingsSQL {
	return &CrowdSecSettingsSQL{db: db}
}

// GetSettingsRow -- handleGetCrowdSecSettings. SQL preserved verbatim.
func (r *CrowdSecSettingsSQL) GetSettingsRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT agent_id, ban_duration, progressive_ban, progressive_multiplier, debug_mode, updated_at
		FROM crowdsec_settings
		WHERE agent_id = $1
	`, agentID)
}

// UpsertSettings -- handleUpdateCrowdSecSettings. SQL preserved verbatim
// (5 values variadic).
func (r *CrowdSecSettingsSQL) UpsertSettings(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO crowdsec_settings (agent_id, ban_duration, progressive_ban, progressive_multiplier, debug_mode, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (agent_id)
		DO UPDATE SET
			ban_duration = EXCLUDED.ban_duration,
			progressive_ban = EXCLUDED.progressive_ban,
			progressive_multiplier = EXCLUDED.progressive_multiplier,
			debug_mode = EXCLUDED.debug_mode,
			updated_at = NOW()
	`, args...)
	return err
}
