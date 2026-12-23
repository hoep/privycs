package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"regexp"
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

func (ms *MigrationService) copyEnrollmentTokens(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO connect_enrollment_tokens
			(token, label, interface_id, peer_type, tunnel_type, server_networks, dns_override,
			 expires_at, max_uses, use_count, is_revoked, created_by, created_at)
		SELECT 'sha256:' || encode(sha256(gen_random_bytes(32)), 'hex'), label, $1, peer_type, tunnel_type, server_networks, dns_override,
			expires_at, max_uses, 0, false, created_by, CURRENT_TIMESTAMP
		FROM connect_enrollment_tokens WHERE interface_id = $2 AND is_revoked = false`,
		targetInterfaceID, sourceInterfaceID)
	return err
}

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
func (ms *MigrationService) copyOpenVPNClientBypassNetworks(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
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
		return err
	}
	if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d OpenVPN client bypass/excluded networks", affected)
	}
	return nil
}

// copyPeerBypassNetworks copies the bypass/excluded networks of every migrated
// overlay_clients peer onto its clone (matched by public_key).
//
// network_type is carried: without it an "excluded" network would silently become
// a "bypass" one via the column default. The ON CONFLICT is arbiter-less on
// purpose — the only valid arbiter is the PARTIAL unique index
// (peer_id, network, network_type) WHERE peer_id IS NOT NULL; the old
// (peer_id, network) constraint was dropped by migration 103_excluded_networks and
// naming it makes Postgres reject the statement outright.
func (ms *MigrationService) copyPeerBypassNetworks(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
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
		return err
	}
	if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d peer bypass networks", affected)
	}
	return nil
}

// copyInterfacePoolAssignmentsForType copies exit_pool assignments for the
// given source interface, filtered by protocol so a WG twin does not pull
// in an OpenVPN row that happened to share a numeric interface_id (the
// table is multi-protocol via interface_vpn_type). Calls from migrate*()
// pass 'wireguard' or 'openvpn'. IPSec is currently locked out by the
// table CHECK constraint and migrateIPSec deliberately does NOT call this
// helper — when the constraint is relaxed later, an 'ipsec' caller can be
// added without touching this helper.
//
// $3 carries the explicit ::varchar cast because it is bound TWICE with two
// different type contexts: as a SELECT-list output feeding the varchar column
// interface_vpn_type, and as the right-hand side of `interface_vpn_type = $3`,
// where operator resolution deduces text. Postgres transforms the inner SELECT
// before coercing it to the INSERT target list, so the untyped form ends as
// "inconsistent types deduced for parameter $3: text versus character varying"
// and the statement fails to PARSE on EVERY call — no twin ever inherited an
// exit-pool assignment. The cast pins $3 to varchar in the target list first,
// so the WHERE comparison then resolves varchar = varchar.
func (ms *MigrationService) copyInterfacePoolAssignmentsForType(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int, vpnType string) error {
	result, err := db.ExecContext(ctx, `
		INSERT INTO interface_pool_assignments
			(interface_id, interface_vpn_type, pool_id, priority, weight,
			 traffic_percent, enabled, match_source_nets, match_dest_nets,
			 match_protocols, match_description, created_at, updated_at)
		SELECT $1, $3::varchar, pool_id, priority, weight,
			traffic_percent, enabled, match_source_nets, match_dest_nets,
			match_protocols, match_description, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM interface_pool_assignments
		WHERE interface_id = $2 AND interface_vpn_type = $3
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID, vpnType)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d %s interface pool assignments", affected, vpnType)
	}
	return nil
}

