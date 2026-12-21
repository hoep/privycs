package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"time"

	"github.com/lib/pq"
)

// IPSecSQL is the production *sql.DB-backed implementation of IPSecRepository.
// Construct via NewIPSecSQL.
type IPSecSQL struct {
	db *sql.DB
}

// NewIPSecSQL returns an IPSecSQL bound to the given *sql.DB.
func NewIPSecSQL(db *sql.DB) *IPSecSQL {
	return &IPSecSQL{db: db}
}

// DeleteCertificatesByCAID migrated from cmd/gateway/ipsec_pki_api.go's
// deleteIPSecCA. SQL preserved verbatim per the pure-move rule.
func (r *IPSecSQL) DeleteCertificatesByCAID(ctx context.Context, caID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM ipsec_certificates WHERE ca_id = $1", caID)
	return err
}

// DeleteCertificateAuthority migrated from cmd/gateway/ipsec_pki_api.go's
// deleteIPSecCA. SQL preserved verbatim per the pure-move rule.
func (r *IPSecSQL) DeleteCertificateAuthority(ctx context.Context, caID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM ipsec_certificate_authorities WHERE id = $1", caID)
	return err
}

// RevokeCertificate migrated from cmd/gateway/ipsec_pki_api.go's
// revokeIPSecCertificate. SQL preserved verbatim.
func (r *IPSecSQL) RevokeCertificate(ctx context.Context, certID int, reason string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE ipsec_certificates SET revoked = true, revoked_at = NOW(), revocation_reason = $2 WHERE id = $1",
		certID, reason,
	)
	return err
}

// ListRevokedSerials migrated from cmd/gateway/ipsec_pki_api.go's
// getIPSecRevokedCertificates. SQL preserved verbatim. Per-row scan errors
// are silently skipped to match the original handler.
func (r *IPSecSQL) ListRevokedSerials(ctx context.Context, caID int) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT serial_number FROM ipsec_certificates WHERE ca_id = $1 AND revoked_at IS NOT NULL",
		caID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	serials := []string{}
	for rows.Next() {
		var serial string
		if err := rows.Scan(&serial); err != nil {
			continue
		}
		serials = append(serials, serial)
	}
	return serials, nil
}

// SetCertificateEncryptedPrivateKey migrated from
// cmd/gateway/ipsec_key_crypto.go's encryption migration loop. SQL preserved
// verbatim. This method does NOT encrypt; the caller is responsible for
// providing an already-enveloped key blob.
func (r *IPSecSQL) SetCertificateEncryptedPrivateKey(ctx context.Context, certID int, encryptedKey string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_certificates SET private_key_encrypted = $1 WHERE id = $2`,
		encryptedKey, certID,
	)
	return err
}

// AssignInterfacePKIRefs migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go. SQL preserved verbatim.
func (r *IPSecSQL) AssignInterfacePKIRefs(ctx context.Context, ifaceID, caID, localCertID int, localID interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_interfaces
		   SET ca_id = $1, local_cert_id = NULLIF($2, 0), local_id = $3
		 WHERE id = $4`,
		caID, localCertID, localID, ifaceID,
	)
	return err
}

// ListConnectionRemoteCertRefs migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go. SQL preserved verbatim.
// Per-row scan failures are silently skipped (original handler behavior).
func (r *IPSecSQL) ListConnectionRemoteCertRefs(ctx context.Context, ifaceID int) ([]ConnectionRemoteCertRef, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, remote_cert_id FROM ipsec_connections
		WHERE interface_id = $1 AND remote_cert_id IS NOT NULL AND remote_cert_id <> 0`,
		ifaceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refs []ConnectionRemoteCertRef
	for rows.Next() {
		var c ConnectionRemoteCertRef
		if rows.Scan(&c.ConnID, &c.RemoteCertID) == nil {
			refs = append(refs, c)
		}
	}
	return refs, nil
}

// SetConnectionRemoteCertID migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go. SQL preserved verbatim.
func (r *IPSecSQL) SetConnectionRemoteCertID(ctx context.Context, connID, certID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_connections SET remote_cert_id = $1 WHERE id = $2`,
		certID, connID,
	)
	return err
}

// SetConnectionRemoteID persists the client identity (remote_id) on a single
// ipsec_connections row. Mirrors SetConnectionRemoteCertID; used by the connect
// enrollment path so a later re-download derives a matching LocalID.
func (r *IPSecSQL) SetConnectionRemoteID(ctx context.Context, connID int, remoteID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_connections SET remote_id = $1, updated_at = NOW() WHERE id = $2`,
		remoteID, connID,
	)
	return err
}

// GetCertificateCAAndCN migrated from cmd/gateway/twin_autosync.go.
// SQL preserved verbatim.
func (r *IPSecSQL) GetCertificateCAAndCN(ctx context.Context, certID int) (int, string, error) {
	var caID int
	var commonName string
	err := r.db.QueryRowContext(ctx,
		`SELECT ca_id, common_name FROM ipsec_certificates WHERE id = $1`,
		certID,
	).Scan(&caID, &commonName)
	return caID, commonName, err
}

// GetConnectionRemoteCertID migrated from
// cmd/gateway/ipsec_rename_cert_reissue.go. SQL preserved verbatim.
func (r *IPSecSQL) GetConnectionRemoteCertID(ctx context.Context, connID int) (int, error) {
	var certID int
	err := r.db.QueryRowContext(ctx, `
		SELECT remote_cert_id FROM ipsec_connections
		WHERE id = $1 AND remote_cert_id IS NOT NULL
	`, connID).Scan(&certID)
	return certID, err
}

// GetConnectionInterfaceID migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *IPSecSQL) GetConnectionInterfaceID(ctx context.Context, connID int) (int, error) {
	var ifID int
	err := r.db.QueryRowContext(ctx,
		`SELECT interface_id FROM ipsec_connections WHERE id = $1`,
		connID,
	).Scan(&ifID)
	return ifID, err
}

// GetInterfaceNameByID migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *IPSecSQL) GetInterfaceNameByID(ctx context.Context, ifaceID int) (string, error) {
	var name string
	err := r.db.QueryRowContext(ctx,
		`SELECT interface_name FROM ipsec_interfaces WHERE id = $1`,
		ifaceID,
	).Scan(&name)
	return name, err
}

// SetInterfaceActiveAndRunning migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim
// including the combined SET clause.
func (r *IPSecSQL) SetInterfaceActiveAndRunning(ctx context.Context, ifaceID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_interfaces SET status = 'active', is_running = true WHERE id = $1`,
		ifaceID,
	)
	return err
}

// SetConnectionEncryptedPSK migrated from
// cmd/gateway/peer_clone_move_ipsec.go. SQL preserved verbatim. Does NOT
// encrypt -- caller supplies an enveloped blob.
func (r *IPSecSQL) SetConnectionEncryptedPSK(ctx context.Context, connID int, encryptedPSK string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_connections SET psk_encrypted = $1 WHERE id = $2`,
		encryptedPSK, connID,
	)
	return err
}

// SetConnectionEncryptedEAPPassword migrated from
// cmd/gateway/peer_clone_move_ipsec.go. SQL preserved verbatim.
func (r *IPSecSQL) SetConnectionEncryptedEAPPassword(ctx context.Context, connID int, encryptedPassword string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_connections SET eap_password_encrypted = $1 WHERE id = $2`,
		encryptedPassword, connID,
	)
	return err
}

// GetInterfaceCAID migrated from cmd/gateway/peer_clone_move_ipsec.go.
// SQL preserved verbatim.
func (r *IPSecSQL) GetInterfaceCAID(ctx context.Context, ifaceID int) (sql.NullInt64, error) {
	var caID sql.NullInt64
	err := r.db.QueryRowContext(ctx,
		`SELECT ca_id FROM ipsec_interfaces WHERE id = $1`,
		ifaceID,
	).Scan(&caID)
	return caID, err
}

// DeleteConnection migrated from cmd/gateway/interface_migration_service.go
// and cmd/gateway/ipsec_interfaces_api.go. SQL preserved verbatim.
func (r *IPSecSQL) DeleteConnection(ctx context.Context, connID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM ipsec_connections WHERE id = $1`,
		connID,
	)
	return err
}

// DeleteConnectionByOwner migrated from cmd/gateway/user_selfservice_api.go.
// SQL preserved verbatim.
func (r *IPSecSQL) DeleteConnectionByOwner(ctx context.Context, connID int, userID string) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`DELETE FROM ipsec_connections WHERE id = $1 AND user_id = $2`,
		connID, userID,
	)
}

// DeleteOverlayExitsByProvider migrated from cmd/gateway/ipsec_overlay_api.go.
// SQL preserved verbatim.
func (r *IPSecSQL) DeleteOverlayExitsByProvider(ctx context.Context, providerID int) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM ipsec_overlay_exits WHERE provider_id = $1",
		providerID,
	)
	return err
}

// DeleteOverlayProvider migrated from cmd/gateway/ipsec_overlay_api.go.
// SQL preserved verbatim.
func (r *IPSecSQL) DeleteOverlayProvider(ctx context.Context, providerID int) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM ipsec_overlay_providers WHERE id = $1",
		providerID,
	)
	return err
}

// DeleteOverlayExit migrated from cmd/gateway/ipsec_overlay_api.go.
// SQL preserved verbatim.
func (r *IPSecSQL) DeleteOverlayExit(ctx context.Context, exitID int) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM ipsec_overlay_exits WHERE id = $1",
		exitID,
	)
	return err
}

// SetEAPUserEncryptedPassword migrated from
// cmd/gateway/peer_clone_move_ipsec.go's EAP re-encryption loop. SQL
// preserved verbatim. Does NOT encrypt -- caller supplies an enveloped
// blob.
func (r *IPSecSQL) SetEAPUserEncryptedPassword(ctx context.Context, userID int, encryptedPassword string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_eap_users SET password_encrypted = $1 WHERE id = $2`,
		encryptedPassword, userID,
	)
	return err
}

// DeleteConnectionBypassNetworks migrated from
// cmd/gateway/peer_clone_move_ipsec.go's removeIPSecConnectionFromSource.
// SQL preserved verbatim.
func (r *IPSecSQL) DeleteConnectionBypassNetworks(ctx context.Context, connID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM ipsec_bypass_networks WHERE connection_id = $1`,
		connID,
	)
	return err
}

// DeleteConnectionRoutingRules migrated from
// cmd/gateway/peer_clone_move_ipsec.go's removeIPSecConnectionFromSource.
// SQL preserved verbatim. WHERE column is ipsec_connection_id (distinct
// from the WG peer_id and OpenVPN openvpn_client_id variants on
// peer_routing_rules), which is why this method sits on
// IPSecRepository rather than sharing one with the other protocols.
func (r *IPSecSQL) DeleteConnectionRoutingRules(ctx context.Context, connID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM peer_routing_rules WHERE ipsec_connection_id = $1`,
		connID,
	)
	return err
}

// CountConnectionsByNameOnInterface migrated from
// cmd/gateway/peer_clone_move_ipsec.go and
// cmd/gateway/peer_clone_move_api.go. SQL preserved verbatim.
func (r *IPSecSQL) CountConnectionsByNameOnInterface(ctx context.Context, ifaceID int, connectionName string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM ipsec_connections WHERE interface_id = $1 AND connection_name = $2`,
		ifaceID, connectionName,
	).Scan(&n)
	return n, err
}

// CountOverlayConnectionsByID migrated from
// cmd/gateway/overlay_client_routing.go's DetectClientType. SQL
// preserved verbatim including the JOIN to ipsec_interfaces and the
// interface_role = 'overlay_clients' literal.
func (r *IPSecSQL) CountOverlayConnectionsByID(ctx context.Context, id int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1 AND i.interface_role = 'overlay_clients'
	`, id).Scan(&n)
	return n, err
}

// GetConnectionLastSeenAndCountry migrated from
// cmd/gateway/overlay_client_routing.go's getClientCountry (IPSec
// branch). SQL preserved verbatim including the empty-string country
// pad column and the COALESCE on remote_address.
func (r *IPSecSQL) GetConnectionLastSeenAndCountry(ctx context.Context, connID int) (sql.NullString, sql.NullString, error) {
	var lastSeenIP, country sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(remote_address, ''), ''
		FROM ipsec_connections
		WHERE id = $1
	`, connID).Scan(&lastSeenIP, &country)
	return lastSeenIP, country, err
}

// BypassNetworksByConnectionAndTypeRows migrated from
// cmd/gateway/overlay_client_routing.go's GetPeerBypassNetworks
// IPSec branch. SQL preserved verbatim including the WHERE-clause
// COALESCE(network_type, 'bypass') = $2 filter and the
// (priority, created_at) ORDER BY.
//
// Historical note (from inline source comment): the original handler
// had a binding bug where the variadic networkType slice was bound to
// $2 instead of the resolved string, causing the UI to show an empty
// list even after the user added bypass networks. This method takes
// a plain string so the bug cannot recur.
func (r *IPSecSQL) BypassNetworksByConnectionAndTypeRows(ctx context.Context, connectionID int, networkType string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT network, enabled, COALESCE(network_type, 'bypass')
		FROM ipsec_bypass_networks
		WHERE connection_id = $1 AND COALESCE(network_type, 'bypass') = $2
		ORDER BY priority ASC, created_at ASC
	`, connectionID, networkType)
}

// ListBypassNetworkEntriesRows migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's list handler. SQL
// preserved verbatim -- full 7-column entry projection.
func (r *IPSecSQL) ListBypassNetworkEntriesRows(ctx context.Context, connectionID int, networkType string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, connection_id, network, COALESCE(description, ''), enabled, priority, created_at
		FROM ipsec_bypass_networks
		WHERE connection_id = $1 AND COALESCE(network_type, 'bypass') = $2
		ORDER BY priority ASC, created_at ASC
	`, connectionID, networkType)
}

// GetCertSANSourceRow migrated from cmd/gateway/ipsec_pki_api.go's cert-regen
// SAN backfill. SQL preserved verbatim (remote_id/local_id are PKI
// identifiers, not key material).
func (r *IPSecSQL) GetCertSANSourceRow(ctx context.Context, remoteCertID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT c.remote_id, i.local_id
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE c.remote_cert_id = $1 LIMIT 1`, remoteCertID)
}

// ClearConnectionVirtualIPs migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go's post-disconnect
// grace-period cleanup. SQL preserved verbatim (symmetric v4+v6 clear).
func (r *IPSecSQL) ClearConnectionVirtualIPs(ctx context.Context, connID int) error {
	_, err := r.db.ExecContext(ctx, `
			UPDATE ipsec_connections
			SET virtual_ip = NULL, virtual_ip_ipv6 = NULL, updated_at = NOW()
			WHERE id = $1 AND is_connected = false
		`, connID)
	return err
}

// InsertConnectionBypassNetwork migrated from
// cmd/gateway/overlay_client_routing.go's AddPeerBypassNetwork (IPSec
// branch). SQL preserved verbatim including the enabled=true and
// priority=100 literals and the (connection_id, network, network_type)
// conflict target.
func (r *IPSecSQL) InsertConnectionBypassNetwork(ctx context.Context, connectionID int, network, networkType string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ipsec_bypass_networks (connection_id, network, enabled, priority, network_type)
		VALUES ($1, $2, true, 100, $3)
		ON CONFLICT (connection_id, network, network_type) DO NOTHING
	`, connectionID, network, networkType)
	return err
}

// DeleteConnectionBypassNetwork migrated from
// cmd/gateway/overlay_client_routing.go's DeletePeerBypassNetwork
// (IPSec branch). SQL preserved verbatim including the COALESCE
// network_type matching to handle NULL-typed legacy rows.
func (r *IPSecSQL) DeleteConnectionBypassNetwork(ctx context.Context, connectionID int, network, networkType string) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`DELETE FROM ipsec_bypass_networks WHERE connection_id = $1 AND network = $2 AND COALESCE(network_type, 'bypass') = $3`,
		connectionID, network, networkType,
	)
}

// ConnectionExists migrated from
// cmd/gateway/overlay_client_routing_api.go's HandleSelectExit
// protocol auto-detect. The original used SELECT EXISTS form; this
// implementation uses COUNT(*) on the primary-key index. See
// WireGuardRepository.PeerExists for the plan-equivalence rationale.
func (r *IPSecSQL) ConnectionExists(ctx context.Context, connID int) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM ipsec_connections WHERE id = $1`,
		connID,
	).Scan(&n)
	return n > 0, err
}

// GetConnectionProviderInterfaceID migrated from
// cmd/gateway/overlay_client_routing_api.go's HandleSelectExit
// (IPSec provider override branch). SQL preserved verbatim including
// the JOIN to ipsec_interfaces and the IS NOT NULL filter.
func (r *IPSecSQL) GetConnectionProviderInterfaceID(ctx context.Context, connID int) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `
		SELECT ii.overlay_provider_interface_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1 AND ii.overlay_provider_interface_id IS NOT NULL
	`, connID).Scan(&id)
	return id, err
}

