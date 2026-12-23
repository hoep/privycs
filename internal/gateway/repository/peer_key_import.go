package repository

import (
	"context"
	"database/sql"
)

// PeerKeyImportRepository abstracts SQL access for the peer private/preshared
// key import API (cmd/gateway/peer_key_import.go): the existence check and the
// set/clear of the encrypted key columns on wireguard_peers.
//
// Keys are encrypted in the handler before storage; the repository moves the
// already-encrypted blobs and never sees plaintext.
//
// Scope (Phase 2.84): the inline-SQL sites in peer_key_import.go (the import
// and delete handlers share one existence check).
type PeerKeyImportRepository interface {
	// PeerExistsRow returns EXISTS(...) for a peer id (Pattern-D).
	PeerExistsRow(ctx context.Context, peerID string) *sql.Row
	// PeerPublicKeyRow returns the peer's public key (Pattern-D).
	PeerPublicKeyRow(ctx context.Context, peerID string) *sql.Row
	// SetPeerImportedKeys writes the encrypted private key and, if given, the
	// preshared key.
	SetPeerImportedKeys(ctx context.Context, encryptedPrivateKey, encryptedPresharedKey interface{}, peerID string) error
	// ClearPeerImportedKeys NULLs the encrypted private key.
	ClearPeerImportedKeys(ctx context.Context, peerID string) error
}
