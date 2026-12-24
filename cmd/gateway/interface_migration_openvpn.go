package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// OpenVPN migration -- split out of interface_migration_service.go for cohesion.
// Pure same-package relocation, no logic change.

// ============================================================================
// OpenVPN Migration
// ============================================================================

func (ms *MigrationService) previewOpenVPN(ctx context.Context, db *sql.DB, req MigrationRequest) (*MigrationPreview, error) {
	var name, role string
	var port int
	err := db.QueryRowContext(ctx, `SELECT interface_name, COALESCE(interface_role, 'server'), COALESCE(listen_port, 1194)
		FROM openvpn_interfaces WHERE id = $1 AND agent_id = $2`, req.InterfaceID, req.SourceAgentID).Scan(&name, &role, &port)
	if err != nil {
		return nil, fmt.Errorf("source OpenVPN interface not found: %w", err)
	}

	var clientsCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM openvpn_clients WHERE interface_id = $1`, req.InterfaceID).Scan(&clientsCount)

	targetPort := port
	if req.PortOverride > 0 {
		targetPort = req.PortOverride
	}

	var conflicts []MigrationConflict
	var portConflict int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM openvpn_interfaces WHERE agent_id = $1 AND listen_port = $2`,
		req.TargetAgentID, targetPort).Scan(&portConflict)
	if portConflict > 0 {
		nextPort := ms.findNextFreePortOpenVPN(db, req.TargetAgentID, targetPort)
		conflicts = append(conflicts, MigrationConflict{
			Type:    "port",
			Message: fmt.Sprintf("Port %d already in use, will use %d", targetPort, nextPort),
		})
		targetPort = nextPort
	}

	var warnings []string
	warnings = append(warnings, "PKI material (CA, server cert, client certs, DH params) will be copied -- all existing clients work immediately")
	if clientsCount > 0 && req.Mode == "move" {
		warnings = append(warnings, fmt.Sprintf("%d clients will need updated .ovpn config if server address changes", clientsCount))
	}

	// Resolve the clone's own subnets here too, with the same planner Execute
	// uses. Without this the twin dialog previews zero conflicts and the POST
	// then fails with a 400 for an exhausted or already-taken network.
	if req.Mode == "clone" {
		cloneV4, cloneV6, planErr := ms.planOpenVPNCloneNetworks(ctx, db, req)
		switch {
		case planErr != nil:
			conflicts = append(conflicts, MigrationConflict{Type: "subnet", Message: planErr.Error()})
		default:
			if cloneV4 != "" {
				warnings = append(warnings, fmt.Sprintf("Clone will be re-homed onto IPv4 network %s (clients keep their host part)", cloneV4))
			}
			if cloneV6 != "" {
				warnings = append(warnings, fmt.Sprintf("Clone will be re-homed onto IPv6 prefix %s (clients keep their host part)", cloneV6))
			}
		}
	}

	return &MigrationPreview{
		Interface:      MigrationInterfaceInfo{Name: name, Role: role, Protocol: "openvpn", CurrentPort: port},
		TargetPort:     targetPort,
		PeersCount:     clientsCount,
		PKIItemsCount:  1, // CA
		Conflicts:      conflicts,
		Warnings:       warnings,
		EstimatedSteps: 3 + clientsCount,
	}, nil
}

// migrationTargetName returns the interface name for the clone: the
// caller's NameOverride when set, otherwise the source interface's own
// name (which is fine, since the clone lives on a different agent).
// table is a fixed protocol-specific interface table — no injection.
// migrationTargetName returns the interface_name for the clone row.
// Without an explicit NameOverride it reuses the source name; that
// works for cross-agent twins (source and clone live on different
// agents so UNIQUE(agent_id, interface_name) does not fire), but
// breaks the second time around if a previous twin under the same
// name is still in the target agent's namespace -- the INSERT then
// raises pq: duplicate key value, the migration aborts with a raw
// PG error and the operator is left without a clean retry path.
// To make the failure mode survivable, we probe the target table
// for the auto-derived name and, on collision, append "-2", "-3", ...
// until we find a free slot. NameOverride still wins verbatim so
// the operator can pick whatever they want.
//
// Interface names are unique across all sites and protocols. A move keeps the
// source's name (the source goes away); a clone gets the first free "-2",
// "-3", ... variant, checked against every interface, not just the target
// agent's.
func (ms *MigrationService) migrationTargetName(ctx context.Context, db *sql.DB, req MigrationRequest, table string) string {
	if n := strings.TrimSpace(req.NameOverride); n != "" {
		return n
	}
	var base string
	_ = db.QueryRowContext(ctx, "SELECT interface_name FROM "+table+" WHERE id = $1", req.InterfaceID).Scan(&base)
	if base == "" || req.Mode != "clone" {
		return base
	}
	name := base
	for i := 2; i < 100; i++ {
		name = fmt.Sprintf("%s-%d", base, i)
		if !interfaceNameTakenGlobally(ctx, db, name) {
			return name
		}
	}
	return name
}

