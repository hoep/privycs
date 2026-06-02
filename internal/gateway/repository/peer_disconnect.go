package repository

import (
	"context"
	"database/sql"
)

// PeerDisconnectRepository abstracts SQL access for the peer-disconnect
// handler (cmd/gateway/websocket_peer_disconnected_handler.go): the peer
// lookup by interface+key, the latency clear, and the routing_events audit
// insert.
//
// Scope (Phase 2.102): the 3 inline-SQL sites in
// websocket_peer_disconnected_handler.go.
type PeerDisconnectRepository interface {
	// GetPeerByInterfaceAndKeyRow returns (id, peer_name) for a peer matched
	// by interface name + agent + public key (Pattern-D).
	GetPeerByInterfaceAndKeyRow(ctx context.Context, interfaceName, agentID, peerPublicKey string) *sql.Row
	// ClearPeerLatency NULLs latency_ms on disconnect.
	ClearPeerLatency(ctx context.Context, peerID int) error
	// InsertRoutingEvent appends a routing_events audit row (5 values
	// variadic).
	InsertRoutingEvent(ctx context.Context, args ...interface{}) error
}
