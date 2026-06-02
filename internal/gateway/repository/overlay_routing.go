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

	// CountClientsByProtocolRow returns *sql.Row with the FILTERed
	// COUNT of clients per protocol (wg_clients, ovpn_clients) from
	// peer_routing_rules WHERE enabled = true. The WG branch matches
	// 'wireguard' OR NULL (NULL is legacy: pre-cross-protocol rows
	// have no client_protocol value).
	CountClientsByProtocolRow(ctx context.Context) *sql.Row

	// CountExitsByProtocolRow returns *sql.Row with (wg_exits,
	// ovpn_exits) for an agent via two correlated subqueries: WG
	// counts overlay_providers peers with is_connected = true; OV
	// counts openvpn_overlay_exits with is_active = true.
	CountExitsByProtocolRow(ctx context.Context, agentID string) *sql.Row

	// CountActiveRoutingCombinationsRow returns *sql.Row with the
	// 4-cell breakdown of (wg_to_wg, wg_to_ovpn, ovpn_to_wg,
	// ovpn_to_ovpn) routing combinations from peer_routing_rules
	// WHERE enabled = true.
	CountActiveRoutingCombinationsRow(ctx context.Context) *sql.Row

	// CountExitHealthCountsRow returns *sql.Row with (healthy,
	// unhealthy) exit counts for an agent, summing across WG and OV
	// overlay-exit tables via correlated subqueries. WG-side checks
	// wireguard_peers.health_status; OV-side checks
	// openvpn_overlay_exits.health_status.
	CountExitHealthCountsRow(ctx context.Context, agentID string) *sql.Row

	// ---- overlay_providers_simplified_api.go (Phase 2.28) ----

	// ListProviderPeersRows returns *sql.Rows with the 15-col
	// overlay_provider_peers view projection used by
	// HandleListProviderPeers. SQL is built dynamically (1=1 anchor +
	// optional interface_id / provider_country_code AND clauses +
	// optional healthy_only literal) and ordered by
	// provider_country_code, peer_name. Pattern-D row-handoff.
	ListProviderPeersRows(ctx context.Context, filter ProviderPeerListFilter) (*sql.Rows, error)

	// GetProviderPeerByIDRow returns *sql.Row with the same 15-col
	// overlay_provider_peers projection for a single peer. Used by
	// HandleGetProviderPeer and HandleSelectBestProvider (both scan
	// the identical column set). Pattern-D row-handoff.
	GetProviderPeerByIDRow(ctx context.Context, peerID int) *sql.Row

	// GetProviderPeerInterfaceID returns the interface_id of an
	// overlay_provider_peers row. Used by HandleActivateProviderPeer.
	// Distinct from WireGuardRepository.GetPeerInterfaceID because it
	// reads the overlay_provider_peers view, not wireguard_peers.
	GetProviderPeerInterfaceID(ctx context.Context, peerID int) (int, error)

	// SetPeerOfflineHealth sets wireguard_peers.health_status='offline'
	// + last_health_check=NOW() on a peer. Used by
	// HandleDeactivateProviderPeer after the agent tears the namespace
	// down.
	SetPeerOfflineHealth(ctx context.Context, peerID int) error

	// UpdateProviderPeerMetadata writes provider_country_code /
	// provider_city / latency_ms on a wireguard_peers row via the
	// COALESCE(NULLIF()) + CASE partial-update used by
	// HandleUpdateProviderPeer.
	UpdateProviderPeerMetadata(ctx context.Context, countryCode, city string, latencyMs float64, peerID int) error

	// SelectBestProviderPeerRow returns *sql.Row from the Postgres
	// get_best_provider_peer($1,$2,$3) function, returning the chosen
	// peer id as a nullable int. Used by HandleSelectBestProvider.
	SelectBestProviderPeerRow(ctx context.Context, providerInterfaceID int, policy, countryCode string) *sql.Row

	// GetExitPeerHistoryDetailsRow returns *sql.Row with
	// (peer_name, COALESCE(endpoint,''), COALESCE(provider_country_code,
	// country_code,''), latency_ms) for an exit peer, used by
	// HandleSetRoutingRule to populate the history row. Pattern-D
	// row-handoff.
	GetExitPeerHistoryDetailsRow(ctx context.Context, exitPeerID int) *sql.Row

	// UpsertRoutingRuleByPeerRow returns *sql.Row from the
	// peer_routing_rules INSERT...ON CONFLICT (server_interface_id,
	// peer_id) DO UPDATE ... RETURNING id used by HandleSetRoutingRule
	// when a client peer_id is supplied.
	UpsertRoutingRuleByPeerRow(ctx context.Context, serverInterfaceID, peerID, routingProviderPeerID int, routingPolicy string, priority int) *sql.Row

	// InsertClientAssignmentHistory appends a 'client_assignment'
	// overlay_endpoint_history row recording a manual exit assignment.
	// latencyMs is interface{} (nil when the exit has no latency).
	InsertClientAssignmentHistory(ctx context.Context, peerID int, peerName string, exitPeerID int, exitPeerName, exitEndpoint, exitCountry, routingPolicy string, latencyMs interface{}) error

	// UpsertRoutingRuleByCountryRow returns *sql.Row from the
	// peer_routing_rules INSERT...ON CONFLICT (server_interface_id,
	// peer_country_code) DO UPDATE ... RETURNING id used by
	// HandleSetRoutingRule when a peer_country_code is supplied.
	// Distinct from UpsertRoutingRuleByPeerRow -- the conflict target
	// and the keyed column differ (peer_country_code vs peer_id).
	UpsertRoutingRuleByCountryRow(ctx context.Context, serverInterfaceID int, countryCode string, routingProviderPeerID int, routingPolicy string, priority int) *sql.Row

	// ListRoutingRulesByInterfaceRows returns *sql.Rows with the
	// 12-col routing-rule projection (LEFT JOIN overlay_provider_peers
	// for provider name/country) for a server interface, ordered by
	// priority. Used by HandleGetRoutingRules. Pattern-D row-handoff.
	ListRoutingRulesByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error)

	// DeleteRoutingRuleByID removes a peer_routing_rules row. Returns
	// rowsAffected so HandleDeleteRoutingRule can 404. Distinct from
	// the IPSec-specific DeleteIPSecRoutingRulesByConnection (different
	// table key).
	DeleteRoutingRuleByID(ctx context.Context, ruleID int) (int64, error)

	// GetPeerNamespaceAndHealthRow returns *sql.Row with
	// (network_namespace, health_status) for a wireguard_peers row.
	// Used by HandleHealthCheckProviderPeer. Pattern-D row-handoff.
	GetPeerNamespaceAndHealthRow(ctx context.Context, peerID int) *sql.Row

	// TouchPeerHealthCheck sets wireguard_peers.last_health_check=NOW()
	// on a peer. Used by HandleHealthCheckProviderPeer.
	TouchPeerHealthCheck(ctx context.Context, peerID int) error

	// ListProviderInterfacesMultiProtocolRows returns *sql.Rows with
	// the 16-col UNION-ALL projection across wireguard_interfaces,
	// openvpn_interfaces and ipsec_interfaces with
	// interface_role='overlay_providers', plus per-protocol peer /
	// healthy-peer counts. Used by HandleListProviderInterfaces.
	// Pattern-D row-handoff.
	ListProviderInterfacesMultiProtocolRows(ctx context.Context) (*sql.Rows, error)

	// ListOverlayProviderAgentIDsRows returns *sql.Rows with the
	// DISTINCT agent_id set of wireguard_interfaces with
	// interface_role='overlay_providers' (non-empty agent). Used by
	// HandleSyncOverlayStatus.
	ListOverlayProviderAgentIDsRows(ctx context.Context) (*sql.Rows, error)

	// ---- overlay_exit_assignment_api.go (Phase 2.33) ----

	// ListExitAssignmentsRows returns *sql.Rows for the 18-col exit-
	// assignment projection (overlay_provider_interface_exits with
	// CASE/LEFT-JOIN enrichment across WG/OpenVPN/IPSec interfaces and
	// WG/OpenVPN exits). The onlyEnabled / onlyHealthy bools gate
	// optional WHERE predicates via the ($N = false OR ...) idiom.
	// Pattern-D row-handoff.
	ListExitAssignmentsRows(ctx context.Context, interfaceID int, interfaceVPNType string, onlyEnabled, onlyHealthy bool) (*sql.Rows, error)

	// WGOverlayInterfaceExists / OpenVPNOverlayInterfaceExists return
	// whether an overlay (providers or clients role) interface exists,
	// via SELECT EXISTS. Used by HandleCreateExitAssignment validation.
	WGOverlayInterfaceExists(ctx context.Context, interfaceID int) (bool, error)
	OpenVPNOverlayInterfaceExists(ctx context.Context, interfaceID int) (bool, error)

	// WGOverlayExitExists / OpenVPNOverlayExitExists return whether the
	// exit referenced in an assignment exists. WG exits are
	// wireguard_peers on overlay_providers interfaces; OpenVPN exits
	// are openvpn_overlay_exits rows. exitID is a VARCHAR(36) string.
	WGOverlayExitExists(ctx context.Context, exitID string) (bool, error)
	OpenVPNOverlayExitExists(ctx context.Context, exitID string) (bool, error)

	// InsertExitAssignmentRow returns *sql.Row from
	// INSERT INTO overlay_provider_interface_exits (...) RETURNING id.
	InsertExitAssignmentRow(ctx context.Context, interfaceID int, interfaceVPNType, exitID, exitVPNType string, priority, weight int, enabled bool, notes string, createdBy interface{}) *sql.Row

	// ExitAssignmentExists returns whether an
	// overlay_provider_interface_exits row exists by id. Used by
	// HandleUpdateExitAssignment.
	ExitAssignmentExists(ctx context.Context, id int) (bool, error)

	// UpdateExitAssignment runs the COALESCE-guarded partial update of
	// priority/weight/enabled/notes on an assignment. The four values
	// are interface{} (nil-coalescing) to mirror the source's
	// exitAssignmentNullIfZero / NullIfEmpty pattern.
	UpdateExitAssignment(ctx context.Context, priority, weight, enabled, notes interface{}, id int) error

	// DeleteExitAssignment removes an overlay_provider_interface_exits
	// row. Returns rowsAffected for the 404 check.
	DeleteExitAssignment(ctx context.Context, id int) (int64, error)

	// ListInterfacesForExitRows returns *sql.Rows with the 8-col
	// interfaces-for-an-exit projection. Used by HandleGetInterfacesForExit.
	ListInterfacesForExitRows(ctx context.Context, exitID, exitVPNType string) (*sql.Rows, error)

	// ListAvailableWGExitsRows returns *sql.Rows with the 8-col
	// available-WireGuard-exits projection (wireguard_peers on
	// overlay_providers interfaces). agentID is an optional filter
	// (empty = all agents). Used by HandleGetAvailableExits.
	ListAvailableWGExitsRows(ctx context.Context, agentID string) (*sql.Rows, error)

	// ListAvailableOpenVPNExitsRows returns *sql.Rows with the 8-col
	// available-OpenVPN-exits projection (openvpn_overlay_exits).
	// agentID is an optional filter that, when set, adds a JOIN to
	// openvpn_overlay_providers. Used by HandleGetAvailableExits.
	ListAvailableOpenVPNExitsRows(ctx context.Context, agentID string) (*sql.Rows, error)

	// GetProviderOverlayInterfaceIDRow returns the overlay-provider OpenVPN
	// interface id for a provider id (LIMIT 1). Pattern-D row-handoff.
	GetProviderOverlayInterfaceIDRow(ctx context.Context, providerID interface{}) *sql.Row
	// DeleteOpenVPNExitInterfaceAssignments removes overlay_provider_interface_exits
	// rows for an OpenVPN exit. exitID is bound as text (the handler passes
	// strconv.Itoa). Used by single + bulk exit-delete and the rename cleanup.
	DeleteOpenVPNExitInterfaceAssignments(ctx context.Context, exitID string) error
	// ClearPeerRoutingRulesForOpenVPNExit nulls the openvpn_exit_id / exit_protocol
	// of every peer_routing_rules row referencing an OpenVPN exit (exitID bound
	// as int).
	ClearPeerRoutingRulesForOpenVPNExit(ctx context.Context, exitID int) error
	// TouchOpenVPNExitInterfaceAssignments bumps updated_at on the OpenVPN exit's
	// overlay_provider_interface_exits rows after a rename (exitID bound as text).
	TouchOpenVPNExitInterfaceAssignments(ctx context.Context, exitID string) error
	// GetOpenVPNInterfaceNameByNameRow returns interface_name for an exact
	// openvpn_interfaces name match (LIMIT 1) -- the name-collision probe.
	// Pattern-D row-handoff.
	GetOpenVPNInterfaceNameByNameRow(ctx context.Context, name string) *sql.Row
}

// ProviderPeerListFilter carries the optional URL filters for
// ListProviderPeersRows. Empty strings / false omit the clause.
type ProviderPeerListFilter struct {
	InterfaceID string // "" = omit
	CountryCode string // "" = omit
	HealthyOnly bool   // false = omit
}
