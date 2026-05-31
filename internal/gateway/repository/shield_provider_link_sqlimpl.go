package repository

import (
	"context"
	"database/sql"
)

// ShieldProviderLinkSQL is the production *sql.DB-backed
// ShieldProviderLinkRepository.
type ShieldProviderLinkSQL struct {
	db *sql.DB
}

// NewShieldProviderLinkSQL returns a ShieldProviderLinkSQL bound to the
// given *sql.DB.
func NewShieldProviderLinkSQL(db *sql.DB) *ShieldProviderLinkSQL {
	return &ShieldProviderLinkSQL{db: db}
}

// DeleteLink migrated from cmd/gateway/shield_provider_link_api.go's
// link-delete handler. SQL preserved verbatim.
func (r *ShieldProviderLinkSQL) DeleteLink(ctx context.Context, linkID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM overlay_shield_provider_links WHERE id = $1`,
		linkID,
	)
	return err
}

// MarkLinkActive migrated from the activation-success branch in
// cmd/gateway/shield_provider_link_api.go. SQL preserved verbatim
// including the literal 'active' state, dual NOW() timestamps on
// activated_at and updated_at, and parameter order ($1 routing, $2 nat,
// $3 link id).
func (r *ShieldProviderLinkSQL) MarkLinkActive(ctx context.Context, linkID, routingRules, natRules int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE overlay_shield_provider_links SET
			link_status = 'active', routing_rules_count = $1, nat_rules_count = $2,
			activated_at = NOW(), updated_at = NOW()
			WHERE id = $3`,
		routingRules, natRules, linkID,
	)
	return err
}

// MarkLinkInactive migrated from
// cmd/gateway/shield_provider_link_api.go's deactivateShieldProviderLinkSync.
// SQL preserved verbatim including the literal 0/0 rule-count reset and
// the deactivated_at = NOW() timestamp.
func (r *ShieldProviderLinkSQL) MarkLinkInactive(ctx context.Context, linkID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE overlay_shield_provider_links SET
			link_status = 'inactive', routing_rules_count = 0, nat_rules_count = 0,
			deactivated_at = NOW(), updated_at = NOW()
			WHERE id = $1`,
		linkID,
	)
	return err
}

// NextRoutingTableNumber migrated from two sites:
//   - cmd/gateway/shield_provider_link_api.go (link create handler)
//   - cmd/gateway/shield_provider_link_integration.go
//
// SQL preserved verbatim. The Postgres function
// get_next_routing_table_number() reserves and returns the next routing-
// table base id for shield-provider links.
func (r *ShieldProviderLinkSQL) NextRoutingTableNumber(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT get_next_routing_table_number()`,
	).Scan(&n)
	return n, err
}