// GetConnectionConnectionStateRow migrated from
// cmd/gateway/overlay_client_routing_api.go's HandleSelectExit
// post-rule-store branch that triggers routing for already-connected
// IPSec clients. SQL preserved verbatim including the JOIN to
// ipsec_interfaces (the agent_id and interface_name live on the parent
// interface). Pattern-D row-handoff: caller scans into local
// NullString + bool variables.
func (r *IPSecSQL) GetConnectionConnectionStateRow(ctx context.Context, connID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.agent_id, ii.interface_name, ic.is_connected
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
	`, connID)
}

// UpsertConnectionRoutingRuleWGExit migrated from
// cmd/gateway/overlay_client_routing_api.go's HandleSelectExit
// (IPSec + WG-exit branch). SQL preserved verbatim including the
// partial-unique conflict target and the openvpn_exit_id = NULL clear
// on UPDATE so the exit-protocol direction is unambiguous.
func (r *IPSecSQL) UpsertConnectionRoutingRuleWGExit(ctx context.Context, serverInterfaceID, connID, exitPeerID int, policy string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, ipsec_connection_id, routing_provider_peer_id, routing_policy, client_protocol, exit_protocol, enabled)
		VALUES ($1, $2, $3, $4, 'ipsec', 'wireguard', true)
		ON CONFLICT (ipsec_connection_id) WHERE ipsec_connection_id IS NOT NULL AND enabled = true
		DO UPDATE SET routing_provider_peer_id = $3, openvpn_exit_id = NULL, routing_policy = $4, exit_protocol = 'wireguard', server_interface_id = $1, updated_at = NOW()
	`, serverInterfaceID, connID, exitPeerID, policy)
	return err
}

// UpsertConnectionRoutingRuleOVExit migrated from the IPSec + OpenVPN-
// exit branch of HandleSelectExit. SQL preserved verbatim. Mirrors the
// WG-exit sibling but writes openvpn_exit_id and clears
// routing_provider_peer_id.
func (r *IPSecSQL) UpsertConnectionRoutingRuleOVExit(ctx context.Context, serverInterfaceID, connID, exitOpenVPNID int, policy string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, ipsec_connection_id, openvpn_exit_id, routing_policy, client_protocol, exit_protocol, enabled)
		VALUES ($1, $2, $3, $4, 'ipsec', 'openvpn', true)
		ON CONFLICT (ipsec_connection_id) WHERE ipsec_connection_id IS NOT NULL AND enabled = true
		DO UPDATE SET openvpn_exit_id = $3, routing_provider_peer_id = NULL, routing_policy = $4, exit_protocol = 'openvpn', server_interface_id = $1, updated_at = NOW()
	`, serverInterfaceID, connID, exitOpenVPNID, policy)
	return err
}

// GetConnectionRoutingDetailsRow migrated from
// cmd/gateway/overlay_client_routing_api.go's
// triggerPeerBypassNetworkUpdate (IPSec branch). SQL preserved
// verbatim including COALESCE(virtual_ip, ”) on the IPv4 column;
// virtual_ip_ipv6 stays NullString so the IPv6 path can tolerate
// absence. Pattern-D row-handoff.
func (r *IPSecSQL) GetConnectionRoutingDetailsRow(ctx context.Context, connID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ii.agent_id, ii.interface_name, COALESCE(ic.virtual_ip, ''), ic.virtual_ip_ipv6
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
	`, connID)
}

// FindConnectionByRemoteIDRow migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go's strategy 1
// of the 4-stage connection-lookup chain. SQL preserved verbatim
// including LIMIT 1.
func (r *IPSecSQL) FindConnectionByRemoteIDRow(ctx context.Context, interfaceName, agentID, remoteID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.interface_id, ii.interface_role
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND ic.remote_id = $3
		LIMIT 1
	`, interfaceName, agentID, remoteID)
}

// FindConnectionByConnectionNameRow migrated from strategy 2 of the
// chain. SQL preserved verbatim including the LOWER(...) =
// LOWER($3) case-insensitive match.
func (r *IPSecSQL) FindConnectionByConnectionNameRow(ctx context.Context, interfaceName, agentID, connectionName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.interface_id, ii.interface_role
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND LOWER(ic.connection_name) = LOWER($3)
		LIMIT 1
	`, interfaceName, agentID, connectionName)
}

// FindConnectionByCertCNRow migrated from strategy 2b of the chain.
// SQL preserved verbatim including the JOIN to ipsec_certificates on
// remote_cert_id.
func (r *IPSecSQL) FindConnectionByCertCNRow(ctx context.Context, interfaceName, agentID, commonName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.interface_id, ii.interface_role
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		JOIN ipsec_certificates cert ON ic.remote_cert_id = cert.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND cert.common_name = $3
		LIMIT 1
	`, interfaceName, agentID, commonName)
}

// FindAnyConnectionOnInterfaceRow migrated from strategy 3 (fallback)
// of the chain. SQL preserved verbatim.
func (r *IPSecSQL) FindAnyConnectionOnInterfaceRow(ctx context.Context, interfaceName, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.interface_id, ii.interface_role
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		LIMIT 1
	`, interfaceName, agentID)
}

// ClearStaleVIPs migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go's
// stale-VIP race-recovery step. SQL preserved verbatim including the
// symmetric v4-or-v6 OR clause and the connection_id != $3
// exclusion (do not clear THIS connection's row).
func (r *IPSecSQL) ClearStaleVIPs(ctx context.Context, clientVirtualIP, clientVirtualIPv6 string, connectionID int) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE ipsec_connections
		SET virtual_ip = NULL, virtual_ip_ipv6 = NULL, is_connected = false, updated_at = NOW()
		WHERE id != $3 AND is_connected = true
		  AND ((virtual_ip = $1 AND $1 <> '') OR (virtual_ip_ipv6 = $2 AND $2 <> ''))
	`, clientVirtualIP, clientVirtualIPv6, connectionID)
}

// SetConnectionConnected migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go's
// "client connected with remote_address" branch. SQL preserved
// verbatim including the dual NOW() stamps (connected_since +
// updated_at).
func (r *IPSecSQL) SetConnectionConnected(ctx context.Context, connectionID int, clientVirtualIP string, clientVirtualIPv6 interface{}, remoteAddress string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections
		SET virtual_ip = $1, virtual_ip_ipv6 = $2, remote_address = $3, is_connected = true, connected_since = NOW(), updated_at = NOW()
		WHERE id = $4
	`, clientVirtualIP, clientVirtualIPv6, remoteAddress, connectionID)
	return err
}

// SetConnectionConnectedNoAddr migrated from the no-remote-address
// branch. SQL preserved verbatim. Distinct method (not collapsed via
// COALESCE) because the column list differs -- the original handler
// only touches remote_address when it's non-empty.
func (r *IPSecSQL) SetConnectionConnectedNoAddr(ctx context.Context, connectionID int, clientVirtualIP string, clientVirtualIPv6 interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections
		SET virtual_ip = $1, virtual_ip_ipv6 = $2, is_connected = true, connected_since = NOW(), updated_at = NOW()
		WHERE id = $3
	`, clientVirtualIP, clientVirtualIPv6, connectionID)
	return err
}

// FindConnectionForDisconnectByRemoteIDRow migrated from
// handleIPSecClientDisconnected's strategy 1. SQL preserved verbatim.
func (r *IPSecSQL) FindConnectionForDisconnectByRemoteIDRow(ctx context.Context, interfaceName, agentID, remoteID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.virtual_ip
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND ic.remote_id = $3
		LIMIT 1
	`, interfaceName, agentID, remoteID)
}

// FindConnectionForDisconnectByConnectionNameRow migrated from strategy 2.
// SQL preserved verbatim.
func (r *IPSecSQL) FindConnectionForDisconnectByConnectionNameRow(ctx context.Context, interfaceName, agentID, connectionName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.virtual_ip
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND LOWER(ic.connection_name) = LOWER($3)
		LIMIT 1
	`, interfaceName, agentID, connectionName)
}

// FindConnectionForDisconnectByCertCNRow migrated from strategy 2b.
// SQL preserved verbatim.
func (r *IPSecSQL) FindConnectionForDisconnectByCertCNRow(ctx context.Context, interfaceName, agentID, commonName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.virtual_ip
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		JOIN ipsec_certificates cert ON ic.remote_cert_id = cert.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND cert.common_name = $3
		LIMIT 1
	`, interfaceName, agentID, commonName)
}

// FindAnyConnectionForDisconnectOnInterfaceRow migrated from strategy 3.
// SQL preserved verbatim.
func (r *IPSecSQL) FindAnyConnectionForDisconnectOnInterfaceRow(ctx context.Context, interfaceName, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.virtual_ip
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		LIMIT 1
	`, interfaceName, agentID)
}

// MarkConnectionDisconnected migrated from
// handleIPSecClientDisconnected's immediate-status-update step. SQL
// preserved verbatim. Crucially does NOT touch virtual_ip -- the 30s
// grace-window reconnect uses oldVIP comparison to detect "routing
// still intact" (see the IPSec disconnect timer for the eventual VIP
// clear path that fires only after the grace window expires).
func (r *IPSecSQL) MarkConnectionDisconnected(ctx context.Context, connectionID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections
		SET is_connected = false, connected_since = NULL, updated_at = NOW()
		WHERE id = $1
	`, connectionID)
	return err
}

// GetRoutingRuleForConnectionRow migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go's
// processIPSecAutoRouting. SQL preserved verbatim including the
// client_protocol = 'ipsec' AND enabled = true filter.
func (r *IPSecSQL) GetRoutingRuleForConnectionRow(ctx context.Context, connID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, routing_policy, routing_provider_peer_id, openvpn_exit_id, ipsec_overlay_exit_id, enabled
		FROM peer_routing_rules
		WHERE ipsec_connection_id = $1 AND client_protocol = 'ipsec' AND enabled = true
		LIMIT 1
	`, connID)
}

// GetIPSecExitDetailsRow migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go's
// setupIPSecRoutingViaIPSecExit. SQL preserved verbatim.
func (r *IPSecSQL) GetIPSecExitDetailsRow(ctx context.Context, exitID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT exit_name, network_namespace
		FROM ipsec_overlay_exits
		WHERE id = $1
	`, exitID)
}

// GetConnectionInterfaceAndProviderRow migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go's
// applyDynamicIPSecRouting. SQL preserved verbatim including the
// IS NOT NULL filter that excludes connections whose interface has
// no overlay provider configured.
func (r *IPSecSQL) GetConnectionInterfaceAndProviderRow(ctx context.Context, connID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.interface_id, ii.overlay_provider_interface_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1 AND ii.overlay_provider_interface_id IS NOT NULL
	`, connID)
}

// GetInterfaceIDByNameAndAgentRow migrated from
// storeIPSecConnectionEvent's interface-id fallback lookup. SQL
// preserved verbatim.
func (r *IPSecSQL) GetInterfaceIDByNameAndAgentRow(ctx context.Context, interfaceName, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM ipsec_interfaces WHERE interface_name = $1 AND agent_id = $2 LIMIT 1
	`, interfaceName, agentID)
}

// SetRoutingRuleOpenVPNExit migrated from applyDynamicIPSecRouting's
// OpenVPN-exit branch. SQL preserved verbatim including the NULL
// clear on routing_provider_peer_id and the
// exit_protocol = 'openvpn' stamp.
func (r *IPSecSQL) SetRoutingRuleOpenVPNExit(ctx context.Context, exitID, ruleID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET openvpn_exit_id = $1, routing_provider_peer_id = NULL, exit_protocol = 'openvpn', updated_at = NOW()
		WHERE id = $2
	`, exitID, ruleID)
	return err
}

// SetRoutingRuleWireGuardExit migrated from applyDynamicIPSecRouting's
// WG-exit (default) branch. SQL preserved verbatim including the
// NULL clear on openvpn_exit_id and the
// exit_protocol = 'wireguard' stamp.
func (r *IPSecSQL) SetRoutingRuleWireGuardExit(ctx context.Context, exitPeerID, ruleID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1, openvpn_exit_id = NULL, exit_protocol = 'wireguard', updated_at = NOW()
		WHERE id = $2
	`, exitPeerID, ruleID)
	return err
}

// InsertRoutingEvent migrated from logIPSecAutoRoutingEvent. SQL
// preserved verbatim including the 8-column INSERT with NOW() and the
// hard-coded trigger_type / success-bool fields supplied by the
// caller.
func (r *IPSecSQL) InsertRoutingEvent(ctx context.Context, agentID, eventType string, connectionID, exitID int, routingPolicy, triggerType string, success bool) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id, event_type, peer_id, exit_peer_id,
			routing_policy, trigger_type, success, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
	`, agentID, eventType, connectionID, exitID, routingPolicy, triggerType, success)
	return err
}

// GetConnectionInterfaceProviderAndPolicyRow migrated from
// autoCreateIPSecRoutingRule's connection-and-policy lookup. SQL
// preserved verbatim including the IS NOT NULL filter on the
// provider override.
func (r *IPSecSQL) GetConnectionInterfaceProviderAndPolicyRow(ctx context.Context, connID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.interface_id, ii.overlay_provider_interface_id, ii.overlay_routing_policy
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1 AND ii.overlay_provider_interface_id IS NOT NULL
	`, connID)
}

// GetExistingRoutingRuleRow migrated from
// autoCreateIPSecRoutingRule's "honor existing rule" short-circuit
// guard. SQL preserved verbatim including the enabled = true filter.
func (r *IPSecSQL) GetExistingRoutingRuleRow(ctx context.Context, connID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, routing_policy, routing_provider_peer_id
		FROM peer_routing_rules
		WHERE ipsec_connection_id = $1 AND enabled = true
		LIMIT 1
	`, connID)
}

// GetTwinSourceRoutingPolicyRow migrated from
// autoCreateIPSecRoutingRule's "inherit twin-source policy" branch.
// SQL preserved verbatim including the triple JOIN through
// interface_twins to resolve the source-side connection's routing rule.
// The protocol = 'ipsec' literal anchors this to the IPSec branch of
// the twin schema.
func (r *IPSecSQL) GetTwinSourceRoutingPolicyRow(ctx context.Context, connID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT src_prr.routing_policy
		FROM interface_twins it
		JOIN ipsec_connections cur_conn ON cur_conn.id = $1
		JOIN ipsec_connections src_conn
		  ON src_conn.interface_id = it.source_interface_id
		 AND src_conn.connection_name = cur_conn.connection_name
		JOIN peer_routing_rules src_prr
		  ON src_prr.ipsec_connection_id = src_conn.id
		WHERE it.clone_interface_id = cur_conn.interface_id
		  AND it.protocol = 'ipsec'
		  AND src_prr.enabled = true
		LIMIT 1
	`, connID)
}

// InsertAutoRoutingRuleRow migrated from autoCreateIPSecRoutingRule's
// rule-creation INSERT. SQL preserved verbatim including the
// ON CONFLICT DO NOTHING RETURNING id pattern -- a sql.ErrNoRows scan
// result means "lost the INSERT race" (existing-rule short-circuit
// is the primary defense, this is the second-line guard).
func (r *IPSecSQL) InsertAutoRoutingRuleRow(ctx context.Context, serverInterfaceID, connID, exitPeerID int, policy string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, ipsec_connection_id, routing_provider_peer_id, routing_policy, client_protocol, enabled)
		VALUES ($1, $2, $3, $4, 'ipsec', true)
		ON CONFLICT (ipsec_connection_id) WHERE ipsec_connection_id IS NOT NULL AND enabled = true
		DO NOTHING
		RETURNING id
	`, serverInterfaceID, connID, exitPeerID, policy)
}

// HealthyOverlayExitsRows migrated from
// cmd/gateway/unified_routing_engine.go's getHealthyIPSecExits. SQL
// preserved verbatim including:
//   - The is_active = true + health_status IN healthy/degraded filter
//     pair
//   - The ORDER BY COALESCE(latency_ms, 999999) -- a NULL latency
//     sorts to the end (as if it were the worst measurement) rather
//     than NULLS LAST, which is a deliberate choice for IPSec where
//     latency is reported by the SA monitor (a NULL means "never
//     measured", treated as max latency).
func (r *IPSecSQL) HealthyOverlayExitsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT e.id, e.exit_name, e.provider_id, e.country_code, e.city,
		       e.latency_ms, e.network_namespace, e.veth_host_ip, e.veth_ns_ip,
		       e.is_active, e.health_status
		FROM ipsec_overlay_exits e
		JOIN ipsec_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		  AND e.is_active = true
		  AND e.health_status IN ('healthy', 'degraded')
		ORDER BY COALESCE(e.latency_ms, 999999)
	`, agentID)
}

