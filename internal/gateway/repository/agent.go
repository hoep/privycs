package repository

import (
	"context"
	"database/sql"
)

// AgentRepository abstracts SQL access against the agents,
// agent_configurations, and agent_metadata tables.
//
// Scope (informed by `grep -l "FROM agents" cmd/gateway/`): currently 3
// source files in cmd/gateway run SQL against these tables. Phase 2.2 of
// the gateway refactor migrates those queries behind this interface, one
// per PR.
//
// Method-set growth policy: each method added here lands together with the
// *sqlImpl method body and the cmd/gateway call-site update in the same PR.
// The three audits (scripts/audit_routes.sh, scripts/audit_ws_messages.sh,
// scripts/smoke_gateway.sh) must self-diff clean on each migration PR.
type AgentRepository interface {
	// SetSuricataInstalled records whether Suricata is installed on the
	// agent. Equivalent to the inline UPDATE that previously lived in
	// cmd/gateway/suricata_websocket_helpers.go.
	SetSuricataInstalled(ctx context.Context, agentID string, installed bool) error

	// TouchCredentialLastUsed bumps agent_credentials.last_used_at to NOW()
	// for the given agent. Both the API-key bootstrap path and the JWT
	// validation path call this on each successful authentication, so the
	// query is identical at both sites in cmd/gateway/enrollment_service.go.
	// Errors are intentionally non-fatal at the call sites (auth still
	// succeeds); returning err here just preserves the original "_, _ ="
	// behavior at one consolidated boundary.
	TouchCredentialLastUsed(ctx context.Context, agentID string) error

	// GetPublicFQDN returns agent_configurations.public_fqdn for the given
	// agent. Returns Valid=false if the row is missing or the column is
	// NULL; the caller usually falls back to local addresses.
	GetPublicFQDN(ctx context.Context, agentID string) (sql.NullString, error)

	// GetDNSIPv4Primary returns agent_configurations.dns_ipv4_primary
	// for the given agent -- the IP where the agent's CoreDNS / dnsmasq
	// listens. Used by VPN pool-DNS resolvers so clients can reach
	// internal domains served by the agent. Valid=false on missing row
	// or NULL column; callers treat that as "no agent DNS IP" and skip
	// adding it to the pushed DNS list.
	GetDNSIPv4Primary(ctx context.Context, agentID string) (sql.NullString, error)

	// ListActive returns every is_active agent joined against its
	// agent_configurations row.
	//
	// Error contract (preserved from the original site in
	// cmd/gateway/connect_enrollment_v2_api.go HandleConnectGetGateways):
	//
	//   - If the initial query fails, returns (nil, err). The caller should
	//     respond HTTP 500.
	//   - If iteration succeeds but rows.Err() reports a partial-read
	//     failure, returns (partial slice, err). The original site logs a
	//     "WOULD-500[P1-5]" warning and continues with what it has -- Phase A
	//     observation marker for the production-readiness plan.
	//
	// A nil slice means "query failed before any row was produced". An empty
	// non-nil slice means "no active agents". Callers must NOT conflate the
	// two when responding to clients.
	ListActive(ctx context.Context) ([]ActiveAgent, error)

	// CountActiveAgentConfigs returns the number of agent_configurations rows
	// whose status is 'active' -- the figure broadcast to the dashboard server
	// count. Distinct from ListActive, which keys off agents.is_active.
	CountActiveAgentConfigs(ctx context.Context) (int, error)

	// ListAgentCapabilities returns the DNS servers and capability flags of the
	// given agents by agent_id. An agent without a row is not in the map.
	ListAgentCapabilities(ctx context.Context, agentIDs []string) (map[string]AgentCapabilities, error)

	// UpdateAgentLastSeenAndVersion stamps last_seen = NOW() and writes the
	// reported agent_version on the agent's agent_configurations row -- the
	// message-router liveness/version bump.
	UpdateAgentLastSeenAndVersion(ctx context.Context, agentID, version string) error
}

// ActiveAgent captures the five columns the cmd/gateway HandleConnectGetGateways
// SELECT scans into. Fields are in scan order to keep the migration verbatim.
// Empty strings for the trailing columns mirror the COALESCE(..., ”) in the
// SQL: callers see "" rather than nil for missing data.
type ActiveAgent struct {
	AgentID     string
	DisplayName string
	FQDN        string
	IPv4        string
	CountryCode string
}

// AgentCapabilities is what the console needs to know about an agent's host.
type AgentCapabilities struct {
	DNSIPv4Primary    string
	DNSIPv4Secondary  string
	AWGCapable        bool // the AmneziaWG kernel module is available
	IsContainer       bool // shares the kernel of its host
	DNSRoutingCapable bool
	CoreDNSInstalled  bool
	CoreDNSVersion    string
}
