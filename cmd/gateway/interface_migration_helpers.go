package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// Shared Helpers
// ============================================================================

func (ms *MigrationService) copyConnectCredentials(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
	// Build mapping from old peer IDs to new peer IDs using public_key match
	_, err := db.ExecContext(ctx, `
		INSERT INTO connect_client_credentials (peer_id, jwt_secret, hostname, os, arch, enrolled_via, is_revoked, created_at)
		SELECT new_peer.id, encode(gen_random_bytes(64), 'hex'), cc.hostname, cc.os, cc.arch, NULL, cc.is_revoked, CURRENT_TIMESTAMP
		FROM connect_client_credentials cc
		JOIN wireguard_peers old_peer ON cc.peer_id = old_peer.id
		JOIN wireguard_peers new_peer ON new_peer.public_key = old_peer.public_key AND new_peer.interface_id = $1
		WHERE old_peer.interface_id = $2`,
		targetInterfaceID, sourceInterfaceID)
	return err
}

func (ms *MigrationService) copyEnrollmentTokens(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	_, _ = db.ExecContext(ctx, `
		INSERT INTO connect_enrollment_tokens
			(token, label, interface_id, peer_type, tunnel_type, server_networks, dns_override,
			 expires_at, max_uses, use_count, is_revoked, created_by, created_at)
		SELECT encode(gen_random_bytes(32), 'hex'), label, $1, peer_type, tunnel_type, server_networks, dns_override,
			expires_at, max_uses, 0, false, created_by, CURRENT_TIMESTAMP
		FROM connect_enrollment_tokens WHERE interface_id = $2 AND is_revoked = false`,
		targetInterfaceID, sourceInterfaceID)
}

// copyPeerBypassNetworks copies bypass network rules for overlay_clients peers
// copyOpenVPNClientBypassNetworks mirrors copyPeerBypassNetworks for the
// OpenVPN side of the peer_bypass_networks table. The table is shared by
// WG (peer_id), OpenVPN (openvpn_client_id) and IPSec (its own
// ipsec_bypass_networks table); the WG helper below only handled
// peer_id. Without this OpenVPN twin clients had ZERO bypass/excluded
// networks after migration, the CCD updater computed an empty
// route-set, and the resulting tunnel had no redirect-gateway push —
// observable as "tunnel up, whatismyip = home IP" on the cloned
// powerhouse client. Join key is certificate_cn, the OpenVPN equivalent
// of WG's public_key (every cloned client carries the source cert
// verbatim by design, so the CN matches across agents).
func (ms *MigrationService) copyOpenVPNClientBypassNetworks(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks
			(openvpn_client_id, network, enabled, priority, network_type, created_at)
		SELECT new_client.id, pbn.network, pbn.enabled, pbn.priority, pbn.network_type,
			CURRENT_TIMESTAMP
		FROM peer_bypass_networks pbn
		JOIN openvpn_clients old_client ON pbn.openvpn_client_id = old_client.id
		JOIN openvpn_clients new_client ON new_client.certificate_cn = old_client.certificate_cn
			AND new_client.interface_id = $1
		WHERE old_client.interface_id = $2
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to copy OpenVPN client bypass networks: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d OpenVPN client bypass/excluded networks", affected)
	}
}

func (ms *MigrationService) copyPeerBypassNetworks(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority, network_type, created_at)
		SELECT new_peer.id, pbn.network, pbn.enabled, pbn.priority, pbn.network_type,
			CURRENT_TIMESTAMP
		FROM peer_bypass_networks pbn
		JOIN wireguard_peers old_peer ON pbn.peer_id = old_peer.id
		JOIN wireguard_peers new_peer ON new_peer.public_key = old_peer.public_key
			AND new_peer.interface_id = $1
		WHERE old_peer.interface_id = $2
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to copy bypass networks: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d peer bypass networks", affected)
	}
}