// reEncryptKeysForTargetAgent re-encrypts all private keys and preshared keys
// on the cloned interface from the source agent's encryption key to the target agent's key.
// This ensures the target agent can decrypt the keys for config generation and deployment.
// Without this step, keys remain encrypted with the source agent's key, causing decryption
// failures on the target agent.
//
// A key that does not open is kept as it is (it may not belong to an agent
// key). What could not be read or stored is an error: a move deletes the
// source afterwards.
func (ms *MigrationService) reEncryptKeysForTargetAgent(ctx context.Context, db *sql.DB, sourceAgentID, targetAgentID string, targetInterfaceID int) error {
	km := ms.gateway.agentKeyManager

	// Re-encrypt interface private key
	var ifaceKeyEncrypted string
	err := db.QueryRowContext(ctx, `SELECT COALESCE(private_key_encrypted, '') FROM wireguard_interfaces WHERE id = $1`, targetInterfaceID).Scan(&ifaceKeyEncrypted)
	if err != nil {
		return fmt.Errorf("re-encrypt keys: read interface key: %w", err)
	}
	if ifaceKeyEncrypted != "" {
		reEncrypted, err := km.ReEncryptForAgent(sourceAgentID, targetAgentID, ifaceKeyEncrypted)
		if err != nil {
			logger.Info("[MigrationService] WARNING: Failed to re-encrypt interface key for target agent %s: %v", targetAgentID, err)
		} else {
			if _, err := db.ExecContext(ctx, `UPDATE wireguard_interfaces SET private_key_encrypted = $1 WHERE id = $2`, reEncrypted, targetInterfaceID); err != nil {
				return fmt.Errorf("re-encrypt keys: store interface key: %w", err)
			}
			logger.Info("[MigrationService] Re-encrypted interface private key for target agent %s", targetAgentID)
		}
	}

	// Re-encrypt peer keys (private_key_encrypted and preshared_key_encrypted)
	rows, err := db.QueryContext(ctx, `
		SELECT id, COALESCE(private_key_encrypted, ''), COALESCE(preshared_key_encrypted, '')
		FROM wireguard_peers WHERE interface_id = $1`, targetInterfaceID)
	reEncryptedCount := 0
	if err := readRows(rows, err, func() error {
		var peerID int
		var privKeyEnc, pskEnc string
		if err := rows.Scan(&peerID, &privKeyEnc, &pskEnc); err != nil {
			return err
		}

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
			var err error
			switch {
			case newPrivKey != "" && newPSK != "":
				err = wgRepo.SetPeerEncryptedKeys(ctx, peerID, newPrivKey, newPSK)
			case newPrivKey != "":
				err = wgRepo.SetPeerEncryptedPrivateKey(ctx, peerID, newPrivKey)
			default:
				_, err = wgRepo.SetPeerEncryptedPresharedKey(ctx, peerID, newPSK)
			}
			if err != nil {
				return fmt.Errorf("store keys of peer %d: %w", peerID, err)
			}
			reEncryptedCount++
		}
		return nil
	}); err != nil {
		return fmt.Errorf("re-encrypt keys: %w", err)
	}

	logger.Info("[MigrationService] Re-encrypted keys for %d peers on interface %d (source=%s, target=%s)", reEncryptedCount, targetInterfaceID, sourceAgentID, targetAgentID)
	return nil
}

