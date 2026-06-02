package repository

import (
	"context"
	"database/sql"
)

// CrowdSecBroadcastRepository abstracts SQL access for the security-ban
// broadcast helpers (cmd/gateway/crowdsec_api_broadcasts.go): the last
// ban-event-type lookup (state-change detection), the active-agent
// enumeration, and the active-bans count.
//
// Scope (Phase 2.91): the 4 inline-SQL sites in crowdsec_api_broadcasts.go
// (the already-banned and was-banned checks share one query).
type CrowdSecBroadcastRepository interface {
	// GetLastBanEventTypeRow returns the most recent ban event_type for an IP
	// (Pattern-D). Shared by isIPAlreadyBanned / wasIPBannedBefore.
	GetLastBanEventTypeRow(ctx context.Context, ipAddress string) *sql.Row
	// ListActiveAgentIDsRows returns the agent_ids of active agents
	// (Pattern-D).
	ListActiveAgentIDsRows(ctx context.Context) (*sql.Rows, error)
	// CountActiveBansRow returns the count of non-expired crowdsec_decisions
	// (Pattern-D).
	CountActiveBansRow(ctx context.Context) *sql.Row

	// CountActiveBansForAgentRow returns the count of non-expired
	// crowdsec_decisions scoped to one agent (Pattern-D) -- the real-time
	// active-bans recalculation in the admin stats endpoint.
	CountActiveBansForAgentRow(ctx context.Context, agentID string) *sql.Row
}
