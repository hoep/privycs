package repository

import (
	"context"
	"database/sql"
)

// InterfaceControlRepository abstracts SQL access for the interface
// start/stop/restart control API (cmd/gateway/interfaces_control.go): the
// interface_control_events audit log, the interface-detail lookups that drive
// the overlay-vs-standard branch, and the peer enumerations used when an
// overlay_providers interface fans the command out to its namespaces.
//
// Scope (Phase 2.63): the 7 inline-SQL sites in interfaces_control.go (start
// and stop share one detail lookup; restart adds the obfuscation column).
type InterfaceControlRepository interface {
	// InsertInterfaceControlEvent appends one interface_control_events row
	// (9 values variadic).
	InsertInterfaceControlEvent(ctx context.Context, args ...interface{}) error
	// GetInterfaceControlDetailsRow returns (id, agent_id, interface_name,
	// interface_role) for start/stop branching (Pattern-D).
	GetInterfaceControlDetailsRow(ctx context.Context, interfaceID string) *sql.Row
	// GetInterfaceControlDetailsWithObfuscationRow is the restart variant
	// that also returns obfuscation_enabled (awg-quick vs wg-quick selector).
	GetInterfaceControlDetailsWithObfuscationRow(ctx context.Context, interfaceID string) *sql.Row
	// ListInterfacePeersRows returns (id, peer_name) for all peers of an
	// interface, ordered by name (start path; Pattern-D).
	ListInterfacePeersRows(ctx context.Context, interfaceID int) (*sql.Rows, error)
	// ListInterfacePeersWithNamespaceRows returns (id, peer_name) for peers
	// that have an active namespace (stop path; Pattern-D).
	ListInterfacePeersWithNamespaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error)
	// ListInterfacePeersAndNamespaceRows returns (id, peer_name,
	// network_namespace) for all peers (restart path; Pattern-D).
	ListInterfacePeersAndNamespaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error)
}
