package repository

import (
	"context"
	"database/sql"
)

// PeerExpiryRepository abstracts SQL access for the peer-expiry worker
// (cmd/gateway/peer_expiry_worker.go): the per-protocol "expired but still
// connected" enumerations and the mark-disconnected write-backs for
// WireGuard peers, OpenVPN clients, and IPSec connections.
//
// (The per-interface obfuscation lookup the WireGuard branch also performs
// reuses WireGuardSQL.IsInterfaceObfuscationEnabled -- identical SQL.)
//
// Scope (Phase 2.65): 6 of the 7 inline-SQL sites in peer_expiry_worker.go;
// the 7th reuses the WireGuard repo.
type PeerExpiryRepository interface {
	// ListExpiredWireGuardPeersRows returns connected WG peers whose
	// expires_at has passed (Pattern-D).
	ListExpiredWireGuardPeersRows(ctx context.Context) (*sql.Rows, error)
	// MarkWireGuardPeerDisconnected sets a peer is_connected=false (no delete).
	MarkWireGuardPeerDisconnected(ctx context.Context, peerID int) error
	// ListExpiredOpenVPNClientsRows returns connected OpenVPN clients whose
	// expires_at has passed (Pattern-D).
	ListExpiredOpenVPNClientsRows(ctx context.Context) (*sql.Rows, error)
	// MarkOpenVPNClientDisconnected sets a client is_connected=false.
	MarkOpenVPNClientDisconnected(ctx context.Context, clientID int) error
	// ListExpiredIPSecConnectionsRows returns connected IPSec connections
	// whose expires_at has passed (Pattern-D).
	ListExpiredIPSecConnectionsRows(ctx context.Context) (*sql.Rows, error)
	// MarkIPSecConnectionDisconnected sets a connection is_connected=false.
	MarkIPSecConnectionDisconnected(ctx context.Context, connID int) error
}
