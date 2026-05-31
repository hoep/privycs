package repository

import (
	"context"
	"database/sql"
)

// OpenVPNSQL is the production *sql.DB-backed OpenVPNRepository.
type OpenVPNSQL struct {
	db *sql.DB
}

// NewOpenVPNSQL returns an OpenVPNSQL bound to the given *sql.DB.
func NewOpenVPNSQL(db *sql.DB) *OpenVPNSQL {
	return &OpenVPNSQL{db: db}
}

// SetInterfaceStatus migrated from cmd/gateway/interface_migration_service.go.
// SQL preserved verbatim.
func (r *OpenVPNSQL) SetInterfaceStatus(ctx context.Context, ifaceID int, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_interfaces SET status = $1 WHERE id = $2`,
		status, ifaceID,
	)
	return err
}

// DeleteInterface migrated from cmd/gateway/interface_migration_service.go's
// rollback paths.
func (r *OpenVPNSQL) DeleteInterface(ctx context.Context, ifaceID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM openvpn_interfaces WHERE id = $1`,
		ifaceID,
	)
	return err
}
