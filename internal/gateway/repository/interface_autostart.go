package repository

import (
	"context"
	"database/sql"
)

// InterfaceAutostartRepository abstracts SQL access for the interface/peer
// autostart API (cmd/gateway/interfaces_autostart_api.go): the
// wireguard_interfaces autostart/systemd_enabled flags and the
// wireguard_peers overlay_autostart flags, plus the readers that list
// autostart-enabled interfaces and overlay peers for an agent.
//
// Readers use Pattern-D rows-handoff because the scan targets (the local
// AutostartInterface/AutostartPeer structs and the per-peer config map) live
// in package main. Encrypted peer key columns pass through as opaque blobs.
//
// Scope (Phase 2.58): the 6 inline-SQL sites in interfaces_autostart_api.go.
type InterfaceAutostartRepository interface {
	// GetInterfaceAutostartDetailsRow returns (agent_id, interface_name,
	// interface_role, obfuscation_enabled) for one interface (Pattern-D).
	GetInterfaceAutostartDetailsRow(ctx context.Context, interfaceID int) *sql.Row
	// SetPeersOverlayAutostart sets overlay_autostart on every namespaced
	// peer of an interface.
	SetPeersOverlayAutostart(ctx context.Context, autostart bool, interfaceID int) error
	// SetInterfaceAutostart sets autostart + systemd_enabled on one
	// interface.
	SetInterfaceAutostart(ctx context.Context, autostart, systemdEnabled bool, interfaceID int) error
	// ListAutostartInterfacesRows returns the agent's autostart-enabled
	// interfaces (Pattern-D).
	ListAutostartInterfacesRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListAutostartOverlayPeersRows returns the agent's autostart overlay
	// peers (id/name/interface/flag) (Pattern-D).
	ListAutostartOverlayPeersRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListAutostartOverlayPeerConfigsRows returns the full config of the
	// agent's autostart overlay_providers peers, including encrypted key
	// blobs for namespace/veth/tunnel setup (Pattern-D, blobs opaque).
	ListAutostartOverlayPeerConfigsRows(ctx context.Context, agentID string) (*sql.Rows, error)
}
