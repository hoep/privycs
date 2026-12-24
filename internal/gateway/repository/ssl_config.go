package repository

import (
	"context"
	"database/sql"
)

// SSLConfigRepository abstracts SQL access for the SSL configuration API
// (cmd/gateway/ssl_config.go): the ssl_configurations by-domain and
// most-recent reads, and the by-domain upsert.
//
// Scope (Phase 2.95): the 3 inline-SQL sites in ssl_config.go.
type SSLConfigRepository interface {
	// GetSSLConfigByDomainRow returns the full active SSL config for a domain
	// (Pattern-D).
	GetSSLConfigByDomainRow(ctx context.Context, domain string) *sql.Row
	// GetDefaultSSLConfigRow returns the most recently updated active SSL
	// config (Pattern-D). It used to project apiToken/accountId out of the
	// dns_credentials JSON in SQL; it returns the stored credentials instead,
	// because they are ciphertext now and SQL cannot read into them.
	GetDefaultSSLConfigRow(ctx context.Context) *sql.Row
	// UpsertSSLConfigRow inserts-or-updates a domain's SSL config and returns
	// its id (Pattern-D RETURNING; 8 values variadic). The 5th value is the
	// CIPHERTEXT for dns_credentials_encrypted; the statement clears the legacy
	// plaintext column.
	UpsertSSLConfigRow(ctx context.Context, args ...interface{}) *sql.Row

	// GetSSLDNSConfigByDomainRow returns the trimmed (email, dns_provider,
	// credentials) projection for an active domain -- the cert-issuance
	// DNS-challenge handler. Distinct from GetSSLConfigByDomainRow's full
	// 16-column projection.
	GetSSLDNSConfigByDomainRow(ctx context.Context, domain string) *sql.Row

	// GetSSLIssueConfigByDomainRow adds wildcard, key size and auto-renewal to
	// that projection, for the issuance of the certificate.
	GetSSLIssueConfigByDomainRow(ctx context.Context, domain string) *sql.Row
	// SetSSLAutoRenewal and GetSSLAutoRenewalRow store and read the switch.
	SetSSLAutoRenewal(ctx context.Context, domain string, enabled bool) (bool, error)
	GetSSLAutoRenewalRow(ctx context.Context, domain string) *sql.Row

	// GetCloudflareCredentialsByDomainRow returns (credentials, email) for an
	// active Cloudflare-provider domain -- the web-access reverse-proxy
	// credential lookup. Distinct from GetSSLDNSConfigByDomainRow (adds the
	// dns_provider filter and drops dns_provider from the projection).
	GetCloudflareCredentialsByDomainRow(ctx context.Context, domain string) *sql.Row
}

// The credentials column in every projection above is
// COALESCE(dns_credentials_encrypted, dns_credentials::text, '') -- a single
// string that is either an AES-GCM envelope or, for a row the backfill has not
// reached, the legacy plaintext JSON. Callers MUST resolve it through
// cmd/gateway's decodeDNSCredentials, which accepts both, and MUST NOT parse it
// as JSON directly.