func (ms *MigrationService) migrateOpenVPN(ctx context.Context, job *MigrationJob, db *sql.DB, req MigrationRequest) error {
	ms.updateJobProgress(job.ID, 5, "Copying OpenVPN interface...")

	targetPort := ms.resolveTargetPort(ctx, db, req, "openvpn_interfaces")
	targetName := ms.migrationTargetName(ctx, db, req, "openvpn_interfaces")

	// Copy interface ($4 = target name: the caller's NameOverride when
	// set, otherwise the source interface name).
	//
	// The column list must cover EVERY user-authored server setting, i.e. exactly
	// the set OpenVPNSQL.SyncInterfaceFieldsToClone reconciles (path C). A column
	// omitted here does not stay "unset" -- it silently takes the TABLE DEFAULT,
	// which is a different value than the source's, so the clone is born wrong and
	// only converges on the next reconcile tick. Two of those defaults are outright
	// breaking:
	//   tls_mode   DEFAULT 'tls-crypt'  -- a source on 'tls-auth' cloned as
	//              'tls-crypt' deploys a server config whose control-channel
	//              protection does not match the .ovpn its clients already hold,
	//              so NO cloned client can complete a TLS handshake. deployOpenVPN-
	//              ToAgent re-reads tls_mode from THIS row, so the wrong value is
	//              shipped straight to the agent.
	//   crl_verify DEFAULT true         -- a source with revocation checking off
	//              clones with it on, and the clone rejects every client as soon
	//              as its CRL is stale.
	// tls_crypt_v2_server_key is copied for the same reason: the clone reuses the
	// SOURCE wrapping key (that is what keeps the already-issued per-client v2 keys
	// valid), and deployOpenVPNToAgent reads it back from this row.
	//
	// Deliberately NOT copied: identity (agent_id, interface_name), re-homed
	// addressing (listen_port via $2, server_network* -- rehomeOpenVPNClone),
	// agent-side paths and runtime state (config_file_path, config_file_mtime,
	// log_file, status_file, status, process_id, systemd_enabled).
	var targetInterfaceID int
	err := db.QueryRowContext(ctx, `
		INSERT INTO openvpn_interfaces
			(agent_id, interface_name, interface_type, interface_role, interface_mode,
			 listen_address, listen_port, protocol, device_type, topology,
			 server_network, server_network_ipv6, push_routes, push_dns, push_options,
			 ca_id, server_cert, server_key_encrypted, dh_params, tls_auth_key, tls_crypt_key,
			 crl_verify, auth_type, auth_user_pass_verify, auth_user_pass_optional,
			 username_as_common_name,
			 cipher, auth_digest, tls_version_min, tls_cipher, tls_mode, tls_crypt_v2_server_key,
			 keepalive_interval, keepalive_timeout, max_clients,
			 duplicate_cn, client_to_client, compress,
			 log_verbosity, status_interval,
			 management_address, management_port, management_password_encrypted,
			 client_connect_script, client_disconnect_script, up_script, down_script,
			 learn_address_script,
			 autostart, enable_rotation, status, config_file_path,
			 overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			 persist_key, persist_tun, tun_mtu, description,
			 created_at, updated_at)
		SELECT $1, $4, interface_type, interface_role, interface_mode,
			listen_address, $2, protocol, device_type, topology,
			server_network, server_network_ipv6, push_routes, push_dns, push_options,
			ca_id, server_cert, server_key_encrypted, dh_params, tls_auth_key, tls_crypt_key,
			crl_verify, auth_type, auth_user_pass_verify, auth_user_pass_optional,
			username_as_common_name,
			cipher, auth_digest, tls_version_min, tls_cipher, tls_mode, tls_crypt_v2_server_key,
			keepalive_interval, keepalive_timeout, max_clients,
			duplicate_cn, client_to_client, compress,
			log_verbosity, status_interval,
			management_address, management_port, management_password_encrypted,
			client_connect_script, client_disconnect_script, up_script, down_script,
			learn_address_script,
			autostart, enable_rotation, 'inactive', NULL,
			overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			persist_key, persist_tun, tun_mtu, description,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM openvpn_interfaces WHERE id = $3
		RETURNING id`,
		req.TargetAgentID, targetPort, req.InterfaceID, targetName,
	).Scan(&targetInterfaceID)
	if err != nil {
		return fmt.Errorf("failed to copy OpenVPN interface: %w", err)
	}

	// Track the freshly-inserted target interface so every subsequent
	// error branch can call rollbackOpenVPN(rb) for a complete cleanup.
	rb := rollbackInfo{TargetInterfaceID: targetInterfaceID, notDeployed: true}

	// Re-point overlay_provider_interface_id via shared heuristic
	// (see applyTwinOverlayProvider). Replaces the previous explicit-
	// override-only path which left cross-agent dangling refs when the
	// operator did not pre-pick a provider in the twin dialog.
	if err := ms.applyTwinOverlayProvider(ctx, db,
		"openvpn_interfaces", req.InterfaceID,
		"openvpn_interfaces", targetInterfaceID,
		req.TargetAgentID, req.TargetOverlayProviderID); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return err
	}

	ms.updateJobProgress(job.ID, 25, "Copying clients...")

	// Copy clients.
	//
	// The column list mirrors the set OpenVPNSQL.SyncClientFieldsToClone reconciles
	// (path C), so the clone's clients are correct at birth instead of converging a
	// tick later. Previously omitted and therefore silently defaulted:
	//   client_type          DEFAULT 'client' -- a 'mobile'/'server' client cloned as
	//                        'client' gets the wrong CCD tunnel treatment.
	//   client_country_code  DEFAULT NULL     -- this is the input to the geo_nearest
	//                        exit selector; without it the clone's routing rule has no
	//                        country to sort exits by.
	//   persistent_tunnel / push_reset / ifconfig_push_netmask -- CCD render inputs.
	//   certificate_revoked* -- a revoked client would come back to life on the clone.
	//   tls_crypt_v2_client_key -- stored verbatim (a wrapped PEM blob, not an agent
	//                        envelope) and valid on the clone because the clone reuses
	//                        the source's v2 wrapping key. Without it a tls-crypt-v2
	//                        client cannot open the clone's control channel at all.
	//   certificate_fingerprint / _issued_at / _expires_at / expires_at -- metadata of
	//                        the very certificate copied verbatim two columns over.
	//
	// Deliberately NOT copied: static_ip and the runtime/per-side columns. static_ip
	// carries an address out of the SOURCE pool and is written afterwards, re-based
	// onto the clone's own subnet, by seedOpenVPNCloneClientState. assigned_ipv6 is
	// agent-reported (backfilled from the clone's own status), config_file is
	// regenerated, template_id is interface-scoped and re-mapped separately, and the
	// byte/connection counters are telemetry of the clone's own traffic.
	_, err = db.ExecContext(ctx, `
		INSERT INTO openvpn_clients
			(interface_id, client_name, user_id, client_type,
			 certificate_cn, certificate_serial, certificate_fingerprint,
			 certificate_pem, private_key_encrypted,
			 certificate_issued_at, certificate_expires_at, expires_at,
			 certificate_revoked, certificate_revoked_at, certificate_revoked_reason,
			 tls_crypt_v2_client_key,
			 assigned_ip, assigned_ip_ipv6, push_routes, iroute,
			 push_reset, ifconfig_push_netmask, persistent_tunnel, client_country_code,
			 ccd_config, created_at, updated_at)
		SELECT $1, client_name, user_id, client_type,
			certificate_cn, certificate_serial, certificate_fingerprint,
			certificate_pem, private_key_encrypted,
			certificate_issued_at, certificate_expires_at, expires_at,
			certificate_revoked, certificate_revoked_at, certificate_revoked_reason,
			tls_crypt_v2_client_key,
			assigned_ip, assigned_ip_ipv6, push_routes, iroute,
			push_reset, ifconfig_push_netmask, persistent_tunnel, client_country_code,
			ccd_config, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM openvpn_clients WHERE interface_id = $2`,
		targetInterfaceID, req.InterfaceID)
	if err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to copy OpenVPN clients: %w", err)
	}

	// Per-interface client templates (openvpn_client_templates). User-authored
	// interface-level settings that no protocol copied: a twin's "new client from
	// template" list was empty, and any client carrying template_id pointed at a row
	// owned by the SOURCE interface.
	if err := ms.copyOpenVPNClientTemplates(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to copy OpenVPN client templates: %w", err)
	}

	// The interface server key and client private keys were copied
	// verbatim — still enveloped with the SOURCE agent's key and thus
	// undecryptable on the clone agent. Re-encrypt them for the target.
	{
		srcAgentID, err := repository.NewOpenVPNSQL(db).GetInterfaceAgentID(ctx, req.InterfaceID)
		if err == nil {
			err = ms.reEncryptOpenVPNKeysForTargetAgent(ctx, db, srcAgentID, req.TargetAgentID, targetInterfaceID)
		}
		if err != nil {
			ms.rollbackOpenVPN(ctx, db, rb)
			return err
		}
	}

	// Mirror the WG-side copyPeerBypassNetworks for the openvpn_client_id
	// branch of peer_bypass_networks. Without this, every cloned OpenVPN
	// overlay_clients client started its life on the twin with ZERO
	// excluded networks (the table rows were only created against the
	// SOURCE client id and the twin's client.id had no matching rows).
	// The CCD-updater then computed an empty route-set, the agent pushed
	// only a bare DNS host route, and the resulting tunnel was up but
	// carried no default-route redirect — exactly the "whatismyip = home
	// IP" symptom on the powerhouse clone.
	if err := ms.copyOpenVPNClientBypassNetworks(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to copy OpenVPN client bypass networks: %w", err)
	}

	// Mirror the WG-side copy of interface_pool_assignments rows so an
	// OpenVPN overlay_clients twin keeps the same exit-pool routing
	// preferences as its source. Filtered by interface_vpn_type='openvpn'
	// to be defensive against numeric-id collisions across the multi-
	// protocol assignments table. IPSec deliberately omitted (table
	// CHECK constraint forbids 'ipsec').
	if err := ms.copyInterfacePoolAssignmentsForType(ctx, db, req.InterfaceID, targetInterfaceID, "openvpn"); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to copy exit pool assignments: %w", err)
	}

	// Re-home the clone's interface subnet + client IPs onto the
	// address override (host part preserved). Must run before deploy:
	// deployOpenVPNToAgent re-reads server_network from this row and ships
	// whatever it finds, so a failed re-home must abort the migration rather
	// than deploy the clone on the source's subnet.
	if req.Mode == "clone" {
		if err := ms.rehomeOpenVPNClone(ctx, db, req, targetInterfaceID); err != nil {
			ms.rollbackOpenVPN(ctx, db, rb)
			return fmt.Errorf("failed to re-home OpenVPN clone networks: %w", err)
		}
	}

	// Remap OpenVPN client routing rules (overlay_clients specific)
	ms.updateJobProgress(job.ID, 40, "Remapping client routing rules...")
	if err := ms.remapOpenVPNClientRoutingRules(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to copy OpenVPN routing rules: %w", err)
	}

	// Authoritative per-client seeding: routing rules with a valid
	// server_interface_id, plus the address-bearing fields re-based onto the clone's
	// own subnet. This MUST run after remapOpenVPNClientRoutingRules (whose INSERT
	// cannot succeed, see seedOpenVPNCloneClientState) and after rehomeOpenVPNClone
	// (which fixes the clone's server_network first).
	if err := ms.seedOpenVPNCloneClientState(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to seed OpenVPN clone client state: %w", err)
	}

	// Normalize the clone's push_dns / push_routes onto the CLONE agent's resolver.
	// Copied verbatim they still carry the SOURCE agent's CoreDNS address, so every
	// cloned client would be pushed a resolver on the wrong host (and the matching
	// /32 host route to it) until the first reconcile tick repaired it. This is the
	// same normalization the twin backstop applies, so it converges to the identical
	// value and the first tick is a genuine no-op.
	if _, err := ms.gateway.syncOpenVPNInterfacePushSets(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to normalize OpenVPN clone push sets: %w", err)
	}

	// Save rollback data
	rbJSON, _ := json.Marshal(rb)
	_, _ = db.ExecContext(ctx, `UPDATE interface_migration_jobs SET target_interface_id = $1, rollback_data = $2 WHERE id = $3`,
		targetInterfaceID, rbJSON, job.ID)

	// Clone the CA onto the target agent and repoint ca_id so the clone
	// interface owns a target-agent-side CA row. Without this the bulk
	// INSERT above copied ca_id verbatim, leaving a dangling cross-agent
	// reference (the deploy still works because keys travel plaintext
	// over the WS, but every later CA op — revoke→CRL, manual cert
	// issuance, rotation — would hit the source agent's row).
	rb.notDeployed = false
	ms.updateJobProgress(job.ID, 45, "Cloning OpenVPN PKI to target agent...")
	if err := ms.gateway.cloneOpenVPNPKIForInterface(ctx, db, req.InterfaceID, targetInterfaceID, req.TargetAgentID); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to clone OpenVPN PKI: %w", err)
	}

	// Deploy to agent
	ms.updateJobProgress(job.ID, 50, "Deploying OpenVPN to target agent...")
	ms.updateJobStatus(job.ID, "deploying", "")

	if err := ms.deployOpenVPNToAgent(ctx, db, req.TargetAgentID, targetInterfaceID); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to deploy OpenVPN: %w", err)
	}

	// Trigger the overlay-routing engine for each cloned client so the
	// agent writes a proper CCD on disk (redirect-gateway def1, IPv6
	// ::/0 push, DNS host route, excluded/bypass routes). Without this
	// the twin clients had a complete openvpn_clients row + a complete
	// peer_bypass_networks set (after H1) but the agent's ccd/ dir
	// stayed empty -- the existing twin-deploy only writes a CCD when
	// the raw push_routes/iroute columns are non-empty, which they
	// aren't for overlay_clients (the routes are computed at runtime
	// from the bypass set + interface defaults).
	// triggerExcludedNetworkCCDUpdate is the same code path the normal
	// "add client" UI flow takes, so the result is bit-identical to a
	// freshly-created client. Best-effort per client: a failing CCD
	// update is logged but does not roll back the migration.
	ms.updateJobProgress(job.ID, 80, "Triggering overlay-routing engine for cloned clients...")
	{
		rows, err := db.QueryContext(ctx,
			"SELECT id FROM openvpn_clients WHERE interface_id = $1", targetInterfaceID)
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
				_ = ms.gateway.triggerExcludedNetworkCCDUpdate(ctx, cid)
			}
			if len(clonedIDs) > 0 {
				logger.Info("[MigrationService] Triggered overlay-routing/CCD update for %d cloned OpenVPN clients", len(clonedIDs))
			}
		}
		logIncompleteRead("the cloned OpenVPN clients", rows, err)
	}

	ms.updateJobProgress(job.ID, 85, "OpenVPN deployed successfully")
	return nil
}

