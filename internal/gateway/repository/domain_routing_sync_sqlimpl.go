package repository

import (
	"context"
	"database/sql"
	"errors"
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

// learnedIPLifetime is how long an address stays without being seen in a DNS
// answer or a connection.
const learnedIPLifetime = "1 month"

// GetLearnedIPsRow returns the addresses learned for a group as a JSON array.
func (r *DomainRoutingSyncSQL) GetLearnedIPsRow(ctx context.Context, groupID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT COALESCE(jsonb_agg(ip ORDER BY ip), '[]'::jsonb) FROM domain_routing_learned_ips
		 WHERE group_id = $1 AND last_seen > NOW() - $2::interval`, groupID, learnedIPLifetime)
}

// DeleteExpiredLearnedIPs forgets the addresses that have not been seen for the
// lifetime. A site drops them from its sets by itself within the hour.
func (r *DomainRoutingSyncSQL) DeleteExpiredLearnedIPs(ctx context.Context) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM domain_routing_learned_ips WHERE last_seen <= NOW() - $1::interval`, learnedIPLifetime)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// GetGroupIDByRuleRow -- domain-routing rule's parent-group lookup. SQL
// preserved verbatim.
func (r *DomainRoutingSyncSQL) GetGroupIDByRuleRow(ctx context.Context, ruleID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		"SELECT group_id FROM domain_routing_rules WHERE id = $1", ruleID)
}

// StoreLearnedIPs stores the addresses a site has just seen in use for a group. The row stays locked in
// between, so a domain removed at the same time cannot get its addresses back.
func (r *DomainRoutingSyncSQL) StoreLearnedIPs(ctx context.Context, ipsJSON string, groupID int, agentID, rulesKey string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var id int
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM domain_routing_groups WHERE id = $1 AND agent_id = $2 FOR UPDATE`, groupID, agentID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // deleted in the meantime
	}
	if err != nil {
		return err
	}
	if rulesKey != "" {
		rows, err := tx.QueryContext(ctx,
			`SELECT domain_pattern FROM domain_routing_rules WHERE group_id = $1 AND enabled AND rule_type <> 'ip_range'`, groupID)
		if err != nil {
			return err
		}
		defer rows.Close()
		var rules []DomainRoutingRule
		for rows.Next() {
			rule := DomainRoutingRule{RuleType: "domain", Enabled: true}
			if err := rows.Scan(&rule.DomainPattern); err != nil {
				return err
			}
			rules = append(rules, rule)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if DomainRulesKey(rules) != rulesKey {
			return nil
		}
	}
	if _, err := tx.ExecContext(ctx, `
			INSERT INTO domain_routing_learned_ips (group_id, ip)
			SELECT DISTINCT $2::int, val FROM jsonb_array_elements_text($1::jsonb) AS val
			ON CONFLICT (group_id, ip) DO UPDATE SET last_seen = NOW()`, ipsJSON, groupID); err != nil {
		return err
	}
	return tx.Commit()
}
