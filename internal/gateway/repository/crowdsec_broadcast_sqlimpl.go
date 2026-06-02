package repository

import (
	"context"
	"database/sql"
)

// CrowdSecBroadcastSQL is the production *sql.DB-backed
// CrowdSecBroadcastRepository.
type CrowdSecBroadcastSQL struct {
	db *sql.DB
}

// NewCrowdSecBroadcastSQL returns a CrowdSecBroadcastSQL bound to the given
// *sql.DB.
func NewCrowdSecBroadcastSQL(db *sql.DB) *CrowdSecBroadcastSQL {
	return &CrowdSecBroadcastSQL{db: db}
}

// GetLastBanEventTypeRow -- isIPAlreadyBanned / wasIPBannedBefore. SQL
// preserved verbatim.
func (r *CrowdSecBroadcastSQL) GetLastBanEventTypeRow(ctx context.Context, ipAddress string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT event_type FROM system_activity_events
		WHERE target_id = $1 AND event_type IN ('security_ban_created', 'security_ban_expired')
		ORDER BY event_timestamp DESC LIMIT 1
	`, ipAddress)
}

// ListActiveAgentIDsRows -- broadcastSecurityAlertCountNow. SQL preserved
// verbatim.
func (r *CrowdSecBroadcastSQL) ListActiveAgentIDsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT agent_id FROM agent_configurations WHERE status = 'active'`)
}

// CountActiveBansRow -- broadcastActiveBansCount. SQL preserved verbatim.
func (r *CrowdSecBroadcastSQL) CountActiveBansRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM crowdsec_decisions WHERE is_active = true AND (expires_at IS NULL OR expires_at > NOW())`)
}

// CountActiveBansForAgentRow -- crowdsec admin stats per-agent recalculation.
// SQL preserved verbatim.
func (r *CrowdSecBroadcastSQL) CountActiveBansForAgentRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM crowdsec_decisions
	          WHERE agent_id = $1
	          AND is_active = true
	          AND (expires_at IS NULL OR expires_at > NOW())`, agentID)
}