// copyInterfacePoolAssignmentsForType copies exit_pool assignments for the
// given source interface, filtered by protocol so a WG twin does not pull
// in an OpenVPN row that happened to share a numeric interface_id (the
// table is multi-protocol via interface_vpn_type). Calls from migrate*()
// pass 'wireguard' or 'openvpn'. IPSec is currently locked out by the
// table CHECK constraint and migrateIPSec deliberately does NOT call this
// helper — when the constraint is relaxed later, an 'ipsec' caller can be
// added without touching this helper.
func (ms *MigrationService) copyInterfacePoolAssignmentsForType(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int, vpnType string) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO interface_pool_assignments
			(interface_id, interface_vpn_type, pool_id, priority, weight,
			 traffic_percent, enabled, match_source_nets, match_dest_nets,
			 match_protocols, match_description, created_at, updated_at)
		SELECT $1, $3, pool_id, priority, weight,
			traffic_percent, enabled, match_source_nets, match_dest_nets,
			match_protocols, match_description, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM interface_pool_assignments
		WHERE interface_id = $2 AND interface_vpn_type = $3
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID, vpnType)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to copy %s pool assignments: %v", vpnType, err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d %s interface pool assignments", affected, vpnType)
	}
}

// reEncryptKeysForTargetAgent re-encrypts all private keys and preshared keys
// on the cloned interface from the source agent's encryption key to the target agent's key.
// This ensures the target agent can decrypt the keys for config generation and deployment.
// Without this step, keys remain encrypted with the source agent's key, causing decryption
// failures on the target agent.
func (ms *MigrationService) reEncryptKeysForTargetAgent(ctx context.Context, db *sql.DB, sourceAgentID, targetAgentID string, targetInterfaceID int) {
	km := ms.gateway.agentKeyManager

	// Re-encrypt interface private key
	var ifaceKeyEncrypted string
	err := db.QueryRowContext(ctx, `SELECT COALESCE(private_key_encrypted, '') FROM wireguard_interfaces WHERE id = $1`, targetInterfaceID).Scan(&ifaceKeyEncrypted)
	if err == nil && ifaceKeyEncrypted != "" {
		reEncrypted, err := km.ReEncryptForAgent(sourceAgentID, targetAgentID, ifaceKeyEncrypted)
		if err != nil {
			logger.Info("[MigrationService] WARNING: Failed to re-encrypt interface key for target agent %s: %v", targetAgentID, err)
		} else {
			_, _ = db.ExecContext(ctx, `UPDATE wireguard_interfaces SET private_key_encrypted = $1 WHERE id = $2`, reEncrypted, targetInterfaceID)
			logger.Info("[MigrationService] Re-encrypted interface private key for target agent %s", targetAgentID)
		}
	}

	// Re-encrypt peer keys (private_key_encrypted and preshared_key_encrypted)
	rows, err := db.QueryContext(ctx, `
		SELECT id, COALESCE(private_key_encrypted, ''), COALESCE(preshared_key_encrypted, '')
		FROM wireguard_peers WHERE interface_id = $1`, targetInterfaceID)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to query peers for key re-encryption: %v", err)
		return
	}
	defer rows.Close()

	reEncryptedCount := 0
	for rows.Next() {
		var peerID int
		var privKeyEnc, pskEnc string
		_ = rows.Scan(&peerID, &privKeyEnc, &pskEnc)

		var newPrivKey, newPSK string
		if privKeyEnc != "" {
			if re, err := km.ReEncryptForAgent(sourceAgentID, targetAgentID, privKeyEnc); err == nil {
				newPrivKey = re
			} else {
				logger.Info("[MigrationService] WARNING: Failed to re-encrypt private key for peer %d: %v", peerID, err)
			}
		}
		if pskEnc != "" {
			if re, err := km.ReEncryptForAgent(sourceAgentID, targetAgentID, pskEnc); err == nil {
				newPSK = re
			} else {
				logger.Info("[MigrationService] WARNING: Failed to re-encrypt PSK for peer %d: %v", peerID, err)
			}
		}

		if newPrivKey != "" || newPSK != "" {
			wgRepo := repository.NewWireGuardSQL(db)
			switch {
			case newPrivKey != "" && newPSK != "":
				_ = wgRepo.SetPeerEncryptedKeys(ctx, peerID, newPrivKey, newPSK)
			case newPrivKey != "":
				_ = wgRepo.SetPeerEncryptedPrivateKey(ctx, peerID, newPrivKey)
			default:
				_, _ = wgRepo.SetPeerEncryptedPresharedKey(ctx, peerID, newPSK)
			}
			reEncryptedCount++
		}
	}

	logger.Info("[MigrationService] Re-encrypted keys for %d peers on interface %d (source=%s, target=%s)", reEncryptedCount, targetInterfaceID, sourceAgentID, targetAgentID)
}

