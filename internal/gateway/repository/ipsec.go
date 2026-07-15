package repository

import (
	"context"
	"database/sql"
	"time"
)

// IPSecRepository abstracts SQL access against the IPSec subsystem tables:
// ipsec_interfaces (21 source files in cmd/gateway), ipsec_certificates (7),
// ipsec_certificate_authorities, ipsec_pools, ipsec_proposals.
//
// This is the highest-risk migration in Phase 2 because the IPSec code path
// has layered fix history -- strongSwan split-brain (v0.8.4.82), overlay
// reroute via set_mark_in, no incremental agent commands. See the
// "Areas requiring extra care" section in docs/gateway_refactor_plan.md
// before touching these handlers in Phase 2.3.
//
// Methods land per PR as SQL queries are relocated from cmd/gateway.
type IPSecRepository interface {
	// DeleteCertificatesByCAID drops every certificate row that belongs to
	// the given CA. Equivalent to the inline `DELETE FROM ipsec_certificates
	// WHERE ca_id = $1` in cmd/gateway/ipsec_pki_api.go's deleteIPSecCA.
	DeleteCertificatesByCAID(ctx context.Context, caID int) error

	// DeleteCertificateAuthority drops the CA row itself. Paired with
	// DeleteCertificatesByCAID at the call site -- the original handler
	// runs them sequentially and logs a warning if the certificate delete
	// fails but still proceeds with the CA delete. Callers preserve that
	// ordering and error handling explicitly; this repository does not
	// wrap the pair in a transaction.
	DeleteCertificateAuthority(ctx context.Context, caID int) error

	// RevokeCertificate marks the certificate row as revoked. NOTE: the
	// ipsec_certificates table has no updated_at column; older callers
	// that referenced one failed silently. The query intentionally sets
	// both `revoked = true` AND `revoked_at = NOW()` so consumers that
	// filter on either flag (e.g. ipsec_mobile_profiles_api.go's
	// `revoked = false`) correctly skip revoked rows.
	RevokeCertificate(ctx context.Context, certID int, reason string) error

	// ListRevokedSerials returns the serial numbers of every revoked
	// certificate that belongs to the given CA. Used by the CRL builder
	// in cmd/gateway/ipsec_pki_api.go's getIPSecRevokedCertificates.
	// Scan errors are silently skipped to match the original handler's
	// behavior.
	ListRevokedSerials(ctx context.Context, caID int) ([]string, error)

	// SetCertificateEncryptedPrivateKey writes a pre-encrypted private key
	// blob into the ipsec_certificates row. Used by the at-rest envelope
	// migration in cmd/gateway/ipsec_key_crypto.go. Callers MUST encrypt
	// upstream via key_material.go's tolerant accessors -- this repository
	// does NOT encrypt, it only persists the blob the caller hands it.
	SetCertificateEncryptedPrivateKey(ctx context.Context, certID int, encryptedKey string) error

	// GetCAAgentIDRow returns the owning agent_id of a CA by id (ipsec_certificates
	// has no agent_id; it is resolved through ca_id). Pattern-D row-handoff.
	GetCAAgentIDRow(ctx context.Context, caID int) *sql.Row
	// ListCAEncryptedKeysRows returns (id, agent_id, COALESCE(ca_key_encrypted,''))
	// for every CA -- the at-rest envelope migration's CA scan. The encrypted blob
	// stays opaque (the migration decides re-encryption). Pattern-D row-handoff.
	ListCAEncryptedKeysRows(ctx context.Context) (*sql.Rows, error)
	// SetCAEncryptedKey writes a pre-encrypted ca_key_encrypted blob by CA id. Like
	// SetCertificateEncryptedPrivateKey, encryption stays upstream -- this only
	// persists the blob.
	SetCAEncryptedKey(ctx context.Context, encryptedKey string, caID int) error
	// ListCertEncryptedKeysRows returns (cert id, owning agent_id,
	// COALESCE(private_key_encrypted,'')) joining ipsec_certificates to its CA --
	// the at-rest envelope migration's certificate scan. Pattern-D row-handoff.
	ListCertEncryptedKeysRows(ctx context.Context) (*sql.Rows, error)

	// GetMobileProfileConnectionRow returns the full connection+interface+agent
	// projection the iOS/macOS mobile-profile generator scans (connection id
	// $1). The projection carries the interface's OWN public_cert_domain (the
	// server cert SAN) alongside the agent apex public_fqdn, so the caller never
	// has to re-look-up the cert hostname by the non-unique interface_name. The
	// ppk_secret_encrypted blob is handed back opaque -- decryption stays in the
	// handler. Pattern-D row-handoff.
	GetMobileProfileConnectionRow(ctx context.Context, connectionID interface{}) *sql.Row

	// AssignInterfacePKIRefs atomically updates an ipsec_interfaces row's
	// ca_id, local_cert_id (with NULLIF(0)), and local_id. Used during
	// twin/clone migrations (peer_clone_move_ipsec_pki.go). The localID
	// argument is passed through to the driver as-is so callers can use
	// sqlNullIfEmpty() to produce a sql.NullString and have the column
	// stored as NULL when the IKE identity is unset.
	AssignInterfacePKIRefs(ctx context.Context, ifaceID, caID, localCertID int, localID interface{}) error

	// ListConnectionRemoteCertRefs returns (connID, remote_cert_id) pairs
	// for every ipsec_connections row attached to the given interface that
	// has a non-NULL, non-zero remote_cert_id. Per-row scan failures are
	// silently skipped to match the original handler in
	// cmd/gateway/peer_clone_move_ipsec_pki.go.
	ListConnectionRemoteCertRefs(ctx context.Context, ifaceID int) ([]ConnectionRemoteCertRef, error)

	// SetConnectionRemoteCertID re-points the remote_cert_id of a single
	// ipsec_connections row. Used during cert re-issue/clone flows.
	SetConnectionRemoteCertID(ctx context.Context, connID, certID int) error

	// SetConnectionRemoteID persists the client identity (remote_id) of a
	// single ipsec_connections row. Used by the connect enrollment path so a
	// later re-download derives a LocalID matching the issued cert SAN.
	SetConnectionRemoteID(ctx context.Context, connID int, remoteID string) error

	// GetCertificateCAAndCN returns the (ca_id, common_name) pair for the
	// given certificate. Used by twin_autosync.go to look up a source cert
	// before locating its clone. sql.ErrNoRows surfaces through err; on
	// any error the caller treats the cert as missing and returns silently.
	GetCertificateCAAndCN(ctx context.Context, certID int) (caID int, commonName string, err error)

	// GetConnectionRemoteCertID returns the remote_cert_id linked to a
	// connection -- the cert that the connection's peer side currently
	// authenticates against. Returns sql.ErrNoRows if the link is missing
	// (the caller usually falls back to GetLatestClientCertForConnection).
	GetConnectionRemoteCertID(ctx context.Context, connID int) (int, error)

	// GetLatestClientCertForConnection is the FK-bypass fallback used by
	// ipsec_rename_cert_reissue.go and ipsec_mobile_profiles_api.go:
	// "latest non-revoked client cert under the CA tied to this
	// connection's interface". Used when a connection lost its remote_cert_id
	// link via manual cleanup or schema drift.
	GetLatestClientCertForConnection(ctx context.Context, connID int) (int, error)

	// GetConnectionInterfaceID returns ipsec_connections.interface_id.
	GetConnectionInterfaceID(ctx context.Context, connID int) (int, error)

	// GetInterfaceNameByID returns ipsec_interfaces.interface_name.
	GetInterfaceNameByID(ctx context.Context, ifaceID int) (string, error)

	// SetInterfaceActiveAndRunning sets status = 'active' AND
	// is_running = true on an ipsec_interfaces row. Used by the migration
	// service after a successful IPSec deploy.
	SetInterfaceActiveAndRunning(ctx context.Context, ifaceID int) error

	// SetConnectionEncryptedPSK writes a pre-encrypted PSK blob to an
	// ipsec_connections row. Does NOT encrypt; caller envelopes via
	// key_material.go's tolerant accessors.
	SetConnectionEncryptedPSK(ctx context.Context, connID int, encryptedPSK string) error

	// SetConnectionEncryptedEAPPassword writes a pre-encrypted EAP
	// password blob to an ipsec_connections row. Does NOT encrypt.
	SetConnectionEncryptedEAPPassword(ctx context.Context, connID int, encryptedPassword string) error

	// GetInterfaceCAID returns ipsec_interfaces.ca_id. Used during
	// twin/clone to discover the target interface's CA before mirroring
	// a client cert.
	GetInterfaceCAID(ctx context.Context, ifaceID int) (sql.NullInt64, error)

	// GetConnectionUserID returns COALESCE(user_id, '') from
	// ipsec_connections. Used by user-self-service config download to
	// verify ownership.
	GetConnectionUserID(ctx context.Context, connID int) (string, error)

	// DeleteConnection removes an ipsec_connections row by id.
	DeleteConnection(ctx context.Context, connID int) error

	// DeleteConnectionByOwner removes an ipsec_connections row only if it
	// belongs to the given user_id. Same UX shape as the WireGuard
	// equivalent.
	DeleteConnectionByOwner(ctx context.Context, connID int, userID string) (sql.Result, error)

	// DeleteOverlayExitsByProvider removes every ipsec_overlay_exits row
	// attached to the given provider.
	DeleteOverlayExitsByProvider(ctx context.Context, providerID int) error

	// DeleteOverlayProvider removes the ipsec_overlay_providers row.
	DeleteOverlayProvider(ctx context.Context, providerID int) error

	// DeleteOverlayExit removes a single ipsec_overlay_exits row by id.
	DeleteOverlayExit(ctx context.Context, exitID int) error

	// SetEAPUserEncryptedPassword writes a pre-encrypted password blob to
	// the ipsec_eap_users row. Does NOT encrypt; caller envelopes via
	// key_material.go.
	SetEAPUserEncryptedPassword(ctx context.Context, userID int, encryptedPassword string) error

	// DeleteConnectionBypassNetworks clears ipsec_bypass_networks rows
	// scoped to the given connection. Used by the IPSec branch of the
	// peer-clone-move cascade. Counterparts on the WireGuard and
	// OpenVPN repositories key on peer_id / openvpn_client_id; this one
	// keys on connection_id, so it cannot share an implementation.
	DeleteConnectionBypassNetworks(ctx context.Context, connID int) error

	// DeleteConnectionRoutingRules clears peer_routing_rules rows that
	// reference the given IPSec connection via ipsec_connection_id. The
	// WG counterpart uses peer_id, the OpenVPN counterpart uses
	// openvpn_client_id -- these three live on distinct repositories
	// because their WHERE columns differ.
	DeleteConnectionRoutingRules(ctx context.Context, connID int) error

	// CountConnectionsByNameOnInterface returns the number of
	// ipsec_connections rows on the given interface with the given
	// connection_name. Used by the peer-clone-move duplicate-detection
	// path. Parallel shape to
	// WireGuardRepository.CountPeersByPublicKeyOnInterface and
	// OpenVPNRepository.CountClientsByNameOnInterface.
	CountConnectionsByNameOnInterface(ctx context.Context, ifaceID int, connectionName string) (int, error)

	// CountOverlayConnectionsByID counts ipsec_connections with the
	// given id whose parent interface has interface_role =
	// 'overlay_clients'. Used by DetectClientType for the overlay-
	// shield branch.
	CountOverlayConnectionsByID(ctx context.Context, id int) (int, error)

	// GetConnectionLastSeenAndCountry returns COALESCE(remote_address, '')
	// and the empty-string country pad for an ipsec_connections row.
	// Used by the overlay-routing manager's getClientCountry helper as
	// the third (last) fallback in the WG -> OpenVPN -> IPSec chain.
	// Parallel shape to WireGuardRepository.GetPeerLastSeenAndCountry
	// and OpenVPNRepository.GetClientLastSeenAndCountry.
	GetConnectionLastSeenAndCountry(ctx context.Context, connID int) (sql.NullString, sql.NullString, error)

	// BypassNetworksByConnectionAndTypeRows returns *sql.Rows for the
	// IPSec-side bypass networks of a connection, filtered by
	// network_type (or 'bypass' default). Pattern-D row-handoff:
	// caller scans (network, enabled, COALESCE(network_type, 'bypass')).
	// The COALESCE in the SELECT mirrors the WHERE-clause COALESCE so
	// rows that have a NULL network_type still surface as 'bypass'.
	BypassNetworksByConnectionAndTypeRows(ctx context.Context, connectionID int, networkType string) (*sql.Rows, error)

	// ListBypassNetworkEntriesRows returns the full bypass-network entry
	// projection (id, connection_id, network, description, enabled, priority,
	// created_at) for a connection filtered by network_type, used by the admin
	// list handler. Pattern-D row-handoff: caller scans IPSecBypassNetworkEntry.
	// Distinct from BypassNetworksByConnectionAndTypeRows, which returns the
	// trimmed 3-column projection consumed by the agent-push pipeline.
	ListBypassNetworkEntriesRows(ctx context.Context, connectionID int, networkType string) (*sql.Rows, error)

	// GetCertSANSourceRow returns (connection.remote_id, interface.local_id)
	// for the connection whose remote_cert_id matches, used to backfill SANs
	// when regenerating a client cert. Pattern-D row-handoff: caller scans two
	// sql.NullString. Both columns are PKI identifiers, never key material.
	GetCertSANSourceRow(ctx context.Context, remoteCertID int) *sql.Row

	// ClearConnectionVirtualIPs NULLs virtual_ip and virtual_ip_ipv6 on a
	// disconnected connection (symmetric v4+v6 clear) after the post-
	// disconnect grace period.
	ClearConnectionVirtualIPs(ctx context.Context, connID int) error

	// InsertConnectionBypassNetwork creates an ipsec_bypass_networks
	// row with enabled = true, priority = 100, and the given
	// network/networkType. ON CONFLICT (connection_id, network,
	// network_type) DO NOTHING -- idempotent under repeat adds.
	InsertConnectionBypassNetwork(ctx context.Context, connectionID int, network, networkType string) error

	// DeleteConnectionBypassNetwork removes an ipsec_bypass_networks
	// row by (connection_id, network, COALESCE(network_type, 'bypass')).
	// Returns sql.Result so the caller can check RowsAffected to
	// distinguish "not present" from "fully removed".
	DeleteConnectionBypassNetwork(ctx context.Context, connectionID int, network, networkType string) (sql.Result, error)

	// ConnectionExists returns true iff an ipsec_connections row with
	// the given id exists. Mirrors WireGuardRepository.PeerExists and
	// OpenVPNRepository.ClientExists -- COUNT(*) on the primary-key
	// index, equivalent plan to SELECT EXISTS form.
	ConnectionExists(ctx context.Context, connID int) (bool, error)

	// GetConnectionProviderInterfaceID returns the parent ipsec
	// interface's overlay_provider_interface_id for the given
	// connection. Filters out rows with NULL provider override so the
	// caller can branch on > 0 to decide whether to override the
	// user-supplied provider.
	GetConnectionProviderInterfaceID(ctx context.Context, connID int) (int, error)

	// GetConnectionConnectionStateRow returns *sql.Row for the
	// virtual_ip / virtual_ip_ipv6 / agent_id / interface_name /
	// is_connected lookup used by HandleSelectExit's "trigger routing
	// for already-connected IPSec clients" path. Pattern-D row-handoff:
	// caller scans into local NullString/bool vars.
	GetConnectionConnectionStateRow(ctx context.Context, connID int) *sql.Row

	// UpsertConnectionRoutingRuleWGExit upserts a peer_routing_rules
	// row for "IPSec client targeting a WireGuard exit". The ON
	// CONFLICT path matches on (ipsec_connection_id) WHERE
	// ipsec_connection_id IS NOT NULL AND enabled = true and rewrites
	// the WG-exit pointer (routing_provider_peer_id) while clearing
	// the OpenVPN-exit pointer (openvpn_exit_id = NULL) so the row's
	// exit-protocol direction is unambiguous.
	UpsertConnectionRoutingRuleWGExit(ctx context.Context, serverInterfaceID, connID, exitPeerID int, policy string) error

	// UpsertConnectionRoutingRuleOVExit mirrors
	// UpsertConnectionRoutingRuleWGExit but for "IPSec client
	// targeting an OpenVPN exit": writes openvpn_exit_id and clears
	// routing_provider_peer_id. Same partial-unique conflict target.
	UpsertConnectionRoutingRuleOVExit(ctx context.Context, serverInterfaceID, connID, exitOpenVPNID int, policy string) error

	// GetConnectionRoutingDetailsRow returns *sql.Row for the
	// (agent_id, interface_name, virtual_ip, virtual_ip_ipv6) lookup
	// needed by triggerPeerBypassNetworkUpdate's IPSec branch. The
	// virtual_ip is COALESCE-wrapped to empty-string so the caller
	// can branch on != "" without nil-check; virtual_ip_ipv6 stays
	// NullString because the IPv6 path tolerates absence.
	GetConnectionRoutingDetailsRow(ctx context.Context, connID int) *sql.Row

	// FindConnectionByRemoteIDRow runs the most precise strategy of
	// handleIPSecClientConnected's 4-stage lookup: match by
	// (interface_name, agent_id, remote_id). Pattern-D row-handoff:
	// caller scans (connection_id, interface_id, interface_role).
	FindConnectionByRemoteIDRow(ctx context.Context, interfaceName, agentID, remoteID string) *sql.Row

	// FindConnectionByConnectionNameRow matches by
	// (interface_name, agent_id, LOWER(connection_name)). Strategy 2
	// of the connection-lookup chain -- used when remoteID is a
	// user@... and the DB stores just the user part in
	// connection_name.
	FindConnectionByConnectionNameRow(ctx context.Context, interfaceName, agentID, connectionName string) *sql.Row

	// FindConnectionByCertCNRow matches by (interface_name, agent_id,
	// certificate common_name) via JOIN to ipsec_certificates.
	// Strategy 2b -- used when the client authenticates with a
	// machine cert and strongSwan reports a DN as the remote_id but
	// the DB stores the email SAN.
	FindConnectionByCertCNRow(ctx context.Context, interfaceName, agentID, commonName string) *sql.Row

	// FindAnyConnectionOnInterfaceRow matches any connection on the
	// given interface (single-client case). Strategy 3 fallback at the
	// end of the lookup chain when neither remote_id nor connection_name
	// matches.
	FindAnyConnectionOnInterfaceRow(ctx context.Context, interfaceName, agentID string) *sql.Row

	// ClearStaleVIPs clears virtual_ip / virtual_ip_ipv6 on OTHER
	// connections (NOT this connectionID) that currently claim the
	// same VIP. Returns sql.Result so the caller can log the
	// RowsAffected count -- which signals "VIP pool uniqueness was
	// violated, one or more stale rows freed". Used by
	// handleIPSecClientConnected's race-recovery step.
	ClearStaleVIPs(ctx context.Context, clientVirtualIP, clientVirtualIPv6 string, connectionID int) (sql.Result, error)

	// SetConnectionConnected updates virtual_ip / virtual_ip_ipv6 /
	// remote_address / is_connected = true / connected_since = NOW()
	// on the IPSec connection. Used by handleIPSecClientConnected after
	// the stale-VIP cleanup. remote_address may be empty -- callers
	// use SetConnectionConnectedNoAddr for that path so the SQL stays
	// pure-move (the original handler branches on remoteAddress != "").
	SetConnectionConnected(ctx context.Context, connectionID int, clientVirtualIP string, clientVirtualIPv6 interface{}, remoteAddress string) error

	// SetConnectionConnectedNoAddr mirrors SetConnectionConnected but
	// omits the remote_address column. Preserves the original
	// handler's branching: when strongSwan reports no remote_address
	// for a peer (rare, e.g. anonymous IKE), the UPDATE doesn't touch
	// that column rather than clearing it.
	SetConnectionConnectedNoAddr(ctx context.Context, connectionID int, clientVirtualIP string, clientVirtualIPv6 interface{}) error

	// FindConnectionForDisconnect* methods are siblings of the
	// FindConnection* family above, but project (id, virtual_ip)
	// instead of (id, interface_id, interface_role) because the
	// disconnect path needs the stored VIP for routing teardown
	// rather than role information.
	FindConnectionForDisconnectByRemoteIDRow(ctx context.Context, interfaceName, agentID, remoteID string) *sql.Row
	FindConnectionForDisconnectByConnectionNameRow(ctx context.Context, interfaceName, agentID, connectionName string) *sql.Row
	FindConnectionForDisconnectByCertCNRow(ctx context.Context, interfaceName, agentID, commonName string) *sql.Row
	FindAnyConnectionForDisconnectOnInterfaceRow(ctx context.Context, interfaceName, agentID string) *sql.Row

	// MarkConnectionDisconnected sets is_connected = false and clears
	// connected_since on the IPSec connection but PRESERVES virtual_ip
	// so the 30s grace-window reconnect handler can detect "routing
	// still intact". Used by handleIPSecClientDisconnected's
	// immediate-status-update step (the actual VIP clear happens 30s
	// later in the grace-window timer).
	MarkConnectionDisconnected(ctx context.Context, connectionID int) error

	// GetRoutingRuleForConnectionRow returns *sql.Row for the IPSec-
	// connection routing rule (id, routing_policy,
	// routing_provider_peer_id, openvpn_exit_id, ipsec_overlay_exit_id,
	// enabled). Pattern-D row-handoff scoped to client_protocol =
	// 'ipsec' AND enabled = true.
	GetRoutingRuleForConnectionRow(ctx context.Context, connID int) *sql.Row

	// GetIPSecExitDetailsRow returns *sql.Row for an IPSec overlay
	// exit (exit_name, network_namespace). Used by
	// setupIPSecRoutingViaIPSecExit.
	GetIPSecExitDetailsRow(ctx context.Context, exitID int) *sql.Row

	// GetConnectionInterfaceAndProviderRow returns *sql.Row for the
	// (interface_id, overlay_provider_interface_id) pair used by
	// applyDynamicIPSecRouting. Filters out rows with NULL provider.
	GetConnectionInterfaceAndProviderRow(ctx context.Context, connID int) *sql.Row

	// GetInterfaceIDByNameAndAgentRow returns *sql.Row for the (id)
	// scan used by storeIPSecConnectionEvent's fallback interface
	// lookup. LIMIT 1 keeps the result deterministic if duplicates
	// somehow exist on the same agent.
	GetInterfaceIDByNameAndAgentRow(ctx context.Context, interfaceName, agentID string) *sql.Row

	// SetRoutingRuleOpenVPNExit rewrites the routing rule to point at
	// an OpenVPN exit_id, clearing routing_provider_peer_id and
	// stamping exit_protocol = 'openvpn'. Used by applyDynamicIPSecRouting
	// when the dynamic selector picks an OpenVPN exit.
	SetRoutingRuleOpenVPNExit(ctx context.Context, exitID, ruleID int) error

	// SetRoutingRuleWireGuardExit rewrites the routing rule to point
	// at a WireGuard exit peer_id, clearing openvpn_exit_id and
	// stamping exit_protocol = 'wireguard'. Used by
	// applyDynamicIPSecRouting when the dynamic selector picks a
	// WireGuard exit.
	SetRoutingRuleWireGuardExit(ctx context.Context, exitPeerID, ruleID int) error

	// InsertRoutingEvent appends an audit row to routing_events for an
	// IPSec auto-routing decision. Pattern: 'ipsec_routing_via_<protocol>'
	// event_type, trigger 'ipsec_client_connected', success bool.
	InsertRoutingEvent(ctx context.Context, agentID, eventType string, connectionID, exitID int, routingPolicy, triggerType string, success bool) error

	// GetConnectionInterfaceProviderAndPolicyRow returns *sql.Row for
	// the (interface_id, overlay_provider_interface_id,
	// overlay_routing_policy) triple used by autoCreateIPSecRoutingRule.
	// Identical join shape to GetConnectionInterfaceAndProviderRow but
	// projects the interface-level policy column too (used to honor
	// the operator's geo_nearest / round_robin / manual choice rather
	// than always defaulting to lowest_latency).
	GetConnectionInterfaceProviderAndPolicyRow(ctx context.Context, connID int) *sql.Row

	// GetExistingRoutingRuleRow returns *sql.Row for
	// (id, routing_policy, routing_provider_peer_id) of a
	// peer_routing_rules row that already exists for this IPSec
	// connection. Pattern-D row-handoff used as the short-circuit
	// guard in autoCreateIPSecRoutingRule to avoid overwriting a
	// twin-cloned operator-set policy.
	GetExistingRoutingRuleRow(ctx context.Context, connID int) *sql.Row

	// GetTwinSourceRoutingPolicyRow returns *sql.Row for the
	// routing_policy of the SOURCE-side connection of a twin clone
	// (resolved via interface_twins + matching connection_name).
	// Pattern-D row-handoff used by autoCreateIPSecRoutingRule when
	// neither the interface-level policy nor a pre-existing rule is
	// set: inherit the source's policy so geo_nearest / round_robin /
	// manual choices propagate across twin cross-agent creation.
	GetTwinSourceRoutingPolicyRow(ctx context.Context, connID int) *sql.Row

	// InsertAutoRoutingRule inserts a peer_routing_rules row with
	// ON CONFLICT DO NOTHING RETURNING id. Used by
	// autoCreateIPSecRoutingRule as the INSERT path. sql.ErrNoRows
	// from the RETURNING means "lost the INSERT race -- another
	// goroutine created the row"; the caller logs and falls through.
	InsertAutoRoutingRuleRow(ctx context.Context, serverInterfaceID, connID, exitPeerID int, policy string) *sql.Row

	// HealthyOverlayExitsRows returns *sql.Rows for the multi-row
	// "healthy IPSec overlay exits for an agent" query. Filter:
	// active + healthy/degraded. Pattern-D row-handoff.
	HealthyOverlayExitsRows(ctx context.Context, agentID string) (*sql.Rows, error)

	// AllOverlayExitsForUIRows returns *sql.Rows for every IPSec
	// overlay exit on an agent (no health filter). Strict contract:
	// do NOT call from auto-selection paths -- the UI-only counterpart
	// to HealthyOverlayExitsRows.
	AllOverlayExitsForUIRows(ctx context.Context, agentID string) (*sql.Rows, error)

	// SetInterfaceCAAndCert wires both ca_id and local_cert_id onto
	// the ipsec_interfaces row, stamping updated_at = NOW(). Used by
	// the auto-PKI link path in cmd/gateway/ipsec_interfaces_api.go's
	// linkCertToInterface when an end-entity cert was provisioned
	// alongside the CA.
	SetInterfaceCAAndCert(ctx context.Context, interfaceID, caID, certID int) error

	// SetInterfaceCA wires only ca_id (no local_cert_id) onto the
	// ipsec_interfaces row, stamping updated_at = NOW(). Used by the
	// same auto-PKI path when only the CA reference needs to be
	// recorded -- e.g. when end-entity cert provisioning failed but
	// the CA link should still be persisted.
	SetInterfaceCA(ctx context.Context, interfaceID, caID int) error

	// InsertControlEvent appends an audit row to ipsec_control_events
	// for start/stop/restart/autostart IPSec control-plane actions.
	// Fire-and-forget at the call site -- the audit-log failure is
	// logged at warning level but does not block the control action
	// itself.
	InsertControlEvent(ctx context.Context, agentID, interfaceName, action string, success bool, details, userAgent, clientIP string) error

	// GetInterfacePoolDNSAndAgent fetches an ipsec_interfaces row's
	// push_dns array, agent_id, and virtual_ip_pool_ipv6 column. Used
	// by the swanctl override-builder to decide whether v6 SAs should
	// be advertised and to resolve pool DNS servers reachable through
	// the tunnel. The original COALESCE handling (default empty
	// array, default empty agent id) is preserved at the SQL layer.
	GetInterfacePoolDNSAndAgent(ctx context.Context, ifaceID int) (pushDNS []string, agentID string, virtualIPPoolIPv6 sql.NullString, err error)

	// GetCertificatePEM returns the certificate_pem column for an
	// ipsec_certificates row by id. Empty string if the row is missing
	// (caller checks for "" before parsing). Used by extractCertSubjectDN
	// when building strongSwan-format identity strings.
	GetCertificatePEM(ctx context.Context, certID int) (string, error)

	// GetCertificateCommonName returns common_name for an
	// ipsec_certificates row by id. Used to derive the on-disk swanctl
	// cert-file basename from a DB-stored cert reference. Empty
	// string + nil err means the row exists but the column is empty;
	// caller treats both that case and err != nil as "unresolvable".
	GetCertificateCommonName(ctx context.Context, certID int) (string, error)

	// GetCertificateAuthorityName returns name for an
	// ipsec_certificate_authorities row by id. Same shape and
	// semantics as GetCertificateCommonName -- used to derive the
	// swanctl x509ca basename from a DB-stored CA reference.
	GetCertificateAuthorityName(ctx context.Context, caID int) (string, error)

	// GetInterfaceIDByName returns the ipsec_interfaces.id for the
	// agent/name pair. Used by getIPSecInterfaceByName as the
	// hand-off to GetInterfaceByID. sql.ErrNoRows on miss.
	GetInterfaceIDByName(ctx context.Context, agentID, name string) (int, error)

	// GetInterfaceRowByID owns the heavy 55-column "interface +
	// CA-name + connection-count + connected-count" SELECT used by
	// the CRUD getIPSecInterfaceByID handler. Returns *sql.Row so the
	// caller can Scan into its package-local IPSecInterface struct;
	// the SQL string moves out of cmd/gateway while the cross-package
	// struct coupling stays where it lives. This is a deliberate
	// pure-move concession noted in
	// docs/gateway_refactor_plan.md "Pattern-D: row-handoff" -- the
	// Scan stays at the handler; only the SQL string moves.
	GetInterfaceRowByID(ctx context.Context, id int) *sql.Row

	// QueryEAPUsersByInterfaceID returns *sql.Rows from the
	// "enabled EAP users for this interface" SELECT used by the
	// IPSec start/restart handler when assembling the agent payload.
	// Caller owns the rows.Close() and the per-row Scan (which
	// deserializes password_encrypted through the package-main
	// EncryptedString tolerant decoder).
	QueryEAPUsersByInterfaceID(ctx context.Context, ifaceID int) (*sql.Rows, error)

	// QueryConnectionsWithBypassNetworksByInterfaceID returns *sql.Rows
	// from the DISTINCT-and-EXISTS query in
	// buildIPSecConnectionTSOverrides: connections on the given
	// interface that (a) have a non-empty remote_id and (b) have at
	// least one enabled ipsec_bypass_networks row. Caller scans (id,
	// remote_id, remote_cert_id) per row.
	QueryConnectionsWithBypassNetworksByInterfaceID(ctx context.Context, ifaceID int) (*sql.Rows, error)

	// InsertInterfaceRow owns the 36-parameter INSERT ... RETURNING
	// SQL for createIPSecInterface. Pattern-D row-handoff: the SQL
	// string moves to the repository, but the variadic args list is
	// composed at the handler because the column-to-parameter mapping
	// (including pq.Array wraps and pointer-vs-value semantics) is
	// type-coupled to the handler-local CreateIPSecInterfaceRequest
	// struct. The returned *sql.Row carries the RETURNING id,
	// created_at, updated_at trio.
	InsertInterfaceRow(ctx context.Context, args ...interface{}) *sql.Row

	// UpdateInterfacePartial owns the 24-COALESCE-parameter partial-
	// UPDATE SQL for updateIPSecInterface. Pattern-D variant: returns
	// (sql.Result, error) because the UPDATE has no RETURNING -- the
	// handler ignores rows affected at the call site and re-loads the
	// row via GetInterfaceRowByID. SQL preserved verbatim including
	// COALESCE-wraps on every settable column and the embedded
	// numeric placeholders ($25 used out of order to keep the
	// virtual_ip_pool_ipv6 column adjacent to its v4 sibling).
	UpdateInterfacePartial(ctx context.Context, args ...interface{}) (sql.Result, error)

	// LoadConnectionPushDNS returns the push_dns array of the interface the
	// connection belongs to. Used by the SA-monitor's client-connected
	// handler. Empty array (not nil) on missing push_dns thanks to the
	// COALESCE in the original query.
	LoadConnectionPushDNS(ctx context.Context, connID int) ([]string, error)

	// GetConnectionVirtualIP returns the virtual_ip column of an
	// ipsec_connections row. Used by the connected-handler to detect VIP
	// changes that require old-route cleanup.
	GetConnectionVirtualIP(ctx context.Context, connID int) (sql.NullString, error)

	// InsertConnectionEvent records an ipsec_connection_events audit row.
	// created_at is populated by the SQL itself via NOW(); pass the wall
	// clock-independent fields the caller has already extracted from the
	// agent's event payload.
	InsertConnectionEvent(ctx context.Context, evt ConnectionEvent) error

	// DeleteConnectionsByInterfaceID removes every ipsec_connections row
	// that references the given interface. Paired with DeleteInterface at
	// the deleteIPSecInterface call site; the original handler logs a
	// warning if this fails but still proceeds to DeleteInterface.
	DeleteConnectionsByInterfaceID(ctx context.Context, ifaceID int) error

	// DeleteInterface removes the ipsec_interfaces row itself.
	DeleteInterface(ctx context.Context, ifaceID int) error

	// SetInterfaceStatus updates the status column on ipsec_interfaces and
	// touches updated_at. Used by the SA-monitor and admin handlers.
	SetInterfaceStatus(ctx context.Context, ifaceID int, status string) error

	// SetInterfaceAutostart flips the autostart column and touches updated_at.
	SetInterfaceAutostart(ctx context.Context, ifaceID int, enabled bool) error

	// DeleteEAPUser removes an ipsec_eap_users row by id.
	DeleteEAPUser(ctx context.Context, userID int) error

	// LoadCertificateAuthorityForClone returns the source CA's name,
	// agent_id, certificate PEM (COALESCE of ca_certificate / legacy
	// ca_cert), and encrypted key blob. Used by the twin/clone PKI flow
	// before duplicating the row onto another agent.
	LoadCertificateAuthorityForClone(ctx context.Context, caID int) (CertificateAuthorityClone, error)

	// GetFirstInterfaceNameForCA returns one interface_name from any
	// interface on the given agent that points at the CA. Used to recover
	// the CA-label prefix for derive_twin_ca_name. Returns Valid=false if
	// no interface is found; the caller falls back to a default name.
	GetFirstInterfaceNameForCA(ctx context.Context, caID int, agentID string) (sql.NullString, error)

	// FindCAByAgentAndCert returns the (id, name) of a CA row already
	// present on the target agent with the same certificate PEM, if any.
	// Used for idempotent clone-detection. Returns id=0, name="" on miss.
	FindCAByAgentAndCert(ctx context.Context, agentID, certPEM string) (id int, name string, err error)

	// RenameCertificateAuthority updates ipsec_certificate_authorities.name
	// and touches updated_at. Used during twin-clone to relabel the
	// duplicated CA.
	RenameCertificateAuthority(ctx context.Context, caID int, newName string) error

	// GetAgentDNSServers returns the 4 nullable DNS columns (ipv4
	// primary/secondary + ipv6 primary/secondary) of an agent's
	// agent_configurations row. Keyed by agent_id (UNIQUE), NOT by
	// interface name: ipsec_interfaces is unique only on
	// (agent_id, interface_name) and a twin keeps the source's
	// interface_name, so a by-name join hands the twin's profile the
	// SOURCE agent's resolvers. Used by the mobile-profile builders.
	GetAgentDNSServers(ctx context.Context, agentID string) (InterfaceDNSServers, error)

	// GetInterfacePublicCertDomain returns ipsec_interfaces.public_cert_domain
	// for the given interface id, '' when the interface presents a self-signed
	// server cert.
	GetInterfacePublicCertDomain(ctx context.Context, interfaceID int) (string, error)

	// ListTwinEntitiesByInterfaceRows returns *sql.Rows for the
	// per-interface entity enumeration used by twin_autosync.go's
	// listTwinEntities (ipsec branch). Three-column projection:
	// (id, COALESCE(connection_name, remote_id, ''), ''). The empty
	// third column preserves the (id, name, pub) shape shared across
	// protocols. IPSec delete is synchronous (no pending_deletion
	// flag) so no exclusion filter is needed -- once the handler
	// returns the row is already gone.
	ListTwinEntitiesByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error)

	// SyncConnectionFieldsToClone copies the source ipsec_connections
	// row's syncable (non-secret, non-identity) fields onto a matched
	// clone connection. The UPDATE is IS-DISTINCT-FROM-guarded so the
	// row -- and the returned rows-affected -- only change on an
	// actual divergence, keeping a steady-state reconcile from
	// triggering a needless re-deploy. Returns (changed, error)
	// where changed == (RowsAffected > 0). Excluded fields:
	// connection_name (match key), remote_cert_id (clone owns its
	// own mirrored cert), psk/eap secrets (agent-key sealed), user_id.
	SyncConnectionFieldsToClone(ctx context.Context, srcConnID, cloneConnID int) (bool, error)

	// SyncInterfaceFieldsToClone copies the source ipsec_interfaces
	// row's syncable crypto/timing config onto a matched clone
	// interface. IS-DISTINCT-FROM-guarded. Returns (changed, error)
	// where changed == (RowsAffected > 0). Agent-/network-/PKI-
	// specific columns (agent_id, interface_name, listen addrs,
	// virtual_ip_pool, ca_id, local_cert_id, local_id) are NOT
	// synced -- the clone keeps its own re-homed identity.
	SyncInterfaceFieldsToClone(ctx context.Context, srcID, cloneID int) (bool, error)

	// EnumerateCloneCAIDsByTwinChainRows returns *sql.Rows with the
	// single-column DISTINCT ci.ca_id projection used by
	// propagateIPSecCertRevocationToTwins. Distinct from the
	// 2-column EnumerateCloneCAsWithAgentByTwinChainRows because
	// the revoke path only needs the clone CA id (DB flag flip
	// only -- no agent push).
	EnumerateCloneCAIDsByTwinChainRows(ctx context.Context, srcCAID int) (*sql.Rows, error)

	// RevokeCertsOnCloneCAByCN marks every non-revoked cert on a
	// given clone CA with a matching common_name as revoked, stamps
	// revoked_at = NOW() and persists the revocation reason. Returns
	// rowsAffected so the caller can decide whether to log a
	// successful propagation. NOT idempotent on revoked_at -- the
	// "revoked = false" guard prevents re-stamping.
	RevokeCertsOnCloneCAByCN(ctx context.Context, cloneCAID int, commonName, reason string) (int64, error)

	// EnumerateCloneCAsWithAgentByTwinChainRows returns *sql.Rows
	// with the 2-column DISTINCT (ci.ca_id, cca.agent_id) projection
	// used by propagateIPSecCertRegenToTwins. Distinct from the
	// 1-column EnumerateCloneCAIDsByTwinChainRows because the regen
	// path also needs the clone agent id for the cert-deploy push.
	EnumerateCloneCAsWithAgentByTwinChainRows(ctx context.Context, srcCAID int) (*sql.Rows, error)

	// GetCertificateForRegenPropagationRow returns *sql.Row with the
	// 10-column source-cert + source-CA-agent projection used by
	// propagateIPSecCertRegenToTwins. Joins ipsec_certificates to
	// ipsec_certificate_authorities to fetch the source CA's
	// agent_id (needed for the key-envelope re-seal). Pattern-D
	// row-handoff -- destination struct mixes string + sql.Null
	// types and lives in package main.
	GetCertificateForRegenPropagationRow(ctx context.Context, certID int) *sql.Row

	// FindLastRevokedCloneCertRow returns *sql.Row with the id of
	// the most recent revoked clone-side cert matching
	// (ca_id, common_name). Used by propagateIPSecCertRegenToTwins
	// to locate the OLD clone cert (just revoked by the revocation-
	// propagation step running just before regen) so its remote_cert_id
	// references can be repointed to the freshly-inserted new cert.
	// Pattern-D row-handoff with sql.NullInt64 receiver.
	FindLastRevokedCloneCertRow(ctx context.Context, cloneCAID int, commonName string) *sql.Row

	// InsertCloneCertificateRow returns *sql.Row from an
	// INSERT ... RETURNING id against ipsec_certificates. Inserts
	// the 9 cert columns: ca_id, common_name, certificate_type,
	// serial_number, certificate_pem, private_key_encrypted,
	// fingerprint_sha256, issued_at, expires_at. Pattern-D so the
	// caller scans the RETURNING id into its local int.
	InsertCloneCertificateRow(ctx context.Context, caID int, commonName, certType, serial, certPEM, privKeyEnc string, fingerprint sql.NullString, issuedAt, expiresAt sql.NullTime) *sql.Row

	// RepointConnectionsToCloneCert updates every ipsec_connections
	// row whose remote_cert_id points at the old (just revoked) clone
	// cert to point at the new clone cert + touches updated_at.
	// Returns rowsAffected so the caller can log whether anything
	// was repointed (zero is fine -- the autosync field engine will
	// catch up via connection_name match anyway).
	RepointConnectionsToCloneCert(ctx context.Context, newCertID int, oldCertID int64) (int64, error)

	// CountEnabledInterfacesByAgent returns COUNT(*) of
	// ipsec_interfaces rows for an agent with is_enabled=true.
	// Used by detectAvailableProtocols' capability sniff. Same
	// semantic as the OpenVPN twin (0 = no protocol).
	CountEnabledInterfacesByAgent(ctx context.Context, agentID string) (int, error)

	// FirstEnabledInterfaceByAgentRow returns *sql.Row with the
	// 4-column projection (id, interface_name,
	// COALESCE(ike_proposals,'aes256gcm16-sha384-ecp384'),
	// COALESCE(esp_proposals,'aes256gcm16-sha384')) for the first
	// enabled IPSec interface on an agent (ORDER BY id ASC LIMIT 1).
	// Used by provisionConnectIPSec. Pattern-D row-handoff.
	FirstEnabledInterfaceByAgentRow(ctx context.Context, agentID string) *sql.Row

	// InsertConnectConnectionRow returns *sql.Row from
	// INSERT INTO ipsec_connections (...) RETURNING id used by
	// provisionConnectIPSec. The literal device_type='connect'
	// distinguishes Connect-enrollment connections from regular
	// per-user connections, so the agent-side cleanup logic can
	// recognize them.
	InsertConnectConnectionRow(ctx context.Context, interfaceID int, connectionName string) *sql.Row

	// GetConnectionCertBlobRow returns *sql.Row with the 3-column
	// cert blob projection (COALESCE(ca.ca_cert_pem,''),
	// COALESCE(conn.certificate_pem,''),
	// COALESCE(conn.private_key_encrypted,'')) for a connection.
	// Used by provisionConnectIPSec. LEFT joins to ipsec_interfaces
	// + ipsec_certificate_authorities so the call succeeds even
	// when the agent hasn't issued the cert yet -- the COALESCEs
	// hand back blanks and the caller decides whether to ship the
	// config.
	GetConnectionCertBlobRow(ctx context.Context, connectionID int) *sql.Row

	// GetConnectConnectionByPeerRow returns *sql.Row with the 9-column
	// projection (conn.id, agent endpoint, remote_id, local_id, ike,
	// esp, ca_cert, conn cert, conn private key) for the IPSec
	// connection linked to a wireguard_peers row via
	// connection_name = (SELECT peer_name FROM wireguard_peers
	// WHERE id=$1). Used by getConnectIPSecConfig. Pattern-D
	// row-handoff.
	GetConnectConnectionByPeerRow(ctx context.Context, peerID int, agentID string) *sql.Row

	// GetConnectionForRoutingApplyRow returns *sql.Row with the
	// 6-col projection (virtual_ip, virtual_ip_ipv6, interface_name,
	// agent_id, interface_role, COALESCE(push_dns, '{}')) for the
	// IPSec routing-apply hot path. Both virtual_ip and
	// virtual_ip_ipv6 are exposed so the agent can install
	// symmetric v4 + v6 source rules / VIP MASQ entries. The
	// COALESCE on push_dns hands an empty array (not NULL) so the
	// caller can pq.StringArray-scan unconditionally.
	GetConnectionForRoutingApplyRow(ctx context.Context, connectionID int) *sql.Row

	// GetOverlayExitDetailsRow returns *sql.Row with the 3-col
	// projection (exit_name, network_namespace, is_active) for a
	// single ipsec_overlay_exits row. Used by the IPSec routing-
	// apply hot path to validate the chosen exit before issuing
	// the agent command. Pattern-D row-handoff so the caller
	// distinguishes sql.ErrNoRows from other failures.
	GetOverlayExitDetailsRow(ctx context.Context, exitID int) *sql.Row

	// DeleteIPSecRoutingRulesByConnection clears the
	// peer_routing_rules row for an IPSec connection filtered to
	// client_protocol = 'ipsec'. Returns rowsAffected so the
	// caller can report a meaningful count (the remove handler
	// uses it; the apply handler ignores it). Distinct from
	// DeleteConnectionRoutingRules because the latter doesn't
	// carry the client_protocol filter.
	DeleteIPSecRoutingRulesByConnection(ctx context.Context, connectionID int) (int64, error)

	// InsertIPSecRoutingRuleViaInterfaceRow returns *sql.Row from
	// INSERT INTO peer_routing_rules SELECT ... RETURNING id with
	// the server_interface_id pulled from the connection's parent
	// interface's overlay_provider_interface_id via JOIN. The
	// SELECT subquery is preserved verbatim; if the JOIN finds no
	// row the INSERT yields zero rows and Scan returns
	// sql.ErrNoRows, which the caller treats as "fall through to
	// the fallback insert".
	InsertIPSecRoutingRuleViaInterfaceRow(ctx context.Context, connectionID, exitID int, routingPolicy string) *sql.Row

	// InsertIPSecRoutingRuleFallbackRow returns *sql.Row from
	// INSERT INTO peer_routing_rules SELECT ... RETURNING id with
	// the server_interface_id pulled from any wireguard_interfaces
	// row (LIMIT 1). Used by the IPSec routing-apply hot path's
	// fallback branch when the proper interface lookup yields no
	// rows.
	InsertIPSecRoutingRuleFallbackRow(ctx context.Context, connectionID, exitID int, routingPolicy string) *sql.Row

	// GetConnectionVIPsAndAgentRow returns *sql.Row with the
	// 3-col projection (virtual_ip, virtual_ip_ipv6, agent_id)
	// used by the IPSec routing-remove handler. Both VIPs are
	// exposed so the agent can tear down v4 AND v6 source rules
	// / VIP MASQ symmetrically.
	GetConnectionVIPsAndAgentRow(ctx context.Context, connectionID int) *sql.Row

	// GetClientRoutingAssignmentFnRow returns *sql.Row with the
	// 7-col projection from the get_client_routing_assignment
	// Postgres function. Used by HandleGetIPSecConnectionRouting
	// to surface the current routing assignment to the UI.
	// Pattern-D row-handoff so the caller distinguishes
	// sql.ErrNoRows + NULL-exit_id from real failures.
	GetClientRoutingAssignmentFnRow(ctx context.Context, connectionID int) *sql.Row

	// InsertBypassNetworkWithPriorityRow returns *sql.Row from
	// INSERT INTO ipsec_bypass_networks (...) RETURNING id used by
	// HandleAddIPSecBypassNetwork. Distinct from
	// InsertConnectionBypassNetwork because that method literally
	// fixes enabled=true and priority=100 with ON CONFLICT DO
	// NOTHING; this method parameterizes priority + description,
	// has no ON CONFLICT, and returns the inserted id (the caller
	// surfaces it in the JSON response).
	InsertBypassNetworkWithPriorityRow(ctx context.Context, connectionID int, network, description string, priority int, networkType string) *sql.Row

	// DeleteBypassNetworkByIDAndConnection removes an
	// ipsec_bypass_networks row by (id, connection_id). Returns
	// rowsAffected so HandleDeleteIPSecBypassNetwork can return
	// 404 when nothing matched.
	DeleteBypassNetworkByIDAndConnection(ctx context.Context, networkID, connectionID int) (int64, error)

	// ListEnabledBypassNetworksByTypeRows returns *sql.Rows with
	// the single-column (network) projection for enabled bypass
	// networks of a given type. Distinct from the existing
	// BypassNetworksByConnectionAndTypeRows method:
	//   - this method returns network only (1 col)
	//   - it filters enabled = true at SQL level
	//   - ORDER BY priority ASC only (no secondary created_at)
	// Used by getIPSecNetworksByType to assemble the agent-side
	// bypass list.
	ListEnabledBypassNetworksByTypeRows(ctx context.Context, connectionID int, networkType string) (*sql.Rows, error)

	// GetConnectionVIPsAgentAndInterfaceRow returns *sql.Row with
	// the 4-col projection (virtual_ip, virtual_ip_ipv6,
	// agent_id, interface_id) used by syncIPSecBypassNetworksToAgent
	// to assemble the agent command payload. Distinct from
	// GetConnectionVIPsAndAgentRow because this variant also
	// projects interface_id.
	GetConnectionVIPsAgentAndInterfaceRow(ctx context.Context, connectionID int) *sql.Row

	// GetInterfaceForCloneTargetRow returns *sql.Row with the 5-col
	// projection (id, interface_name, agent_id, '' literal for
	// address, COALESCE(interface_role, 'server')) for the IPSec
	// branch of loadTargetInterface. The empty-string literal for
	// the third column preserves the row shape shared across
	// WG/OpenVPN/IPSec protocols.
	GetInterfaceForCloneTargetRow(ctx context.Context, interfaceID int) *sql.Row

	// CountOverlayProvidersFiltered returns COUNT(*) of
	// ipsec_overlay_providers rows matching the optional agent_id
	// + provider_type filters. Twin of ListOverlayProvidersRows --
	// both share the same dynamic-WHERE pattern, but COUNT is
	// emitted separately for the pagination total surfaced in the
	// list-handler JSON response.
	CountOverlayProvidersFiltered(ctx context.Context, filter IPSecOverlayProviderListFilter) (int, error)

	// ListOverlayProvidersRows returns *sql.Rows for the paginated
	// 19-col projection used by getIPSecOverlayProviders. SQL is
	// built dynamically: 1=1-anchored WHERE extended with optional
	// AND clauses, ORDER BY p.created_at DESC, LIMIT $N OFFSET $M.
	// The COALESCE-wrapped exit_count + active_exit_count subqueries
	// are preserved verbatim.
	ListOverlayProvidersRows(ctx context.Context, filter IPSecOverlayProviderListFilter) (*sql.Rows, error)

	// GetOverlayProviderByIDRow returns *sql.Row with the 19-col
	// projection used by getIPSecOverlayProviderByID. Pattern-D
	// row-handoff so the caller scans into a struct with mixed
	// pointer / array / time receivers.
	GetOverlayProviderByIDRow(ctx context.Context, providerID int) *sql.Row

	// InsertOverlayProviderRow returns *sql.Row from
	// INSERT INTO ipsec_overlay_providers (...) RETURNING
	// (id, created_at, updated_at). 14 column binding.
	InsertOverlayProviderRow(ctx context.Context, agentID, name, providerType string, description *string, authMethod string, usernameEnc, passwordEnc, pskEnc, certificateEnc, privateKeyEnc *string, caCertificate *string, ikeProposals, espProposals interface{}, enabled bool) *sql.Row

	// UpdateOverlayProvider migrates the COALESCE-guarded UPDATE
	// used by updateIPSecOverlayProvider. Every COALESCE($N, col)
	// preserves the existing value when the caller passes NULL.
	// Field types are interface{} to mirror the source's actual
	// types verbatim: Name/ProviderType/AuthMethod are strings
	// (so the COALESCE is a no-op for those), Description is
	// *string (where COALESCE genuinely fires), arrays are
	// pq.Array-wrapped, Enabled is bool.
	UpdateOverlayProvider(ctx context.Context, providerID int, name, providerType, description, authMethod, ikeProposals, espProposals, enabled interface{}) error

	// CountOverlayExitsFiltered returns COUNT(*) of
	// ipsec_overlay_exits matching the optional provider_id +
	// country_code + is_active + health_status filters. Twin of
	// ListOverlayExitsRows.
	CountOverlayExitsFiltered(ctx context.Context, filter IPSecOverlayExitListFilter) (int, error)

	// ListOverlayExitsRows returns *sql.Rows for the paginated
	// 23-col projection used by getIPSecOverlayExits. SQL is built
	// dynamically: 1=1-anchored WHERE extended with optional AND
	// clauses, ORDER BY e.weight DESC, e.created_at DESC, LIMIT $N
	// OFFSET $M.
	ListOverlayExitsRows(ctx context.Context, filter IPSecOverlayExitListFilter) (*sql.Rows, error)

	// GetOverlayExitByIDRow returns *sql.Row with the 23-col
	// projection used by getIPSecOverlayExitByID. Pattern-D
	// row-handoff.
	GetOverlayExitByIDRow(ctx context.Context, exitID int) *sql.Row

	// FindOverlayInterfaceForProviderRow returns *sql.Row with the
	// 1-col interface_id from ipsec_interfaces filtered to
	// interface_role = 'overlay_providers' for the agent that owns
	// the given provider. Used by createIPSecOverlayExit to auto-
	// resolve interface_id. Pattern-D so the caller distinguishes
	// "no matching overlay-providers interface" from other failures.
	FindOverlayInterfaceForProviderRow(ctx context.Context, providerID int) *sql.Row

	// InsertOverlayExitRow returns *sql.Row from
	// INSERT INTO ipsec_overlay_exits (...) RETURNING
	// (id, created_at, updated_at). 14 column binding.
	InsertOverlayExitRow(ctx context.Context, providerID int, interfaceID *int, exitName string, serverHostname string, serverPort int, countryCode, city, remoteID *string, localTS, remoteTS interface{}, weight int, networkNamespace, vethHostIP, vethNsIP *string) *sql.Row

	// UpdateOverlayExitStatus migrates the dual SQL branches of
	// updateIPSecOverlayExitStatus. When isActive=true an extra
	// last_connected_at = NOW() column is written; when false it
	// is omitted. The method takes isActive and branches internally
	// so the caller doesn't need to know about the two SQL strings.
	UpdateOverlayExitStatus(ctx context.Context, exitID int, isActive bool, healthStatus string) error

	// FindCAByAgentAndNameExceptIDRow returns *sql.Row with the
	// single-column id of an ipsec_certificate_authorities row
	// matching (agent_id, name) and NOT having the given id.
	// Used by ensureIPSecCAForAgent's rename-collision guard.
	// Pattern-D row-handoff so the caller distinguishes
	// sql.ErrNoRows ("no collision") from other failures.
	FindCAByAgentAndNameExceptIDRow(ctx context.Context, agentID, name string, excludeID int) *sql.Row

	// FindCAIDByAgentAndNameRow returns *sql.Row with the single-
	// column id of an ipsec_certificate_authorities row matching
	// (agent_id, name). Used by ensureIPSecCAForAgent's UNIQUE-
	// constraint collision check.
	FindCAIDByAgentAndNameRow(ctx context.Context, agentID, name string) *sql.Row

	// InsertCloneCertificateAuthorityRow returns *sql.Row from the
	// large INSERT...SELECT...RETURNING id used by
	// ensureIPSecCAForAgent. SQL preserved verbatim including the
	// 27-column projection with mixed parameter + source-column
	// references. The $5 placeholder is written to BOTH ca_cert
	// and ca_certificate columns to support legacy and current
	// readers.
	InsertCloneCertificateAuthorityRow(ctx context.Context, targetAgentID, name, tgtKey string, srcCAID int, caCertPEM string) *sql.Row

	// GetSourceIPSecCertForCloneRow returns *sql.Row with the
	// 6-col projection used by cloneIPSecCertUnderCA's source-cert
	// load. JOIN to ipsec_certificate_authorities for the
	// source-agent id (needed for the key-envelope re-encrypt).
	GetSourceIPSecCertForCloneRow(ctx context.Context, certID int) *sql.Row

	// FindIPSecCertByFingerprintRow returns *sql.Row with the
	// single-col id of an ipsec_certificates row matching
	// (ca_id, fingerprint_sha256). Used by cloneIPSecCertUnderCA's
	// idempotency check.
	FindIPSecCertByFingerprintRow(ctx context.Context, caID int, fingerprintSHA256 string) *sql.Row

	// FindIPSecCertByPEMRow returns *sql.Row with the single-col id
	// of an ipsec_certificates row matching (ca_id,
	// certificate_pem). Used by cloneIPSecCertUnderCA's secondary
	// idempotency check (when the source cert has no fingerprint).
	FindIPSecCertByPEMRow(ctx context.Context, caID int, certificatePEM string) *sql.Row

	// InsertCloneIPSecCertRow returns *sql.Row from the
	// INSERT...SELECT...RETURNING id used by cloneIPSecCertUnderCA.
	InsertCloneIPSecCertRow(ctx context.Context, newCAID int, tgtStoredKey string, srcCertID int) *sql.Row

	// GetInterfacePKIRefsRow returns *sql.Row with the 4-col
	// projection (ca_id, local_cert_id, interface_name, local_id)
	// for an ipsec_interfaces row. Used by
	// cloneIPSecPKIForInterface's source-interface load.
	GetInterfacePKIRefsRow(ctx context.Context, interfaceID int) *sql.Row

	// GetInterfaceNameAndLocalIDRow returns *sql.Row with the
	// 2-col projection (interface_name, local_id) for an
	// ipsec_interfaces row. Used by cloneIPSecPKIForInterface
	// to read the clone's own name + the local_id the migration
	// copied verbatim.
	GetInterfaceNameAndLocalIDRow(ctx context.Context, interfaceID int) *sql.Row

	// GetAgentPublicFQDNRow returns *sql.Row with the single-col
	// public_fqdn from agent_configurations. Used by
	// cloneIPSecPKIForInterface to resolve the target agent's
	// public hostname for the freshly-issued twin server cert's
	// SAN list. Pattern-D so the caller distinguishes
	// sql.ErrNoRows ("no public_fqdn set") from other failures.
	GetAgentPublicFQDNRow(ctx context.Context, agentID string) *sql.Row

	// CountCertificateAuthoritiesFiltered returns COUNT(*) of
	// ipsec_certificate_authorities matching the optional agent_id
	// filter. Twin of ListCertificateAuthoritiesRows.
	CountCertificateAuthoritiesFiltered(ctx context.Context, filter IPSecCAListFilter) (int, error)

	// ListCertificateAuthoritiesRows returns *sql.Rows for the
	// paginated 21-col projection used by getIPSecCAs. Includes
	// a COALESCE-wrapped certificate_count subquery.
	ListCertificateAuthoritiesRows(ctx context.Context, filter IPSecCAListFilter) (*sql.Rows, error)

	// GetCertificateAuthorityByIDRow returns *sql.Row with the
	// 21-col projection used by getIPSecCAByID. Same projection as
	// ListCertificateAuthoritiesRows.
	GetCertificateAuthorityByIDRow(ctx context.Context, caID int) *sql.Row

	// InsertCertificateAuthorityRow returns *sql.Row from
	// INSERT INTO ipsec_certificate_authorities (...) RETURNING
	// (id, created_at, updated_at). 16-col binding.
	InsertCertificateAuthorityRow(ctx context.Context, agentID, name, commonName string, organization, organizationalUnit, country, state, locality *string, keyType string, keySize, validityDays int, caCertificate, caKeyEncrypted string, crlDistributionPoints interface{}, issuedAt, expiresAt time.Time) *sql.Row

	// CountCertificatesFiltered returns COUNT(*) of
	// ipsec_certificates matching the required ca_id + optional
	// certificate_type filter.
	CountCertificatesFiltered(ctx context.Context, filter IPSecCertificateListFilter) (int, error)

	// ListCertificatesRows returns *sql.Rows for the paginated
	// 13-col projection used by getIPSecCertificates.
	ListCertificatesRows(ctx context.Context, filter IPSecCertificateListFilter) (*sql.Rows, error)

	// GetCertificateByIDRow returns *sql.Row with the 13-col
	// projection used by getIPSecCertificateByID. Joins
	// ipsec_certificate_authorities for the ca_name column.
	GetCertificateByIDRow(ctx context.Context, certID int) *sql.Row

	// InsertCertificateRow returns *sql.Row from
	// INSERT INTO ipsec_certificates (...) RETURNING (id,
	// created_at). 8-col binding.
	InsertCertificateRow(ctx context.Context, caID int, commonName, certificateType, serialNumber, certificatePEM, privateKeyEncrypted string, issuedAt, expiresAt time.Time) *sql.Row

	// RepointCertRefOnConnectionRemote updates
	// ipsec_connections.remote_cert_id from oldID to newID. One
	// of three methods covering the cert-regen repoint flow;
	// distinct rather than collapsed because the three FK columns
	// live on two distinct tables and the SET clauses differ in
	// the column name.
	RepointCertRefOnConnectionRemote(ctx context.Context, newID, oldID int) error

	// RepointCertRefOnInterfaceLocal updates
	// ipsec_interfaces.local_cert_id from oldID to newID.
	RepointCertRefOnInterfaceLocal(ctx context.Context, newID, oldID int) error

	// RepointCertRefOnInterfaceRemote updates
	// ipsec_interfaces.remote_cert_id from oldID to newID.
	RepointCertRefOnInterfaceRemote(ctx context.Context, newID, oldID int) error

	// IncrementAndReturnCASerial atomically reads and increments
	// the ca_serial column on an ipsec_certificate_authorities row,
	// stamps updated_at = NOW(), and returns the post-increment
	// value via UPDATE ... RETURNING.
	IncrementAndReturnCASerial(ctx context.Context, caID int) (int64, error)

	// --- Clone/move + cross-agent secret migration (peer_clone_move_ipsec.go) ---

	// LoadConnectionForCloneRow returns the full ipsec_connections row
	// (joined to ipsec_interfaces for name/agent/role) used to seed a
	// clone/move (Pattern-D row-handoff; scan target ipsecConnectionSource
	// lives in package main). The psk_encrypted / eap_password_encrypted
	// columns are carried as opaque blobs -- the repository never decrypts.
	LoadConnectionForCloneRow(ctx context.Context, connID int) *sql.Row

	// InsertClonedConnectionRow inserts a cloned ipsec_connections row and
	// returns its id (Pattern-D RETURNING; 24 values variadic). Encrypted
	// secrets pass through as opaque blobs.
	InsertClonedConnectionRow(ctx context.Context, args ...interface{}) *sql.Row

	// CopyConnectionBypassNetworks copies ipsec_bypass_networks rows from a
	// source connection to a new connection (INSERT ... SELECT ... ON
	// CONFLICT DO NOTHING).
	CopyConnectionBypassNetworks(ctx context.Context, newConnID, srcConnID int) error

	// GetConnectionRoutingRuleRow returns the active peer_routing_rules row
	// for a source connection (Pattern-D row-handoff).
	GetConnectionRoutingRuleRow(ctx context.Context, srcConnID int) *sql.Row

	// InsertConnectionRoutingRule inserts a copied peer_routing_rules row
	// for the clone (INSERT ... ON CONFLICT DO NOTHING; 8 values variadic).
	InsertConnectionRoutingRule(ctx context.Context, args ...interface{}) error

	// ListConnectionSecretsRows returns (id, psk_encrypted,
	// eap_password_encrypted) for every connection on an interface, used by
	// the cross-agent re-seal pass (Pattern-D rows-handoff). Blobs only --
	// re-encryption happens in the service.
	ListConnectionSecretsRows(ctx context.Context, interfaceID int) (*sql.Rows, error)

	// ListEAPUserSecretsRows returns (id, password_encrypted) for every
	// ipsec_eap_users row on an interface, used by the cross-agent re-seal
	// pass (Pattern-D rows-handoff). Blobs only.
	ListEAPUserSecretsRows(ctx context.Context, interfaceID int) (*sql.Rows, error)
}

