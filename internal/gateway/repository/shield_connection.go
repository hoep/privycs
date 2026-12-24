package repository

import (
	"context"
	"database/sql"
)

// ShieldConnectionRepository abstracts SQL access for the overlay-shield
// metrics handler (cmd/gateway/websocket_shield_handler.go): the
// overlay_shield_connections upsert, the shield peer/interface
// auto-provisioning into wireguard_peers/wireguard_interfaces, and the
// peer_routing_rules policy lookup.
//
// Scope (Phase 2.44): the 8 inline-SQL sites in
// websocket_shield_handler.go. GeoIP lookup, type extraction and
// broadcast stay in the handler; only the SQL boundary moves here.
type ShieldConnectionRepository interface {
	// GetPeerEndpointByNameOrKeyRow returns the endpoint for an exit peer
	// matched by peer_name OR public_key (Pattern-D row-handoff).
	GetPeerEndpointByNameOrKeyRow(ctx context.Context, nameOrKey string) *sql.Row
	// GetPeerIDByNameRow returns (id, interface_id) for an exit peer by
	// peer_name (Pattern-D).
	GetPeerIDByNameRow(ctx context.Context, peerName string) *sql.Row
	// GetPeerIDByPublicKeyRow returns (id, interface_id) for a peer by
	// public_key, preferring the reporting site and interface (Pattern-D).
	GetPeerIDByPublicKeyRow(ctx context.Context, publicKey, agentID, interfaceName string) *sql.Row
	// GetShieldClientSiteRow returns (interface_id, agent_id) of a WireGuard
	// client on a shield interface (Pattern-D).
	GetShieldClientSiteRow(ctx context.Context, peerID int) *sql.Row
	// InsertShieldPeerRow creates an overlay_client peer and returns its
	// id (Pattern-D RETURNING row). allowedIPs is the peer's server-side
	// AllowedIPs as the agent reported it from `wg show` -- its tunnel host
	// address(es), e.g. "10.100.113.4/32,fd43:43:45::4/128". The column is
	// NOT NULL with no default; an empty string is rejected by the statement
	// rather than persisted (see the impl).
	InsertShieldPeerRow(ctx context.Context, interfaceID int, peerName, publicKey, allowedIPs string) *sql.Row
	// GetShieldInterfaceIDRow returns the first wgShield* interface id for
	// an agent (Pattern-D).
	GetShieldInterfaceIDRow(ctx context.Context, agentID string) *sql.Row
	// InsertShieldInterfaceRow auto-provisions a default wgShield1
	// interface and returns its id (Pattern-D RETURNING row).
	InsertShieldInterfaceRow(ctx context.Context, agentID string) *sql.Row
	// GetRoutingPolicyForPeer returns the peer's routing_policy ('' if no
	// rule).
	GetRoutingPolicyForPeer(ctx context.Context, peerID int) (string, error)
	// UpsertShieldConnection runs the 29-param overlay_shield_connections
	// upsert (ON CONFLICT unique_active_connection). Values are passed as
	// a variadic args slice (the locals are package-main).
	UpsertShieldConnection(ctx context.Context, args ...interface{}) error

	// ListActiveShieldStatsRows returns (latency_ms, client_country_code) for
	// active shield connections seen in the last 5 minutes -- the shield-stats
	// dashboard read. Pattern-D row-handoff.
	ListActiveShieldStatsRows(ctx context.Context) (*sql.Rows, error)
}
