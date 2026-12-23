package repository

import (
	"context"
	"database/sql"
)

// OpenVPNRepository abstracts SQL access against the OpenVPN subsystem
// tables: openvpn_interfaces (31 source files in cmd/gateway), openvpn_peers,
// openvpn_pools, openvpn_ca_pool.
//
// Phase 2.5 owns this migration. The OpenVPN code path has fewer load-
// bearing fixes than IPSec but the CA / cert handling overlaps with the
// agent-signing key paths -- handle credentials through key_material.go
// (see feedback_key_material_tolerant_accessor).
//
// Note: cmd/gateway/openvpn_interfaces_repository.go and
// openvpn_clients_repository.go predate the Phase 2 refactor and already
// follow a per-handler repository pattern. They are NOT moved here in
// Phase 2 because they would require a larger restructure than the
// pure-move rule allows; Phase 3 service-layer extraction is the natural
// time to consolidate. Phase 2 migrates only inline SQL in OTHER files.
type OpenVPNRepository interface {
	// SetInterfaceStatus updates openvpn_interfaces.status. Used by the
	// migration service to mark interfaces 'active' after a successful
	// deploy. Mirrors the WireGuardRepository signature; updated_at is
	// NOT touched (matching the source site).
	SetInterfaceStatus(ctx context.Context, ifaceID int, status string) error

	// DeleteInterface removes an openvpn_interfaces row. Used by the
	// migration service's rollback paths.
	DeleteInterface(ctx context.Context, ifaceID int) error

	// BackfillServerNetwork sets server_network on the matching
	// (agent_id, interface_name) row IFF the column is currently NULL or
	// empty. Returns rows-affected so the caller can detect a hit.
	// Used by openvpn_network_backfill.go's stale-row repair pass.
	BackfillServerNetwork(ctx context.Context, value, agentID, interfaceName string) (int64, error)

	// BackfillServerNetworkIPv6 is the IPv6 analog of BackfillServerNetwork.
	BackfillServerNetworkIPv6(ctx context.Context, value, agentID, interfaceName string) (int64, error)

	// GetClientUserID returns COALESCE(user_id, '') from openvpn_clients.
	// Used by user-self-service config download to verify ownership.
	GetClientUserID(ctx context.Context, clientID int) (string, error)

	// GetInterfaceName returns openvpn_interfaces.interface_name. Used by
	// the migration-service stop/delete protocol switch.
	GetInterfaceName(ctx context.Context, ifaceID int) (string, error)

	// GetClientInterfaceID returns openvpn_clients.interface_id. Used by
	// multiple overlay routing handlers and the twin-repo helper.
	GetClientInterfaceID(ctx context.Context, clientID int) (int, error)

	// GetInterfaceAgentID returns openvpn_interfaces.agent_id. Used by
	// the migration service to resolve source agent during clone.
	GetInterfaceAgentID(ctx context.Context, ifaceID int) (string, error)

	// DeleteClient removes an openvpn_clients row by id.
	DeleteClient(ctx context.Context, clientID int) error

	// DeleteClientRoutingRules clears peer_routing_rules rows that point
	// at the given OpenVPN client. WireGuard's counterpart uses peer_id
	// and lives on WireGuardRepository.DeletePeerRoutingRules. Fire-and-
	// forget at the call site (failures are non-fatal in the cascade).
	DeleteClientRoutingRules(ctx context.Context, clientID int) error

	// DeleteClientsByInterfaceID removes every openvpn_clients row that
	// references the given interface. Paired with DeleteInterface at the
	// unified-interface-delete handler in cmd/gateway/
	// unified_vpn_interface_handlers.go. IPSec sibling is
	// IPSecRepository.DeleteConnectionsByInterfaceID -- same shape on a
	// different table.
	DeleteClientsByInterfaceID(ctx context.Context, ifaceID int) error

	// CountClientsByNameOnInterface returns the number of openvpn_clients
	// rows on the given interface that hold the given client_name. Used
	// by the peer-clone-move path to reject a clone if the target
	// interface already has a client with that name. Parallel shape to
	// WireGuardRepository.CountPeersByPublicKeyOnInterface and
	// IPSecRepository.CountConnectionsByNameOnInterface.
	CountClientsByNameOnInterface(ctx context.Context, ifaceID int, clientName string) (int, error)

	// CountOverlayClientsByID counts openvpn_clients with the given id
	// whose parent interface has interface_role = 'overlay_clients'.
	// Used by DetectClientType for the overlay-shield branch.
	CountOverlayClientsByID(ctx context.Context, id int) (int, error)

	// CountClientsByID counts openvpn_clients rows with the given id
	// (0 or 1 in practice -- id is the primary key). Used by
	// DetectClientType's fallback branch for non-overlay clients.
	CountClientsByID(ctx context.Context, id int) (int, error)

	// CountActiveClientsByInterface counts the non-revoked openvpn_clients on
	// an interface -- the "clients_updated" figure returned after a config
	// regeneration.
	CountActiveClientsByInterface(ctx context.Context, ifaceID int) (int, error)

	// GetInterfaceServerNetworkIPv6 returns COALESCE(server_network_ipv6, '')
	// for an openvpn_interfaces row -- the CCD IPv6 push source.
	GetInterfaceServerNetworkIPv6(ctx context.Context, ifaceID int) (string, error)

	// UpsertInterfaceFromSync inserts-or-updates an openvpn_interfaces row from
	// an agent config-sync push (24 values variadic, including the pq.Array
	// DNS/routes the caller builds). ON CONFLICT (agent_id, interface_name).
	UpsertInterfaceFromSync(ctx context.Context, args ...interface{}) error

	// GetClientLastSeenAndCountry returns split_part(real_address, '/', 1)
	// and the empty-string country pad for an openvpn_clients row.
	// Used by the overlay-routing manager's getClientCountry helper as
	// the second fallback in the WG -> OpenVPN -> IPSec chain. The
	// shape mirrors WireGuardRepository.GetPeerLastSeenAndCountry so the
	// caller can scan into the same sql.NullString pair.
	GetClientLastSeenAndCountry(ctx context.Context, clientID int) (sql.NullString, sql.NullString, error)

	// ClientBypassNetworksByTypeRows returns *sql.Rows for the
	// peer_bypass_networks OpenVPN-keyed branch (openvpn_client_id
	// column). Pattern-D row-handoff: caller scans (network, enabled,
	// COALESCE(network_type, 'bypass')). Same priority DESC, network
	// ASC ordering as the WG sibling.
	ClientBypassNetworksByTypeRows(ctx context.Context, clientID int, networkType string) (*sql.Rows, error)

	// InsertClientBypassNetwork creates a peer_bypass_networks row
	// keyed on openvpn_client_id (the OpenVPN branch). ON CONFLICT
	// uses the partial unique with WHERE openvpn_client_id IS NOT NULL.
	InsertClientBypassNetwork(ctx context.Context, clientID int, network, networkType string) error

	// DeleteClientBypassNetwork removes a peer_bypass_networks row
	// keyed on (openvpn_client_id, network, network_type).
	// Returns sql.Result so the caller can check RowsAffected.
	DeleteClientBypassNetwork(ctx context.Context, clientID int, network, networkType string) (sql.Result, error)

	// ClientExists returns true iff an openvpn_clients row with the
	// given id exists. Mirrors WireGuardRepository.PeerExists --
	// COUNT(*) on the primary-key index, which Postgres optimizes to
	// the same plan as SELECT EXISTS(SELECT 1 ...) so call sites that
	// used the EXISTS form can switch to this method without runtime
	// difference.
	ClientExists(ctx context.Context, clientID int) (bool, error)

	// GetClientProviderInterfaceID returns the
	// openvpn_interfaces.overlay_provider_interface_id of the parent
	// interface of the given client. The original SELECT filters out
	// rows with NULL overlay_provider_interface_id so the caller can
	// branch on the returned value > 0 to decide whether to override
	// a user-supplied provider interface.
	GetClientProviderInterfaceID(ctx context.Context, clientID int) (int, error)

	// UpsertClientRoutingRuleWGExit upserts a peer_routing_rules row
	// for "OpenVPN client targeting a WireGuard exit". The partial-
	// unique conflict target is (openvpn_client_id) WHERE
	// openvpn_client_id IS NOT NULL AND enabled = true. Writes
	// routing_provider_peer_id and clears openvpn_exit_id on update.
	UpsertClientRoutingRuleWGExit(ctx context.Context, serverInterfaceID, clientID, exitPeerID int, policy string) error

	// UpsertClientRoutingRuleOVExit mirrors
	// UpsertClientRoutingRuleWGExit but for "OpenVPN client targeting
	// an OpenVPN exit": writes openvpn_exit_id and clears
	// routing_provider_peer_id. Same partial-unique conflict target.
	UpsertClientRoutingRuleOVExit(ctx context.Context, serverInterfaceID, clientID, exitOpenVPNID int, policy string) error

	// GetClientBypassUpdateDetailsRow returns *sql.Row for
	// (agent_id, interface_name, host(virtual_address)::text) used by
	// triggerPeerBypassNetworkUpdate's OpenVPN branch. The
	// host()::text cast strips the CIDR mask off virtual_address so
	// the destination is a plain IP string -- COALESCE-wrapped with
	// '' to give the caller a non-NULL default for empty
	// virtual_address rows.
	GetClientBypassUpdateDetailsRow(ctx context.Context, clientID int) *sql.Row

	// GetClientCCDDetailsRow returns *sql.Row with the 10-column lookup
	// used by triggerExcludedNetworkCCDUpdate to assemble a CCD agent
	// command payload: client_name, interface_name, agent_id,
	// assigned_ip, persistent_tunnel, interface_id, interface_role, the stored
	// IPv6 address, the interface's server network, and whether the client's
	// access has expired.
	// Pattern-D row-handoff.
	GetClientCCDDetailsRow(ctx context.Context, clientID int) *sql.Row

	// GetClientPushRoutesAndIroute returns the comma-joined push_routes
	// and iroute arrays for an openvpn_clients row. SQL preserves the
	// array_to_string transform so the caller can build the CCD
	// "push route" directives without dealing with pq.Array unmarshal.
	GetClientPushRoutesAndIroute(ctx context.Context, clientID int) (sql.NullString, sql.NullString, error)

	// GetInterfacePushDNS returns the comma-joined push_dns array for
	// an openvpn_interfaces row. Used by triggerExcludedNetworkCCDUpdate
	// to derive the CCD's pushed DNS list.
	GetInterfacePushDNS(ctx context.Context, ifaceID int) (sql.NullString, error)

	// GetInterfacePushRoutes returns the comma-joined push_routes
	// array for an openvpn_interfaces row. Used by the
	// overlay_clients-role CCD fallback that pushes interface-level
	// routes when the per-client push_routes is empty.
	GetInterfacePushRoutes(ctx context.Context, ifaceID int) (sql.NullString, error)

	// GetOverlayExitDetailsRow returns *sql.Row for an OpenVPN overlay
	// exit (exit_name, network_namespace, veth_subnet). Used by
	// setupIPSecRoutingViaOpenVPNExit.
	GetOverlayExitDetailsRow(ctx context.Context, exitID int) *sql.Row

	// GetOverlayExitFullDetailsRow returns *sql.Row for the 13-col
	// scan used by UnifiedRoutingEngine.getOpenVPNExitDetails:
	// id, exit_name, country_code, city, latency_ms, is_active,
	// health_status, provider_id, namespace, veth_host, veth_namespace,
	// veth_subnet, tunnel_ip.
	GetOverlayExitFullDetailsRow(ctx context.Context, exitID int) *sql.Row

	// HealthyOverlayExitsRows returns *sql.Rows for the strict
	// "healthy or degraded + active + enabled + non-dns_only" OpenVPN
	// overlay-exit list, JOINed to openvpn_overlay_providers and
	// ORDERed by latency NULLS LAST. Used by auto-selection paths.
	HealthyOverlayExitsRows(ctx context.Context, agentID string) (*sql.Rows, error)

	// AllOverlayExitsForUIRows returns *sql.Rows for every overlay
	// exit on an agent (no health filter), projecting 14 columns with
	// COALESCE on is_active and dns_only for UI status rendering.
	// Strict contract: must NOT be called from auto-selection paths.
	AllOverlayExitsForUIRows(ctx context.Context, agentID string) (*sql.Rows, error)

	// HealthyOverlayExitByCountryRow returns *sql.Row for the best
	// (lowest-latency) healthy active enabled OpenVPN overlay exit
	// matching a country code. Returns sql.ErrNoRows when no exit in
	// that country exists.
	HealthyOverlayExitByCountryRow(ctx context.Context, agentID, countryCode string) *sql.Row

	// HealthyOverlayExitsInRegionRows returns *sql.Rows for the
	// multi-row "healthy OV exits in a region" query, JOINed to
	// overlay_exit_regions via array-membership.
	HealthyOverlayExitsInRegionRows(ctx context.Context, agentID, regionCode string) (*sql.Rows, error)

	// GetClientLastSeenAndCountryFromOverlay returns the per-client
	// (split_part(real_address::text), COALESCE(overlay_country_code,
	// '')) pair for cross-protocol country lookup. Distinct from
	// GetClientLastSeenAndCountry which returns the empty-string
	// country pad -- this method LEFT JOINs to
	// openvpn_overlay_client_peers so it can pick up a stored country
	// when one exists.
	GetClientLastSeenAndCountryFromOverlay(ctx context.Context, clientID int) (sql.NullString, sql.NullString, error)

	// GetManualExitFromClientRoutingRuleRow returns *sql.Row for the
	// COALESCE-and-CASE manual-exit discriminator on
	// peer_routing_rules keyed on openvpn_client_id. OV-side sibling
	// of WireGuardRepository.GetManualExitFromRoutingRuleRow with
	// distinct WHERE clause (openvpn_client_id + client_protocol =
	// 'openvpn').
	GetManualExitFromClientRoutingRuleRow(ctx context.Context, clientID int) *sql.Row

	// GetClientLastSeenAndCountryWithStored returns the
	// (split_part(real_address::text), client_country_code) pair from
	// openvpn_clients directly (no JOIN). Distinct from
	// GetClientLastSeenAndCountryFromOverlay which JOINs to
	// openvpn_overlay_client_peers; the geo-exit selector uses this
	// direct-table version because the country gets persisted right
	// on openvpn_clients.
	GetClientLastSeenAndCountryWithStored(ctx context.Context, clientID int) (sql.NullString, sql.NullString, error)

	// SetClientCountryCode persists a fresh GeoIP-derived country
	// code onto the openvpn_clients row. Used by selectGeoExitForClient
	// after a successful lookup so subsequent reads have the value
	// cached.
	SetClientCountryCode(ctx context.Context, clientID int, country string) error

	// GetClientGeoNearestExitIDRow returns *sql.Row scanning into a
	// NullInt64 for the routing_provider_peer_id of an OpenVPN
	// client's geo_nearest rule. Used by selectGeoExitForClient's
	// "preserve existing geo route" branch when no current country is
	// known.
	GetClientGeoNearestExitIDRow(ctx context.Context, clientID int) *sql.Row

	// GetClientRoundRobinConfigRow returns *sql.Row for the
	// (round_robin_region, round_robin_interval_seconds) pair from
	// the peer_routing_rules row keyed on openvpn_client_id. Sister
	// of WireGuardRepository.GetPeerRoundRobinConfigRow scoped to OV
	// clients.
	GetClientRoundRobinConfigRow(ctx context.Context, clientID int) *sql.Row

	// UpsertClientCrossProtocolRoutingRule upserts a peer_routing_rules
	// row for the OV-client side of UpdateRoutingRule. Distinct from
	// the WG sibling because the OV branch INSERTs server_interface_id
	// (resolved from openvpn_interfaces.overlay_provider_interface_id
	// at the call site) and writes both client_protocol and
	// exit_protocol literals.
	UpsertClientCrossProtocolRoutingRule(ctx context.Context, serverInterfaceID, clientID int, wgExitID, ovpnExitID *int, policy, protocolPref, exitProtocol string) error

	// GetClientRoutingAssignmentRow is the OV-client sibling of
	// WireGuardRepository.GetPeerRoutingAssignmentRow: Pattern-D
	// row-handoff for the GetRoutingAssignment OV branch. Same
	// 7-column projection shape so the call site can scan into the
	// same RoutingAssignment-driving local vars regardless of which
	// branch fired.
	GetClientRoutingAssignmentRow(ctx context.Context, clientID int) *sql.Row

	// OverlayClientsNeedingRotationRows returns *sql.Rows for the
	// "OpenVPN overlay clients needing routing updates" batch query
	// used by processOpenVPNClientRotations. Filter: overlay_clients
	// role + provider interface set + connected + one of three
	// supported policies. Rotation gate: either no routing rule yet
	// OR a round_robin rule whose last rotation is older than 5
	// minutes.
	OverlayClientsNeedingRotationRows(ctx context.Context) (*sql.Rows, error)

	// ListTwinEntitiesByInterfaceRows returns *sql.Rows for the
	// per-interface entity enumeration used by twin_autosync.go's
	// listTwinEntities (openvpn branch). Three-column projection:
	// (id, client_name, ''). The empty third column preserves the
	// (id, name, pub) shape shared across protocols even though
	// OpenVPN has no public-key match key. Excludes rows with
	// pending_deletion=true to avoid re-firing the delete on
	// every reconcile while the async two-phase delete is in flight.
	ListTwinEntitiesByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error)

	// SyncClientFieldsToClone copies the source openvpn_clients row's
	// syncable per-client configuration onto a matched clone client.
	// IS-DISTINCT-FROM-guarded -- returns (changed, error) where
	// changed == (RowsAffected > 0). Synced columns: push_routes,
	// iroute, ccd_config, push_reset, ifconfig_push_netmask,
	// persistent_tunnel, user_id, client_country_code, client_type,
	// static_ip, expires_at, certificate_revoked,
	// certificate_revoked_at, certificate_revoked_reason. Excluded:
	// assigned IPs, certificate_pem/private_key (clone-side PKI),
	// runtime stats, interface_id/client_name/id (match-key / clone
	// identity).
	SyncClientFieldsToClone(ctx context.Context, srcClientID, cloneClientID int) (bool, error)

	// GetClientCertPropagationDetailsRow returns *sql.Row with the
	// 8-column cert blob + identity lookup used by
	// propagateOpenVPNCertChangeToTwins: (interface_id, client_name,
	// COALESCE(certificate_pem, ''), COALESCE(private_key_encrypted, ''),
	// certificate_serial, certificate_fingerprint,
	// certificate_issued_at, certificate_expires_at). The COALESCE-to-
	// empty-string on the two text columns lets the caller treat
	// "no cert yet" as a sentinel (skip propagation) without an
	// extra IS NULL branch. Pattern-D row-handoff: the destination
	// scan struct mixes string and sql.Null types and lives in
	// package main.
	GetClientCertPropagationDetailsRow(ctx context.Context, clientID int) *sql.Row

	// FindClientIDByInterfaceAndNameRow returns *sql.Row with the id
	// of the openvpn_clients row matching (interface_id, client_name)
	// -- the cross-twin match key used by cert-propagation to find
	// the corresponding clone-client. Pattern-D row-handoff so the
	// caller distinguishes sql.ErrNoRows ("not yet cloned, skip
	// silently") from other failures.
	FindClientIDByInterfaceAndNameRow(ctx context.Context, interfaceID int, clientName string) *sql.Row

	// CopyClientCertColumns writes the six cert-related columns
	// (certificate_pem, private_key_encrypted, certificate_serial,
	// certificate_fingerprint, certificate_issued_at,
	// certificate_expires_at) onto a clone client row plus
	// updated_at. Used by propagateOpenVPNCertChangeToTwins to
	// verbatim-copy a fresh source cert onto the matched clone.
	// Envelope is universal (master-key new regen path; tolerant
	// decrypt handles all variants) so no re-sealing is required.
	CopyClientCertColumns(ctx context.Context, certPEM, privKeyEnc string, serial, fingerprint sql.NullString, issuedAt, expiresAt sql.NullTime, cloneClientID int) error

	// GetClientInterfaceIDAndName returns interface_id + client_name
	// in one round-trip. Distinct from the separate GetClientInterfaceID
	// + (no GetClientName) accessors because the revoke-propagation
	// path needs both columns inside a single tight loop and the
	// extra round trip is unwarranted.
	GetClientInterfaceIDAndName(ctx context.Context, clientID int) (interfaceID int, clientName string, err error)

	// GetInterfaceNameAndAgentByID returns interface_name + agent_id
	// in one round-trip. Distinct from the separate GetInterfaceName
	// + GetInterfaceAgentID accessors because the revoke-propagation
	// path needs both columns inside a single tight loop and the
	// extra round trip is unwarranted.
	GetInterfaceNameAndAgentByID(ctx context.Context, ifaceID int) (interfaceName, agentID string, err error)

	// EnumerateCloneCAsByTwinChainRows returns *sql.Rows with the
	// 3-column projection (clone_ca_id, clone_agent_id, clone_ca_name)
	// for the CRL-propagation twin chain: source CA -> source
	// interfaces using this CA -> twin -> clone interfaces -> clone
	// CAs. DISTINCT-deduped so each (clone_ca) target appears once
	// regardless of how many source interfaces reference the source
	// CA.
	EnumerateCloneCAsByTwinChainRows(ctx context.Context, srcCAID int) (*sql.Rows, error)

	// CountEnabledInterfacesByAgent returns COUNT(*) of
	// openvpn_interfaces rows for an agent with is_enabled=true.
	// Used by detectAvailableProtocols' capability sniff. Typed
	// int return matches the "0 means unsupported, >0 means add to
	// list" semantic.
	CountEnabledInterfacesByAgent(ctx context.Context, agentID string) (int, error)

	// FirstEnabledInterfaceByAgentRow returns *sql.Row with the
	// 3-column projection (id, COALESCE(listen_port,1194),
	// COALESCE(protocol,'udp')) for the first enabled OpenVPN
	// interface on an agent (ORDER BY id ASC LIMIT 1). Used by
	// provisionConnectOpenVPN to pick an arbitrary "default" iface
	// when none is specified in the enrollment token. Pattern-D
	// row-handoff.
	FirstEnabledInterfaceByAgentRow(ctx context.Context, agentID string) *sql.Row

	// GetConnectClientByPeerRow returns *sql.Row with the 4-column
	// projection (client.id, COALESCE(iface.listen_port,1194),
	// COALESCE(iface.protocol,'udp'),
	// COALESCE(ac.public_fqdn, COALESCE(ac.public_ipv4,''))) for the
	// OpenVPN client linked to a wireguard_peers row via
	// client_name = (SELECT peer_name FROM wireguard_peers WHERE
	// id=$1). Used by getConnectOpenVPNConfig. Pattern-D row-handoff.
	GetConnectClientByPeerRow(ctx context.Context, peerID int, agentID string) *sql.Row

	// GetAgentIDByClientID returns the agent_id of the interface
	// that owns an openvpn_clients row via JOIN. Used by
	// unified_routing_api.go's getAgentIDForClient OpenVPN branch.
	GetAgentIDByClientID(ctx context.Context, clientID int) (string, error)

	// GetAgentIDAndVirtualAddressByClientID returns (agent_id,
	// COALESCE(host(virtual_address), '')) in one round-trip for
	// the OpenVPN branch of getClientDetailsForRouting. SQL
	// preserved verbatim including the host() function that strips
	// the CIDR mask off virtual_address (inet column).
	GetAgentIDAndVirtualAddressByClientID(ctx context.Context, clientID int) (string, string, error)

	// UpdateRoutingPolicyByClientID writes the 4-column policy
	// update onto an enabled OpenVPN client's routing rule on
	// peer_routing_rules. Used by HandleCrossProtocolUpdatePolicy
	// OpenVPN branch. Returns rowsAffected so the caller can
	// detect "no rule found" and report 404. The peer_routing_rules
	// table is cross-protocol (peer_id for WG, openvpn_client_id
	// for OpenVPN) but the WHERE-clause discriminator -- the column
	// the id binds to -- is what splits this method from
	// UpdateRoutingPolicyByPeerID.
	UpdateRoutingPolicyByClientID(ctx context.Context, policy, protocolPref string, region, intervalSeconds interface{}, openvpnClientID int) (int64, error)

	// GetClientForAutoRoutingRow returns *sql.Row with the 7-col
	// projection used by processOpenVPNAutoRouting's initial load
	// (id, interface.id, interface_role,
	// overlay_provider_interface_id, overlay_provider_vpn_type,
	// COALESCE(overlay_routing_policy, 'lowest_latency'),
	// assigned_ip_ipv6::text). The ::text cast preserves IPv6 in
	// canonical printed form; the v6 column is exposed so the agent
	// can emit IPv6 bypass rules matching the tunnel-assigned VIP.
	// Pattern-D row-handoff.
	GetClientForAutoRoutingRow(ctx context.Context, interfaceName, agentID, commonName string) *sql.Row

	// GetClientByCNAndAgentRow returns *sql.Row with the 7-col
	// projection used by processOpenVPNAutoRoutingByCommonName for
	// the "interface_name unknown -- search all interfaces" path.
	// Distinct from GetClientForAutoRoutingRow because the WHERE
	// clause omits the interface_name binding and the ORDER BY +
	// LIMIT 1 disambiguate when multiple interfaces have a row
	// with the same CN. Pattern-D row-handoff.
	GetClientByCNAndAgentRow(ctx context.Context, agentID, commonName string) *sql.Row

	// UpdateClientConnectionStatus marks an openvpn_clients row as
	// connected and stamps the connection metadata: real_address,
	// virtual_address, connected_since = NOW(), last_ref = NOW(),
	// updated_at = NOW(). Used by the OpenVPN client-connected
	// event handler.
	UpdateClientConnectionStatus(ctx context.Context, realAddress, virtualAddress string, clientID int) error

	// GetClientPushRoutesRow returns *sql.Row with the single-column
	// COALESCE(push_routes, '{}') text[] projection for an
	// openvpn_clients row. Used by getOpenVPNClientBypassNetworks.
	// Pattern-D row-handoff so the caller pq.Array-scans into its
	// own []string. The COALESCE-to-empty-array sentinel guarantees
	// the scan succeeds unconditionally.
	GetClientPushRoutesRow(ctx context.Context, clientID int) *sql.Row

	// ListInterfaceOverlayBypassNetworksRows returns *sql.Rows with
	// the single-column network::text projection for an interface's
	// enabled overlay_bypass_networks rows. Used by
	// getOpenVPNClientBypassNetworks step 2 (interface-level bypass).
	ListInterfaceOverlayBypassNetworksRows(ctx context.Context, interfaceID int) (*sql.Rows, error)

	// ListClientPeerBypassNetworksRows returns *sql.Rows with the
	// single-column network projection for an openvpn_clients row's
	// peer_bypass_networks (configured via the VPN Exit Routing
	// modal). Used by getOpenVPNClientBypassNetworks step 3.
	ListClientPeerBypassNetworksRows(ctx context.Context, clientID int) (*sql.Rows, error)

	// InsertClientEvent appends an openvpn_client_events audit row.
	// Used by storeOpenVPNClientEvent for both connect and disconnect
	// events. SQL parameterizes event_type so the same method covers
	// the two event variants without separate insert methods.
	InsertClientEvent(ctx context.Context, interfaceName, agentID, commonName, eventType, realAddress, virtualAddress string) error

	// InsertOpenVPNAutoRoutingEvent appends a 10-col routing_events
	// audit row for the OpenVPN auto-routing handler. Includes
	// success bool + error_message text columns that are absent
	// from the WG variant (InsertWireGuardAutoRoutingEvent on
	// WireGuardRepository) -- the OpenVPN handler captures both
	// success and failure paths through the same INSERT.
	InsertOpenVPNAutoRoutingEvent(ctx context.Context, agentID, eventType string, clientID, exitID int, exitProtocol, routingPolicy, triggerType, clientIP string, success bool, errorMsg string) error

	// InsertCrossProtocolRerouteEvent appends a routing_events row
	// for the cross-protocol unhealthy-exit reroute path. The
	// peer_id and openvpn_client_id columns receive nullable
	// values keyed on the client's protocol (WG -> peer_id valid,
	// OpenVPN -> openvpn_client_id valid). event_type = 'reroute',
	// trigger_type = 'unhealthy_exit'.
	InsertCrossProtocolRerouteEvent(ctx context.Context, agentID string, peerID, openvpnClientID sql.NullInt64, exitID int, exitProtocol, routingPolicy string) error

	// ListConnectedOverlayClientsWithoutRoutingRows returns *sql.Rows
	// with the 9-col projection used by TriggerMissingOpenVPNRouting.
	// Filters: interface_role='overlay_clients',
	// overlay_provider_interface_id IS NOT NULL, c.is_connected=true,
	// r.id IS NULL (no routing rule yet).
	ListConnectedOverlayClientsWithoutRoutingRows(ctx context.Context) (*sql.Rows, error)

	// ListConnectedOverlayClientsWithRoutingRows returns *sql.Rows
	// with the 11-col projection used by RepairEmptyOpenVPNRoutingTables.
	// Same base joins as the "without" variant but the JOIN to
	// peer_routing_rules is inner (clients WITH routing) and the
	// projection adds routing_provider_peer_id + exit_protocol.
	ListConnectedOverlayClientsWithRoutingRows(ctx context.Context) (*sql.Rows, error)

	// GetInterfaceForCloneTargetRow returns *sql.Row with the 5-col
	// projection (id, interface_name, agent_id, '' literal for
	// address, COALESCE(interface_role, 'server')) for the OpenVPN
	// branch of loadTargetInterface. The empty-string literal for
	// the third column preserves the row shape shared across
	// WG/OpenVPN/IPSec protocols even though OpenVPN has no
	// address column on openvpn_interfaces.
	GetInterfaceForCloneTargetRow(ctx context.Context, interfaceID int) *sql.Row

	// --- Digital-twin PKI cloning (peer_clone_move_openvpn_pki.go) ---

	// GetOpenVPNCAForCloneRow returns (name, agent_id, ca_cert,
	// ca_key_encrypted, crl) for a source CA (Pattern-D). The
	// ca_key_encrypted column is an opaque stored blob -- decryption /
	// re-encryption stays in the Gateway service.
	GetOpenVPNCAForCloneRow(ctx context.Context, srcCAID int) *sql.Row
	// FindOpenVPNCAByCertRow returns (id, ca_key_encrypted) of an existing
	// target-agent CA with an identical cert PEM, for idempotent re-runs
	// (Pattern-D).
	FindOpenVPNCAByCertRow(ctx context.Context, targetAgentID, caCertPEM string) *sql.Row
	// FindOpenVPNCAByNameRow returns the id of a target-agent CA with a
	// clashing name, to respect UNIQUE(agent_id, name) (Pattern-D).
	FindOpenVPNCAByNameRow(ctx context.Context, targetAgentID, name string) *sql.Row
	// InsertClonedOpenVPNCARow clones a CA verbatim (INSERT ... SELECT) with
	// rewritten name/agent_id/key and refreshed timestamps, returning the
	// new id (Pattern-D RETURNING). The key blob is passed through opaquely.
	InsertClonedOpenVPNCARow(ctx context.Context, name, targetAgentID, tgtKeyStored string, srcCAID int) *sql.Row
	// GetOpenVPNInterfaceCAIDRow returns the ca_id of an OpenVPN interface
	// (Pattern-D; nullable).
	GetOpenVPNInterfaceCAIDRow(ctx context.Context, interfaceID int) *sql.Row
	// RepointOpenVPNInterfaceCA updates an interface's ca_id to the cloned
	// target-agent CA.
	RepointOpenVPNInterfaceCA(ctx context.Context, newCAID, targetInterfaceID int) error

	// --- assigned-IP conflict checks (openvpn_clients_api.go) ---

	// FindOpenVPNClientByIPRow finds a client already using an IPv4 on an
	// interface, for the create-time conflict check (Pattern-D).
	FindOpenVPNClientByIPRow(ctx context.Context, interfaceID int, assignedIP string) *sql.Row
	// FindOpenVPNClientByIPv6Row is the IPv6 create-time variant (Pattern-D).
	FindOpenVPNClientByIPv6Row(ctx context.Context, interfaceID int, assignedIPv6 string) *sql.Row
	// FindOpenVPNClientByIPExcludingRow is the update-time IPv4 variant with
	// an id != guard so a client can keep its own IP (Pattern-D).
	FindOpenVPNClientByIPExcludingRow(ctx context.Context, interfaceID int, assignedIP string, excludeID int) *sql.Row
	// FindOpenVPNClientByIPv6ExcludingRow is the update-time IPv6 variant
	// (Pattern-D).
	FindOpenVPNClientByIPv6ExcludingRow(ctx context.Context, interfaceID int, assignedIPv6 string, excludeID int) *sql.Row

	// --- twin clone/move (peer_clone_move_openvpn.go) ---

	// InsertClonedOpenVPNClientRow inserts a cloned openvpn_clients row and
	// returns its id (Pattern-D RETURNING; 12 values variadic). The
	// private_key_encrypted column passes through as an opaque blob.
	InsertClonedOpenVPNClientRow(ctx context.Context, args ...interface{}) *sql.Row
	// LoadOpenVPNClientForCloneRow returns the full source client row (joined
	// to its interface) used to seed a clone/move (Pattern-D).
	LoadOpenVPNClientForCloneRow(ctx context.Context, clientID int) *sql.Row
	// GetOpenVPNClientRoutingRuleRow returns the active routing rule for a
	// source client (Pattern-D).
	GetOpenVPNClientRoutingRuleRow(ctx context.Context, srcClientID int) *sql.Row
	// InsertOpenVPNClientRoutingRule inserts a copied routing rule for the
	// clone (ON CONFLICT DO NOTHING; 8 values variadic).
	InsertOpenVPNClientRoutingRule(ctx context.Context, args ...interface{}) error

	// GetInterfaceRoleAndRoutingPolicyRow returns (interface_role,
	// COALESCE(overlay_routing_policy, 'lowest_latency')) for an openvpn
	// interface scoped to an agent -- the IP-change reroute gate. Pattern-D
	// row-handoff.
	GetInterfaceRoleAndRoutingPolicyRow(ctx context.Context, interfaceName, agentID string) *sql.Row

	// UpdateClientRealAddress writes real_address on an openvpn_clients row
	// matched by certificate_cn and (interface_name, agent_id) via subquery --
	// the IP-change persist step.
	UpdateClientRealAddress(ctx context.Context, newIP, certCN, interfaceName, agentID string) error

	// InsertTrafficTimeseries upserts one openvpn_traffic_timeseries minute
	// bucket (12 values variadic; ON CONFLICT updates the byte/latency columns).
	InsertTrafficTimeseries(ctx context.Context, args ...interface{}) error
	// SetClientAssignedIPv6IfEmpty backfills assigned_ipv6 on an openvpn_clients
	// row matched by certificate_cn, but only when the column is still NULL/empty.
	// Returns sql.Result so the caller can log whether a backfill happened.
	SetClientAssignedIPv6IfEmpty(ctx context.Context, ipv6, certCN string) (sql.Result, error)
}
