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
func (ms *MigrationService) migrationTargetName(ctx context.Context, db *sql.DB, req MigrationRequest, table string) string {
	if n := strings.TrimSpace(req.NameOverride); n != "" {
		return n
	}
	var base string
	_ = db.QueryRowContext(ctx, "SELECT interface_name FROM "+table+" WHERE id = $1", req.InterfaceID).Scan(&base)
	if base == "" {
		return base
	}
	name := base
	for i := 2; i < 100; i++ {
		var exists int
		_ = db.QueryRowContext(ctx,
			"SELECT 1 FROM "+table+" WHERE agent_id = $1 AND interface_name = $2 LIMIT 1",
			req.TargetAgentID, name).Scan(&exists)
		if exists == 0 {
			return name
		}
		name = fmt.Sprintf("%s-%d", base, i)
	}
	return name
}

func (ms *MigrationService) migrateOpenVPN(ctx context.Context, job *MigrationJob, db *sql.DB, req MigrationRequest) error {
	ms.updateJobProgress(job.ID, 5, "Copying OpenVPN interface...")

	targetPort := ms.resolveTargetPort(ctx, db, req, "openvpn_interfaces")
	targetName := ms.migrationTargetName(ctx, db, req, "openvpn_interfaces")

	// Copy interface ($4 = target name: the caller's NameOverride when
	// set, otherwise the source interface name).
	var targetInterfaceID int
	err := db.QueryRowContext(ctx, `
		INSERT INTO openvpn_interfaces
			(agent_id, interface_name, interface_type, interface_role, interface_mode,
			 listen_address, listen_port, protocol, device_type, topology,
			 server_network, server_network_ipv6, push_routes, push_dns,
			 ca_id, server_cert, server_key_encrypted, dh_params, tls_auth_key, tls_crypt_key,
			 auth_type, cipher, tls_version_min,
			 keepalive_interval, keepalive_timeout, max_clients,
			 management_address, management_port, management_password_encrypted,
			 autostart, status, config_file_path,
			 overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			 created_at, updated_at)
		SELECT $1, $4, interface_type, interface_role, interface_mode,
			listen_address, $2, protocol, device_type, topology,
			server_network, server_network_ipv6, push_routes, push_dns,
			ca_id, server_cert, server_key_encrypted, dh_params, tls_auth_key, tls_crypt_key,
			auth_type, cipher, tls_version_min,
			keepalive_interval, keepalive_timeout, max_clients,
			management_address, management_port, management_password_encrypted,
			autostart, 'inactive', NULL,
			overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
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
	rb := rollbackInfo{TargetInterfaceID: targetInterfaceID}

	// Re-point overlay_provider_interface_id via shared heuristic
	// (see applyTwinOverlayProvider). Replaces the previous explicit-
	// override-only path which left cross-agent dangling refs when the
	// operator did not pre-pick a provider in the twin dialog.
	ms.applyTwinOverlayProvider(ctx, db,
		"openvpn_interfaces", req.InterfaceID,
		"openvpn_interfaces", targetInterfaceID,
		req.TargetAgentID, req.TargetOverlayProviderID)

	ms.updateJobProgress(job.ID, 25, "Copying clients...")

	// Copy clients
	_, err = db.ExecContext(ctx, `
		INSERT INTO openvpn_clients
			(interface_id, client_name, user_id,
			 certificate_cn, certificate_serial, certificate_pem, private_key_encrypted,
			 assigned_ip, assigned_ip_ipv6, push_routes, iroute, ccd_config,
			 created_at, updated_at)
		SELECT $1, client_name, user_id,
			certificate_cn, certificate_serial, certificate_pem, private_key_encrypted,
			assigned_ip, assigned_ip_ipv6, push_routes, iroute, ccd_config,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM openvpn_clients WHERE interface_id = $2`,
		targetInterfaceID, req.InterfaceID)
	if err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to copy OpenVPN clients: %w", err)
	}

	// The interface server key and client private keys were copied
	// verbatim — still enveloped with the SOURCE agent's key and thus
	// undecryptable on the clone agent. Re-encrypt them for the target.
	{
		srcAgentID, _ := repository.NewOpenVPNSQL(db).GetInterfaceAgentID(ctx, req.InterfaceID)
		ms.reEncryptOpenVPNKeysForTargetAgent(ctx, db, srcAgentID, req.TargetAgentID, targetInterfaceID)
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
	ms.copyOpenVPNClientBypassNetworks(ctx, db, req.InterfaceID, targetInterfaceID)

	// Mirror the WG-side copy of interface_pool_assignments rows so an
	// OpenVPN overlay_clients twin keeps the same exit-pool routing
	// preferences as its source. Filtered by interface_vpn_type='openvpn'
	// to be defensive against numeric-id collisions across the multi-
	// protocol assignments table. IPSec deliberately omitted (table
	// CHECK constraint forbids 'ipsec').
	ms.copyInterfacePoolAssignmentsForType(ctx, db, req.InterfaceID, targetInterfaceID, "openvpn")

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
	ms.remapOpenVPNClientRoutingRules(ctx, db, req.InterfaceID, targetInterfaceID)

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
				ms.gateway.triggerExcludedNetworkCCDUpdate(ctx, cid)
			}
			if len(clonedIDs) > 0 {
				logger.Info("[MigrationService] Triggered overlay-routing/CCD update for %d cloned OpenVPN clients", len(clonedIDs))
			}
		}
	}

	ms.updateJobProgress(job.ID, 85, "OpenVPN deployed successfully")
	return nil
}

// reEncryptOpenVPNKeysForTargetAgent re-encrypts the cloned OpenVPN
// interface server key and every cloned client private key for the target
// agent. They were copied verbatim by migrateOpenVPN and are still
// enveloped with the source agent's AES-256-GCM key; without this the
// clone agent cannot decrypt them. Best-effort: a row is only rewritten
// when re-encryption succeeds (mirrors reEncryptKeysForTargetAgent).
func (ms *MigrationService) reEncryptOpenVPNKeysForTargetAgent(ctx context.Context, db *sql.DB, sourceAgentID, targetAgentID string, targetInterfaceID int) {
	if sourceAgentID == "" || targetAgentID == "" || sourceAgentID == targetAgentID {
		return
	}
	km := ms.gateway.agentKeyManager
	if km == nil {
		return
	}

	// Interface server key. A plaintext-PEM key is not agent-specific —
	// the verbatim copy already works on the target agent; only an
	// agent-key envelope needs re-sealing.
	var srvKey string
	if db.QueryRowContext(ctx,
		`SELECT COALESCE(server_key_encrypted, '') FROM openvpn_interfaces WHERE id = $1`,
		targetInterfaceID).Scan(&srvKey) == nil && srvKey != "" && !strings.Contains(srvKey, "-----BEGIN") {
		if re, rerr := km.ReEncryptForAgent(sourceAgentID, targetAgentID, srvKey); rerr == nil && re != "" {
			_, _ = db.ExecContext(ctx,
				`UPDATE openvpn_interfaces SET server_key_encrypted = $1 WHERE id = $2`, re, targetInterfaceID)
		} else if rerr != nil {
			logger.Warning("[MigrationService] OVPN server key re-encrypt failed (iface %d): %v", targetInterfaceID, rerr)
		}
	}

	// Client private keys.
	rows, err := db.QueryContext(ctx,
		`SELECT id, COALESCE(private_key_encrypted, '') FROM openvpn_clients WHERE interface_id = $1`,
		targetInterfaceID)
	if err != nil {
		return
	}
	type ck struct {
		id  int
		key string
	}
	var list []ck
	for rows.Next() {
		var c ck
		if rows.Scan(&c.id, &c.key) == nil {
			list = append(list, c)
		}
	}
	_ = rows.Close()
	n := 0
	for _, c := range list {
		if c.key == "" || strings.Contains(c.key, "-----BEGIN") {
			continue // empty, or plaintext PEM that needs no re-sealing
		}
		if re, rerr := km.ReEncryptForAgent(sourceAgentID, targetAgentID, c.key); rerr == nil && re != "" {
			if _, e := db.ExecContext(ctx,
				`UPDATE openvpn_clients SET private_key_encrypted = $1 WHERE id = $2`, re, c.id); e == nil {
				n++
			}
		} else if rerr != nil {
			logger.Warning("[MigrationService] OVPN client %d key re-encrypt failed: %v", c.id, rerr)
		}
	}
	if n > 0 {
		logger.Info("[MigrationService] OVPN re-encrypted %d client key(s) for target agent %s", n, targetAgentID)
	}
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
	err := db.QueryRowContext(ctx, `
		SELECT interface_name, COALESCE(interface_role, 'server'), COALESCE(interface_mode, 'server'),
		       COALESCE(protocol, 'udp'), COALESCE(server_network, ''), COALESCE(server_network_ipv6, ''),
		       COALESCE(cipher, 'AES-256-GCM'),
		       COALESCE(listen_port, 1194), ca_id, server_cert, server_key_encrypted,
		       dh_params, tls_auth_key, tls_mode, tls_crypt_v2_server_key, push_dns
		  FROM openvpn_interfaces WHERE id = $1`, interfaceID,
	).Scan(&name, &role, &mode, &protocol, &serverNetwork, &serverNetworkIPv6, &cipher, &listenPort,
		&caID, &serverCert, &serverKeyEnc, &dhParams, &tlsAuthKey, &tlsMode, &tlsCryptV2ServerKeyEnc, &pushDNS)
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

	// Step 4: push each client's CCD (static IP / routes). Best-effort —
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
