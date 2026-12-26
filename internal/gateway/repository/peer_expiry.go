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
	// ListExpiredWireGuardPeersRows returns WG peers on their interface whose
	// access has ended: expired, or their user is deactivated (Pattern-D).
	ListExpiredWireGuardPeersRows(ctx context.Context) (*sql.Rows, error)
	// MarkWireGuardPeerExpired records that the site removed a peer (no delete).
	MarkWireGuardPeerExpired(ctx context.Context, peerID int) error
	// ListRestorableWireGuardPeersRows returns the peers taken off their
	// interface whose access is valid again (Pattern-D).
	ListRestorableWireGuardPeersRows(ctx context.Context) (*sql.Rows, error)
	// MarkWireGuardPeerRestored records that a peer is back on its interface.
	MarkWireGuardPeerRestored(ctx context.Context, peerID int) error
	// ListExpiredOpenVPNClientsRows returns OpenVPN clients whose access has
	// ended and that are connected or not refused yet (Pattern-D).
	ListExpiredOpenVPNClientsRows(ctx context.Context) (*sql.Rows, error)
	// MarkOpenVPNClientDisconnected records that the site refuses a client.
	MarkOpenVPNClientDisconnected(ctx context.Context, clientID int) error
	// ListRestorableOpenVPNClientsRows returns the refused clients whose access
	// is valid again (Pattern-D).
	ListRestorableOpenVPNClientsRows(ctx context.Context) (*sql.Rows, error)
	// MarkOpenVPNClientRestored records that the site accepts a client again.
	MarkOpenVPNClientRestored(ctx context.Context, clientID int) error
	// ListExpiredIPSecConnectionsRows returns connected IPSec connections
	// whose access has ended (Pattern-D).
	ListExpiredIPSecConnectionsRows(ctx context.Context) (*sql.Rows, error)
	// MarkIPSecConnectionDisconnected sets a connection is_connected=false.
	MarkIPSecConnectionDisconnected(ctx context.Context, connID int) error
}