// AllOverlayExitsForUIRows migrated from
// cmd/gateway/unified_routing_engine.go's getAllIPSecExitsForUI. SQL
// preserved verbatim. No health/active filter -- the UI dropdown
// shows every exit. IPSec overlays have no dns_only concept (the
// engine note clarifies this) so the COALESCE on is_active is the
// only nullable handler. Strict contract: do NOT call from auto-
// selection paths.
func (r *IPSecSQL) AllOverlayExitsForUIRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT e.id, e.exit_name, e.provider_id, e.country_code, e.city,
		       e.latency_ms, e.network_namespace, e.veth_host_ip, e.veth_ns_ip,
		       COALESCE(e.is_active, false), e.health_status
		FROM ipsec_overlay_exits e
		JOIN ipsec_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		ORDER BY e.exit_name ASC
	`, agentID)
}

// SetInterfaceCAAndCert migrated from
// cmd/gateway/ipsec_interfaces_api.go's linkCertToInterface (certID > 0
// branch). SQL preserved verbatim including the dual NOW() timestamp.
func (r *IPSecSQL) SetInterfaceCAAndCert(ctx context.Context, interfaceID, caID, certID int) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE ipsec_interfaces SET ca_id = $1, local_cert_id = $2, updated_at = NOW() WHERE id = $3",
		caID, certID, interfaceID,
	)
	return err
}

// SetInterfaceCA migrated from
// cmd/gateway/ipsec_interfaces_api.go's linkCertToInterface (certID == 0
// branch). SQL preserved verbatim. Separate method from
// SetInterfaceCAAndCert because the column list differs, and combining
// them would require a CASE expression or a dynamic builder that the
// pure-move rule forbids.
func (r *IPSecSQL) SetInterfaceCA(ctx context.Context, interfaceID, caID int) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE ipsec_interfaces SET ca_id = $1, updated_at = NOW() WHERE id = $2",
		caID, interfaceID,
	)
	return err
}

// InsertControlEvent migrated from
// cmd/gateway/ipsec_interfaces_api.go's logIPSecControlEvent. SQL
// preserved verbatim including the seven-column INSERT shape. Note:
// this targets ipsec_control_events (start/stop/restart/autostart
// audit), distinct from IPSec's existing InsertConnectionEvent which
// writes to ipsec_connection_events (per-SA lifecycle).
func (r *IPSecSQL) InsertControlEvent(ctx context.Context, agentID, interfaceName, action string, success bool, details, userAgent, clientIP string) error {
	// Map the control action to the table's CHECK-constrained event_type. The
	// legacy columns this function used to target (interface_name/action/success/
	// details/user_agent/client_ip) do not exist in ipsec_control_events, so every
	// insert silently failed (swallowed as a warning) -- no control events were
	// ever audited. Persist into the real columns instead.
	eventType := "config_change" // covers update/autostart + any future action
	switch action {
	case "create":
		eventType = "interface_created"
	case "delete":
		eventType = "interface_deleted"
	case "start", "restart":
		eventType = "interface_started"
	case "stop":
		eventType = "interface_stopped"
	}

	// The full action context lives in event_details (jsonb).
	eventDetails, err := json.Marshal(map[string]interface{}{
		"interface_name": interfaceName,
		"action":         action,
		"success":        success,
		"details":        details,
		"user_agent":     userAgent,
	})
	if err != nil {
		return err
	}

	var errorMessage interface{}
	if !success {
		errorMessage = details
	}

	// ip_address is varchar(45); RemoteAddr is "host:port" -- store the host only.
	ipHost := clientIP
	if h, _, splitErr := net.SplitHostPort(clientIP); splitErr == nil {
		ipHost = h
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO ipsec_control_events (agent_id, event_type, event_details, error_message, ip_address)
		VALUES ($1, $2, $3, $4, $5)
	`,
		agentID, eventType, eventDetails, errorMessage, ipHost,
	)
	return err
}

// GetInterfacePoolDNSAndAgent migrated from the swanctl override
// builder site in cmd/gateway/ipsec_interfaces_api.go. SQL preserved
// verbatim including both COALESCE wrappers (push_dns -> '{}',
// agent_id -> ”). pq.Array is applied at scan time so the caller
// receives the push_dns column as a Go []string.
func (r *IPSecSQL) GetInterfacePoolDNSAndAgent(ctx context.Context, ifaceID int) ([]string, string, sql.NullString, error) {
	var pushDNS []string
	var agentID string
	var v6Pool sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(push_dns, '{}'), COALESCE(agent_id, ''), virtual_ip_pool_ipv6 FROM ipsec_interfaces WHERE id = $1`,
		ifaceID,
	).Scan(pq.Array(&pushDNS), &agentID, &v6Pool)
	return pushDNS, agentID, v6Pool, err
}

// GetCertificatePEM migrated from
// cmd/gateway/ipsec_interfaces_api.go's extractCertSubjectDN. SQL
// preserved verbatim. The caller treats both err != nil and "" as
// "no usable PEM" and returns an empty DN -- same behavior preserved.
func (r *IPSecSQL) GetCertificatePEM(ctx context.Context, certID int) (string, error) {
	var pem string
	err := r.db.QueryRowContext(ctx,
		`SELECT certificate_pem FROM ipsec_certificates WHERE id = $1`,
		certID,
	).Scan(&pem)
	return pem, err
}

// GetCertificateCommonName migrated from
// cmd/gateway/ipsec_interfaces_api.go's resolveIPSecCertPaths
// (local-cert branch). SQL preserved verbatim.
func (r *IPSecSQL) GetCertificateCommonName(ctx context.Context, certID int) (string, error) {
	var name string
	err := r.db.QueryRowContext(ctx,
		"SELECT common_name FROM ipsec_certificates WHERE id = $1",
		certID,
	).Scan(&name)
	return name, err
}

// GetCertificateAuthorityName migrated from
// cmd/gateway/ipsec_interfaces_api.go's resolveIPSecCertPaths (ca
// branch). SQL preserved verbatim.
func (r *IPSecSQL) GetCertificateAuthorityName(ctx context.Context, caID int) (string, error) {
	var name string
	err := r.db.QueryRowContext(ctx,
		"SELECT name FROM ipsec_certificate_authorities WHERE id = $1",
		caID,
	).Scan(&name)
	return name, err
}

// GetInterfaceIDByName migrated from
// cmd/gateway/ipsec_interfaces_api.go's getIPSecInterfaceByName. SQL
// preserved verbatim.
func (r *IPSecSQL) GetInterfaceIDByName(ctx context.Context, agentID, name string) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx,
		`SELECT id FROM ipsec_interfaces WHERE agent_id = $1 AND interface_name = $2`,
		agentID, name,
	).Scan(&id)
	return id, err
}

// GetInterfaceRowByID migrated from
// cmd/gateway/ipsec_interfaces_api.go's getIPSecInterfaceByID. SQL
// preserved verbatim including:
//   - The 55-column SELECT list with COALESCE handling for nullable
//     bool/int columns (eap_enabled, pq_safe, ca_name)
//   - The two correlated subqueries that count total connections and
//     currently-connected ones
//   - The LEFT JOIN to ipsec_certificate_authorities for ca_name
//
// Returns *sql.Row -- the caller is responsible for the Scan because
// the destination struct (IPSecInterface) lives in package main and
// cannot be imported here. The handler's existing 55-field Scan stays
// at the call site unchanged; only the SQL string moves.
func (r *IPSecSQL) GetInterfaceRowByID(ctx context.Context, id int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role, i.interface_mode,
		       i.listen_port, i.local_id, i.remote_id, i.local_addrs, i.remote_addrs,
		       i.virtual_ip_pool, i.virtual_ip_pool_ipv6, i.push_dns, i.push_routes,
		       i.ike_version, i.ike_proposals, i.ike_lifetime, i.rekey_time, i.dpd_delay, i.dpd_timeout,
		       i.fragmentation, i.mobike, i.encap, i.send_cert_request, i.send_cert,
		       i.esp_proposals, i.esp_lifetime, i.local_ts, i.remote_ts, i.start_action, i.close_action,
		       i.dpd_action, i.mode, i.replay_window, i.compress,
		       i.auth_method, i.local_auth_method, i.remote_auth_method, i.local_cert_id, i.remote_cert_id,
		       i.ca_id, i.psk_encrypted, i.local_key_encrypted, i.eap_identity, i.eap_method,
		       COALESCE(i.eap_enabled, false) as eap_enabled,
		       i.status, i.autostart, COALESCE(i.pq_safe, false) AS pq_safe,
		       i.ppk_id, i.ppk_secret_encrypted, i.created_at, i.updated_at,
		       i.overlay_provider_interface_id, i.overlay_provider_vpn_type, i.overlay_routing_policy,
		       COALESCE(ca.name, '') as ca_name,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id), 0) as connection_count,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id AND c.is_connected = true), 0) as connected_count,
		       i.address
		FROM ipsec_interfaces i
		LEFT JOIN ipsec_certificate_authorities ca ON i.ca_id = ca.id
		WHERE i.id = $1
	`, id)
}

// GetConnectionUserID migrated from cmd/gateway/connect_my_configs_api.go.
// SQL preserved verbatim, including COALESCE(user_id, ”).
func (r *IPSecSQL) GetConnectionUserID(ctx context.Context, connID int) (string, error) {
	var ownerID string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(user_id, '') FROM ipsec_connections WHERE id = $1`,
		connID,
	).Scan(&ownerID)
	return ownerID, err
}

// GetLatestClientCertForConnection migrated from
// cmd/gateway/ipsec_rename_cert_reissue.go. SQL preserved verbatim. The
// same JOIN chain is duplicated in ipsec_mobile_profiles_api.go and could
// be deduplicated as a follow-up, but that crosses the pure-move boundary
// and is deferred to Phase 3.
func (r *IPSecSQL) GetLatestClientCertForConnection(ctx context.Context, connID int) (int, error) {
	var certID int
	err := r.db.QueryRowContext(ctx, `
		SELECT c.id
		FROM ipsec_certificates c
		JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id
		JOIN ipsec_interfaces ii ON ii.agent_id = ca.agent_id
		JOIN ipsec_connections ic ON ic.interface_id = ii.id
		WHERE ic.id = $1
		  AND c.certificate_type = 'client'
		  AND c.revoked = false
		ORDER BY c.created_at DESC
		LIMIT 1
	`, connID).Scan(&certID)
	return certID, err
}

// LoadConnectionPushDNS migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go. SQL preserved
// verbatim. Returns nil on any error so the caller can preserve its
// pre-migration behavior (no push_dns => skip push_dns processing).
func (r *IPSecSQL) LoadConnectionPushDNS(ctx context.Context, connID int) ([]string, error) {
	var dns pq.StringArray
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(ii.push_dns, '{}')
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
	`, connID).Scan(&dns)
	if err != nil {
		return nil, err
	}
	return []string(dns), nil
}

// GetConnectionVirtualIP migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go. SQL preserved
// verbatim.
func (r *IPSecSQL) GetConnectionVirtualIP(ctx context.Context, connID int) (sql.NullString, error) {
	var vip sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT virtual_ip FROM ipsec_connections WHERE id = $1`,
		connID,
	).Scan(&vip)
	return vip, err
}

// InsertConnectionEvent migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go. SQL preserved
// verbatim. created_at is set by the SQL itself via NOW().
func (r *IPSecSQL) InsertConnectionEvent(ctx context.Context, evt ConnectionEvent) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ipsec_connection_events (
			connection_id, interface_id, interface_name, agent_id,
			remote_id, connection_name, event_type,
			remote_address, virtual_ip, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
	`,
		evt.ConnectionID, evt.InterfaceID, evt.InterfaceName, evt.AgentID,
		evt.RemoteID, evt.ConnectionName, evt.EventType,
		evt.RemoteAddress, evt.VirtualIP,
	)
	return err
}

// DeleteConnectionsByInterfaceID migrated from
// cmd/gateway/ipsec_interfaces_api.go. SQL preserved verbatim.
func (r *IPSecSQL) DeleteConnectionsByInterfaceID(ctx context.Context, ifaceID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM ipsec_connections WHERE interface_id = $1", ifaceID)
	return err
}

// DeleteInterface migrated from cmd/gateway/ipsec_interfaces_api.go.
func (r *IPSecSQL) DeleteInterface(ctx context.Context, ifaceID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM ipsec_interfaces WHERE id = $1", ifaceID)
	if err == nil {
		DeleteTwinLinks(ctx, r.db, "ipsec", ifaceID)
	}
	return err
}

// SetInterfaceStatus migrated from cmd/gateway/ipsec_interfaces_api.go.
func (r *IPSecSQL) SetInterfaceStatus(ctx context.Context, ifaceID int, status string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE ipsec_interfaces SET status = $2, updated_at = NOW() WHERE id = $1",
		ifaceID, status,
	)
	return err
}

// SetInterfaceAutostart migrated from cmd/gateway/ipsec_interfaces_api.go.
func (r *IPSecSQL) SetInterfaceAutostart(ctx context.Context, ifaceID int, enabled bool) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE ipsec_interfaces SET autostart = $2, updated_at = NOW() WHERE id = $1",
		ifaceID, enabled,
	)
	return err
}

// DeleteEAPUser migrated from cmd/gateway/ipsec_interfaces_api.go.
func (r *IPSecSQL) DeleteEAPUser(ctx context.Context, userID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM ipsec_eap_users WHERE id = $1", userID)
	return err
}

// LoadCertificateAuthorityForClone migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go. SQL preserved verbatim.
func (r *IPSecSQL) LoadCertificateAuthorityForClone(ctx context.Context, caID int) (CertificateAuthorityClone, error) {
	var out CertificateAuthorityClone
	err := r.db.QueryRowContext(ctx, `
		SELECT name, agent_id, COALESCE(ca_certificate, ca_cert, ''), COALESCE(ca_key_encrypted, '')
		FROM ipsec_certificate_authorities WHERE id = $1`,
		caID,
	).Scan(&out.Name, &out.AgentID, &out.CertificatePEM, &out.EncryptedKey)
	return out, err
}

// GetFirstInterfaceNameForCA migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go. SQL preserved verbatim.
func (r *IPSecSQL) GetFirstInterfaceNameForCA(ctx context.Context, caID int, agentID string) (sql.NullString, error) {
	var name sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT interface_name FROM ipsec_interfaces
		WHERE ca_id = $1 AND agent_id = $2 ORDER BY id LIMIT 1`,
		caID, agentID,
	).Scan(&name)
	return name, err
}

// FindCAByAgentAndCert migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go. SQL preserved verbatim.
// Returns (0, "", err) on miss; the caller's `existing != 0` check
// preserves the original behavior.
func (r *IPSecSQL) FindCAByAgentAndCert(ctx context.Context, agentID, certPEM string) (int, string, error) {
	var id int
	var name string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name FROM ipsec_certificate_authorities
		WHERE agent_id = $1 AND COALESCE(ca_certificate, ca_cert, '') = $2 LIMIT 1`,
		agentID, certPEM,
	).Scan(&id, &name)
	return id, name, err
}

// RenameCertificateAuthority migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go. SQL preserved verbatim.
func (r *IPSecSQL) RenameCertificateAuthority(ctx context.Context, caID int, newName string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_certificate_authorities SET name = $1, updated_at = NOW() WHERE id = $2`,
		newName, caID,
	)
	return err
}

// GetAgentDNSServers loads an agent's resolver addresses straight from its
// agent_configurations row (agent_id is UNIQUE there).
//
// The predecessor joined ipsec_interfaces by interface_name, which is ambiguous:
// ipsec_interfaces is unique on (agent_id, interface_name) and a twinned
// interface keeps the SOURCE's interface_name on the target agent, so the
// unordered LIMIT 1 handed the twin's mobile profile the SOURCE agent's DNS
// servers (whose addresses are not in the twin's tunnel routes, and whose IPs do
// not match the DoT ServerName derived from the twin's own cert domain).
func (r *IPSecSQL) GetAgentDNSServers(ctx context.Context, agentID string) (InterfaceDNSServers, error) {
	var out InterfaceDNSServers
	err := r.db.QueryRowContext(ctx, `
		SELECT ac.dns_ipv4_primary, ac.dns_ipv4_secondary,
		       ac.dns_ipv6_primary, ac.dns_ipv6_secondary
		FROM agent_configurations ac
		WHERE ac.agent_id = $1
	`, agentID).Scan(&out.IPv4Primary, &out.IPv4Secondary, &out.IPv6Primary, &out.IPv6Secondary)
	return out, err
}

// GetInterfacePublicCertDomain returns the interface's publicly-trusted server
// cert hostname (” when it presents the self-signed Privycs cert). Keyed by id
// for the same reason as GetAgentDNSServers: by-name is ambiguous across twins.
func (r *IPSecSQL) GetInterfacePublicCertDomain(ctx context.Context, interfaceID int) (string, error) {
	var domain string
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(public_cert_domain, '') FROM ipsec_interfaces WHERE id = $1
	`, interfaceID).Scan(&domain)
	return domain, err
}

// QueryEAPUsersByInterfaceID migrated from
// cmd/gateway/ipsec_interfaces_api.go's getIPSecEAPUsers. SQL preserved
// verbatim including the enabled=true filter and ORDER BY username.
// Pattern-D row-handoff: caller owns Close() and per-row Scan.
func (r *IPSecSQL) QueryEAPUsersByInterfaceID(ctx context.Context, ifaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, interface_id, username, password_encrypted, enabled, created_at, updated_at
		FROM ipsec_eap_users
		WHERE interface_id = $1 AND enabled = true
		ORDER BY username
	`, ifaceID)
}

// QueryConnectionsWithBypassNetworksByInterfaceID migrated from
// cmd/gateway/ipsec_interfaces_api.go's buildIPSecConnectionTSOverrides.
// SQL preserved verbatim including DISTINCT, remote_id non-empty check,
// and correlated EXISTS for enabled bypass networks. Pattern-D
// row-handoff: caller owns Close() and per-row Scan.
func (r *IPSecSQL) QueryConnectionsWithBypassNetworksByInterfaceID(ctx context.Context, ifaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT DISTINCT c.id, c.remote_id, c.remote_cert_id
		FROM ipsec_connections c
		WHERE c.interface_id = $1 AND c.remote_id IS NOT NULL AND c.remote_id != ''
		  AND EXISTS (SELECT 1 FROM ipsec_bypass_networks bn WHERE bn.connection_id = c.id AND bn.enabled = true)
	`, ifaceID)
}

