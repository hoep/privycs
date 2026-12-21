package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

// WireGuardSQL is the production *sql.DB-backed WireGuardRepository.
type WireGuardSQL struct {
	db *sql.DB
}

// NewWireGuardSQL returns a WireGuardSQL bound to the given *sql.DB.
func NewWireGuardSQL(db *sql.DB) *WireGuardSQL {
	return &WireGuardSQL{db: db}
}

// SetInterfaceStatus migrated from cmd/gateway/interface_migration_service.go.
// SQL preserved verbatim; updated_at is NOT touched because the original
// sites don't either.
func (r *WireGuardSQL) SetInterfaceStatus(ctx context.Context, ifaceID int, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_interfaces SET status = $1 WHERE id = $2`,
		status, ifaceID,
	)
	return err
}

// SetInterfaceSystemdEnabled migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *WireGuardSQL) SetInterfaceSystemdEnabled(ctx context.Context, ifaceID int, enabled bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_interfaces SET systemd_enabled = $1 WHERE id = $2`,
		enabled, ifaceID,
	)
	return err
}

// DeleteInterface migrated from cmd/gateway/interfaces_handlers_crud.go and
// cmd/gateway/interface_migration_service.go's rollback path.
func (r *WireGuardSQL) DeleteInterface(ctx context.Context, ifaceID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM wireguard_interfaces WHERE id = $1`,
		ifaceID,
	)
	if err == nil {
		DeleteTwinLinks(ctx, r.db, "wireguard", ifaceID)
	}
	return err
}

// DeleteOverlayInterfaceByName -- cleanupOverlayInterface delete. SQL preserved
// verbatim.
func (r *WireGuardSQL) DeleteOverlayInterfaceByName(ctx context.Context, name string) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`DELETE FROM wireguard_interfaces WHERE interface_name = $1 AND interface_role = 'overlay'`,
		name,
	)
}

// GetInterfaceIDByNameAndAgent returns the id of the wireguard interface with the
// given name on the given agent (0 if none). Used to reap interface records
// orphaned by a deploy that failed before the owning link recorded its
// site_*_interface_id, so an id-based delete would otherwise miss them.
func (r *WireGuardSQL) GetInterfaceIDByNameAndAgent(ctx context.Context, name, agentID string) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx,
		`SELECT id FROM wireguard_interfaces WHERE interface_name = $1 AND agent_id = $2 LIMIT 1`,
		name, agentID,
	).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return id, err
}

// SetPeerCountryCode migrated from cmd/gateway/connect_enrollment_api.go.
// SQL preserved verbatim.
func (r *WireGuardSQL) SetPeerCountryCode(ctx context.Context, peerID int, countryCode string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET country_code = $1 WHERE id = $2`,
		countryCode, peerID,
	)
	return err
}

// IsInterfaceObfuscationEnabled migrated from
// cmd/gateway/connect_enrollment_api.go. SQL preserved verbatim.
func (r *WireGuardSQL) IsInterfaceObfuscationEnabled(ctx context.Context, ifaceID int) (bool, error) {
	var enabled bool
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(obfuscation_enabled, false) FROM wireguard_interfaces WHERE id = $1`,
		ifaceID,
	).Scan(&enabled)
	return enabled, err
}

// ListInterfaceAllowedIPs migrated from
// cmd/gateway/connect_enrollment_api.go. SQL preserved verbatim. Per-row
// scan errors are silently skipped to match the original handler. The
// returned error is rows.Err() so the caller's WOULD-500[P1-5] partial-
// read observer keeps working.
func (r *WireGuardSQL) ListInterfaceAllowedIPs(ctx context.Context, ifaceID int) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT allowed_ips FROM wireguard_peers
		WHERE interface_id = $1 AND allowed_ips IS NOT NULL AND allowed_ips != ''
	`, ifaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ips []string
	for rows.Next() {
		var s string
		if rows.Scan(&s) == nil {
			ips = append(ips, s)
		}
	}
	return ips, rows.Err()
}

// DeletePeersByInterfaceID migrated from multiple sites:
// site_to_site_wizard_api.go, unified_vpn_interface_handlers.go, and
// interfaces_handlers_crud.go. SQL preserved verbatim.
func (r *WireGuardSQL) DeletePeersByInterfaceID(ctx context.Context, ifaceID int) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM wireguard_peers WHERE interface_id = $1",
		ifaceID,
	)
	return err
}

// DeletePeer migrated from multiple sites (peers_api.go, interfaces_peers_
// api.go, vpn_peers_bulk_api.go). Returns sql.Result so callers that
// inspect RowsAffected keep working. SQL preserved verbatim.
func (r *WireGuardSQL) DeletePeer(ctx context.Context, peerID int) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`DELETE FROM wireguard_peers WHERE id = $1`,
		peerID,
	)
}

// SetPeerEncryptedPrivateKey migrated from
// cmd/gateway/interface_migration_service.go's re-encryption loop. SQL
// preserved verbatim. Does NOT encrypt -- caller supplies an enveloped
// blob.
func (r *WireGuardSQL) SetPeerEncryptedPrivateKey(ctx context.Context, peerID int, encryptedKey string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET private_key_encrypted = $1 WHERE id = $2`,
		encryptedKey, peerID,
	)
	return err
}

// SetPeerEncryptedPresharedKey migrated from
// cmd/gateway/encryption_management_api.go and
// cmd/gateway/interface_migration_service.go. Returns sql.Result so the
// encryption_management_api caller can inspect RowsAffected. SQL preserved
// verbatim.
func (r *WireGuardSQL) SetPeerEncryptedPresharedKey(ctx context.Context, peerID int, encryptedKey string) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET preshared_key_encrypted = $1 WHERE id = $2`,
		encryptedKey, peerID,
	)
}

// SetPeerEncryptedKeys migrated from
// cmd/gateway/interface_migration_service.go's combined-update branch.
// SQL preserved verbatim.
func (r *WireGuardSQL) SetPeerEncryptedKeys(ctx context.Context, peerID int, encryptedPrivKey, encryptedPSK string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET private_key_encrypted = $1, preshared_key_encrypted = $2 WHERE id = $3`,
		encryptedPrivKey, encryptedPSK, peerID,
	)
	return err
}

// GetInterfaceAddress migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *WireGuardSQL) GetInterfaceAddress(ctx context.Context, ifaceID int) (sql.NullString, error) {
	var addr sql.NullString
	err := r.db.QueryRowContext(ctx,
		"SELECT address FROM wireguard_interfaces WHERE id = $1",
		ifaceID,
	).Scan(&addr)
	return addr, err
}

// SetInterfaceAddress migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim
// including the CURRENT_TIMESTAMP touch on updated_at.
func (r *WireGuardSQL) SetInterfaceAddress(ctx context.Context, ifaceID int, address string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE wireguard_interfaces SET address = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2",
		address, ifaceID,
	)
	return err
}

// GetInterfaceName migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *WireGuardSQL) GetInterfaceName(ctx context.Context, ifaceID int) (string, error) {
	var name string
	err := r.db.QueryRowContext(ctx,
		"SELECT interface_name FROM wireguard_interfaces WHERE id = $1",
		ifaceID,
	).Scan(&name)
	return name, err
}

// GetInterfaceOverlayProviderID migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *WireGuardSQL) GetInterfaceOverlayProviderID(ctx context.Context, ifaceID int) (sql.NullInt64, error) {
	var id sql.NullInt64
	err := r.db.QueryRowContext(ctx,
		`SELECT overlay_provider_interface_id FROM wireguard_interfaces WHERE id = $1`,
		ifaceID,
	).Scan(&id)
	return id, err
}

// CountInterfacesOnAgentByPort migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *WireGuardSQL) CountInterfacesOnAgentByPort(ctx context.Context, agentID string, port int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM wireguard_interfaces WHERE agent_id = $1 AND listen_port = $2`,
		agentID, port,
	).Scan(&n)
	return n, err
}

// CountInterfacesOnAgentByName migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *WireGuardSQL) CountInterfacesOnAgentByName(ctx context.Context, agentID, name string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM wireguard_interfaces WHERE agent_id = $1 AND interface_name = $2`,
		agentID, name,
	).Scan(&n)
	return n, err
}

// SetInterfaceAutostartByName migrated from
// cmd/gateway/interfaces_api.go. SQL preserved verbatim, including the
// (agent_id, interface_name) WHERE-clause shape -- callers that have
// the numeric id should use SetInterfaceAutostart instead.
func (r *WireGuardSQL) SetInterfaceAutostartByName(ctx context.Context, agentID, name string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_interfaces SET autostart = true WHERE agent_id = $1 AND interface_name = $2`,
		agentID, name,
	)
	return err
}

// SetInterfaceDescriptionByName stores an interface's description. The
// create path writes the row through UpsertWireGuardInterface, which has no
// description column, so the setup wizard's description was dropped.
func (r *WireGuardSQL) SetInterfaceDescriptionByName(ctx context.Context, agentID, name, description string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_interfaces SET description = $3 WHERE agent_id = $1 AND interface_name = $2`,
		agentID, name, description,
	)
	return err
}

// SetInterfaceFwMarkTableByName stores an interface's firewall mark and
// routing table ("" = wg-quick default, stored as 'auto').
func (r *WireGuardSQL) SetInterfaceFwMarkTableByName(ctx context.Context, agentID, name string, fwMark int, table string) error {
	if table == "" {
		table = "auto"
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_interfaces SET fw_mark = $3, routing_table = $4 WHERE agent_id = $1 AND interface_name = $2`,
		agentID, name, fwMark, table,
	)
	return err
}

// SetPeerInConfigFile migrated from
// cmd/gateway/interfaces_peers_api.go. SQL preserved verbatim.
func (r *WireGuardSQL) SetPeerInConfigFile(ctx context.Context, peerID int, inConfigFile bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET in_config_file = $1 WHERE id = $2`,
		inConfigFile, peerID,
	)
	return err
}

// GetInterfaceAgentID migrated from
// cmd/gateway/interface_migration_service.go (four call sites). SQL
// preserved verbatim.
func (r *WireGuardSQL) GetInterfaceAgentID(ctx context.Context, ifaceID int) (string, error) {
	var agentID string
	err := r.db.QueryRowContext(ctx,
		"SELECT agent_id FROM wireguard_interfaces WHERE id = $1",
		ifaceID,
	).Scan(&agentID)
	return agentID, err
}

// ListOverlayProvidersRows -- HandleListOverlayProviders. SQL preserved
// verbatim (preshared_key_encrypted opaque; countryCode bound to $1 and $2).
func (r *WireGuardSQL) ListOverlayProvidersRows(ctx context.Context, countryCode string, healthyOnly bool) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id, COALESCE(p.peer_name, ''), COALESCE(p.provider_country_code, ''),
			p.provider_city, p.endpoint, p.public_key,
			p.preshared_key_encrypted, p.allowed_ips, i.dns, COALESCE(i.mtu, 1420),
			COALESCE(p.persistent_keepalive, 25),
			COALESCE(p.health_status, 'unknown'), p.latency_ms, p.last_health_check,
			p.created_at, p.updated_at
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.interface_role = 'overlay_providers'
		  AND p.pending_deletion = false
		  AND ($1 = '' OR p.provider_country_code = $2)
		  AND ($3 = false OR p.health_status = 'healthy')
		ORDER BY p.created_at DESC
	`, countryCode, countryCode, healthyOnly)
}

// GetInterfaceRole migrated from
// cmd/gateway/interface_migration_service.go. Returns the
// COALESCE(interface_role, ”) value -- callers default the empty
// string locally so the migration stays verbatim per site.
func (r *WireGuardSQL) GetInterfaceRole(ctx context.Context, ifaceID int) (string, error) {
	var role string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(interface_role, '') FROM wireguard_interfaces WHERE id = $1`,
		ifaceID,
	).Scan(&role)
	return role, err
}

// GetInterfaceRoleRaw migrated from cmd/gateway/interfaces_peers_api.go
// (three call sites). SQL preserved verbatim WITHOUT the COALESCE that
// GetInterfaceRole uses -- callers scan into sql.NullString and inspect
// .Valid / .String in Go.
func (r *WireGuardSQL) GetInterfaceRoleRaw(ctx context.Context, ifaceID int) (sql.NullString, error) {
	var role sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT interface_role FROM wireguard_interfaces WHERE id = $1`,
		ifaceID,
	).Scan(&role)
	return role, err
}

// GetPeerInterfaceID migrated from multiple sites in
// overlay_client_routing.go, overlay_client_routing_api.go, and
// interface_twins_repo.go. SQL preserved verbatim.
func (r *WireGuardSQL) GetPeerInterfaceID(ctx context.Context, peerID int) (int, error) {
	var ifID int
	err := r.db.QueryRowContext(ctx,
		`SELECT interface_id FROM wireguard_peers WHERE id = $1`,
		peerID,
	).Scan(&ifID)
	return ifID, err
}

// GetPeerName migrated from multiple sites (overlay_namespace_manager.go,
// overlay_providers_simplified_api.go, vpn_peers_bulk_api.go,
// round_robin_rotation_worker.go). SQL preserved verbatim.
func (r *WireGuardSQL) GetPeerName(ctx context.Context, peerID int) (string, error) {
	var name string
	err := r.db.QueryRowContext(ctx,
		`SELECT peer_name FROM wireguard_peers WHERE id = $1`,
		peerID,
	).Scan(&name)
	return name, err
}

// CountPeersByInterfaceID migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *WireGuardSQL) CountPeersByInterfaceID(ctx context.Context, ifaceID int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1`,
		ifaceID,
	).Scan(&n)
	return n, err
}

// CountInterfacesWithOverlayProvider migrated from
// cmd/gateway/interface_migration_service.go.
func (r *WireGuardSQL) CountInterfacesWithOverlayProvider(ctx context.Context, providerIfaceID int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM wireguard_interfaces WHERE overlay_provider_interface_id = $1`,
		providerIfaceID,
	).Scan(&n)
	return n, err
}

// CountInterfacesByName migrated from
// cmd/gateway/interface_migration_service.go (two call sites in the
// rename pipeline's collision-detection branch).
func (r *WireGuardSQL) CountInterfacesByName(ctx context.Context, name string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM wireguard_interfaces WHERE interface_name = $1`,
		name,
	).Scan(&n)
	return n, err
}

// PeerExists migrated from cmd/gateway/overlay_client_routing.go's
// validate-peer-id site. Returns a bool computed from COUNT(*); the
// underlying SQL stays verbatim.
// PeerExists returns true iff a wireguard_peers row with the given id
// exists. The implementation uses SELECT COUNT(*) ... WHERE id = $1 on
// the primary-key index; Postgres optimizes this to a one-row index
// probe -- byte-identical execution plan to SELECT EXISTS(SELECT 1
// FROM wireguard_peers WHERE id = $1), which is the form the inline
// peer-key-import and overlay-routing sites used before being
// consolidated through this method. Documented here so future readers
// know the two SQL forms collapse to the same plan; either is
// correct.
func (r *WireGuardSQL) PeerExists(ctx context.Context, peerID int) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM wireguard_peers WHERE id = $1`,
		peerID,
	).Scan(&n)
	return n > 0, err
}

// GetPeerUserID migrated from cmd/gateway/connect_my_configs_api.go.
// SQL preserved verbatim, including COALESCE(user_id, ”).
func (r *WireGuardSQL) GetPeerUserID(ctx context.Context, peerID int) (string, error) {
	var ownerID string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(user_id, '') FROM wireguard_peers WHERE id = $1`,
		peerID,
	).Scan(&ownerID)
	return ownerID, err
}

// SetPeerDNSOnly migrated from cmd/gateway/peers_api.go.
// SQL preserved verbatim.
func (r *WireGuardSQL) SetPeerDNSOnly(ctx context.Context, peerID int, dnsOnly bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET dns_only = $1, updated_at = NOW() WHERE id = $2`,
		dnsOnly, peerID,
	)
	return err
}

// ClearPeerObfuscationOverrides migrated from cmd/gateway/peers_api.go.
// SQL preserved verbatim.
func (r *WireGuardSQL) ClearPeerObfuscationOverrides(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET obfuscation_overrides = NULL, updated_at = NOW() WHERE id = $1`,
		peerID,
	)
	return err
}

// SetPeerObfuscationOverrides migrated from cmd/gateway/peers_api.go.
// SQL preserved verbatim including the explicit ::jsonb cast on $1.
func (r *WireGuardSQL) SetPeerObfuscationOverrides(ctx context.Context, peerID int, overrideJSON []byte) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET obfuscation_overrides = $1::jsonb, updated_at = NOW() WHERE id = $2`,
		string(overrideJSON), peerID,
	)
	return err
}

// DeletePeerByOwner migrated from cmd/gateway/user_selfservice_api.go.
// SQL preserved verbatim.
func (r *WireGuardSQL) DeletePeerByOwner(ctx context.Context, peerID int, userID string) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`DELETE FROM wireguard_peers WHERE id = $1 AND user_id = $2`,
		peerID, userID,
	)
}

// DeletePeerBypassNetworks migrated from
// cmd/gateway/peer_clone_move_service.go's removePeerFromSource cascade.
// SQL preserved verbatim.
func (r *WireGuardSQL) DeletePeerBypassNetworks(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM peer_bypass_networks WHERE peer_id = $1`,
		peerID,
	)
	return err
}

// DeletePeerRoutingRules migrated from
// cmd/gateway/peer_clone_move_service.go's removePeerFromSource cascade.
// SQL preserved verbatim. Uses peer_id column (WireGuard side); the
// OpenVPN counterpart uses openvpn_client_id and lives on
// OpenVPNRepository.
func (r *WireGuardSQL) DeletePeerRoutingRules(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM peer_routing_rules WHERE peer_id = $1`,
		peerID,
	)
	return err
}

// DeleteConnectClientCredentials migrated from
// cmd/gateway/peer_clone_move_service.go's removePeerFromSource cascade.
// SQL preserved verbatim.
func (r *WireGuardSQL) DeleteConnectClientCredentials(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM connect_client_credentials WHERE peer_id = $1`,
		peerID,
	)
	return err
}

// UnmarkPeerPendingDeletion migrated from the rollback paths in
// cmd/gateway/vpn_peers_bulk_api.go's deleteOverlayPeerViaAgent and
// deleteRegularPeerViaAgent. SQL preserved verbatim.
func (r *WireGuardSQL) UnmarkPeerPendingDeletion(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET pending_deletion = false, is_active = true WHERE id = $1`,
		peerID,
	)
	return err
}

// CountPeersByPublicKeyOnInterface migrated from the peer-clone-move
// duplicate-detection sites in cmd/gateway/peer_clone_move_service.go
// and cmd/gateway/peer_clone_move_api.go. SQL preserved verbatim.
func (r *WireGuardSQL) CountPeersByPublicKeyOnInterface(ctx context.Context, ifaceID int, publicKey string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1 AND public_key = $2`,
		ifaceID, publicKey,
	).Scan(&n)
	return n, err
}

