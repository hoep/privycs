package repository

import (
	"context"
	"database/sql"
)

// ConnectEnrollmentRepository abstracts SQL access for the token-based device
// enrollment API (cmd/gateway/connect_enrollment_api.go): the enrollment
// interface lookup, the peer insert + enrollment-context update, the
// peer->agent resolution, and the agent endpoint/DNS reads for client config.
//
// Encrypted private/preshared keys are sealed in the handler
// (encryptWithAgentKey) before reaching the repo, which stores them as opaque
// blobs.
//
// Scope (Phase 2.72): the 6 inline-SQL sites in connect_enrollment_api.go.
type ConnectEnrollmentRepository interface {
	// GetInterfaceForEnrollmentRow returns (agent_id, interface_name,
	// address, listen_port, public_key) for the enrollment target interface
	// (Pattern-D).
	GetInterfaceForEnrollmentRow(ctx context.Context, interfaceID int) *sql.Row
	// InsertEnrollmentPeerRow inserts the enrolled peer and returns its id
	// (Pattern-D RETURNING; 9 values variadic, encrypted key blobs opaque).
	InsertEnrollmentPeerRow(ctx context.Context, args ...interface{}) *sql.Row
	// SetPeerEnrollmentContext records connected_ip/last_seen_ip and
	// server_networks from the enrollment request (COALESCE/NULLIF guards).
	SetPeerEnrollmentContext(ctx context.Context, args ...interface{}) error
	// GetAgentIDByPeerRow resolves a peer's owning agent via its interface
	// (Pattern-D).
	GetAgentIDByPeerRow(ctx context.Context, peerID int) *sql.Row
	// GetAgentPublicEndpointRow returns (public_fqdn, public_ipv4) for client
	// config endpoint resolution (Pattern-D).
	GetAgentPublicEndpointRow(ctx context.Context, agentID string) *sql.Row
	// GetAgentDNSRow returns (dns_ipv4_primary, dns_ipv4_secondary) for
	// client config DNS resolution (Pattern-D).
	GetAgentDNSRow(ctx context.Context, agentID string) *sql.Row
	// SetPeerRouterMode marks an enrolled peer as a route-only router: it stores
	// the advertised downstream subnets in peer_networks and sets user_id so the
	// agent's PRIVYCS-ACCESS ACL treats it as an infrastructure peer (single
	// unconditional ACCEPT, no per-client default-deny). Empty peerNetworks/userID
	// leave the respective column unchanged.
	SetPeerRouterMode(ctx context.Context, peerID int, peerNetworks, userID string) error
}