// copyOpenVPNClientTemplates copies the source interface's client templates onto
// the clone and re-points any cloned client's template_id at the clone-side row.
//
// openvpn_client_templates.interface_id is FK'd to openvpn_interfaces, so the
// source's rows can never be reached from the clone: without this a twin's client
// templates simply did not exist, and a cloned client that referenced one carried a
// template_id belonging to the SOURCE interface. UNIQUE (interface_id,
// template_name) makes the copy idempotent, so a redeploy/retry does not duplicate.
//
// The clone-side id is unknown at INSERT time, hence the second statement joins the
// two template sets back together by template_name (unique per interface).
func (ms *MigrationService) copyOpenVPNClientTemplates(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
	res, err := db.ExecContext(ctx, `
		INSERT INTO openvpn_client_templates
			(template_name, interface_id, tunnel_type, redirect_gateway,
			 push_routes, iroute, push_dns, push_options, client_type,
			 keepalive_ping, keepalive_timeout, push_reset, description,
			 bypass_networks, excluded_networks, default_username, default_password,
			 created_by, created_at, updated_at)
		SELECT template_name, $1, tunnel_type, redirect_gateway,
			push_routes, iroute, push_dns, push_options, client_type,
			keepalive_ping, keepalive_timeout, push_reset, description,
			bypass_networks, excluded_networks, default_username, default_password,
			created_by, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM openvpn_client_templates WHERE interface_id = $2
		ON CONFLICT (interface_id, template_name) DO NOTHING`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		return fmt.Errorf("copy openvpn client templates %d->%d: %w", sourceInterfaceID, targetInterfaceID, err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		logger.Info("[MigrationService] Copied %d OpenVPN client template(s) to clone interface %d", n, targetInterfaceID)
	}

	// Re-point cloned clients at the clone's own template rows.
	if _, err := db.ExecContext(ctx, `
		UPDATE openvpn_clients AS c
		   SET template_id = new_tpl.id
		  FROM openvpn_client_templates AS old_tpl
		  JOIN openvpn_client_templates AS new_tpl
		    ON new_tpl.template_name = old_tpl.template_name
		   AND new_tpl.interface_id = $1
		 WHERE c.interface_id = $1
		   AND c.template_id = old_tpl.id
		   AND old_tpl.interface_id = $2`,
		targetInterfaceID, sourceInterfaceID); err != nil {
		return fmt.Errorf("remap openvpn client template_id on clone %d: %w", targetInterfaceID, err)
	}
	return nil
}

// seedOpenVPNCloneClientState writes the two pieces of per-client state that the
// bulk INSERT cannot produce, for every source/clone client pair:
//
//  1. peer_routing_rules. remapOpenVPNClientRoutingRules writes the clone's
//     openvpn_interfaces.id into server_interface_id -- but that column is FK'd to
//     wireguard_interfaces(id) (peer_routing_rules_server_interface_id_fkey), and
//     every live OpenVPN rule holds the owning agent's overlay_providers WireGuard
//     interface (wgVPNProviders*) there. An openvpn_interfaces.id is therefore
//     rejected with a foreign-key violation on EVERY insert; the helper logs the
//     error and drops it, so a freshly cloned OpenVPN client was born with NO
//     routing rule at all and routed nowhere until something else re-created one.
//     SyncRoutingRuleToClone is the reconcile path's implementation: it resolves the
//     CLONE AGENT's overlay_providers interface, re-maps the exit bindings onto that
//     agent, and upserts on idx_peer_routing_rules_unique_openvpn (arbiter =
//     openvpn_client_id alone, so it repairs an existing mis-keyed rule in place
//     instead of creating a duplicate). Reused here rather than re-written so create
//     and reconcile can never drift apart.
//
//  2. static_ip / ccd_config, re-based onto the clone's own subnet. Both carry
//     addresses out of the SOURCE pool; copying them verbatim would pin the clone's
//     clients to the source's network.
//
// Pairing is by certificate_cn, the key the sibling copy helpers already rely on
// (every cloned client carries the source certificate verbatim, so the CN matches
// across agents). Errors are collected and returned, never swallowed: a clone whose
// clients have no routing rule must fail the job, not report success. The one
// exception is a site without an overlay provider interface, see below.
func (ms *MigrationService) seedOpenVPNCloneClientState(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
	rows, err := db.QueryContext(ctx, `
		SELECT old_client.id, new_client.id
		  FROM openvpn_clients old_client
		  JOIN openvpn_clients new_client
		    ON new_client.certificate_cn = old_client.certificate_cn
		   AND new_client.interface_id = $1
		 WHERE old_client.interface_id = $2
		   AND old_client.certificate_cn IS NOT NULL`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		return fmt.Errorf("pair source/clone openvpn clients: %w", err)
	}
	type pair struct{ srcID, cloneID int }
	var pairs []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.srcID, &p.cloneID); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan source/clone openvpn client pair: %w", err)
		}
		pairs = append(pairs, p)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("pair source/clone openvpn clients: %w", err)
	}
	_ = rows.Close()

	// Without a provider interface on the clone's site no rule can exist; the
	// operator was told (exitWarnings). A twin gets them from its sync later.
	var cloneAgentID string
	if err := db.QueryRowContext(ctx, `SELECT agent_id FROM openvpn_interfaces WHERE id = $1`, targetInterfaceID).Scan(&cloneAgentID); err != nil {
		return fmt.Errorf("read clone interface %d: %w", targetInterfaceID, err)
	}
	_, hasProvider, err := ms.resolveCloneOverlayProviderInterface(ctx, db, cloneAgentID)
	if err != nil {
		return fmt.Errorf("find overlay provider interface: %w", err)
	}

	repo := repository.NewOpenVPNSQL(db)
	var failures []string
	seededRules := 0
	for _, p := range pairs {
		if _, err := ms.gateway.syncOpenVPNClientRehomedFields(ctx, db, p.srcID, p.cloneID, targetInterfaceID); err != nil {
			failures = append(failures, fmt.Sprintf("client %d re-homed fields: %v", p.cloneID, err))
			continue
		}
		if !hasProvider {
			continue
		}
		changed, err := repo.SyncRoutingRuleToClone(ctx, p.srcID, p.cloneID, targetInterfaceID)
		if err != nil {
			failures = append(failures, fmt.Sprintf("client %d routing rule: %v", p.cloneID, err))
			continue
		}
		if changed {
			seededRules++
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("seed clone client state (%d/%d failed): %s",
			len(failures), len(pairs), strings.Join(failures, "; "))
	}
	logger.Info("[MigrationService] OpenVPN clone interface %d: seeded %d routing rule(s) across %d client pair(s)",
		targetInterfaceID, seededRules, len(pairs))
	return nil
}