// CountOverlayClientPeersByID migrated from
// cmd/gateway/overlay_client_routing.go's DetectClientType. SQL
// preserved verbatim including the JOIN to wireguard_interfaces and
// the interface_role = 'overlay_clients' literal.
func (r *WireGuardSQL) CountOverlayClientPeersByID(ctx context.Context, id int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1 AND i.interface_role = 'overlay_clients'
	`, id).Scan(&n)
	return n, err
}

// SetPeerGeoInfo migrated from
// cmd/gateway/overlay_client_routing.go's UpdateClientGeoInfo. SQL
// preserved verbatim including the 5-column SET block.
func (r *WireGuardSQL) SetPeerGeoInfo(ctx context.Context, peerID int, lastSeenIP, countryCode, city string, latitude, longitude float64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET last_seen_ip = $1,
		    client_country_code = $2,
		    client_city = $3,
		    client_latitude = $4,
		    client_longitude = $5
		WHERE id = $6
	`, lastSeenIP, countryCode, city, latitude, longitude, peerID)
	return err
}

// SetPeerRTT migrated from
// cmd/gateway/overlay_client_routing.go's UpdateClientRTT. SQL preserved
// verbatim.
func (r *WireGuardSQL) SetPeerRTT(ctx context.Context, peerID int, rttMs float64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers SET client_rtt_ms = $1 WHERE id = $2
	`, rttMs, peerID)
	return err
}

// SetPeerRoutingProviderManual migrated from
// cmd/gateway/overlay_client_routing.go's SetManualExit (update branch).
// SQL preserved verbatim including the routing_policy = 'manual'
// literal, NOW() stamp, and the enabled = true filter that scopes the
// update to active rules only.
func (r *WireGuardSQL) SetPeerRoutingProviderManual(ctx context.Context, peerID, exitPeerID int) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1, routing_policy = 'manual', updated_at = NOW()
		WHERE peer_id = $2 AND enabled = true
	`, exitPeerID, peerID)
}

// InsertManualPeerRoutingRule migrated from
// cmd/gateway/overlay_client_routing.go's SetManualExit (insert branch).
// SQL preserved verbatim including the routing_policy = 'manual' and
// enabled = true literals.
func (r *WireGuardSQL) InsertManualPeerRoutingRule(ctx context.Context, serverInterfaceID, peerID, exitPeerID int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, enabled)
		VALUES ($1, $2, $3, 'manual', true)
	`, serverInterfaceID, peerID, exitPeerID)
	return err
}

// GetPeerLastSeenAndCountry migrated from
// cmd/gateway/overlay_client_routing.go's getClientCountry (WG branch).
// SQL preserved verbatim.
func (r *WireGuardSQL) GetPeerLastSeenAndCountry(ctx context.Context, peerID int) (sql.NullString, sql.NullString, error) {
	var lastSeenIP, country sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT last_seen_ip, client_country_code
		FROM wireguard_peers
		WHERE id = $1
	`, peerID).Scan(&lastSeenIP, &country)
	return lastSeenIP, country, err
}

// SetPeerGeoInfoWithoutIP migrated from
// cmd/gateway/overlay_client_routing.go's selectGeoExit (refresh-on-
// GeoIP-change branch). SQL preserved verbatim, 4-column SET WITHOUT
// last_seen_ip (the calling code only refreshes the country/city/
// lat/lon when GeoIP differs from stored).
func (r *WireGuardSQL) SetPeerGeoInfoWithoutIP(ctx context.Context, peerID int, countryCode, city string, latitude, longitude float64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET client_country_code = $1, client_city = $2,
		    client_latitude = $3, client_longitude = $4
		WHERE id = $5
	`, countryCode, city, latitude, longitude, peerID)
	return err
}

// GetPeerRTT migrated from
// cmd/gateway/overlay_client_routing.go's selectLowestLatencyExit. SQL
// preserved verbatim.
func (r *WireGuardSQL) GetPeerRTT(ctx context.Context, peerID int) (sql.NullFloat64, error) {
	var rtt sql.NullFloat64
	err := r.db.QueryRowContext(ctx, `
		SELECT client_rtt_ms FROM wireguard_peers WHERE id = $1
	`, peerID).Scan(&rtt)
	return rtt, err
}

// GetRoundRobinConfigByPeerRow migrated from
// cmd/gateway/overlay_client_routing.go's selectRoundRobinExit. SQL
// preserved verbatim including the enabled = true filter and the
// LIMIT 1 tail. Pattern-D row-handoff.
func (r *WireGuardSQL) GetRoundRobinConfigByPeerRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, round_robin_region, round_robin_interval_seconds,
		       round_robin_current_index, round_robin_last_rotation
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, peerID)
}

// AdvanceRoundRobinRotation migrated from
// cmd/gateway/overlay_client_routing.go's selectRoundRobinExit (rotation
// branch). SQL preserved verbatim including the NOW() stamp.
func (r *WireGuardSQL) AdvanceRoundRobinRotation(ctx context.Context, routingRuleID, index int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET round_robin_current_index = $1, round_robin_last_rotation = NOW()
		WHERE id = $2
	`, index, routingRuleID)
	return err
}

// ManualExitForPeerRow migrated from
// cmd/gateway/overlay_client_routing.go's selectManualExit. SQL
// preserved verbatim including the JOIN, COALESCE country fallback,
// and the enabled = true filter on peer_routing_rules.
func (r *WireGuardSQL) ManualExitForPeerRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			prr.routing_provider_peer_id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms
		FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.routing_provider_peer_id = p.id
		WHERE prr.peer_id = $1 AND prr.enabled = true
		LIMIT 1
	`, peerID)
}

// LowestLatencyExitForInterfaceRow migrated from
// cmd/gateway/overlay_client_routing.go's selectLowestLatencyExit. SQL
// preserved verbatim including the latency_ms IS NOT NULL filter and
// ORDER BY ASC tail.
func (r *WireGuardSQL) LowestLatencyExitForInterfaceRow(ctx context.Context, providerInterfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms IS NOT NULL
		ORDER BY p.latency_ms ASC
		LIMIT 1
	`, providerInterfaceID)
}

// ExitByCountryForInterfaceRow migrated from
// cmd/gateway/overlay_client_routing.go's findExitByCountry. SQL
// preserved verbatim including:
//   - UPPER(...) for case-insensitive country match
//   - health_status IN ('healthy', 'unknown') (broader than the
//     latency selector's 'healthy' only)
//   - COALESCE(dns_only, false) exclusion
//   - latency_ms > 0 OR IS NULL (accepts unmeasured peers)
//   - ORDER BY latency_ms ASC NULLS LAST (deterministic preference
//     for measured peers when both are available)
//
// The exit country is the effective one: the geolocated country of the exit
// (geo_country_code, what streaming services see) before the provider's label.
func (r *WireGuardSQL) ExitByCountryForInterfaceRow(ctx context.Context, providerInterfaceID int, upperCountryCode string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			p.provider_city,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND UPPER(COALESCE(NULLIF(TRIM(p.geo_country_code), ''), p.provider_country_code, p.country_code)) = $2
		  AND p.is_connected = true
		  AND p.health_status IN ('healthy', 'unknown')
		  AND COALESCE(p.dns_only, false) = false
		  AND (p.latency_ms > 0 OR p.latency_ms IS NULL)
		ORDER BY p.latency_ms ASC NULLS LAST
		LIMIT 1
	`, providerInterfaceID, upperCountryCode)
}

// AvailableExitsForInterfaceRows migrated from the geo-routing debug
// branch in findExitByCountry. SQL preserved verbatim including the
// LIMIT 10 cap (the debug log only needs the first handful for
// diagnostics).
func (r *WireGuardSQL) AvailableExitsForInterfaceRows(ctx context.Context, providerInterfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.peer_name, UPPER(COALESCE(NULLIF(TRIM(p.geo_country_code), ''), p.provider_country_code, p.country_code)) as country,
		       p.is_connected, p.health_status, p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		LIMIT 10
	`, providerInterfaceID)
}

// LowestLatencyHealthyExitForInterfaceRow migrated from
// cmd/gateway/overlay_client_routing.go's findLowestLatencyExitFromDB.
// SQL preserved verbatim. Distinct from LowestLatencyExitForInterfaceRow:
// this filter requires latency_ms > 0 (excludes unmeasured) while the
// other accepts IS NOT NULL (includes 0); the ORDER BY also uses
// NULLS LAST here vs plain ASC there. Keeping them as separate
// methods preserves both query strings byte-for-byte.
func (r *WireGuardSQL) LowestLatencyHealthyExitForInterfaceRow(ctx context.Context, providerInterfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms > 0
		ORDER BY p.latency_ms ASC NULLS LAST
		LIMIT 1
	`, providerInterfaceID)
}

// PeerBypassNetworksByTypeRows migrated from
// cmd/gateway/overlay_client_routing.go's GetPeerBypassNetworks
// (WG branch). SQL preserved verbatim including ORDER BY priority DESC,
// network ASC (opposite priority ordering from the IPSec sibling --
// the WG path treats higher-priority rules as preferred while the
// IPSec path uses ASC priority).
func (r *WireGuardSQL) PeerBypassNetworksByTypeRows(ctx context.Context, peerID int, networkType string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT network, enabled, COALESCE(network_type, 'bypass')
		FROM peer_bypass_networks
		WHERE peer_id = $1 AND COALESCE(network_type, 'bypass') = $2
		ORDER BY priority DESC, network ASC
	`, peerID, networkType)
}

// GetPeerServerNetworksAndRole migrated from
// cmd/gateway/overlay_client_routing.go's GetPeerBypassNetworks
// legacy fallback. SQL preserved verbatim including the JOIN to
// wireguard_interfaces to surface the role discriminator.
func (r *WireGuardSQL) GetPeerServerNetworksAndRole(ctx context.Context, peerID int) (sql.NullString, sql.NullString, error) {
	var serverNetworks, role sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT wp.server_networks, wi.interface_role
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.id = $1
	`, peerID).Scan(&serverNetworks, &role)
	return serverNetworks, role, err
}

// bypassNetworkTypeBypass is the peer_bypass_networks.network_type discriminator
// for a server-side bypass network (traffic routed DIRECTLY, not through the
// overlay exit). Its counterpart 'excluded' shares the same table and is what
// makes naming the column mandatory on every insert: the two row kinds are
// distinguished by nothing else, and they are part of the same unique key.
const bypassNetworkTypeBypass = "bypass"

// InsertPeerBypassNetwork migrated from
// cmd/gateway/overlay_client_routing.go's AddPeerBypassNetwork (WG
// branch). SQL preserved verbatim including the partial-unique
// conflict target with WHERE peer_id IS NOT NULL.
//
// This is the ONE correct peer-side bypass insert -- the arbiter matches the
// partial unique index (peer_id, network, network_type) WHERE peer_id IS NOT
// NULL, and an ON CONFLICT on a PARTIAL index must repeat that predicate.
// InsertPeerBypassNetworkBasic delegates here rather than restating the SQL.
func (r *WireGuardSQL) InsertPeerBypassNetwork(ctx context.Context, peerID int, network, networkType string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority, network_type)
		VALUES ($1, $2, true, 100, $3)
		ON CONFLICT (peer_id, network, network_type) WHERE peer_id IS NOT NULL DO NOTHING
	`, peerID, network, networkType)
	return err
}

// DeletePeerBypassNetwork migrated from
// cmd/gateway/overlay_client_routing.go's DeletePeerBypassNetwork
// (WG branch). SQL preserved verbatim including COALESCE on
// network_type.
func (r *WireGuardSQL) DeletePeerBypassNetwork(ctx context.Context, peerID int, network, networkType string) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`DELETE FROM peer_bypass_networks WHERE peer_id = $1 AND network = $2 AND COALESCE(network_type, 'bypass') = $3`,
		peerID, network, networkType,
	)
}

// GetPeerServerNetworks migrated from
// cmd/gateway/overlay_client_routing.go's DeletePeerBypassNetwork
// legacy fallback (SELECT). SQL preserved verbatim.
func (r *WireGuardSQL) GetPeerServerNetworks(ctx context.Context, peerID int) (sql.NullString, error) {
	var serverNetworks sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT server_networks FROM wireguard_peers WHERE id = $1
	`, peerID).Scan(&serverNetworks)
	return serverNetworks, err
}

// SetPeerServerNetworks migrated from
// cmd/gateway/overlay_client_routing.go's DeletePeerBypassNetwork
// legacy fallback (UPDATE). SQL preserved verbatim including the
// NOW() stamp.
func (r *WireGuardSQL) SetPeerServerNetworks(ctx context.Context, peerID int, serverNetworks *string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers SET server_networks = $1, updated_at = NOW() WHERE id = $2
	`, serverNetworks, peerID)
	return err
}

// UpsertPeerRoutingRuleWGExit migrated from
// cmd/gateway/overlay_client_routing_api.go's HandleSelectExit
// (WG + WG-exit branch -- same-protocol classic). SQL preserved
// verbatim including the (server_interface_id, peer_id) partial
// conflict target.
func (r *WireGuardSQL) UpsertPeerRoutingRuleWGExit(ctx context.Context, serverInterfaceID, peerID, exitPeerID int, policy string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, client_protocol, exit_protocol, enabled)
		VALUES ($1, $2, $3, $4, 'wireguard', 'wireguard', true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET routing_provider_peer_id = $3, openvpn_exit_id = NULL, routing_policy = $4, exit_protocol = 'wireguard', updated_at = NOW()
	`, serverInterfaceID, peerID, exitPeerID, policy)
	return err
}

// UpsertPeerRoutingRuleOVExit migrated from
// cmd/gateway/overlay_client_routing_api.go's HandleSelectExit
// (WG + OpenVPN-exit branch -- cross-protocol). SQL preserved
// verbatim.
func (r *WireGuardSQL) UpsertPeerRoutingRuleOVExit(ctx context.Context, serverInterfaceID, peerID, exitOpenVPNID int, policy string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, openvpn_exit_id, routing_policy, client_protocol, exit_protocol, enabled)
		VALUES ($1, $2, $3, $4, 'wireguard', 'openvpn', true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET openvpn_exit_id = $3, routing_provider_peer_id = NULL, routing_policy = $4, exit_protocol = 'openvpn', updated_at = NOW()
	`, serverInterfaceID, peerID, exitOpenVPNID, policy)
	return err
}

// GetInterfaceAgentAndName migrated from
// cmd/gateway/overlay_client_routing_api.go's triggerBypassNetworkUpdate.
// SQL preserved verbatim.
func (r *WireGuardSQL) GetInterfaceAgentAndName(ctx context.Context, ifaceID int) (string, string, error) {
	var agentID, name string
	err := r.db.QueryRowContext(ctx, `
		SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1
	`, ifaceID).Scan(&agentID, &name)
	return agentID, name, err
}

// GetPeerBypassUpdateDetailsRow migrated from
// cmd/gateway/overlay_client_routing_api.go's
// triggerPeerBypassNetworkUpdate (WG branch). SQL preserved verbatim.
func (r *WireGuardSQL) GetPeerBypassUpdateDetailsRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT i.agent_id, i.interface_name, p.allowed_ips
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID)
}

// GetExitPeerDetailsRow migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go's
// setupIPSecRoutingViaWireGuardExit. SQL preserved verbatim including
// the ::text cast on overlay_veth_subnet (the column is a cidr type;
// the cast renders it as the formatted string the agent expects).
func (r *WireGuardSQL) GetExitPeerDetailsRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT peer_name, network_namespace, overlay_veth_subnet::text
		FROM wireguard_peers
		WHERE id = $1
	`, peerID)
}

// GetManualExitFromRoutingRuleRow migrated from
// cmd/gateway/unified_routing_engine.go's selectManualExit. SQL
// preserved verbatim including the COALESCE pointer-pick and the
// CASE that returns 'wireguard'/'openvpn'/'unknown' as the exit_type
// discriminator.
func (r *WireGuardSQL) GetManualExitFromRoutingRuleRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(routing_provider_peer_id, openvpn_exit_id) as exit_id,
			CASE
				WHEN routing_provider_peer_id IS NOT NULL THEN 'wireguard'
				WHEN openvpn_exit_id IS NOT NULL THEN 'openvpn'
				ELSE 'unknown'
			END as exit_type
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, peerID)
}

// GetPeerRoundRobinConfigRow migrated from
// cmd/gateway/unified_routing_engine.go's selectRoundRobinExit. SQL
// preserved verbatim. 2-col sibling of GetRoundRobinConfigByPeerRow:
// distinct because the engine owns rotation state in-memory and only
// needs the configured region/interval, not the per-row counters.
func (r *WireGuardSQL) GetPeerRoundRobinConfigRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT round_robin_region, round_robin_interval_seconds
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, peerID)
}

// GetWGExitFullDetailsRow migrated from
// cmd/gateway/unified_routing_engine.go's getWireGuardExitDetails. SQL
// preserved verbatim including the COALESCE on mtu (default 1420),
// the country COALESCE (provider override falls back to base
// country_code), and the JOIN to wireguard_interfaces.
func (r *WireGuardSQL) GetWGExitFullDetailsRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms,
			p.is_connected,
			p.health_status,
			p.interface_id,
			COALESCE(i.mtu, 1420)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID)
}

// HealthyOverlayProviderPeerRows migrated from
// cmd/gateway/unified_routing_engine.go's getHealthyWireGuardExits.
// SQL preserved verbatim including all five strict filters
// (is_connected = true, health_status = 'healthy',
// latency_ms IS NOT NULL, latency_ms > 0, dns_only false-default).
// Used by all auto-selection code paths to ensure no disconnected /
// unhealthy / dns_only peer is silently selected.
func (r *WireGuardSQL) HealthyOverlayProviderPeerRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms,
			p.health_status,
			p.interface_id,
			COALESCE(i.mtu, 1420)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms IS NOT NULL
		  AND p.latency_ms > 0
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.latency_ms ASC
	`, agentID)
}

// GetPeerLastSeenAndCountryAsText migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// getClientCountryForCrossProtocol (WG branch). SQL preserved
// verbatim including the ::text cast on last_seen_ip.
func (r *WireGuardSQL) GetPeerLastSeenAndCountryAsText(ctx context.Context, peerID int) (sql.NullString, sql.NullString, error) {
	var lastSeenIP, country sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT last_seen_ip::text, client_country_code
		FROM wireguard_peers
		WHERE id = $1
	`, peerID).Scan(&lastSeenIP, &country)
	return lastSeenIP, country, err
}

// SetPeerClientCountryCode migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// selectGeoExitForClient (WG branch UPDATE). SQL preserved verbatim.
// Writes wireguard_peers.client_country_code (distinct from the
// country_code column written by SetPeerCountryCode -- see interface
// doc for the column-purpose distinction).
func (r *WireGuardSQL) SetPeerClientCountryCode(ctx context.Context, peerID int, country string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers SET client_country_code = $2 WHERE id = $1
	`, peerID, country)
	return err
}