// remapClientRoutingRules copies routing rules for migrated overlay_clients peers
// Maps old client peer IDs to new peer IDs via public_key match.
// For cross-agent clones, routing_provider_peer_id is set to NULL because the exit peers
// on the source agent have different IDs than exits on the target agent.
// The GEO/latency optimizer will auto-select the correct exit on first client connect.
func (ms *MigrationService) remapClientRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	// Detect if this is a cross-agent clone (source and target on different agents)
	wgRepo := repository.NewWireGuardSQL(db)
	sourceAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, sourceInterfaceID)
	targetAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, targetInterfaceID)
	isCrossAgent := sourceAgentID != targetAgentID

	if isCrossAgent {
		logger.Info("[MigrationService] Cross-agent clone detected (%s -> %s): routing_provider_peer_id will be set to NULL (auto-select on connect)", sourceAgentID, targetAgentID)
	}

	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, peer_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 openvpn_exit_id, ipsec_overlay_exit_id, protocol_preference,
			 enabled, created_at, updated_at)
		SELECT $1, new_client.id,
			CASE WHEN $3 THEN NULL ELSE prr.routing_provider_peer_id END,
			prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'wireguard'), COALESCE(prr.exit_protocol, 'wireguard'),
			CASE WHEN $3 THEN NULL ELSE prr.openvpn_exit_id END,
			CASE WHEN $3 THEN NULL ELSE prr.ipsec_overlay_exit_id END,
			COALESCE(prr.protocol_preference, 'any'),
			prr.enabled, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_routing_rules prr
		JOIN wireguard_peers old_client ON prr.peer_id = old_client.id
		JOIN wireguard_peers new_client ON new_client.public_key = old_client.public_key
			AND new_client.interface_id = $1
		WHERE old_client.interface_id = $2
			AND prr.enabled = true
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID, isCrossAgent)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to remap client routing rules: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Remapped %d client-side routing rules (cross-agent=%v)", affected, isCrossAgent)
	}
}

// remapOpenVPNClientRoutingRules copies routing rules for migrated OpenVPN overlay_clients
// Maps old openvpn_client_id to new client IDs via certificate_cn match.
// For cross-agent clones, routing_provider_peer_id is set to NULL (auto-select on connect).
func (ms *MigrationService) remapOpenVPNClientRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	// Detect cross-agent clone
	wgRepo := repository.NewWireGuardSQL(db)
	sourceAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, sourceInterfaceID)
	targetAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, targetInterfaceID)
	isCrossAgent := sourceAgentID != targetAgentID

	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, openvpn_client_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 openvpn_exit_id, ipsec_overlay_exit_id, protocol_preference,
			 enabled, created_at, updated_at)
		SELECT $1, new_client.id,
			CASE WHEN $3 THEN NULL ELSE prr.routing_provider_peer_id END,
			prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'openvpn'), COALESCE(prr.exit_protocol, 'wireguard'),
			CASE WHEN $3 THEN NULL ELSE prr.openvpn_exit_id END,
			CASE WHEN $3 THEN NULL ELSE prr.ipsec_overlay_exit_id END,
			COALESCE(prr.protocol_preference, 'any'),
			prr.enabled, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_routing_rules prr
		JOIN openvpn_clients old_client ON prr.openvpn_client_id = old_client.id
		JOIN openvpn_clients new_client ON new_client.certificate_cn = old_client.certificate_cn
			AND new_client.interface_id = $1
		WHERE old_client.interface_id = $2
			AND prr.enabled = true
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID, isCrossAgent)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to remap OpenVPN client routing rules: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Remapped %d OpenVPN client routing rules (cross-agent=%v)", affected, isCrossAgent)
	}
}

