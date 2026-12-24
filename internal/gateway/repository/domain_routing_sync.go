package repository

import (
	"context"
	"database/sql"
)

// DomainRoutingSyncRepository reads the domain_routing_groups state needed to
// build the per-agent domain-routing sync payload.
type DomainRoutingSyncRepository interface {
	// GetLearnedIPsRow returns the learned addresses as a JSON array for a routing
	// group. The caller scans into a sql.NullString.
	GetLearnedIPsRow(ctx context.Context, groupID int) *sql.Row

	// GetGroupIDByRuleRow returns the group_id of a domain_routing_rules row.
	// Pattern-D row-handoff (caller scans an int, treats no-rows as 404).
	GetGroupIDByRuleRow(ctx context.Context, ruleID int) *sql.Row

	// DeleteExpiredLearnedIPs forgets addresses that have not been in use for long.
	DeleteExpiredLearnedIPs(ctx context.Context) (int64, error)
	// StoreLearnedIPs adds addresses a site learned to those of a group.
	// ipsJSON is an array of strings. rulesKey is what the site got with the
	// domains it learned them for, see DomainRulesKey; when the group has other
	// domains by now, nothing is stored. It is empty for a site that is too old to
	// send it.
	StoreLearnedIPs(ctx context.Context, ipsJSON string, groupID int, agentID, rulesKey string) error
}