// GetInterfaceDNS migrated from
// cmd/gateway/round_robin_rotation_worker.go's loadInterfacePushDNS.
// SQL preserved verbatim.
func (r *WireGuardSQL) GetInterfaceDNS(ctx context.Context, ifaceID int) (sql.NullString, error) {
	var dns sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT dns FROM wireguard_interfaces WHERE id = $1`,
		ifaceID,
	).Scan(&dns)
	return dns, err
}

// GetPeerNamespaceName migrated from
// cmd/gateway/round_robin_rotation_worker.go's two namespace lookups
// (rotateRoundRobinPeer + optimizeLowestLatencyPeer). SQL preserved
// verbatim including the postgres string-concat
// ('ns-' || peer_name) that builds the namespace name at the SQL
// layer.
func (r *WireGuardSQL) GetPeerNamespaceName(ctx context.Context, peerID int) (string, error) {
	var ns string
	err := r.db.QueryRowContext(ctx,
		`SELECT 'ns-' || peer_name FROM wireguard_peers WHERE id = $1`,
		peerID,
	).Scan(&ns)
	return ns, err
}

// PeersNeedingRoundRobinRotationRows migrated from
// cmd/gateway/round_robin_rotation_worker.go's
// processRoundRobinRotations. SQL preserved verbatim including:
//   - The triple-JOIN through peer_routing_rules + wireguard_peers +
//     two aliased wireguard_interfaces (i_client and i_server)
//   - LEFT JOIN to the exit peer (p_exit) for the current_exit_name
//     COALESCE
//   - INTERVAL '1 second' * round_robin_interval_seconds for the
//     per-rule rotation cadence
//   - ORDER BY round_robin_last_rotation ASC NULLS FIRST so the
//     never-rotated peers run before stale ones
func (r *WireGuardSQL) PeersNeedingRoundRobinRotationRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			prr.id as rule_id,
			prr.peer_id,
			p.peer_name,
			i_client.agent_id,
			p.interface_id as client_interface_id,
			i_client.interface_name as client_interface_name,
			p.allowed_ips as client_allowed_ip,
			prr.server_interface_id,
			i_server.overlay_provider_interface_id,
			prr.round_robin_region,
			prr.round_robin_interval_seconds,
			prr.round_robin_current_index,
			COALESCE(prr.routing_provider_peer_id, 0) as current_exit_peer_id,
			COALESCE(p_exit.peer_name, 'none') as current_exit_name,
			COALESCE(p.server_networks, '') as server_networks
		FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.peer_id = p.id
		JOIN wireguard_interfaces i_client ON p.interface_id = i_client.id
		JOIN wireguard_interfaces i_server ON prr.server_interface_id = i_server.id
		LEFT JOIN wireguard_peers p_exit ON prr.routing_provider_peer_id = p_exit.id
		WHERE prr.routing_policy = 'round_robin'
		  AND prr.enabled = true
		  AND p.is_connected = true
		  AND (
		      prr.round_robin_last_rotation IS NULL
		      OR NOW() - prr.round_robin_last_rotation >=
		         INTERVAL '1 second' * prr.round_robin_interval_seconds
		  )
		ORDER BY prr.round_robin_last_rotation ASC NULLS FIRST
		LIMIT 10
	`)
}

// PeersNeedingLatencyOptimizationRows migrated from
// cmd/gateway/round_robin_rotation_worker.go's
// processLowestLatencyOptimizations. SQL preserved verbatim. Same
// JOIN shape as PeersNeedingRoundRobinRotationRows but projects 12
// columns (no region/interval/index/server_networks) and includes
// current_exit_latency. ORDER BY prr.updated_at ASC (FIFO on last-
// optimized).
func (r *WireGuardSQL) PeersNeedingLatencyOptimizationRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			prr.id as rule_id,
			prr.peer_id,
			p.peer_name,
			i_client.agent_id,
			p.interface_id as client_interface_id,
			i_client.interface_name as client_interface_name,
			p.allowed_ips as client_allowed_ip,
			prr.server_interface_id,
			i_server.overlay_provider_interface_id,
			COALESCE(prr.routing_provider_peer_id, 0) as current_exit_peer_id,
			COALESCE(p_exit.peer_name, 'none') as current_exit_name,
			COALESCE(p_exit.latency_ms, 999999) as current_exit_latency
		FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.peer_id = p.id
		JOIN wireguard_interfaces i_client ON p.interface_id = i_client.id
		JOIN wireguard_interfaces i_server ON prr.server_interface_id = i_server.id
		LEFT JOIN wireguard_peers p_exit ON prr.routing_provider_peer_id = p_exit.id
		WHERE prr.routing_policy = 'lowest_latency'
		  AND prr.enabled = true
		  AND p.is_connected = true
		ORDER BY prr.updated_at ASC
		LIMIT 20
	`)
}

// BestHealthyExitForInterfaceNoDNSRow migrated from
// cmd/gateway/round_robin_rotation_worker.go's
// optimizeLowestLatencyPeer. SQL preserved verbatim including the
// COALESCE(p.dns_only, false) = false filter that excludes dns_only
// peers (which are reserved for DNS-only routing, not exit-routing).
func (r *WireGuardSQL) BestHealthyExitForInterfaceNoDNSRow(ctx context.Context, providerInterfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms > 0
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.latency_ms ASC NULLS LAST
		LIMIT 1
	`, providerInterfaceID)
}

// UpdateRoundRobinRotationState migrated from
// cmd/gateway/round_robin_rotation_worker.go's rotateRoundRobinPeer
// step 6 atomic UPDATE. SQL preserved verbatim including the dual
// NOW() stamps and the 3-column SET that writes the next index,
// rotation timestamp, and new exit pointer atomically.
func (r *WireGuardSQL) UpdateRoundRobinRotationState(ctx context.Context, nextIndex, exitPeerID, ruleID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET round_robin_current_index = $1,
		    round_robin_last_rotation = NOW(),
		    routing_provider_peer_id = $2,
		    updated_at = NOW()
		WHERE id = $3
	`, nextIndex, exitPeerID, ruleID)
	return err
}

// SetRoutingRuleExitPeer migrated from
// cmd/gateway/round_robin_rotation_worker.go's
// optimizeLowestLatencyPeer step 7 UPDATE. SQL preserved verbatim.
func (r *WireGuardSQL) SetRoutingRuleExitPeer(ctx context.Context, exitPeerID, ruleID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1,
		    updated_at = NOW()
		WHERE id = $2
	`, exitPeerID, ruleID)
	return err
}

// InsertRotationEvent migrated from three near-identical INSERT calls
// in cmd/gateway/round_robin_rotation_worker.go:
//   - logRotationEvent           (round-robin / timer_rotation)
//   - logLatencyOptimizationEvent (lowest_latency / latency_optimization)
//   - logGeoOptimizationEvent    (geo_nearest / geo_optimization)
//
// SQL preserved verbatim including the 9-column INSERT and the
// hard-coded event_type = 'rotation' and success = true. The three
// original sites differ only in the routingPolicy + triggerType
// constants and the metadata JSON payload -- collapsed here through
// parameter substitution, NOT a CASE/UNION (the bytes-on-the-wire
// are identical when the same constants are bound). Documented as a
// "parameter-substitution-only" delta from pure-move (analogous to
// the 2.3t LDAP sync-flag boolean substitution).
func (r *WireGuardSQL) InsertRotationEvent(ctx context.Context, agentID string, peerID, exitPeerID int, routingPolicy, triggerType, metadata string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id,
			peer_id,
			exit_peer_id,
			routing_policy,
			trigger_type,
			event_type,
			metadata,
			success,
			created_at
		) VALUES ($1, $2, $3, $4, $5, 'rotation', $6::jsonb, true, NOW())
	`, agentID, peerID, exitPeerID, routingPolicy, triggerType, metadata)
	return err
}

// GetPeerEndpointDetailsForHistoryRow migrated from
// cmd/gateway/round_robin_rotation_worker.go's logRotationEvent
// overlay_endpoint_history augmentation. SQL preserved verbatim
// including the COALESCE chain on country (provider override > base
// country > empty pad) and the COALESCE on endpoint that handles
// never-set endpoints as empty string.
func (r *WireGuardSQL) GetPeerEndpointDetailsForHistoryRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT peer_name, COALESCE(endpoint, ''), COALESCE(provider_country_code, country_code, ''), latency_ms
		FROM wireguard_peers WHERE id = $1
	`, peerID)
}

// AllHealthyExitsInRegionRows migrated from
// cmd/gateway/round_robin_rotation_worker.go's getHealthyExitsInRegion.
// SQL preserved verbatim including ORDER BY p.id ASC (NOT latency)
// for deterministic round-robin rotation ordering.
func (r *WireGuardSQL) AllHealthyExitsInRegionRows(ctx context.Context, providerInterfaceID int, regionCode string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
		WHERE i.id = $1
		  AND r.region_code = $2
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.id ASC
	`, providerInterfaceID, regionCode)
}

// BestHealthyExitInCountryNoDNSRow migrated from
// cmd/gateway/round_robin_rotation_worker.go's optimizeGeoPeer first-
// try same-country lookup. SQL preserved verbatim including the
// UPPER(COALESCE(country, ”)) case-insensitive match.
func (r *WireGuardSQL) BestHealthyExitInCountryNoDNSRow(ctx context.Context, providerInterfaceID int, countryCode string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND UPPER(COALESCE(p.provider_country_code, p.country_code, '')) = $2
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms > 0
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.latency_ms ASC NULLS LAST
		LIMIT 1
	`, providerInterfaceID, countryCode)
}

// BestHealthyExitInRegionNoDNSRow migrated from
// cmd/gateway/round_robin_rotation_worker.go's optimizeGeoPeer
// region-fallback lookup. SQL preserved verbatim.
func (r *WireGuardSQL) BestHealthyExitInRegionNoDNSRow(ctx context.Context, providerInterfaceID int, regionCode string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
		WHERE i.id = $1
		  AND r.region_code = $2
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms > 0
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.latency_ms ASC NULLS LAST
		LIMIT 1
	`, providerInterfaceID, regionCode)
}

// TouchRoutingRuleLastRotation migrated from
// cmd/gateway/round_robin_rotation_worker.go's optimizeGeoPeer
// no-rotation-needed branches (two byte-identical sites). SQL
// preserved verbatim.
func (r *WireGuardSQL) TouchRoutingRuleLastRotation(ctx context.Context, ruleID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET round_robin_last_rotation = NOW()
		WHERE id = $1
	`, ruleID)
	return err
}

// SetRoutingRuleExitAndRotation migrated from
// cmd/gateway/round_robin_rotation_worker.go's optimizeGeoPeer step 7
// success-path UPDATE. SQL preserved verbatim. Distinct from
// UpdateRoundRobinRotationState because the geo policy doesn't
// advance round_robin_current_index.
func (r *WireGuardSQL) SetRoutingRuleExitAndRotation(ctx context.Context, exitPeerID, ruleID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1,
		    round_robin_last_rotation = NOW(),
		    updated_at = NOW()
		WHERE id = $2
	`, exitPeerID, ruleID)
	return err
}

// InsertOverlayEndpointHistoryClientReroute migrated from
// logRotationEvent's overlay_endpoint_history INSERT. SQL preserved
// verbatim including the hard-coded
// event_type = 'client_reroute', routing_policy = 'round_robin', and
// trigger_reason = 'round_robin_rotation' literals.
func (r *WireGuardSQL) InsertOverlayEndpointHistoryClientReroute(ctx context.Context, peerID int, peerName string, exitPeerID int, exitPeerName, exitEndpoint, exitCountry, routingPolicy string, latencyMs interface{}, agentID string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO overlay_endpoint_history
		(event_type, peer_id, peer_name, exit_peer_id, exit_peer_name, exit_endpoint, exit_country, routing_policy, latency_ms, trigger_reason, agent_id)
		VALUES ('client_reroute', $1, $2, $3, $4, $5, $6, $7, $8, 'round_robin_rotation', $9)
	`, peerID, peerName, exitPeerID, exitPeerName, exitEndpoint, exitCountry, routingPolicy, latencyMs, agentID)
	return err
}

// PeersNeedingGeoOptimizationRows migrated from
// cmd/gateway/round_robin_rotation_worker.go's
// processGeoOptimizations. SQL preserved verbatim. 16-col projection
// adds client_country_code so the geo selector can compare. Interval
// gate uses COALESCE(round_robin_interval_seconds, 300) since the geo
// policy didn't have a per-rule interval historically.
func (r *WireGuardSQL) PeersNeedingGeoOptimizationRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			prr.id as rule_id,
			prr.peer_id,
			p.peer_name,
			i_client.agent_id,
			p.interface_id as client_interface_id,
			i_client.interface_name as client_interface_name,
			p.allowed_ips as client_allowed_ip,
			prr.server_interface_id,
			i_server.overlay_provider_interface_id,
			prr.round_robin_region,
			prr.round_robin_interval_seconds,
			COALESCE(prr.routing_provider_peer_id, 0) as current_exit_peer_id,
			COALESCE(p_exit.peer_name, 'none') as current_exit_name,
			COALESCE(p_exit.latency_ms, 999999) as current_exit_latency,
			COALESCE(p.server_networks, '') as server_networks,
			COALESCE(p.client_country_code, '') as client_country_code
		FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.peer_id = p.id
		JOIN wireguard_interfaces i_client ON p.interface_id = i_client.id
		JOIN wireguard_interfaces i_server ON prr.server_interface_id = i_server.id
		LEFT JOIN wireguard_peers p_exit ON prr.routing_provider_peer_id = p_exit.id
		WHERE prr.routing_policy = 'geo_nearest'
		  AND prr.enabled = true
		  AND p.is_connected = true
		  AND (
		      prr.round_robin_last_rotation IS NULL
		      OR NOW() - prr.round_robin_last_rotation >=
		         INTERVAL '1 second' * COALESCE(prr.round_robin_interval_seconds, 300)
		  )
		ORDER BY prr.round_robin_last_rotation ASC NULLS FIRST
		LIMIT 10
	`)
}

// GetPeerRoutingAssignmentRow migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// GetRoutingAssignment (WG branch). SQL preserved verbatim including
// the CASE expressions that pick exit_protocol / exit_id / exit_name /
// namespace depending on which pointer column is non-NULL, and the
// LEFT JOINs to wireguard_peers (as wp, the WG exit) and
// openvpn_overlay_exits (as oe, the OV exit). Pattern-D row-handoff.
func (r *WireGuardSQL) GetPeerRoutingAssignmentRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.peer_name,
			i.agent_id,
			r.routing_policy,
			CASE
				WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
				WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'
				ELSE NULL
			END as exit_protocol,
			COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id) as exit_id,
			CASE
				WHEN r.routing_provider_peer_id IS NOT NULL THEN wp.peer_name
				WHEN r.openvpn_exit_id IS NOT NULL THEN oe.exit_name
				ELSE NULL
			END as exit_name,
			CASE
				WHEN r.routing_provider_peer_id IS NOT NULL THEN wp.network_namespace
				WHEN r.openvpn_exit_id IS NOT NULL THEN oe.network_namespace
				ELSE NULL
			END as namespace
		FROM peer_routing_rules r
		JOIN wireguard_peers p ON r.peer_id = p.id
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN wireguard_peers wp ON r.routing_provider_peer_id = wp.id
		LEFT JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
		WHERE r.peer_id = $1 AND r.enabled = true
		LIMIT 1
	`, peerID)
}

// UpsertPeerCrossProtocolRoutingRule migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// UpdateRoutingRule (WG branch). Sister of the OV variant
// UpsertClientCrossProtocolRoutingRule.
//
// The previous revision omitted server_interface_id, which is NOT NULL with no
// default, so every cross-protocol exit assignment for a WireGuard peer died
// with "null value in column \"server_interface_id\" ... violates not-null
// constraint". The column is now resolved inside the statement.
//
// WHICH interface it must be: for a WireGuard peer, server_interface_id is the
// peer's OWN parent interface -- the overlay_clients interface (wgShield*) the
// peer sits on -- NOT the agent's overlay_providers interface. Three
// independent facts fix that value, and none of them tolerate the other choice:
//
//  1. It is what the working writer uses. The live path that creates these rows,
//     HandleSelectExit's WireGuard branch (cmd/gateway/overlay_client_routing_api.go),
//     resolves it with GetPeerInterfaceID -- wireguard_peers.interface_id -- and
//     hands it to UpsertPeerRoutingRuleWGExit / UpsertPeerRoutingRuleOVExit. The
//     ON CONFLICT arbiter below is (server_interface_id, peer_id): a DIFFERENT
//     value here would not conflict with the row that writer already created, so
//     the upsert would INSERT A SECOND enabled rule for the same peer instead of
//     updating the first -- two competing routing rules, one peer.
//
//  2. It is what the rules consumer expects. The live rotation worker's queries
//     (PeersNeedingRoundRobinRotationRows / PeersNeedingLatencyOptimizationRows,
//     above) join i_server ON prr.server_interface_id and then read
//     i_server.overlay_provider_interface_id -- the column by which a CLIENT
//     interface names its provider. Provider interfaces have it NULL, so pointing
//     server_interface_id at a provider yields a NULL provider and no rotation.
//
//  3. It is what the live data holds: 114 of the 120 peer rules point at the
//     peer's own overlay_clients interface. The 6 that point at wgVPNProviders*
//     are the anomaly described in (2), not the convention.
//
// This is deliberately NOT resolveCloneProviderInterface (openvpn_sqlimpl.go).
// That resolver answers a different question: an openvpn_clients / ipsec row
// cannot be the FK target of server_interface_id (which references
// wireguard_interfaces), so those protocols borrow the agent's provider
// interface. A WireGuard peer HAS a wireguard_interfaces parent and uses it.
//
// Resolving it in the statement (INSERT ... SELECT from wireguard_peers) rather
// than passing it in means the writer and the arbiter can never disagree, and
// the FK can never dangle: the value comes from the peer's own NOT NULL,
// FK-checked interface_id. If the peer does not exist the SELECT yields no row
// and nothing is inserted -- which a bare Exec would swallow as success, so the
// RowsAffected check below turns it into an explicit error.
func (r *WireGuardSQL) UpsertPeerCrossProtocolRoutingRule(ctx context.Context, peerID int, wgExitID, ovpnExitID *int, policy, protocolPref string) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (
			server_interface_id, peer_id, routing_provider_peer_id, openvpn_exit_id,
			routing_policy, protocol_preference, client_protocol, enabled, created_at, updated_at
		)
		SELECT p.interface_id, p.id, $2, $3, $4, $5, 'wireguard', true, NOW(), NOW()
		  FROM wireguard_peers p
		 WHERE p.id = $1
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = TRUE
		DO UPDATE SET
			routing_provider_peer_id = EXCLUDED.routing_provider_peer_id,
			openvpn_exit_id = EXCLUDED.openvpn_exit_id,
			routing_policy = EXCLUDED.routing_policy,
			protocol_preference = EXCLUDED.protocol_preference,
			updated_at = NOW()
	`, peerID, wgExitID, ovpnExitID, policy, protocolPref)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf(
			"cannot write a peer_routing_rules row: wireguard peer %d does not exist, so it has no parent interface to use as server_interface_id",
			peerID)
	}
	return nil
}

// HealthyOverlayProviderPeersInRegionRows migrated from
// cmd/gateway/unified_routing_engine.go's getWireGuardExitsInRegion.
// SQL preserved verbatim including the array-membership JOIN to
// overlay_exit_regions and the dns_only false-default filter.
func (r *WireGuardSQL) HealthyOverlayProviderPeersInRegionRows(ctx context.Context, agentID, regionCode string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms,
			p.health_status,
			p.interface_id,
			COALESCE(i.mtu, 1420)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND r.region_code = $2
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.latency_ms ASC NULLS LAST
	`, agentID, regionCode)
}

