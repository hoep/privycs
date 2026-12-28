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

// storedDNSCredentialsExpr resolves the credentials a row holds, preferring the
// encrypted column and falling back to the legacy plaintext JSON for rows the
// backfill has not reached yet.
//
// Every projection of the credentials goes through this. SQL must never read
// INTO the value again: once encrypted it is opaque base64, so a
// `->>'apiToken'` yields NULL and a `length(...)` filter silently matches
// everything. Decoding belongs in cmd/gateway/dns_credentials.go.
const storedDNSCredentialsExpr = `COALESCE(dns_credentials_encrypted, dns_credentials::text, '')` // #nosec G101 -- SQL expression with column names, not a credential

// GetSSLConfigByDomainRow -- GetConfiguration. Projects the resolved
// credentials (see storedDNSCredentialsExpr) in place of the raw JSON column.
func (r *SSLConfigSQL) GetSSLConfigByDomainRow(ctx context.Context, domain string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, domain, email, certificate_type, dns_provider, `+storedDNSCredentialsExpr+`,
		       auto_renewal, wildcard, key_size, renewal_frequency, renewal_threshold,
		       auto_deployment, deployment_targets, hot_reload, webhook_url, notification_level
		FROM ssl_configurations
		WHERE domain = $1 AND is_active = true
	`, domain)
}

// GetDefaultSSLConfigRow -- GetDefaultConfiguration.
//
// This used to project apiToken and accountId out of the JSON in SQL. It cannot:
// the value is now ciphertext. It returns the stored credentials instead, and
// the caller decodes them.
func (r *SSLConfigSQL) GetDefaultSSLConfigRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT domain, email, dns_provider, `+storedDNSCredentialsExpr+`,
		       auto_renewal, wildcard, certificate_type, key_size
		FROM ssl_configurations
		WHERE is_active = true
		ORDER BY updated_at DESC
		LIMIT 1
	`)
}

// UpsertSSLConfigRow -- SaveConfiguration (RETURNING id; 8 values variadic).
//
// $5 is now the CIPHERTEXT for dns_credentials_encrypted, not the JSON. The
// legacy plaintext column is explicitly set to NULL on both branches: leaving
// the old value behind would keep the credential readable in a database dump
// and defeat the whole change.
func (r *SSLConfigSQL) UpsertSSLConfigRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ssl_configurations (
			domain, email, certificate_type, dns_provider, dns_credentials_encrypted,
			auto_renewal, wildcard, key_size, dns_credentials
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULL)
		ON CONFLICT (domain) DO UPDATE SET
			email = EXCLUDED.email,
			certificate_type = EXCLUDED.certificate_type,
			dns_provider = EXCLUDED.dns_provider,
			dns_credentials_encrypted = EXCLUDED.dns_credentials_encrypted,
			dns_credentials = NULL,
			auto_renewal = EXCLUDED.auto_renewal,
			wildcard = EXCLUDED.wildcard,
			key_size = EXCLUDED.key_size,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	`, args...)
}

// GetSSLDNSConfigByDomainRow migrated from
// cmd/gateway/ssl_certificate_handlers.go's DNS-challenge config load.
// Third column is the resolved credentials; the caller decodes them.
func (r *SSLConfigSQL) GetSSLDNSConfigByDomainRow(ctx context.Context, domain string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT email, dns_provider, `+storedDNSCredentialsExpr+`
		FROM ssl_configurations
		WHERE domain = $1 AND is_active = true
	`, domain)
}

// GetSSLIssueConfigByDomainRow returns everything the issuance of a
// certificate depends on. A Web Access domain of the same name is served from
// the same lineage and needs the wildcard, whatever the switch says.
func (r *SSLConfigSQL) GetSSLIssueConfigByDomainRow(ctx context.Context, domain string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT email, dns_provider, `+storedDNSCredentialsExpr+`,
		       COALESCE(wildcard, false) OR EXISTS (
		           SELECT 1 FROM web_access_domains w
		           WHERE lower(w.base_domain) = lower(regexp_replace($1::text, '^\*\.', ''))),
		       COALESCE(key_size, 0), COALESCE(auto_renewal, true)
		FROM ssl_configurations
		WHERE domain = $1 AND is_active = true
	`, domain)
}

// SetSSLAutoRenewal stores the auto-renewal switch; false means that the
// domain has no active configuration.
func (r *SSLConfigSQL) SetSSLAutoRenewal(ctx context.Context, domain string, enabled bool) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ssl_configurations SET auto_renewal = $2, updated_at = NOW()
		WHERE domain = $1 AND is_active = true
	`, domain, enabled)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// GetSSLAutoRenewalRow returns the stored auto-renewal switch.
func (r *SSLConfigSQL) GetSSLAutoRenewalRow(ctx context.Context, domain string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(auto_renewal, true) FROM ssl_configurations
		WHERE domain = $1 AND is_active = true
	`, domain)
}

// GetCloudflareCredentialsByDomainRow -- web_access_nginx getCloudflareCredentials
// lookup. First column is the resolved credentials; the caller decodes them.
func (r *SSLConfigSQL) GetCloudflareCredentialsByDomainRow(ctx context.Context, domain string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
			SELECT `+storedDNSCredentialsExpr+`, email FROM ssl_configurations
			WHERE domain = $1 AND is_active = true AND dns_provider = 'cloudflare'
		`, domain)
}
