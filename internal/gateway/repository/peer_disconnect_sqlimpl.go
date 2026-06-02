package repository

import (
	"context"
	"database/sql"
)

// PeerDisconnectSQL is the production *sql.DB-backed PeerDisconnectRepository.
type PeerDisconnectSQL struct {
	db *sql.DB
}

// NewPeerDisconnectSQL returns a PeerDisconnectSQL bound to the given *sql.DB.
func NewPeerDisconnectSQL(db *sql.DB) *PeerDisconnectSQL {
	return &PeerDisconnectSQL{db: db}
}

// GetPeerByInterfaceAndKeyRow -- processDisconnect lookup. SQL preserved
// verbatim.
func (r *PeerDisconnectSQL) GetPeerByInterfaceAndKeyRow(ctx context.Context, interfaceName, agentID, peerPublicKey string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.id, p.peer_name
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.interface_name = $1 AND i.agent_id = $2 AND p.public_key = $3
	`, interfaceName, agentID, peerPublicKey)
}

// ClearPeerLatency -- processDisconnect latency clear. SQL preserved verbatim.
func (r *PeerDisconnectSQL) ClearPeerLatency(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET latency_ms = NULL,
		    updated_at = NOW()
		WHERE id = $1
	`, peerID)
	return err
}

// InsertRoutingEvent -- logDisconnectEvent. SQL preserved verbatim (5 values
// variadic).
func (r *PeerDisconnectSQL) InsertRoutingEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id,
			peer_id,
			trigger_type,
			client_ip,
			success,
			created_at
		) VALUES ($1, $2, $3, $4, $5, NOW())
	`, args...)
	return err
}
