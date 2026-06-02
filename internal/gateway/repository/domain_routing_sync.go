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
}