// InsertInterfaceRow migrated from
// cmd/gateway/ipsec_interfaces_api.go's createIPSecInterface. SQL
// preserved verbatim including the 36-column INSERT shape, the
// numbered-placeholder layout (grouped for readability in the source),
// and the RETURNING id, created_at, updated_at tail. The handler
// constructs the args slice (with pq.Array wraps on slice columns)
// and Scans the returned row -- Pattern-D row-handoff.
func (r *IPSecSQL) InsertInterfaceRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_interfaces (
			agent_id, interface_name, interface_type, interface_role, interface_mode,
			listen_port, local_id, remote_id, local_addrs, remote_addrs,
			virtual_ip_pool, push_dns, push_routes,
			ike_version, ike_proposals, ike_lifetime, dpd_delay, dpd_timeout,
			esp_proposals, esp_lifetime, local_ts, remote_ts,
			auth_method, ca_id, local_cert_id, psk_encrypted, eap_identity, eap_method,
			status, autostart, address, mobike, encap, pq_safe, ppk_id, ppk_secret_encrypted,
			virtual_ip_pool_ipv6, overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13,
			$14, $15, $16, $17, $18,
			$19, $20, $21, $22,
			$23, $24, $25, $26, $27, $28,
			$29, $30, $31, $32, $33, $34, $35, $36,
			$37, $38, $39, $40
		) RETURNING id, created_at, updated_at
	`, args...)
}

// UpdateInterfacePartial migrated from
// cmd/gateway/ipsec_interfaces_api.go's updateIPSecInterface. SQL
// preserved verbatim including the 24-COALESCE partial-update layout
// and the deliberate $25 placement (virtual_ip_pool_ipv6 was added
// later and kept adjacent to its v4 sibling rather than appended to
// the end). No RETURNING -- the handler re-loads via
// GetInterfaceRowByID after a successful update.
func (r *IPSecSQL) UpdateInterfacePartial(ctx context.Context, args ...interface{}) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE ipsec_interfaces SET
			listen_port = COALESCE($2, listen_port),
			local_id = COALESCE($3, local_id),
			remote_id = COALESCE($4, remote_id),
			local_addrs = COALESCE($5, local_addrs),
			remote_addrs = COALESCE($6, remote_addrs),
			virtual_ip_pool = COALESCE($7, virtual_ip_pool),
			virtual_ip_pool_ipv6 = COALESCE($25, virtual_ip_pool_ipv6),
			push_dns = COALESCE($8, push_dns),
			push_routes = COALESCE($9, push_routes),
			ike_proposals = COALESCE($10, ike_proposals),
			ike_lifetime = COALESCE($11, ike_lifetime),
			dpd_delay = COALESCE($12, dpd_delay),
			dpd_timeout = COALESCE($13, dpd_timeout),
			esp_proposals = COALESCE($14, esp_proposals),
			esp_lifetime = COALESCE($15, esp_lifetime),
			local_ts = COALESCE($16, local_ts),
			remote_ts = COALESCE($17, remote_ts),
			autostart = COALESCE($18, autostart),
			ca_id = COALESCE($19, ca_id),
			local_cert_id = COALESCE($20, local_cert_id),
			auth_method = COALESCE($21, auth_method),
			eap_enabled = COALESCE($22, eap_enabled),
			mobike = COALESCE($23, mobike),
			encap = COALESCE($24, encap),
			address = COALESCE($26, address),
			updated_at = NOW()
		WHERE id = $1
	`, args...)
}

// ListTwinEntitiesByInterfaceRows returns the twin pairing keys
// (id, name, identity) for one IPSec interface, consumed by
// cmd/gateway/twin_autosync.go's listTwinEntities (ipsec branch). The
// COALESCE on the name column matches IPSec's "connection_name or
// remote_id" identity precedence.
//
// The third column is the rename-stable identity used by
// matchTwinEntity's fallback: remote_id (the IKE peer identity) is the
// same on source and clone — both describe the same remote peer — and
// is unaffected by a connection_name rename. Without it a renamed
// source connection would orphan its clone and the engine would
// re-clone a duplicate.
func (r *IPSecSQL) ListTwinEntitiesByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, COALESCE(connection_name, remote_id, ''), COALESCE(remote_id, '') FROM ipsec_connections WHERE interface_id = $1
	`, interfaceID)
}

// SyncConnectionFieldsToClone reconciles every user-authored column of a
// twinned ipsec_connections row onto its clone, guarded so that a converged
// twin reports changed=false (IPSec has no incremental agent command — a
// changed=true turns into a full swanctl re-deploy of the clone).
//
// connection_name is synced (display-name propagation, issue #10). It is no
// longer the twin match key — matchTwinEntity pairs by remote_id (see
// ListTwinEntitiesByInterfaceRows) — so copying the source's renamed
// connection_name onto the clone is safe.
//
// Deliberately NOT synced:
//   - virtual_ip / virtual_ip_ipv6: pool-assigned addresses. The clone owns
//     its own virtual_ip_pool, so copying them un-homes the clone onto the
//     source's subnet (syncIPSecBypassNetworksToAgent builds the clone's
//     agent-side ip rules from this column) and fights SetConnectionConnected,
//     which writes the real pool-assigned VIP back at connect time — the guard
//     would then fire on every backstop tick and never converge.
//   - remote_address: AGENT-DERIVED, for exactly the same reason. cmd/agent's
//     ipsec_sa_monitor reports the live SA's peer address, and the gateway writes
//     it onto the connection row in THREE paths — SetConnectionConnected (client
//     connect), SetConnectionConnectedNoAddr's sibling branch, and
//     IPSecIPChangeSQL.UpdateIPSecConnectionRemoteAddress (mobile roaming). Source
//     and clone are hit by different agents, seeing whichever public IP the client
//     currently presents to THEM, so the two rows legitimately hold different
//     values. Copying the source's value produced a self-sustaining loop: the
//     clone's agent writes the observed IP, the next backstop tick sees a
//     divergence, changed=true, and IPSec has no incremental agent command — the
//     clone's whole swanctl config is re-deployed, tearing down the very tunnel
//     that reported the address, every 40 seconds. Nothing is lost by dropping it:
//     the column is never rendered into the agent payload (the swanctl remote
//     address comes from ipsec_interfaces.remote_addrs, which IS synced) — it is
//     observed state for the UI and the IP-change detector.
//   - remote_cert_id: the clone owns its own mirrored client cert.
//   - psk_encrypted / eap_password_encrypted: secrets, re-sealed for the clone
//     agent by the dedicated migration/cert hooks.
//   - telemetry and lifecycle columns (is_connected, bytes_*, sa state, ...).
func (r *IPSecSQL) SyncConnectionFieldsToClone(ctx context.Context, srcConnID, cloneConnID int) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections AS c SET
			connection_name    = s.connection_name,
			description        = s.description,
			remote_id          = s.remote_id,
			remote_id_type     = s.remote_id_type,
			remote_port        = s.remote_port,
			local_ts           = s.local_ts,
			remote_ts          = s.remote_ts,
			connection_type    = s.connection_type,
			start_action       = s.start_action,
			close_action       = s.close_action,
			dpd_action         = s.dpd_action,
			auth_method        = s.auth_method,
			eap_identity       = s.eap_identity,
			request_virtual_ip = s.request_virtual_ip,
			peer_networks      = s.peer_networks,
			server_networks    = s.server_networks,
			user_id            = s.user_id,
			device_type        = s.device_type,
			rekey_time         = s.rekey_time,
			expires_at         = s.expires_at,
			ppk_id               = s.ppk_id,
			ppk_secret_encrypted = s.ppk_secret_encrypted,
			updated_at         = now()
		FROM ipsec_connections AS s
		WHERE c.id = $1 AND s.id = $2 AND (
			c.connection_name    IS DISTINCT FROM s.connection_name    OR
			c.description        IS DISTINCT FROM s.description        OR
			c.remote_id          IS DISTINCT FROM s.remote_id          OR
			c.remote_id_type     IS DISTINCT FROM s.remote_id_type     OR
			c.remote_port        IS DISTINCT FROM s.remote_port        OR
			c.local_ts           IS DISTINCT FROM s.local_ts           OR
			c.remote_ts          IS DISTINCT FROM s.remote_ts          OR
			c.connection_type    IS DISTINCT FROM s.connection_type    OR
			c.start_action       IS DISTINCT FROM s.start_action       OR
			c.close_action       IS DISTINCT FROM s.close_action       OR
			c.dpd_action         IS DISTINCT FROM s.dpd_action         OR
			c.auth_method        IS DISTINCT FROM s.auth_method        OR
			c.eap_identity       IS DISTINCT FROM s.eap_identity       OR
			c.request_virtual_ip IS DISTINCT FROM s.request_virtual_ip OR
			c.peer_networks      IS DISTINCT FROM s.peer_networks      OR
			c.server_networks    IS DISTINCT FROM s.server_networks    OR
			c.user_id            IS DISTINCT FROM s.user_id            OR
			c.device_type        IS DISTINCT FROM s.device_type        OR
			c.rekey_time         IS DISTINCT FROM s.rekey_time         OR
			c.expires_at         IS DISTINCT FROM s.expires_at         OR
			c.ppk_id               IS DISTINCT FROM s.ppk_id           OR
			c.ppk_secret_encrypted IS DISTINCT FROM s.ppk_secret_encrypted
		)`, cloneConnID, srcConnID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// SyncBypassNetworksToClone mirrors the source connection's ipsec_bypass_networks
// rows (both bypass- and excluded-type) onto the clone connection. It first checks
// whether the two sets actually differ — so the periodic twin backstop does not
// report a spurious change every cycle — and only when they differ clears the
// clone's rows and copies the source's verbatim (column-to-column, network_type
// preserved) in a single transaction. Returns true when a change was applied.
// Mirrors the WireGuard peer_bypass_networks reconciliation in executePeerSync;
// without it, per-client bypass/excluded edits on a twinned IPSec interface never
// reach the clone.
func (r *IPSecSQL) SyncBypassNetworksToClone(ctx context.Context, srcConnID, cloneConnID int) (bool, error) {
	var differs bool
	if err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			(SELECT network, network_type, enabled, priority, description
			   FROM ipsec_bypass_networks WHERE connection_id = $1
			 EXCEPT
			 SELECT network, network_type, enabled, priority, description
			   FROM ipsec_bypass_networks WHERE connection_id = $2)
			UNION ALL
			(SELECT network, network_type, enabled, priority, description
			   FROM ipsec_bypass_networks WHERE connection_id = $2
			 EXCEPT
			 SELECT network, network_type, enabled, priority, description
			   FROM ipsec_bypass_networks WHERE connection_id = $1)
		)`, srcConnID, cloneConnID).Scan(&differs); err != nil {
		return false, err
	}
	if !differs {
		return false, nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM ipsec_bypass_networks WHERE connection_id = $1`, cloneConnID); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ipsec_bypass_networks (connection_id, network, description, enabled, priority, network_type, created_at)
		SELECT $1, network, description, enabled, priority, network_type, now()
		FROM ipsec_bypass_networks WHERE connection_id = $2`, cloneConnID, srcConnID); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// SyncConnectionRoutingRuleToClone reconciles the exit-selection POLICY of the
// clone connection's existing enabled peer_routing_rules row from the source
// connection's enabled rule. It closes the gap left by autoCreateIPSecRoutingRule,
// which inherits the twin source's policy only when it CREATES the rule
// (GetExistingRoutingRuleRow short-circuits once a rule exists), so a later
// policy change on the source never reaches an already-created clone rule.
//
// UPDATE only — no INSERT and no DELETE. Rule creation belongs to
// autoCreateIPSecRoutingRule / InsertIPSecRoutingRuleViaInterfaceRow, which own
// server_interface_id. That column has an FK to wireguard_interfaces, and every
// live IPSec rule points at the OWNING AGENT's overlay_providers interface
// (ii.overlay_provider_interface_id) — never at an ipsec_interfaces id. An
// INSERT from here would therefore have to re-resolve the clone agent's provider
// interface; leaving creation to the routing engine avoids that class of FK
// violation entirely. Deleting routing state because it is "absent from the
// desired set" is forbidden: that pattern took down the production overlay in
// v0.9.0.12.
//
// NOT copied, because they are per-agent selection RESULTS that name rows which
// do not exist on the clone's agent:
//
//	routing_provider_peer_id / openvpn_exit_id / ipsec_overlay_exit_id — the live
//	  exit binding, re-selected on the clone by applyDynamicIPSecRouting. Copying
//	  the source's ids verbatim would leave the clone's rule pointing at exits
//	  that its own agent does not host.
//	round_robin_last_rotation / round_robin_current_index — the rotation cursor.
//	exit_protocol — a STAMP derived from the binding above, written by
//	  SetRoutingRuleWireGuardExit / SetRoutingRuleOpenVPNExit whenever the clone
//	  picks an exit. Copying it from the source both contradicts the clone's real
//	  binding (the consumer in processIPSecAutoRouting dispatches on the exit-id
//	  columns, so the stamp would simply lie) and never converges: the clone
//	  re-stamps it on every connect, this sync flips it back on every backstop
//	  tick, changed=true forever — a swanctl re-deploy storm.
//
// What remains is source-of-truth admin configuration: the policy itself, its
// round-robin parameters, the protocol preference and the rule priority.
func (r *IPSecSQL) SyncConnectionRoutingRuleToClone(ctx context.Context, srcConnID, cloneConnID int) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules AS c SET
			routing_policy               = s.routing_policy,
			round_robin_region           = s.round_robin_region,
			round_robin_interval_seconds = s.round_robin_interval_seconds,
			protocol_preference          = s.protocol_preference,
			priority                     = s.priority,
			updated_at                   = now()
		FROM peer_routing_rules AS s
		WHERE c.ipsec_connection_id = $1 AND c.enabled = true
		  AND s.ipsec_connection_id = $2 AND s.enabled = true
		  AND (
			c.routing_policy               IS DISTINCT FROM s.routing_policy               OR
			c.round_robin_region           IS DISTINCT FROM s.round_robin_region           OR
			c.round_robin_interval_seconds IS DISTINCT FROM s.round_robin_interval_seconds OR
			c.protocol_preference          IS DISTINCT FROM s.protocol_preference          OR
			c.priority                     IS DISTINCT FROM s.priority
		)`, cloneConnID, srcConnID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// SyncInterfaceFieldsToClone reconciles every user-authored / agent-pushed
