package repository

import (
	"context"
	"database/sql"
)

// DomainRoutingSyncRepository reads the domain_routing_groups state needed to
// build the per-agent domain-routing sync payload.
type DomainRoutingSyncRepository interface {
	// GetLearnedIPsRow returns the learned_ips JSON column for a routing
	// group. The caller scans into a sql.NullString.
	GetLearnedIPsRow(ctx context.Context, groupID int) *sql.Row

	// GetGroupIDByRuleRow returns the group_id of a domain_routing_rules row.
	// Pattern-D row-handoff (caller scans an int, treats no-rows as 404).
	GetGroupIDByRuleRow(ctx context.Context, ruleID int) *sql.Row

	// UpdateLearnedIPsUnion merges newIPsJSON into a group's learned_ips via a
	// jsonb set-union (dedup), scoped to id + agent_id so a stale partial
	// ipset never drops previously-learned IPs. newIPsJSON is the marshalled
	// []string the caller already produced.
	UpdateLearnedIPsUnion(ctx context.Context, newIPsJSON string, groupID int, agentID string) error
}
