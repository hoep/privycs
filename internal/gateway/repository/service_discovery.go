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
}
