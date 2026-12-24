package repository

import (
	"context"
	"database/sql"
)

// NginxAccessControlRepository backs the nginx reverse-proxy access-control
// generation (cmd/gateway/nginx_access_control.go): it resolves which VPN
// client IPs may reach a service per the Access Control Matrix. The queries are
// large but static; the scan targets live in package main, so every method is a
// Pattern-D row/rows handoff.
type NginxAccessControlRepository interface {
	// CountACMRulesForNetworkRow returns the count of active access_control_matrix
	// rules that apply to a network (directly or via its network groups).
	// Pattern-D row-handoff.
	CountACMRulesForNetworkRow(ctx context.Context, networkID string) *sql.Row
	// ResolveServiceAccessIPsRows returns the DISTINCT VPN client IPs (v4+v6,
	// across WireGuard/IPSec/OpenVPN/vpn_peers) of every user effectively
	// permitted on a network -- the full ACM allow/deny resolution CTE.
	// Pattern-D row-handoff.
	ResolveServiceAccessIPsRows(ctx context.Context, networkID string) (*sql.Rows, error)
	// ListActiveServicesWithDNSRows returns (id, network_id::text, open_without_rules) for every
	// active service that has a DNS name -- the per-service resolution driver.
	// Pattern-D row-handoff.
	ListActiveServicesWithDNSRows(ctx context.Context) (*sql.Rows, error)
}
