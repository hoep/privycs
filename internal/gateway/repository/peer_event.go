package repository

import (
	"context"
	"database/sql"
)

// PeerEventRepository abstracts SQL access for peer connect/disconnect
// event monitoring (cmd/gateway/websocket_peer_handlers.go): the
// peer_activity_events log, the peer_connection_state current-state
// upsert, the wireguard_peer_events audit table, and the peer-metadata
// lookups that decorate the events.
//
// Scope (Phase 2.48): the 9 inline-SQL sites in websocket_peer_handlers.go.
// The debounce/flap state machine, grace-period gating and broadcast stay
// in the handler; only the SQL boundary moves here.
type PeerEventRepository interface {
	// GetLastConnectedEventRow returns MAX(event_timestamp) for a peer's
	// 'connected' events in the last 24h (Pattern-D; err==nil => found).
	GetLastConnectedEventRow(ctx context.Context, peerPublicKey, interfaceName string) *sql.Row
	// GetPeerIDByKeyInterfaceAgentRow returns the peer id for a
	// key/interface/agent triple (Pattern-D).
	GetPeerIDByKeyInterfaceAgentRow(ctx context.Context, publicKey, interfaceName, agentID string) *sql.Row
	// InsertPeerActivityEvent appends a peer_activity_events row (11
	// values, variadic).
	InsertPeerActivityEvent(ctx context.Context, args ...interface{}) error
	// UpsertPeerConnectionState upserts the current connection state
	// (ON CONFLICT (peer_public_key, interface_name)).
	UpsertPeerConnectionState(ctx context.Context, peerPublicKey, interfaceName string, isConnected bool, peerEndpoint string, lastHandshake interface{}) error
	// GetPeerEventMetaRow returns (peer_name, COALESCE(peer_type),
	// interface_role) for the broadcast decoration (Pattern-D).
	GetPeerEventMetaRow(ctx context.Context, publicKey string) *sql.Row
	// GetPeerConnectionStateRow returns is_connected (Pattern-D).
	GetPeerConnectionStateRow(ctx context.Context, peerPublicKey, interfaceName string) *sql.Row
	// GetPeerEventMetaCoalescedRow is the debounce-path metadata lookup --
	// DISTINCT from GetPeerEventMetaRow: COALESCE on peer_name and
	// interface_role too (Pattern-D).
	GetPeerEventMetaCoalescedRow(ctx context.Context, publicKey string) *sql.Row
	// GetPeerEventFKRow returns (id, interface_id, peer_name) for the
	// audit-event FK references (Pattern-D; nullable scans).
	GetPeerEventFKRow(ctx context.Context, publicKey, interfaceName, agentID string) *sql.Row
	// InsertWireGuardPeerEvent appends a wireguard_peer_events audit row
	// (10 values, variadic).
	InsertWireGuardPeerEvent(ctx context.Context, args ...interface{}) error
}
