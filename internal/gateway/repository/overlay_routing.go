package repository

import (
	"context"
	"database/sql"
)

// OverlayRoutingRepository covers SQL against the overlay-routing-
// specific tables: overlay_bypass_networks, overlay_exit_regions,
// overlay_provider_interface_exits.
//
// Scope (Phase 2.5): seeded with one delete method for the single-
// line site in cmd/gateway/overlay_client_routing.go's
// DeleteBypassNetwork. The repository grows per commit as the 42-site
// sweep through that file progresses.
//
// Cross-protocol SQL in overlay_client_routing.go (queries against
// wireguard_peers, openvpn_clients, ipsec_connections, networks,
// peer_routing_rules, peer_bypass_networks, ipsec_bypass_networks)
// routes to the existing protocol-owned repositories rather than
// here -- this repository owns only the truly overlay-specific
// tables that have no other home.
type OverlayRoutingRepository interface {
	// DeleteBypassNetwork removes an overlay_bypass_networks row by id.
	// Returns err verbatim so callers can choose the response code; the
	// existing handler propagates the err to the caller's HTTP layer.
	DeleteBypassNetwork(ctx context.Context, networkID int) error

	// ExitsInRegionRows returns *sql.Rows for every healthy connected
	// non-DNS-only wireguard exit on the given provider interface whose
	// country code matches a country listed in the given region.
	// Pattern-D row-handoff: caller scans (id, peer_name, country_code,
	// city, latency_ms) per row.
	ExitsInRegionRows(ctx context.Context, providerInterfaceID int, regionCode string) (*sql.Rows, error)

	// GetRegionForCountry returns the region_code for the first
	// overlay_exit_regions row that lists the given country in its
	// country_codes array. sql.ErrNoRows on miss; LIMIT 1 keeps the
	// result deterministic if the operator has accidentally placed the
	// country in two regions.
	GetRegionForCountry(ctx context.Context, countryCode string) (string, error)

	// ExitsFromInterfacePoolRows returns *sql.Rows for the
	// overlay_provider_interface_exits junction table joined with both
	// the WireGuard and OpenVPN exit detail tables. The SELECT uses
	// CASE expressions to project a single row shape (exit_id,
	// exit_vpn_type, exit_name, country_code, city, latency_ms,
	// health_status, priority, weight, namespace, veth_host,
	// veth_namespace, veth_subnet, tunnel_ip) regardless of which
	// protocol owns the underlying exit. Pattern-D row-handoff.
	ExitsFromInterfacePoolRows(ctx context.Context, clientInterfaceID int, clientVPNType string) (*sql.Rows, error)

	// BypassNetworksByInterfaceRows returns *sql.Rows for the
	// overlay_bypass_networks rows of a given interface. Pattern-D
	// row-handoff: caller scans (id, network::text, description,
	// enabled, priority) per row. The network::text cast preserves the
	// CIDR formatting that postgres applies when text-casting an inet
	// value (e.g., "10.0.0.0/24").
	BypassNetworksByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error)

	// InsertBypassNetwork creates an overlay_bypass_networks row with
	// the given interface/network/description/priority and returns the
	// new row's id via RETURNING. Caller branches on the "duplicate"
	// substring in err to translate uniqueness violations into a
	// friendly handler error.
	InsertBypassNetwork(ctx context.Context, interfaceID int, network, description string, priority int) (int, error)

	// AvailableExitsForInterfaceWithRegionRows returns *sql.Rows for
	// every healthy connected exit on the given provider interface,
	// LEFT-joined against overlay_exit_regions so each row carries its
	// region_code (may be NULL for exits whose country isn't mapped).
	// Pattern-D row-handoff: caller scans (id, peer_name, country,
	// city, latency_ms, region_code). Distinct from
	// WireGuardRepository.LowestLatencyExitForInterfaceRow because it
	// returns ALL exits (multi-row) and includes the region column.
	AvailableExitsForInterfaceWithRegionRows(ctx context.Context, providerInterfaceID int) (*sql.Rows, error)

	// AvailableRegionsWithExitCountRows returns *sql.Rows aggregating
	// per-region exit counts for the given provider interface. The
	// LEFT JOINs preserve regions with zero exits (the OR p.id IS
	// NULL clauses keep them in the result so the operator UI can
	// show "no exits in region X" instead of hiding the region).
	// Pattern-D row-handoff: caller scans (region_code, region_name,
	// exit_count).
	AvailableRegionsWithExitCountRows(ctx context.Context, providerInterfaceID int) (*sql.Rows, error)

	// UnifiedInterfacePoolExitsRows returns *sql.Rows for the
	// 3-part UNION ALL pool query in
	// UnifiedRoutingEngine.getExitsFromInterfacePool. The three
	// branches:
	//
	//   1. Explicit exits from overlay_provider_interface_exits with
	//      cross-protocol CASE projection (15 cols including
	//      overlay_mtu).
	//   2. Implicit WireGuard exits from
	//      wireguard_interfaces.overlay_provider_interface_id (for
	//      WG client interfaces).
	//   3. Implicit WireGuard exits from
	//      openvpn_interfaces.overlay_provider_interface_id (for OV
	//      client interfaces).
	//
	// All three branches project the same 15-column shape so the
	// UNION ALL works. Pattern-D row-handoff: caller scans into
	// UnifiedPoolExit which lives in package main.
	UnifiedInterfacePoolExitsRows(ctx context.Context, clientInterfaceID, clientVPNType interface{}) (*sql.Rows, error)

	// FindClientsOnUnhealthyExitsRows returns *sql.Rows for the 4-part
	// UNION ALL "which (client, exit) pairs are currently routing
	// through an unhealthy exit?" query. The four branches cover:
	//   1. WG client + WG exit (unhealthy WG provider peer)
	//   2. WG client + OV exit (unhealthy OV overlay exit)
	//   3. OV client + WG exit
	//   4. OV client + OV exit
	//
	// All four project a uniform 10-column shape. Pattern-D
	// row-handoff: caller scans into UnhealthyExitClient.
	FindClientsOnUnhealthyExitsRows(ctx context.Context) (*sql.Rows, error)

	// FindClientsOnUnhealthyExitsFnRows returns *sql.Rows from the
	// Postgres function find_clients_on_unhealthy_exits() -- a 9-col
	// alternative to the inline 10-col UNION ALL. The function returns
	// no client_network column; callers resolve that lazily. If the
	// function does not exist on the database (older migration set)
	// the caller falls back to FindClientsOnUnhealthyExitsRows.
	FindClientsOnUnhealthyExitsFnRows(ctx context.Context) (*sql.Rows, error)
}
