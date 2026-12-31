package repository

import (
	"context"
	"database/sql"
)

// PeerHealthRepository covers the health-status reads + writes for the
// agent-reported overlay-exit health flow in
// cmd/gateway/websocket_peer_health_handler.go. Cross-protocol:
// wireguard_peers (overlay providers), openvpn_overlay_exits.
//
// Scope (Phase 2.31): the eight inline-SQL sites in that file. The
// change-detection / broadcast / reroute-trigger logic stays in the
// handler; only the SQL boundary moves.
type PeerHealthRepository interface {
	// GetWGProviderPeerKey returns id, interface_id and the encrypted
	// local private key of a WireGuard overlay-provider peer on one
	// agent (exit key drift check).
	GetWGProviderPeerKey(ctx context.Context, agentID, peerName string) (peerID, interfaceID int, encPrivateKey string, err error)

	// GetWGPeerHealthByName returns COALESCE(health_status, 'unknown')
	// for a WireGuard overlay-provider peer matched by peer_name on an
	// agent's overlay_providers interfaces. The caller falls back to
	// GetWGPeerHealthByID on error.
	GetWGPeerHealthByName(ctx context.Context, peerName, agentID string) (string, error)

	// GetWGPeerCatalogStatus returns the provider catalog status of a
	// WireGuard overlay-provider peer on one agent ('' when never checked).
	GetWGPeerCatalogStatus(ctx context.Context, agentID, peerName string) (string, error)

	// GetWGPeerHealthByID returns COALESCE(health_status, 'unknown')
	// for a WireGuard peer by id (the by-name fallback).
	GetWGPeerHealthByID(ctx context.Context, agentID string, peerID int) (string, error)

	// GetOpenVPNExitHealthByName returns
	// COALESCE(health_status, 'unknown') for an openvpn_overlay_exits
	// row of one agent by exit_name; the name is unique per provider only.
	GetOpenVPNExitHealthByName(ctx context.Context, agentID, exitName string) (string, error)

	// UpdateWGPeerHealthByName updates health_status / is_connected /
	// latency_ms / last_health_check (+ conditional last_handshake) on
	// a WireGuard overlay-provider peer matched by peer_name. Returns
	// sql.Result so the caller can check RowsAffected and fall back to
	// UpdateWGPeerHealthByID.
	UpdateWGPeerHealthByName(ctx context.Context, agentID, peerName, healthStatus string, isConnected bool, latencyMs float64) (sql.Result, error)

	// UpdateWGPeerHealthByID is the by-id fallback for
	// UpdateWGPeerHealthByName (same SET clause, WHERE id = $).
	UpdateWGPeerHealthByID(ctx context.Context, agentID string, peerID int, healthStatus string, isConnected bool, latencyMs float64) error

	// UpdateOpenVPNExitHealth updates health_status + last_health_check
	// on an openvpn_overlay_exits row of one agent by exit_name.
	UpdateOpenVPNExitHealth(ctx context.Context, agentID, exitName, healthStatus string) error
}