// HealthyOverlayProviderPeerByCountryRow migrated from
// cmd/gateway/unified_routing_engine.go's findWireGuardExitByCountry.
// SQL preserved verbatim. The match condition uses
// COALESCE(provider_country_code, country_code) to fall back from a
// provider-override country to the peer's base country -- the SAME
// COALESCE used by every other WG-exit projection so country
// reads are consistent across selection paths.
// The exit country is the effective one (geo_country_code before the
// provider's label), see ExitByCountryForInterfaceRow.
func (r *WireGuardSQL) HealthyOverlayProviderPeerByCountryRow(ctx context.Context, agentID, countryCode string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			UPPER(COALESCE(NULLIF(TRIM(p.geo_country_code), ''), p.provider_country_code, p.country_code)),
			p.provider_city,
			p.latency_ms,
			p.health_status,
			p.interface_id,
			COALESCE(i.mtu, 1420)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND UPPER(COALESCE(NULLIF(TRIM(p.geo_country_code), ''), p.provider_country_code, p.country_code)) = UPPER($2)
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  -- A dns_only exit forwards DNS and nothing else. Its sibling
		  -- HealthyOverlayProviderPeerRows (latency / round-robin) has always
		  -- excluded them; this geo variant did not, and geo orders by LOWEST
		  -- LATENCY -- so a local site-to-site DNS exit (Homesite) beat every
		  -- real exit in its own country and won every time. The client then got a
		  -- resolver as its default route: DNS answered, nothing else loaded.
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.latency_ms ASC NULLS LAST
		LIMIT 1
	`, agentID, countryCode)
}

// AllOverlayProviderPeersForUIRows migrated from
// cmd/gateway/unified_routing_engine.go's getAllWireGuardExitsForUI.
// SQL preserved verbatim including the additional COALESCE columns
// for is_connected and dns_only that the UI uses to render
// status badges. No health/connected/dns_only filter -- the UI
// dropdown shows every peer.
//
// CRITICAL contract: this method must NOT be called by any
// auto-selection path (round-robin worker, lowest-latency selector,
// geo policy). Those paths must call HealthyOverlayProviderPeerRows
// instead so a disconnected or dns-only peer is never auto-bound as
// an exit. The two methods exist as a pair specifically to make this
// architectural boundary visible at the repository layer.
func (r *WireGuardSQL) AllOverlayProviderPeersForUIRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms,
			p.health_status,
			p.interface_id,
			COALESCE(i.mtu, 1420),
			COALESCE(p.is_connected, false),
			COALESCE(p.dns_only, false)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		ORDER BY p.peer_name ASC
	`, agentID)
}

// TwinPeerRoutingDetailsRow migrated from
// cmd/gateway/overlay_client_routing_api.go's triggerRoutingUpdate.
// SQL preserved verbatim including:
//   - The triple JOIN pattern where wireguard_peers is joined twice
//     under aliases cp (client peer) and ep (exit peer)
//   - COALESCE(ep.network_namespace, CONCAT('ns-', ep.peer_name)) for
//     the resolved namespace fallback
//   - i.interface_name, cp.wg_interface_ip, cp.allowed_ips, i.dns
//     output columns in scan order
//
// Pattern-D row-handoff: caller scans (string, string, NullString,
// NullString, NullString) into local vars; the cross-protocol
// fallback path (where ep is NOT a wireguard peer) surfaces as
// sql.ErrNoRows and is logged by the handler.
func (r *WireGuardSQL) TwinPeerRoutingDetailsRow(ctx context.Context, exitPeerID, clientPeerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			i.interface_name,
			COALESCE(ep.network_namespace, CONCAT('ns-', ep.peer_name)),
			cp.wg_interface_ip,
			cp.allowed_ips,
			i.dns
		FROM wireguard_interfaces i
		JOIN wireguard_peers cp ON cp.interface_id = i.id
		JOIN wireguard_peers ep ON ep.id = $1
		WHERE cp.id = $2
	`, exitPeerID, clientPeerID)
}

// UpsertRoundRobinRoutingRule migrated from
// cmd/gateway/overlay_client_routing.go's SetRoundRobinConfig. SQL
// preserved verbatim including:
//   - The partial-unique conflict target
//     "(server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND
//     enabled = true"
//   - The reset of round_robin_current_index = 0 and
//     round_robin_last_rotation = NULL on conflict so the rotation
//     starts over with the new region/interval
//   - The routing_policy = 'round_robin' literal
func (r *WireGuardSQL) UpsertRoundRobinRoutingRule(ctx context.Context, serverInterfaceID, peerID int, region string, intervalSeconds int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (
			server_interface_id, peer_id, routing_policy,
			round_robin_region, round_robin_interval_seconds, enabled
		)
		VALUES ($1, $2, 'round_robin', $3, $4, true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET
			routing_policy = 'round_robin',
			round_robin_region = $3,
			round_robin_interval_seconds = $4,
			round_robin_current_index = 0,
			round_robin_last_rotation = NULL,
			updated_at = NOW()
	`, serverInterfaceID, peerID, region, intervalSeconds)
	return err
}

// ListTwinEntitiesByInterfaceRows migrated from
// cmd/gateway/twin_autosync.go's listTwinEntities (wireguard /
// amneziawg default branch). SQL preserved verbatim. Returns the
// three-column (id, peer_name, public_key) projection where
// public_key feeds matchTwinEntity's secondary match path used when
// peer_name doesn't line up.
func (r *WireGuardSQL) ListTwinEntitiesByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, COALESCE(peer_name, ''), COALESCE(public_key, '') FROM wireguard_peers
		 WHERE interface_id = $1 AND COALESCE(pending_deletion, false) = false
	`, interfaceID)
}

// GetInterfaceForEnrollmentRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's HandleConnectEnroll
// interface load. SQL preserved verbatim.
func (r *WireGuardSQL) GetInterfaceForEnrollmentRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT agent_id, interface_name, COALESCE(address, ''), COALESCE(listen_port, 51820), COALESCE(public_key, '')
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID)
}

// InsertPeerForEnrollmentRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's HandleConnectEnroll
// peer INSERT. SQL preserved verbatim including the literal NOW()
// timestamps for created_at + updated_at and RETURNING id.
func (r *WireGuardSQL) InsertPeerForEnrollmentRow(ctx context.Context, interfaceID int, publicKey, peerName, presharedKeyEncrypted, allowedIPs string, persistentKeepalive int, peerType, privateKeyEncrypted, encryptionMethod string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers (
			interface_id, public_key, peer_name, preshared_key_encrypted,
			allowed_ips, persistent_keepalive, peer_type,
			private_key_encrypted, encryption_method,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
		RETURNING id
	`, interfaceID, publicKey, peerName, presharedKeyEncrypted,
		allowedIPs, persistentKeepalive, peerType,
		privateKeyEncrypted, encryptionMethod)
}

// GetInterfaceAgentNameObfuscationRow -- HandleCreatePeer parent-interface
// lookup. SQL preserved verbatim.
func (r *WireGuardSQL) GetInterfaceAgentNameObfuscationRow(ctx context.Context, ifaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT agent_id, interface_name, COALESCE(obfuscation_enabled, false)
		FROM wireguard_interfaces
		WHERE id = $1
	`, ifaceID)
}

// InsertPeerWithObfuscationRow -- HandleCreatePeer peer insert. SQL preserved
// verbatim (10 columns incl. obfuscation_overrides $10::jsonb; encrypted key
// blobs opaque).
func (r *WireGuardSQL) InsertPeerWithObfuscationRow(ctx context.Context, interfaceID int, publicKey, peerName, presharedKeyEncrypted, allowedIPs string, persistentKeepalive int, peerType, privateKeyEncrypted, encryptionMethod string, obfuscationOverrides interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers (
			interface_id, public_key, peer_name, preshared_key_encrypted,
			allowed_ips, persistent_keepalive, peer_type,
			private_key_encrypted, encryption_method,
			obfuscation_overrides,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::jsonb, NOW(), NOW())
		RETURNING id
	`, interfaceID, publicKey, peerName, presharedKeyEncrypted,
		allowedIPs, persistentKeepalive, peerType,
		privateKeyEncrypted, encryptionMethod,
		obfuscationOverrides)
}

// InsertClonedPeerRow -- HandlePeerCloneMove clone insert. SQL preserved
// verbatim (20 columns, 18 values variadic; encrypted key blobs opaque).
func (r *WireGuardSQL) InsertClonedPeerRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers
			(interface_id, public_key, peer_name, private_key_encrypted, preshared_key_encrypted,
			 encryption_method, endpoint, allowed_ips, persistent_keepalive,
			 peer_type, user_id, country_code, wg_interface_ip, peer_networks, server_networks,
			 network_namespace, overlay_autostart, obfuscation_overrides, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id`, args...)
}

// ClearPeerOverlayVethSubnet -- OverlaySubnetAllocator.ReleaseSubnet. SQL
// preserved verbatim.
func (r *WireGuardSQL) ClearPeerOverlayVethSubnet(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET overlay_veth_subnet = NULL
		WHERE id = $1
	`, peerID)
	return err
}

// GetPeerOverlayVethSubnetRow -- OverlaySubnetAllocator.GetAllocatedSubnet.
// SQL preserved verbatim.
func (r *WireGuardSQL) GetPeerOverlayVethSubnetRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT overlay_veth_subnet::text
		FROM wireguard_peers
		WHERE id = $1
	`, peerID)
}

// UpdatePeerEnrollmentMetadata migrated from
// cmd/gateway/connect_enrollment_v2_api.go's HandleConnectEnroll
// post-IP-detection metadata UPDATE. Keeps the COALESCE-over-NULLIF pattern
// that protects existing values when the caller passes a blank string.
//
// connected_ip and last_seen_ip are inet, NOT text (verified against
// information_schema). The blank-string sentinel resolves the parameter to
// text, so the form this statement used to carry,
//
//	connected_ip = COALESCE(NULLIF($1, ''), connected_ip)
//
// was COALESCE(text, inet), which Postgres rejects outright:
//
//	ERROR: COALESCE types text and inet cannot be matched
//
// That is a parse-time failure, so the UPDATE errored on EVERY enrollment and
// no peer ever had its connected_ip / last_seen_ip / server_networks recorded.
// The sentinel has to stay a TEXT comparison (casting a blank string to inet
// would itself throw), so the NULLIF is done in text and only its RESULT is
// cast to inet,
//
//	connected_ip = COALESCE(NULLIF($1, '')::inet, connected_ip)
//
// A NULL result casts to NULL, so COALESCE still falls back to the column
// exactly as before. server_networks is text and needs no cast.
func (r *WireGuardSQL) UpdatePeerEnrollmentMetadata(ctx context.Context, clientIP, serverNetworks string, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET connected_ip = COALESCE(NULLIF($1, '')::inet, connected_ip),
		    last_seen_ip = COALESCE(NULLIF($1, '')::inet, last_seen_ip),
		    server_networks = COALESCE(NULLIF($2, ''), server_networks)
		WHERE id = $3
	`, clientIP, serverNetworks, peerID)
	return err
}

// GetInterfaceObfuscationEnabled migrated from
// cmd/gateway/connect_enrollment_v2_api.go's HandleConnectEnroll
// pre-peer-add hot-path lookup. SQL preserved verbatim. Distinct
// from GetInterfaceObfuscationConfigRow which returns the JSONB
// config alongside the bool -- the hot path discards the JSON.
func (r *WireGuardSQL) GetInterfaceObfuscationEnabled(ctx context.Context, interfaceID int) (bool, error) {
	var enabled bool
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(obfuscation_enabled, false) FROM wireguard_interfaces WHERE id = $1`,
		interfaceID).Scan(&enabled)
	return enabled, err
}

// GetPeerForConnectWGConfigRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's
// getConnectWireGuardConfig reconstruction load. SQL preserved
// verbatim.
func (r *WireGuardSQL) GetPeerForConnectWGConfigRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.private_key_encrypted, COALESCE(p.preshared_key_encrypted, ''),
		       p.allowed_ips, COALESCE(i.public_key, ''), i.listen_port,
		       COALESCE(p.server_networks, '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.id = $1
	`, peerID)
}

// GetInterfaceObfuscationConfigRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's
// resolveAWGObfuscationLines interface-config load. SQL preserved
// verbatim.
func (r *WireGuardSQL) GetInterfaceObfuscationConfigRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(obfuscation_enabled, false), obfuscation_config
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID)
}

// GetPeerObfuscationOverridesRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's
// resolveAWGObfuscationLines per-peer override load. SQL preserved
// verbatim.
func (r *WireGuardSQL) GetPeerObfuscationOverridesRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT obfuscation_overrides FROM wireguard_peers WHERE id = $1
	`, peerID)
}

// GetPeerAgentAndInterfaceRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's HandleConnectGetConfig
// peer->interface lookup. SQL preserved verbatim.
func (r *WireGuardSQL) GetPeerAgentAndInterfaceRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT i.agent_id, p.interface_id FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.id = $1
	`, peerID)
}

// UpsertManualRoutingRuleWG migrated from
// cmd/gateway/unified_routing_api.go's HandleSetUnifiedRoutingPolicy
// manual + WG branch. SQL preserved verbatim including the
// ON CONFLICT clause with partial unique index predicate and the
// DO UPDATE that forces openvpn_exit_id to NULL.
func (r *WireGuardSQL) UpsertManualRoutingRuleWG(ctx context.Context, serverInterfaceID, peerID, providerPeerID int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, routing_provider_peer_id, enabled)
		VALUES ($1, $2, 'manual', $3, true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET routing_policy = 'manual', routing_provider_peer_id = $3, openvpn_exit_id = NULL, updated_at = NOW()
	`, serverInterfaceID, peerID, providerPeerID)
	return err
}

// UpsertManualRoutingRuleOpenVPN migrated from
// cmd/gateway/unified_routing_api.go's HandleSetUnifiedRoutingPolicy
// manual + OpenVPN branch. SQL preserved verbatim. Distinct from
// the WG twin because the column-set difference IS the invariant:
// this writes openvpn_exit_id + forces routing_provider_peer_id to
// NULL on conflict, preserving the schema-level "exactly one exit
// pointer non-NULL" rule.
func (r *WireGuardSQL) UpsertManualRoutingRuleOpenVPN(ctx context.Context, serverInterfaceID, peerID, openvpnExitID int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, openvpn_exit_id, enabled)
		VALUES ($1, $2, 'manual', $3, true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET routing_policy = 'manual', openvpn_exit_id = $3, routing_provider_peer_id = NULL, updated_at = NOW()
	`, serverInterfaceID, peerID, openvpnExitID)
	return err
}

// UpsertPolicyOnlyRoutingRule migrated from
// cmd/gateway/unified_routing_api.go's HandleSetUnifiedRoutingPolicy
// geo_nearest / lowest_latency branches. Single SQL string for the
// two policies via parameter substitution -- no semantic divergence.
func (r *WireGuardSQL) UpsertPolicyOnlyRoutingRule(ctx context.Context, serverInterfaceID, peerID int, policy string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, enabled)
		VALUES ($1, $2, $3, true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET routing_policy = $3, updated_at = NOW()
	`, serverInterfaceID, peerID, policy)
	return err
}

// UpsertRoundRobinFullRoutingRule migrated from
// cmd/gateway/unified_routing_api.go's HandleSetUnifiedRoutingPolicy
// round_robin branch. SQL preserved verbatim including the
// round_robin_current_index = 0 reset on conflict so a rotated rule
// starts a fresh cycle.
func (r *WireGuardSQL) UpsertRoundRobinFullRoutingRule(ctx context.Context, serverInterfaceID, peerID int, region string, intervalSeconds int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, round_robin_region, round_robin_interval_seconds, enabled)
		VALUES ($1, $2, 'round_robin', $3, $4, true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET routing_policy = 'round_robin', round_robin_region = $3, round_robin_interval_seconds = $4, round_robin_current_index = 0, updated_at = NOW()
	`, serverInterfaceID, peerID, region, intervalSeconds)
	return err
}

// GetRoutingAssignmentFullRow migrated from
// cmd/gateway/unified_routing_api.go's
// HandleGetUnifiedRoutingAssignment. SQL preserved verbatim
// including the 4 COALESCE-sentinel wrappers and LIMIT 1.
func (r *WireGuardSQL) GetRoutingAssignmentFullRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			routing_policy,
			COALESCE(routing_provider_peer_id, 0),
			COALESCE(openvpn_exit_id, 0),
			COALESCE(round_robin_region, ''),
			COALESCE(round_robin_interval_seconds, 0)
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, peerID)
}

// GetRoutingRulePolicyAndExitsRow migrated from
// cmd/gateway/unified_routing_api.go's HandleApplyUnifiedRouting.
// SQL preserved verbatim. Distinct from
// GetRoutingAssignmentFullRow because this 3-col projection skips
// the round-robin metadata columns that the apply path doesn't
// need.
//
// NOTE: HandleApplyUnifiedRouting and its endpoint were REMOVED -- it reported
// "applied": true for an agent message nothing has ever handled -- so this
// method currently has no production caller. It is retained deliberately rather
// than deleted; the live cross-protocol apply path resolves manual-vs-dynamic
// policy through the unified routing engine instead.
func (r *WireGuardSQL) GetRoutingRulePolicyAndExitsRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			routing_policy,
			COALESCE(routing_provider_peer_id, 0),
			COALESCE(openvpn_exit_id, 0)
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, peerID)
}

// GetAgentIDByPeerID migrated from
// cmd/gateway/unified_routing_api.go's getAgentIDForPeer +
// getAgentIDForClient WG branch (byte-identical SQL across both
// sites; consolidated onto one repository method).
func (r *WireGuardSQL) GetAgentIDByPeerID(ctx context.Context, peerID int) (string, error) {
	var agentID string
	err := r.db.QueryRowContext(ctx, `
		SELECT i.agent_id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID).Scan(&agentID)
	return agentID, err
}

// GetAgentIDAndAllowedIPsByPeerID migrated from
// cmd/gateway/unified_routing_api.go's getClientDetailsForRouting
// WG branch. SQL preserved verbatim including the COALESCE on
// allowed_ips.
func (r *WireGuardSQL) GetAgentIDAndAllowedIPsByPeerID(ctx context.Context, peerID int) (string, string, error) {
	var agentID, allowedIPs string
	err := r.db.QueryRowContext(ctx, `
		SELECT i.agent_id, COALESCE(p.allowed_ips, '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID).Scan(&agentID, &allowedIPs)
	return agentID, allowedIPs, err
}

// UpdateRoutingPolicyByPeerID migrated from
// cmd/gateway/unified_routing_api.go's
// HandleCrossProtocolUpdatePolicy WG branch. SQL preserved
// verbatim including the trailing updated_at = NOW() touch.
func (r *WireGuardSQL) UpdateRoutingPolicyByPeerID(ctx context.Context, policy, protocolPref string, region, intervalSeconds interface{}, peerID int) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_policy = $1,
			protocol_preference = $2,
			round_robin_region = $3,
			round_robin_interval_seconds = $4,
			updated_at = NOW()
		WHERE peer_id = $5 AND enabled = true
	`, policy, protocolPref, region, intervalSeconds, peerID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// GetInterfaceRoleByNameAndAgent migrated from
// cmd/gateway/websocket_peer_connected_handler.go's
// syncBypassTableIfRoutingInterface. SQL preserved verbatim.
func (r *WireGuardSQL) GetInterfaceRoleByNameAndAgent(ctx context.Context, interfaceName, agentID string) (string, error) {
	var role string
	err := r.db.QueryRowContext(ctx, `
		SELECT interface_role
		FROM wireguard_interfaces
		WHERE interface_name = $1 AND agent_id = $2
	`, interfaceName, agentID).Scan(&role)
	return role, err
}

// GetPeerForAutoRoutingRow migrated from
// cmd/gateway/websocket_peer_connected_handler.go's
// processAutoRouting peer-lookup. SQL preserved verbatim including
// the JOIN to wireguard_interfaces on the agent_id + interface_name
// pair.
func (r *WireGuardSQL) GetPeerForAutoRoutingRow(ctx context.Context, interfaceName, agentID, peerPublicKey string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.id, p.interface_id, p.peer_name
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.interface_name = $1 AND i.agent_id = $2 AND p.public_key = $3
	`, interfaceName, agentID, peerPublicKey)
}

