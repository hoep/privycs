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

// InsertRoutingEvent -- logDisconnectEvent (5 values variadic:
// agent_id, peer_id, trigger_type, client_ip, success).
//
// The migrated INSERT omitted event_type, which is NOT NULL with no default, so
// every call failed with
// ERROR: null value in column "event_type" of relation "routing_events" violates
// not-null constraint -- and because logDisconnectEvent only logs the error
// (websocket_peer_disconnected_handler.go:99), the loss was silent: the live
// table holds 29536 trigger_type='peer_connected' rows and ZERO
// trigger_type='peer_disconnected' rows.
//
// event_type is the event CATEGORY and trigger_type the specific trigger; the
// caller already supplies trigger_type='peer_disconnected'. The category is
// therefore supplied here as the literal 'wireguard_routing' -- exactly what the
// peer_connected counterpart writes for the same peer on the same table
// (wireguard_sqlimpl.go:2045, called with eventType='wireguard_routing' from
// websocket_peer_connected_handler.go:279), and the same shape as
// InsertRotationEvent, which likewise pins event_type='rotation' in the VALUES
// list. The caller's arguments and their order are unchanged.
func (r *PeerDisconnectSQL) InsertRoutingEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id,
			peer_id,
			trigger_type,
			client_ip,
			success,
			event_type,
			created_at
		) VALUES ($1, $2, $3, $4, $5, 'wireguard_routing', NOW())
	`, args...)
	return err
}