func (ms *MigrationService) copyOverlayProviders(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int, rb *rollbackInfo) {
	rows, err := db.QueryContext(ctx, `
		INSERT INTO wireguard_peers
			(interface_id, peer_name, provider_country_code, provider_city,
			 endpoint, public_key, preshared_key_encrypted, allowed_ips, persistent_keepalive,
			 private_key_encrypted, wg_interface_ip, network_namespace,
			 is_active, pending_deletion, created_at, updated_at)
		SELECT $1, peer_name, provider_country_code, provider_city,
			endpoint, public_key, preshared_key_encrypted, allowed_ips, persistent_keepalive,
			private_key_encrypted, wg_interface_ip, network_namespace,
			false, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM wireguard_peers WHERE interface_id = $2 AND pending_deletion = false
		RETURNING id`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to copy overlay providers: %v", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		_ = rows.Scan(&id)
		rb.CreatedProviderIDs = append(rb.CreatedProviderIDs, id)
	}
}

// remapPeerRoutingRules creates new routing rules pointing to the cloned provider peers.
// For each existing routing rule that uses a provider peer from the source interface,
// create a copy that points to the matching new provider peer (matched by public_key)
// on the target interface. The client peer_id stays the same (clients are on another interface).
func (ms *MigrationService) remapPeerRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) (int, error) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, peer_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 enabled, created_at, updated_at)
		SELECT $1, prr.peer_id, new_prov.id, prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'wireguard'), COALESCE(prr.exit_protocol, 'wireguard'),
			prr.enabled, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_routing_rules prr
		JOIN wireguard_peers old_prov ON prr.routing_provider_peer_id = old_prov.id
		JOIN wireguard_peers new_prov ON new_prov.public_key = old_prov.public_key
			AND new_prov.interface_id = $1
		WHERE old_prov.interface_id = $2
			AND prr.enabled = true
			AND prr.peer_id IS NOT NULL`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		return 0, err
	}
	affected, _ := result.RowsAffected()
	return int(affected), nil
}

// remapClonedPeerSubnets rewrites the freshly-copied peers' allowed_ips
// and wg_interface_ip from the SOURCE interface's subnet to the TARGET
// interface's subnet (clone-with-address-override). It MUST run after
// the peers have been copied onto targetInterfaceID: the UPDATEs are
// keyed by interface_id, so the historical pre-copy placement matched
// zero rows and left clones stranded in the source subnet. Host octet /
// IPv6 suffix are preserved; the REPLACE transform mirrors the original
// inline logic byte-for-byte. No-op when the subnets already match.
func (ms *MigrationService) remapClonedPeerSubnets(ctx context.Context, db *sql.DB, srcInterfaceID, targetInterfaceID int) {
	wgRepo := repository.NewWireGuardSQL(db)
	srcAddrRaw, _ := wgRepo.GetInterfaceAddress(ctx, srcInterfaceID)
	newAddrRaw, _ := wgRepo.GetInterfaceAddress(ctx, targetInterfaceID)
	if !srcAddrRaw.Valid || !newAddrRaw.Valid {
		return
	}
	srcAddresses := strings.Split(srcAddrRaw.String, ",")
	newAddresses := strings.Split(newAddrRaw.String, ",")

	// Remap IPv4 subnet (host octet preserved via prefix REPLACE)
	if len(srcAddresses) > 0 && len(newAddresses) > 0 {
		oldSubnet := services.ExtractSubnetPrefix(strings.TrimSpace(srcAddresses[0]))
		newSubnet := services.ExtractSubnetPrefix(strings.TrimSpace(newAddresses[0]))
		if oldSubnet != "" && newSubnet != "" && oldSubnet != newSubnet {
			_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET allowed_ips = REPLACE(allowed_ips, $1, $2), updated_at = CURRENT_TIMESTAMP WHERE interface_id = $3`,
				oldSubnet, newSubnet, targetInterfaceID)
			_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET wg_interface_ip = REPLACE(wg_interface_ip, $1, $2), updated_at = CURRENT_TIMESTAMP WHERE interface_id = $3 AND wg_interface_ip IS NOT NULL AND wg_interface_ip != ''`,
				oldSubnet, newSubnet, targetInterfaceID)
			logger.Info("[MigrationService] Phase 2b: remapped IPv4 peer AllowedIPs + wg_interface_ip: %s* -> %s*", oldSubnet, newSubnet)
		}
	}

	// Remap IPv6 prefix (host suffix preserved via prefix REPLACE)
	var oldIPv6Prefix, newIPv6Prefix string
	for _, addr := range srcAddresses {
		if strings.Contains(strings.TrimSpace(addr), ":") {
			oldIPv6Prefix = services.ExtractIPv6Prefix(strings.TrimSpace(addr))
			break
		}
	}
	for _, addr := range newAddresses {
		if strings.Contains(strings.TrimSpace(addr), ":") {
			newIPv6Prefix = services.ExtractIPv6Prefix(strings.TrimSpace(addr))
			break
		}
	}
	if oldIPv6Prefix != "" && newIPv6Prefix != "" && oldIPv6Prefix != newIPv6Prefix {
		_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET allowed_ips = REPLACE(allowed_ips, $1, $2), updated_at = CURRENT_TIMESTAMP WHERE interface_id = $3`,
			oldIPv6Prefix, newIPv6Prefix, targetInterfaceID)
		logger.Info("[MigrationService] Phase 2b: remapped IPv6 peer AllowedIPs: %s* -> %s*", oldIPv6Prefix, newIPv6Prefix)
	}
}