// column of a twinned ipsec_interfaces row onto its clone. The guard keeps a
// converged twin at changed=false: the caller turns changed=true into a full
// swanctl re-deploy of the clone, so a permanently firing predicate would be a
// re-deploy loop on every backstop tick.
//
// psk_encrypted and ppk_secret_encrypted are SHARED secrets, not per-side
// private keys: the client profile carries the identical value, so the clone
// must present the same one or the client cannot authenticate against it. They
// are copied VERBATIM here, which matches how the clone was born —
// InsertClonedInterfaceRow carries both columns over unchanged and
// reEncryptIPSecConnectionSecretsForAgent re-seals ipsec_connections and
// ipsec_eap_users but NOT the interface row — so source and clone hold the
// identical blob and the guard below converges.
//
// Do NOT extend that verbatim treatment to per-agent-sealed secrets. An
// EncryptWithAgentKey envelope opens with the OWNING agent's key only
// (DecryptWithAnyAgentKey iterates the key versions of the agent it is given,
// not the whole fleet), so copying such a blob across agents produces a
// credential the clone cannot decrypt. That is why the EAP passwords are handled
// by SyncEAPUsersToClone and not by this statement — see the re-seal seam there.
//
// Deliberately NOT synced: identity (agent_id, interface_name), re-homed
// address state (listen_address, listen_port, nat_port, address, local_addrs,
// local_id, local_id_type, public_cert_domain, virtual_ip_pool*), the clone's
// own PKI (ca_id, local_cert_id, remote_cert_id, local_key_encrypted), the
// re-homed overlay provider binding, and runtime state (status, is_running,
// last_error).
func (r *IPSecSQL) SyncInterfaceFieldsToClone(ctx context.Context, srcID, cloneID int) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_interfaces AS c SET
			interface_type         = s.interface_type,
			interface_role         = s.interface_role,
			interface_mode         = s.interface_mode,
			description            = s.description,
			auth_method            = s.auth_method,
			local_auth_method      = s.local_auth_method,
			remote_auth_method     = s.remote_auth_method,
			ike_version            = s.ike_version,
			ike_proposals          = s.ike_proposals,
			esp_proposals          = s.esp_proposals,
			ike_lifetime           = s.ike_lifetime,
			esp_lifetime           = s.esp_lifetime,
			child_sa_lifetime      = s.child_sa_lifetime,
			rekey_time             = s.rekey_time,
			rekey_margin           = s.rekey_margin,
			rekey_fuzz             = s.rekey_fuzz,
			dpd_delay              = s.dpd_delay,
			dpd_timeout            = s.dpd_timeout,
			dpd_action             = s.dpd_action,
			close_action           = s.close_action,
			start_action           = s.start_action,
			mode                   = s.mode,
			compress               = s.compress,
			fragmentation          = s.fragmentation,
			mobike                 = s.mobike,
			encap                  = s.encap,
			nat_traversal          = s.nat_traversal,
			replay_window          = s.replay_window,
			send_cert              = s.send_cert,
			send_cert_request      = s.send_cert_request,
			local_ts               = s.local_ts,
			remote_ts              = s.remote_ts,
			remote_id              = s.remote_id,
			remote_addrs           = s.remote_addrs,
			eap_enabled            = s.eap_enabled,
			eap_identity           = s.eap_identity,
			eap_method             = s.eap_method,
			pq_safe                = s.pq_safe,
			ppk_required           = s.ppk_required,
			ppk_id                 = s.ppk_id,
			ppk_secret_encrypted   = s.ppk_secret_encrypted,
			push_dns               = s.push_dns,
			push_routes            = s.push_routes,
			psk_encrypted          = s.psk_encrypted,
			autostart              = s.autostart,
			overlay_routing_policy = s.overlay_routing_policy,
			updated_at             = now()
		FROM ipsec_interfaces AS s
		WHERE c.id = $1 AND s.id = $2 AND (
			c.interface_type         IS DISTINCT FROM s.interface_type         OR
			c.interface_role         IS DISTINCT FROM s.interface_role         OR
			c.interface_mode         IS DISTINCT FROM s.interface_mode         OR
			c.description            IS DISTINCT FROM s.description            OR
			c.auth_method            IS DISTINCT FROM s.auth_method            OR
			c.local_auth_method      IS DISTINCT FROM s.local_auth_method      OR
			c.remote_auth_method     IS DISTINCT FROM s.remote_auth_method     OR
			c.ike_version            IS DISTINCT FROM s.ike_version            OR
			c.ike_proposals          IS DISTINCT FROM s.ike_proposals          OR
			c.esp_proposals          IS DISTINCT FROM s.esp_proposals          OR
			c.ike_lifetime           IS DISTINCT FROM s.ike_lifetime           OR
			c.esp_lifetime           IS DISTINCT FROM s.esp_lifetime           OR
			c.child_sa_lifetime      IS DISTINCT FROM s.child_sa_lifetime      OR
			c.rekey_time             IS DISTINCT FROM s.rekey_time             OR
			c.rekey_margin           IS DISTINCT FROM s.rekey_margin           OR
			c.rekey_fuzz             IS DISTINCT FROM s.rekey_fuzz             OR
			c.dpd_delay              IS DISTINCT FROM s.dpd_delay              OR
			c.dpd_timeout            IS DISTINCT FROM s.dpd_timeout            OR
			c.dpd_action             IS DISTINCT FROM s.dpd_action             OR
			c.close_action           IS DISTINCT FROM s.close_action           OR
			c.start_action           IS DISTINCT FROM s.start_action           OR
			c.mode                   IS DISTINCT FROM s.mode                   OR
			c.compress               IS DISTINCT FROM s.compress               OR
			c.fragmentation          IS DISTINCT FROM s.fragmentation          OR
			c.mobike                 IS DISTINCT FROM s.mobike                 OR
			c.encap                  IS DISTINCT FROM s.encap                  OR
			c.nat_traversal          IS DISTINCT FROM s.nat_traversal          OR
			c.replay_window          IS DISTINCT FROM s.replay_window          OR
			c.send_cert              IS DISTINCT FROM s.send_cert              OR
			c.send_cert_request      IS DISTINCT FROM s.send_cert_request      OR
			c.local_ts               IS DISTINCT FROM s.local_ts               OR
			c.remote_ts              IS DISTINCT FROM s.remote_ts              OR
			c.remote_id              IS DISTINCT FROM s.remote_id              OR
			c.remote_addrs           IS DISTINCT FROM s.remote_addrs           OR
			c.eap_enabled            IS DISTINCT FROM s.eap_enabled            OR
			c.eap_identity           IS DISTINCT FROM s.eap_identity           OR
			c.eap_method             IS DISTINCT FROM s.eap_method             OR
			c.pq_safe                IS DISTINCT FROM s.pq_safe                OR
			c.ppk_required           IS DISTINCT FROM s.ppk_required           OR
			c.ppk_id                 IS DISTINCT FROM s.ppk_id                 OR
			c.ppk_secret_encrypted   IS DISTINCT FROM s.ppk_secret_encrypted   OR
			c.push_dns               IS DISTINCT FROM s.push_dns               OR
			c.push_routes            IS DISTINCT FROM s.push_routes            OR
			c.psk_encrypted          IS DISTINCT FROM s.psk_encrypted          OR
			c.autostart              IS DISTINCT FROM s.autostart              OR
			c.overlay_routing_policy IS DISTINCT FROM s.overlay_routing_policy
		)`, cloneID, srcID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// SecretResealer re-seals one stored "*_encrypted" value so that the CLONE
// interface's agent can open it again. It is the seam through which the caller
// (cmd/gateway, which owns the AgentKeyManager) hands the repository the crypto
// this reconcile needs without the repository importing the crypto layer.
//
// Implementations mirror cmd/gateway's reEncryptKeyMaterial exactly: an empty or
// legacy-plaintext secret is returned unchanged, a genuine agent-key envelope is
// decrypted with the SOURCE agent's key and re-encrypted for the CLONE agent, and
// any crypto failure falls back to returning the input verbatim. It never errors.
type SecretResealer func(stored string) string

// eapCredential is one ipsec_eap_users row as the twin reconcile sees it.
// updatedAt is the CONTENT MARKER the password reconcile runs on — see
// SyncEAPUsersToCloneWithReseal.
type eapCredential struct {
	password  string
	enabled   bool
	updatedAt time.Time
}

// listEAPUsers loads an interface's EAP credentials keyed by username.
func (r *IPSecSQL) listEAPUsers(ctx context.Context, interfaceID int) (map[string]eapCredential, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT username, COALESCE(password_encrypted, ''), enabled, updated_at
		FROM ipsec_eap_users WHERE interface_id = $1`, interfaceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make(map[string]eapCredential)
	for rows.Next() {
		var username string
		var cred eapCredential
		if err := rows.Scan(&username, &cred.password, &cred.enabled, &cred.updatedAt); err != nil {
			return nil, err
		}
		out[username] = cred
	}
	return out, rows.Err()
}

// SyncEAPUsersToClone reconciles ipsec_eap_users from the source interface onto
// the clone WITHOUT a re-seal hook — password_encrypted is then only ever written
// for a username the clone does not have yet, and is copied verbatim, exactly as
// the create path's copyIPSecEAPUsers does before cmd/gateway re-seals it.
//
// Callers that hold an AgentKeyManager should use SyncEAPUsersToCloneWithReseal
// so a newly added credential is sealed for the clone's own agent.
func (r *IPSecSQL) SyncEAPUsersToClone(ctx context.Context, srcInterfaceID, cloneInterfaceID int) (bool, error) {
	// allowDelete=false: a caller with no re-seal seam is not the backstop, and a
	// delete must never happen outside it (see SyncEAPUsersToCloneWithReseal).
	return r.SyncEAPUsersToCloneWithReseal(ctx, srcInterfaceID, cloneInterfaceID, nil, false)
}

// eapUserDiff is what the clone needs in order to match the source: usernames to
// insert, usernames whose PASSWORD is stale on the clone, usernames whose enabled
// flag alone diverged, and clone-only usernames to delete. Each list is sorted, so
// the write order is deterministic.
type eapUserDiff struct {
	add     []string
	restamp []string
	toggle  []string
	remove  []string
}

// empty reports whether the clone already matches the source.
func (d eapUserDiff) empty() bool {
	return len(d.add) == 0 && len(d.restamp) == 0 && len(d.toggle) == 0 && len(d.remove) == 0
}

// SyncEAPUsersToCloneWithReseal reconciles ipsec_eap_users from the source
// interface onto the clone: clone-only usernames are deleted, missing ones
// inserted, a CHANGED PASSWORD is re-propagated, and a diverging enabled flag is
// corrected. Deletion is required here (unlike routing state): a credential
// removed on the source must stop authenticating on the clone.
//
// # Why the password cannot be diffed, and what is used instead
//
// password_encrypted is an AES-GCM envelope. Two seals of the SAME password are
// never byte-equal (a fresh nonce per seal), and the caller's re-seal seam
// (SecretResealer) mints a new seal for every value it writes. A converged twin
// therefore holds DIFFERENT ciphertexts for the same plaintext, and a
// ciphertext-level diff is doubly destructive: it can never converge —
// changed=true on every backstop tick, and since IPSec has no incremental agent
// command that is a full swanctl re-deploy of the clone, forever — and it would
// propagate whatever envelope the source happens to hold, which on an older clone
// is an agent-key blob the master-key-only reader cannot open (every EAP-MSCHAPv2
// login then fails with "credentials invalid", silently).
//
// The reconcile therefore runs on a CONTENT MARKER, not on content:
// ipsec_eap_users.updated_at. A clone row is up to date exactly when its
// updated_at is not older than its source row's, and that invariant is
// self-maintaining because every write this function makes to the clone stamps
// updated_at = now(): the clone is left strictly NEWER than the source, so the
// very next tick is a no-op. That is the property that keeps a steady-state twin
// silent, and it is what a ciphertext diff can never have.
//
// A stale marker (src.updated_at > clone.updated_at) means the source credential
// was rewritten after the clone last received it. It is the only observable a
// password change leaves behind — and it is a real, reachable one: the EAP API
// exposes create and delete but no update (ipsec_api_routes.go), so a password
// change IS a DELETE followed by a POST. Both land inside one 40s backstop window,
// the username SET is unchanged across the window, and the pre-existing set-diff
// consequently saw nothing at all: the clone kept authenticating the OLD password
// indefinitely. The recreated source row carries a fresh updated_at, which is
// exactly what this now catches.
//
// The re-propagated value is reseal(src.password) — the same seam the create path
// uses, never the clone's own blob, and never a plaintext comparison. Worst case
// the marker is stale for a reason other than a password change: the clone is then
// re-stamped once with the identical plaintext and converges on the next tick.
// Over-firing costs one re-deploy; under-firing costs a twin that authenticates a
// revoked password.
//
// # Why deletion is gated on allowDelete
//
// A revoked credential MUST stop authenticating on the clone, so removal cannot
// simply be dropped. But removing on every event-path tick means a single
// transient source read that comes back empty wipes every credential the clone
// has -- the "absent from desired therefore delete" pattern that took the overlay
// down in v0.9.0.12. The twin engine already solves this: deletes run only on the
// backstop pass (allowDelete), after the absence has survived the confirm passes.
// EAP users go through the same gate rather than a second mechanism of their own.
// Revocation still propagates; it just does so on the backstop instead of within
// one debounce window.
func (r *IPSecSQL) SyncEAPUsersToCloneWithReseal(ctx context.Context, srcInterfaceID, cloneInterfaceID int, reseal SecretResealer, allowDelete bool) (bool, error) {
	src, err := r.listEAPUsers(ctx, srcInterfaceID)
	if err != nil {
		return false, err
	}
	clone, err := r.listEAPUsers(ctx, cloneInterfaceID)
	if err != nil {
		return false, err
	}

	diff := diffEAPUsers(src, clone)
	if !allowDelete {
		// Not a change to report: leaving the clone-only rows in place is the
		// steady state on the event path, so reporting them as "changed" would
		// re-deploy the clone on every tick.
		diff.remove = nil
	}
	if diff.empty() {
		return false, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := applyEAPUserDiff(ctx, tx, cloneInterfaceID, src, diff, reseal); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// diffEAPUsers splits the source/clone credential sets into the four buckets of
// eapUserDiff. A username whose source row is NEWER than the clone's goes to
// restamp (password possibly changed — see SyncEAPUsersToCloneWithReseal for why
// the timestamp and not the ciphertext is the observable); restamp rewrites the
// enabled flag too, so it takes precedence over toggle and the two never overlap.
func diffEAPUsers(src, clone map[string]eapCredential) eapUserDiff {
	var d eapUserDiff
	for username, s := range src {
		c, ok := clone[username]
		switch {
		case !ok:
			d.add = append(d.add, username)
		case s.updatedAt.After(c.updatedAt):
			d.restamp = append(d.restamp, username)
		case c.enabled != s.enabled:
			d.toggle = append(d.toggle, username)
		}
	}
	for username := range clone {
		if _, ok := src[username]; !ok {
			d.remove = append(d.remove, username)
		}
	}
	sort.Strings(d.add)
	sort.Strings(d.restamp)
	sort.Strings(d.toggle)
	sort.Strings(d.remove)
	return d
}

// applyEAPUserDiff writes the diffEAPUsers result onto the clone inside tx.
func applyEAPUserDiff(ctx context.Context, tx *sql.Tx, cloneInterfaceID int,
	src map[string]eapCredential, d eapUserDiff, reseal SecretResealer) error {
	if err := removeEAPUsers(ctx, tx, cloneInterfaceID, d.remove); err != nil {
		return err
	}
	if err := insertEAPUsers(ctx, tx, cloneInterfaceID, src, d.add, reseal); err != nil {
		return err
	}
	if err := restampEAPUsers(ctx, tx, cloneInterfaceID, src, d.restamp, reseal); err != nil {
		return err
	}
	return toggleEAPUsers(ctx, tx, cloneInterfaceID, src, d.toggle)
}

// removeEAPUsers drops the clone-only credentials.
func removeEAPUsers(ctx context.Context, tx *sql.Tx, cloneInterfaceID int, remove []string) error {
	for _, username := range remove {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM ipsec_eap_users WHERE interface_id = $1 AND username = $2`,
			cloneInterfaceID, username); err != nil {
			return err
		}
	}
	return nil
}

// insertEAPUsers creates the credentials the clone does not have yet.
func insertEAPUsers(ctx context.Context, tx *sql.Tx, cloneInterfaceID int,
	src map[string]eapCredential, add []string, reseal SecretResealer) error {
	for _, username := range add {
		// (interface_id, username) is UNIQUE. The conflict path can only be
		// reached by a racing writer; it carries the enabled flag, never the
		// password, so a concurrently created clone-side credential is not
		// clobbered with a source-agent-sealed blob.
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO ipsec_eap_users
				(interface_id, username, password_encrypted, enabled, created_at, updated_at)
			VALUES ($1, $2, $3, $4, now(), now())
			ON CONFLICT (interface_id, username) DO UPDATE SET
				enabled    = EXCLUDED.enabled,
				updated_at = now()
			WHERE ipsec_eap_users.enabled IS DISTINCT FROM EXCLUDED.enabled`,
			cloneInterfaceID, username, resealPassword(src[username].password, reseal),
			src[username].enabled); err != nil {
			return err
		}
	}
	return nil
}

// restampEAPUsers re-propagates a source credential whose row is newer than the
// clone's — the password may have changed and a ciphertext diff cannot see it.
// The unconditional updated_at = now() is what makes this converge: the clone ends
// up strictly newer than the source, so the marker does not fire again.
func restampEAPUsers(ctx context.Context, tx *sql.Tx, cloneInterfaceID int,
	src map[string]eapCredential, restamp []string, reseal SecretResealer) error {
	for _, username := range restamp {
		if _, err := tx.ExecContext(ctx, `
			UPDATE ipsec_eap_users SET
				password_encrypted = $3,
				enabled            = $4,
				updated_at         = now()
			WHERE interface_id = $1 AND username = $2`,
			cloneInterfaceID, username, resealPassword(src[username].password, reseal),
			src[username].enabled); err != nil {
			return err
		}
	}
	return nil
}

// toggleEAPUsers corrects a diverging enabled flag without touching the password.
func toggleEAPUsers(ctx context.Context, tx *sql.Tx, cloneInterfaceID int,
	src map[string]eapCredential, toggle []string) error {
	for _, username := range toggle {
		if _, err := tx.ExecContext(ctx, `
			UPDATE ipsec_eap_users SET enabled = $3, updated_at = now()
			WHERE interface_id = $1 AND username = $2
			  AND enabled IS DISTINCT FROM $3`,
			cloneInterfaceID, username, src[username].enabled); err != nil {
			return err
		}
	}
	return nil
}

// resealPassword hands the source's stored secret through the caller's re-seal
// seam so the CLONE's agent can open it. A nil seam is a verbatim copy — correct
// for the master-key envelopes and legacy plaintext that reEncryptKeyMaterial also
// passes through unchanged, and identical to what the create path
// (copyIPSecEAPUsers) writes.
func resealPassword(stored string, reseal SecretResealer) string {
	if reseal == nil {
		return stored
	}
	return reseal(stored)
}

// EnumerateCloneCAIDsByTwinChainRows migrated from
// cmd/gateway/twin_autosync.go's propagateIPSecCertRevocationToTwins
// twin-chain walker. SQL preserved verbatim including DISTINCT.
func (r *IPSecSQL) EnumerateCloneCAIDsByTwinChainRows(ctx context.Context, srcCAID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT DISTINCT ci.ca_id
		FROM ipsec_interfaces si
		JOIN interface_twins it ON it.protocol = 'ipsec' AND it.source_interface_id = si.id
		JOIN ipsec_interfaces ci ON ci.id = it.clone_interface_id
		WHERE si.ca_id = $1`, srcCAID)
}

// RevokeCertsOnCloneCAByCN migrated from
// cmd/gateway/twin_autosync.go's per-clone-CA revoke UPDATE. SQL
// preserved verbatim including the "revoked = false" guard that
// prevents re-stamping revoked_at on already-revoked rows.
func (r *IPSecSQL) RevokeCertsOnCloneCAByCN(ctx context.Context, cloneCAID int, commonName, reason string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_certificates
		SET revoked = true, revoked_at = NOW(), revocation_reason = $3
		WHERE ca_id = $1 AND common_name = $2 AND revoked = false`,
		cloneCAID, commonName, reason)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// EnumerateCloneCAsWithAgentByTwinChainRows migrated from
// cmd/gateway/twin_autosync.go's propagateIPSecCertRegenToTwins
// twin-chain walker. SQL preserved verbatim including DISTINCT
// and the extra JOIN to ipsec_certificate_authorities for the
// agent_id projection.
func (r *IPSecSQL) EnumerateCloneCAsWithAgentByTwinChainRows(ctx context.Context, srcCAID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT DISTINCT ci.ca_id, cca.agent_id
		FROM ipsec_interfaces si
		JOIN interface_twins it ON it.protocol = 'ipsec' AND it.source_interface_id = si.id
		JOIN ipsec_interfaces ci ON ci.id = it.clone_interface_id
		JOIN ipsec_certificate_authorities cca ON cca.id = ci.ca_id
		WHERE si.ca_id = $1`, srcCAID)
}

// GetCertificateForRegenPropagationRow migrated from
// cmd/gateway/twin_autosync.go's propagateIPSecCertRegenToTwins
// initial source-cert + source-CA-agent load. SQL preserved
// verbatim including the COALESCE-to-empty-string sentinels on
// certificate_pem, private_key_encrypted, and serial_number.
func (r *IPSecSQL) GetCertificateForRegenPropagationRow(ctx context.Context, certID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT c.ca_id, c.common_name, c.certificate_type,
		       COALESCE(c.certificate_pem, ''), COALESCE(c.private_key_encrypted, ''),
		       COALESCE(c.serial_number, ''), c.fingerprint_sha256,
		       c.issued_at, c.expires_at,
		       ca.agent_id
		FROM ipsec_certificates c
		JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id
		WHERE c.id = $1`, certID)
}

