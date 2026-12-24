package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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
	//
	// The column list must carry EVERY user-authored setting the twin
	// reconcile (IPSecSQL.SyncInterfaceFieldsToClone) later syncs — otherwise
	// the clone is born with the schema defaults, deploys wrong, and only
	// converges on the next reconcile tick. The previously missing block was
	// not cosmetic: buildIPSecStartPayload feeds eap_enabled (which is what
	// gates the eap_users block — a twin with copied ipsec_eap_users but
	// eap_enabled=false rejects every EAP login), pq_safe/ppk_id/
	// ppk_secret_encrypted (PQ-Safe silently degraded to classical),
	// mobike/encap (iOS/Android handoff + NAT-T keepalive), mode,
	// start_action, esp_lifetime, remote_addrs and local_ts/remote_ts
	// (an empty local_ts defaults to full-tunnel 0.0.0.0/0, so a narrowed
	// source silently became a full-tunnel clone) straight into swanctl.conf.
	//
	// psk_encrypted and ppk_secret_encrypted are copied VERBATIM, exactly as
	// SyncInterfaceFieldsToClone does: they are SHARED secrets (the client
	// profile carries the identical value), and no interface-level re-seal
	// pass exists — reEncryptIPSecConnectionSecretsForAgent walks
	// ipsec_connections and ipsec_eap_users only. Re-sealing them here while
	// the reconcile copies them verbatim would make the reconcile guard fire
	// on every backstop tick: changed=true forever, i.e. a swanctl re-deploy
	// storm on the clone.
	//
	// local_id_type travels with local_id (which this INSERT already copies);
	// reconcileIPSecPublicCerts rewrites local_id/public_cert_domain but never
	// the type, so copying it keeps the pair consistent and cannot fight the
	// reconcile (the reconcile does not touch it).
	//
	// Deliberately NOT copied — leaving these to the existing re-home /
	// re-issue machinery, because an address or identity copied verbatim onto
	// a different agent is worse than a missing field:
	//   public_cert_domain  — assigned per-clone by reconcileIPSecPublicCerts
	//                         (triggered at the end of this function).
	//   address, local_addrs — agent-bound local addresses; the reconcile
	//                         excludes them too and there is no re-home step
	//                         for them (see the report accompanying this change).
	//   status/is_running/last_error — runtime state, reset to a clean stop.
	targetName := ms.migrationTargetName(ctx, db, req, "ipsec_interfaces")
	var targetInterfaceID int
	err := db.QueryRowContext(ctx, `
		INSERT INTO ipsec_interfaces
			(agent_id, interface_name, description, interface_type, interface_role, interface_mode,
			 listen_address, listen_port, nat_traversal, nat_port,
			 dpd_delay, dpd_timeout, dpd_action,
			 auth_method, local_auth_method, remote_auth_method,
			 local_id, local_id_type, remote_id, remote_addrs,
			 ca_id, local_cert_id, local_key_encrypted, psk_encrypted,
			 send_cert, send_cert_request,
			 ike_version, ike_proposals, ike_lifetime, rekey_time, rekey_margin, rekey_fuzz,
			 esp_proposals, esp_lifetime, child_sa_lifetime,
			 mode, compress, fragmentation, mobike, encap, replay_window,
			 start_action, close_action, local_ts, remote_ts,
			 eap_enabled, eap_identity, eap_method,
			 pq_safe, ppk_required, ppk_id, ppk_secret_encrypted,
			 virtual_ip_pool, virtual_ip_pool_ipv6, push_dns, push_routes,
			 overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			 status, is_running, autostart,
			 created_by, created_at, updated_at)
		SELECT $1, $3, description, interface_type, interface_role, interface_mode,
			listen_address, listen_port, nat_traversal, nat_port,
			dpd_delay, dpd_timeout, dpd_action,
			auth_method, local_auth_method, remote_auth_method,
			local_id, local_id_type, remote_id, remote_addrs,
			ca_id, local_cert_id, local_key_encrypted, psk_encrypted,
			send_cert, send_cert_request,
			ike_version, ike_proposals, ike_lifetime, rekey_time, rekey_margin, rekey_fuzz,
			esp_proposals, esp_lifetime, child_sa_lifetime,
			mode, compress, fragmentation, mobike, encap, replay_window,
			start_action, close_action, local_ts, remote_ts,
			eap_enabled, eap_identity, eap_method,
			pq_safe, ppk_required, ppk_id, ppk_secret_encrypted,
			virtual_ip_pool, virtual_ip_pool_ipv6, push_dns, push_routes,
			overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			'inactive', false, autostart,
			created_by, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM ipsec_interfaces WHERE id = $2
		RETURNING id`,
		req.TargetAgentID, req.InterfaceID, targetName,
	).Scan(&targetInterfaceID)
	if err != nil {
		return fmt.Errorf("failed to copy IPSec interface: %w", err)
	}

	// Track the freshly-inserted target interface so every subsequent
	// error branch can call rollbackIPSec(rb) for a complete cleanup.
	rb := rollbackInfo{TargetInterfaceID: targetInterfaceID, notDeployed: true}

	// Re-point overlay_provider_interface_id via shared heuristic
	// (see applyTwinOverlayProvider). Replaces the previous explicit-
	// override-only path; cross-agent dangling refs were the silent
	// "tunnel up but whatismyip shows home IP" symptom on cloned
	// overlay_clients interfaces.
	if err := ms.applyTwinOverlayProvider(ctx, db,
		"ipsec_interfaces", req.InterfaceID,
		"ipsec_interfaces", targetInterfaceID,
		req.TargetAgentID, req.TargetOverlayProviderID); err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return err
	}

	ms.updateJobProgress(job.ID, 25, "Copying connections...")

	// Copy connections.
	//
	// Same principle as the interface INSERT above: every column the twin
	// reconcile (IPSecSQL.SyncConnectionFieldsToClone) treats as
	// source-of-truth must already be right at birth. The six columns added
	// here were all missing and all user-authored:
	//   description      — the admin's own label for the connection.
	//   remote_id_type   — the IKE ID type that qualifies remote_id (which IS
	//                      copied); without it the clone falls back to the
	//                      'any' default and matches a different identity than
	//                      the source.
	//   server_networks  — the networks announced to this client. Empty on the
	//                      clone means the client reaches nothing behind the
	//                      twin until the first reconcile tick repairs it.
	//   device_type      — drives the generated mobile profile (ios/android/…);
	//                      defaulting to 'mobile' hands out the wrong profile.
	//   rekey_time       — per-connection rekey schedule override.
	//   expires_at       — the connection's expiry; a clone born without it
	//                      never expires, i.e. it outlives the source grant.
	//
	// virtual_ip / virtual_ip_ipv6 are copied here but immediately re-homed by
	// rehomeIPSecClone below (they carry addresses out of the SOURCE pool);
	// the reconcile deliberately never syncs them back. psk_encrypted /
	// eap_password_encrypted are re-sealed for the target agent by
	// reEncryptIPSecConnectionSecretsForAgent, and remote_cert_id is repointed
	// at the clone's own mirrored cert by cloneIPSecPKIForInterface.
	// ppk_id / ppk_secret_encrypted are copied verbatim: the client uses one
	// profile against source and clone, so both must hold its PPK, and the
	// secret is sealed with the gateway master key, not an agent key.
	_, err = db.ExecContext(ctx, `
		INSERT INTO ipsec_connections
			(interface_id, connection_name, description,
			 remote_id, remote_id_type, remote_address, remote_port,
			 local_ts, remote_ts, connection_type, start_action, close_action, dpd_action,
			 auth_method, remote_cert_id, psk_encrypted,
			 eap_identity, eap_password_encrypted,
			 virtual_ip, virtual_ip_ipv6, request_virtual_ip,
			 user_id, device_type, peer_networks, server_networks,
			 rekey_time, expires_at, ppk_id, ppk_secret_encrypted,
			 created_at, updated_at)
		SELECT $1, connection_name, description,
			remote_id, remote_id_type, remote_address, remote_port,
			local_ts, remote_ts, connection_type, start_action, close_action, dpd_action,
			auth_method, remote_cert_id, psk_encrypted,
			eap_identity, eap_password_encrypted,
			virtual_ip, virtual_ip_ipv6, request_virtual_ip,
			user_id, device_type, peer_networks, server_networks,
			rekey_time, expires_at, ppk_id, ppk_secret_encrypted,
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
	if err := ms.copyIPSecConnectionBypassNetworks(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return fmt.Errorf("failed to copy IPSec bypass networks: %w", err)
	}

	// Copy ipsec_eap_users rows so EAP-authenticated tunnels still find
	// their usernames on the clone interface. Keyed by interface_id
	// (CASCADE FK). Without this an EAP-MSCHAPv2/EAP-MD5 IPSec setup
	// loses every configured user when twinned. The password blob is copied
	// VERBATIM and must stay that way — it is MASTER-key material, and the
	// master key is one gateway-wide key, so the clone's agent is irrelevant
	// to it. See the closing note in reEncryptIPSecConnectionSecretsForAgent.
	if err := ms.copyIPSecEAPUsers(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return fmt.Errorf("failed to copy IPSec EAP users: %w", err)
	}

	// Cross-agent twin: the bulk copy of ipsec_connections above carried the
	// PSK / EAP-password blobs of the SOURCE agent. Re-seal those two columns
	// for the target agent so they are decryptable on the clone; it must run
	// AFTER the connection copy above.
	//
	// It touches ipsec_connections ONLY. ipsec_eap_users.password_encrypted is
	// deliberately NOT re-sealed — running it through the agent-key re-seal is
	// what once left clones with a blob their master-key-only reader could not
	// open, so every EAP login on the clone failed silently. Do not extend the
	// helper back onto that table.
	if err := ms.gateway.reEncryptIPSecConnectionSecretsForAgent(ctx, db, targetInterfaceID, req.SourceAgentID, req.TargetAgentID); err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return err
	}

	// Re-home the clone's virtual-IP pool + connection virtual IPs onto
	// the address override (host part preserved). Must run before deploy.
	if req.Mode == "clone" {
		ms.rehomeIPSecClone(ctx, db, req, targetInterfaceID)
	}

	// Remap IPSec connection routing rules (overlay_clients specific)
	ms.updateJobProgress(job.ID, 40, "Remapping connection routing rules...")
	if err := ms.remapIPSecConnectionRoutingRules(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return fmt.Errorf("failed to copy IPSec routing rules: %w", err)
	}

	// Save rollback data
	rbJSON, _ := json.Marshal(rb)
	_, _ = db.ExecContext(ctx, `UPDATE interface_migration_jobs SET target_interface_id = $1, rollback_data = $2 WHERE id = $3`,
		targetInterfaceID, rbJSON, job.ID)

	// Clone + deploy the CA / server cert / per-connection remote certs so
	// the target agent owns an identical, working PKI before the interface
	// is deployed (without this the clone cannot do certificate auth).
	rb.notDeployed = false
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
		logIncompleteRead("the cloned IPSec connections", rows, err)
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
// makes the call idempotent on re-runs.
//
// password_encrypted is carried VERBATIM, and no companion re-seal pass runs
// on it: it is a MASTER-key envelope (EncryptedString), and the only reader
// (getIPSecEAPUsers) opens it with the master key and nothing else. The master
// key is gateway-wide, so the verbatim copy is readable on every agent. An
// agent-key re-seal here produces a credential the clone cannot open and every
// EAP login fails with no error anywhere — see reEncryptIPSecConnectionSecretsForAgent.
func (ms *MigrationService) copyIPSecEAPUsers(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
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
		return err
	}
	if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d IPSec EAP users", affected)
	}
	return nil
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
func (ms *MigrationService) copyIPSecConnectionBypassNetworks(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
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
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		logger.Info("[MigrationService] copied %d IPSec bypass/excluded network rows", n)
	}
	return nil
}

// remapIPSecConnectionRoutingRules copies the source connections' exit-selection
// rules onto the cloned connections, mapping old ipsec_connection_id to the new
// connection ids via connection_name (unique per interface — the same key the
// bypass copy and the autosync engine use).
//
// Two defects made this a no-op for every IPSec twin ever created:
//
//  1. server_interface_id was set to the TARGET IPSEC INTERFACE id. That column
//     has an FK to wireguard_interfaces(id) — never to ipsec_interfaces — so the
//     statement aborted with a foreign-key violation on every run, and the error
//     was only logged. Confirmed against the live schema: every one of the 15
//     real IPSec rules points at the owning agent's overlay_providers WireGuard
//     interface (wgVPNProviders*), and the ipsec_interfaces id space (7..31) does
//     not even overlap the wireguard_interfaces id space (>= 85), so the insert
//     could never accidentally succeed. The correct value is the CLONE AGENT's
//     provider interface — resolved below, primarily from the clone's own
//     overlay_provider_interface_id (already re-pointed by applyTwinOverlayProvider,
//     which runs before this function), with an agent_id lookup as fallback.
//
//  2. The cross-agent check read wireguard_interfaces with an ipsec_interfaces id
//     (WireGuardSQL.GetInterfaceAgentID), so both lookups returned "" and
//     isCrossAgent was always false — meaning that, had the insert worked, it
//     would have copied the source's routing_provider_peer_id / openvpn_exit_id
//     verbatim onto another agent, installing dangling exit bindings. The agent ids now come from ipsec_interfaces.
//
// The exit BINDINGS stay NULL cross-agent: an exit id names a row hosted by the
// source's agent, and the routing engine re-selects the clone's own exit on
// connect. Only the user-authored POLICY crosses over.
func (ms *MigrationService) remapIPSecConnectionRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
	// Nothing to remap when the source has no enabled rules — skip before the
	// provider lookup so plain server interfaces produce no warning noise.
	var sourceRules int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM peer_routing_rules prr
		JOIN ipsec_connections c ON prr.ipsec_connection_id = c.id
		WHERE c.interface_id = $1 AND prr.enabled = true`, sourceInterfaceID).Scan(&sourceRules); err != nil {
		return fmt.Errorf("count rules of interface %d: %w", sourceInterfaceID, err)
	}
	if sourceRules == 0 {
		return nil
	}

	var sourceAgentID string
	if err := db.QueryRowContext(ctx,
		"SELECT agent_id FROM ipsec_interfaces WHERE id = $1", sourceInterfaceID).Scan(&sourceAgentID); err != nil {
		return fmt.Errorf("read source interface %d: %w", sourceInterfaceID, err)
	}
	var targetAgentID string
	var targetProviderID sql.NullInt64
	if err := db.QueryRowContext(ctx,
		"SELECT agent_id, overlay_provider_interface_id FROM ipsec_interfaces WHERE id = $1",
		targetInterfaceID).Scan(&targetAgentID, &targetProviderID); err != nil {
		return fmt.Errorf("read target interface %d: %w", targetInterfaceID, err)
	}
	isCrossAgent := sourceAgentID != targetAgentID

	serverInterfaceID, err := ms.resolveIPSecRuleServerInterface(ctx, db, targetProviderID, targetAgentID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err != nil {
		logger.Warning("[MigrationService] IPSec routing-rule remap: no overlay_providers WireGuard interface on agent %s "+
			"(clone interface %d) — %d source rule(s) NOT remapped; the routing engine will create them once a provider exists: %v",
			targetAgentID, targetInterfaceID, sourceRules, err)
		return nil
	}

	// ON CONFLICT arbiter = idx_peer_routing_rules_unique_ipsec, a PARTIAL unique
	// index on (ipsec_connection_id) WHERE ipsec_connection_id IS NOT NULL AND
	// enabled = true. The predicate MUST be repeated here or Postgres will not
	// match the index. DO UPDATE (not DO NOTHING) makes a re-run of the job
	// re-assert the source policy on an already-created rule, while leaving
	// server_interface_id and the live exit binding — both owned by the routing
	// engine on the clone's side — untouched.
	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, ipsec_connection_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 openvpn_exit_id, protocol_preference, priority,
			 enabled, created_at, updated_at)
		SELECT $1, new_conn.id,
			CASE WHEN $4 THEN NULL ELSE prr.routing_provider_peer_id END,
			prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'ipsec'), COALESCE(prr.exit_protocol, 'wireguard'),
			CASE WHEN $4 THEN NULL ELSE prr.openvpn_exit_id END,
			COALESCE(prr.protocol_preference, 'any'), COALESCE(prr.priority, 0),
			prr.enabled, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_routing_rules prr
		JOIN ipsec_connections old_conn ON prr.ipsec_connection_id = old_conn.id
		JOIN ipsec_connections new_conn ON new_conn.connection_name = old_conn.connection_name
			AND new_conn.interface_id = $2
		WHERE old_conn.interface_id = $3
			AND prr.enabled = true
		ON CONFLICT (ipsec_connection_id) WHERE ipsec_connection_id IS NOT NULL AND enabled = true
		DO UPDATE SET
			routing_policy               = EXCLUDED.routing_policy,
			round_robin_region           = EXCLUDED.round_robin_region,
			round_robin_interval_seconds = EXCLUDED.round_robin_interval_seconds,
			protocol_preference          = EXCLUDED.protocol_preference,
			priority                     = EXCLUDED.priority,
			updated_at                   = CURRENT_TIMESTAMP
		WHERE
			peer_routing_rules.routing_policy               IS DISTINCT FROM EXCLUDED.routing_policy               OR
			peer_routing_rules.round_robin_region           IS DISTINCT FROM EXCLUDED.round_robin_region           OR
			peer_routing_rules.round_robin_interval_seconds IS DISTINCT FROM EXCLUDED.round_robin_interval_seconds OR
			peer_routing_rules.protocol_preference          IS DISTINCT FROM EXCLUDED.protocol_preference          OR
			peer_routing_rules.priority                     IS DISTINCT FROM EXCLUDED.priority`,
		serverInterfaceID, targetInterfaceID, sourceInterfaceID, isCrossAgent)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	logger.Info("[MigrationService] Remapped %d/%d IPSec connection routing rules onto clone interface %d "+
		"(server_interface_id=%d, cross-agent=%v)",
		affected, sourceRules, targetInterfaceID, serverInterfaceID, isCrossAgent)
	return nil
}

// resolveIPSecRuleServerInterface returns the wireguard_interfaces id that a
// peer_routing_rules row for an IPSec connection on the CLONE must carry in
// server_interface_id.
//
// peer_routing_rules.server_interface_id has an FK to wireguard_interfaces(id).
// For IPSec (and OpenVPN) every live rule points at the OWNING AGENT's
// overlay_providers interface (wgVPNProviders*) — never at a protocol interface
// of its own kind. The clone's ipsec_interfaces.overlay_provider_interface_id is
// already re-pointed at that interface by applyTwinOverlayProvider, so it is the
// authoritative source; the agent_id lookup only covers the case where the source
// interface had no provider binding at all (applyTwinOverlayProvider then leaves
// the column NULL). Live data has exactly one overlay_providers interface per
// agent, so the fallback is unambiguous.
func (ms *MigrationService) resolveIPSecRuleServerInterface(
	ctx context.Context, db *sql.DB, cloneProviderID sql.NullInt64, cloneAgentID string,
) (int, error) {
	if cloneProviderID.Valid && cloneProviderID.Int64 > 0 {
		return int(cloneProviderID.Int64), nil
	}
	var id int
	err := db.QueryRowContext(ctx, `
		SELECT id FROM wireguard_interfaces
		WHERE agent_id = $1 AND interface_role = 'overlay_providers'
		ORDER BY id
		LIMIT 1`, cloneAgentID).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("resolve overlay_providers interface for agent %s: %w", cloneAgentID, err)
	}
	return id, nil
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