// remapClientRoutingRules copies routing rules for migrated overlay_clients peers
// Maps old client peer IDs to new peer IDs via public_key match.
// For cross-agent clones, routing_provider_peer_id is set to NULL because the exit peers
// on the source agent have different IDs than exits on the target agent.
// The GEO/latency optimizer will auto-select the correct exit on first client connect.
//
// server_interface_id = the clone's own WireGuard interface is FK-legal
// (peer_routing_rules.server_interface_id -> wireguard_interfaces(id)) and is what
// the reconcile path keeps: WireGuardSQL.SyncPeerRoutingRuleToClone binds to
// COALESCE(<the clone rule's existing interface>, <clone interface>) and never
// rewrites that column, so the row this function writes is exactly the row the
// reconciler then finds and leaves in place — the sync stays a no-op.
//
// priority is carried because the reconciler syncs it; a clone born without it
// would be rewritten on the next tick. peer_country_code is deliberately NOT
// carried: it belongs to the interface-scoped country-rule variant, and a copied
// code could collide with idx_peer_routing_rules_unique_country
// (server_interface_id, peer_country_code), where the arbiter-less
// ON CONFLICT DO NOTHING below would silently drop the whole rule instead of
// writing the peer's policy.
func (ms *MigrationService) remapClientRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
	// Detect if this is a cross-agent clone (source and target on different agents)
	wgRepo := repository.NewWireGuardSQL(db)
	sourceAgentID, err := wgRepo.GetInterfaceAgentID(ctx, sourceInterfaceID)
	if err != nil {
		return err
	}
	targetAgentID, err := wgRepo.GetInterfaceAgentID(ctx, targetInterfaceID)
	if err != nil {
		return err
	}
	isCrossAgent := sourceAgentID != targetAgentID

	if isCrossAgent {
		logger.Info("[MigrationService] Cross-agent clone detected (%s -> %s): routing_provider_peer_id will be set to NULL (auto-select on connect)", sourceAgentID, targetAgentID)
	}

	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, peer_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 openvpn_exit_id, protocol_preference, priority,
			 enabled, created_at, updated_at)
		SELECT $1, new_client.id,
			CASE WHEN $3 THEN NULL ELSE prr.routing_provider_peer_id END,
			prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'wireguard'), COALESCE(prr.exit_protocol, 'wireguard'),
			CASE WHEN $3 THEN NULL ELSE prr.openvpn_exit_id END,
			COALESCE(prr.protocol_preference, 'any'), COALESCE(prr.priority, 0),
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
		return err
	}
	if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Remapped %d client-side routing rules (cross-agent=%v)", affected, isCrossAgent)
	}
	return nil
}

