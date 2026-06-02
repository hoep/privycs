package repository

import (
	"context"
	"database/sql"
)

// ServiceDiscoveryRepository reads the agent configuration fallback used when
// detecting the gateway IP for service DNS.
type ServiceDiscoveryRepository interface {
	// GetSystemAgentDNSIPv4Row returns the first non-empty dns_ipv4_primary
	// across agent configurations (ordered by agent_id) -- the fallback
	// gateway IP. Pattern-D row-handoff.
	GetSystemAgentDNSIPv4Row(ctx context.Context) *sql.Row

	// GetSystemAgentPublicFQDNRow returns the first non-empty public_fqdn
	// across agent configurations (ordered by agent_id) -- used to derive the
	// app login host. Pattern-D row-handoff.
	GetSystemAgentPublicFQDNRow(ctx context.Context) *sql.Row
}