// reEncryptOpenVPNKeysForTargetAgent re-encrypts the cloned OpenVPN
// interface server key and every cloned client private key for the target
// agent. They were copied verbatim by migrateOpenVPN and are still
// enveloped with the source agent's AES-256-GCM key; without this the
// clone agent cannot decrypt them. Best-effort: a row is only rewritten
// when re-encryption succeeds (mirrors reEncryptKeysForTargetAgent).
//
// What could not be read or stored is an error: a move deletes the source
// afterwards.
func (ms *MigrationService) reEncryptOpenVPNKeysForTargetAgent(ctx context.Context, db *sql.DB, sourceAgentID, targetAgentID string, targetInterfaceID int) error {
	if sourceAgentID == "" || targetAgentID == "" || sourceAgentID == targetAgentID {
		return nil
	}
	km := ms.gateway.agentKeyManager
	if km == nil {
		return nil
	}

	// Interface server key. A plaintext-PEM key is not agent-specific —
	// the verbatim copy already works on the target agent; only an
	// agent-key envelope needs re-sealing.
	var srvKey string
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(server_key_encrypted, '') FROM openvpn_interfaces WHERE id = $1`,
		targetInterfaceID).Scan(&srvKey); err != nil {
		return fmt.Errorf("re-encrypt keys: read server key: %w", err)
	}
	if srvKey != "" && !strings.Contains(srvKey, "-----BEGIN") {
		if re, rerr := km.ReEncryptForAgent(sourceAgentID, targetAgentID, srvKey); rerr == nil && re != "" {
			if _, err := db.ExecContext(ctx,
				`UPDATE openvpn_interfaces SET server_key_encrypted = $1 WHERE id = $2`, re, targetInterfaceID); err != nil {
				return fmt.Errorf("re-encrypt keys: store server key: %w", err)
			}
		} else if rerr != nil {
			logger.Warning("[MigrationService] OVPN server key re-encrypt failed (iface %d): %v", targetInterfaceID, rerr)
		}
	}

	// tls-crypt-v2 server (wrapping) key. Copied verbatim by the interface INSERT
	// and read back by deployOpenVPNToAgent, so it must be openable on the CLONE
	// agent. It is normally a MASTER-key envelope (agentKeyManager.EncryptKey), which
	// is agent-independent and needs no re-sealing -- reEncryptKeyMaterial is the
	// tolerant accessor that returns such a value (and a plaintext one) unchanged and
	// only re-seals a genuine agent-key envelope. Writing only on an actual change
	// keeps this a no-op for the common case instead of logging a spurious failure.
	var v2Key string
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(tls_crypt_v2_server_key, '') FROM openvpn_interfaces WHERE id = $1`,
		targetInterfaceID).Scan(&v2Key); err != nil {
		return fmt.Errorf("re-encrypt keys: read tls-crypt-v2 key: %w", err)
	}
	if v2Key != "" {
		if re := ms.gateway.reEncryptKeyMaterial(sourceAgentID, targetAgentID, v2Key); re != "" && re != v2Key {
			if _, e := db.ExecContext(ctx,
				`UPDATE openvpn_interfaces SET tls_crypt_v2_server_key = $1 WHERE id = $2`,
				re, targetInterfaceID); e != nil {
				return fmt.Errorf("re-encrypt keys: store tls-crypt-v2 key: %w", e)
			}
			logger.Info("[MigrationService] OVPN re-sealed tls-crypt-v2 server key for target agent %s", targetAgentID)
		}
	}

	// Client private keys.
	rows, err := db.QueryContext(ctx,
		`SELECT id, COALESCE(private_key_encrypted, '') FROM openvpn_clients WHERE interface_id = $1`,
		targetInterfaceID)
	type ck struct {
		id  int
		key string
	}
	var list []ck
	if err := readRows(rows, err, func() error {
		var c ck
		if err := rows.Scan(&c.id, &c.key); err != nil {
			return err
		}
		list = append(list, c)
		return nil
	}); err != nil {
		return fmt.Errorf("re-encrypt keys: read client keys: %w", err)
	}
	n := 0
	for _, c := range list {
		if c.key == "" || strings.Contains(c.key, "-----BEGIN") {
			continue // empty, or plaintext PEM that needs no re-sealing
		}
		if re, rerr := km.ReEncryptForAgent(sourceAgentID, targetAgentID, c.key); rerr == nil && re != "" {
			if _, e := db.ExecContext(ctx,
				`UPDATE openvpn_clients SET private_key_encrypted = $1 WHERE id = $2`, re, c.id); e != nil {
				return fmt.Errorf("re-encrypt keys: store key of client %d: %w", c.id, e)
			}
			n++
		} else if rerr != nil {
			logger.Warning("[MigrationService] OVPN client %d key re-encrypt failed: %v", c.id, rerr)
		}
	}
	if n > 0 {
		logger.Info("[MigrationService] OVPN re-encrypted %d client key(s) for target agent %s", n, targetAgentID)
	}
	return nil
}

