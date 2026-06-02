package repository

import (
	"context"
	"database/sql"
)

// SSLConfigSQL is the production *sql.DB-backed SSLConfigRepository.
type SSLConfigSQL struct {
	db *sql.DB
}

// NewSSLConfigSQL returns an SSLConfigSQL bound to the given *sql.DB.
func NewSSLConfigSQL(db *sql.DB) *SSLConfigSQL {
	return &SSLConfigSQL{db: db}
}

// GetSSLConfigByDomainRow -- GetConfiguration. SQL preserved verbatim.
func (r *SSLConfigSQL) GetSSLConfigByDomainRow(ctx context.Context, domain string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, domain, email, certificate_type, dns_provider, dns_credentials,
		       auto_renewal, wildcard, key_size, renewal_frequency, renewal_threshold,
		       auto_deployment, deployment_targets, hot_reload, webhook_url, notification_level
		FROM ssl_configurations
		WHERE domain = $1 AND is_active = true
	`, domain)
}

// GetDefaultSSLConfigRow -- GetDefaultConfiguration. SQL preserved verbatim.
func (r *SSLConfigSQL) GetDefaultSSLConfigRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT domain, email, dns_provider,
		       COALESCE(dns_credentials->>'apiToken', '') as api_token,
		       COALESCE(dns_credentials->>'accountId', '') as account_id,
		       auto_renewal, wildcard, certificate_type, key_size
		FROM ssl_configurations
		WHERE is_active = true
		ORDER BY updated_at DESC
		LIMIT 1
	`)
}

// UpsertSSLConfigRow -- SaveConfiguration. SQL preserved verbatim (RETURNING
// id; 8 values variadic).
func (r *SSLConfigSQL) UpsertSSLConfigRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ssl_configurations (
			domain, email, certificate_type, dns_provider, dns_credentials,
			auto_renewal, wildcard, key_size
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (domain) DO UPDATE SET
			email = EXCLUDED.email,
			certificate_type = EXCLUDED.certificate_type,
			dns_provider = EXCLUDED.dns_provider,
			dns_credentials = EXCLUDED.dns_credentials,
			auto_renewal = EXCLUDED.auto_renewal,
			wildcard = EXCLUDED.wildcard,
			key_size = EXCLUDED.key_size,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	`, args...)
}

// GetSSLDNSConfigByDomainRow migrated from
// cmd/gateway/ssl_certificate_handlers.go's DNS-challenge config load. SQL
// preserved verbatim (3-column projection).
func (r *SSLConfigSQL) GetSSLDNSConfigByDomainRow(ctx context.Context, domain string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT email, dns_provider, dns_credentials
		FROM ssl_configurations
		WHERE domain = $1 AND is_active = true
	`, domain)
}

// GetCloudflareCredentialsByDomainRow -- web_access_nginx getCloudflareCredentials
// lookup. SQL preserved verbatim.
func (r *SSLConfigSQL) GetCloudflareCredentialsByDomainRow(ctx context.Context, domain string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
			SELECT dns_credentials, email FROM ssl_configurations
			WHERE domain = $1 AND is_active = true AND dns_provider = 'cloudflare'
		`, domain)
}