// UpdatePeerLastSeenIP migrated from
// cmd/gateway/websocket_peer_connected_handler.go's endpoint trace
// refresh. SQL preserved verbatim including the updated_at = NOW()
// touch.
func (r *WireGuardSQL) UpdatePeerLastSeenIP(ctx context.Context, endpointIP string, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET last_seen_ip = $1, updated_at = NOW()
		WHERE id = $2
	`, endpointIP, peerID)
	return err
}

// GetRoutingPolicyAndProviderRow migrated from
// cmd/gateway/websocket_peer_connected_handler.go's
// processAutoRouting policy lookup. SQL preserved verbatim
// including the JOIN to wireguard_interfaces on
// server_interface_id.
func (r *WireGuardSQL) GetRoutingPolicyAndProviderRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT prr.routing_policy, i.overlay_provider_interface_id
		FROM peer_routing_rules prr
		JOIN wireguard_interfaces i ON prr.server_interface_id = i.id
		WHERE prr.peer_id = $1 AND prr.enabled = true
		LIMIT 1
	`, peerID)
}

// GetRoutingProviderPeerIDByPeer migrated from
// cmd/gateway/websocket_peer_connected_handler.go's manual and
// round-robin policy branches (byte-identical SQL; consolidated
// onto one method). SQL preserved verbatim.
func (r *WireGuardSQL) GetRoutingProviderPeerIDByPeer(ctx context.Context, peerID int) (int, error) {
	var exitPeerID int
	err := r.db.QueryRowContext(ctx, `
		SELECT routing_provider_peer_id
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, peerID).Scan(&exitPeerID)
	return exitPeerID, err
}

// UpdateRoutingProviderByPeer migrated from
// cmd/gateway/websocket_peer_connected_handler.go's post-exit-
// selection routing-rule update. SQL preserved verbatim.
func (r *WireGuardSQL) UpdateRoutingProviderByPeer(ctx context.Context, exitPeerID, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1, updated_at = NOW()
		WHERE peer_id = $2 AND enabled = true
	`, exitPeerID, peerID)
	return err
}

// InsertWireGuardAutoRoutingEvent migrated from
// cmd/gateway/websocket_peer_connected_handler.go's
// logAutoRoutingEvent. SQL preserved verbatim including the literal
// NOW() timestamp. Distinct from InsertRotationEvent because the
// columns written are different: this method writes client_ip
// (text) instead of metadata (jsonb), and event_type is
// parameterized rather than hard-coded.
func (r *WireGuardSQL) InsertWireGuardAutoRoutingEvent(ctx context.Context, agentID, eventType string, peerID, exitPeerID int, routingPolicy, triggerType, clientIP string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id,
			event_type,
			peer_id,
			exit_peer_id,
			routing_policy,
			trigger_type,
			client_ip,
			success,
			created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
	`, agentID, eventType, peerID, exitPeerID, routingPolicy, triggerType, clientIP, true)
	return err
}

// GetInterfaceForAutoRoutingRow migrated from
// cmd/gateway/websocket_peer_connected_handler.go's
// autoCreateWireGuardRoutingRule. SQL preserved verbatim including
// the COALESCE(overlay_routing_policy, 'lowest_latency') default.
func (r *WireGuardSQL) GetInterfaceForAutoRoutingRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT interface_role, COALESCE(overlay_routing_policy, 'lowest_latency'), overlay_provider_interface_id
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID)
}

// UpsertWGRoutingRuleOpenVPNExit migrated from
// cmd/gateway/websocket_peer_connected_handler.go's
// autoCreateWireGuardRoutingRule OpenVPN-exit branch. SQL preserved
// verbatim. Stores openvpn_exit_id, forces routing_provider_peer_id
// to NULL on conflict; client_protocol='wireguard',
// exit_protocol='openvpn'.
func (r *WireGuardSQL) UpsertWGRoutingRuleOpenVPNExit(ctx context.Context, serverInterfaceID, peerID, openvpnExitID int, policy string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, openvpn_exit_id, routing_policy, client_protocol, exit_protocol, enabled)
		VALUES ($1, $2, $3, $4, 'wireguard', 'openvpn', true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET openvpn_exit_id = $3, routing_provider_peer_id = NULL, routing_policy = $4, exit_protocol = 'openvpn', updated_at = NOW()
	`, serverInterfaceID, peerID, openvpnExitID, policy)
	return err
}

// UpsertWGRoutingRuleWGExit migrated from
// cmd/gateway/websocket_peer_connected_handler.go's
// autoCreateWireGuardRoutingRule WG-exit branch. SQL preserved
// verbatim. Stores routing_provider_peer_id, forces openvpn_exit_id
// to NULL on conflict; client_protocol='wireguard',
// exit_protocol='wireguard'. Distinct from UpsertManualRoutingRuleWG
// because that method writes routing_policy='manual' and doesn't
// touch the client_protocol / exit_protocol columns.
func (r *WireGuardSQL) UpsertWGRoutingRuleWGExit(ctx context.Context, serverInterfaceID, peerID, providerPeerID int, policy string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, client_protocol, exit_protocol, enabled)
		VALUES ($1, $2, $3, $4, 'wireguard', 'wireguard', true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET routing_provider_peer_id = $3, openvpn_exit_id = NULL, routing_policy = $4, exit_protocol = 'wireguard', updated_at = NOW()
	`, serverInterfaceID, peerID, providerPeerID, policy)
	return err
}

// GetClientNetworkByPeerIDRow migrated from
// cmd/gateway/websocket_peer_connected_handler.go's
// triggerCrossProtocolRoutingForWGPeer. SQL preserved verbatim
// including the COALESCE(wg_interface_ip,
// SPLIT_PART(allowed_ips, ',', 1)) fallback chain.
func (r *WireGuardSQL) GetClientNetworkByPeerIDRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(wg_interface_ip, SPLIT_PART(allowed_ips, ',', 1))
		FROM wireguard_peers WHERE id = $1
	`, peerID)
}

// InsertWireGuardClonePeerRow migrated from
// cmd/gateway/peer_clone_move_service.go's executePeerCloneMove
// peer-INSERT.
//
// routing_policy, dns_only and expires_at are bound here even though the
// twin reconciler also repairs them: a clone whose parent twin has
// autosync disabled never gets reconciled, so a peer that is born without
// its routing policy would keep the wrong exit selection forever.
// routingPolicy / expiresAt are interface{} so the caller can bind SQL
// NULL (no policy / never expires) instead of an empty sentinel.
func (r *WireGuardSQL) InsertWireGuardClonePeerRow(ctx context.Context, interfaceID int, publicKey, peerName, privateKeyEncrypted, presharedKeyEncrypted, encryptionMethod, endpoint, allowedIPs string, persistentKeepalive int, peerType, userID interface{}, countryCode, wgInterfaceIP, peerNetworks, serverNetworks, networkNamespace string, overlayAutostart bool, obfuscationOverrides, routingPolicy interface{}, dnsOnly bool, expiresAt interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers
			(interface_id, public_key, peer_name, private_key_encrypted, preshared_key_encrypted,
			 encryption_method, endpoint, allowed_ips, persistent_keepalive,
			 peer_type, user_id, country_code, wg_interface_ip, peer_networks, server_networks,
			 network_namespace, overlay_autostart, obfuscation_overrides,
			 routing_policy, dns_only, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18,
			$19, $20, $21, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id`,
		interfaceID, publicKey, peerName, privateKeyEncrypted, presharedKeyEncrypted,
		encryptionMethod, endpoint, allowedIPs, persistentKeepalive,
		peerType, userID, countryCode, wgInterfaceIP, peerNetworks, serverNetworks,
		networkNamespace, overlayAutostart, obfuscationOverrides,
		routingPolicy, dnsOnly, expiresAt)
}

// GetInterfaceForCloneTargetRow migrated from
// cmd/gateway/peer_clone_move_service.go's loadTargetInterface WG
// branch. SQL preserved verbatim.
func (r *WireGuardSQL) GetInterfaceForCloneTargetRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, interface_name, agent_id, COALESCE(address, ''), COALESCE(interface_role, 'server')
		FROM wireguard_interfaces WHERE id = $1`, interfaceID)
}

// GetSourcePeerForCloneRow migrated from
// cmd/gateway/peer_clone_move_service.go's loadSourcePeer. SQL
// preserved verbatim including the JOIN to wireguard_interfaces
// for the source agent_id + interface_name.
//
// routing_policy, dns_only and expires_at are appended AFTER the original
// 21 columns: loadSourcePeer scans positionally, and the same row feeds
// both the clone INSERT and the twin sync planner (which cannot detect
// drift on a column it never reads). expires_at stays raw (nullable) —
// NULL means "never expires" and must not collapse into a zero time.
func (r *WireGuardSQL) GetSourcePeerForCloneRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.id, COALESCE(p.peer_name, ''), p.public_key,
			COALESCE(p.private_key_encrypted, ''), COALESCE(p.preshared_key_encrypted, ''),
			COALESCE(p.encryption_method, ''), COALESCE(p.endpoint, ''),
			COALESCE(p.allowed_ips, ''), COALESCE(p.persistent_keepalive, 0),
			COALESCE(p.peer_type, ''), p.user_id, COALESCE(p.country_code, ''),
			COALESCE(p.wg_interface_ip, ''), COALESCE(p.peer_networks, ''),
			COALESCE(p.server_networks, ''), COALESCE(p.network_namespace, ''),
			COALESCE(p.overlay_autostart, false),
			p.interface_id, i.interface_name, i.agent_id,
			p.obfuscation_overrides,
			COALESCE(p.routing_policy, ''), COALESCE(p.dns_only, false), p.expires_at
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1`, peerID)
}

// ListPeerAllowedIPsByInterfaceRows migrated from
// cmd/gateway/peer_clone_move_service.go's collectUsedIPs. SQL
// preserved verbatim including the non-NULL non-empty filter on
// allowed_ips.
func (r *WireGuardSQL) ListPeerAllowedIPsByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT allowed_ips FROM wireguard_peers
		WHERE interface_id = $1 AND allowed_ips IS NOT NULL AND allowed_ips != ''`, interfaceID)
}

// CopyPeerBypassNetworksToClone copies a peer's bypass/excluded networks onto a
// freshly cloned peer.
//
// The SQL used to name columns the table does not have (description, updated_at)
// and to target an ON CONFLICT (peer_id, network) constraint that migration
// 103_excluded_networks dropped in favour of the partial unique index
// (peer_id, network, network_type) WHERE peer_id IS NOT NULL. So the statement
// errored on EVERY call -- and the caller discarded the error, so a peer cloned
// onto a twin landed with ZERO bypass rows. For WireGuard the next twin reconcile
// re-inserted them (PeerSync diffs bypass), which is why it presented as bypass
// networks going missing only "sometimes"; a manual clone/move lost them for good.
//
// network_type must be carried too: without it every row would fall back to the
// column default and an "excluded" network would silently become a "bypass" one.
func (r *WireGuardSQL) CopyPeerBypassNetworksToClone(ctx context.Context, newPeerID, srcPeerID int) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority, network_type, created_at)
		SELECT $1, network, enabled, priority, network_type, CURRENT_TIMESTAMP
		FROM peer_bypass_networks WHERE peer_id = $2
		ON CONFLICT DO NOTHING`,
		newPeerID, srcPeerID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// GetSourcePeerRoutingRuleRow migrated from
// cmd/gateway/peer_clone_move_service.go's copyPeerRelatedData
// routing-rule read. SQL preserved verbatim including the 6 COALESCE
// sentinels.
func (r *WireGuardSQL) GetSourcePeerRoutingRuleRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(routing_policy, 'geo_nearest'), COALESCE(round_robin_region, ''),
			COALESCE(round_robin_interval_seconds, 300),
			COALESCE(client_protocol, 'wireguard'), COALESCE(exit_protocol, 'wireguard'),
			COALESCE(protocol_preference, 'any')
		FROM peer_routing_rules WHERE peer_id = $1 AND enabled = true LIMIT 1`,
		peerID)
}

// UpsertCopyOfPeerRoutingRule migrated from
// cmd/gateway/peer_clone_move_service.go's copyPeerRelatedData
// routing-rule UPSERT. SQL preserved verbatim. Distinct from
// UpsertManualRoutingRuleWG / UpsertPolicyOnlyRoutingRule because
// this method also writes client_protocol + exit_protocol +
// protocol_preference (these are clone-specific columns that the
// other upsert paths don't touch).
func (r *WireGuardSQL) UpsertCopyOfPeerRoutingRule(ctx context.Context, targetInterfaceID, newPeerID int, routingPolicy, roundRobinRegion string, roundRobinInterval int, clientProtocol, exitProtocol, protocolPreference string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, peer_id, routing_policy, round_robin_region,
			 round_robin_interval_seconds, client_protocol, exit_protocol, protocol_preference,
			 enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET routing_policy = $3, updated_at = CURRENT_TIMESTAMP`,
		targetInterfaceID, newPeerID, routingPolicy, roundRobinRegion,
		roundRobinInterval, clientProtocol, exitProtocol, protocolPreference)
	return err
}

// ExistsConnectClientCredentialsByPeer migrated from
// cmd/gateway/peer_clone_move_service.go's copyPeerRelatedData
// credentials-presence check. SQL preserved verbatim.
func (r *WireGuardSQL) ExistsConnectClientCredentialsByPeer(ctx context.Context, peerID int) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM connect_client_credentials WHERE peer_id = $1)`,
		peerID).Scan(&exists)
	return exists, err
}

// CopyConnectClientCredentials migrated from
// cmd/gateway/peer_clone_move_service.go's copyPeerRelatedData
// credentials copy: the INSERT...SELECT copies hostname/os/arch/enrolled_via
// from the source row and binds a fresh JWT secret from the caller.
//
// connect_client_credentials has NO updated_at column (live columns: id,
// peer_id, jwt_secret, hostname, os, arch, enrolled_via, is_revoked,
// last_used_at, created_at). Naming it made this a parse-time failure:
//
//	ERROR: column "updated_at" of relation "connect_client_credentials" does not exist
//
// so the INSERT errored on EVERY call and a cloned peer never received its
// Connect credentials. Dropped from the column list along with its value.
// is_revoked is deliberately NOT copied: it defaults to false, and a clone must
// start with live credentials even when the source's were revoked.
//
// ON CONFLICT (peer_id) is backed by the unique index
// idx_connect_client_credentials_peer (peer_id) -- verified against pg_indexes.
func (r *WireGuardSQL) CopyConnectClientCredentials(ctx context.Context, newPeerID, srcPeerID int, newJWTSecret string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO connect_client_credentials (peer_id, jwt_secret, hostname, os, arch, enrolled_via, created_at)
		SELECT $1, $3, hostname, os, arch, enrolled_via, CURRENT_TIMESTAMP
		FROM connect_client_credentials WHERE peer_id = $2
		ON CONFLICT (peer_id) DO NOTHING`,
		newPeerID, srcPeerID, newJWTSecret)
	return err
}

// GetPeerForNamespaceActivationRow migrated from
// cmd/gateway/overlay_namespace_manager.go's ActivatePeerNamespace
// initial load. SQL preserved verbatim including the COALESCE
// chains on country and private_key (peer-first fallback to
// interface-level) and the COALESCE-default on persistent_keepalive.
func (r *WireGuardSQL) GetPeerForNamespaceActivationRow(ctx context.Context, peerID, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.peer_name,
			p.endpoint,
			COALESCE(p.provider_country_code, p.country_code),
			COALESCE(NULLIF(p.private_key_encrypted, ''), i.private_key_encrypted),
			p.wg_interface_ip,
			p.allowed_ips,
			i.dns,
			i.mtu,
			p.public_key,
			p.endpoint,
			p.preshared_key_encrypted,
			COALESCE(p.persistent_keepalive, 25)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1 AND p.interface_id = $2
	`, peerID, interfaceID)
}

// SetPeerNamespaceActive migrated from
// cmd/gateway/overlay_namespace_manager.go's ActivatePeerNamespace
// post-activation UPDATE. SQL preserved verbatim including the
// is_active=true + health_status='healthy' + last_health_check=NOW()
// stamps.
func (r *WireGuardSQL) SetPeerNamespaceActive(ctx context.Context, namespace string, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET network_namespace = $1, is_active = true, health_status = 'healthy', last_health_check = NOW()
		WHERE id = $2
	`, namespace, peerID)
	return err
}

// ClearPeerNamespaceInactive migrated from
// cmd/gateway/overlay_namespace_manager.go's DeactivatePeerNamespace
// post-deactivation UPDATE. SQL preserved verbatim including the
// health_status='inactive' stamp.
func (r *WireGuardSQL) ClearPeerNamespaceInactive(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET network_namespace = NULL, is_active = false, health_status = 'inactive'
		WHERE id = $1
	`, peerID)
	return err
}

// ListRoutingInterfacesByProviderPeerRows migrated from
// cmd/gateway/overlay_namespace_manager.go's getRoutingInterfaces.
// SQL preserved verbatim including DISTINCT + ORDER BY.
func (r *WireGuardSQL) ListRoutingInterfacesByProviderPeerRows(ctx context.Context, providerPeerID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT DISTINCT wi.interface_name
		FROM peer_routing_rules prr
		JOIN wireguard_interfaces wi ON prr.server_interface_id = wi.id
		WHERE prr.routing_provider_peer_id = $1
		  AND prr.enabled = true
		ORDER BY wi.interface_name
	`, providerPeerID)
}

// ListActiveOverlayProviderNamespacesRows migrated from
// cmd/gateway/overlay_namespace_manager.go's
// ListActiveNamespacesFromDB. SQL preserved verbatim.
func (r *WireGuardSQL) ListActiveOverlayProviderNamespacesRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.network_namespace
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.network_namespace IS NOT NULL
		  AND p.network_namespace != ''
		  AND i.interface_role = 'overlay_providers'
		ORDER BY p.network_namespace
	`)
}

