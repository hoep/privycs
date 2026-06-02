package repository

import "context"

// GlobalDNSSettingsRepository owns the writes that propagate global DNS
// settings down onto the per-agent dns_configurations rows.
type GlobalDNSSettingsRepository interface {
	// PropagatePortAndBindMode overrides coredns_port and bind_mode on every
	// per-agent dns_configurations row so global settings win. Intentionally
	// has no WHERE clause -- it touches all rows.
	PropagatePortAndBindMode(ctx context.Context, coreDNSPort int, bindMode string) error
}