// FindLastRevokedCloneCertRow migrated from
// cmd/gateway/twin_autosync.go's per-clone-CA OLD-cert lookup. SQL
// preserved verbatim including ORDER BY id DESC LIMIT 1 to pick
// the most recently revoked match.
func (r *IPSecSQL) FindLastRevokedCloneCertRow(ctx context.Context, cloneCAID int, commonName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM ipsec_certificates
		WHERE ca_id = $1 AND common_name = $2 AND revoked = true
		ORDER BY id DESC LIMIT 1`,
		cloneCAID, commonName)
}

// InsertCloneCertificateRow migrated from
// cmd/gateway/twin_autosync.go's per-clone-CA new-cert INSERT. SQL
// preserved verbatim including the RETURNING id which the caller
// scans into its local cloneCertID.
func (r *IPSecSQL) InsertCloneCertificateRow(ctx context.Context, caID int, commonName, certType, serial, certPEM, privKeyEnc string, fingerprint sql.NullString, issuedAt, expiresAt sql.NullTime) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_certificates (
			ca_id, common_name, certificate_type, serial_number,
			certificate_pem, private_key_encrypted, fingerprint_sha256,
			issued_at, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id`,
		caID, commonName, certType, serial, certPEM, privKeyEnc, fingerprint, issuedAt, expiresAt)
}

// RepointConnectionsToCloneCert migrated from
// cmd/gateway/twin_autosync.go's per-clone-CA repoint UPDATE. SQL
// preserved verbatim including the updated_at touch. Returns
// rowsAffected so the caller can log whether anything was repointed.
func (r *IPSecSQL) RepointConnectionsToCloneCert(ctx context.Context, newCertID int, oldCertID int64) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections SET remote_cert_id = $1, updated_at = NOW()
		WHERE remote_cert_id = $2`,
		newCertID, oldCertID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// CountEnabledInterfacesByAgent migrated from
// cmd/gateway/connect_enrollment_v2_api.go's
// detectAvailableProtocols sniff. SQL preserved verbatim.
func (r *IPSecSQL) CountEnabledInterfacesByAgent(ctx context.Context, agentID string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM ipsec_interfaces
		WHERE agent_id = $1 AND status = 'active'
	`, agentID).Scan(&n)
	return n, err
}

// FirstEnabledInterfaceByAgentRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's provisionConnectIPSec
// "pick an arbitrary default iface" lookup. SQL preserved verbatim
// including ORDER BY id ASC LIMIT 1 for deterministic selection.
func (r *IPSecSQL) FirstEnabledInterfaceByAgentRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, interface_name,
		       COALESCE(ike_proposals, 'aes256gcm16-sha384-ecp384'),
		       COALESCE(esp_proposals, 'aes256gcm16-sha384')
		FROM ipsec_interfaces
		WHERE agent_id = $1 AND status = 'active'
		ORDER BY id ASC LIMIT 1
	`, agentID)
}

// InsertConnectConnectionRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's provisionConnectIPSec
// connection-insert. SQL preserved verbatim including the literal
// device_type='connect' that flags this as a Connect-enrollment
// connection for downstream cleanup.
func (r *IPSecSQL) InsertConnectConnectionRow(ctx context.Context, interfaceID int, connectionName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_connections (
			interface_id, connection_name, device_type, created_at, updated_at
		) VALUES ($1, $2, 'connect', NOW(), NOW())
		RETURNING id
	`, interfaceID, connectionName)
}

// GetConnectionCertBlobRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's provisionConnectIPSec
// cert blob lookup. Returns (ca cert PEM, client cert PEM, client key
// blob) for one connection, all COALESCE'd to ” so the enrolment path
// still gets a row before the agent has issued the cert.
//
// The three columns the migrated SQL named did not exist, so this query
// errored on EVERY call and the Connect IPSec enrolment shipped an empty
// cert bundle:
//   - ipsec_certificate_authorities has no ca_cert_pem. The CA PEM lives in
//     ca_certificate, with the legacy (mostly NULL) ca_cert as a fallback --
//     COALESCE(ca_certificate, ca_cert, ”) is the pattern already used by
//     FindCAByAgentAndCertRow / the CA loader in this file.
//   - ipsec_connections has neither certificate_pem nor private_key_encrypted.
//     Client cert material lives in ipsec_certificates, reached from the
//     connection through its remote_cert_id FK.
//
// The join to ipsec_certificates stays a LEFT JOIN for the same reason the
// others are: provisionConnectIPSec calls this straight after asking the
// agent to issue the cert, so remote_cert_id may still be NULL and the row
// must come back with empty strings rather than not at all.
func (r *IPSecSQL) GetConnectionCertBlobRow(ctx context.Context, connectionID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(c.ca_certificate, c.ca_cert, ''),
		       COALESCE(cert.certificate_pem, ''),
		       COALESCE(cert.private_key_encrypted, '')
		FROM ipsec_connections conn
		LEFT JOIN ipsec_interfaces i ON i.id = conn.interface_id
		LEFT JOIN ipsec_certificate_authorities c ON c.id = i.ca_id
		LEFT JOIN ipsec_certificates cert ON cert.id = conn.remote_cert_id
		WHERE conn.id = $1
	`, connectionID)
}

// GetConnectConnectionByPeerRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's getConnectIPSecConfig
// per-peer connection lookup. The (SELECT peer_name FROM wireguard_peers
// WHERE id=$1) subquery that joins cross-protocol is preserved.
//
// The projection is a CLIENT-side config (ConnectIPSecConfig: RemoteID is
// the SERVER's IKE identity, LocalID the client's own), so the identities
// are emitted in the client's frame -- the same swap the production
// mobile-profile generator performs and documents in
// ipsec_mobile_profiles_api.go ("Server's local_id (= server identity)
// becomes the client's RemoteID. Server's remote_id (= client identity)
// becomes the client's LocalID").
//
// Three columns the migrated SQL named did not exist, so this errored on
// EVERY call and the whole getConnectIPSecConfig path returned "no IPSec
// connection found for this enrollment":
//   - conn.local_id: ipsec_connections has no local_id at all (Postgres even
//     hints at local_ts). local_id lives on ipsec_interfaces -- but it is the
//     SERVER's identity (live: 'ipsshield2.vpn2.example.com'), so it
//     belongs in the RemoteID slot, NOT in LocalID. Feeding the server FQDN
//     back as the client's own IKE identity would not match the client
//     certificate and IKE_AUTH would fail. The client's identity is
//     conn.remote_id (live: 'alice-iphone-shielded@privycs.com'), i.e. what
//     the server records as its remote peer; connection_name stays the
//     fallback the original expression asked for. public_cert_domain takes
//     precedence for the server identity because applyIPSecServerCertData
//     sets local_id to the cert SAN only when a public cert is present.
//   - conn.certificate_pem / conn.private_key_encrypted: client cert material
//     lives in ipsec_certificates, reached via the remote_cert_id FK.
//   - ca.ca_cert_pem: the CA PEM column is ca_certificate (legacy ca_cert as
//     fallback), as in GetConnectionCertBlobRow.
func (r *IPSecSQL) GetConnectConnectionByPeerRow(ctx context.Context, peerID int, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT conn.id, COALESCE(ac.public_fqdn, COALESCE(ac.public_ipv4, '')),
		       COALESCE(NULLIF(i.public_cert_domain, ''), NULLIF(i.local_id, ''), ''),
		       COALESCE(NULLIF(conn.remote_id, ''), conn.connection_name),
		       COALESCE(i.ike_proposals, 'aes256gcm16-sha384-ecp384'),
		       COALESCE(i.esp_proposals, 'aes256gcm16-sha384'),
		       COALESCE(ca.ca_certificate, ca.ca_cert, ''),
		       COALESCE(cert.certificate_pem, ''),
		       COALESCE(cert.private_key_encrypted, '')
		FROM ipsec_connections conn
		JOIN ipsec_interfaces i ON i.id = conn.interface_id
		LEFT JOIN ipsec_certificate_authorities ca ON ca.id = i.ca_id
		LEFT JOIN ipsec_certificates cert ON cert.id = conn.remote_cert_id
		LEFT JOIN agent_configurations ac ON ac.agent_id = i.agent_id
		WHERE conn.connection_name = (SELECT peer_name FROM wireguard_peers WHERE id = $1)
		  AND i.agent_id = $2
		LIMIT 1
	`, peerID, agentID)
}

// GetConnectionForRoutingApplyRow migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's
// HandleApplyIPSecOverlayClientRouting initial load. SQL preserved
// verbatim including the COALESCE on push_dns that hands an empty
// array rather than NULL.
func (r *IPSecSQL) GetConnectionForRoutingApplyRow(ctx context.Context, connectionID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.interface_name, ii.agent_id, ii.interface_role,
		       COALESCE(ii.push_dns, '{}')
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
	`, connectionID)
}

// GetOverlayExitDetailsRow migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's exit-validation
// lookup. SQL preserved verbatim.
func (r *IPSecSQL) GetOverlayExitDetailsRow(ctx context.Context, exitID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT exit_name, network_namespace, is_active
		FROM ipsec_overlay_exits
		WHERE id = $1
	`, exitID)
}

// DeleteIPSecRoutingRulesByConnection migrated from two sites in
// cmd/gateway/ipsec_overlay_client_routing_api.go: the apply
// handler's "clear existing rule" step and the remove handler's
// "delete routing rule" step. Byte-identical SQL preserved verbatim
// including the client_protocol = 'ipsec' filter. Returns
// rowsAffected so the remove handler can surface a count; the
// apply handler ignores the return.
func (r *IPSecSQL) DeleteIPSecRoutingRulesByConnection(ctx context.Context, connectionID int) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		DELETE FROM peer_routing_rules
		WHERE ipsec_connection_id = $1 AND client_protocol = 'ipsec'
	`, connectionID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// InsertIPSecRoutingRuleViaInterfaceRow migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's primary
// routing-rule INSERT. SQL preserved verbatim including the
// SELECT subquery that pulls the server_interface_id from the
// connection's parent interface's overlay_provider_interface_id.
func (r *IPSecSQL) InsertIPSecRoutingRuleViaInterfaceRow(ctx context.Context, connectionID, exitID int, routingPolicy string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO peer_routing_rules (
			server_interface_id, ipsec_connection_id, ipsec_overlay_exit_id,
			client_protocol, routing_policy, enabled, created_at, updated_at
		)
		SELECT ii.overlay_provider_interface_id, $1, $2,
			'ipsec', $3, true, NOW(), NOW()
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
		RETURNING id
	`, connectionID, exitID, routingPolicy)
}

// InsertIPSecRoutingRuleFallbackRow migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's fallback
// routing-rule INSERT. SQL preserved verbatim including the
// SELECT wi.id FROM wireguard_interfaces LIMIT 1 subquery.
func (r *IPSecSQL) InsertIPSecRoutingRuleFallbackRow(ctx context.Context, connectionID, exitID int, routingPolicy string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO peer_routing_rules (
			server_interface_id, ipsec_connection_id, ipsec_overlay_exit_id,
			client_protocol, routing_policy, enabled, created_at, updated_at
		)
		SELECT wi.id, $1, $2, 'ipsec', $3, true, NOW(), NOW()
		FROM wireguard_interfaces wi
		LIMIT 1
		RETURNING id
	`, connectionID, exitID, routingPolicy)
}

// GetConnectionVIPsAndAgentRow migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's
// HandleRemoveIPSecOverlayClientRouting load. SQL preserved
// verbatim.
func (r *IPSecSQL) GetConnectionVIPsAndAgentRow(ctx context.Context, connectionID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.agent_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
	`, connectionID)
}

// GetClientRoutingAssignmentFnRow migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's
// HandleGetIPSecConnectionRouting. The SQL invokes the Postgres
// function get_client_routing_assignment which returns a 7-col
// row table for any client protocol; the second arg fixes
// protocol='ipsec'. Pattern-D row-handoff.
func (r *IPSecSQL) GetClientRoutingAssignmentFnRow(ctx context.Context, connectionID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT exit_protocol, exit_id, exit_name, routing_policy, namespace, veth_host, veth_ns
		FROM get_client_routing_assignment($1, 'ipsec')
	`, connectionID)
}

// InsertBypassNetworkWithPriorityRow migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's
// HandleAddIPSecBypassNetwork. SQL preserved verbatim.
func (r *IPSecSQL) InsertBypassNetworkWithPriorityRow(ctx context.Context, connectionID int, network, description string, priority int, networkType string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_bypass_networks (connection_id, network, description, priority, network_type)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, connectionID, network, description, priority, networkType)
}

// DeleteBypassNetworkByIDAndConnection migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's
// HandleDeleteIPSecBypassNetwork. SQL preserved verbatim. Returns
// rowsAffected so the handler can 404 when nothing matched.
func (r *IPSecSQL) DeleteBypassNetworkByIDAndConnection(ctx context.Context, networkID, connectionID int) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		DELETE FROM ipsec_bypass_networks
		WHERE id = $1 AND connection_id = $2
	`, networkID, connectionID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// ListEnabledBypassNetworksByTypeRows migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's
// getIPSecNetworksByType. SQL preserved verbatim including the
// WHERE-clause COALESCE(network_type, 'bypass') = $2 filter that
// treats NULL network_type as 'bypass'.
func (r *IPSecSQL) ListEnabledBypassNetworksByTypeRows(ctx context.Context, connectionID int, networkType string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT network
		FROM ipsec_bypass_networks
		WHERE connection_id = $1 AND enabled = true AND COALESCE(network_type, 'bypass') = $2
		ORDER BY priority ASC
	`, connectionID, networkType)
}

// GetConnectionVIPsAgentAndInterfaceRow migrated from
// cmd/gateway/ipsec_overlay_client_routing_api.go's
// syncIPSecBypassNetworksToAgent. SQL preserved verbatim.
func (r *IPSecSQL) GetConnectionVIPsAgentAndInterfaceRow(ctx context.Context, connectionID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.agent_id, ic.interface_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.id = $1
	`, connectionID)
}