// prefixReplace re-homes one address column in place: every value under
// idCol=idVal has the subnet prefix oldP swapped for newP, preserving
// the host part (10.8.0.5 -> 10.101.114.5). The column is read and
// written via ::text so it works for text, cidr and inet columns;
// castType ("cidr" / "inet" / "" for text-like) casts the REPLACE
// result back to the column's type — Postgres rejects a bare text
// expression assigned to a cidr/inet column. No-op when either prefix
// is empty or they match. table/column/idCol/castType are fixed caller
// literals — no injection surface.
func prefixReplace(ctx context.Context, db *sql.DB, table, column, idCol string, idVal int, oldP, newP, castType string) {
	if oldP == "" || newP == "" || oldP == newP {
		return
	}
	expr := fmt.Sprintf("REPLACE(%s::text, $1, $2)", column)
	if castType != "" {
		expr += "::" + castType
	}
	_, _ = db.ExecContext(ctx, fmt.Sprintf(
		"UPDATE %s SET %s = %s WHERE %s = $3 AND %s IS NOT NULL AND %s::text <> ''",
		table, column, expr, idCol, column, column), oldP, newP, idVal)
}

// rehomeOpenVPNClone re-homes a freshly-cloned OpenVPN interface and its
// clients onto the caller's AddressOverride / IPv6AddressOverride. Prior
// to this the clone kept the SOURCE subnet and client IPs verbatim —
// only the WireGuard migrate path re-homed. No-op without an override.
func (ms *MigrationService) rehomeOpenVPNClone(ctx context.Context, db *sql.DB, req MigrationRequest, targetInterfaceID int) {
	var srcV4, srcV6 sql.NullString
	_ = db.QueryRowContext(ctx,
		"SELECT COALESCE(server_network,''), COALESCE(server_network_ipv6,'') FROM openvpn_interfaces WHERE id = $1",
		req.InterfaceID).Scan(&srcV4, &srcV6)

	if req.AddressOverride != "" {
		oldP, newP := services.ExtractSubnetPrefix(srcV4.String), services.ExtractSubnetPrefix(req.AddressOverride)
		prefixReplace(ctx, db, "openvpn_interfaces", "server_network", "id", targetInterfaceID, oldP, newP, "")
		prefixReplace(ctx, db, "openvpn_clients", "assigned_ip", "interface_id", targetInterfaceID, oldP, newP, "inet")
		prefixReplace(ctx, db, "openvpn_clients", "ccd_config", "interface_id", targetInterfaceID, oldP, newP, "")
		logger.Info("[MigrationService] OpenVPN clone %d: re-homed IPv4 %s* -> %s*", targetInterfaceID, oldP, newP)
	}
	if req.IPv6AddressOverride != "" {
		oldP, newP := services.ExtractIPv6Prefix(srcV6.String), services.ExtractIPv6Prefix(req.IPv6AddressOverride)
		prefixReplace(ctx, db, "openvpn_interfaces", "server_network_ipv6", "id", targetInterfaceID, oldP, newP, "")
		prefixReplace(ctx, db, "openvpn_clients", "assigned_ip_ipv6", "interface_id", targetInterfaceID, oldP, newP, "inet")
		prefixReplace(ctx, db, "openvpn_clients", "ccd_config", "interface_id", targetInterfaceID, oldP, newP, "")
		logger.Info("[MigrationService] OpenVPN clone %d: re-homed IPv6 %s* -> %s*", targetInterfaceID, oldP, newP)
	}
}

