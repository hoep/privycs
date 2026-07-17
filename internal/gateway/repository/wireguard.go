package repository

import (
	"context"
	"database/sql"
)

// WireGuardRepository abstracts SQL access against the WireGuard subsystem
// tables: wireguard_interfaces (53 source files in cmd/gateway -- the
// largest single-table footprint), wireguard_peers, wireguard_pools,
// wireguard_dns_servers.
//
// Phase 2.4 owns this migration. Special care for the encryption chain:
// `agent_signing_key_encrypted`, `private_key_encrypted`, and similar
// columns use the two-stage AES-GCM scheme described in
// project_agent_key_encryption (MEMORY.md). Migration MUST route through
// the tolerant accessors in key_material.go -- do not direct-decrypt at
// the repository layer (see feedback_key_material_tolerant_accessor).
type WireGuardRepository interface {
	// SetInterfaceStatus updates wireguard_interfaces.status. Used by the
	// migration service to mark interfaces 'active' after a successful
	// deploy. Note: does NOT touch updated_at because the original sites
	// don't either -- preserved verbatim.
	SetInterfaceStatus(ctx context.Context, ifaceID int, status string) error

	// SetInterfaceSystemdEnabled flips wireguard_interfaces.systemd_enabled.
	// Used by the migration service after the agent confirms it ran
	// `systemctl enable` so the UI's autostart-enabled badge matches reality.
	SetInterfaceSystemdEnabled(ctx context.Context, ifaceID int, enabled bool) error

	// DeleteInterface removes a wireguard_interfaces row by id. Used by
	// interfaces_handlers_crud.go's DELETE handler and the migration
	// service's rollback path.
	DeleteInterface(ctx context.Context, ifaceID int) error

	// DeleteOverlayInterfaceByName removes the overlay-role wireguard_interfaces
	// row matching a peer/exit name. Used by the bulk-peer-delete cleanup path,
	// which inspects RowsAffected to log whether an entry existed -- hence the
	// sql.Result return.
	DeleteOverlayInterfaceByName(ctx context.Context, name string) (sql.Result, error)

	// SetPeerCountryCode updates a wireguard_peers row's country_code.
	// Called from the connect-enrollment GeoIP background lookup.
	SetPeerCountryCode(ctx context.Context, peerID int, countryCode string) error

	// IsInterfaceObfuscationEnabled returns the obfuscation_enabled flag
	// (COALESCEd to false). Used to decide between wg syncconf vs awg
	// syncconf when sending peer-add commands.
	IsInterfaceObfuscationEnabled(ctx context.Context, ifaceID int) (bool, error)

	// ListInterfaceAllowedIPs returns every non-null, non-empty
	// allowed_ips entry across all peers belonging to the interface.
	// Used by the peer-IP allocator to derive currently-claimed
	// addresses.
	ListInterfaceAllowedIPs(ctx context.Context, ifaceID int) ([]string, error)

	// DeletePeersByInterfaceID removes every wireguard_peers row attached
	// to the given interface. Used by handlers that delete a whole
	// interface (peers first, interface second).
	DeletePeersByInterfaceID(ctx context.Context, ifaceID int) error

	// DeletePeer removes a single wireguard_peers row by id. Used by
	// peers_api.go (admin peer-delete), interfaces_peers_api.go (peer
	// remove inside an interface), and vpn_peers_bulk_api.go (cleanup
	// of agent-rejected peers).
	DeletePeer(ctx context.Context, peerID int) (sql.Result, error)

	// SetPeerEncryptedPrivateKey writes a pre-encrypted private-key blob
	// to the peer's private_key_encrypted column. Callers MUST encrypt
	// upstream via key_material.go's tolerant accessors -- this repository
	// does NOT encrypt.
	SetPeerEncryptedPrivateKey(ctx context.Context, peerID int, encryptedKey string) error

	// SetPeerEncryptedPresharedKey writes a pre-encrypted PSK blob to the
	// peer's preshared_key_encrypted column. Same encryption-responsibility
	// note as SetPeerEncryptedPrivateKey.
	SetPeerEncryptedPresharedKey(ctx context.Context, peerID int, encryptedKey string) (sql.Result, error)

	// SetPeerEncryptedKeys writes both private_key_encrypted and
	// preshared_key_encrypted in one statement. Used by the
	// interface_migration_service.go re-encryption loop when a peer
	// has both keys to refresh.
	SetPeerEncryptedKeys(ctx context.Context, peerID int, encryptedPrivKey, encryptedPSK string) error

	// GetInterfaceAddress returns wireguard_interfaces.address (nullable).
	// Used by the migration service to fall back to the target's current
	// address when no override is supplied.
	GetInterfaceAddress(ctx context.Context, ifaceID int) (sql.NullString, error)

	// SetInterfaceAddress updates wireguard_interfaces.address and bumps
	// updated_at = CURRENT_TIMESTAMP. Used by the migration service's
	// address-override application step.
	SetInterfaceAddress(ctx context.Context, ifaceID int, address string) error

	// GetInterfaceName returns wireguard_interfaces.interface_name. Used
	// during twin/clone to derive the source name for PostUp/PostDown
	// rule rewrites.
	GetInterfaceName(ctx context.Context, ifaceID int) (string, error)

	// GetInterfaceOverlayProviderID returns the
	// overlay_provider_interface_id column. Sets Valid=false on NULL.
	GetInterfaceOverlayProviderID(ctx context.Context, ifaceID int) (sql.NullInt64, error)

	// CountInterfacesOnAgentByPort returns COUNT(*) of interfaces on the
	// given agent that already use the listen_port. Used by the migration
	// service's port-conflict detection.
	CountInterfacesOnAgentByPort(ctx context.Context, agentID string, port int) (int, error)

	// CountInterfacesOnAgentByName returns COUNT(*) of interfaces on the
	// given agent that already use the interface_name. Used by the
	// migration service's name-conflict detection.
	CountInterfacesOnAgentByName(ctx context.Context, agentID, name string) (int, error)

	// SetInterfaceAutostartByName flips autostart = true for an interface
	// identified by (agent_id, interface_name). Used by the post-insert
	// step in interfaces_api.go where the freshly-stored interface needs
	// to be marked autostart but only its (agent, name) key is in scope.
	SetInterfaceAutostartByName(ctx context.Context, agentID, name string) error

	// SetPeerInConfigFile marks a peer row's in_config_file column. Used
	// by the optimistic-write path in interfaces_peers_api.go and the
	// revert path in websocket_special_handlers.go.
	SetPeerInConfigFile(ctx context.Context, peerID int, inConfigFile bool) error

	// GetInterfaceAgentID returns wireguard_interfaces.agent_id. Used in
	// at least four sites inside interface_migration_service.go where the
	// migration code resolves source vs target agent IDs.
	GetInterfaceAgentID(ctx context.Context, ifaceID int) (string, error)

	// ListOverlayProvidersRows returns the global overlay-provider pool
	// (wireguard_peers on overlay_providers interfaces) for the provider API,
	// optionally filtered by country and/or healthy-only. Pattern-D row-
	// handoff; preshared_key_encrypted stays an opaque blob. countryCode is
	// bound to both the presence-check and the equality predicate.
	ListOverlayProvidersRows(ctx context.Context, countryCode string, healthyOnly bool) (*sql.Rows, error)

	// GetInterfaceRole returns wireguard_interfaces.interface_role
	// (COALESCEd to ''). Callers that need a 'server' fallback handle
	// it locally; the migration intentionally preserves the COALESCE(...,
	// '') verbatim and the fallback string differs across original sites
	// (line 196 uses '', line 777 uses 'server').
	GetInterfaceRole(ctx context.Context, ifaceID int) (string, error)

	// GetInterfaceRoleRaw returns wireguard_interfaces.interface_role
	// WITHOUT a COALESCE wrapper. Used by sites in interfaces_peers_api.go
	// that scan into sql.NullString and inspect .Valid / .String in Go.
	// Method exists separately from GetInterfaceRole because the SQL
	// strings differ and Phase 2's pure-move rule preserves both shapes.
	GetInterfaceRoleRaw(ctx context.Context, ifaceID int) (sql.NullString, error)

	// GetPeerInterfaceID returns wireguard_peers.interface_id for a peer.
	// Used in at least four sites across overlay_client_routing.go,
	// overlay_client_routing_api.go, and interface_twins_repo.go.
	GetPeerInterfaceID(ctx context.Context, peerID int) (int, error)

	// GetPeerName returns wireguard_peers.peer_name. Used in at least
	// four sites: overlay_namespace_manager.go, overlay_providers_
	// simplified_api.go, vpn_peers_bulk_api.go, round_robin_rotation_
	// worker.go.
	GetPeerName(ctx context.Context, peerID int) (string, error)

	// CountPeersByInterfaceID returns the number of peers attached to the
	// interface. Used by the migration-service warnings step and several
	// other validators.
	CountPeersByInterfaceID(ctx context.Context, ifaceID int) (int, error)

	// CountInterfacesWithOverlayProvider returns the number of WG
	// interfaces pointing at the given provider interface. Used by the
	// migration service to detect overlay-provider references before a
	// move/delete.
	CountInterfacesWithOverlayProvider(ctx context.Context, providerIfaceID int) (int, error)

	// CountInterfacesByName returns the number of interfaces using the
	// supplied interface_name (across all agents). Used by the rename
	// pipeline's collision detection.
	CountInterfacesByName(ctx context.Context, name string) (int, error)

	// PeerExists returns true if a wireguard_peers row exists for the
	// given id. SQL preserves the COUNT(*) shape from the original
	// validate-peer-id call sites.
	PeerExists(ctx context.Context, peerID int) (bool, error)

	// GetPeerUserID returns COALESCE(user_id, '') from wireguard_peers.
	// Used by user-self-service config download to verify ownership.
	GetPeerUserID(ctx context.Context, peerID int) (string, error)

	// SetPeerDNSOnly updates wireguard_peers.dns_only and touches
	// updated_at = NOW(). Used by the peer routing-policy handlers.
	SetPeerDNSOnly(ctx context.Context, peerID int, dnsOnly bool) error

	// ClearPeerObfuscationOverrides nullifies the obfuscation_overrides
	// column. Used by the peer obfuscation handler's clear branch.
	ClearPeerObfuscationOverrides(ctx context.Context, peerID int) error

	// SetPeerObfuscationOverrides writes a JSON blob to
	// obfuscation_overrides. The caller pre-serializes to []byte.
	SetPeerObfuscationOverrides(ctx context.Context, peerID int, overrideJSON []byte) error

	// DeletePeerByOwner removes a wireguard_peers row only if it belongs
	// to the given user_id. Returns sql.Result so callers can inspect
	// RowsAffected for the "not found OR not owned" UX. Used by the
	// user-self-service device-delete handler.
	DeletePeerByOwner(ctx context.Context, peerID int, userID string) (sql.Result, error)

	// DeletePeerBypassNetworks clears peer_bypass_networks rows that point
	// at the given peer. Used by peer-clone-move cleanup. Fire-and-forget
	// at the call site (failures are logged but do not block the cascade).
	DeletePeerBypassNetworks(ctx context.Context, peerID int) error

	// DeletePeerRoutingRules clears peer_routing_rules rows that point at
	// the given WireGuard peer. Counterpart on OpenVPN side uses
	// openvpn_client_id and lives on OpenVPNRepository.
	DeletePeerRoutingRules(ctx context.Context, peerID int) error

	// DeleteConnectClientCredentials clears connect_client_credentials rows
	// for the given peer. Part of the peer-cleanup cascade in
	// cmd/gateway/peer_clone_move_service.go's removePeerFromSource.
	DeleteConnectClientCredentials(ctx context.Context, peerID int) error

	// UnmarkPeerPendingDeletion restores a wireguard_peers row to its
	// active state (pending_deletion = false, is_active = true). Used as a
	// rollback path in cmd/gateway/vpn_peers_bulk_api.go when sending the
	// agent delete command fails: the row was speculatively marked
	// pending, and the rollback restores it. Fire-and-forget at the call
	// sites -- a stale "pending" flag is not worth blocking on.
	UnmarkPeerPendingDeletion(ctx context.Context, peerID int) error

	// CountPeersByPublicKeyOnInterface returns the number of
	// wireguard_peers rows on the given interface that hold the given
	// public_key. Used by the peer-clone-move path to reject a clone if
	// the target interface already has a peer with the same key. The
	// OpenVPN sibling is OpenVPNRepository.CountClientsByNameOnInterface
	// (different column, parallel shape); the IPSec sibling is
	// IPSecRepository.CountConnectionsByNameOnInterface.
	CountPeersByPublicKeyOnInterface(ctx context.Context, ifaceID int, publicKey string) (int, error)

	// CountOverlayClientPeersByID counts wireguard_peers with the given
	// id whose parent interface has interface_role = 'overlay_clients'.
	// Used by DetectClientType to check whether a numeric id is an
	// overlay-shield WG peer. Parallel shape to
	// OpenVPNRepository.CountOverlayClientsByID and
	// IPSecRepository.CountOverlayConnectionsByID.
	CountOverlayClientPeersByID(ctx context.Context, id int) (int, error)

	// SetPeerGeoInfo updates the 5-column geo block on a wireguard_peers
	// row (last_seen_ip, client_country_code, client_city,
	// client_latitude, client_longitude). Called from the overlay-
	// client-routing periodic GeoIP lookup.
	SetPeerGeoInfo(ctx context.Context, peerID int, lastSeenIP, countryCode, city string, latitude, longitude float64) error

	// SetPeerRTT writes wireguard_peers.client_rtt_ms for the given
	// peer. Called from the overlay-client-routing latency probe loop.
	SetPeerRTT(ctx context.Context, peerID int, rttMs float64) error

	// SetPeerRoutingProviderManual flips any existing enabled
	// peer_routing_rules row for the given peer to routing_policy =
	// 'manual' targeting exitPeerID. Returns sql.Result so the caller
	// can branch on RowsAffected -- the overlay handler inserts a fresh
	// rule when no row was updated.
	SetPeerRoutingProviderManual(ctx context.Context, peerID, exitPeerID int) (sql.Result, error)

	// InsertManualPeerRoutingRule creates a fresh peer_routing_rules
	// row with routing_policy = 'manual' and enabled = true. Used by
	// the overlay handler's SetManualExit fall-through when no existing
	// rule matched the UPDATE.
	InsertManualPeerRoutingRule(ctx context.Context, serverInterfaceID, peerID, exitPeerID int) error

	// UpsertRoundRobinRoutingRule inserts or updates a peer_routing_rules
	// row for round-robin policy, scoped to the (server_interface_id,
	// peer_id) partial unique. On conflict the row is rewritten with
	// fresh region + interval, and the round-robin progress counters
	// (current_index, last_rotation) are reset to start the rotation
	// over.
	UpsertRoundRobinRoutingRule(ctx context.Context, serverInterfaceID, peerID int, region string, intervalSeconds int) error

	// GetPeerLastSeenAndCountry returns the last_seen_ip and
	// client_country_code columns for a wireguard_peers row. Used by
	// the overlay-routing manager's getClientCountry helper to decide
	// between a fresh GeoIP lookup and a stored country fallback.
	// sql.ErrNoRows surfaces unchanged so the caller can fall through
	// to the OpenVPN/IPSec lookups.
	GetPeerLastSeenAndCountry(ctx context.Context, peerID int) (sql.NullString, sql.NullString, error)

	// SetPeerGeoInfoWithoutIP updates the 4-column geo block on a
	// wireguard_peers row WITHOUT touching last_seen_ip
	// (client_country_code, client_city, client_latitude,
	// client_longitude). Used by selectGeoExit's "refresh stored geo on
	// fresh GeoIP lookup" path where the last_seen_ip is already
	// current. Distinct from SetPeerGeoInfo which also writes
	// last_seen_ip; pure-move preserves the byte-level difference
	// rather than collapsing the two through a CASE.
	SetPeerGeoInfoWithoutIP(ctx context.Context, peerID int, countryCode, city string, latitude, longitude float64) error

	// GetPeerRTT returns wireguard_peers.client_rtt_ms as a
	// sql.NullFloat64 (NULL when never measured). Used by latency-
	// aware exit selection so the caller can fall back to 0 latency
	// when the value is missing.
	GetPeerRTT(ctx context.Context, peerID int) (sql.NullFloat64, error)

	// GetRoundRobinConfigByPeerRow returns *sql.Row for the round-robin
	// config row keyed on (peer_id, enabled = true). The handler scans
	// (id, round_robin_region, round_robin_interval_seconds,
	// round_robin_current_index, round_robin_last_rotation). Pattern-D
	// row-handoff -- the destination types
	// (sql.NullString/NullInt64/NullTime) stay at the call site.
	GetRoundRobinConfigByPeerRow(ctx context.Context, peerID int) *sql.Row

	// AdvanceRoundRobinRotation updates the round_robin_current_index
	// and stamps round_robin_last_rotation = NOW() for the given
	// peer_routing_rules row id. Fire-and-forget at the call site --
	// the rotation continues even if persistence fails for one tick.
	AdvanceRoundRobinRotation(ctx context.Context, routingRuleID, index int) error

	// ManualExitForPeerRow returns the manually-assigned exit details
	// for a peer (JOIN of peer_routing_rules + wireguard_peers).
	// Pattern-D row-handoff: caller scans (exit_peer_id, peer_name,
	// country_code, city, latency_ms).
	ManualExitForPeerRow(ctx context.Context, peerID int) *sql.Row

	// LowestLatencyExitForInterfaceRow returns the healthy connected
	// overlay-provider exit with the lowest stored latency_ms on the
	// given provider interface. Pattern-D row-handoff with the same
	// 5-column scan shape as ManualExitForPeerRow.
	LowestLatencyExitForInterfaceRow(ctx context.Context, providerInterfaceID int) *sql.Row

	// ExitByCountryForInterfaceRow returns the lowest-latency healthy
	// or unknown exit on the given interface whose
	// COALESCE(provider_country_code, country_code) matches the
	// uppercase country argument. dns_only peers are excluded.
	// Pattern-D row-handoff with a 4-column scan (id, peer_name, city,
	// latency_ms) -- the country comes from the request.
	ExitByCountryForInterfaceRow(ctx context.Context, providerInterfaceID int, upperCountryCode string) *sql.Row

	// AvailableExitsForInterfaceRows returns *sql.Rows of every peer on
	// the given interface with the columns relevant to the geo-routing
	// debug log (peer_name, country, is_connected, health_status,
	// latency_ms). Pattern-D row-handoff: caller owns Close() and per-
	// row Scan. Capped at LIMIT 10.
	AvailableExitsForInterfaceRows(ctx context.Context, providerInterfaceID int) (*sql.Rows, error)

	// LowestLatencyHealthyExitForInterfaceRow returns the lowest
	// stored latency_ms exit on the given interface that is connected,
	// healthy, and has latency_ms > 0. Distinct from
	// LowestLatencyExitForInterfaceRow which has slightly different
	// filters (IS NOT NULL vs > 0) -- pure-move preserves the byte
	// difference rather than collapsing through a CASE.
	LowestLatencyHealthyExitForInterfaceRow(ctx context.Context, providerInterfaceID int) *sql.Row

	// PeerBypassNetworksByTypeRows returns *sql.Rows for the
	// peer_bypass_networks WG-keyed branch (peer_id column). Pattern-D
	// row-handoff: caller scans (network, enabled, COALESCE
	// (network_type, 'bypass')). Ordering: priority DESC, network ASC.
	PeerBypassNetworksByTypeRows(ctx context.Context, peerID int, networkType string) (*sql.Rows, error)

	// GetPeerServerNetworksAndRole returns wireguard_peers.server_networks
	// alongside its parent wireguard_interfaces.interface_role for the
	// given peer id. Used by the legacy "server_networks comma-list"
	// fallback in GetPeerBypassNetworks to decide whether the field
	// truly stores bypass networks (non-overlay roles) or client-side
	// AllowedIPs (overlay_clients role).
	GetPeerServerNetworksAndRole(ctx context.Context, peerID int) (sql.NullString, sql.NullString, error)

	// InsertPeerBypassNetwork creates a peer_bypass_networks row keyed
	// on peer_id (the WG branch). ON CONFLICT (peer_id, network,
	// network_type) WHERE peer_id IS NOT NULL DO NOTHING -- the partial
	// unique index lives only on rows where peer_id is set so the
	// conflict target includes the WHERE clause.
	InsertPeerBypassNetwork(ctx context.Context, peerID int, network, networkType string) error

	// DeletePeerBypassNetwork removes a peer_bypass_networks row by
	// (peer_id, network, COALESCE(network_type, 'bypass')). Returns
	// sql.Result so the caller can branch on RowsAffected -- the
	// overlay handler uses this to decide whether to fall through to
	// the legacy server_networks fallback.
	DeletePeerBypassNetwork(ctx context.Context, peerID int, network, networkType string) (sql.Result, error)

	// GetPeerServerNetworks returns wireguard_peers.server_networks
	// for the given peer id as sql.NullString. Used by the legacy
	// comma-list fallback path in DeletePeerBypassNetwork to find a
	// row to rewrite.
	GetPeerServerNetworks(ctx context.Context, peerID int) (sql.NullString, error)

	// SetPeerServerNetworks writes wireguard_peers.server_networks to
	// a (possibly NULL) value and stamps updated_at = NOW(). Used by
	// the legacy comma-list fallback path in DeletePeerBypassNetwork
	// to rewrite the comma-separated value when a network is removed.
	SetPeerServerNetworks(ctx context.Context, peerID int, serverNetworks *string) error

	// UpsertPeerRoutingRuleWGExit upserts a peer_routing_rules row for
	// "WireGuard peer targeting a WireGuard exit" (same-protocol
	// classic). Conflict target (server_interface_id, peer_id) WHERE
	// peer_id IS NOT NULL AND enabled = true mirrors the existing
	// UpsertRoundRobinRoutingRule shape but with a different SET
	// payload (manual/lowest-latency policy + provider pointer).
	UpsertPeerRoutingRuleWGExit(ctx context.Context, serverInterfaceID, peerID, exitPeerID int, policy string) error

	// UpsertPeerRoutingRuleOVExit upserts a peer_routing_rules row for
	// "WireGuard peer targeting an OpenVPN exit" (cross-protocol).
	// Same conflict target as the WG-exit sibling.
	UpsertPeerRoutingRuleOVExit(ctx context.Context, serverInterfaceID, peerID, exitOpenVPNID int, policy string) error

	// GetInterfaceAgentAndName returns the (agent_id, interface_name)
	// pair for a wireguard_interfaces row. Sister of GetInterfaceAgentID
	// but used by triggerBypassNetworkUpdate where the agent command
	// needs the interface name too.
	GetInterfaceAgentAndName(ctx context.Context, ifaceID int) (string, string, error)

	// TwinPeerRoutingDetailsRow returns *sql.Row for the cross-peer
	// JOIN used by triggerRoutingUpdate: client peer's interface_name +
	// wg_interface_ip + allowed_ips + interface.dns plus the exit
	// peer's resolved namespace (COALESCE network_namespace, "ns-" +
	// peer_name). Pattern-D row-handoff because the destination is a
	// mix of plain strings and NullStrings consumed by handler-local
	// post-Scan logic. sql.ErrNoRows here means the exit isn't a WG
	// peer -- the handler logs a cross-protocol-not-wired error.
	TwinPeerRoutingDetailsRow(ctx context.Context, exitPeerID, clientPeerID int) *sql.Row

	// GetPeerBypassUpdateDetailsRow returns *sql.Row for
	// (agent_id, interface_name, allowed_ips) used by
	// triggerPeerBypassNetworkUpdate's WG branch. Pattern-D row-handoff.
	GetPeerBypassUpdateDetailsRow(ctx context.Context, peerID int) *sql.Row

	// GetExitPeerDetailsRow returns *sql.Row for the WG-exit peer
	// details used by setupIPSecRoutingViaWireGuardExit:
	// (peer_name, network_namespace, overlay_veth_subnet::text). The
	// ::text cast renders the cidr column as a plain string so the
	// caller doesn't need a pq.Inet wrapper. Pattern-D row-handoff.
	GetExitPeerDetailsRow(ctx context.Context, peerID int) *sql.Row

	// GetManualExitFromRoutingRuleRow returns *sql.Row for the
	// COALESCE-and-CASE that determines (exit_id, exit_type) from the
	// peer_routing_rules row keyed on peer_id. The CASE expression
	// returns 'wireguard' / 'openvpn' / 'unknown' depending on which
	// pointer column is non-NULL. Used by the UnifiedRoutingEngine's
	// selectManualExit.
	GetManualExitFromRoutingRuleRow(ctx context.Context, peerID int) *sql.Row

	// GetPeerRoundRobinConfigRow returns *sql.Row for the
	// (round_robin_region, round_robin_interval_seconds) pair from the
	// peer_routing_rules row keyed on peer_id with enabled = true.
	// 2-col sibling of GetRoundRobinConfigByPeerRow which projects 5
	// columns including the rule id and rotation counters; this one
	// is used by the UnifiedRoutingEngine's selectRoundRobinExit where
	// the engine owns rotation state in-memory instead of in DB.
	GetPeerRoundRobinConfigRow(ctx context.Context, peerID int) *sql.Row

	// GetWGExitFullDetailsRow returns *sql.Row for the 9-col WG-exit
	// scan used by UnifiedRoutingEngine.getWireGuardExitDetails:
	// (id, peer_name, country, city, latency_ms, is_connected,
	// health_status, interface_id, COALESCE(mtu, 1420)). The MTU
	// COALESCE preserves the engine's "default to 1420 if interface
	// has no override" semantic at the SQL layer.
	GetWGExitFullDetailsRow(ctx context.Context, peerID int) *sql.Row

	// HealthyOverlayProviderPeerRows returns *sql.Rows for the
	// auto-selection paths (round-robin, lowest-latency, geo). The
	// filter is strict: connected, healthy, has positive latency
	// reading, not dns_only. Pattern-D row-handoff: caller scans 8
	// columns into local UnifiedExitSelection vars.
	HealthyOverlayProviderPeerRows(ctx context.Context, agentID string) (*sql.Rows, error)

	// AllOverlayProviderPeersForUIRows returns *sql.Rows for the
	// UI-dropdown counterpart -- no health/connected/dns_only filter,
	// projects 10 columns (adds COALESCE(is_connected, false) +
	// COALESCE(dns_only, false) so the UI can render status badges).
	// Strict contract: never call from auto-selection paths.
	AllOverlayProviderPeersForUIRows(ctx context.Context, agentID string) (*sql.Rows, error)

	// HealthyOverlayProviderPeerByCountryRow returns *sql.Row for the
	// best (lowest-latency) healthy connected overlay-provider peer
	// matching a country code. Filters on connected + healthy +
	// COALESCE(provider_country_code, country_code) = $2. Returns
	// sql.ErrNoRows when no exit in that country exists, which the
	// caller translates to "fall through to next geo strategy".
	HealthyOverlayProviderPeerByCountryRow(ctx context.Context, agentID, countryCode string) *sql.Row

	// HealthyOverlayProviderPeersInRegionRows returns *sql.Rows for
	// the multi-row "healthy WG exits in a region" query, JOINed
	// against overlay_exit_regions via array-membership on
	// COALESCE(country_codes). Used by UnifiedRoutingEngine's
	// region-based round-robin path.
	HealthyOverlayProviderPeersInRegionRows(ctx context.Context, agentID, regionCode string) (*sql.Rows, error)

	// GetPeerLastSeenAndCountryAsText returns the same shape as
	// GetPeerLastSeenAndCountry but adds a ::text cast on
	// last_seen_ip. Used by UnifiedRoutingEngine's cross-protocol
	// country lookup path where the column-type-to-string conversion
	// is more defensive. Pure-move keeps the byte-distinct SQL string
	// rather than collapsing through a shared scan -- the cast is a
	// no-op for sql.NullString destinations but the SQL text differs.
	GetPeerLastSeenAndCountryAsText(ctx context.Context, peerID int) (sql.NullString, sql.NullString, error)

	// SetPeerClientCountryCode persists a fresh GeoIP-derived country
	// code onto wireguard_peers.client_country_code. Distinct from
	// SetPeerCountryCode (which writes the country_code column used by
	// the connect-enrollment registration-time stamp): this method
	// caches the most recent runtime GeoIP lookup for the cross-
	// protocol routing engine. The two columns serve different
	// purposes and must not be conflated.
	SetPeerClientCountryCode(ctx context.Context, peerID int, country string) error

	// UpsertPeerCrossProtocolRoutingRule upserts a peer_routing_rules
	// row for the WG-client side of UpdateRoutingRule. Two-pointer
	// shape (WG exit OR OV exit) -- the caller passes exactly one
	// non-nil exit-id pointer. Distinct from
	// UpsertPeerRoutingRuleWGExit/OVExit because the column list
	// includes protocol_preference and there's no exit_protocol
	// literal -- the column is determined at runtime by which
	// pointer is non-nil.
	UpsertPeerCrossProtocolRoutingRule(ctx context.Context, peerID int, wgExitID, ovpnExitID *int, policy, protocolPref string) error

	// GetPeerRoutingAssignmentRow returns *sql.Row for the WG-client
	// side of GetRoutingAssignment: a Pattern-D row-handoff that
	// scans into (peer_name, agent_id, routing_policy, exit_protocol,
	// exit_id, exit_name, namespace). Uses CASE expressions to project
	// which exit pointer is non-NULL and a corresponding LEFT JOIN to
	// the right detail table per protocol.
	GetPeerRoutingAssignmentRow(ctx context.Context, peerID int) *sql.Row

	// GetInterfaceDNS returns wireguard_interfaces.dns as sql.NullString
	// for the given interface id. Used by the rotation worker's
	// loadInterfacePushDNS helper to pin DNS through rotation cycles.
	// NULL or empty is treated as "no pinning" at the call site.
	GetInterfaceDNS(ctx context.Context, ifaceID int) (sql.NullString, error)

	// GetPeerNamespaceName returns the implicit
	// 'ns-' || peer_name string for a wireguard_peers row by id. Used
	// by the rotation worker when constructing agent commands that
	// reference the exit peer's network namespace. Computed at the SQL
	// layer (Postgres string concat) so the caller doesn't need to
	// fetch peer_name + concat separately.
	GetPeerNamespaceName(ctx context.Context, peerID int) (string, error)

	// PeersNeedingRoundRobinRotationRows returns *sql.Rows for the
	// rotation-due batch query (15 cols, LIMIT 10). The interval gate
	// fires when round_robin_last_rotation is NULL OR aged beyond the
	// per-rule round_robin_interval_seconds.
	PeersNeedingRoundRobinRotationRows(ctx context.Context) (*sql.Rows, error)

	// PeersNeedingLatencyOptimizationRows returns *sql.Rows for the
	// lowest-latency-policy rotation query (12 cols, LIMIT 20). No
	// time-based gate -- the worker checks every cycle whether a
	// better latency exit is available.
	PeersNeedingLatencyOptimizationRows(ctx context.Context) (*sql.Rows, error)

	// PeersNeedingGeoOptimizationRows returns *sql.Rows for the
	// geo_nearest-policy rotation query (16 cols, LIMIT 10). Same
	// interval gate as round-robin but with a 300s default
	// (COALESCE round_robin_interval_seconds, 300) since the geo
	// policy historically had no per-rule interval.
	PeersNeedingGeoOptimizationRows(ctx context.Context) (*sql.Rows, error)

	// BestHealthyExitForInterfaceNoDNSRow returns *sql.Row for the
	// "find the lowest-latency healthy exit on this interface that
	// is NOT dns_only" query used by optimizeLowestLatencyPeer.
	// Distinct from LowestLatencyHealthyExitForInterfaceRow because
	// of the additional COALESCE(p.dns_only, false) = false filter
	// -- pure-move preserves the byte-distinct SQL.
	BestHealthyExitForInterfaceNoDNSRow(ctx context.Context, providerInterfaceID int) *sql.Row

	// UpdateRoundRobinRotationState advances the peer_routing_rules
	// row's round_robin_current_index, refreshes
	// round_robin_last_rotation = NOW(), and writes the new
	// routing_provider_peer_id (3-column UPDATE). Distinct from
	// AdvanceRoundRobinRotation which sets only 2 columns -- the
	// rotation worker also writes the new exit pointer atomically
	// with the rotation stamp.
	UpdateRoundRobinRotationState(ctx context.Context, nextIndex, exitPeerID, ruleID int) error

	// SetRoutingRuleExitPeer writes routing_provider_peer_id +
	// updated_at = NOW() on a peer_routing_rules row by id. Used by
	// optimizeLowestLatencyPeer when the latency optimizer picks a
	// new exit but the policy is not round-robin (no index/rotation
	// stamp to update).
	SetRoutingRuleExitPeer(ctx context.Context, exitPeerID, ruleID int) error

	// InsertRotationEvent appends an audit row to routing_events for
	// the rotation worker's three event-types (round-robin /
	// lowest-latency / geo). The caller supplies the routingPolicy,
	// triggerType, and JSONB metadata. event_type is hard-coded to
	// 'rotation' since the rotation worker only emits rotations.
	InsertRotationEvent(ctx context.Context, agentID string, peerID, exitPeerID int, routingPolicy, triggerType, metadata string) error

	// GetPeerEndpointDetailsForHistoryRow returns *sql.Row scanning into
	// (peer_name, endpoint, COALESCE country, latency_ms) used by
	// logRotationEvent to populate overlay_endpoint_history. The
	// COALESCE chain on country surfaces provider override -> base
	// country -> empty string.
	GetPeerEndpointDetailsForHistoryRow(ctx context.Context, peerID int) *sql.Row

	// InsertOverlayEndpointHistoryClientReroute appends an audit row
	// to overlay_endpoint_history for the unified-client-exit-tracking
	// table. event_type is 'client_reroute', trigger_reason is
	// 'round_robin_rotation'. latency may be nil (for never-measured
	// exits).
	InsertOverlayEndpointHistoryClientReroute(ctx context.Context, peerID int, peerName string, exitPeerID int, exitPeerName, exitEndpoint, exitCountry, routingPolicy string, latencyMs interface{}, agentID string) error

	// AllHealthyExitsInRegionRows returns *sql.Rows for the
	// "all healthy exits in region, ordered by id" query used by the
	// rotation worker's getHealthyExitsInRegion. Distinct from
	// HealthyOverlayProviderPeersInRegionRows (which projects 8
	// columns and orders by latency); this 5-col variant orders by
	// peer.id ASC for deterministic round-robin rotation order.
	AllHealthyExitsInRegionRows(ctx context.Context, providerInterfaceID int, regionCode string) (*sql.Rows, error)

	// BestHealthyExitInCountryNoDNSRow returns *sql.Row for the
	// "best (lowest-latency) healthy non-dns_only exit on this
	// interface matching the given country" lookup used by
	// optimizeGeoPeer's first-try (same-country preference).
	BestHealthyExitInCountryNoDNSRow(ctx context.Context, providerInterfaceID int, countryCode string) *sql.Row

	// BestHealthyExitInRegionNoDNSRow returns *sql.Row for the
	// region-fallback lookup used by optimizeGeoPeer when no
	// same-country exit is available. Same dns_only filter as the
	// country variant; ORDER BY latency ASC NULLS LAST + LIMIT 1.
	BestHealthyExitInRegionNoDNSRow(ctx context.Context, providerInterfaceID int, regionCode string) *sql.Row

	// TouchRoutingRuleLastRotation refreshes
	// round_robin_last_rotation = NOW() on a peer_routing_rules row by
	// id, without touching the index or exit pointer. Used by the
	// rotation worker when it determines that no rotation is needed
	// (current exit is already best) but still wants to mark the
	// rule as "checked" so the next cycle doesn't immediately re-fire.
	TouchRoutingRuleLastRotation(ctx context.Context, ruleID int) error

	// SetRoutingRuleExitAndRotation writes a new exit pointer + a
	// fresh round_robin_last_rotation = NOW() stamp + updated_at.
	// Used by optimizeGeoPeer after a successful rotation. Distinct
	// from UpdateRoundRobinRotationState which also writes the
	// round_robin_current_index -- the geo policy doesn't advance an
	// index.
	SetRoutingRuleExitAndRotation(ctx context.Context, exitPeerID, ruleID int) error

	// ListTwinEntitiesByInterfaceRows returns *sql.Rows for the
	// per-interface entity enumeration used by twin_autosync.go's
	// listTwinEntities (wireguard/amneziawg branch). Three-column
	// projection: (id, peer_name, public_key). Public key is the
	// secondary match key (after peer_name) the matchTwinEntity
	// fallback uses. Excludes rows with pending_deletion=true to
	// avoid re-firing the delete on every reconcile while the async
	// two-phase delete is in flight.
	ListTwinEntitiesByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error)

	// GetInterfaceForEnrollmentRow returns *sql.Row with the 5-column
	// projection (agent_id, interface_name, COALESCE(address,''),
	// COALESCE(listen_port,51820), COALESCE(public_key,'')) used by
	// HandleConnectEnroll. Pattern-D row-handoff so the caller scans
	// directly into its local mixture of int + string vars.
	GetInterfaceForEnrollmentRow(ctx context.Context, interfaceID int) *sql.Row

	// InsertPeerForEnrollmentRow returns *sql.Row from
	// INSERT INTO wireguard_peers (...) RETURNING id used by
	// HandleConnectEnroll. Inserts the 9 peer columns:
	// interface_id, public_key, peer_name, preshared_key_encrypted,
	// allowed_ips, persistent_keepalive, peer_type,
	// private_key_encrypted, encryption_method (plus created_at
	// and updated_at set to NOW()). Pattern-D so the caller scans
	// the RETURNING id into its local peerID.
	InsertPeerForEnrollmentRow(ctx context.Context, interfaceID int, publicKey, peerName, presharedKeyEncrypted, allowedIPs string, persistentKeepalive int, peerType, privateKeyEncrypted, encryptionMethod string) *sql.Row

	// GetInterfaceAgentNameObfuscationRow returns (agent_id, interface_name,
	// COALESCE(obfuscation_enabled, false)) for a wireguard_interfaces row --
	// the HandleCreatePeer parent-interface lookup. Pattern-D row-handoff.
	// Distinct from GetInterfaceAgentAndName, which omits obfuscation_enabled.
	GetInterfaceAgentNameObfuscationRow(ctx context.Context, ifaceID int) *sql.Row

	// InsertPeerWithObfuscationRow inserts a wireguard_peers row INCLUDING the
	// obfuscation_overrides JSONB ($10::jsonb) and returns the RETURNING id
	// (Pattern-D). Distinct from InsertPeerForEnrollmentRow's 9-column form.
	// obfuscationOverrides is interface{} so the caller passes nil (SQL NULL,
	// "inherit parent") or the marshalled []byte. The encrypted key blobs are
	// opaque -- encryption happens in the handler, never here.
	InsertPeerWithObfuscationRow(ctx context.Context, interfaceID int, publicKey, peerName, presharedKeyEncrypted, allowedIPs string, persistentKeepalive int, peerType, privateKeyEncrypted, encryptionMethod string, obfuscationOverrides interface{}) *sql.Row

	// InsertClonedPeerRow inserts a fully-populated wireguard_peers row (20
	// columns) for the clone/move flow and returns the RETURNING id
	// (Pattern-D). 18 values variadic; the encrypted key blobs are opaque.
	// Distinct from the enrollment/create inserts, which carry fewer columns.
	InsertClonedPeerRow(ctx context.Context, args ...interface{}) *sql.Row

	// ClearPeerOverlayVethSubnet NULLs overlay_veth_subnet on a peer -- the
	// OverlaySubnetAllocator release path.
	ClearPeerOverlayVethSubnet(ctx context.Context, peerID int) error

	// GetPeerOverlayVethSubnetRow returns overlay_veth_subnet::text for a peer
	// (Pattern-D row-handoff; caller scans a sql.NullString).
	GetPeerOverlayVethSubnetRow(ctx context.Context, peerID int) *sql.Row

	// UpdatePeerEnrollmentMetadata sets connected_ip + last_seen_ip
	// + server_networks on a newly-enrolled peer row. SQL preserves
	// the COALESCE(NULLIF(...), col) pattern so a blank input does
	// not overwrite a previously-set value, matching the
	// enrollment-handler semantics.
	UpdatePeerEnrollmentMetadata(ctx context.Context, clientIP, serverNetworks string, peerID int) error

	// GetInterfaceObfuscationEnabled returns the single-column
	// COALESCE(obfuscation_enabled, false) bool. Distinct from
	// GetInterfaceObfuscationConfigRow which also returns the JSONB
	// obfuscation_config -- this 1-column variant is used by
	// HandleConnectEnroll's peer-add hot path where the JSONB isn't
	// needed and an extra hydration would be wasted bytes.
	GetInterfaceObfuscationEnabled(ctx context.Context, interfaceID int) (bool, error)

	// GetPeerForConnectWGConfigRow returns *sql.Row with the 6-column
	// projection (private_key_encrypted, preshared_key_encrypted,
	// allowed_ips, interface.public_key, interface.listen_port,
	// peer.server_networks) used by getConnectWireGuardConfig. Joins
	// wireguard_peers to wireguard_interfaces. Pattern-D row-handoff.
	GetPeerForConnectWGConfigRow(ctx context.Context, peerID int) *sql.Row

	// GetInterfaceObfuscationConfigRow returns *sql.Row with the
	// 2-column projection (COALESCE(obfuscation_enabled, false),
	// obfuscation_config) for resolveAWGObfuscationLines. The JSONB
	// column scans into []byte for downstream entities.AWG*
	// unmarshal. Pattern-D row-handoff so the caller distinguishes
	// "missing row" from "obfuscation off + empty config".
	GetInterfaceObfuscationConfigRow(ctx context.Context, interfaceID int) *sql.Row

	// GetPeerObfuscationOverridesRow returns *sql.Row with the
	// single-column JSONB obfuscation_overrides for
	// resolveAWGObfuscationLines. Pattern-D so the caller can
	// distinguish "no overrides set" (JSONB literal null) from
	// other failures.
	GetPeerObfuscationOverridesRow(ctx context.Context, peerID int) *sql.Row

	// GetPeerAgentAndInterfaceRow returns *sql.Row with the 2-column
	// projection (interface.agent_id, peer.interface_id) used by
	// HandleConnectGetConfig. Joins wireguard_peers to
	// wireguard_interfaces by interface_id. Pattern-D row-handoff.
	GetPeerAgentAndInterfaceRow(ctx context.Context, peerID int) *sql.Row

	// UpsertManualRoutingRuleWG inserts (or updates on conflict) a
	// peer_routing_rules row whose policy is 'manual' and whose
	// exit pointer is a WireGuard provider peer
	// (routing_provider_peer_id). On conflict the opposing
	// openvpn_exit_id is forced to NULL, preserving the schema-level
	// invariant that exactly one of the two exit-pointer columns is
	// set at a time.
	UpsertManualRoutingRuleWG(ctx context.Context, serverInterfaceID, peerID, providerPeerID int) error

	// UpsertManualRoutingRuleOpenVPN is the OpenVPN-exit twin of
	// UpsertManualRoutingRuleWG: writes openvpn_exit_id and forces
	// routing_provider_peer_id to NULL on conflict. The two methods
	// stay distinct rather than being parameterized because the
	// column-set difference IS the invariant -- collapsing them
	// would obscure which column carries the exit pointer.
	UpsertManualRoutingRuleOpenVPN(ctx context.Context, serverInterfaceID, peerID, openvpnExitID int) error

	// UpsertPolicyOnlyRoutingRule inserts (or updates on conflict)
	// a peer_routing_rules row whose policy is geo_nearest or
	// lowest_latency. These policies pick exits dynamically so the
	// exit-pointer columns are not written by this method. SQL
	// preserved verbatim including the policy parameter substitution.
	UpsertPolicyOnlyRoutingRule(ctx context.Context, serverInterfaceID, peerID int, policy string) error

	// UpsertRoundRobinFullRoutingRule inserts (or updates on
	// conflict) a peer_routing_rules row whose policy is
	// 'round_robin' with region + interval. On conflict the
	// round_robin_current_index is reset to 0 to start a fresh
	// rotation. Distinct from UpsertRoundRobinRoutingRule
	// (which uses different column-set semantics in a different
	// handler path).
	UpsertRoundRobinFullRoutingRule(ctx context.Context, serverInterfaceID, peerID int, region string, intervalSeconds int) error

	// GetRoutingAssignmentFullRow returns *sql.Row with the 5-col
	// projection (routing_policy, COALESCE(routing_provider_peer_id, 0),
	// COALESCE(openvpn_exit_id, 0), COALESCE(round_robin_region, ''),
	// COALESCE(round_robin_interval_seconds, 0)) used by
	// HandleGetUnifiedRoutingAssignment to render the current
	// assignment to the UI. Pattern-D row-handoff.
	GetRoutingAssignmentFullRow(ctx context.Context, peerID int) *sql.Row

	// GetRoutingRulePolicyAndExitsRow returns *sql.Row with the
	// 3-col projection (routing_policy,
	// COALESCE(routing_provider_peer_id, 0), COALESCE(openvpn_exit_id, 0))
	// formerly used by HandleApplyUnifiedRouting to decide whether to honor
	// a manual selection or fall back to dynamic policy resolution. That
	// endpoint was removed (it reported "applied": true for an agent message
	// nothing handled), so this has no production caller; it is retained
	// rather than deleted. Pattern-D row-handoff.
	GetRoutingRulePolicyAndExitsRow(ctx context.Context, peerID int) *sql.Row

	// GetAgentIDByPeerID returns the agent_id of the interface that
	// owns a given peer via JOIN. Typed string return. Shared
	// across getAgentIDForPeer + getAgentIDForClient's WG branch
	// in unified_routing_api.go.
	GetAgentIDByPeerID(ctx context.Context, peerID int) (string, error)

	// GetAgentIDAndAllowedIPsByPeerID returns (agent_id,
	// COALESCE(allowed_ips, '')) in one round-trip for the WG
	// branch of getClientDetailsForRouting. Distinct from
	// GetAgentIDByPeerID because the trailing allowed_ips column
	// matters here.
	GetAgentIDAndAllowedIPsByPeerID(ctx context.Context, peerID int) (string, string, error)

	// UpdateRoutingPolicyByPeerID writes the 4-column policy update
	// (routing_policy, protocol_preference, round_robin_region,
	// round_robin_interval_seconds) onto an enabled WG peer's
	// routing rule. Used by HandleCrossProtocolUpdatePolicy WG
	// branch. Returns rowsAffected so the caller can detect
	// "no rule found" and report 404.
	UpdateRoutingPolicyByPeerID(ctx context.Context, policy, protocolPref string, region, intervalSeconds interface{}, peerID int) (int64, error)

	// GetInterfaceRoleByNameAndAgent returns the single-column
	// interface_role for an agent + interface_name pair. Used by
	// websocket_peer_connected_handler.go's
	// syncBypassTableIfRoutingInterface to decide whether the
	// peer-connect event triggers a bypass-table sync.
	GetInterfaceRoleByNameAndAgent(ctx context.Context, interfaceName, agentID string) (string, error)

	// GetPeerForAutoRoutingRow returns *sql.Row with the 3-col
	// projection (peer.id, peer.interface_id, peer.peer_name) for
	// the auto-routing handler's lookup-by-(interface_name,
	// agent_id, public_key). Pattern-D row-handoff so the caller
	// can distinguish sql.ErrNoRows ("peer not yet provisioned --
	// skip silently") from other failures.
	GetPeerForAutoRoutingRow(ctx context.Context, interfaceName, agentID, peerPublicKey string) *sql.Row

	// UpdatePeerLastSeenIP updates wireguard_peers.last_seen_ip
	// and touches updated_at. Used by the peer-connect auto-
	// routing flow to refresh the endpoint trace on every peer-
	// connected event.
	UpdatePeerLastSeenIP(ctx context.Context, endpointIP string, peerID int) error

	// GetRoutingPolicyAndProviderRow returns *sql.Row with the
	// 2-col projection (peer_routing_rules.routing_policy,
	// wireguard_interfaces.overlay_provider_interface_id) for the
	// auto-routing policy lookup. Pattern-D row-handoff so the
	// caller can branch on sql.ErrNoRows ("no rule -- consider
	// auto-creating one") vs other failures.
	GetRoutingPolicyAndProviderRow(ctx context.Context, peerID int) *sql.Row

	// GetRoutingProviderPeerIDByPeer returns the single-column
	// routing_provider_peer_id from peer_routing_rules for an
	// enabled rule on a given peer. Used by both manual and
	// round-robin paths in the auto-routing handler (byte-
	// identical SQL; consolidated onto one method).
	GetRoutingProviderPeerIDByPeer(ctx context.Context, peerID int) (int, error)

	// UpdateRoutingProviderByPeer writes routing_provider_peer_id +
	// updated_at onto an enabled peer_routing_rules row. Distinct
	// from SetRoutingRuleExitPeer (which writes by rule_id) because
	// this variant writes by peer_id -- the caller doesn't have the
	// rule_id at the point of write.
	UpdateRoutingProviderByPeer(ctx context.Context, exitPeerID, peerID int) error

	// InsertWireGuardAutoRoutingEvent appends an audit row to
	// routing_events for the WireGuard auto-routing handler. SQL
	// preserved verbatim including event_type='wireguard_routing'
	// (parameterized so callers can subclassify) and
	// trigger_type='peer_connected'. Distinct from
	// InsertRotationEvent which uses event_type='rotation' and
	// stores JSONB metadata instead of a client_ip text column --
	// the schemas overlap but the columns written are different,
	// so the methods stay distinct.
	InsertWireGuardAutoRoutingEvent(ctx context.Context, agentID, eventType string, peerID, exitPeerID int, routingPolicy, triggerType, clientIP string) error

	// GetInterfaceForAutoRoutingRow returns *sql.Row with the
	// 3-col projection (interface_role,
	// COALESCE(overlay_routing_policy, 'lowest_latency'),
	// overlay_provider_interface_id) used by
	// autoCreateWireGuardRoutingRule. Pattern-D row-handoff.
	GetInterfaceForAutoRoutingRow(ctx context.Context, interfaceID int) *sql.Row

	// UpsertWGRoutingRuleOpenVPNExit migrated INSERT...ON CONFLICT
	// from the auto-create branch where the WG client peer's chosen
	// exit is OpenVPN. Writes openvpn_exit_id, forces
	// routing_provider_peer_id to NULL; client_protocol='wireguard',
	// exit_protocol='openvpn'.
	UpsertWGRoutingRuleOpenVPNExit(ctx context.Context, serverInterfaceID, peerID, openvpnExitID int, policy string) error

	// UpsertWGRoutingRuleWGExit migrated INSERT...ON CONFLICT from
	// the auto-create branch where the WG client peer's chosen
	// exit is also WG. Writes routing_provider_peer_id, forces
	// openvpn_exit_id to NULL; client_protocol='wireguard',
	// exit_protocol='wireguard'. Distinct from
	// UpsertManualRoutingRuleWG because that method writes
	// routing_policy='manual' and doesn't touch client_protocol
	// or exit_protocol.
	UpsertWGRoutingRuleWGExit(ctx context.Context, serverInterfaceID, peerID, providerPeerID int, policy string) error

	// GetClientNetworkByPeerIDRow returns *sql.Row with the
	// single-col COALESCE(wg_interface_ip, SPLIT_PART(allowed_ips,
	// ',', 1)) projection for a WG peer. Used by
	// triggerCrossProtocolRoutingForWGPeer. Pattern-D row-handoff.
	GetClientNetworkByPeerIDRow(ctx context.Context, peerID int) *sql.Row

	// InsertWireGuardClonePeerRow returns *sql.Row from
	// INSERT INTO wireguard_peers (...) RETURNING id used by
	// peer_clone_move_service.go's executePeerCloneMove. The 21-col
	// INSERT carries every peer attribute the clone path copies
	// verbatim (or re-encrypted, in the cross-agent case). SQL
	// preserved verbatim including the dual CURRENT_TIMESTAMP
	// stamps on created_at + updated_at.
	//
	// routing_policy, dns_only and expires_at joined the bind list when
	// the clone path learned to carry them (a clone under a twin with
	// autosync disabled is never reconciled, so it must be born correct).
	// routingPolicy / expiresAt are interface{} so the caller can bind SQL
	// NULL rather than an empty sentinel. This declaration must track
	// WireGuardSQL.InsertWireGuardClonePeerRow exactly, or *WireGuardSQL
	// stops satisfying this interface.
	InsertWireGuardClonePeerRow(ctx context.Context, interfaceID int, publicKey, peerName, privateKeyEncrypted, presharedKeyEncrypted, encryptionMethod, endpoint, allowedIPs string, persistentKeepalive int, peerType, userID interface{}, countryCode, wgInterfaceIP, peerNetworks, serverNetworks, networkNamespace string, overlayAutostart bool, obfuscationOverrides, routingPolicy interface{}, dnsOnly bool, expiresAt interface{}) *sql.Row

	// GetInterfaceForCloneTargetRow returns *sql.Row with the 5-col
	// projection (id, interface_name, agent_id,
	// COALESCE(address, ''), COALESCE(interface_role, 'server'))
	// for the WG branch of loadTargetInterface. Distinct from
	// existing GetInterfaceXxx methods because this projection is
	// used by the cross-protocol dispatch -- the WG/OpenVPN/IPSec
	// variants share the row shape via COALESCE on missing columns.
	GetInterfaceForCloneTargetRow(ctx context.Context, interfaceID int) *sql.Row

	// GetSourcePeerForCloneRow returns *sql.Row with the 21-col
	// projection used by loadSourcePeer. Joins wireguard_peers to
	// wireguard_interfaces for the interface_name + agent_id.
	// Pattern-D row-handoff so the caller scans into a struct that
	// mixes int/string/bool/NullString receivers.
	GetSourcePeerForCloneRow(ctx context.Context, peerID int) *sql.Row

	// ListPeerAllowedIPsByInterfaceRows returns *sql.Rows with the
	// single-column allowed_ips text projection for an interface,
	// filtered to non-NULL non-empty values. Used by collectUsedIPs
	// to assemble the v4/v6 used-IP maps.
	ListPeerAllowedIPsByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error)

	// CopyPeerBypassNetworksToClone migrates source peer's
	// peer_bypass_networks rows to a cloned peer using INSERT...
	// SELECT with ON CONFLICT (peer_id, network) DO NOTHING. Returns
	// rowsAffected so the caller can log the copy count.
	CopyPeerBypassNetworksToClone(ctx context.Context, newPeerID, srcPeerID int) (int64, error)

	// GetSourcePeerRoutingRuleRow returns *sql.Row with the 6-col
	// projection (routing_policy, round_robin_region,
	// round_robin_interval_seconds, client_protocol, exit_protocol,
	// protocol_preference) for an enabled peer_routing_rules row.
	// Used by copyPeerRelatedData to read the source rule before
	// upserting it onto the clone.
	GetSourcePeerRoutingRuleRow(ctx context.Context, peerID int) *sql.Row

	// UpsertCopyOfPeerRoutingRule migrates a source peer's routing
	// rule attributes onto a cloned peer with the same ON CONFLICT
	// partial-unique-index predicate as the manual / round-robin
	// UPSERTs. Distinct from those methods because this carries
	// client_protocol + exit_protocol + protocol_preference
	// columns from the source rule.
	UpsertCopyOfPeerRoutingRule(ctx context.Context, targetInterfaceID, newPeerID int, routingPolicy, roundRobinRegion string, roundRobinInterval int, clientProtocol, exitProtocol, protocolPreference string) error

	// ExistsConnectClientCredentialsByPeer returns true if a
	// connect_client_credentials row exists for the given peer_id.
	// Used by copyPeerRelatedData to gate the credential copy.
	ExistsConnectClientCredentialsByPeer(ctx context.Context, peerID int) (bool, error)

	// CopyConnectClientCredentials migrates a source peer's
	// connect_client_credentials row to a cloned peer using
	// INSERT...SELECT. The new jwt_secret is supplied by the caller
	// (32-byte random hex) so the clone has a fresh credential;
	// hostname/os/arch/enrolled_via columns are copied verbatim
	// from the source. ON CONFLICT (peer_id) DO NOTHING.
	CopyConnectClientCredentials(ctx context.Context, newPeerID, srcPeerID int, newJWTSecret string) error

	// GetPeerForNamespaceActivationRow returns *sql.Row with the
	// 12-col projection used by ActivatePeerNamespace. Joins
	// wireguard_peers to wireguard_interfaces for interface-level
	// dns + mtu defaults. The COALESCE chain on private_key_encrypted
	// is the source's "peer's key first, fall back to interface key"
	// pattern preserved verbatim; same for provider_country_code +
	// persistent_keepalive defaults.
	GetPeerForNamespaceActivationRow(ctx context.Context, peerID, interfaceID int) *sql.Row

	// SetPeerNamespaceActive marks an overlay-provider peer as
	// active in a given namespace. Used by ActivatePeerNamespace
	// after the agent confirms the namespace creation + WireGuard
	// start.
	SetPeerNamespaceActive(ctx context.Context, namespace string, peerID int) error

	// ClearPeerNamespaceInactive marks a previously-active peer
	// as inactive and clears the namespace pointer. Used by
	// DeactivatePeerNamespace.
	ClearPeerNamespaceInactive(ctx context.Context, peerID int) error

	// ListRoutingInterfacesByProviderPeerRows returns *sql.Rows
	// with the single-col interface_name projection for the
	// DISTINCT set of server interfaces routing through a given
	// provider peer. Used by getRoutingInterfaces.
	ListRoutingInterfacesByProviderPeerRows(ctx context.Context, providerPeerID int) (*sql.Rows, error)

	// ListActiveOverlayProviderNamespacesRows returns *sql.Rows
	// with the single-col network_namespace projection for all
	// active overlay-provider peers. Used by
	// ListActiveNamespacesFromDB.
	ListActiveOverlayProviderNamespacesRows(ctx context.Context) (*sql.Rows, error)

	// CleanupOrphanedNamespacesForUnhealthyPeers clears the
	// network_namespace column for any peer whose health_status is
	// not 'healthy' but still carries a non-NULL namespace pointer.
	// Used by CleanupOrphanedNamespaces. Agent-side cleanup happens
	// separately via the namespace-delete WS command.
	CleanupOrphanedNamespacesForUnhealthyPeers(ctx context.Context) error

	// ListOverlayPeersWithActiveNamespaceByAgentRows returns
	// *sql.Rows with the 3-col (id, peer_name, network_namespace)
	// projection for overlay-provider peers on a given agent that
	// have an active namespace. Used by SyncOverlayPeerStatus.
	ListOverlayPeersWithActiveNamespaceByAgentRows(ctx context.Context, agentID string) (*sql.Rows, error)

	// TouchPeerLastHandshake refreshes wireguard_peers.last_handshake
	// = NOW() for a given peer. Used by SyncOverlayPeerStatus when
	// the agent reports the namespace's WG interface is up.
	// DirectHealthChecker owns is_connected / health_status so this
	// method deliberately does NOT touch those columns.
	TouchPeerLastHandshake(ctx context.Context, peerID int) error

	// ---- peers_api.go (Phase 2.27) ----

	// ListPeersWithDetailsRows returns *sql.Rows with the full
	// 31-col peers-list projection used by HandleGetPeers: peer +
	// interface columns plus a LEFT JOIN LATERAL onto
	// peer_traffic_metrics for the latest handshake / rx / tx, with
	// the documented is_connected/last_handshake COALESCE fallbacks.
	// Pattern-D row-handoff.
	ListPeersWithDetailsRows(ctx context.Context) (*sql.Rows, error)

	// GetPeerWithDetailsRow returns *sql.Row with the single-peer
	// variant of the HandleGetPeers projection (adds
	// obfuscation_overrides, drops the interface_status/mtu columns
	// the list needs) used by HandleGetPeer. Same LEFT JOIN LATERAL
	// traffic-metrics subquery. Pattern-D row-handoff.
	GetPeerWithDetailsRow(ctx context.Context, peerID int) *sql.Row

	// GetPeerTypeNameAndIPRow returns *sql.Row with
	// (peer_type, peer_name, wg_interface_ip) for a peer. Used by
	// HandleUpdatePeer to enforce the vpn_exit rename-block and
	// preserve the tunnel wg_interface_ip. Pattern-D row-handoff.
	GetPeerTypeNameAndIPRow(ctx context.Context, peerID int) *sql.Row

	// UpdatePeerMetadataWithExpiry writes the 11-column metadata
	// update INCLUDING expires_at. Used by HandleUpdatePeer when the
	// request clears or sets expiry. Keys (public_key,
	// preshared_key) are deliberately never touched. Returns
	// sql.Result for the RowsAffected 404 check.
	UpdatePeerMetadataWithExpiry(ctx context.Context, peerName, peerType, allowedIPs string, wgInterfaceIP interface{}, peerNetworks, serverNetworks, endpoint interface{}, persistentKeepalive int, userID, expiresAt, updatedAt interface{}, peerID int) (sql.Result, error)

	// UpdatePeerMetadataNoExpiry is the expiry-preserving twin of
	// UpdatePeerMetadataWithExpiry: same SET clause minus the
	// expires_at column, so an update that doesn't touch expiry
	// leaves the stored value intact. Distinct method because the
	// column set (and therefore the SQL) differs.
	UpdatePeerMetadataNoExpiry(ctx context.Context, peerName, peerType, allowedIPs string, wgInterfaceIP interface{}, peerNetworks, serverNetworks, endpoint interface{}, persistentKeepalive int, userID, updatedAt interface{}, peerID int) (sql.Result, error)

	// IsParentInterfaceObfuscationEnabled returns the parent
	// interface's COALESCE(obfuscation_enabled, false) for a peer,
	// via JOIN. Used by HandleUpdatePeer's API-level guard that
	// rejects setting obfuscation_overrides on a vanilla-WG peer.
	IsParentInterfaceObfuscationEnabled(ctx context.Context, peerID int) (bool, error)

	// GetPeerForDeleteRow returns *sql.Row with the 9-col delete-
	// path projection (public_key, in_config_file, pending_deletion,
	// interface id/name/agent_id, interface_role, network_namespace,
	// peer_name) used by HandleDeletePeer. Pattern-D row-handoff.
	GetPeerForDeleteRow(ctx context.Context, peerID int) *sql.Row

	// MarkPeerPendingDeletionInactive sets pending_deletion=true +
	// is_active=false (phase-1 soft delete for overlay-provider
	// peers). Distinct from MarkPeerPendingDeletionNotInConfig --
	// the second column written differs (is_active vs
	// in_config_file) by peer kind.
	MarkPeerPendingDeletionInactive(ctx context.Context, peerID int) error

	// RevertPeerPendingDeletionActive reverses
	// MarkPeerPendingDeletionInactive (pending_deletion=false,
	// is_active=true) when the agent is offline / the command send
	// fails. Covers two byte-identical revert sites in
	// HandleDeletePeer's overlay-provider branch.
	RevertPeerPendingDeletionActive(ctx context.Context, peerID int) error

	// MarkPeerPendingDeletionNotInConfig sets pending_deletion=true +
	// in_config_file=false (phase-1 soft delete for regular peers).
	MarkPeerPendingDeletionNotInConfig(ctx context.Context, peerID int) error

	// RevertPeerPendingDeletionInConfig reverses
	// MarkPeerPendingDeletionNotInConfig (pending_deletion=false,
	// in_config_file=true). Covers two byte-identical revert sites
	// in HandleDeletePeer's regular-peer branch.
	RevertPeerPendingDeletionInConfig(ctx context.Context, peerID int) error

	// --- peer rename flow (peers_rename_api.go) ---

	// GetPeerRenameDetailsRow returns (peer_name, peer_type, interface_id,
	// agent_id, network_namespace) for the rename pre-checks (Pattern-D).
	GetPeerRenameDetailsRow(ctx context.Context, peerID int) *sql.Row
	// FindPeerIDByNameRow returns the id of a peer with a given name, for
	// the rename name-collision check (Pattern-D; ErrNoRows => name free).
	FindPeerIDByNameRow(ctx context.Context, peerName string) *sql.Row
	// MarkPeerPendingRename sets pending_rename=true + is_active=false
	// (phase-1 of the two-phase rename). The revert is the existing
	// RevertPeerPendingRename.
	MarkPeerPendingRename(ctx context.Context, peerID int) error

	// --- role/mode detection + backfill (interfaces_role_mode_api.go) ---

	// GetInterfaceRoleModeDetailsRow returns (agent_id, interface_name,
	// listen_port) for mode detection (Pattern-D). interfaceID is the
	// raw path-var string ($1 is cast by Postgres).
	GetInterfaceRoleModeDetailsRow(ctx context.Context, interfaceID string) *sql.Row
	// ListInterfacesMissingRoleModeRows returns interfaces lacking a role or
	// mode, for the backfill job (Pattern-D). (The per-interface peer-
	// endpoint count reuses CountPeersWithEndpointRow.)
	ListInterfacesMissingRoleModeRows(ctx context.Context) (*sql.Rows, error)
	// SetInterfaceRoleMode writes the detected interface_role + interface_mode.
	SetInterfaceRoleMode(ctx context.Context, role, mode string, interfaceID int) error
}
