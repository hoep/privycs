package repository

import (
	"context"
	"database/sql"
)

// GlobalDNSSettingsSQL is the production *sql.DB-backed
// GlobalDNSSettingsRepository.
type GlobalDNSSettingsSQL struct {
	db *sql.DB
}

// NewGlobalDNSSettingsSQL returns a GlobalDNSSettingsSQL bound to the given
// *sql.DB.
func NewGlobalDNSSettingsSQL(db *sql.DB) *GlobalDNSSettingsSQL {
	return &GlobalDNSSettingsSQL{db: db}
}

// PropagatePortAndBindMode -- HandleUpdateGlobalDNSSettings per-agent
// propagation. Only rows that differ are written: every UPDATE bumps
// config_version (trigger), and an unchanged row must not be re-synced.
func (r *GlobalDNSSettingsSQL) PropagatePortAndBindMode(ctx context.Context, coreDNSPort int, bindMode string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE dns_configurations SET coredns_port = $1, bind_mode = $2
		  WHERE coredns_port IS DISTINCT FROM $1 OR bind_mode IS DISTINCT FROM $2`,
		coreDNSPort, bindMode,
	)
	return err
}

// SiteUsingCoreDNSAuxPort returns a site whose CoreDNS Prometheus, health or
// readiness (health+1) port equals port, or "" when none does.
func (r *GlobalDNSSettingsSQL) SiteUsingCoreDNSAuxPort(ctx context.Context, port int) (string, error) {
	var agentID string
	err := r.db.QueryRowContext(ctx,
		`SELECT agent_id FROM dns_configurations
		  WHERE $1 IN (coredns_prometheus_port, coredns_health_port, coredns_health_port + 1)
		  ORDER BY agent_id LIMIT 1`, port).Scan(&agentID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return agentID, err
}

// InheritUpstreamServers moves the sites that still use the previous global
// forwarders (oldServers, a JSON array) to the new ones. Sites with their own
// upstreams keep them; an empty previous list ("automatic") is never matched,
// so a site on automatic is not switched to fixed servers.
func (r *GlobalDNSSettingsSQL) InheritUpstreamServers(ctx context.Context, oldServers, newServers []byte) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE dns_configurations SET upstream_servers = $2::jsonb, sync_status = 'pending'
		  WHERE upstream_servers = $1::jsonb
		    AND $1::jsonb <> '[]'::jsonb
		    AND $1::jsonb IS DISTINCT FROM $2::jsonb`,
		string(oldServers), string(newServers),
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// GetSettingsRow -- GetGlobalDNSSettings. SQL preserved verbatim.
func (r *GlobalDNSSettingsSQL) GetSettingsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, domain_suffix, domain_suffixes, internal_dns_records, coredns_port,
		       bind_mode, upstream_forward_enabled, upstream_forward_servers,
		       created_at, updated_at
		FROM global_dns_settings
		WHERE id = 1`)
}

// UpsertSettings -- SaveGlobalDNSSettings. SQL preserved verbatim (7 values
// variadic, ON CONFLICT (id) upsert of the singleton).
func (r *GlobalDNSSettingsSQL) UpsertSettings(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO global_dns_settings (id, domain_suffix, domain_suffixes, internal_dns_records,
		                                  coredns_port, bind_mode, upstream_forward_enabled,
		                                  upstream_forward_servers)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			domain_suffix = EXCLUDED.domain_suffix,
			domain_suffixes = EXCLUDED.domain_suffixes,
			internal_dns_records = EXCLUDED.internal_dns_records,
			coredns_port = EXCLUDED.coredns_port,
			bind_mode = EXCLUDED.bind_mode,
			upstream_forward_enabled = EXCLUDED.upstream_forward_enabled,
			upstream_forward_servers = EXCLUDED.upstream_forward_servers`, args...)
	return err
}

// GetDomainSuffixesRow -- mobile-profile DNS-suffix primary lookup. SQL
// preserved verbatim.
func (r *GlobalDNSSettingsSQL) GetDomainSuffixesRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT domain_suffixes FROM global_dns_settings WHERE id = 1
	`)
}

// GetDomainSuffixRow -- mobile-profile DNS-suffix fallback lookup. SQL preserved
// verbatim.
func (r *GlobalDNSSettingsSQL) GetDomainSuffixRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
			SELECT domain_suffix FROM global_dns_settings WHERE id = 1
		`)
}
