package repository

import (
	"context"
	"database/sql"
)

// PeerEventSQL is the production *sql.DB-backed PeerEventRepository.
type PeerEventSQL struct {
	db *sql.DB
}

// NewPeerEventSQL returns a PeerEventSQL bound to the given *sql.DB.
func NewPeerEventSQL(db *sql.DB) *PeerEventSQL {
	return &PeerEventSQL{db: db}
}

// GetLastConnectedEventRow -- peerConnectedRecently. SQL preserved verbatim.
func (r *PeerEventSQL) GetLastConnectedEventRow(ctx context.Context, peerPublicKey, interfaceName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT MAX(event_timestamp) FROM peer_activity_events
		WHERE peer_public_key = $1 AND interface_name = $2
		  AND event_type = 'connected' AND event_timestamp > NOW() - INTERVAL '24 hours'
	`, peerPublicKey, interfaceName)
}

// GetPeerIDByKeyInterfaceAgentRow -- getPeerIDFromDatabase. SQL preserved
// verbatim.
func (r *PeerEventSQL) GetPeerIDByKeyInterfaceAgentRow(ctx context.Context, publicKey, interfaceName, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.id FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.public_key = $1 AND i.interface_name = $2 AND i.agent_id = $3 LIMIT 1
	`, publicKey, interfaceName, agentID)
}

// InsertPeerActivityEvent -- insertPeerActivityEvent event store. SQL
// preserved verbatim (11 placeholders, variadic args).
func (r *PeerEventSQL) InsertPeerActivityEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_activity_events (
			event_id, peer_id, peer_public_key, peer_endpoint, allowed_ips, server_id,
			interface_name, event_type, event_timestamp, last_handshake, disconnect_reason
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, args...)
	return err
}

// UpsertPeerConnectionState -- insertPeerActivityEvent state upsert. SQL
// preserved verbatim.
func (r *PeerEventSQL) UpsertPeerConnectionState(ctx context.Context, peerPublicKey, interfaceName string, isConnected bool, peerEndpoint string, lastHandshake interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_connection_state (
			peer_public_key, interface_name, is_connected, last_state_change,
			last_endpoint, last_handshake
		) VALUES ($1, $2, $3, NOW(), $4, $5)
		ON CONFLICT (peer_public_key, interface_name)
		DO UPDATE SET
			is_connected = EXCLUDED.is_connected,
			last_state_change = NOW(),
			last_endpoint = EXCLUDED.last_endpoint,
			last_handshake = EXCLUDED.last_handshake
	`, peerPublicKey, interfaceName, isConnected, peerEndpoint, lastHandshake)
	return err
}

// GetPeerEventMetaRow -- broadcastPeerActivityEvent metadata. SQL
// preserved verbatim (COALESCE only on peer_type).
func (r *PeerEventSQL) GetPeerEventMetaRow(ctx context.Context, publicKey string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.peer_name, COALESCE(p.peer_type, 'other'), i.interface_role
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.public_key = $1
		LIMIT 1
	`, publicKey)
}

// GetPeerConnectionStateRow -- handlePeerStateChangeWithDebounce state
// check. SQL preserved verbatim.
func (r *PeerEventSQL) GetPeerConnectionStateRow(ctx context.Context, peerPublicKey, interfaceName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT is_connected FROM peer_connection_state
		WHERE peer_public_key = $1 AND interface_name = $2
	`, peerPublicKey, interfaceName)
}

// GetPeerEventMetaCoalescedRow -- the debounce-path metadata lookup.
// DISTINCT from GetPeerEventMetaRow: COALESCE on peer_name and
// interface_role too. SQL preserved verbatim.
func (r *PeerEventSQL) GetPeerEventMetaCoalescedRow(ctx context.Context, publicKey string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(p.peer_name, ''), COALESCE(p.peer_type, 'other'), COALESCE(i.interface_role, 'standard')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.public_key = $1
		LIMIT 1
	`, publicKey)
}

// GetPeerEventFKRow -- storeWireGuardPeerEvent FK lookup. SQL preserved
// verbatim.
func (r *PeerEventSQL) GetPeerEventFKRow(ctx context.Context, publicKey, interfaceName, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.id, p.interface_id, p.peer_name
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.public_key = $1 AND i.interface_name = $2 AND i.agent_id = $3
		LIMIT 1
	`, publicKey, interfaceName, agentID)
}

// InsertWireGuardPeerEvent -- storeWireGuardPeerEvent audit insert. SQL
// preserved verbatim (10 placeholders, variadic args).
func (r *PeerEventSQL) InsertWireGuardPeerEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO wireguard_peer_events (
			peer_id, interface_id, interface_name, agent_id,
			peer_name, public_key, event_type,
			endpoint_ip, allowed_ips,
			disconnect_reason, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
	`, args...)
	return err
}