// GetInterfaceForCloneTargetRow migrated from
// cmd/gateway/peer_clone_move_service.go's loadTargetInterface
// IPSec branch. SQL preserved verbatim including the literal ”
// for the address slot.
func (r *IPSecSQL) GetInterfaceForCloneTargetRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, interface_name, agent_id, '', COALESCE(interface_role, 'server')
		FROM ipsec_interfaces WHERE id = $1`, interfaceID)
}

// applyOverlayProviderFilter helper migrated from the inline-SQL
// dynamic-WHERE builder. Appends provider-list filters to the base
// query and args slice. Shared between Count and List methods so
// the predicates stay in lockstep.
func applyOverlayProviderFilter(query string, args []interface{}, filter IPSecOverlayProviderListFilter) (string, []interface{}, int) {
	argIdx := len(args) + 1
	if filter.AgentID != "" {
		query += fmt.Sprintf(" AND p.agent_id = $%d", argIdx)
		args = append(args, filter.AgentID)
		argIdx++
	}
	if filter.ProviderType != "" {
		query += fmt.Sprintf(" AND p.provider_type = $%d", argIdx)
		args = append(args, filter.ProviderType)
		argIdx++
	}
	return query, args, argIdx
}

// CountOverlayProvidersFiltered migrated from
// cmd/gateway/ipsec_overlay_api.go's getIPSecOverlayProviders
// count-query builder. SQL preserved verbatim including the 1=1
// anchor.
func (r *IPSecSQL) CountOverlayProvidersFiltered(ctx context.Context, filter IPSecOverlayProviderListFilter) (int, error) {
	query := "SELECT COUNT(*) FROM ipsec_overlay_providers p WHERE 1=1"
	args := []interface{}{}
	query, args, _ = applyOverlayProviderFilter(query, args, filter)
	var total int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&total)
	return total, err
}

// ListOverlayProvidersRows migrated from
// cmd/gateway/ipsec_overlay_api.go's getIPSecOverlayProviders
// list-query builder. SQL preserved verbatim including the
// COALESCE-wrapped exit_count + active_exit_count subqueries.
func (r *IPSecSQL) ListOverlayProvidersRows(ctx context.Context, filter IPSecOverlayProviderListFilter) (*sql.Rows, error) {
	query := `
		SELECT p.id, p.agent_id, p.name, p.provider_type, p.description, p.auth_method,
		       p.username_encrypted, p.password_encrypted, p.psk_encrypted,
		       p.certificate_encrypted, p.private_key_encrypted, p.ca_certificate,
		       p.ike_proposals, p.esp_proposals, p.enabled, p.created_at, p.updated_at,
		       COALESCE((SELECT COUNT(*) FROM ipsec_overlay_exits e WHERE e.provider_id = p.id), 0) as exit_count,
		       COALESCE((SELECT COUNT(*) FROM ipsec_overlay_exits e WHERE e.provider_id = p.id AND e.is_active = true), 0) as active_exit_count
		FROM ipsec_overlay_providers p
		WHERE 1=1
	`
	args := []interface{}{}
	var argIdx int
	query, args, argIdx = applyOverlayProviderFilter(query, args, filter)
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, filter.Limit, filter.Offset)
	return r.db.QueryContext(ctx, query, args...)
}

// GetOverlayProviderByIDRow migrated from
// cmd/gateway/ipsec_overlay_api.go's getIPSecOverlayProviderByID.
// SQL preserved verbatim including the two COALESCE-wrapped exit-
// count subqueries.
func (r *IPSecSQL) GetOverlayProviderByIDRow(ctx context.Context, providerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.id, p.agent_id, p.name, p.provider_type, p.description, p.auth_method,
		       p.username_encrypted, p.password_encrypted, p.psk_encrypted,
		       p.certificate_encrypted, p.private_key_encrypted, p.ca_certificate,
		       p.ike_proposals, p.esp_proposals, p.enabled, p.created_at, p.updated_at,
		       COALESCE((SELECT COUNT(*) FROM ipsec_overlay_exits e WHERE e.provider_id = p.id), 0) as exit_count,
		       COALESCE((SELECT COUNT(*) FROM ipsec_overlay_exits e WHERE e.provider_id = p.id AND e.is_active = true), 0) as active_exit_count
		FROM ipsec_overlay_providers p
		WHERE p.id = $1
	`, providerID)
}

// InsertOverlayProviderRow migrated from
// cmd/gateway/ipsec_overlay_api.go's createIPSecOverlayProvider.
// SQL preserved verbatim.
func (r *IPSecSQL) InsertOverlayProviderRow(ctx context.Context, agentID, name, providerType string, description *string, authMethod string, usernameEnc, passwordEnc, pskEnc, certificateEnc, privateKeyEnc *string, caCertificate *string, ikeProposals, espProposals interface{}, enabled bool) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_overlay_providers (
			agent_id, name, provider_type, description, auth_method,
			username_encrypted, password_encrypted, psk_encrypted,
			certificate_encrypted, private_key_encrypted, ca_certificate,
			ike_proposals, esp_proposals, enabled
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at, updated_at
	`, agentID, name, providerType, description, authMethod,
		usernameEnc, passwordEnc, pskEnc, certificateEnc, privateKeyEnc, caCertificate,
		ikeProposals, espProposals, enabled)
}

// UpdateOverlayProvider migrated from
// cmd/gateway/ipsec_overlay_api.go's updateIPSecOverlayProvider.
// SQL preserved verbatim including the COALESCE($N, col) pattern
// that protects existing values when the caller passes NULL.
func (r *IPSecSQL) UpdateOverlayProvider(ctx context.Context, providerID int, name, providerType, description, authMethod, ikeProposals, espProposals, enabled interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_overlay_providers SET
			name = COALESCE($2, name),
			provider_type = COALESCE($3, provider_type),
			description = COALESCE($4, description),
			auth_method = COALESCE($5, auth_method),
			ike_proposals = COALESCE($6, ike_proposals),
			esp_proposals = COALESCE($7, esp_proposals),
			enabled = COALESCE($8, enabled),
			updated_at = NOW()
		WHERE id = $1
	`, providerID, name, providerType, description, authMethod, ikeProposals, espProposals, enabled)
	return err
}

// applyOverlayExitFilter helper -- mirror of
// applyOverlayProviderFilter for the exits dynamic-WHERE.
func applyOverlayExitFilter(query string, args []interface{}, filter IPSecOverlayExitListFilter) (string, []interface{}, int) {
	argIdx := len(args) + 1
	if filter.ProviderID != nil {
		query += fmt.Sprintf(" AND e.provider_id = $%d", argIdx)
		args = append(args, *filter.ProviderID)
		argIdx++
	}
	if filter.CountryCode != nil {
		query += fmt.Sprintf(" AND e.country_code = $%d", argIdx)
		args = append(args, *filter.CountryCode)
		argIdx++
	}
	if filter.IsActive != nil {
		query += fmt.Sprintf(" AND e.is_active = $%d", argIdx)
		args = append(args, *filter.IsActive)
		argIdx++
	}
	if filter.HealthStatus != nil {
		query += fmt.Sprintf(" AND e.health_status = $%d", argIdx)
		args = append(args, *filter.HealthStatus)
		argIdx++
	}
	return query, args, argIdx
}

// CountOverlayExitsFiltered migrated from
// cmd/gateway/ipsec_overlay_api.go's getIPSecOverlayExits
// count-query builder.
func (r *IPSecSQL) CountOverlayExitsFiltered(ctx context.Context, filter IPSecOverlayExitListFilter) (int, error) {
	query := "SELECT COUNT(*) FROM ipsec_overlay_exits e WHERE 1=1"
	args := []interface{}{}
	query, args, _ = applyOverlayExitFilter(query, args, filter)
	var total int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&total)
	return total, err
}

// ListOverlayExitsRows migrated from
// cmd/gateway/ipsec_overlay_api.go's getIPSecOverlayExits
// list-query builder. SQL preserved verbatim including the JOIN
// to ipsec_overlay_providers and the ORDER BY weight DESC,
// created_at DESC.
func (r *IPSecSQL) ListOverlayExitsRows(ctx context.Context, filter IPSecOverlayExitListFilter) (*sql.Rows, error) {
	query := `
		SELECT e.id, e.provider_id, e.exit_name, e.server_hostname, e.server_port,
		       e.country_code, e.city, e.remote_id, e.local_ts, e.remote_ts,
		       e.weight, e.is_active, e.health_status, e.latency_ms,
		       e.last_health_check, e.last_connected_at,
		       e.network_namespace, e.veth_host_ip, e.veth_ns_ip,
		       e.created_at, e.updated_at,
		       p.name as provider_name, p.agent_id
		FROM ipsec_overlay_exits e
		JOIN ipsec_overlay_providers p ON e.provider_id = p.id
		WHERE 1=1
	`
	args := []interface{}{}
	var argIdx int
	query, args, argIdx = applyOverlayExitFilter(query, args, filter)
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY e.weight DESC, e.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, filter.Limit, filter.Offset)
	return r.db.QueryContext(ctx, query, args...)
}

// GetOverlayExitByIDRow migrated from
// cmd/gateway/ipsec_overlay_api.go's getIPSecOverlayExitByID. SQL
// preserved verbatim.
func (r *IPSecSQL) GetOverlayExitByIDRow(ctx context.Context, exitID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT e.id, e.provider_id, e.exit_name, e.server_hostname, e.server_port,
		       e.country_code, e.city, e.remote_id, e.local_ts, e.remote_ts,
		       e.weight, e.is_active, e.health_status, e.latency_ms,
		       e.last_health_check, e.last_connected_at,
		       e.network_namespace, e.veth_host_ip, e.veth_ns_ip,
		       e.created_at, e.updated_at,
		       p.name as provider_name, p.agent_id
		FROM ipsec_overlay_exits e
		JOIN ipsec_overlay_providers p ON e.provider_id = p.id
		WHERE e.id = $1
	`, exitID)
}

// FindOverlayInterfaceForProviderRow migrated from
// cmd/gateway/ipsec_overlay_api.go's createIPSecOverlayExit
// auto-resolve. SQL preserved verbatim.
func (r *IPSecSQL) FindOverlayInterfaceForProviderRow(ctx context.Context, providerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ii.id FROM ipsec_interfaces ii
		JOIN ipsec_overlay_providers p ON p.agent_id = ii.agent_id
		WHERE p.id = $1 AND ii.interface_role = 'overlay_providers'
		LIMIT 1
	`, providerID)
}

// InsertOverlayExitRow migrated from
// cmd/gateway/ipsec_overlay_api.go's createIPSecOverlayExit. SQL
// preserved verbatim.
func (r *IPSecSQL) InsertOverlayExitRow(ctx context.Context, providerID int, interfaceID *int, exitName string, serverHostname string, serverPort int, countryCode, city, remoteID *string, localTS, remoteTS interface{}, weight int, networkNamespace, vethHostIP, vethNsIP *string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_overlay_exits (
			provider_id, interface_id, exit_name, server_hostname, server_port,
			country_code, city, remote_id, local_ts, remote_ts, weight,
			network_namespace, veth_host_ip, veth_ns_ip
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at, updated_at
	`, providerID, interfaceID, exitName, serverHostname, serverPort,
		countryCode, city, remoteID, localTS, remoteTS, weight,
		networkNamespace, vethHostIP, vethNsIP)
}

// UpdateOverlayExitStatus migrated from
// cmd/gateway/ipsec_overlay_api.go's updateIPSecOverlayExitStatus.
// Internally branches on isActive: when true the UPDATE also
// writes last_connected_at = NOW(); when false it omits that
// column. SQL preserved verbatim across both branches.
func (r *IPSecSQL) UpdateOverlayExitStatus(ctx context.Context, exitID int, isActive bool, healthStatus string) error {
	query := `
		UPDATE ipsec_overlay_exits SET
			is_active = $2,
			health_status = $3,
			last_health_check = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`
	if isActive {
		query = `
			UPDATE ipsec_overlay_exits SET
				is_active = $2,
				health_status = $3,
				last_connected_at = NOW(),
				last_health_check = NOW(),
				updated_at = NOW()
			WHERE id = $1
		`
	}
	_, err := r.db.ExecContext(ctx, query, exitID, isActive, healthStatus)
	return err
}

// FindCAByAgentAndNameExceptIDRow migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go's ensureIPSecCAForAgent
// rename-collision guard. SQL preserved verbatim including the
// "id <> $3" exclusion and LIMIT 1.
func (r *IPSecSQL) FindCAByAgentAndNameExceptIDRow(ctx context.Context, agentID, name string, excludeID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM ipsec_certificate_authorities
		WHERE agent_id = $1 AND name = $2 AND id <> $3 LIMIT 1`,
		agentID, name, excludeID)
}

// FindCAIDByAgentAndNameRow migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go's ensureIPSecCAForAgent
// UNIQUE-constraint collision check. SQL preserved verbatim.
func (r *IPSecSQL) FindCAIDByAgentAndNameRow(ctx context.Context, agentID, name string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM ipsec_certificate_authorities
		WHERE agent_id = $1 AND name = $2 LIMIT 1`,
		agentID, name)
}

// InsertCloneCertificateAuthorityRow migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go's ensureIPSecCAForAgent
// INSERT...SELECT. SQL preserved verbatim including the $5
// double-write to ca_cert and ca_certificate and the dual NOW()
// timestamps.
func (r *IPSecSQL) InsertCloneCertificateAuthorityRow(ctx context.Context, targetAgentID, name, tgtKey string, srcCAID int, caCertPEM string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_certificate_authorities
			(agent_id, name, description, ca_cert, ca_certificate, ca_key_encrypted, ca_serial,
			 country, state, locality, organization, organizational_unit, common_name,
			 key_type, key_size, digest, days_valid, validity_days, crl, crl_updated_at, crl_next_update,
			 is_active, issued_at, expires_at, created_at, updated_at, created_by)
		SELECT $1, $2, description, $5, $5, $3, ca_serial,
			 country, state, locality, organization, organizational_unit, common_name,
			 key_type, key_size, digest, days_valid, validity_days, crl, crl_updated_at, crl_next_update,
			 is_active, issued_at, expires_at, NOW(), NOW(), created_by
		FROM ipsec_certificate_authorities WHERE id = $4
		RETURNING id`,
		targetAgentID, name, tgtKey, srcCAID, caCertPEM)
}

// GetSourceIPSecCertForCloneRow migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go's cloneIPSecCertUnderCA
// source-cert load. SQL preserved verbatim including the JOIN to
// ipsec_certificate_authorities for the source-agent id.
func (r *IPSecSQL) GetSourceIPSecCertForCloneRow(ctx context.Context, certID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT c.certificate_pem, COALESCE(c.private_key_encrypted, ''),
		       c.certificate_type, c.common_name, COALESCE(c.fingerprint_sha256, ''),
		       ca.agent_id
		FROM ipsec_certificates c
		JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id
		WHERE c.id = $1`, certID)
}

// FindIPSecCertByFingerprintRow migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go's cloneIPSecCertUnderCA
// idempotency primary check. SQL preserved verbatim.
func (r *IPSecSQL) FindIPSecCertByFingerprintRow(ctx context.Context, caID int, fingerprintSHA256 string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM ipsec_certificates
		WHERE ca_id = $1 AND fingerprint_sha256 = $2 LIMIT 1`,
		caID, fingerprintSHA256)
}

// FindIPSecCertByPEMRow migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go's cloneIPSecCertUnderCA
// idempotency secondary check (when the source cert has no
// fingerprint). SQL preserved verbatim.
func (r *IPSecSQL) FindIPSecCertByPEMRow(ctx context.Context, caID int, certificatePEM string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM ipsec_certificates
		WHERE ca_id = $1 AND certificate_pem = $2 LIMIT 1`,
		caID, certificatePEM)
}

// InsertCloneIPSecCertRow migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go's cloneIPSecCertUnderCA
// INSERT...SELECT. SQL preserved verbatim.
func (r *IPSecSQL) InsertCloneIPSecCertRow(ctx context.Context, newCAID int, tgtStoredKey string, srcCertID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_certificates
			(ca_id, certificate_type, common_name, organization, organizational_unit,
			 certificate_pem, private_key_encrypted, serial_number, fingerprint_sha256,
			 issued_at, expires_at, revoked, revoked_at, revocation_reason,
			 created_at, created_by)
		SELECT $1, certificate_type, common_name, organization, organizational_unit,
			 certificate_pem, $2, serial_number, fingerprint_sha256,
			 issued_at, expires_at, revoked, revoked_at, revocation_reason,
			 NOW(), created_by
		FROM ipsec_certificates WHERE id = $3
		RETURNING id`,
		newCAID, tgtStoredKey, srcCertID)
}

// GetInterfacePKIRefsRow migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go's
// cloneIPSecPKIForInterface source-interface load. SQL preserved
// verbatim.
func (r *IPSecSQL) GetInterfacePKIRefsRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ca_id, local_cert_id, interface_name, local_id
		FROM ipsec_interfaces WHERE id = $1`, interfaceID)
}

// GetInterfaceNameAndLocalIDRow migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go's
// cloneIPSecPKIForInterface clone-interface name lookup. SQL
// preserved verbatim.
func (r *IPSecSQL) GetInterfaceNameAndLocalIDRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT interface_name, local_id FROM ipsec_interfaces WHERE id = $1`,
		interfaceID)
}

