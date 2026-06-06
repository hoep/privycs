package repository

import (
	"context"
	"database/sql"
)

// OverlayImportRepository abstracts SQL access for the overlay interface/peer
// import API (cmd/gateway/overlay_interface_import_api.go): the find-or-create
// flows for imported overlay wireguard_interfaces and wireguard_peers.
//
// Encrypted key columns (private_key_encrypted, preshared_key_encrypted) are
// written from values the importer supplies -- the repository moves them as
// opaque blobs.
//
// Scope (Phase 2.62): the 6 inline-SQL sites in overlay_interface_import_api.go
// (the two identical namespace UPDATEs share one method).
type OverlayImportRepository interface {
	// FindOverlayInterfaceByKeyRow returns the id of an existing overlay
	// interface with a matching private key (Pattern-D; ErrNoRows => create).
	FindOverlayInterfaceByKeyRow(ctx context.Context, privateKey string) *sql.Row
	// InsertImportedOverlayInterfaceRow creates an overlay interface and
	// returns its id (Pattern-D RETURNING; 6 values variadic). SQL preserves
	// the import path's literal defaults verbatim.
	InsertImportedOverlayInterfaceRow(ctx context.Context, args ...interface{}) *sql.Row
	// FindPeerByEndpointRow returns (id, network_namespace) of an existing
	// peer matched by interface + endpoint (Pattern-D).
	FindPeerByEndpointRow(ctx context.Context, interfaceID int, endpoint string) *sql.Row
	// SetPeerNamespaceActive assigns a network namespace and marks a peer
	// active. Covers both namespace-assign sites in the import flow.
	SetPeerNamespaceActive(ctx context.Context, namespace string, peerID int) error
	// InsertImportedOverlayPeerRow creates an overlay peer and returns its id
	// (Pattern-D RETURNING; 9 values variadic, encrypted blobs opaque).
	InsertImportedOverlayPeerRow(ctx context.Context, args ...interface{}) *sql.Row
}
