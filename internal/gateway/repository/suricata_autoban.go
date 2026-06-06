package repository

import (
	"context"
	"database/sql"
)

// SuricataAutoBanRepository abstracts SQL access for the Suricata auto-ban
// service (cmd/gateway/suricata_autoban_helpers.go): the suricata_config read,
// the alert-taxonomy lookup, the suricata_auto_bans audit insert, and the
// suricata_alerts auto-ban-status update.
//
// Scope (Phase 2.81): the 4 inline-SQL sites in suricata_autoban_helpers.go.
type SuricataAutoBanRepository interface {
	// GetSuricataConfigRow returns the full suricata_config row for an agent
	// (Pattern-D).
	GetSuricataConfigRow(ctx context.Context, agentID string) *sql.Row
	// GetAlertTaxonomyRow returns the threat-taxonomy columns of a
	// suricata_alerts row for enriching the ban record (Pattern-D).
	GetAlertTaxonomyRow(ctx context.Context, alertID string) *sql.Row
	// InsertAutoBan appends a suricata_auto_bans audit row (26 values
	// variadic).
	InsertAutoBan(ctx context.Context, args ...interface{}) error
	// UpdateAlertAutoBanStatus marks an alert as having triggered an auto-ban
	// and links the CrowdSec decision; returns sql.Result for RowsAffected.
	UpdateAlertAutoBanStatus(ctx context.Context, decisionID int, alertID string) (sql.Result, error)

	// CountWhitelistMatches returns how many crowdsec_whitelist rows match an
	// IP, either by exact ip_address or by inet containment in ip_range -- the
	// isIPWhitelisted gate (caller treats > 0 as whitelisted).
	CountWhitelistMatches(ctx context.Context, ipAddress string) (int, error)

	// ListWhitelistByAgentRows returns the active crowdsec_whitelist entries
	// for an agent (id, ip_address, cidr_notation, whitelist_type, reason,
	// created_by, created_at) ordered by created_at -- the local-whitelist
	// sync. Pattern-D row-handoff.
	ListWhitelistByAgentRows(ctx context.Context, agentID string) (*sql.Rows, error)
}
