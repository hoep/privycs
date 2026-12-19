package repository

import (
	"context"
	"database/sql"
)

// WebsocketAuthRepository abstracts SQL access for the agent websocket auth /
// config-push handler (cmd/gateway/websocket_auth_handler.go): the agent
// capability upsert at auth time, the system-config + DNS reads, and the
// overlay provider-peer / OpenVPN-exit enumerations pushed to the agent.
//
// Encrypted peer key columns are decrypted in the handler before being sent
// to the agent; the repository hands them back as opaque blobs.
//
// Scope (Phase 2.76): the 5 inline-SQL sites in websocket_auth_handler.go.
type WebsocketAuthRepository interface {
	// UpsertAgentCapabilities writes awg_capable/is_container/local_subnets
	// on agent_configurations at auth time (4 values variadic).
	UpsertAgentCapabilities(ctx context.Context, args ...interface{}) error
	// UpsertAgentDNSCapabilities writes dns_routing_capable/coredns_installed
	// on agent_configurations at auth time (DNS-stack capability reporting).
	UpsertAgentDNSCapabilities(ctx context.Context, agentID string, dnsRoutingCapable, coreDNSInstalled bool) error
	// SetAgentCoreDNSVersion stores the reported CoreDNS version ("" = none).
	SetAgentCoreDNSVersion(ctx context.Context, agentID, version string) error
	// GetAgentSystemConfigRow returns the agent's interval + overlay + DNS
	// config (all COALESCE-defaulted) for the system_config push (Pattern-D).
	GetAgentSystemConfigRow(ctx context.Context, agentID string) *sql.Row
	// GetAgentDNSServersRow returns (dns_ipv4_primary, dns_ipv4_secondary)
	// used to derive DNS networks (Pattern-D).
	GetAgentDNSServersRow(ctx context.Context, agentID string) *sql.Row
	// ListAgentOverlayProviderPeersRows returns the full overlay_providers
	// peer config (incl. opaque encrypted key blobs) for an agent (Pattern-D).
	ListAgentOverlayProviderPeersRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListAgentOpenVPNOverlayExitsRows returns the agent's autostart/active
	// OpenVPN overlay exits via provider (Pattern-D).
	ListAgentOpenVPNOverlayExitsRows(ctx context.Context, agentID string) (*sql.Rows, error)
}