// DeployOpenVPNToAgent deploys an OpenVPN interface to an agent.
func (ms *MigrationService) DeployOpenVPNToAgent(ctx context.Context, db *sql.DB, agentID string, interfaceID int) error {
	return ms.deployOpenVPNToAgent(ctx, db, agentID, interfaceID)
}

func (ms *MigrationService) deployOpenVPNToAgent(ctx context.Context, db *sql.DB, agentID string, interfaceID int) error {
	g := ms.gateway
	if g.GetAgentByID(agentID) == nil {
		return fmt.Errorf("target agent not connected")
	}

	// Load the full interface config + PKI from the migrated row.
	// server_network_ipv6 is non-optional for dual-stack twins -- without
	// it the agent generator's `if sn6, ok := args["server_network_ipv6"]`
	// branch is silently skipped and the generated ovnShield2.conf ends
	// up IPv4-only (no ifconfig-ipv6, no tun-ipv6, no IPv6 pool), so
	// clients connect but receive no v6 address and route nothing v6.
	var name, role, mode, protocol, serverNetwork, serverNetworkIPv6, cipher string
	var listenPort int
	var caID sql.NullInt64
	var serverCert, serverKeyEnc, dhParams, tlsAuthKey sql.NullString
	var tlsMode sql.NullString
	var tlsCryptV2ServerKeyEnc sql.NullString
	var pushDNS pq.StringArray
	var autostart bool
	err := db.QueryRowContext(ctx, `
		SELECT interface_name, COALESCE(interface_role, 'server'), COALESCE(interface_mode, 'server'),
		       COALESCE(protocol, 'udp'), COALESCE(server_network, ''), COALESCE(server_network_ipv6, ''),
		       COALESCE(cipher, 'AES-256-GCM'),
		       COALESCE(listen_port, 1194), ca_id, server_cert, server_key_encrypted,
		       dh_params, tls_auth_key, tls_mode, tls_crypt_v2_server_key, push_dns,
		       COALESCE(autostart, false)
		  FROM openvpn_interfaces WHERE id = $1`, interfaceID,
	).Scan(&name, &role, &mode, &protocol, &serverNetwork, &serverNetworkIPv6, &cipher, &listenPort,
		&caID, &serverCert, &serverKeyEnc, &dhParams, &tlsAuthKey, &tlsMode, &tlsCryptV2ServerKeyEnc, &pushDNS,
		&autostart)
	if err != nil {
		return fmt.Errorf("load openvpn interface %d: %w", interfaceID, err)
	}

	// tls-crypt-v2: the clone reuses the SAME server (wrapping) key as the
	// source, so existing client v2 keys (cloned verbatim) stay valid — we
	// only deploy the server key with the rest of the PKI. Do NOT regenerate
	// client keys for the clone.
	tlsCryptV2ServerKey := ""
	if tlsCryptV2ServerKeyEnc.Valid && tlsCryptV2ServerKeyEnc.String != "" {
		tlsCryptV2ServerKey = g.decryptKeyMaterial(agentID, tlsCryptV2ServerKeyEnc.String)
	}

	// Resolve the CA cert / key / CRL from the linked CA row.
	var caCert, caKeyEnc, caCRL string
	if caID.Valid && caID.Int64 != 0 {
		_ = db.QueryRowContext(ctx,
			`SELECT COALESCE(ca_cert, ''), COALESCE(ca_key_encrypted, ''), COALESCE(crl, '')
			   FROM openvpn_certificate_authorities WHERE id = $1`, caID.Int64,
		).Scan(&caCert, &caKeyEnc, &caCRL)
	}
	if caCert == "" {
		return fmt.Errorf("openvpn interface %d has no CA certificate to deploy", interfaceID)
	}

	// Resolve the key material. OpenVPN keys are stored plaintext PEM
	// (the "_encrypted" column names are historical); decryptKeyMaterial
	// passes PEM through and decrypts a genuine envelope.
	serverKey := g.decryptKeyMaterial(agentID, serverKeyEnc.String)
	caKey := g.decryptKeyMaterial(agentID, caKeyEnc)

	// Step 1: push the PKI onto the target agent's disk. OpenVPN agents
	// have no other way to obtain a cloned interface's PKI.
	if _, err := g.SendCommandAndWait(agentID, "openvpn_deploy_pki", map[string]interface{}{
		"interface_name":          name,
		"ca_cert":                 caCert,
		"ca_key":                  caKey,
		"server_cert":             serverCert.String,
		"server_key":              serverKey,
		"dh_params":               dhParams.String,
		"tls_auth_key":            tlsAuthKey.String,
		"tls_mode":                tlsMode.String,
		"tls_crypt_v2_server_key": tlsCryptV2ServerKey,
		"crl":                     caCRL,
	}, 30*time.Second); err != nil {
		return fmt.Errorf("deploy openvpn PKI: %w", err)
	}

	// Step 2: create the interface — use_existing_ca, the PKI is now on disk.
	// server_network_ipv6 MUST be passed when the twin row has it;
	// otherwise the agent generator skips the entire IPv6 branch and the
	// deployed ovnShield2.conf is IPv4-only.
	createArgs := map[string]interface{}{
		"interface_name":  name,
		"interface_role":  role,
		"interface_mode":  mode,
		"listen_port":     listenPort,
		"protocol":        protocol,
		"server_network":  serverNetwork,
		"push_dns":        g.resolveOpenVPNPushDNS(ctx, []string(pushDNS), agentID),
		"cipher":          cipher,
		"use_existing_ca": true,
		"ca_id":           caID.Int64,
	}
	if serverNetworkIPv6 != "" {
		createArgs["server_network_ipv6"] = serverNetworkIPv6
	}
	// Carry the TLS protection mode + server key so the cloned interface's
	// server config references tls-crypt-v2 against the just-deployed key.
	if tlsMode.Valid && tlsMode.String != "" {
		createArgs["tls_mode"] = tlsMode.String
	}
	if tlsCryptV2ServerKey != "" {
		createArgs["tls_crypt_v2_server_key"] = tlsCryptV2ServerKey
	}
	if _, err := g.SendCommandAndWait(agentID, "openvpn_create_interface", createArgs, 60*time.Second); err != nil {
		return fmt.Errorf("create openvpn interface on agent: %w", err)
	}

	// Step 3: start the interface.
	if _, err := g.SendCommandAndWait(agentID, "openvpn_start", map[string]interface{}{
		"interface_name": name,
	}, 30*time.Second); err != nil {
		return fmt.Errorf("start openvpn interface on agent: %w", err)
	}

	// Step 4: enable the systemd unit if the source had autostart.
	//
	// The clone INSERT copies the source's autostart flag into the DB, but nothing
	// ever ENABLED the unit on the agent -- openvpn_start only starts it for this
	// boot. So a cloned interface ran exactly until its host rebooted and then
	// stayed down forever, while the DB kept claiming "active". That is how
	// ovnShield2/3/US ended up dead on three separate hosts. WireGuard has done
	// this since day one (set_interface_autostart in deployWireguardToAgent); this
	// is the OpenVPN counterpart.
	if autostart {
		if _, aerr := g.SendCommandAndWait(agentID, "openvpn_set_autostart", map[string]interface{}{
			"interface_name": name,
			"autostart":      true,
		}, 15*time.Second); aerr != nil {
			logger.Warning("openvpn_set_autostart failed for interface %d (%s): %v — it will NOT come back after a reboot", interfaceID, name, aerr)
		} else {
			logger.Info("[MigrationService] OpenVPN autostart enabled for %s (interface %d)", name, interfaceID)
		}
	}

	// Step 5: push each client's CCD (static IP / routes). Best-effort —
	// client certs validate against the CA and are never on the server.
	ms.deployOpenVPNClientCCDs(ctx, db, agentID, name, interfaceID)

	_ = repository.NewOpenVPNSQL(db).SetInterfaceStatus(ctx, interfaceID, "active")
	return nil
}

