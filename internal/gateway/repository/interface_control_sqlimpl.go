package repository

import (
	"context"
	"database/sql"
)

// InterfaceControlSQL is the production *sql.DB-backed
// InterfaceControlRepository.
type InterfaceControlSQL struct {
	db *sql.DB
}

// NewInterfaceControlSQL returns an InterfaceControlSQL bound to the given
// *sql.DB.
func NewInterfaceControlSQL(db *sql.DB) *InterfaceControlSQL {
	return &InterfaceControlSQL{db: db}
}

// InsertInterfaceControlEvent -- logInterfaceControlEvent. SQL preserved
// verbatim.
func (r *InterfaceControlSQL) InsertInterfaceControlEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO interface_control_events (
			event_id, interface_id, interface_name, agent_id, event_type,
			user_email, success, error_message, command_sent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, args...)
	return err
}

// GetInterfaceControlDetailsRow -- HandleStartInterface/HandleStopInterface
// detail lookup. SQL preserved verbatim.
func (r *InterfaceControlSQL) GetInterfaceControlDetailsRow(ctx context.Context, interfaceID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, agent_id, interface_name, interface_role
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID)
}

// GetInterfaceControlDetailsWithObfuscationRow -- HandleRestartInterface
// detail lookup. SQL preserved verbatim (adds obfuscation_enabled).
func (r *InterfaceControlSQL) GetInterfaceControlDetailsWithObfuscationRow(ctx context.Context, interfaceID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, agent_id, interface_name, interface_role,
		       COALESCE(obfuscation_enabled, false)
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID)
}

// ListInterfacePeersRows -- handleStartOverlayProviders. SQL preserved
// verbatim.
func (r *InterfaceControlSQL) ListInterfacePeersRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, peer_name FROM wireguard_peers
		WHERE interface_id = $1
		ORDER BY peer_name
	`, interfaceID)
}

// ListInterfacePeersWithNamespaceRows -- handleStopOverlayProviders. SQL
// preserved verbatim.
func (r *InterfaceControlSQL) ListInterfacePeersWithNamespaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, peer_name FROM wireguard_peers
		WHERE interface_id = $1 AND network_namespace IS NOT NULL
		ORDER BY peer_name
	`, interfaceID)
}

// ListInterfacePeersAndNamespaceRows -- handleRestartOverlayProviders. SQL
// preserved verbatim.
func (r *InterfaceControlSQL) ListInterfacePeersAndNamespaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, peer_name, network_namespace FROM wireguard_peers
		WHERE interface_id = $1
		ORDER BY peer_name
	`, interfaceID)
}