// GetAgentPublicFQDNRow migrated from
// cmd/gateway/peer_clone_move_ipsec_pki.go's
// cloneIPSecPKIForInterface target-agent-FQDN resolve. SQL
// preserved verbatim.
func (r *IPSecSQL) GetAgentPublicFQDNRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT public_fqdn FROM agent_configurations WHERE agent_id = $1`,
		agentID)
}

// applyCAListFilter helper migrated from getIPSecCAs builder.
func applyCAListFilter(query string, args []interface{}, filter IPSecCAListFilter) (string, []interface{}, int) {
	argIdx := len(args) + 1
	if filter.AgentID != "" {
		query += fmt.Sprintf(" AND ca.agent_id = $%d", argIdx)
		args = append(args, filter.AgentID)
		argIdx++
	}
	return query, args, argIdx
}

// CountCertificateAuthoritiesFiltered migrated from
// cmd/gateway/ipsec_pki_api.go's getIPSecCAs count-query.
func (r *IPSecSQL) CountCertificateAuthoritiesFiltered(ctx context.Context, filter IPSecCAListFilter) (int, error) {
	query := "SELECT COUNT(*) FROM ipsec_certificate_authorities ca WHERE 1=1"
	args := []interface{}{}
	query, args, _ = applyCAListFilter(query, args, filter)
	var total int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&total)
	return total, err
}

// ListCertificateAuthoritiesRows migrated from
// cmd/gateway/ipsec_pki_api.go's getIPSecCAs list-query builder.
// SQL preserved verbatim including the COALESCE-wrapped
// certificate_count subquery.
func (r *IPSecSQL) ListCertificateAuthoritiesRows(ctx context.Context, filter IPSecCAListFilter) (*sql.Rows, error) {
	query := `
		SELECT ca.id, ca.agent_id, ca.name, ca.common_name, ca.organization, ca.organizational_unit,
		       ca.country, ca.state, ca.locality, ca.key_type, ca.key_size, ca.validity_days,
		       ca.ca_certificate, ca.ca_key_encrypted, COALESCE(ca.ca_serial, 1),
		       ca.crl_distribution_points,
		       ca.issued_at, ca.expires_at, ca.created_at, ca.updated_at,
		       COALESCE((SELECT COUNT(*) FROM ipsec_certificates c WHERE c.ca_id = ca.id), 0) as certificate_count
		FROM ipsec_certificate_authorities ca
		WHERE 1=1
	`
	args := []interface{}{}
	var argIdx int
	query, args, argIdx = applyCAListFilter(query, args, filter)
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY ca.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, filter.Limit, filter.Offset)
	return r.db.QueryContext(ctx, query, args...)
}

// GetCertificateAuthorityByIDRow migrated from
// cmd/gateway/ipsec_pki_api.go's getIPSecCAByID. SQL preserved
// verbatim including the certificate_count subquery.
func (r *IPSecSQL) GetCertificateAuthorityByIDRow(ctx context.Context, caID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ca.id, ca.agent_id, ca.name, ca.common_name, ca.organization, ca.organizational_unit,
		       ca.country, ca.state, ca.locality, ca.key_type, ca.key_size, ca.validity_days,
		       ca.ca_certificate, ca.ca_key_encrypted, COALESCE(ca.ca_serial, 1),
		       ca.crl_distribution_points,
		       ca.issued_at, ca.expires_at, ca.created_at, ca.updated_at,
		       COALESCE((SELECT COUNT(*) FROM ipsec_certificates c WHERE c.ca_id = ca.id), 0) as certificate_count
		FROM ipsec_certificate_authorities ca
		WHERE ca.id = $1
	`, caID)
}

// InsertCertificateAuthorityRow migrated from
// cmd/gateway/ipsec_pki_api.go's createIPSecCA. SQL preserved
// verbatim.
func (r *IPSecSQL) InsertCertificateAuthorityRow(ctx context.Context, agentID, name, commonName string, organization, organizationalUnit, country, state, locality *string, keyType string, keySize, validityDays int, caCertificate, caKeyEncrypted string, crlDistributionPoints interface{}, issuedAt, expiresAt time.Time) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_certificate_authorities (
			agent_id, name, common_name, organization, organizational_unit,
			country, state, locality, key_type, key_size, validity_days,
			ca_certificate, ca_key_encrypted, crl_distribution_points,
			issued_at, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id, created_at, updated_at
	`, agentID, name, commonName, organization, organizationalUnit,
		country, state, locality, keyType, keySize, validityDays,
		caCertificate, caKeyEncrypted, crlDistributionPoints,
		issuedAt, expiresAt)
}

// applyCertListFilter helper migrated from getIPSecCertificates.
// CAID is always bound to $1; certificate_type is optional.
func applyCertListFilter(query string, args []interface{}, filter IPSecCertificateListFilter) (string, []interface{}, int) {
	args = append(args, filter.CAID)
	argIdx := 2
	if filter.CertificateType != "" {
		query += fmt.Sprintf(" AND c.certificate_type = $%d", argIdx)
		args = append(args, filter.CertificateType)
		argIdx++
	}
	return query, args, argIdx
}

// applyCertCountFilter helper -- count-side mirror with the
// unqualified column name (no c. alias) used by the count query.
func applyCertCountFilter(query string, args []interface{}, filter IPSecCertificateListFilter) (string, []interface{}) {
	args = append(args, filter.CAID)
	if filter.CertificateType != "" {
		query += " AND certificate_type = $2"
		args = append(args, filter.CertificateType)
	}
	return query, args
}

// CountCertificatesFiltered migrated from
// cmd/gateway/ipsec_pki_api.go's getIPSecCertificates count-query.
func (r *IPSecSQL) CountCertificatesFiltered(ctx context.Context, filter IPSecCertificateListFilter) (int, error) {
	query := "SELECT COUNT(*) FROM ipsec_certificates WHERE ca_id = $1"
	args := []interface{}{}
	query, args = applyCertCountFilter(query, args, filter)
	var total int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&total)
	return total, err
}

// ListCertificatesRows migrated from
// cmd/gateway/ipsec_pki_api.go's getIPSecCertificates list-query
// builder. SQL preserved verbatim including the JOIN to
// ipsec_certificate_authorities for the ca_name column.
func (r *IPSecSQL) ListCertificatesRows(ctx context.Context, filter IPSecCertificateListFilter) (*sql.Rows, error) {
	query := `
		SELECT c.id, c.ca_id, c.common_name, c.certificate_type, c.serial_number,
		       c.certificate_pem, c.private_key_encrypted,
		       c.issued_at, c.expires_at, c.revoked_at, c.revocation_reason,
		       c.created_at,
		       ca.name as ca_name
		FROM ipsec_certificates c
		JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id
		WHERE c.ca_id = $1
	`
	args := []interface{}{}
	var argIdx int
	query, args, argIdx = applyCertListFilter(query, args, filter)
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY c.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, filter.Limit, filter.Offset)
	return r.db.QueryContext(ctx, query, args...)
}

// GetCertificateByIDRow migrated from
// cmd/gateway/ipsec_pki_api.go's getIPSecCertificateByID. SQL
// preserved verbatim.
func (r *IPSecSQL) GetCertificateByIDRow(ctx context.Context, certID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT c.id, c.ca_id, c.common_name, c.certificate_type, c.serial_number,
		       c.certificate_pem, c.private_key_encrypted,
		       c.issued_at, c.expires_at, c.revoked_at, c.revocation_reason,
		       c.created_at,
		       ca.name as ca_name
		FROM ipsec_certificates c
		JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id
		WHERE c.id = $1
	`, certID)
}

// InsertCertificateRow migrated from
// cmd/gateway/ipsec_pki_api.go's createIPSecCertificate. SQL
// preserved verbatim.
func (r *IPSecSQL) InsertCertificateRow(ctx context.Context, caID int, commonName, certificateType, serialNumber, certificatePEM, privateKeyEncrypted string, issuedAt, expiresAt time.Time) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_certificates (
			ca_id, common_name, certificate_type, serial_number,
			certificate_pem, private_key_encrypted,
			issued_at, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`, caID, commonName, certificateType, serialNumber, certificatePEM, privateKeyEncrypted, issuedAt, expiresAt)
}

// RepointCertRefOnConnectionRemote migrated from
// cmd/gateway/ipsec_pki_api.go's repointIPSecCertReferences. One
// of three methods keyed on (table, column) -- distinct rather
// than collapsed because the three FK columns live on two distinct
// tables and the SQL is byte-identical except for the SET column
// name.
func (r *IPSecSQL) RepointCertRefOnConnectionRemote(ctx context.Context, newID, oldID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_connections SET remote_cert_id = $1 WHERE remote_cert_id = $2`,
		newID, oldID)
	return err
}

// RepointCertRefOnInterfaceLocal migrated from
// cmd/gateway/ipsec_pki_api.go's repointIPSecCertReferences.
func (r *IPSecSQL) RepointCertRefOnInterfaceLocal(ctx context.Context, newID, oldID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_interfaces SET local_cert_id = $1 WHERE local_cert_id = $2`,
		newID, oldID)
	return err
}

// RepointCertRefOnInterfaceRemote migrated from
// cmd/gateway/ipsec_pki_api.go's repointIPSecCertReferences.
func (r *IPSecSQL) RepointCertRefOnInterfaceRemote(ctx context.Context, newID, oldID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_interfaces SET remote_cert_id = $1 WHERE remote_cert_id = $2`,
		newID, oldID)
	return err
}

// IncrementAndReturnCASerial migrated from
// cmd/gateway/ipsec_pki_api.go's getAndIncrementCASerial. SQL
// preserved verbatim including the updated_at = NOW() touch and
// the RETURNING ca_serial.
func (r *IPSecSQL) IncrementAndReturnCASerial(ctx context.Context, caID int) (int64, error) {
	var serial int64
	err := r.db.QueryRowContext(ctx,
		`UPDATE ipsec_certificate_authorities
		 SET ca_serial = ca_serial + 1, updated_at = NOW()
		 WHERE id = $1
		 RETURNING ca_serial`,
		caID).Scan(&serial)
	return serial, err
}

// --- Clone/move + cross-agent secret migration (peer_clone_move_ipsec.go) ---

// LoadConnectionForCloneRow -- loadIPSecConnection.
//
// local_ts / remote_ts / peer_networks are text[] columns. They MUST be cast
// to text before COALESCE: coalescing a text[] with an empty-string literal
// makes Postgres coerce that literal to text[] and the whole query fails with
// "malformed array literal" for every row. The ::text cast yields a Postgres array
// literal ({a,b}) that scans into the caller's string fields, and the default
// is the empty-array literal, not the empty string, so the value round-trips
// back into the same text[] columns on the cloned row.
func (r *IPSecSQL) LoadConnectionForCloneRow(ctx context.Context, connID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT c.id, c.connection_name, c.interface_id, i.interface_name, i.agent_id,
			COALESCE(c.remote_id, ''), COALESCE(c.remote_id_type, 'keyid'),
			COALESCE(c.remote_address, ''), COALESCE(c.remote_port, 500),
			COALESCE(c.local_ts::text, '{}'), COALESCE(c.remote_ts::text, '{}'),
			COALESCE(c.connection_type, 'tunnel'),
			COALESCE(c.start_action, 'none'), COALESCE(c.close_action, 'none'), COALESCE(c.dpd_action, 'clear'),
			COALESCE(c.auth_method, 'pubkey'), COALESCE(c.remote_cert_id, 0),
			COALESCE(c.psk_encrypted, ''), COALESCE(c.eap_identity, ''), COALESCE(c.eap_password_encrypted, ''),
			COALESCE(c.virtual_ip, ''), COALESCE(c.virtual_ip_ipv6, ''),
			COALESCE(c.request_virtual_ip, false),
			c.user_id, COALESCE(c.peer_networks::text, '{}'),
			COALESCE(c.server_networks::text, '{}'), COALESCE(c.device_type, 'mobile'),
			COALESCE(i.interface_role, 'server')
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1`, connID)
}

// InsertClonedConnectionRow -- processOneIPSecConnection insert (RETURNING id;
// 24 values variadic).
//
// $7=local_ts, $8=remote_ts, $22=peer_networks, $24=server_networks arrive as
// the Postgres array literals produced by LoadConnectionForCloneRow ({a,b}).
// The explicit ::text[] casts force those literals to re-parse as text[]
// independent of the driver's parameter-type inference, so the cloned row
// carries the same arrays as the source row instead of erroring or storing a
// single-element string.
//
// device_type ($23) and server_networks are carried explicitly: the column
// default ('mobile' / '{}') would silently re-type a cloned 'connect'
// enrollment connection. A twin with autosync enabled would have both repaired
// by SyncConnectionFieldsToClone on the next reconcile, but a twin with
// autosync disabled never reconciles, so the clone must be born correct.
func (r *IPSecSQL) InsertClonedConnectionRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO ipsec_connections
			(interface_id, connection_name, remote_id, remote_id_type, remote_address, remote_port,
			 local_ts, remote_ts, connection_type, start_action, close_action, dpd_action,
			 auth_method, remote_cert_id, psk_encrypted, eap_identity, eap_password_encrypted,
			 virtual_ip, virtual_ip_ipv6, request_virtual_ip, user_id, peer_networks,
			 device_type, server_networks,
			 created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7::text[], $8::text[], $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22::text[], $23, $24::text[], CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id`, args...)
}

// CopyConnectionBypassNetworks copies a connection's bypass/excluded networks onto
// a freshly cloned connection.
//
// The SQL used to insert into updated_at, which ipsec_bypass_networks does not have,
// so the statement errored on EVERY call -- and the caller discarded the error with
// `_ =`, so a connection cloned onto a twin landed with ZERO bypass rows. The next
// twin reconcile restored them (SyncBypassNetworksToClone diffs them), which is why
// bypass networks appeared to go missing only "sometimes".
//
// network_type must be carried too: without it every row would fall back to the
// column default and an "excluded" network would silently become a "bypass" one.
func (r *IPSecSQL) CopyConnectionBypassNetworks(ctx context.Context, newConnID, srcConnID int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ipsec_bypass_networks (connection_id, network, description, enabled, priority, network_type, created_at)
		SELECT $1, network, description, enabled, priority, network_type, CURRENT_TIMESTAMP
		FROM ipsec_bypass_networks WHERE connection_id = $2
		ON CONFLICT DO NOTHING`, newConnID, srcConnID)
	return err
}

// GetConnectionRoutingRuleRow -- copyIPSecRoutingRule select. SQL preserved
// verbatim.
func (r *IPSecSQL) GetConnectionRoutingRuleRow(ctx context.Context, srcConnID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(routing_policy, 'geo_nearest'), COALESCE(round_robin_region, ''),
			COALESCE(round_robin_interval_seconds, 300),
			COALESCE(client_protocol, 'ipsec'), COALESCE(exit_protocol, 'wireguard'),
			COALESCE(protocol_preference, 'any')
		FROM peer_routing_rules WHERE ipsec_connection_id = $1 AND enabled = true LIMIT 1`, srcConnID)
}

// InsertConnectionRoutingRule -- copyIPSecRoutingRule insert. SQL preserved
// verbatim (ON CONFLICT DO NOTHING; 8 values variadic).
func (r *IPSecSQL) InsertConnectionRoutingRule(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, ipsec_connection_id, routing_policy, round_robin_region,
			 round_robin_interval_seconds, client_protocol, exit_protocol, protocol_preference,
			 enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT DO NOTHING`, args...)
	return err
}

// ListConnectionSecretsRows -- reEncryptIPSecConnectionSecretsForAgent
// connection list. SQL preserved verbatim. Blobs only -- no decryption.
func (r *IPSecSQL) ListConnectionSecretsRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT id, COALESCE(psk_encrypted, ''), COALESCE(eap_password_encrypted, '')
		   FROM ipsec_connections WHERE interface_id = $1`, interfaceID)
}

// ListEAPUserSecretsRows -- reEncryptIPSecConnectionSecretsForAgent EAP-user
// list. SQL preserved verbatim. Blobs only -- no decryption.
func (r *IPSecSQL) ListEAPUserSecretsRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT id, COALESCE(password_encrypted, '')
		   FROM ipsec_eap_users WHERE interface_id = $1`, interfaceID)
}

// GetCAAgentIDRow -- ipsecAgentIDForCA. SQL preserved verbatim.
func (r *IPSecSQL) GetCAAgentIDRow(ctx context.Context, caID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT agent_id FROM ipsec_certificate_authorities WHERE id = $1`, caID)
}

// ListCAEncryptedKeysRows -- migrateIPSecKeysToEncrypted CA scan. SQL preserved
// verbatim.
func (r *IPSecSQL) ListCAEncryptedKeysRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT id, agent_id, COALESCE(ca_key_encrypted, '') FROM ipsec_certificate_authorities`)
}

// SetCAEncryptedKey -- migrateIPSecKeysToEncrypted CA write-back. SQL preserved
// verbatim.
func (r *IPSecSQL) SetCAEncryptedKey(ctx context.Context, encryptedKey string, caID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_certificate_authorities SET ca_key_encrypted = $1 WHERE id = $2`, encryptedKey, caID)
	return err
}

// ListCertEncryptedKeysRows -- migrateIPSecKeysToEncrypted certificate scan. SQL
// preserved verbatim.
func (r *IPSecSQL) ListCertEncryptedKeysRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT c.id, ca.agent_id, COALESCE(c.private_key_encrypted, '')
		FROM ipsec_certificates c
		JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id`)
}

// GetMobileProfileConnectionRow -- mobile-profile generator connection load.
//
// public_cert_domain is projected from ii (the interface row reached by id via
// ic.interface_id), NOT looked up by interface_name: ipsec_interfaces is unique
// on (agent_id, interface_name) only, and a twinned interface keeps the SOURCE's
// interface_name on the target agent. A by-name lookup is therefore ambiguous and
// can return the SOURCE clone's cert hostname for the twin's profile.
func (r *IPSecSQL) GetMobileProfileConnectionRow(ctx context.Context, connectionID interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.connection_name,
		       ic.remote_address, ic.remote_id, ii.local_id,
		       ii.interface_name, ii.ike_proposals, ii.esp_proposals,
		       ic.remote_cert_id,
		       ac.public_fqdn,
		       COALESCE(ii.public_cert_domain, ''),
		       ii.push_routes,
		       ic.peer_networks,
		       ic.server_networks,
		       COALESCE(ii.interface_role, 'server'),
		       ii.pq_safe, ic.ppk_id, ic.ppk_secret_encrypted, ii.agent_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		LEFT JOIN agent_configurations ac ON ii.agent_id = ac.agent_id
		WHERE ic.id = $1
	`, connectionID)
}
