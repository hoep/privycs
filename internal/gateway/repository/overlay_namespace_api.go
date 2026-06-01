package repository

import (
	"context"
	"database/sql"
)

// OverlayNamespaceAPIRepository abstracts SQL access for the overlay
// namespace management API (cmd/gateway/overlay_namespace_api.go): peer
// namespace/interface lookups, the namespace listing + status reads, the
// agent-driven sync write-back, and the autostart-peer enumerations.
//
// All readers use Pattern-D row(s)-handoff; the encrypted private-key column
// in the autostart projection is an opaque blob handed to the agent.
//
// Scope (Phase 2.64): the 7 inline-SQL sites in overlay_namespace_api.go.
type OverlayNamespaceAPIRepository interface {
	// GetPeerNamespaceRow returns a peer's network_namespace by peer +
	// interface (Pattern-D).
	GetPeerNamespaceRow(ctx context.Context, peerID, interfaceID int) *sql.Row
	// GetPeerInterfaceIDRow returns a peer's interface_id (Pattern-D).
	GetPeerInterfaceIDRow(ctx context.Context, peerID int) *sql.Row
	// ListOverlayNamespacesRows returns all overlay peers that have a
	// namespace assigned (Pattern-D).
	ListOverlayNamespacesRows(ctx context.Context) (*sql.Rows, error)
	// GetNamespaceStatusRow returns (id, interface_id, peer_name,
	// health_status) for a namespace (Pattern-D).
	GetNamespaceStatusRow(ctx context.Context, namespace string) *sql.Row
	// UpdatePeerNamespaceSync writes the agent-reported overlay sync state
	// (autostart, config hash, status, last_sync) for one peer.
	UpdatePeerNamespaceSync(ctx context.Context, args ...interface{}) error
	// ListAgentOverlayPeerNamesRows returns the valid peer names for an
	// agent's overlay_providers interfaces, for orphan detection (Pattern-D).
	ListAgentOverlayPeerNamesRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListAgentAutostartPeerConfigsRows returns the full autostart-peer
	// config for an agent (incl. opaque private-key blob) (Pattern-D).
	ListAgentAutostartPeerConfigsRows(ctx context.Context, agentID string) (*sql.Rows, error)
}