// resolveCloneOverlayProviderInterface returns the wireguard_interfaces id that a
// peer_routing_rules row created for an OpenVPN (or IPSec) client on agent
// cloneAgentID must carry in server_interface_id.
//
// peer_routing_rules.server_interface_id is FK-checked against
// wireguard_interfaces(id) — never against openvpn_interfaces / ipsec_interfaces.
// Live data confirms the semantics: every rule with client_protocol openvpn or
// ipsec points at the OWNING AGENT's overlay-PROVIDER WireGuard interface
// (interface_role='overlay_providers', wgVPNProviders*).
//
// The lookup and its tie-break (ORDER BY id ASC LIMIT 1) mirror
// OpenVPNSQL.resolveCloneProviderInterface, the resolution used by the twin
// RECONCILE path (SyncRoutingRuleToClone). Both paths must agree: if the create
// path wrote a different interface than the reconciler computes, the reconciler
// would rewrite server_interface_id on every tick and redeploy the twin forever.
// Live data has exactly one overlay_providers interface per agent, so the
// tie-break never actually fires.
//
// ok=false means the clone's agent has no overlay-provider interface at all; the
// caller must then write NO rule (server_interface_id is NOT NULL and FK-checked,
// so there is no legal value) and say so in the log.
func (ms *MigrationService) resolveCloneOverlayProviderInterface(ctx context.Context, db *sql.DB, cloneAgentID string) (int, bool, error) {
	var providerInterfaceID int
	err := db.QueryRowContext(ctx, `
		SELECT id FROM wireguard_interfaces
		 WHERE agent_id = $1 AND interface_role = 'overlay_providers'
		 ORDER BY id ASC
		 LIMIT 1`, cloneAgentID).Scan(&providerInterfaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return providerInterfaceID, true, nil
}

// remapOpenVPNClientRoutingRules copies routing rules for migrated OpenVPN overlay_clients.
// Maps old openvpn_client_id to new client IDs via certificate_cn match.
//
// Two defects made this a guaranteed no-op for every OpenVPN twin:
//
//  1. server_interface_id was set to the TARGET OPENVPN INTERFACE id. That column
//     has an FK to wireguard_interfaces(id), so every insert died with a
//     foreign-key violation and the freshly created twin got NO routing rules at
//     all. The correct value is the CLONE AGENT's overlay_providers WireGuard
//     interface — exactly what the reconcile path
//     (OpenVPNSQL.SyncRoutingRuleToClone) resolves, mirrored here so create and
//     reconcile can never disagree.
//  2. The cross-agent check read wireguard_interfaces with an openvpn_interfaces
//     id (WireGuardSQL.GetInterfaceAgentID), so both lookups returned "" and
//     isCrossAgent was always false. The agent ids now come from openvpn_interfaces.
//
// The exit bindings (routing_provider_peer_id, openvpn_exit_id) are RE-RESOLVED
// onto the clone's agent by their natural keys — the same two lookups the
// reconcile path uses — instead of being copied
// verbatim (a foreign row) or blanked (openvpn_exit_id has no FK, so a copied id
// is silent corruption). A same-agent clone self-matches, so the remap is an
// identity there. No counterpart on the clone's agent leaves the column NULL and
// the clone's own exit optimizer selects on connect.
//
// priority is carried too: the reconciler syncs it, so a clone born without it
// would be rewritten on the next tick.
func (ms *MigrationService) remapOpenVPNClientRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
	var sourceAgentID, targetAgentID string
	if err := db.QueryRowContext(ctx,
		"SELECT agent_id FROM openvpn_interfaces WHERE id = $1", sourceInterfaceID).Scan(&sourceAgentID); err != nil {
		return fmt.Errorf("read source interface %d: %w", sourceInterfaceID, err)
	}
	if err := db.QueryRowContext(ctx,
		"SELECT agent_id FROM openvpn_interfaces WHERE id = $1", targetInterfaceID).Scan(&targetAgentID); err != nil {
		return fmt.Errorf("read target interface %d: %w", targetInterfaceID, err)
	}
	isCrossAgent := sourceAgentID != targetAgentID

	serverInterfaceID, ok, err := ms.resolveCloneOverlayProviderInterface(ctx, db, targetAgentID)
	if err != nil {
		return fmt.Errorf("find overlay provider interface: %w", err)
	}
	if !ok {
		logger.Warning("[MigrationService] OpenVPN routing-rule remap: agent %s has no overlay_providers WireGuard interface "+
			"(clone interface %d) — no routing rules written; the routing engine creates them once a provider exists",
			targetAgentID, targetInterfaceID)
		return nil
	}

	// The ON CONFLICT arbiter is the PARTIAL unique index
	// idx_peer_routing_rules_unique_openvpn on (openvpn_client_id)
	// WHERE openvpn_client_id IS NOT NULL AND enabled = true — its predicate must
	// be repeated verbatim or Postgres refuses to match a partial index. DO NOTHING
	// keeps an already-authored clone rule untouched (the reconciler owns updates).
	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, openvpn_client_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 openvpn_exit_id, protocol_preference, priority,
			 enabled, created_at, updated_at)
		SELECT $1, new_client.id,
			(SELECT p2.id
			   FROM wireguard_peers p1
			   JOIN wireguard_peers p2 ON p2.public_key = p1.public_key
			   JOIN wireguard_interfaces w2 ON w2.id = p2.interface_id
			  WHERE p1.id = prr.routing_provider_peer_id
			    AND w2.agent_id = $4
			    AND w2.interface_role = 'overlay_providers'
			  ORDER BY p2.id ASC
			  LIMIT 1),
			prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'openvpn'), COALESCE(prr.exit_protocol, 'wireguard'),
			(SELECT e2.id
			   FROM openvpn_overlay_exits e1
			   JOIN openvpn_overlay_exits e2
			     ON e2.exit_name = e1.exit_name AND e2.provider_id = e1.provider_id
			   JOIN openvpn_interfaces o2 ON o2.id = e2.interface_id
			  WHERE e1.id = prr.openvpn_exit_id
			    AND o2.agent_id = $4
			  ORDER BY e2.id ASC
			  LIMIT 1),
			COALESCE(prr.protocol_preference, 'any'), COALESCE(prr.priority, 0),
			true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_routing_rules prr
		JOIN openvpn_clients old_client ON prr.openvpn_client_id = old_client.id
		JOIN openvpn_clients new_client ON new_client.certificate_cn = old_client.certificate_cn
			AND new_client.interface_id = $2
		WHERE old_client.interface_id = $3
			AND prr.enabled = true
		ON CONFLICT (openvpn_client_id) WHERE openvpn_client_id IS NOT NULL AND enabled = true
		DO NOTHING`,
		serverInterfaceID, targetInterfaceID, sourceInterfaceID, targetAgentID)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	logger.Info("[MigrationService] Remapped %d OpenVPN client routing rules onto clone interface %d "+
		"(server_interface_id=%d, cross-agent=%v)", affected, targetInterfaceID, serverInterfaceID, isCrossAgent)
	return nil
}

// copyOverlayProviders clones the exit/provider peers of an overlay-provider
// interface onto the target interface.
//
// The column list mirrors the sibling clone path (interface_migration_wireguard.go,
// "Phase 2: Copy peers"). Every user-authored peer setting MUST be carried over:
// a column omitted from an INSERT...SELECT silently takes the TABLE DEFAULT instead
// of the source row's value, which is not a copy but a reset. The ones that bite:
//
//   - dns_only (DEFAULT false): a dns_only exit is excluded from overlay
//     exit-selection and only serves DNS. A clone born with false turns it into a
//     full exit that geo_nearest can bind as the DEFAULT ROUTE -- the production
//     failure already seen once (client connected, DNS works, no page loads).
//   - overlay_autostart (DEFAULT true): flipping a deliberately disabled exit back
//     to true auto-starts namespaces the operator turned off.
//   - peer_type (DEFAULT NULL): a cloned 'vpn_exit' that loses its peer_type is no
//     longer matched by the queries that filter peer_type = 'vpn_exit'.
//   - expires_at (DEFAULT NULL): hands a time-boxed peer an unlimited-lifetime copy.
//   - routing_policy, country_code, user_id, obfuscation_overrides: same class.
//   - peer_networks, server_networks: the networks reachable behind the peer and
//     behind the server. Omitting them does not fail -- the columns simply take
//     their default -- so the clone silently lost them. 162 of 261 live overlay
//     providers carry peer_networks.
//
// Deliberately still reset/excluded, matching the sibling path: is_active and
// pending_deletion (activation state is agent/gateway-owned), routing_provider_peer_id
// (exit binding is interface-scoped and gets re-selected), and overlay_veth_subnet /
// overlay_* status / telemetry / geo columns (per-agent, must be re-allocated).
//
// The peer copy that runs before this one already takes every peer of the
// interface, so normally all rows exist: the conflict clause skips them.
// Without it this statement failed on every interface that has peers.
func (ms *MigrationService) copyOverlayProviders(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int, rb *rollbackInfo) error {
	rows, err := db.QueryContext(ctx, `
		INSERT INTO wireguard_peers
			(interface_id, peer_name, provider_country_code, provider_city,
			 endpoint, public_key, preshared_key_encrypted, allowed_ips, persistent_keepalive,
			 private_key_encrypted, encryption_method, wg_interface_ip, network_namespace,
			 peer_type, routing_policy, country_code, user_id,
			 peer_networks, server_networks,
			 overlay_autostart, obfuscation_overrides, dns_only, expires_at,
			 is_active, pending_deletion, created_at, updated_at)
		SELECT $1, peer_name, provider_country_code, provider_city,
			endpoint, public_key, preshared_key_encrypted, allowed_ips, persistent_keepalive,
			private_key_encrypted, encryption_method, wg_interface_ip, network_namespace,
			peer_type, routing_policy, country_code, user_id,
			peer_networks, server_networks,
			overlay_autostart, obfuscation_overrides, COALESCE(dns_only, false), expires_at,
			false, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM wireguard_peers WHERE interface_id = $2 AND pending_deletion = false
		ON CONFLICT (interface_id, public_key) DO NOTHING
		RETURNING id`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		return err
	}
	return readRows(rows, nil, func() error {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		rb.CreatedProviderIDs = append(rb.CreatedProviderIDs, id)
		return nil
	})
}

// remapPeerRoutingRules creates new routing rules pointing to the cloned provider peers.
// For each existing routing rule that uses a provider peer from the source interface,
// create a copy that points to the matching new provider peer (matched by public_key)
// on the target interface. The client peer_id stays the same (clients are on another interface).
//
// server_interface_id = targetInterfaceID is FK-legal here: this path clones a
// WireGuard overlay-PROVIDER interface, so the target id is a wireguard_interfaces
// id (unlike the OpenVPN/IPSec client paths, whose target id belongs to another
// table entirely). protocol_preference and priority are carried so the copied rule
// keeps the source rule's full intent instead of falling back to column defaults.
func (ms *MigrationService) remapPeerRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) (int, error) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, peer_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 protocol_preference, priority,
			 enabled, created_at, updated_at)
		SELECT $1, prr.peer_id, new_prov.id, prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'wireguard'), COALESCE(prr.exit_protocol, 'wireguard'),
			COALESCE(prr.protocol_preference, 'any'), COALESCE(prr.priority, 0),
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
// clients onto the caller's AddressOverride / IPv6AddressOverride (resolved by
// the Execute pre-flight, planOpenVPNCloneNetworks). Prior to this the clone
// kept the SOURCE subnet and client IPs verbatim — only the WireGuard migrate
// path re-homed. No-op without an override (move mode).
//
// Every step is checked and the result is read back: a re-home that silently
// did nothing would leave the clone deployed on the SOURCE's exact subnet — the
// duplicate this whole path exists to prevent — while the job still reported
// "completed". The planned networks are re-confirmed under an advisory lock,
// because the pre-flight ran before the clone row existed and a concurrent twin
// may have taken the network in between.
func (ms *MigrationService) rehomeOpenVPNClone(ctx context.Context, db *sql.DB, req MigrationRequest, targetInterfaceID int) error {
	if req.AddressOverride == "" && req.IPv6AddressOverride == "" {
		return nil
	}

	release, err := lockCloneNetworkAllocation(ctx, db)
	if err != nil {
		return err
	}
	defer release()

	var srcV4, srcV6 string
	if err := db.QueryRowContext(ctx,
		"SELECT COALESCE(server_network,''), COALESCE(server_network_ipv6,'') FROM openvpn_interfaces WHERE id = $1",
		req.InterfaceID).Scan(&srcV4, &srcV6); err != nil {
		return fmt.Errorf("read source OpenVPN networks for interface %d: %w", req.InterfaceID, err)
	}

	if err := ms.applyOpenVPNCloneNetwork(ctx, db, targetInterfaceID,
		"server_network", "assigned_ip", strings.TrimSpace(srcV4), req.AddressOverride, false); err != nil {
		return err
	}
	if err := ms.applyOpenVPNCloneNetwork(ctx, db, targetInterfaceID,
		"server_network_ipv6", "assigned_ip_ipv6", strings.TrimSpace(srcV6), req.IPv6AddressOverride, true); err != nil {
		return err
	}
	return ms.verifyOpenVPNCloneNetworks(ctx, db, targetInterfaceID, req.AddressOverride, req.IPv6AddressOverride)
}

// applyOpenVPNCloneNetwork moves one address family of a cloned interface onto
// newNet: the interface column is set verbatim (so an operator override keeps
// the mask it was validated with) and every client address is re-based off the
// source network with its host bits preserved.
//
// ifaceCol / clientCol are fixed caller literals — no injection surface.
func (ms *MigrationService) applyOpenVPNCloneNetwork(ctx context.Context, db *sql.DB,
	targetInterfaceID int, ifaceCol, clientCol, src, newNet string, wantIPv6 bool) error {
	newNet = strings.TrimSpace(newNet)
	if newNet == "" {
		return nil
	}
	if src == "" {
		return fmt.Errorf("cannot re-home clone %d onto %s: source interface has no %s", targetInterfaceID, newNet, ifaceCol)
	}

	// Re-confirm under the advisory lock held by the caller. The clone row
	// itself still carries the source's verbatim copy at this point, so it is
	// excluded from the used-set.
	used, err := collectUsedInterfaceCIDRs(ctx, db, wantIPv6, targetInterfaceID)
	if err != nil {
		return err
	}
	validate := validateCloneIPv4Network
	if wantIPv6 {
		validate = validateCloneIPv6Prefix
	}
	if verr := validate(newNet, used); verr != nil {
		return fmt.Errorf("planned clone network %s is no longer available: %w", newNet, verr)
	}

	if _, err := db.ExecContext(ctx, fmt.Sprintf(
		"UPDATE openvpn_interfaces SET %s = $1 WHERE id = $2", ifaceCol), newNet, targetInterfaceID); err != nil {
		return fmt.Errorf("re-home clone %d %s to %s: %w", targetInterfaceID, ifaceCol, newNet, err)
	}

	moved, err := ms.rebaseOpenVPNCloneClients(ctx, db, targetInterfaceID, clientCol, src, newNet)
	if err != nil {
		return err
	}
	logger.Info("[MigrationService] OpenVPN clone %d: re-homed %s %s -> %s (%d client address(es) re-based)",
		targetInterfaceID, ifaceCol, src, newNet, moved)
	return nil
}

// rebaseOpenVPNCloneClients maps every cloned client's address of one family
// from the source network onto newNet, and rewrites the addresses embedded in
// its cached ccd_config the same way. Returns how many rows moved.
//
// A client address that does not sit inside the source network is left alone:
// re-homing it is undefined, and clearing it would strip the client of its
// static IP.
func (ms *MigrationService) rebaseOpenVPNCloneClients(ctx context.Context, db *sql.DB,
	targetInterfaceID int, clientCol, src, newNet string) (int, error) {
	rows, err := db.QueryContext(ctx, fmt.Sprintf(
		`SELECT id, COALESCE(host(%s), ''), COALESCE(ccd_config, '')
		   FROM openvpn_clients WHERE interface_id = $1`, clientCol), targetInterfaceID)
	if err != nil {
		return 0, fmt.Errorf("read cloned clients for re-home (%s): %w", clientCol, err)
	}
	type clientRow struct {
		id      int
		addr    string
		ccd     string
		newAddr string
	}
	var list []clientRow
	for rows.Next() {
		var c clientRow
		if err := rows.Scan(&c.id, &c.addr, &c.ccd); err != nil {
			_ = rows.Close()
			return 0, fmt.Errorf("scan cloned clients for re-home (%s): %w", clientCol, err)
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, fmt.Errorf("read cloned clients for re-home (%s): %w", clientCol, err)
	}
	_ = rows.Close()

	moved := 0
	for _, c := range list {
		if c.addr == "" {
			continue
		}
		c.newAddr = rebaseAddr(c.addr, src, newNet)
		if c.newAddr == "" || c.newAddr == c.addr {
			if c.newAddr == "" {
				logger.Warning("[MigrationService] OpenVPN clone %d: client %d %s=%s is outside the source network %s — left unchanged",
					targetInterfaceID, c.id, clientCol, c.addr, src)
			}
			continue
		}
		newCCD := rebaseAddrsInText(c.ccd, src, newNet)
		if _, err := db.ExecContext(ctx, fmt.Sprintf(
			"UPDATE openvpn_clients SET %s = $1::inet, ccd_config = NULLIF($2, '') WHERE id = $3", clientCol),
			c.newAddr, newCCD, c.id); err != nil {
			return moved, fmt.Errorf("re-home cloned client %d %s to %s: %w", c.id, clientCol, c.newAddr, err)
		}
		moved++
	}
	return moved, nil
}

// verifyOpenVPNCloneNetworks reads the clone row back and asserts it actually
// carries the networks the pre-flight allocated. Without this the deploy step
// re-reads server_network from the DB and ships whatever is there, so a failed
// or no-op UPDATE would put the clone on the source's subnet with the job still
// reporting success.
func (ms *MigrationService) verifyOpenVPNCloneNetworks(ctx context.Context, db *sql.DB,
	targetInterfaceID int, wantV4, wantV6 string) error {
	var gotV4, gotV6 string
	if err := db.QueryRowContext(ctx,
		"SELECT COALESCE(server_network,''), COALESCE(server_network_ipv6,'') FROM openvpn_interfaces WHERE id = $1",
		targetInterfaceID).Scan(&gotV4, &gotV6); err != nil {
		return fmt.Errorf("verify re-homed networks of clone %d: %w", targetInterfaceID, err)
	}
	if want := strings.TrimSpace(wantV4); want != "" && strings.TrimSpace(gotV4) != want {
		return fmt.Errorf("clone %d server_network is %q after re-home, expected %q", targetInterfaceID, gotV4, want)
	}
	if want := strings.TrimSpace(wantV6); want != "" && strings.TrimSpace(gotV6) != want {
		return fmt.Errorf("clone %d server_network_ipv6 is %q after re-home, expected %q", targetInterfaceID, gotV6, want)
	}
	return nil
}

// rebaseAddrsInText rewrites every address literal in text that falls inside
// srcCIDR onto dstCIDR. Used for the cached ccd_config blob, which carries the
// client's ifconfig-push address plus any pushed routes/iroutes from the same
// pool. Tokens that are not addresses, or that live outside the source network
// (netmasks, public routes), are left untouched.
func rebaseAddrsInText(text, srcCIDR, dstCIDR string) string {
	if text == "" {
		return text
	}
	return addrLiteralRE.ReplaceAllStringFunc(text, func(tok string) string {
		if net.ParseIP(tok) == nil {
			return tok
		}
		if moved := rebaseAddr(tok, srcCIDR, dstCIDR); moved != "" {
			return moved
		}
		return tok
	})
}

// addrLiteralRE matches candidate IPv4/IPv6 literals; net.ParseIP does the
// actual filtering in rebaseAddrsInText.
var addrLiteralRE = regexp.MustCompile(`[0-9A-Fa-f]*(?::[0-9A-Fa-f:]*)+|(?:[0-9]{1,3}\.){3}[0-9]{1,3}`)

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
	if err := readRows(rows, nil, func() error {
		var id int
		if err := rows.Scan(&id); err != nil {
			return err
		}
		matches = append(matches, id)
		return nil
	}); err != nil {
		return 0, "query-error"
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
) error {
	resolvedID, decision := ms.resolveTwinOverlayProvider(
		ctx, db, sourceTable, sourceInterfaceID, targetAgentID, userOverride)

	switch decision {
	case "explicit", "auto-matched":
		// #nosec G202 -- targetTable is one of three internal constants, not user input
		if _, err := db.ExecContext(ctx,
			"UPDATE "+targetTable+" SET overlay_provider_interface_id = $1 WHERE id = $2",
			resolvedID, targetInterfaceID); err != nil {
			return fmt.Errorf("set overlay provider: %w", err)
		}
		logger.Info("[MigrationService] overlay_provider for cloned %s id=%d -> %d (%s)",
			targetTable, targetInterfaceID, resolvedID, decision)
	case "none-needed":
		// Source had no provider; nothing to do (verbatim copy already
		// carried NULL/0).
	case "query-error":
		return fmt.Errorf("the overlay provider of the interface could not be read")
	case "no-match", "ambiguous":
		// Refuse to keep the cross-agent ref the bulk INSERT copied;
		// NULL it out so the operator gets a clean dangling-free row
		// and can pick a provider via the UI before re-deploying.
		// #nosec G202 -- targetTable is one of three internal constants, not user input
		if _, err := db.ExecContext(ctx,
			"UPDATE "+targetTable+" SET overlay_provider_interface_id = NULL WHERE id = $1",
			targetInterfaceID); err != nil {
			return fmt.Errorf("clear overlay provider: %w", err)
		}
		logger.Warning("[MigrationService] overlay_provider for cloned %s id=%d -> NULL (%s on agent %s; operator must set manually)",
			targetTable, targetInterfaceID, decision, targetAgentID)
	}
	return nil
}
