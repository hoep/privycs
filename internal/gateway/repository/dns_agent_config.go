package repository

import (
	"context"
	"database/sql"
)

// DNSAgentConfigRepository abstracts the agent_configurations DNS-mode and
// wireguard-address SQL used by the DNS config API
// (cmd/gateway/dns_api.go). This is distinct from the cmd/gateway-local
// DNSRepository, which owns the dns_configs table; these sites read/write the
// dns_server_mode + DNS-server columns on agent_configurations and look up the
// agent's own address for privycs-mode self-DNS.
//
// Scope (Phase 2.77): the 5 inline-SQL sites in dns_api.go.
type DNSAgentConfigRepository interface {
	// GetAgentDNSModeAndServersRow returns (dns_server_mode,
	// dns_ipv4_primary, dns_ipv4_secondary) for an agent (Pattern-D).
	GetAgentDNSModeAndServersRow(ctx context.Context, agentID string) *sql.Row
	// GetAgentPublicIPRow returns agent_public_ip for privycs-mode self-DNS
	// (Pattern-D).
	GetAgentPublicIPRow(ctx context.Context, agentID string) *sql.Row
	// GetActiveInterfaceAddressRow returns the address of the agent's first
	// active wireguard interface, a self-DNS fallback (Pattern-D).
	GetActiveInterfaceAddressRow(ctx context.Context, agentID string) *sql.Row
	// SetAgentDNSMode writes dns_server_mode + DNS-server columns (4 values
	// variadic).
	SetAgentDNSMode(ctx context.Context, args ...interface{}) error
	// GetAgentDNSModeRow returns just dns_server_mode (COALESCE 'custom') for
	// the sync gate (Pattern-D).
	GetAgentDNSModeRow(ctx context.Context, agentID string) *sql.Row

	// GetDNSEnforcementRow returns the five COALESCEd DNS-enforcement columns
	// (mode + v4/v6 primary/secondary) for an agent. Pattern-D row-handoff;
	// the caller treats sql.ErrNoRows as "new agent, defaults".
	GetDNSEnforcementRow(ctx context.Context, agentID string) *sql.Row

	// UpdateDNSEnforcement writes the DNS-enforcement columns (NULLIF empties)
	// and returns sql.Result. Six values variadic: mode + four DNS servers +
	// agent_id.
	UpdateDNSEnforcement(ctx context.Context, args ...interface{}) (sql.Result, error)
}