// resolveTwinOverlayProvider picks the overlay-provider interface id the
// cloned interface should reference on the target agent. The bulk INSERT
// in each migrateXxx() copies the source's overlay_provider_interface_id
// verbatim, which after a cross-agent twin leaves a dangling reference
// to a row that lives on the *source* agent: traffic on the clone tries
// to route via an exit pool that does not exist on its host -> tunnel
// stays up but no packets find an egress (observed as
// "whatismyip shows home IP" on ovnShield2 / ipsShield2).
//
// Priority of resolution:
//
//  1. Explicit user override -- req.TargetOverlayProviderID set in the
//     migration request from the UI's twin-dialog.
//  2. Auto-match -- look on the target agent for an interface with
//     interface_role='overlay_providers' and a matching protocol family.
//     If exactly one exists, use it; if many exist, refuse to guess.
//  3. None -- source has no overlay-provider at all (regular non-overlay
//     interface). No remap needed.
//
// Returns (resolvedID, decision). The decision string is reflected in
// the migration log so the operator can see how the choice was made,
// and in the future surfaced in the preview-API for the UI.
//
// decision values:
//   - "explicit"      operator-set in the request
//   - "auto-matched"  exactly one candidate on target agent
//   - "none-needed"   source has no overlay-provider
//   - "no-match"      source has one, but target agent has none of that
//     protocol -- target_interface.overlay_provider_id
//     must be set to NULL by the caller
//   - "ambiguous"     target agent has multiple candidates -- caller
//     should NULL the column and emit an operator hint
//   - "query-error"   DB error reading source or target lists
func (ms *MigrationService) resolveTwinOverlayProvider(
	ctx context.Context, db *sql.DB,
	sourceTable string,
	sourceInterfaceID int,
	targetAgentID string,
	userOverride int,
) (resolvedID int, decision string) {
	if userOverride > 0 {
		return userOverride, "explicit"
	}

	var srcProviderID sql.NullInt64
	var srcProviderVPNType sql.NullString
	// wireguard_interfaces has NO overlay_provider_vpn_type column (only
	// openvpn_interfaces / ipsec_interfaces do). Selecting it from the WG table
	// fails the whole query -> "query-error" -> NULL, which silently broke the
	// provider auto-detect for EVERY WireGuard/AmneziaWG shield twin. A WG/AWG
	// shield's provider always lives in wireguard_interfaces, so the type is
	// implicit; select only the column that exists for that table.
	if sourceTable == "wireguard_interfaces" {
		if err := db.QueryRowContext(ctx,
			"SELECT overlay_provider_interface_id FROM wireguard_interfaces WHERE id = $1",
			sourceInterfaceID).Scan(&srcProviderID); err != nil {
			return 0, "query-error"
		}
	} else if err := db.QueryRowContext(ctx,
		"SELECT overlay_provider_interface_id, overlay_provider_vpn_type FROM "+sourceTable+" WHERE id = $1",
		sourceInterfaceID).Scan(&srcProviderID, &srcProviderVPNType); err != nil {
		return 0, "query-error"
	}
	if !srcProviderID.Valid || srcProviderID.Int64 == 0 {
		return 0, "none-needed"
	}

	providerVPNType := ""
	if srcProviderVPNType.Valid {
		providerVPNType = strings.ToLower(strings.TrimSpace(srcProviderVPNType.String))
	}

	// Map vpn_type -> provider-side interface table.
	// "amneziawg" lives in wireguard_interfaces.
	var providerTable string
	switch providerVPNType {
	case "wireguard", "amneziawg", "":
		providerTable = "wireguard_interfaces"
	case "openvpn":
		providerTable = "openvpn_interfaces"
	case "ipsec":
		providerTable = "ipsec_interfaces"
	default:
		providerTable = "wireguard_interfaces"
	}

	// #nosec G202 -- providerTable is one of three internal constants
	// ("wireguard_interfaces"/"openvpn_interfaces"/"ipsec_interfaces"),
	// not user input
	rows, err := db.QueryContext(ctx,
		"SELECT id FROM "+providerTable+
			" WHERE agent_id = $1 AND interface_role = 'overlay_providers' ORDER BY id",
		targetAgentID)
	if err != nil {
		return 0, "query-error"
	}
	defer rows.Close()
	var matches []int
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			matches = append(matches, id)
		}
	}
	switch len(matches) {
	case 0:
		return 0, "no-match"
	case 1:
		return matches[0], "auto-matched"
	default:
		return 0, "ambiguous"
	}
}

