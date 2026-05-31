package repository

import (
	"context"
	"database/sql"
)

// OverlayRoutingSQL is the production *sql.DB-backed
// OverlayRoutingRepository.
type OverlayRoutingSQL struct {
	db *sql.DB
}

// NewOverlayRoutingSQL returns an OverlayRoutingSQL bound to the given
// *sql.DB.
func NewOverlayRoutingSQL(db *sql.DB) *OverlayRoutingSQL {
	return &OverlayRoutingSQL{db: db}
}

// DeleteBypassNetwork migrated from
// cmd/gateway/overlay_client_routing.go's DeleteBypassNetwork. SQL
// preserved verbatim.
func (r *OverlayRoutingSQL) DeleteBypassNetwork(ctx context.Context, networkID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM overlay_bypass_networks WHERE id = $1`,
		networkID,
	)
	return err
}
