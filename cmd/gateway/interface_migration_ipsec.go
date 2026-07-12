package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// IPSec Migration
// ============================================================================

func (ms *MigrationService) previewIPSec(ctx context.Context, db *sql.DB, req MigrationRequest) (*MigrationPreview, error) {
	var name, role string
	var port int
	err := db.QueryRowContext(ctx, `SELECT interface_name, COALESCE(interface_role, 'server'), COALESCE(listen_port, 500)
		FROM ipsec_interfaces WHERE id = $1 AND agent_id = $2`, req.InterfaceID, req.SourceAgentID).Scan(&name, &role, &port)
	if err != nil {
		return nil, fmt.Errorf("source IPSec interface not found: %w", err)
	}

	var connectionsCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ipsec_connections WHERE interface_id = $1`, req.InterfaceID).Scan(&connectionsCount)

	var warnings []string
	if req.RegenerateKeys {
		warnings = append(warnings, "Server certificate will be re-issued for the target agent (new CN/SAN)")
		warnings = append(warnings, "iOS/macOS mobile profiles must be regenerated (new RemoteAddress)")
	} else {
		warnings = append(warnings, "Server certificate and keys will be copied as-is -- all existing client connections work immediately")
		if req.Mode == "clone" {
			warnings = append(warnings, "Both agents share the same IPSec identity -- use DNS-based endpoint or different local_id for separation")
		}
	}
	if connectionsCount > 0 {
		warnings = append(warnings, fmt.Sprintf("%d connections will be cloned with identical settings", connectionsCount))
	}

	return &MigrationPreview{
		Interface:      MigrationInterfaceInfo{Name: name, Role: role, Protocol: "ipsec", CurrentPort: port},
		TargetPort:     port,
		PeersCount:     connectionsCount,
		PKIItemsCount:  2, // CA + server cert
		Warnings:       warnings,
		EstimatedSteps: 5 + connectionsCount,
	}, nil
}

func (ms *MigrationService) migrateIPSec(ctx context.Context, job *MigrationJob, db *sql.DB, req MigrationRequest) error {
	ms.updateJobProgress(job.ID, 5, "Copying IPSec interface...")

	// Copy interface ($3 = target name: the caller's NameOverride when
	// set, otherwise the source interface name).
	targetName := ms.migrationTargetName(ctx, db, req, "ipsec_interfaces")
	var targetInterfaceID int
	err := db.QueryRowContext(ctx, `
		INSERT INTO ipsec_interfaces
			(agent_id, interface_name, interface_type, interface_role, interface_mode,
			 listen_address, listen_port, nat_traversal, nat_port,
			 dpd_delay, dpd_timeout,
			 auth_method, local_id, ca_id, local_cert_id, local_key_encrypted, psk_encrypted,
			 ike_proposals, ike_lifetime, rekey_margin, rekey_fuzz,
			 esp_proposals, child_sa_lifetime,
			 virtual_ip_pool, virtual_ip_pool_ipv6, push_dns, push_routes,
			 overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			 status, is_running, autostart,
			 created_at, updated_at)
		SELECT $1, $3, interface_type, interface_role, interface_mode,
			listen_address, listen_port, nat_traversal, nat_port,
			dpd_delay, dpd_timeout,
			auth_method, local_id, ca_id, local_cert_id, local_key_encrypted, psk_encrypted,
			ike_proposals, ike_lifetime, rekey_margin, rekey_fuzz,
			esp_proposals, child_sa_lifetime,
			virtual_ip_pool, virtual_ip_pool_ipv6, push_dns, push_routes,
			overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			'inactive', false, autostart,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM ipsec_interfaces WHERE id = $2
		RETURNING id`,
		req.TargetAgentID, req.InterfaceID, targetName,
	).Scan(&targetInterfaceID)
	if err != nil {
		return fmt.Errorf("failed to copy IPSec interface: %w", err)
	}

	// Track the freshly-inserted target interface so every subsequent
	// error branch can call rollbackIPSec(rb) for a complete cleanup.
	rb := rollbackInfo{TargetInterfaceID: targetInterfaceID}

	// Re-point overlay_provider_interface_id via shared heuristic
	// (see applyTwinOverlayProvider). Replaces the previous explicit-
	// override-only path; cross-agent dangling refs were the silent
	// "tunnel up but whatismyip shows home IP" symptom on cloned
	// overlay_clients interfaces.
	ms.applyTwinOverlayProvider(ctx, db,
		"ipsec_interfaces", req.InterfaceID,
		"ipsec_interfaces", targetInterfaceID,
		req.TargetAgentID, req.TargetOverlayProviderID)

	ms.updateJobProgress(job.ID, 25, "Copying connections...")

	// Copy connections
	_, err = db.ExecContext(ctx, `
		INSERT INTO ipsec_connections
			(interface_id, connection_name, remote_id, remote_address, remote_port,
			 local_ts, remote_ts, connection_type, start_action, close_action, dpd_action,
			 auth_method, remote_cert_id, psk_encrypted,
			 eap_identity, eap_password_encrypted,
			 virtual_ip, virtual_ip_ipv6, request_virtual_ip,
			 user_id, peer_networks,
			 created_at, updated_at)
		SELECT $1, connection_name, remote_id, remote_address, remote_port,
			local_ts, remote_ts, connection_type, start_action, close_action, dpd_action,
			auth_method, remote_cert_id, psk_encrypted,
			eap_identity, eap_password_encrypted,
			virtual_ip, virtual_ip_ipv6, request_virtual_ip,
			user_id, peer_networks,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM ipsec_connections WHERE interface_id = $2`,
		targetInterfaceID, req.InterfaceID)
	if err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return fmt.Errorf("failed to copy IPSec connections: %w", err)
	}

	// Copy ipsec_bypass_networks rows (bypass + excluded entries) onto the
	// cloned connections. Without this the twin loses its split-tunnel
	// configuration: excluded networks are not narrowed out of the SA's
	// local_ts (every client tunnels them), bypass networks are not
	// installed as server-side routes (LAN-targeted return traffic exits
	// via the wrong gateway). Match on connection_name, which is unique
	// per interface — that is the same key the autosync engine uses to
	// pair source and clone connections.
	ms.copyIPSecConnectionBypassNetworks(ctx, db, req.InterfaceID, targetInterfaceID)

	// Copy ipsec_eap_users rows so EAP-authenticated tunnels still find
	// their usernames on the clone interface. Keyed by interface_id
	// (CASCADE FK). Without this an EAP-MSCHAPv2/EAP-MD5 IPSec setup
	// loses every configured user when twinned. Passwords are re-sealed
	// for the target agent in the re-encrypt pass below.
	ms.copyIPSecEAPUsers(ctx, db, req.InterfaceID, targetInterfaceID)

	// Cross-agent twin: the bulk copies above carried PSK + EAP password
	// blobs sealed with the SOURCE agent's key. Re-seal them for the
	// target agent so they are decryptable on the clone. The helper
	// walks both ipsec_connections (psk, eap_password) AND ipsec_eap_users
	// (password) for the given interface, so it must run AFTER the
	// connection + EAP-user copies above.
	ms.gateway.reEncryptIPSecConnectionSecretsForAgent(ctx, db, targetInterfaceID, req.SourceAgentID, req.TargetAgentID)

	// Re-home the clone's virtual-IP pool + connection virtual IPs onto
	// the address override (host part preserved). Must run before deploy.
	if req.Mode == "clone" {
		ms.rehomeIPSecClone(ctx, db, req, targetInterfaceID)
	}

	// Remap IPSec connection routing rules (overlay_clients specific)
	ms.updateJobProgress(job.ID, 40, "Remapping connection routing rules...")
	ms.remapIPSecConnectionRoutingRules(ctx, db, req.InterfaceID, targetInterfaceID)

	// Save rollback data
	rbJSON, _ := json.Marshal(rb)
	_, _ = db.ExecContext(ctx, `UPDATE interface_migration_jobs SET target_interface_id = $1, rollback_data = $2 WHERE id = $3`,
		targetInterfaceID, rbJSON, job.ID)

	// Clone + deploy the CA / server cert / per-connection remote certs so
	// the target agent owns an identical, working PKI before the interface
	// is deployed (without this the clone cannot do certificate auth).
	ms.updateJobProgress(job.ID, 45, "Cloning IPSec PKI to target agent...")
	if err := ms.gateway.cloneIPSecPKIForInterface(ctx, db, req.InterfaceID, targetInterfaceID, req.TargetAgentID); err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return fmt.Errorf("failed to clone IPSec PKI: %w", err)
	}

	// Deploy
	ms.updateJobProgress(job.ID, 50, "Deploying IPSec to target agent...")
	ms.updateJobStatus(job.ID, "deploying", "")

	if err := ms.deployIPSecToAgent(ctx, db, req.TargetAgentID, targetInterfaceID); err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return fmt.Errorf("failed to deploy IPSec: %w", err)
	}

	// Trigger overlay-routing engine for each cloned IPSec connection so
	// per-connection swanctl TS overrides + agent-side ip rules are
	// installed. Bug B (Build #2438) already copies ipsec_bypass_networks
	// rows for the clone; this is the missing step that pushes them
	// through to the agent. syncIPSecBypassNetworksToAgent is the same
	// code path the normal bypass-network add/update API takes.
	// Best-effort per connection: a failure is logged, not fatal.
	ms.updateJobProgress(job.ID, 80, "Triggering overlay-routing engine for cloned IPSec connections...")
	{
		rows, err := db.QueryContext(ctx,
			"SELECT id FROM ipsec_connections WHERE interface_id = $1", targetInterfaceID)
		if err == nil {
			var clonedIDs []int
			for rows.Next() {
				var id int
				if rows.Scan(&id) == nil {
					clonedIDs = append(clonedIDs, id)
				}
			}
			_ = rows.Close()
			for _, cid := range clonedIDs {
				ms.gateway.syncIPSecBypassNetworksToAgent(ctx, cid)
			}
			if len(clonedIDs) > 0 {
				logger.Info("[MigrationService] Triggered overlay-routing/bypass sync for %d cloned IPSec connections", len(clonedIDs))
			}
		}
	}

	// Give the clone its OWN publicly-trusted IKE identity.
	//
	// The uniform scheme is public_cert_domain == local_id ==
	// "<lowercase-iface>.<agent public_fqdn>", and it is applied by
	// reconcileIPSecPublicCerts. That reconcile, however, only runs 3 minutes
	// after gateway start and then ONCE PER DAY -- there was no trigger when an
	// interface (or a twin clone) was created. So a fresh clone sat with
	// public_cert_domain = NULL for up to 24 hours, and because the mobile
	// profile derives the server hostname from public_cert_domain, an empty one
	// falls back to the SOURCE interface: every ipsShield twin advertised
	// "ipsshield1.<source-domain>" as its server and was therefore unusable.
	//
	// Run it now, in the background: issuing the clone's cert goes through
	// certbot/DNS-01 and can take minutes, which must not block the migration
	// job. Idempotent -- already-aligned interfaces are a no-op.
	go ms.gateway.reconcileIPSecPublicCerts(context.Background())
	logger.Info("[MigrationService] Triggered IPSec public-cert reconcile for cloned interface %d (assigns its own public_cert_domain/local_id)", targetInterfaceID)

	ms.updateJobProgress(job.ID, 85, "IPSec deployed successfully")
	return nil
}

func (ms *MigrationService) deployIPSecToAgent(ctx context.Context, db *sql.DB, agentID string, interfaceID int) error {
	// Reuse the proven full-deploy path: regenerate the complete swanctl
	// config (certs, pools, proposals, PSK/PPK, EAP, TS overrides) on the
	// target agent in one ipsec_start_interface. The previous near-empty
	// ipsec_create_interface / ipsec_add_connection payloads left the
	// clone with an all-default, non-functional swanctl config.
	if err := ms.gateway.deployIPSecInterfaceToAgent(ctx, interfaceID); err != nil {
		return err
	}
	_ = repository.NewIPSecSQL(db).SetInterfaceActiveAndRunning(ctx, interfaceID)
	return nil
}

// copyIPSecEAPUsers copies ipsec_eap_users rows from source to target IPSec
// interface. Without this an IPSec twin loses every configured EAP username,
// so EAP-MSCHAPv2 / EAP-MD5 / EAP-Identity logins silently fail on the
// clone. Keyed by interface_id (CASCADE FK to ipsec_interfaces). The
// (interface_id, username) UNIQUE constraint plus ON CONFLICT DO NOTHING
// makes the call idempotent on re-runs. Password re-encryption for cross-
// agent twin happens via the companion helper
// reEncryptIPSecEAPUserPasswordsForAgent — this helper only moves the row.
func (ms *MigrationService) copyIPSecEAPUsers(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO ipsec_eap_users
			(interface_id, username, password_encrypted, enabled,
			 created_at, updated_at)
		SELECT $1, username, password_encrypted, enabled,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM ipsec_eap_users WHERE interface_id = $2
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to copy IPSec EAP users: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d IPSec EAP users", affected)
	}
}

// copyIPSecConnectionBypassNetworks copies ipsec_bypass_networks rows
// (both 'bypass' and 'excluded' types — see network_type CHECK) for every
// connection of the source IPSec interface onto the corresponding cloned
// connection on the target interface. Match key is connection_name (unique
// per interface and stable across twin). Without this the twin loses its
// split-tunnel configuration: excluded networks are not narrowed out of
// the SA's local_ts, bypass networks are not installed as server-side
// routes — observable as "tunnel up, but LAN access broken on the clone".
//
// Extracted from the inline INSERT that lived in migrateIPSec so the IPSec
// path matches the WG/OpenVPN bypass-copy helpers in shape and logging.
func (ms *MigrationService) copyIPSecConnectionBypassNetworks(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	res, err := db.ExecContext(ctx, `
		INSERT INTO ipsec_bypass_networks
			(connection_id, network, description, enabled, priority, network_type, created_at)
		SELECT nc.id, pbn.network, pbn.description, pbn.enabled, pbn.priority, pbn.network_type, NOW()
		FROM ipsec_bypass_networks pbn
		JOIN ipsec_connections oc ON pbn.connection_id = oc.id
		JOIN ipsec_connections nc
		  ON nc.connection_name = oc.connection_name AND nc.interface_id = $1
		WHERE oc.interface_id = $2`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		logger.Warning("[MigrationService] IPSec bypass/excluded networks copy failed: %v", err)
	} else if n, _ := res.RowsAffected(); n > 0 {
		logger.Info("[MigrationService] copied %d IPSec bypass/excluded network rows", n)
	}
}

// remapIPSecConnectionRoutingRules copies routing rules for migrated IPSec overlay_clients
// Maps old ipsec_connection_id to new connection IDs via connection_name match.
// For cross-agent clones, routing_provider_peer_id is set to NULL (auto-select on connect).
func (ms *MigrationService) remapIPSecConnectionRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	// Detect cross-agent clone
	wgRepo := repository.NewWireGuardSQL(db)
	sourceAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, sourceInterfaceID)
	targetAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, targetInterfaceID)
	isCrossAgent := sourceAgentID != targetAgentID

	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, ipsec_connection_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 openvpn_exit_id, ipsec_overlay_exit_id, protocol_preference,
			 enabled, created_at, updated_at)
		SELECT $1, new_conn.id,
			CASE WHEN $3 THEN NULL ELSE prr.routing_provider_peer_id END,
			prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'ipsec'), COALESCE(prr.exit_protocol, 'wireguard'),
			CASE WHEN $3 THEN NULL ELSE prr.openvpn_exit_id END,
			CASE WHEN $3 THEN NULL ELSE prr.ipsec_overlay_exit_id END,
			COALESCE(prr.protocol_preference, 'any'),
			prr.enabled, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_routing_rules prr
		JOIN ipsec_connections old_conn ON prr.ipsec_connection_id = old_conn.id
		JOIN ipsec_connections new_conn ON new_conn.connection_name = old_conn.connection_name
			AND new_conn.interface_id = $1
		WHERE old_conn.interface_id = $2
			AND prr.enabled = true
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID, isCrossAgent)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to remap IPSec connection routing rules: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Remapped %d IPSec connection routing rules (cross-agent=%v)", affected, isCrossAgent)
	}
}

// rehomeIPSecClone re-homes a freshly-cloned IPSec interface's virtual-IP
// pool and its connections' virtual IPs onto the caller's
// AddressOverride / IPv6AddressOverride. No-op without an override.
func (ms *MigrationService) rehomeIPSecClone(ctx context.Context, db *sql.DB, req MigrationRequest, targetInterfaceID int) {
	// virtual_ip_pool / virtual_ip_pool_ipv6 are cidr-typed — cast to
	// text before COALESCE, or the query errors ('' is not valid cidr).
	var srcV4, srcV6 sql.NullString
	_ = db.QueryRowContext(ctx,
		"SELECT COALESCE(virtual_ip_pool::text,''), COALESCE(virtual_ip_pool_ipv6::text,'') FROM ipsec_interfaces WHERE id = $1",
		req.InterfaceID).Scan(&srcV4, &srcV6)

	if req.AddressOverride != "" {
		oldP, newP := services.ExtractSubnetPrefix(srcV4.String), services.ExtractSubnetPrefix(req.AddressOverride)
		prefixReplace(ctx, db, "ipsec_interfaces", "virtual_ip_pool", "id", targetInterfaceID, oldP, newP, "cidr")
		prefixReplace(ctx, db, "ipsec_connections", "virtual_ip", "interface_id", targetInterfaceID, oldP, newP, "")
		logger.Info("[MigrationService] IPSec clone %d: re-homed IPv4 %s* -> %s*", targetInterfaceID, oldP, newP)
	}
	if req.IPv6AddressOverride != "" {
		oldP, newP := services.ExtractIPv6Prefix(srcV6.String), services.ExtractIPv6Prefix(req.IPv6AddressOverride)
		prefixReplace(ctx, db, "ipsec_interfaces", "virtual_ip_pool_ipv6", "id", targetInterfaceID, oldP, newP, "cidr")
		prefixReplace(ctx, db, "ipsec_connections", "virtual_ip_ipv6", "interface_id", targetInterfaceID, oldP, newP, "")
		logger.Info("[MigrationService] IPSec clone %d: re-homed IPv6 %s* -> %s*", targetInterfaceID, oldP, newP)
	}
}