// deployOpenVPNClientCCDs pushes the client-config-dir entry (assigned IP,
// pushed routes, iroutes, DNS, excluded networks) for every client of a freshly
// deployed clone interface. Best-effort per client: a CCD failure is logged, not
// fatal — the interface itself is already up.
//
// The payload comes from buildOpenVPNClientCCDArgs, the same builder the
// bypass/excluded trigger uses. It MUST NOT be hand-built here: the agent
// replaces the CCD file wholesale and drops all server-level pushes as soon as
// push_routes is present, so a partial payload would deploy the clone's clients
// without DNS and without their net_gateway exceptions. This path also runs from
// HandleMigrationRedeploy, where no CCD trigger follows to repair the file.
// Sent synchronously so the CCDs are on disk before the interface is marked
// active.
func (ms *MigrationService) deployOpenVPNClientCCDs(ctx context.Context, db *sql.DB, agentID, interfaceName string, interfaceID int) {
	// assigned_ip is inet and push_routes/iroute are text[]; COALESCE(col, '')
	// fails at plan time on those types, so project them to text first.
	rows, err := db.QueryContext(ctx,
		`SELECT id, client_name, COALESCE(host(assigned_ip), ''),
		        COALESCE(array_to_string(push_routes, ','), ''),
		        COALESCE(array_to_string(iroute, ','), '')
		   FROM openvpn_clients WHERE interface_id = $1`, interfaceID)
	if err != nil {
		logger.Warning("[MigrationService] OVPN CCD client query for interface %s failed: %v", interfaceName, err)
		return
	}
	type ccdRow struct {
		id                       int
		name, ip, routes, iroute string
	}
	var list []ccdRow
	for rows.Next() {
		var c ccdRow
		if rows.Scan(&c.id, &c.name, &c.ip, &c.routes, &c.iroute) == nil {
			list = append(list, c)
		}
	}
	if err := rows.Err(); err != nil {
		logger.Warning("[MigrationService] OVPN CCD client query for interface %s failed: %v", interfaceName, err)
		return
	}
	_ = rows.Close()

	for _, c := range list {
		if c.ip == "" && c.routes == "" && c.iroute == "" {
			continue
		}
		ccd, _, err := ms.gateway.buildOpenVPNClientCCDArgs(ctx, c.id)
		if err != nil {
			logger.Warning("[MigrationService] OVPN CCD build for client %s failed: %v", c.name, err)
			continue
		}
		if _, err := ms.gateway.SendCommandAndWait(agentID, "openvpn_update_client_ccd", ccd, 15*time.Second); err != nil {
			logger.Warning("[MigrationService] OVPN CCD push for client %s failed: %v", c.name, err)
		}
	}
}