// applyTwinOverlayProvider runs the heuristic and writes the result onto
// the cloned interface row. Centralised so all three migrateXxx() paths
// log the same decision/outcome and never leave a cross-agent dangling
// reference behind.
func (ms *MigrationService) applyTwinOverlayProvider(
	ctx context.Context, db *sql.DB,
	sourceTable string,
	sourceInterfaceID int,
	targetTable string,
	targetInterfaceID int,
	targetAgentID string,
	userOverride int,
) {
	resolvedID, decision := ms.resolveTwinOverlayProvider(
		ctx, db, sourceTable, sourceInterfaceID, targetAgentID, userOverride)

	switch decision {
	case "explicit", "auto-matched":
		// #nosec G202 -- targetTable is one of three internal constants, not user input
		_, _ = db.ExecContext(ctx,
			"UPDATE "+targetTable+" SET overlay_provider_interface_id = $1 WHERE id = $2",
			resolvedID, targetInterfaceID)
		logger.Info("[MigrationService] overlay_provider for cloned %s id=%d -> %d (%s)",
			targetTable, targetInterfaceID, resolvedID, decision)
	case "none-needed":
		// Source had no provider; nothing to do (verbatim copy already
		// carried NULL/0).
	case "no-match", "ambiguous", "query-error":
		// Refuse to keep the cross-agent ref the bulk INSERT copied;
		// NULL it out so the operator gets a clean dangling-free row
		// and can pick a provider via the UI before re-deploying.
		// #nosec G202 -- targetTable is one of three internal constants, not user input
		_, _ = db.ExecContext(ctx,
			"UPDATE "+targetTable+" SET overlay_provider_interface_id = NULL WHERE id = $1",
			targetInterfaceID)
		logger.Warning("[MigrationService] overlay_provider for cloned %s id=%d -> NULL (%s on agent %s; operator must set manually)",
			targetTable, targetInterfaceID, decision, targetAgentID)
	}
}
