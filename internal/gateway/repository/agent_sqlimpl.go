package repository

import (
	"context"
	"database/sql"
	"time"
)

// AgentSQL is the production *sql.DB-backed implementation of
// AgentRepository. Construct via NewAgentSQL; all methods accept a context
// and respect ctx.Done() through database/sql's standard cancellation.
type AgentSQL struct {
	db *sql.DB
}

// NewAgentSQL returns an AgentSQL bound to the given *sql.DB. The pointer
// is stored, not copied; the caller retains ownership of the connection
// pool's lifecycle.
func NewAgentSQL(db *sql.DB) *AgentSQL {
	return &AgentSQL{db: db}
}

// SetSuricataInstalled is the migrated body from
// cmd/gateway/suricata_websocket_helpers.go's updateAgentSuricataInstalled.
// The SQL string, parameter order, and timestamp source are preserved
// verbatim from the original site (see docs/gateway_refactor_plan.md
// "Pure-move PRs only").
func (r *AgentSQL) SetSuricataInstalled(ctx context.Context, agentID string, installed bool) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agents SET suricata_installed = $1, updated_at = $2
		WHERE agent_id = $3
	`, installed, time.Now(), agentID)
	return err
}

// TouchCredentialLastUsed migrated from cmd/gateway/enrollment_service.go
// (called from both API-key bootstrap and JWT validation paths). SQL
// preserved verbatim. NOW() is server-side -- not time.Now() -- to keep
// last_used_at consistent with the original query.
func (r *AgentSQL) TouchCredentialLastUsed(ctx context.Context, agentID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE agent_credentials SET last_used_at = NOW() WHERE agent_id = $1`,
		agentID,
	)
	return err
}

// GetPublicFQDN migrated from cmd/gateway/ipsec_mobile_profiles_api.go.
// SQL preserved verbatim.
func (r *AgentSQL) GetPublicFQDN(ctx context.Context, agentID string) (sql.NullString, error) {
	var fqdn sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT public_fqdn FROM agent_configurations WHERE agent_id = $1`,
		agentID,
	).Scan(&fqdn)
	return fqdn, err
}

// GetDNSIPv4Primary migrated from
// cmd/gateway/ipsec_interfaces_api.go's resolveIPSecPoolDNS. SQL
// preserved verbatim.
func (r *AgentSQL) GetDNSIPv4Primary(ctx context.Context, agentID string) (sql.NullString, error) {
	var dns sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT dns_ipv4_primary FROM agent_configurations WHERE agent_id = $1`,
		agentID,
	).Scan(&dns)
	return dns, err
}

// ListActive is the migrated body from cmd/gateway/connect_enrollment_v2_api.go's
// HandleConnectGetGateways. The SELECT, COALESCE pattern, JOIN, and ORDER BY
// are preserved verbatim per the pure-move rule.
//
// See AgentRepository.ListActive's interface doc for the two-tier error
// contract (query failure vs rows.Err partial read).
func (r *AgentSQL) ListActive(ctx context.Context) ([]ActiveAgent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.agent_id, COALESCE(a.display_name, a.agent_id),
		       COALESCE(ac.public_fqdn, ''), COALESCE(ac.public_ipv4, ''),
		       COALESCE(ac.country_code, '')
		FROM agents a
		LEFT JOIN agent_configurations ac ON ac.agent_id = a.agent_id
		WHERE a.is_active = true
		ORDER BY a.display_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ActiveAgent
	for rows.Next() {
		var a ActiveAgent
		if err := rows.Scan(&a.AgentID, &a.DisplayName, &a.FQDN, &a.IPv4, &a.CountryCode); err != nil {
			// The original site silently `continue`s on scan failure --
			// preserved here so behavior is identical post-migration.
			continue
		}
		out = append(out, a)
	}
	// The original site logs a WOULD-500 warning if rows.Err() is non-nil
	// after partial iteration. We surface that as the second return value;
	// the caller is responsible for the log message (it includes a count
	// that only the caller knows the meaning of).
	return out, rows.Err()
}

// CountActiveAgentConfigs -- server_count_broadcast active-agent figure. SQL
// preserved verbatim.
func (r *AgentSQL) CountActiveAgentConfigs(ctx context.Context) (int, error) {
	var totalCount int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_configurations WHERE status = 'active'`).Scan(&totalCount)
	return totalCount, err
}

// GetAgentDNSAndCapabilityRow -- agent-manager DNS+capability summary load.
// Returns the DNS servers plus the capability flags surfaced on each agent in
// the /api/v1/agents list response (awg_capable, is_container, and the DNS-stack
// flags dns_routing_capable + coredns_installed used to filter copy targets).
func (r *AgentSQL) GetAgentDNSAndCapabilityRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
			SELECT dns_ipv4_primary, dns_ipv4_secondary, dns_ipv6_primary, dns_ipv6_secondary,
			       awg_capable, is_container, dns_routing_capable, coredns_installed
			FROM agent_configurations
			WHERE agent_id = $1`,
		agentID,
	)
}

// UpdateAgentLastSeenAndVersion -- message-router liveness/version bump. SQL
// preserved verbatim.
func (r *AgentSQL) UpdateAgentLastSeenAndVersion(ctx context.Context, agentID, version string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE agent_configurations
					 SET last_seen = NOW(), agent_version = $2
					 WHERE agent_id = $1`,
		agentID, version,
	)
	return err
}
