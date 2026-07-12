package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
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
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id AND c.is_connected = true), 0) as connected_count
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
			status, autostart, address, mobike, encap, pq_safe, ppk_id, ppk_secret_encrypted
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13,
			$14, $15, $16, $17, $18,
			$19, $20, $21, $22,
			$23, $24, $25, $26, $27, $28,
			$29, $30, $31, $32, $33, $34, $35, $36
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

// SyncConnectionFieldsToClone migrated from
// cmd/gateway/twin_autosync.go's syncIPSecConnectionFields. SQL
// preserved verbatim including all 16 IS DISTINCT FROM guard
// expressions.
func (r *IPSecSQL) SyncConnectionFieldsToClone(ctx context.Context, srcConnID, cloneConnID int) (bool, error) {
	// connection_name is synced (display-name propagation, issue #10). It
	// is no longer the twin match key — matchTwinEntity now pairs by
	// remote_id (see ListTwinEntitiesByInterfaceRows) — so copying the
	// source's renamed connection_name onto the clone is safe. Because
	// connection_name is the swanctl connection identifier, a change here
	// makes this UPDATE report changed=true, which the caller turns into a
	// full clone re-deploy (IPSec has no incremental agent command).
	res, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections AS c SET
			connection_name    = s.connection_name,
			remote_id          = s.remote_id,
			remote_id_type     = s.remote_id_type,
			remote_address     = s.remote_address,
			remote_port        = s.remote_port,
			local_ts           = s.local_ts,
			remote_ts          = s.remote_ts,
			connection_type    = s.connection_type,
			start_action       = s.start_action,
			close_action       = s.close_action,
			dpd_action         = s.dpd_action,
			auth_method        = s.auth_method,
			eap_identity       = s.eap_identity,
			virtual_ip         = s.virtual_ip,
			virtual_ip_ipv6    = s.virtual_ip_ipv6,
			request_virtual_ip = s.request_virtual_ip,
			peer_networks      = s.peer_networks,
			server_networks    = s.server_networks,
			user_id            = s.user_id,
			updated_at         = now()
		FROM ipsec_connections AS s
		WHERE c.id = $1 AND s.id = $2 AND (
			c.connection_name    IS DISTINCT FROM s.connection_name    OR
			c.remote_id          IS DISTINCT FROM s.remote_id          OR
			c.remote_id_type     IS DISTINCT FROM s.remote_id_type     OR
			c.remote_address     IS DISTINCT FROM s.remote_address     OR
			c.remote_port        IS DISTINCT FROM s.remote_port        OR
			c.local_ts           IS DISTINCT FROM s.local_ts           OR
			c.remote_ts          IS DISTINCT FROM s.remote_ts          OR
			c.connection_type    IS DISTINCT FROM s.connection_type    OR
			c.start_action       IS DISTINCT FROM s.start_action       OR
			c.close_action       IS DISTINCT FROM s.close_action       OR
			c.dpd_action         IS DISTINCT FROM s.dpd_action         OR
			c.auth_method        IS DISTINCT FROM s.auth_method        OR
			c.eap_identity       IS DISTINCT FROM s.eap_identity       OR
			c.virtual_ip         IS DISTINCT FROM s.virtual_ip         OR
			c.virtual_ip_ipv6    IS DISTINCT FROM s.virtual_ip_ipv6    OR
			c.request_virtual_ip IS DISTINCT FROM s.request_virtual_ip OR
			c.peer_networks      IS DISTINCT FROM s.peer_networks      OR
			c.server_networks    IS DISTINCT FROM s.server_networks    OR
			c.user_id            IS DISTINCT FROM s.user_id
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

// SyncInterfaceFieldsToClone migrated from
// cmd/gateway/twin_autosync.go's syncIPSecInterfaceFields. SQL
// preserved verbatim including all 13 IS DISTINCT FROM guard
// expressions.
func (r *IPSecSQL) SyncInterfaceFieldsToClone(ctx context.Context, srcID, cloneID int) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_interfaces AS c SET
			auth_method       = s.auth_method,
			ike_proposals     = s.ike_proposals,
			esp_proposals     = s.esp_proposals,
			ike_lifetime      = s.ike_lifetime,
			child_sa_lifetime = s.child_sa_lifetime,
			rekey_margin      = s.rekey_margin,
			rekey_fuzz        = s.rekey_fuzz,
			dpd_delay         = s.dpd_delay,
			dpd_timeout       = s.dpd_timeout,
			nat_traversal     = s.nat_traversal,
			push_dns          = s.push_dns,
			push_routes       = s.push_routes,
			psk_encrypted     = s.psk_encrypted,
			updated_at        = now()
		FROM ipsec_interfaces AS s
		WHERE c.id = $1 AND s.id = $2 AND (
			c.auth_method       IS DISTINCT FROM s.auth_method       OR
			c.ike_proposals     IS DISTINCT FROM s.ike_proposals     OR
			c.esp_proposals     IS DISTINCT FROM s.esp_proposals     OR
			c.ike_lifetime      IS DISTINCT FROM s.ike_lifetime      OR
			c.child_sa_lifetime IS DISTINCT FROM s.child_sa_lifetime OR
			c.rekey_margin      IS DISTINCT FROM s.rekey_margin      OR
			c.rekey_fuzz        IS DISTINCT FROM s.rekey_fuzz        OR
			c.dpd_delay         IS DISTINCT FROM s.dpd_delay         OR
			c.dpd_timeout       IS DISTINCT FROM s.dpd_timeout       OR
			c.nat_traversal     IS DISTINCT FROM s.nat_traversal     OR
			c.push_dns          IS DISTINCT FROM s.push_dns          OR
			c.push_routes       IS DISTINCT FROM s.push_routes       OR
			c.psk_encrypted     IS DISTINCT FROM s.psk_encrypted
		)`, cloneID, srcID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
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
// cert blob lookup. SQL preserved verbatim including the LEFT
// JOINs that let the call succeed before the agent has issued the
// cert.
func (r *IPSecSQL) GetConnectionCertBlobRow(ctx context.Context, connectionID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(c.ca_cert_pem, ''), COALESCE(conn.certificate_pem, ''),
		       COALESCE(conn.private_key_encrypted, '')
		FROM ipsec_connections conn
		LEFT JOIN ipsec_interfaces i ON i.id = conn.interface_id
		LEFT JOIN ipsec_certificate_authorities c ON c.id = i.ca_id
		WHERE conn.id = $1
	`, connectionID)
}

// GetConnectConnectionByPeerRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's
// getConnectIPSecConfig per-peer connection lookup. SQL preserved
// verbatim including the (SELECT peer_name FROM wireguard_peers
// WHERE id=$1) subquery that joins cross-protocol.
func (r *IPSecSQL) GetConnectConnectionByPeerRow(ctx context.Context, peerID int, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT conn.id, COALESCE(ac.public_fqdn, COALESCE(ac.public_ipv4, '')),
		       COALESCE(conn.remote_id, ''), COALESCE(conn.local_id, conn.connection_name),
		       COALESCE(i.ike_proposals, 'aes256gcm16-sha384-ecp384'),
		       COALESCE(i.esp_proposals, 'aes256gcm16-sha384'),
		       COALESCE(ca.ca_cert_pem, ''), COALESCE(conn.certificate_pem, ''),
		       COALESCE(conn.private_key_encrypted, '')
		FROM ipsec_connections conn
		JOIN ipsec_interfaces i ON i.id = conn.interface_id
		LEFT JOIN ipsec_certificate_authorities ca ON ca.id = i.ca_id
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
// enrollment connection, and unlike server_networks the device_type is not
// repaired by SyncConnectionFieldsToClone on a later twin reconcile.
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

// CopyConnectionBypassNetworks -- processOneIPSecConnection bypass copy. SQL
// preserved verbatim.
func (r *IPSecSQL) CopyConnectionBypassNetworks(ctx context.Context, newConnID, srcConnID int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ipsec_bypass_networks (connection_id, network, description, enabled, priority, created_at, updated_at)
		SELECT $1, network, description, enabled, priority, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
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
		       ii.pq_safe, ii.ppk_id, ii.ppk_secret_encrypted, ii.agent_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		LEFT JOIN agent_configurations ac ON ii.agent_id = ac.agent_id
		WHERE ic.id = $1
	`, connectionID)
}