// CleanupOrphanedNamespacesForUnhealthyPeers migrated from
// cmd/gateway/overlay_namespace_manager.go's
// CleanupOrphanedNamespaces. SQL preserved verbatim. The
// "network_namespace IS NOT NULL" filter spares a no-op UPDATE for
// peers that already have NULL namespaces.
func (r *WireGuardSQL) CleanupOrphanedNamespacesForUnhealthyPeers(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET network_namespace = NULL
		WHERE network_namespace IS NOT NULL
		  AND health_status != 'healthy'
	`)
	return err
}

// ListOverlayPeersWithActiveNamespaceByAgentRows migrated from
// cmd/gateway/overlay_namespace_manager.go's SyncOverlayPeerStatus.
// SQL preserved verbatim including the IS NOT NULL + != ” filter
// pair on network_namespace.
func (r *WireGuardSQL) ListOverlayPeersWithActiveNamespaceByAgentRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.id, p.peer_name, p.network_namespace
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND p.network_namespace IS NOT NULL
		  AND p.network_namespace != ''
	`, agentID)
}

// TouchPeerLastHandshake migrated from
// cmd/gateway/overlay_namespace_manager.go's SyncOverlayPeerStatus
// interface-up branch. SQL preserved verbatim. Deliberately does
// NOT touch is_connected / health_status -- those are owned by
// DirectHealthChecker per the inline source comment.
func (r *WireGuardSQL) TouchPeerLastHandshake(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET last_handshake = NOW()
		WHERE id = $1
	`, peerID)
	return err
}

// ---- peers_api.go (Phase 2.27) ----

// ListPeersWithDetailsRows migrated from
// cmd/gateway/peers_api.go's HandleGetPeers. SQL preserved verbatim
// including the LEFT JOIN LATERAL onto peer_traffic_metrics and the
// COALESCE is_connected / last_handshake fallbacks.
func (r *WireGuardSQL) ListPeersWithDetailsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			p.public_key,
			p.allowed_ips,
			p.endpoint,
			p.persistent_keepalive,
			p.preshared_key_encrypted,
			p.created_at,
			p.updated_at,
			COALESCE(p.peer_type, 'other') as peer_type,
			p.user_id,
			p.wg_interface_ip,
			p.peer_networks,
			p.server_networks,
			COALESCE(p.in_config_file, false) as in_config_file,
			i.id as interface_id,
			i.interface_name,
			i.agent_id,
			i.status as interface_status,
			COALESCE(p.is_connected, false) as is_connected,
			COALESCE(tm.last_handshake, p.last_handshake) as last_handshake,
			COALESCE(tm.rx_bytes, p.rx_bytes, 0) as transfer_rx,
			COALESCE(tm.tx_bytes, p.tx_bytes, 0) as transfer_tx,
			COALESCE(p.latency_ms, 0) as latency_ms,
			COALESCE(p.health_status, 'offline') as health_status,
			p.expires_at,
			COALESCE(i.interface_role, 'server') as interface_role,
			COALESCE(i.mtu, 1420) as interface_mtu,
			COALESCE(p.dns_only, false) as dns_only,
			COALESCE(i.address, '') as interface_address
		FROM wireguard_peers p
		INNER JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN LATERAL (
			SELECT
				last_handshake,
				rx_bytes,
				tx_bytes,
				timestamp as metric_timestamp
			FROM peer_traffic_metrics ptm
			WHERE ptm.agent_id = i.agent_id
			  AND ptm.interface_name = i.interface_name
			  AND ptm.peer_public_key = p.public_key
			ORDER BY ptm.timestamp DESC
			LIMIT 1
		) tm ON true
		ORDER BY i.interface_name, p.id
	`)
}

// GetPeerWithDetailsRow migrated from cmd/gateway/peers_api.go's
// HandleGetPeer. SQL preserved verbatim including obfuscation_overrides
// and the LEFT JOIN LATERAL traffic-metrics subquery.
func (r *WireGuardSQL) GetPeerWithDetailsRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id, p.peer_name, p.public_key, p.allowed_ips, p.endpoint,
			p.persistent_keepalive, p.preshared_key_encrypted,
			p.created_at, p.updated_at,
			COALESCE(p.peer_type, 'other') as peer_type, p.user_id,
			p.wg_interface_ip, p.peer_networks, p.server_networks,
			COALESCE(p.in_config_file, false) as in_config_file,
			i.id as interface_id, i.interface_name, i.agent_id, i.status as interface_status,
			COALESCE(p.is_connected, false) as is_connected,
			COALESCE(tm.last_handshake, p.last_handshake) as last_handshake,
			COALESCE(tm.rx_bytes, p.rx_bytes, 0) as transfer_rx,
			COALESCE(tm.tx_bytes, p.tx_bytes, 0) as transfer_tx,
			COALESCE(p.latency_ms, 0) as latency_ms,
			COALESCE(p.health_status, 'offline') as health_status,
			p.expires_at,
			COALESCE(i.interface_role, 'server') as interface_role,
			COALESCE(p.dns_only, false) as dns_only,
			COALESCE(i.address, '') as interface_address,
			p.obfuscation_overrides
		FROM wireguard_peers p
		INNER JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN LATERAL (
			SELECT last_handshake, rx_bytes, tx_bytes
			FROM peer_traffic_metrics ptm
			WHERE ptm.agent_id = i.agent_id
			  AND ptm.interface_name = i.interface_name
			  AND ptm.peer_public_key = p.public_key
			ORDER BY ptm.timestamp DESC LIMIT 1
		) tm ON true
		WHERE p.id = $1
	`, peerID)
}

// GetPeerTypeNameAndIPRow migrated from cmd/gateway/peers_api.go's
// HandleUpdatePeer current-data load. SQL preserved verbatim.
func (r *WireGuardSQL) GetPeerTypeNameAndIPRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT peer_type, peer_name, wg_interface_ip FROM wireguard_peers WHERE id = $1`, peerID)
}

// UpdatePeerMetadataWithExpiry migrated from cmd/gateway/peers_api.go's
// HandleUpdatePeer expiry-changing branch. SQL preserved verbatim.
// Keys are never updated.
func (r *WireGuardSQL) UpdatePeerMetadataWithExpiry(ctx context.Context, peerName, peerType, allowedIPs string, wgInterfaceIP interface{}, peerNetworks, serverNetworks, endpoint interface{}, persistentKeepalive int, userID, expiresAt, updatedAt interface{}, peerID int) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET peer_name = $1,
		    peer_type = $2,
		    allowed_ips = $3,
		    wg_interface_ip = $4,
		    peer_networks = $5,
		    server_networks = $6,
		    endpoint = $7,
		    persistent_keepalive = $8,
		    user_id = $9,
		    expires_at = $10,
		    updated_at = $11
		WHERE id = $12
	`, peerName, peerType, allowedIPs, wgInterfaceIP, peerNetworks, serverNetworks,
		endpoint, persistentKeepalive, userID, expiresAt, updatedAt, peerID)
}

// UpdatePeerMetadataNoExpiry migrated from cmd/gateway/peers_api.go's
// HandleUpdatePeer expiry-preserving branch. SQL preserved verbatim
// (same SET clause minus expires_at).
func (r *WireGuardSQL) UpdatePeerMetadataNoExpiry(ctx context.Context, peerName, peerType, allowedIPs string, wgInterfaceIP interface{}, peerNetworks, serverNetworks, endpoint interface{}, persistentKeepalive int, userID, updatedAt interface{}, peerID int) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET peer_name = $1,
		    peer_type = $2,
		    allowed_ips = $3,
		    wg_interface_ip = $4,
		    peer_networks = $5,
		    server_networks = $6,
		    endpoint = $7,
		    persistent_keepalive = $8,
		    user_id = $9,
		    updated_at = $10
		WHERE id = $11
	`, peerName, peerType, allowedIPs, wgInterfaceIP, peerNetworks, serverNetworks,
		endpoint, persistentKeepalive, userID, updatedAt, peerID)
}

// IsParentInterfaceObfuscationEnabled migrated from
// cmd/gateway/peers_api.go's HandleUpdatePeer obfuscation-override
// guard. SQL preserved verbatim.
func (r *WireGuardSQL) IsParentInterfaceObfuscationEnabled(ctx context.Context, peerID int) (bool, error) {
	var enabled bool
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(i.obfuscation_enabled, false)
		 FROM wireguard_interfaces i
		 JOIN wireguard_peers p ON p.interface_id = i.id
		 WHERE p.id = $1`, peerID).Scan(&enabled)
	return enabled, err
}

// GetPeerForDeleteRow migrated from cmd/gateway/peers_api.go's
// HandleDeletePeer detail load. SQL preserved verbatim.
func (r *WireGuardSQL) GetPeerForDeleteRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.public_key, p.in_config_file, COALESCE(p.pending_deletion, false),
		       i.id, i.interface_name, i.agent_id,
		       i.interface_role, p.network_namespace, p.peer_name
		FROM wireguard_peers p
		INNER JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID)
}

// MarkPeerPendingDeletionInactive migrated from
// cmd/gateway/peers_api.go's HandleDeletePeer overlay-provider
// phase-1 soft delete. SQL preserved verbatim.
func (r *WireGuardSQL) MarkPeerPendingDeletionInactive(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET pending_deletion = true, is_active = false
		WHERE id = $1
	`, peerID)
	return err
}

// RevertPeerPendingDeletionActive migrated from two byte-identical
// revert sites in cmd/gateway/peers_api.go's HandleDeletePeer
// overlay-provider branch (agent-offline / send-fail rollback). SQL
// preserved verbatim.
func (r *WireGuardSQL) RevertPeerPendingDeletionActive(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET pending_deletion = false, is_active = true WHERE id = $1`, peerID)
	return err
}

// MarkPeerPendingDeletionNotInConfig migrated from
// cmd/gateway/peers_api.go's HandleDeletePeer regular-peer phase-1
// soft delete. SQL preserved verbatim.
func (r *WireGuardSQL) MarkPeerPendingDeletionNotInConfig(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET pending_deletion = true, in_config_file = false
		WHERE id = $1
	`, peerID)
	return err
}

// RevertPeerPendingDeletionInConfig migrated from two byte-identical
// revert sites in cmd/gateway/peers_api.go's HandleDeletePeer
// regular-peer branch. SQL preserved verbatim.
func (r *WireGuardSQL) RevertPeerPendingDeletionInConfig(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET pending_deletion = false, in_config_file = true WHERE id = $1`, peerID)
	return err
}

// --- interfaces_peers_api.go HandleAddPeerToInterface (Phase 2.45) ---

// GetExistingTunnelIPRow returns the shared tunnel wg_interface_ip from an
// existing peer on the interface (VPN-provider fallback when the request
// omits it). SQL preserved verbatim. Pattern-D row-handoff.
func (r *WireGuardSQL) GetExistingTunnelIPRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT wg_interface_ip FROM wireguard_peers WHERE interface_id = $1 AND wg_interface_ip IS NOT NULL AND wg_interface_ip != '' LIMIT 1`,
		interfaceID)
}

// InsertPeerReturningIDRow runs the full 18-column wireguard_peers insert
// from insertPeerToDB and returns the generated id. Values are passed as
// a variadic args slice ($1 = interface_id ... $18 = expires_at); the
// AddPeerRequest/derived locals live in package main. SQL preserved
// verbatim. Pattern-D row-handoff.
func (r *WireGuardSQL) InsertPeerReturningIDRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers (
			interface_id, peer_name, peer_type, public_key, private_key_encrypted, wg_interface_ip,
			allowed_ips, server_networks, peer_networks, endpoint,
			persistent_keepalive, preshared_key_encrypted, user_id,
			provider_country_code, provider_city, overlay_autostart, routing_policy, expires_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, NOW(), NOW())
		RETURNING id
	`, args...)
}

// InsertPeerBypassNetworkBasic inserts a peer_bypass_networks row from the
// add-peer flow (interfaces_peers_api.go), which feeds it the peer's
// BypassNetworks list -- so the row is by definition network_type 'bypass'.
// The add-peer path's excluded-network sibling loop calls
// InsertPeerBypassNetwork with "excluded" explicitly.
//
// This used to carry its own SQL that omitted network_type and targeted
// ON CONFLICT (peer_id, network) -- a constraint migration 103_excluded_networks
// DROPPED in favour of the partial unique index
// (peer_id, network, network_type) WHERE peer_id IS NOT NULL. PostgreSQL rejects
// an ON CONFLICT whose arbiter matches no index, so the statement errored on
// EVERY call and adding a bypass network through the add-peer flow silently did
// nothing (the caller only logs the error). It was the third copy of that dead
// arbiter, so instead of fixing a fourth hand-written statement this now
// delegates to the single already-correct one.
//
// network_type is passed explicitly rather than left to the column default:
// the default ('bypass') happens to be right here, but relying on it is what
// would silently turn an 'excluded' network into a 'bypass' one the day this
// helper is reused.
func (r *WireGuardSQL) InsertPeerBypassNetworkBasic(ctx context.Context, peerID int, network string) error {
	return r.InsertPeerBypassNetwork(ctx, peerID, network, bypassNetworkTypeBypass)
}

// InsertPeerRoutingRuleOnCreate upserts the peer_routing_rules row created
// alongside a new peer (routing_policy + round-robin region/interval).
// Distinct from the other UpsertPeerRoutingRule* methods: this is the
// create-peer flow's full-field upsert with the partial-index ON CONFLICT
// target. SQL preserved verbatim.
func (r *WireGuardSQL) InsertPeerRoutingRuleOnCreate(ctx context.Context, serverInterfaceID, peerID int, routingPolicy string, roundRobinRegion, roundRobinInterval interface{}) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, round_robin_region, round_robin_interval_seconds, enabled)
		 VALUES ($1, $2, $3, $4, $5, true)
		 ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		 DO UPDATE SET routing_policy = EXCLUDED.routing_policy, round_robin_region = EXCLUDED.round_robin_region, round_robin_interval_seconds = EXCLUDED.round_robin_interval_seconds`,
		serverInterfaceID, peerID, routingPolicy, roundRobinRegion, roundRobinInterval)
	return err
}

// --- websocket_special_handlers.go two-phase-commit transitions (Phase 2.47) ---

// SetInterfaceStatusTouch sets wireguard_interfaces.status AND bumps
// updated_at. Distinct from SetInterfaceStatus (which does not touch
// updated_at) -- the command-response handler records the change time.
// SQL preserved verbatim.
func (r *WireGuardSQL) SetInterfaceStatusTouch(ctx context.Context, status string, ifaceID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`, status, ifaceID)
	return err
}

// HardDeletePeerIfPending is two-phase-commit phase 2: hard-delete a peer
// only if it is still flagged pending_deletion (guards against a stale
// ack deleting a peer that was meanwhile un-marked). Serves both the
// regular-delete and delete_overlay confirmations. SQL preserved verbatim.
func (r *WireGuardSQL) HardDeletePeerIfPending(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM wireguard_peers WHERE id = $1 AND pending_deletion = true`, peerID)
	return err
}

// CompleteOverlayPeerRename is rename_overlay phase 2: apply the new
// peer_name + namespace and clear pending_rename, only while still
// pending_rename. SQL preserved verbatim.
func (r *WireGuardSQL) CompleteOverlayPeerRename(ctx context.Context, newPeerName, newNamespace string, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET peer_name = $1, network_namespace = $2, pending_rename = false, is_active = true, updated_at = NOW()
		WHERE id = $3 AND pending_rename = true
	`, newPeerName, newNamespace, peerID)
	return err
}

// RevertPeerPendingRename is the rename_overlay rollback: clear
// pending_rename and re-activate after an agent rename failure. SQL
// preserved verbatim.
func (r *WireGuardSQL) RevertPeerPendingRename(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET pending_rename = false, is_active = true
		WHERE id = $1
	`, peerID)
	return err
}

// GetPeerRenameDetailsRow -- HandleRenamePeer detail lookup. SQL preserved
// verbatim.
func (r *WireGuardSQL) GetPeerRenameDetailsRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.peer_name, p.peer_type, i.id, i.agent_id, p.network_namespace
		FROM wireguard_peers p
		INNER JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID)
}

// FindPeerIDByNameRow -- HandleRenamePeer name-collision check. SQL preserved
// verbatim.
func (r *WireGuardSQL) FindPeerIDByNameRow(ctx context.Context, peerName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT id FROM wireguard_peers WHERE peer_name = $1`, peerName)
}

// MarkPeerPendingRename -- HandleRenamePeer phase-1 mark. SQL preserved
// verbatim.
func (r *WireGuardSQL) MarkPeerPendingRename(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET pending_rename = true, is_active = false
		WHERE id = $1
	`, peerID)
	return err
}

// GetInterfaceRoleModeDetailsRow -- HandleDetectInterfaceModeByID lookup. SQL
// preserved verbatim.
func (r *WireGuardSQL) GetInterfaceRoleModeDetailsRow(ctx context.Context, interfaceID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT agent_id, interface_name, listen_port
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID)
}

// ListInterfacesMissingRoleModeRows -- HandleBackfillRoleMode. SQL preserved
// verbatim.
func (r *WireGuardSQL) ListInterfacesMissingRoleModeRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, interface_type, listen_port
		FROM wireguard_interfaces
		WHERE interface_role IS NULL OR interface_mode IS NULL
	`)
}

// SetInterfaceRoleMode -- HandleBackfillRoleMode update. SQL preserved verbatim.
func (r *WireGuardSQL) SetInterfaceRoleMode(ctx context.Context, role, mode string, interfaceID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces
		SET interface_role = $1, interface_mode = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3
	`, role, mode, interfaceID)
	return err
}

// RevertPeerInConfigFile is the add rollback: revert the optimistic
// in_config_file = true after an agent add failure. SQL preserved verbatim.
func (r *WireGuardSQL) RevertPeerInConfigFile(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET in_config_file = false
		WHERE id = $1
	`, peerID)
	return err
}

// --- interfaces_handlers_crud.go (Phase 2.49) ---

// GetInterfaceForUpdateRow returns the full pre-update interface
// projection (HandleUpdateInterface). SQL preserved verbatim (18-col
// COALESCE projection). Pattern-D row-handoff.
func (r *WireGuardSQL) GetInterfaceForUpdateRow(ctx context.Context, interfaceID interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT agent_id, interface_name, private_key_encrypted,
		 COALESCE(listen_port, 0), COALESCE(mtu, 0), COALESCE(fw_mark, 0),
		 COALESCE(address, ''), COALESCE(dns, ''), COALESCE(description, ''),
		 COALESCE(autostart, false),
		 COALESCE(pre_up, ''), COALESCE(post_up, ''), COALESCE(pre_down, ''), COALESCE(post_down, ''),
		 COALESCE(interface_role, ''), COALESCE(interface_mode, ''),
		 overlay_provider_interface_id, COALESCE(overlay_routing_policy, ''),
		 COALESCE(routing_table, 'auto')
		 FROM wireguard_interfaces WHERE id = $1`, interfaceID)
}

