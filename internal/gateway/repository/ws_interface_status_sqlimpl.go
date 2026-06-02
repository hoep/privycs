package repository

import (
	"context"
	"database/sql"
)

// WSInterfaceStatusSQL is the production *sql.DB-backed
// WSInterfaceStatusRepository.
type WSInterfaceStatusSQL struct {
	db *sql.DB
}

// NewWSInterfaceStatusSQL returns a WSInterfaceStatusSQL bound to the given
// *sql.DB.
func NewWSInterfaceStatusSQL(db *sql.DB) *WSInterfaceStatusSQL {
	return &WSInterfaceStatusSQL{db: db}
}

// GetInterfaceStatusByNameRow -- checkInterfaceStatusChanged. SQL preserved
// verbatim.
func (r *WSInterfaceStatusSQL) GetInterfaceStatusByNameRow(ctx context.Context, interfaceName, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT status FROM wireguard_interfaces
		WHERE interface_name = $1 AND agent_id = $2
	`, interfaceName, agentID)
}

// UpdateInterfaceStatusByName -- updateInterfaceStatusInDB. SQL preserved
// verbatim.
func (r *WSInterfaceStatusSQL) UpdateInterfaceStatusByName(ctx context.Context, newStatus, interfaceName, agentID string) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces
		SET status = $1, updated_at = NOW()
		WHERE interface_name = $2 AND agent_id = $3
	`, newStatus, interfaceName, agentID)
}

// InsertInterfaceStateChangeEvent -- logInterfaceStateChangeEvent. SQL
// preserved verbatim (7 values variadic).
func (r *WSInterfaceStatusSQL) InsertInterfaceStateChangeEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO interface_control_events (
			event_id, interface_name, agent_id, event_type, triggered_by, success, error_message
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, args...)
	return err
}
