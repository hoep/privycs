package repository

import (
	"context"
	"database/sql"
)

// WireGuardSQL is the production *sql.DB-backed WireGuardRepository.
type WireGuardSQL struct {
	db *sql.DB
}

// NewWireGuardSQL returns a WireGuardSQL bound to the given *sql.DB.
func NewWireGuardSQL(db *sql.DB) *WireGuardSQL {
	return &WireGuardSQL{db: db}
}

// SetInterfaceStatus migrated from cmd/gateway/interface_migration_service.go.
// SQL preserved verbatim; updated_at is NOT touched because the original
// sites don't either.
func (r *WireGuardSQL) SetInterfaceStatus(ctx context.Context, ifaceID int, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_interfaces SET status = $1 WHERE id = $2`,
		status, ifaceID,
	)
	return err
}

// SetInterfaceSystemdEnabled migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *WireGuardSQL) SetInterfaceSystemdEnabled(ctx context.Context, ifaceID int, enabled bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_interfaces SET systemd_enabled = $1 WHERE id = $2`,
		enabled, ifaceID,
	)
	return err
}

// DeleteInterface migrated from cmd/gateway/interfaces_handlers_crud.go and
// cmd/gateway/interface_migration_service.go's rollback path.
func (r *WireGuardSQL) DeleteInterface(ctx context.Context, ifaceID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM wireguard_interfaces WHERE id = $1`,
		ifaceID,
	)
	return err
}