// IPSecCAListFilter carries the optional filter for
// ListCertificateAuthoritiesRows + CountCertificateAuthoritiesFiltered.
type IPSecCAListFilter struct {
	AgentID string // "" = omit
	Limit   int
	Offset  int
}

// IPSecCertificateListFilter carries the filters for
// ListCertificatesRows + CountCertificatesFiltered. CAID is
// required (the certificate list is always scoped to a CA);
// CertificateType is optional.
type IPSecCertificateListFilter struct {
	CAID            int    // required
	CertificateType string // "" = omit
	Limit           int
	Offset          int
}

// IPSecOverlayProviderListFilter carries the optional filters for
// ListOverlayProvidersRows + CountOverlayProvidersFiltered. Empty
// fields are omitted from the WHERE clause.
type IPSecOverlayProviderListFilter struct {
	AgentID      string // "" = omit
	ProviderType string // "" = omit
	Limit        int
	Offset       int
}

// IPSecOverlayExitListFilter carries the optional filters for
// ListOverlayExitsRows + CountOverlayExitsFiltered. Nil pointers
// are omitted from the WHERE clause (matches the source filter
// struct's pointer semantics: a present zero-value still filters).
type IPSecOverlayExitListFilter struct {
	ProviderID   *int
	CountryCode  *string
	IsActive     *bool
	HealthStatus *string
	Limit        int
	Offset       int
}

// InterfaceDNSServers groups the four sql.NullString return fields from
// GetAgentDNSServers.
type InterfaceDNSServers struct {
	IPv4Primary   sql.NullString
	IPv4Secondary sql.NullString
	IPv6Primary   sql.NullString
	IPv6Secondary sql.NullString
}

// CertificateAuthorityClone is the scan target for
// LoadCertificateAuthorityForClone. Field order mirrors the original
// SELECT scan order.
type CertificateAuthorityClone struct {
	Name           string
	AgentID        string
	CertificatePEM string
	EncryptedKey   string
}

// ConnectionEvent groups the columns that
// IPSecRepository.InsertConnectionEvent writes into
// ipsec_connection_events. Field order mirrors the original VALUES list.
type ConnectionEvent struct {
	ConnectionID   int
	InterfaceID    interface{} // *int sentinel: nil if not yet resolved
	InterfaceName  string
	AgentID        string
	RemoteID       string
	ConnectionName string
	EventType      string
	RemoteAddress  string
	VirtualIP      string
}

// ConnectionRemoteCertRef is the scan target for ListConnectionRemoteCertRefs:
// the connection's primary key plus the cert id it currently points at.
type ConnectionRemoteCertRef struct {
	ConnID       int
	RemoteCertID int
}
