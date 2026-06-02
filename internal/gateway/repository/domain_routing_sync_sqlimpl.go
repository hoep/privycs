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