// CountPeersWithEndpointRow returns the count of peers on an interface
// that have a non-empty endpoint (role/mode-change guard). Pattern-D.
func (r *WireGuardSQL) CountPeersWithEndpointRow(ctx context.Context, interfaceID interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1 AND endpoint IS NOT NULL AND endpoint != ''`,
		interfaceID)
}

// GetOverlayProviderInterfaceIDRow returns overlay_provider_interface_id
// for an interface. Pattern-D.
func (r *WireGuardSQL) GetOverlayProviderInterfaceIDRow(ctx context.Context, interfaceID interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT overlay_provider_interface_id FROM wireguard_interfaces WHERE id = $1`, interfaceID)
}

// UpdateInterfaceCrudPartial runs the 12-param HandleUpdateInterface
// partial UPDATE (COALESCE/NULLIF keep-on-empty). Values variadic. SQL
// preserved verbatim.
func (r *WireGuardSQL) UpdateInterfaceCrudPartial(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces SET
			description = $1, autostart = $2,
			overlay_routing_policy = COALESCE(NULLIF($3, ''), overlay_routing_policy),
			overlay_provider_interface_id = COALESCE($4, overlay_provider_interface_id),
			interface_type = COALESCE(NULLIF($5, ''), interface_type),
			interface_role = COALESCE(NULLIF($6, ''), interface_role),
			interface_mode = COALESCE(NULLIF($7, ''), interface_mode),
			address = $8, dns = $9,
			obfuscation_enabled = $10,
			obfuscation_config = $11::jsonb,
			updated_at = NOW()
		WHERE id = $12
	`, args...)
	return err
}

// UpdateInterfaceCrudFull runs the 21-param HandleUpdateInterface full
// UPDATE. Values variadic ($14 = id). SQL preserved verbatim.
func (r *WireGuardSQL) UpdateInterfaceCrudFull(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces SET
			interface_type = COALESCE(NULLIF($1, ''), interface_type),
			interface_role = COALESCE(NULLIF($2, ''), interface_role),
			interface_mode = COALESCE(NULLIF($3, ''), interface_mode),
			listen_port = CASE WHEN $4 > 0 THEN $4 ELSE listen_port END,
			mtu = CASE WHEN $5 > 0 THEN $5 ELSE mtu END,
			fw_mark = $6,
			routing_table = COALESCE(NULLIF($7, ''), routing_table),
			pre_up = $8,
			post_up = $9,
			pre_down = $10,
			post_down = $11,
			description = $12,
			autostart = $13,
			address = $15,
			dns = $16,
			overlay_routing_policy = COALESCE(NULLIF($17, ''), overlay_routing_policy),
			overlay_provider_interface_id = COALESCE($18, overlay_provider_interface_id),
			country_code = COALESCE(NULLIF($19, ''), country_code),
			obfuscation_enabled = $20,
			obfuscation_config = $21::jsonb,
			updated_at = NOW()
		WHERE id = $14
	`, args...)
	return err
}

// ListPeerConfigsForInterfaceRows returns the peer rows used to rebuild
// [Peer] blocks during an interface update. Pattern-D row-handoff.
func (r *WireGuardSQL) ListPeerConfigsForInterfaceRows(ctx context.Context, interfaceID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT public_key, COALESCE(allowed_ips, ''), COALESCE(endpoint, ''),
		       COALESCE(preshared_key_encrypted, ''), COALESCE(persistent_keepalive, 0)
		FROM wireguard_peers WHERE interface_id = $1 ORDER BY id
	`, interfaceID)
}

// GetInterfaceAgentNameRoleRow returns (agent_id, interface_name,
// COALESCE(interface_role, interface_type)) for delete cleanup. Distinct
// from GetInterfaceAgentAndName (third column + COALESCE). Pattern-D.
func (r *WireGuardSQL) GetInterfaceAgentNameRoleRow(ctx context.Context, interfaceID interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx,
		"SELECT agent_id, interface_name, COALESCE(interface_role, interface_type) FROM wireguard_interfaces WHERE id = $1",
		interfaceID)
}

// ListOverlayPeerNamespacesRows returns (id, network_namespace) for the
// overlay peers of an interface (namespace cleanup on delete). Pattern-D.
func (r *WireGuardSQL) ListOverlayPeerNamespacesRows(ctx context.Context, interfaceID interface{}) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		"SELECT id, network_namespace FROM wireguard_peers WHERE interface_id = $1 AND peer_type = 'overlay'",
		interfaceID)
}

// ============================================================================
// DIGITAL-TWIN RECONCILE (path C) — WireGuard
// ============================================================================

// SyncInterfaceFieldsToClone mirrors the source interface's plain settings
// columns onto the clone. Counterpart of IPSecSQL.SyncInterfaceFieldsToClone;
// until now WireGuard had no interface-level reconcile at all, so dns, mtu,
// fw_mark, obfuscation and the role/mode pair drifted permanently on a twin.
//
// The IS DISTINCT FROM guard is not an optimisation: a reconcile over a
// converged twin MUST report changed=false, otherwise the caller redeploys the
// clone on every backstop tick.
//
// The rule that decides what may appear here: a column may only be synced if the
// DB is its OWNER. The agent's config-sync upsert (storeWireGuardInterface,
// cmd/gateway/websocket_wireguard_sync.go) re-writes a fixed set of columns from
// the agent's live view every ~40s. For a column the agent RE-DERIVES from its
// own runtime state, a DB-side write is overwritten on the next sync, the twin
// diffs again, the reconciler rewrites it, and the clone is redeployed forever.
//
// Synced (DB-owned -- the agent either never writes them, or only echoes back
// what the gateway rendered into the .conf, so they converge after one deploy):
//   - interface_role: the agent's upsert COALESCEs a non-empty stored role and
//     keeps it ("agent auto-detection is unreliable" -- its own comment).
//   - dns: a real .conf field. The gateway renders it, the agent parses it back
//     unchanged, so the value converges on the deploy this sync triggers.
//   - fw_mark, routing_table, enable_rotation, description,
//     overlay_routing_policy, obfuscation_enabled, obfuscation_config: not in the
//     agent's upsert at all (the AWG columns are explicitly excluded there).
//
// Deliberately NOT in this statement:
//   - interface_type, interface_mode: AGENT-DERIVED, and its upsert assigns both
//     unconditionally (interface_type = EXCLUDED.interface_type, interface_mode =
//     EXCLUDED.interface_mode). The agent recomputes them by heuristic from live
//     state -- determineInterfaceType() from listen_port/AllowedIPs shape, and
//     DetectMode() from the parsed .conf -- so NO gateway deploy can make a
//     DB-written value stick. Live proof: wgShield1 (source) is mode 'hybrid'
//     while its three clones wgShield2/wgShield3/wgShieldUS all derive 'server'.
//     Syncing it would rewrite three production shields every tick and lose the
//     race every time.
//   - mtu: a PER-HOST property. The path to each agent has its own PMTU, so the
//     correct clone value legitimately differs from the source's. Live proof:
//     wgShield2 is deliberately tuned to 1340 against a source of 1420. A
//     verbatim copy resets that tuning and redeploys a production interface.
//     Do not re-add it.
//   - pre_up/post_up/pre_down/post_down: they carry the SOURCE interface name
//     and subnet (iptables/ip rules). A verbatim copy points the clone's NAT at
//     the source's device. They go through SetInterfaceHooksIfChanged, which
//     takes already-remapped strings.
//   - autostart/systemd_enabled: reclaimed from the agent's systemd truth on
//     every snapshot, so a column-only copy loses the race and diffs forever.
//     They go through the set_interface_autostart command path.
//   - address, listen_port, agent_id, interface_name, country_code: identity /
//     re-homed. public_key, private_key_encrypted: secrets policy.
//     overlay_provider_interface_id: re-pointed at the clone's own agent.
func (r *WireGuardSQL) SyncInterfaceFieldsToClone(ctx context.Context, srcID, cloneID int) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces AS c SET
			interface_role         = s.interface_role,
			dns                    = s.dns,
			fw_mark                = s.fw_mark,
			routing_table          = s.routing_table,
			enable_rotation        = s.enable_rotation,
			description            = s.description,
			overlay_routing_policy = s.overlay_routing_policy,
			obfuscation_enabled    = s.obfuscation_enabled,
			obfuscation_config     = s.obfuscation_config,
			updated_at             = now()
		FROM wireguard_interfaces AS s
		WHERE c.id = $1 AND s.id = $2 AND (
			c.interface_role         IS DISTINCT FROM s.interface_role         OR
			c.dns                    IS DISTINCT FROM s.dns                    OR
			c.fw_mark                IS DISTINCT FROM s.fw_mark                OR
			c.routing_table          IS DISTINCT FROM s.routing_table          OR
			c.enable_rotation        IS DISTINCT FROM s.enable_rotation        OR
			c.description            IS DISTINCT FROM s.description            OR
			c.overlay_routing_policy IS DISTINCT FROM s.overlay_routing_policy OR
			c.obfuscation_enabled    IS DISTINCT FROM s.obfuscation_enabled    OR
			c.obfuscation_config     IS DISTINCT FROM s.obfuscation_config
		)`, cloneID, srcID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// GetInterfaceHookSourceRow returns (interface_name, address, pre_up, post_up,
// pre_down, post_down) — the input of the hook remap, read for BOTH sides of a
// twin: the source supplies the hook text, the clone supplies the name and
// subnet the text has to be rebased onto.
func (r *WireGuardSQL) GetInterfaceHookSourceRow(ctx context.Context, ifaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT interface_name, COALESCE(address, ''),
			COALESCE(pre_up, ''), COALESCE(post_up, ''),
			COALESCE(pre_down, ''), COALESCE(post_down, '')
		FROM wireguard_interfaces WHERE id = $1`, ifaceID)
}

// SetInterfaceHooksIfChanged writes the clone's four hook columns and reports
// whether anything actually changed.
//
// The arguments must ALREADY be remapped onto the clone's interface name and
// subnet — this method must never see the source's raw hooks, or the clone's
// iptables/ip rules would be installed for the source's device and network.
// The clone side is COALESCE'd so a NULL column and an empty remap do not read
// as a change (which would redeploy the clone once per tick).
func (r *WireGuardSQL) SetInterfaceHooksIfChanged(ctx context.Context, cloneID int, preUp, postUp, preDown, postDown string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces SET
			pre_up = $2, post_up = $3, pre_down = $4, post_down = $5,
			updated_at = now()
		WHERE id = $1 AND (
			COALESCE(pre_up, '')    IS DISTINCT FROM $2 OR
			COALESCE(post_up, '')   IS DISTINCT FROM $3 OR
			COALESCE(pre_down, '')  IS DISTINCT FROM $4 OR
			COALESCE(post_down, '') IS DISTINCT FROM $5
		)`, cloneID, preUp, postUp, preDown, postDown)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// GetInterfaceAutostartSyncRow returns (agent_id, interface_name,
// interface_role, autostart, systemd_enabled, obfuscation_enabled).
//
// obfuscation_enabled is projected because the agent needs it to pick the
// systemd unit template (wg-quick@ vs awg-quick@) — the clone's own flag, not
// the source's.
func (r *WireGuardSQL) GetInterfaceAutostartSyncRow(ctx context.Context, ifaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT agent_id, interface_name, COALESCE(interface_role, 'server'),
			COALESCE(autostart, false), COALESCE(systemd_enabled, false),
			obfuscation_enabled
		FROM wireguard_interfaces WHERE id = $1`, ifaceID)
}

// SetInterfaceAutostartState records the autostart intent together with the
// systemd truth it produced.
//
// Call this ONLY after the agent confirmed the systemctl enable/disable: the
// snapshot reconciler writes the agent-reported is-enabled state back onto both
// columns, so a value written without the agent having applied it is flipped
// back within one heartbeat and the twin reconciler would report changed=true
// forever.
func (r *WireGuardSQL) SetInterfaceAutostartState(ctx context.Context, ifaceID int, autostart, systemdEnabled bool) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces
		SET autostart = $2, systemd_enabled = $3, updated_at = now()
		WHERE id = $1`, ifaceID, autostart, systemdEnabled)
	return err
}

// SyncPeerRoutingRuleToClone reconciles the clone peer's peer_routing_rules row
// from the source peer's enabled rule. Upsert-only: when the source has NO
// enabled rule the clone's rule is LEFT ALONE (a routing-state reconciler must
// never delete by "absent from desired" — that broke production in v0.9.0.12).
//
// The exit bindings (routing_provider_peer_id, openvpn_exit_id,
// ipsec_overlay_exit_id) are interface-scoped IDs: the source's raw values name
// rows on the SOURCE agent and mean nothing on the clone's. They are therefore
// never copied — they are RE-MAPPED onto the clone's agent by NATURAL KEY
// (remapExitBindingsToCloneAgent) and only then written.
//
// An exit binding is SEEDED, never OVERWRITTEN. It is written only into a clone
// rule that currently has NO binding at all (all three columns NULL) — on INSERT
// (a brand-new rule), and on UPDATE (a rule that exists but is still unbound) —
// and only when the source's routing_policy is 'manual'. Once the clone carries
// a binding, this reconciler never touches it again.
//
// An earlier revision instead REWROTE the clone's binding on every UPDATE whenever
// routing_policy='manual', on the premise that "'manual' is the user's choice and
// thus the source's to dictate, while the auto policies are the clone optimizer's
// own results". That premise does not survive the live data, on three counts:
//
//  1. 'manual' is not evidence of a user's choice. routing_policy is DEFAULT
//     'manual' at the column level, so every rule inserted without an explicit
//     policy is 'manual'. Live: of 8 'manual' rules, 5 carry no pin whatsoever —
//     they are simply rules nobody set a policy on. "manual" is the absence of a
//     policy at least as often as it is a decision.
//
//  2. The pinned exit is not the same entity on the clone's agent. Exits are
//     per-agent rows, and re-mapping by natural key finds "the same provider
//     server as seen from the OTHER agent" — a different row with different,
//     independently measured properties. Live: provider public_key FOkC3pK…
//     exists on 4 agents; on agent-privycs-us it is 114 ms and is even named
//     US-AT-HOME, elsewhere it is 26 ms. Which exit is the right one to pin is a
//     question about the agent doing the pinning, and the answer legitimately
//     differs. The system already says so itself: the cross-agent peer clone/move
//     path (copyPeerRelatedData) deliberately does NOT carry the binding over —
//     "For cross-agent: routing_provider_peer_id = NULL (auto-select on connect)".
//
//  3. The binding of a 'manual' rule is rewritten AT RUNTIME, on the clone, by the
//     clone's own agent-scoped machinery. OverlayExitHealthRerouter selects
//     affected rules on `enabled AND <binding> IS NOT NULL` with NO filter on
//     routing_policy, fails a client over to a healthy exit on its OWN provider
//     interface, and leaves routing_policy alone — so a rerouted rule is still
//     'manual', now pointing somewhere else on purpose. Rewriting it back from the
//     source undoes the clone's failover, re-pinning it to an exit that is
//     unhealthy ON THE CLONE'S AGENT; the rerouter moves it off again on its next
//     pass, and the two writers flap forever. RowsAffected is non-zero on every
//     reconcile, so the twin redeploys the interface every ~40s. That is the storm
//     class that has taken this overlay down before.
//
// So a manual pin is an inherently PER-AGENT decision and a twin must not
// propagate it over the clone's own. The reconciler does not destroy hand-made
// routing state (the standing rule that v0.9.0.12 was written in blood for).
//
// Seeding an UNBOUND rule is the other half, and it is not the same act. A clone
// rule with routing_policy='manual' and no binding routes NOWHERE and nothing on
// the clone will ever fix it: the auto-repair that fills NULL exits
// (websocket_agent_request_handler) explicitly excludes manual rules
// (`AND prr.routing_policy != 'manual'`), and no optimizer claims a manual rule.
// Combined with the clone/move path above — which creates exactly this shape, a
// copied 'manual' policy with a NULLed binding — that is precisely how a cloned
// peer came up dead. Seeding fills that hole once, from the only place that knows
// which exit was meant, and then goes quiet: the seed condition requires the
// clone's bindings to be all-NULL, so the write that satisfies it also falsifies
// it. It converges in ONE write and can never flap, because the rerouter only ever
// moves a binding from one non-NULL exit to another and thus never re-opens the
// hole. Under the auto policies nothing is seeded either: the clone's optimizer
// owns those, and it fills a NULL binding on its own.
//
// An unresolvable binding (the clone's agent has no counterpart exit) is left NULL
// and warned about, on both paths. Writing the source's raw ID instead would point
// the clone at another agent's exit, and openvpn_exit_id has no foreign key to
// catch it — it would be silent, unreferenced corruption.
//
// ipsec_connection_id / openvpn_client_id (the rule's client side) and the
// round-robin runtime state are still not touched — they are owned by the
// routing engine and name rows that do not exist on the clone's agent.
//
// The DO UPDATE carries its own IS DISTINCT FROM guard so RowsAffected reflects
// a real change and a converged twin does not redeploy.
//
// The clone's existing rule is resolved by its PROTOCOL key (peer_id) first, and
// the INSERT then carries THAT rule's server_interface_id — never blindly the
// clone's own interface id. Reason (live data): the routing engine binds an
// overlay/shielded peer's rule to the agent's overlay PROVIDER interface
// (wgVPNProviders*), not to the peer's own client interface, and both shapes
// exist. An INSERT keyed on the clone interface id would therefore NOT conflict
// with a provider-bound rule: the arbiter misses, a SECOND enabled rule is
// created for the same peer (the partial unique index is per
// (server_interface_id, peer_id), so the duplicate is legal), readers pick one
// of the two nondeterministically, and routing_policy never reaches the rule the
// engine actually uses. Feeding the existing rule's own interface id into the
// arbiter makes the conflict fire on exactly that row, so the sync UPDATEs it in
// place and only INSERTs when the clone peer has no enabled rule at all.
//
// server_interface_id itself is never rewritten: which interface a rule hangs
// off is the routing engine's decision, not the twin reconciler's.
//
// If the clone peer carries MORE than one enabled rule (data left over from the
// duplicate-insert defect above), the NOT EXISTS guard makes this a no-op: a
// routing-state reconciler must not delete, and choosing one of two rules to
// update would be arbitrary. Such rows need a manual cleanup.
//
// exit_protocol is NEVER copied from the source -- the source's value is not even
// SELECTed. It is DERIVED, on the clone, from whichever exit binding this
// statement actually writes ON the clone, using the very precedence the routing
// engine's own authoritative read applies (GetPeerRoutingAssignmentRow):
//
//	routing_provider_peer_id IS NOT NULL -> 'wireguard'
//	openvpn_exit_id          IS NOT NULL -> 'openvpn'
//	neither                              -> NULL
//
// exit_protocol is a RESTATEMENT of the binding, not an independent setting: every
// selection writer stamps it as a consequence of the binding it just made
// (UpsertPeerRoutingRuleWGExit writes 'wireguard' next to routing_provider_peer_id
// and NULLs openvpn_exit_id; the OV variant does the mirror image). Copying it
// from the source while gating the BINDING behind routing_policy='manual' let the
// two drift apart: a non-manual clone rule declared exit_protocol='openvpn' while
// its real binding was a WireGuard exit its own optimizer had chosen. The declared
// protocol and the actual binding then disagree, and the declared one is a lie --
// the engine routes by the binding.
//
// Deriving it makes that disagreement unrepresentable, and costs nothing: it is
// written under EXACTLY the seed condition that writes the bindings, from exactly
// the bindings that condition writes, in the same statement. Wherever a binding is
// not written -- an already-bound clone, an auto policy, an unresolvable remap --
// exit_protocol is not written either, so it can never come to describe a binding
// that this statement did not make. A seeded rule with no resolvable binding gets
// exit_protocol NULL, which is precisely how the engine represents "no exit
// selected" and what the reads COALESCE over.
//
// The seed condition requires the clone's three binding columns to be all-NULL, so
// there is never a sibling binding to clear: at most one of them is written, and
// "which binding is set" stays an unambiguous question that exit_protocol restates.
//
// (exit_protocol's CHECK constraint admits only 'wireguard' and 'openvpn' -- there
// is no 'ipsec' value to pair with ipsec_overlay_exit_id, so a seeded IPSec-exit
// binding writes the binding and leaves exit_protocol NULL, which the derivation
// yields on its own.)
//
// peer_country_code is NOT copied at all. peer_routing_rules_selector_check
// enforces EXACTLY ONE selector per rule:
//
//	(peer_country_code, peer_id, openvpn_client_id, ipsec_connection_id)
//	-- exactly one NOT NULL
//
// A rule is peer-scoped or country-scoped, never both. This statement's rows are
// peer-scoped by construction (src is selected WHERE peer_id = $3, the INSERT
// binds peer_id), so a non-NULL peer_country_code alongside it is not merely a
// collision risk on idx_peer_routing_rules_unique_country -- it is a straight
// CHECK violation that would abort the whole upsert. It only ever evaluated to
// NULL because the same CHECK already forces peer_country_code NULL on the
// peer-scoped SOURCE row, so the column was pure dead weight that could do
// nothing but break the statement. Dropped from the SELECT, the INSERT, the DO
// UPDATE and the guard; country-scoped rules are a separate rule shape and are
// not this reconciler's business.
// cloneRuleExitSeedable is the ON CONFLICT DO UPDATE predicate that decides
// whether SyncPeerRoutingRuleToClone may write an exit binding onto an EXISTING
// clone rule. It is deliberately a SEED test, not a difference test:
//
//	source policy is 'manual'      -- nothing on the clone will ever bind this rule
//	AND a remapped binding resolved -- we actually have an exit on the clone's agent
//	AND the clone rule is UNBOUND   -- we are filling a hole, not overwriting a pin
//
// The last conjunct is what makes the reconciler storm-safe and non-destructive:
// the write that satisfies this predicate also falsifies it (the clone's bindings
// stop being all-NULL), so it fires at most once per rule and is a no-op forever
// after. It can never fight the health rerouter, which only ever moves a binding
// from one non-NULL exit to another and so never re-opens the hole.
//
// It doubles as the DO UPDATE's change-guard for the binding columns: when it
// holds, the clone's bindings are all NULL and EXCLUDED has at least one that is
// not, so the row provably changes and RowsAffected stays honest.
const cloneRuleExitSeedable = `
			EXCLUDED.routing_policy = 'manual'
			AND (EXCLUDED.routing_provider_peer_id IS NOT NULL
			  OR EXCLUDED.openvpn_exit_id IS NOT NULL
			  OR EXCLUDED.ipsec_overlay_exit_id IS NOT NULL)
			AND peer_routing_rules.routing_provider_peer_id IS NULL
			AND peer_routing_rules.openvpn_exit_id IS NULL
			AND peer_routing_rules.ipsec_overlay_exit_id IS NULL`

