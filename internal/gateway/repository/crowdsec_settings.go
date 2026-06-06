package repository

import (
	"context"
	"database/sql"
)

// CrowdSecSettingsRepository reads and writes the per-agent crowdsec_settings
// row (ban duration, progressive-ban knobs, debug mode).
type CrowdSecSettingsRepository interface {
	// GetSettingsRow returns the six settings columns for an agent. Pattern-D
	// row-handoff: the caller scans into its CrowdSecSettings and falls back to
	// defaults on error.
	GetSettingsRow(ctx context.Context, agentID string) *sql.Row

	// UpsertSettings inserts-or-updates the crowdsec_settings row for an agent.
	// The five values (agent_id + four knobs) are passed variadically.
	UpsertSettings(ctx context.Context, args ...interface{}) error
}
