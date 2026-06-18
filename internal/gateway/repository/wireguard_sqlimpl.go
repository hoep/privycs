package repository

import (
	"context"
	"database/sql"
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
		  AND UPPER(COALESCE(p.provider_country_code, p.country_code)) = $2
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
		SELECT p.peer_name, COALESCE(p.provider_country_code, p.country_code) as country,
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

// InsertPeerBypassNetwork migrated from
// cmd/gateway/overlay_client_routing.go's AddPeerBypassNetwork (WG
// branch). SQL preserved verbatim including the partial-unique
// conflict target with WHERE peer_id IS NOT NULL.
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
// UpdateRoutingRule (WG branch). SQL preserved verbatim including
// the partial-unique conflict target with peer_id IS NOT NULL.
// Sister of the OV variant UpsertClientCrossProtocolRoutingRule.
func (r *WireGuardSQL) UpsertPeerCrossProtocolRoutingRule(ctx context.Context, peerID int, wgExitID, ovpnExitID *int, policy, protocolPref string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (
			peer_id, routing_provider_peer_id, openvpn_exit_id,
			routing_policy, protocol_preference, client_protocol, enabled, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, 'wireguard', true, NOW(), NOW())
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = TRUE
		DO UPDATE SET
			routing_provider_peer_id = EXCLUDED.routing_provider_peer_id,
			openvpn_exit_id = EXCLUDED.openvpn_exit_id,
			routing_policy = EXCLUDED.routing_policy,
			protocol_preference = EXCLUDED.protocol_preference,
			updated_at = NOW()
	`, peerID, wgExitID, ovpnExitID, policy, protocolPref)
	return err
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
func (r *WireGuardSQL) HealthyOverlayProviderPeerByCountryRow(ctx context.Context, agentID, countryCode string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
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
		  AND COALESCE(p.provider_country_code, p.country_code) = $2
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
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
// post-IP-detection metadata UPDATE. SQL preserved verbatim
// including the COALESCE(NULLIF($1,”), col) pattern that protects
// existing values when the caller passes a blank string.
func (r *WireGuardSQL) UpdatePeerEnrollmentMetadata(ctx context.Context, clientIP, serverNetworks string, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET connected_ip = COALESCE(NULLIF($1, ''), connected_ip),
		    last_seen_ip = COALESCE(NULLIF($1, ''), last_seen_ip),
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
// peer-INSERT. SQL preserved verbatim including the 18-col binding
// list and dual CURRENT_TIMESTAMP stamps.
func (r *WireGuardSQL) InsertWireGuardClonePeerRow(ctx context.Context, interfaceID int, publicKey, peerName, privateKeyEncrypted, presharedKeyEncrypted, encryptionMethod, endpoint, allowedIPs string, persistentKeepalive int, peerType, userID interface{}, countryCode, wgInterfaceIP, peerNetworks, serverNetworks, networkNamespace string, overlayAutostart bool, obfuscationOverrides interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers
			(interface_id, public_key, peer_name, private_key_encrypted, preshared_key_encrypted,
			 encryption_method, endpoint, allowed_ips, persistent_keepalive,
			 peer_type, user_id, country_code, wg_interface_ip, peer_networks, server_networks,
			 network_namespace, overlay_autostart, obfuscation_overrides, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id`,
		interfaceID, publicKey, peerName, privateKeyEncrypted, presharedKeyEncrypted,
		encryptionMethod, endpoint, allowedIPs, persistentKeepalive,
		peerType, userID, countryCode, wgInterfaceIP, peerNetworks, serverNetworks,
		networkNamespace, overlayAutostart, obfuscationOverrides)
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
			p.obfuscation_overrides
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

// CopyPeerBypassNetworksToClone migrated from
// cmd/gateway/peer_clone_move_service.go's copyPeerRelatedData
// bypass-networks copy. SQL preserved verbatim including the
// (peer_id, network) ON CONFLICT DO NOTHING guard.
func (r *WireGuardSQL) CopyPeerBypassNetworksToClone(ctx context.Context, newPeerID, srcPeerID int) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks (peer_id, network, description, enabled, priority, created_at, updated_at)
		SELECT $1, network, description, enabled, priority, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_bypass_networks WHERE peer_id = $2
		ON CONFLICT (peer_id, network) DO NOTHING`,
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
// credentials copy. SQL preserved verbatim including the
// INSERT...SELECT pattern that copies hostname/os/arch/enrolled_via
// columns from the source row with the fresh JWT secret bound from
// the caller.
func (r *WireGuardSQL) CopyConnectClientCredentials(ctx context.Context, newPeerID, srcPeerID int, newJWTSecret string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO connect_client_credentials (peer_id, jwt_secret, hostname, os, arch, enrolled_via, created_at, updated_at)
		SELECT $1, $3, hostname, os, arch, enrolled_via, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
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
// add-peer flow. Distinct from InsertPeerBypassNetwork: NO network_type
// column (enabled/priority literals only) and ON CONFLICT (peer_id,
// network) -- the add-peer path predates the network_type column. SQL
// preserved verbatim.
func (r *WireGuardSQL) InsertPeerBypassNetworkBasic(ctx context.Context, peerID int, network string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority) VALUES ($1, $2, true, 100)
		 ON CONFLICT (peer_id, network) DO NOTHING`,
		peerID, network)
	return err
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
		 overlay_provider_interface_id, COALESCE(overlay_routing_policy, '')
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
