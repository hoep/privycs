package repository

import (
	"context"
	"database/sql"
)

// GlobalDNSSettingsRepository owns the global_dns_settings singleton (id = 1)
// plus the write that propagates those settings down onto the per-agent
// dns_configurations rows.
type GlobalDNSSettingsRepository interface {
	// PropagatePortAndBindMode overrides coredns_port and bind_mode on every
	// per-agent dns_configurations row so global settings win. Rows that
	// already hold both values are left alone (no version bump, no re-sync).
	PropagatePortAndBindMode(ctx context.Context, coreDNSPort int, bindMode string) error

	// SiteUsingCoreDNSAuxPort returns a site whose Prometheus, health or
	// readiness port equals port ("" when none).
	SiteUsingCoreDNSAuxPort(ctx context.Context, port int) (string, error)

	// InheritUpstreamServers sets newServers on every site whose upstreams
	// still equal the previous global forwarders; returns the rows changed.
	InheritUpstreamServers(ctx context.Context, oldServers, newServers []byte) (int64, error)

	// GetSettingsRow returns the 10-col global_dns_settings singleton (id = 1).
	// Pattern-D row-handoff (the caller scans JSONB columns into []byte and
	// unmarshals them).
	GetSettingsRow(ctx context.Context) *sql.Row

	// UpsertSettings inserts-or-updates the id=1 global_dns_settings row. The 7
	// values (domain_suffix, domain_suffixes, internal_dns_records,
	// coredns_port, bind_mode, upstream_forward_enabled,
	// upstream_forward_servers) are passed variadically.
	UpsertSettings(ctx context.Context, args ...interface{}) error

	// GetDomainSuffixesRow returns just the domain_suffixes column of the id=1
	// row -- the mobile-profile DNS-suffix resolver's primary lookup. Pattern-D
	// row-handoff. Distinct from GetSettingsRow's full 10-col projection.
	GetDomainSuffixesRow(ctx context.Context) *sql.Row
	// GetDomainSuffixRow returns just the legacy single domain_suffix column of
	// the id=1 row -- the resolver's fallback. Pattern-D row-handoff.
	GetDomainSuffixRow(ctx context.Context) *sql.Row
}
