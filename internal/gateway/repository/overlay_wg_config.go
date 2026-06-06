package repository

import (
	"context"
	"database/sql"
)

// OverlayWGConfigRepository abstracts SQL access for the overlay WireGuard
// namespace config generator (cmd/gateway/overlay_wireguard_config_generator.go):
// the per-peer config projection, the validation-field read, and the
// overlay-provider peer enumeration.
//
// The encrypted private-key column is scanned then decrypted by the handler;
// the repository hands it back as an opaque blob.
//
// Scope (Phase 2.104): the 3 inline-SQL sites in
// overlay_wireguard_config_generator.go.
type OverlayWGConfigRepository interface {
	// GetOverlayPeerConfigRow returns the full overlay_providers peer config
	// projection for namespace .conf generation (Pattern-D).
	GetOverlayPeerConfigRow(ctx context.Context, peerID int) *sql.Row
	// GetPeerValidationFieldsRow returns (private_key, address, public_key,
	// endpoint) for pre-generation validation (Pattern-D).
	GetPeerValidationFieldsRow(ctx context.Context, peerID int) *sql.Row
	// ListOverlayProviderPeerIDsRows returns the ids of overlay_providers
	// peers that have a namespace assigned (Pattern-D).
	ListOverlayProviderPeerIDsRows(ctx context.Context) (*sql.Rows, error)
}
