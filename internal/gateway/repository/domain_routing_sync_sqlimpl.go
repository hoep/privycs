package repository

import (
	"context"
	"database/sql"
)

// DomainRoutingSyncSQL is the production *sql.DB-backed
// DomainRoutingSyncRepository.
type DomainRoutingSyncSQL struct {
	db *sql.DB
}

// NewDomainRoutingSyncSQL returns a DomainRoutingSyncSQL bound to the given
// *sql.DB.
func NewDomainRoutingSyncSQL(db *sql.DB) *DomainRoutingSyncSQL {
	return &DomainRoutingSyncSQL{db: db}
}

// GetLearnedIPsRow -- syncDomainRoutingToAgent learned-IPs load. SQL preserved
// verbatim.
func (r *DomainRoutingSyncSQL) GetLearnedIPsRow(ctx context.Context, groupID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT learned_ips FROM domain_routing_groups WHERE id = $1`, groupID)
}

// GetGroupIDByRuleRow -- domain-routing rule's parent-group lookup. SQL
// preserved verbatim.
func (r *DomainRoutingSyncSQL) GetGroupIDByRuleRow(ctx context.Context, ruleID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		"SELECT group_id FROM domain_routing_rules WHERE id = $1", ruleID)
}

// UpdateLearnedIPsUnion -- learned-IPs jsonb set-union merge. SQL preserved
// verbatim.
func (r *DomainRoutingSyncSQL) UpdateLearnedIPsUnion(ctx context.Context, newIPsJSON string, groupID int, agentID string) error {
	_, err := r.db.ExecContext(ctx, `
			UPDATE domain_routing_groups
			SET learned_ips = (
				SELECT jsonb_agg(DISTINCT val)
				FROM (
					SELECT val FROM jsonb_array_elements_text(COALESCE(learned_ips, '[]'::jsonb)) AS val
					UNION
					SELECT val FROM jsonb_array_elements_text($1::jsonb) AS val
				) combined
			)
			WHERE id = $2 AND agent_id = $3`,
		newIPsJSON, groupID, agentID)
	return err
}
