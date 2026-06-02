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
	// config (Pattern-D), projecting apiToken/accountId out of the
	// dns_credentials JSON.
	GetDefaultSSLConfigRow(ctx context.Context) *sql.Row
	// UpsertSSLConfigRow inserts-or-updates a domain's SSL config and returns
	// its id (Pattern-D RETURNING; 8 values variadic).
	UpsertSSLConfigRow(ctx context.Context, args ...interface{}) *sql.Row

	// GetSSLDNSConfigByDomainRow returns the trimmed (email, dns_provider,
	// dns_credentials) projection for an active domain -- the cert-issuance
	// DNS-challenge handler. Pattern-D row-handoff; dns_credentials stays raw
	// JSON. Distinct from GetSSLConfigByDomainRow's full 16-column projection.
	GetSSLDNSConfigByDomainRow(ctx context.Context, domain string) *sql.Row

	// GetCloudflareCredentialsByDomainRow returns (dns_credentials, email) for an
	// active Cloudflare-provider domain -- the web-access reverse-proxy
	// credential lookup. Pattern-D row-handoff; dns_credentials stays raw JSON.
	// Distinct from GetSSLDNSConfigByDomainRow (adds the dns_provider filter and
	// drops dns_provider from the projection).
	GetCloudflareCredentialsByDomainRow(ctx context.Context, domain string) *sql.Row
}