func (r *WireGuardSQL) SyncPeerRoutingRuleToClone(ctx context.Context, srcPeerID, clonePeerID, cloneInterfaceID int) (bool, error) {
	providerPeerID, openvpnExitID, ipsecExitID, err := r.remapExitBindingsToCloneAgent(ctx, srcPeerID, cloneInterfaceID)
	if err != nil {
		return false, err
	}

	res, err := r.db.ExecContext(ctx, `
		WITH src AS (
			SELECT routing_policy, round_robin_region, round_robin_interval_seconds,
				client_protocol, protocol_preference, priority
			FROM peer_routing_rules
			WHERE peer_id = $3 AND enabled = true
			ORDER BY id
			LIMIT 1
		), target AS (
			SELECT id, server_interface_id
			FROM peer_routing_rules
			WHERE peer_id = $2 AND enabled = true
			ORDER BY id
			LIMIT 1
		)
		INSERT INTO peer_routing_rules
			(server_interface_id, peer_id, routing_policy, round_robin_region,
			 round_robin_interval_seconds, client_protocol, exit_protocol,
			 protocol_preference, priority,
			 routing_provider_peer_id, openvpn_exit_id, ipsec_overlay_exit_id,
			 enabled, created_at, updated_at)
		SELECT COALESCE(t.server_interface_id, $1), $2, s.routing_policy, s.round_robin_region,
			s.round_robin_interval_seconds, s.client_protocol,
			CASE
				WHEN $4::bigint IS NOT NULL THEN 'wireguard'
				WHEN $5::bigint IS NOT NULL THEN 'openvpn'
				ELSE NULL
			END,
			s.protocol_preference, s.priority,
			$4, $5, $6,
			true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM src s LEFT JOIN target t ON true
		WHERE NOT EXISTS (
			SELECT 1 FROM peer_routing_rules c
			WHERE c.peer_id = $2 AND c.enabled = true
			  AND c.id IS DISTINCT FROM t.id
		)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET
			routing_policy               = EXCLUDED.routing_policy,
			round_robin_region           = EXCLUDED.round_robin_region,
			round_robin_interval_seconds = EXCLUDED.round_robin_interval_seconds,
			client_protocol              = EXCLUDED.client_protocol,
			protocol_preference          = EXCLUDED.protocol_preference,
			priority                     = EXCLUDED.priority,
			routing_provider_peer_id = CASE WHEN (`+cloneRuleExitSeedable+`)
				THEN EXCLUDED.routing_provider_peer_id
				ELSE peer_routing_rules.routing_provider_peer_id END,
			openvpn_exit_id = CASE WHEN (`+cloneRuleExitSeedable+`)
				THEN EXCLUDED.openvpn_exit_id
				ELSE peer_routing_rules.openvpn_exit_id END,
			ipsec_overlay_exit_id = CASE WHEN (`+cloneRuleExitSeedable+`)
				THEN EXCLUDED.ipsec_overlay_exit_id
				ELSE peer_routing_rules.ipsec_overlay_exit_id END,
			exit_protocol = CASE WHEN (`+cloneRuleExitSeedable+`)
				THEN EXCLUDED.exit_protocol
				ELSE peer_routing_rules.exit_protocol END,
			updated_at                   = CURRENT_TIMESTAMP
		WHERE
			peer_routing_rules.routing_policy               IS DISTINCT FROM EXCLUDED.routing_policy               OR
			peer_routing_rules.round_robin_region           IS DISTINCT FROM EXCLUDED.round_robin_region           OR
			peer_routing_rules.round_robin_interval_seconds IS DISTINCT FROM EXCLUDED.round_robin_interval_seconds OR
			peer_routing_rules.client_protocol              IS DISTINCT FROM EXCLUDED.client_protocol              OR
			peer_routing_rules.protocol_preference          IS DISTINCT FROM EXCLUDED.protocol_preference          OR
			peer_routing_rules.priority                     IS DISTINCT FROM EXCLUDED.priority                     OR
			(`+cloneRuleExitSeedable+`)`,
		cloneInterfaceID, clonePeerID, srcPeerID,
		providerPeerID, openvpnExitID, ipsecExitID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// remapExitBindingsToCloneAgent translates the SOURCE rule's exit bindings into
// the equivalent rows ON THE CLONE'S AGENT, by natural key. It returns NULLs
// when the source has no enabled rule, no binding, or the clone's agent has no
// counterpart.
//
// The IDs are interface-scoped, so copying them verbatim is never right:
//   - routing_provider_peer_id names a peer on the SOURCE agent's
//     overlay_providers interface. Its natural key is public_key — a provider
//     exit's public key identifies the PROVIDER's server, so the same key is
//     present on every agent that has that exit (verified against live data).
//   - openvpn_exit_id / ipsec_overlay_exit_id name rows whose agent is reached
//     through their interface_id. Their natural key is (exit_name, provider_id),
//     which is unique per agent.
//
// A miss is NOT an error: the clone's agent may legitimately not have that exit
// provisioned. It returns NULL and warns, because the alternative — writing the
// source's ID — points the clone at another agent's exit, and openvpn_exit_id
// has no foreign key to catch it.
func (r *WireGuardSQL) remapExitBindingsToCloneAgent(ctx context.Context, srcPeerID, cloneInterfaceID int) (providerPeerID, openvpnExitID, ipsecExitID sql.NullInt64, err error) {
	var srcHasProvider, srcHasOpenVPNExit, srcHasIPSecExit bool

	err = r.db.QueryRowContext(ctx, `
		WITH clone_agent AS (
			SELECT agent_id FROM wireguard_interfaces WHERE id = $2
		), src AS (
			SELECT routing_provider_peer_id, openvpn_exit_id, ipsec_overlay_exit_id
			FROM peer_routing_rules
			WHERE peer_id = $1 AND enabled = true
			ORDER BY id
			LIMIT 1
		)
		SELECT
			s.routing_provider_peer_id IS NOT NULL,
			(SELECT cp.id
			   FROM wireguard_peers sp
			   JOIN wireguard_peers cp ON cp.public_key = sp.public_key
			   JOIN wireguard_interfaces ci ON ci.id = cp.interface_id
			  WHERE sp.id = s.routing_provider_peer_id
			    AND ci.agent_id = (SELECT agent_id FROM clone_agent)
			    AND ci.interface_role = 'overlay_providers'
			  ORDER BY cp.id
			  LIMIT 1),
			s.openvpn_exit_id IS NOT NULL,
			(SELECT ce.id
			   FROM openvpn_overlay_exits se
			   JOIN openvpn_overlay_exits ce
			     ON ce.exit_name = se.exit_name AND ce.provider_id = se.provider_id
			   JOIN openvpn_interfaces coi ON coi.id = ce.interface_id
			  WHERE se.id = s.openvpn_exit_id
			    AND coi.agent_id = (SELECT agent_id FROM clone_agent)
			  ORDER BY ce.id
			  LIMIT 1),
			s.ipsec_overlay_exit_id IS NOT NULL,
			(SELECT ce.id
			   FROM ipsec_overlay_exits se
			   JOIN ipsec_overlay_exits ce
			     ON ce.exit_name = se.exit_name AND ce.provider_id = se.provider_id
			   JOIN ipsec_interfaces cii ON cii.id = ce.interface_id
			  WHERE se.id = s.ipsec_overlay_exit_id
			    AND cii.agent_id = (SELECT agent_id FROM clone_agent)
			  ORDER BY ce.id
			  LIMIT 1)
		FROM src s`, srcPeerID, cloneInterfaceID).Scan(
		&srcHasProvider, &providerPeerID,
		&srcHasOpenVPNExit, &openvpnExitID,
		&srcHasIPSecExit, &ipsecExitID)

	// No enabled source rule at all: nothing to bind. The upsert below is a
	// no-op in that case too (its src CTE is empty).
	if err == sql.ErrNoRows {
		return sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, nil
	}
	if err != nil {
		return sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, err
	}

	key := fmt.Sprintf("%d|%d|", srcPeerID, cloneInterfaceID)
	logTwinSyncMiss(key+"provider", srcHasProvider && !providerPeerID.Valid,
		"twin sync: source peer %d is bound to an overlay provider peer that has no counterpart (same public_key) on the clone interface %d's agent - leaving routing_provider_peer_id NULL", srcPeerID, cloneInterfaceID)
	logTwinSyncMiss(key+"openvpn", srcHasOpenVPNExit && !openvpnExitID.Valid,
		"twin sync: source peer %d is bound to an OpenVPN overlay exit that has no counterpart (same exit_name/provider_id) on the clone interface %d's agent - leaving openvpn_exit_id NULL", srcPeerID, cloneInterfaceID)
	logTwinSyncMiss(key+"ipsec", srcHasIPSecExit && !ipsecExitID.Valid,
		"twin sync: source peer %d is bound to an IPSec overlay exit that has no counterpart (same exit_name/provider_id) on the clone interface %d's agent - leaving ipsec_overlay_exit_id NULL", srcPeerID, cloneInterfaceID)

	return providerPeerID, openvpnExitID, ipsecExitID, nil
}

// SyncInterfacePoolAssignmentsToClone mirrors the source interface's exit-pool
// assignments onto the clone. pool_id is copied verbatim: exit_pools is a
// gateway-global table (no agent scope), which is what the interface-create path
// already relies on.
//
// The symmetric EXCEPT pre-check keeps a converged twin at zero writes; the
// per-side counters (total_traffic_bytes, selection_count, last_used_at) are
// telemetry and are neither compared nor copied.
func (r *WireGuardSQL) SyncInterfacePoolAssignmentsToClone(ctx context.Context, srcID, cloneID int) (bool, error) {
	var differs bool
	if err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			(SELECT pool_id, priority, weight, traffic_percent, enabled,
				match_source_nets, match_dest_nets, match_protocols, match_description
			   FROM interface_pool_assignments
			  WHERE interface_id = $1 AND interface_vpn_type = 'wireguard'
			 EXCEPT
			 SELECT pool_id, priority, weight, traffic_percent, enabled,
				match_source_nets, match_dest_nets, match_protocols, match_description
			   FROM interface_pool_assignments
			  WHERE interface_id = $2 AND interface_vpn_type = 'wireguard')
			UNION ALL
			(SELECT pool_id, priority, weight, traffic_percent, enabled,
				match_source_nets, match_dest_nets, match_protocols, match_description
			   FROM interface_pool_assignments
			  WHERE interface_id = $2 AND interface_vpn_type = 'wireguard'
			 EXCEPT
			 SELECT pool_id, priority, weight, traffic_percent, enabled,
				match_source_nets, match_dest_nets, match_protocols, match_description
			   FROM interface_pool_assignments
			  WHERE interface_id = $1 AND interface_vpn_type = 'wireguard')
		)`, srcID, cloneID).Scan(&differs); err != nil {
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
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM interface_pool_assignments
		WHERE interface_id = $1 AND interface_vpn_type = 'wireguard'`, cloneID); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO interface_pool_assignments
			(interface_id, interface_vpn_type, pool_id, priority, weight,
			 traffic_percent, enabled, match_source_nets, match_dest_nets,
			 match_protocols, match_description, created_at, updated_at)
		SELECT $1, 'wireguard', pool_id, priority, weight,
			traffic_percent, enabled, match_source_nets, match_dest_nets,
			match_protocols, match_description, now(), now()
		FROM interface_pool_assignments
		WHERE interface_id = $2 AND interface_vpn_type = 'wireguard'`, cloneID, srcID); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// ProviderExitEndpointsRows lists every overlay provider exit with its
// endpoint and stored geo country, for the exit geo refresher.
func (r *WireGuardSQL) ProviderExitEndpointsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.id, COALESCE(p.endpoint, ''), COALESCE(TRIM(p.geo_country_code), '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.interface_role = 'overlay_providers'
		  AND p.pending_deletion = false
		  AND COALESCE(p.endpoint, '') <> ''`)
}

// SetPeerGeoCountry stores the geolocated country of a peer's endpoint.
func (r *WireGuardSQL) SetPeerGeoCountry(ctx context.Context, peerID int, countryCode string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET geo_country_code = $1, geo_updated_at = NOW()
		WHERE id = $2`, countryCode, peerID)
	return err
}

// OverlayExitServerAddressesRows lists OpenVPN and IPsec exits with their
// server address and stored geo country, for the exit geo refresher. kind is
// "openvpn" or "ipsec".
func (r *WireGuardSQL) OverlayExitServerAddressesRows(ctx context.Context, kind string) (*sql.Rows, error) {
	table := "openvpn_overlay_exits"
	if kind == "ipsec" {
		table = "ipsec_overlay_exits"
	}
	// #nosec G202 -- table is one of two constants above, values are bound
	return r.db.QueryContext(ctx, `
		SELECT id, COALESCE(NULLIF(TRIM(server_ip::text), ''), server_hostname, ''), COALESCE(TRIM(geo_country_code), '')
		FROM `+table+`
		WHERE COALESCE(NULLIF(TRIM(server_ip::text), ''), server_hostname, '') <> ''`)
}

// SetOverlayExitGeoCountry stores the geolocated country of an OpenVPN or
// IPsec exit.
func (r *WireGuardSQL) SetOverlayExitGeoCountry(ctx context.Context, kind string, exitID int, countryCode string) error {
	table := "openvpn_overlay_exits"
	if kind == "ipsec" {
		table = "ipsec_overlay_exits"
	}
	// #nosec G202 -- table is one of two constants above, values are bound
	_, err := r.db.ExecContext(ctx, `UPDATE `+table+` SET geo_country_code = $1, geo_updated_at = NOW() WHERE id = $2`, countryCode, exitID)
	return err
}

// WireGuardCustomHooks are the operator's own hook commands of an interface.
type WireGuardCustomHooks struct {
	PostUp, PreDown, PostDown string
}

// isUndefinedColumn reports a Postgres "column does not exist" (42703): the
// custom_* columns arrive with a migration the operator runs, and the gateway
// must keep working (without custom hooks) until it has run.
func isUndefinedColumn(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "42703"
}

// GetInterfaceCustomHooks returns the stored custom hooks of interface id
// (empty when none, or when the migration has not run yet).
func (r *WireGuardSQL) GetInterfaceCustomHooks(ctx context.Context, id interface{}) (WireGuardCustomHooks, error) {
	var h WireGuardCustomHooks
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(custom_post_up, ''), COALESCE(custom_pre_down, ''), COALESCE(custom_post_down, '')
		FROM wireguard_interfaces WHERE id = $1`, id).Scan(&h.PostUp, &h.PreDown, &h.PostDown)
	if err != nil && (isUndefinedColumn(err) || errors.Is(err, sql.ErrNoRows)) {
		return WireGuardCustomHooks{}, nil
	}
	return h, err
}

// SetInterfaceCustomHooks stores the custom hooks of interface id. Returns
// (false, nil) when the migration adding the columns has not run yet.
func (r *WireGuardSQL) SetInterfaceCustomHooks(ctx context.Context, id interface{}, h WireGuardCustomHooks) (bool, error) {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces
		SET custom_post_up = NULLIF($2, ''), custom_pre_down = NULLIF($3, ''), custom_post_down = NULLIF($4, '')
		WHERE id = $1`, id, h.PostUp, h.PreDown, h.PostDown)
	if isUndefinedColumn(err) {
		return false, nil
	}
	return err == nil, err
}

// SetInterfaceCustomHooksByName is SetInterfaceCustomHooks for a new
// interface addressed by agent and name.
func (r *WireGuardSQL) SetInterfaceCustomHooksByName(ctx context.Context, agentID, name string, h WireGuardCustomHooks) (bool, error) {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces
		SET custom_post_up = NULLIF($3, ''), custom_pre_down = NULLIF($4, ''), custom_post_down = NULLIF($5, '')
		WHERE agent_id = $1 AND interface_name = $2`, agentID, name, h.PostUp, h.PreDown, h.PostDown)
	if isUndefinedColumn(err) {
		return false, nil
	}
	return err == nil, err
}
