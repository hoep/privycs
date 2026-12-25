package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/lib/pq"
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

// SetSuricataInstalled records whether Suricata is installed on the agent.
//
// The migrated statement was "UPDATE agents SET suricata_installed = ...".
// There is no agents table (agent_configurations is the agent table) and no
// suricata_installed column anywhere in the schema, so the UPDATE failed with
// ERROR: relation "agents" does not exist on every call and the install state
// was silently lost. The fact already has a home: suricata_status, the
// append-only status-snapshot table (agent_id, installed, timestamp) that
// SuricataRepository.RecordStatus and GetLatestStatus (ORDER BY timestamp
// DESC LIMIT 1) already use. This writes a snapshot row there, which is how
// every other reader of the install flag expects to find it.
//
// version, interface, home_net and mode are nullable WITHOUT a default, and
// GetLatestStatus scans them into plain Go strings -- a bare three-column
// INSERT would become the newest snapshot with NULLs in those columns and
// break that read ("converting NULL to string is unsupported"). They are
// therefore carried forward from the agent's previous snapshot, falling back
// to the empty string when this is the first one. Every other column has a
// non-NULL schema default and is left to it; the agent's periodic status
// reporter overwrites the row set with a full snapshot on its next tick.
func (r *AgentSQL) SetSuricataInstalled(ctx context.Context, agentID string, installed bool) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO suricata_status (agent_id, installed, version, interface, home_net, mode, timestamp)
		SELECT $1, $2,
		       COALESCE(prev.version, ''),
		       COALESCE(prev.interface, ''),
		       COALESCE(prev.home_net, ''),
		       COALESCE(prev.mode, ''),
		       $3
		FROM (VALUES (1)) AS anchor(n)
		LEFT JOIN LATERAL (
			SELECT version, interface, home_net, mode
			FROM suricata_status
			WHERE agent_id = $1
			ORDER BY timestamp DESC
			LIMIT 1
		) prev ON TRUE
	`, agentID, installed, time.Now())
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
// HandleConnectGetGateways.
//
// The migrated SQL self-joined a non-existent agents table onto
// agent_configurations and failed with ERROR: relation "agents" does not
// exist on every call, so Connect enrollment v2 could never list a gateway.
// agent_configurations IS the agent table, which collapses the join. Column
// mapping against the live schema: display_name -> agent_hostname,
// is_active -> status = 'active'.
//
// agent_configurations carries no country column at all (its location column
// holds a datacenter code such as "DC1-A", not an ISO country code), so
// CountryCode is returned empty rather than guessed from an unrelated column
// -- exactly what the original COALESCE over ac.country_code would have
// produced for a NULL. Populating it needs a schema decision by the owner.
//
// See AgentRepository.ListActive's interface doc for the two-tier error
// contract (query failure vs rows.Err partial read).
func (r *AgentSQL) ListActive(ctx context.Context) ([]ActiveAgent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT agent_id, COALESCE(agent_hostname, agent_id),
		       COALESCE(public_fqdn, ''), COALESCE(public_ipv4, ''),
		       ''::text AS country_code
		FROM agent_configurations
		WHERE status = 'active'
		ORDER BY COALESCE(agent_hostname, agent_id)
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

// ListAgentCapabilities returns the DNS servers and capability flags of the given
// agents by agent_id. One query for all: the agent list asks for every agent.
func (r *AgentSQL) ListAgentCapabilities(ctx context.Context, agentIDs []string) (map[string]AgentCapabilities, error) {
	rows, err := r.db.QueryContext(ctx, `
			SELECT agent_id, COALESCE(dns_ipv4_primary, ''), COALESCE(dns_ipv4_secondary, ''),
			       COALESCE(awg_capable, FALSE), COALESCE(is_container, FALSE),
			       COALESCE(dns_routing_capable, FALSE), COALESCE(coredns_installed, FALSE),
			       COALESCE(coredns_version, '')
			FROM agent_configurations
			WHERE agent_id = ANY($1)`,
		pq.Array(agentIDs),
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	capabilities := make(map[string]AgentCapabilities, len(agentIDs))
	for rows.Next() {
		var agentID string
		var c AgentCapabilities
		if err := rows.Scan(&agentID, &c.DNSIPv4Primary, &c.DNSIPv4Secondary, &c.AWGCapable, &c.IsContainer,
			&c.DNSRoutingCapable, &c.CoreDNSInstalled, &c.CoreDNSVersion); err != nil {
			return nil, err
		}
		capabilities[agentID] = c
	}
	return capabilities, rows.Err()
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
