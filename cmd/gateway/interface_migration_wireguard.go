package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// WireGuard migration -- split out of interface_migration_service.go for cohesion.
// Pure same-package relocation, no logic change.

// ============================================================================
// WireGuard Migration
// ============================================================================

func (ms *MigrationService) previewWireguard(ctx context.Context, db *sql.DB, req MigrationRequest) (*MigrationPreview, error) {
	// Get source interface
	var name, role string
	var port int
	err := db.QueryRowContext(ctx, `SELECT interface_name, COALESCE(interface_role, 'server'), COALESCE(listen_port, 51820)
		FROM wireguard_interfaces WHERE id = $1 AND agent_id = $2`, req.InterfaceID, req.SourceAgentID).Scan(&name, &role, &port)
	if err != nil {
		return nil, fmt.Errorf("source interface not found: %w", err)
	}

	// Count peers
	var peersCount int
	peersCount, _ = repository.NewWireGuardSQL(db).CountPeersByInterfaceID(ctx, req.InterfaceID)

	// Count connect clients
	var connectCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM connect_client_credentials cc
		JOIN wireguard_peers wp ON cc.peer_id = wp.id WHERE wp.interface_id = $1`, req.InterfaceID).Scan(&connectCount)

	// Count overlay providers
	var overlayCount int
	if req.IncludeOverlayProviders {
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM overlay_provider_peers WHERE interface_id = $1`, req.InterfaceID).Scan(&overlayCount)
	}

	// Count enrollment tokens
	var tokenCount int
	if req.IncludeEnrollmentTokens {
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM connect_enrollment_tokens WHERE interface_id = $1`, req.InterfaceID).Scan(&tokenCount)
	}

	// Count overlay_clients specific data
	var bypassNetworkCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM peer_bypass_networks pbn
		JOIN wireguard_peers wp ON pbn.peer_id = wp.id
		WHERE wp.interface_id = $1`, req.InterfaceID).Scan(&bypassNetworkCount)

	var routingRulesCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM peer_routing_rules prr
		JOIN wireguard_peers wp ON prr.peer_id = wp.id
		WHERE wp.interface_id = $1`, req.InterfaceID).Scan(&routingRulesCount)

	// Check overlay provider link
	overlayProviderID, _ := repository.NewWireGuardSQL(db).GetInterfaceOverlayProviderID(ctx, req.InterfaceID)

	// Check port conflicts on target
	targetPort := port
	if req.PortOverride > 0 {
		targetPort = req.PortOverride
	}
	var conflicts []MigrationConflict
	portConflict, _ := repository.NewWireGuardSQL(db).CountInterfacesOnAgentByPort(ctx, req.TargetAgentID, targetPort)
	if portConflict > 0 {
		nextPort := ms.findNextFreePort(db, req.TargetAgentID, targetPort)
		conflicts = append(conflicts, MigrationConflict{
			Type:    "port",
			Message: fmt.Sprintf("Port %d already in use on target agent, will use %d", targetPort, nextPort),
		})
		targetPort = nextPort
	}

	// Check name conflicts
	nameConflict, _ := repository.NewWireGuardSQL(db).CountInterfacesOnAgentByName(ctx, req.TargetAgentID, name)
	if nameConflict > 0 {
		conflicts = append(conflicts, MigrationConflict{
			Type:    "name",
			Message: fmt.Sprintf("Interface name '%s' already exists on target agent", name),
		})
	}

	// Warnings
	var warnings []string
	if peersCount > 0 && !req.RegenerateKeys {
		warnings = append(warnings, fmt.Sprintf("%d peers reference the current server endpoint -- clients may need config update after migration", peersCount))
	}
	if connectCount > 0 {
		warnings = append(warnings, fmt.Sprintf("%d connect-clients will need endpoint update (or update DNS record)", connectCount))
	}
	if req.RegenerateKeys {
		warnings = append(warnings, "New keys will be generated -- all peers need updated server public key")
	}

	// Count peer routing rules that reference provider peers on this interface
	var routingRuleCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.routing_provider_peer_id = p.id
		WHERE p.interface_id = $1 AND prr.enabled = true`, req.InterfaceID).Scan(&routingRuleCount)
	if routingRuleCount > 0 {
		warnings = append(warnings, fmt.Sprintf("%d peer routing rules will be remapped to new provider peer IDs", routingRuleCount))
	}

	// Move mode: warn about client interfaces referencing this provider
	if req.Mode == "move" {
		var clientRefCount int
		clientRefCount, _ = repository.NewWireGuardSQL(db).CountInterfacesWithOverlayProvider(ctx, req.InterfaceID)
		var ovpnRefCount int
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM openvpn_interfaces WHERE overlay_provider_interface_id = $1`, req.InterfaceID).Scan(&ovpnRefCount)
		var ipsecRefCount int
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ipsec_interfaces WHERE overlay_provider_interface_id = $1`, req.InterfaceID).Scan(&ipsecRefCount)
		totalRefs := clientRefCount + ovpnRefCount + ipsecRefCount
		if totalRefs > 0 {
			warnings = append(warnings, fmt.Sprintf("%d client interface(s) reference this as overlay provider -- their references will be updated to the new interface", totalRefs))
		}
	}

	// Overlay client warnings
	if overlayProviderID.Valid && role == "overlay_clients" {
		if bypassNetworkCount > 0 {
			warnings = append(warnings, fmt.Sprintf("%d bypass network rules will be copied", bypassNetworkCount))
		}
		if routingRulesCount > 0 {
			warnings = append(warnings, fmt.Sprintf("%d client routing rules will be remapped", routingRulesCount))
		}
		warnings = append(warnings, fmt.Sprintf("Overlay provider link (ID %d) will be preserved", overlayProviderID.Int64))
	}

	steps := 3 + peersCount // create + start + autostart + peers
	if req.IncludeOverlayProviders {
		steps += overlayCount * 4 // namespace_create + setup_routing + start_wg + activate
	}

	suggestedName := ms.generateUniqueInterfaceName(ctx, db, req)

	return &MigrationPreview{
		Interface: MigrationInterfaceInfo{
			Name:        name,
			Role:        role,
			Protocol:    "wireguard",
			CurrentPort: port,
		},
		TargetPort:            targetPort,
		SuggestedName:         suggestedName,
		PeersCount:            peersCount,
		ConnectClientsCount:   connectCount,
		OverlayProvidersCount: overlayCount,
		EnrollmentTokensCount: tokenCount,
		Conflicts:             conflicts,
		Warnings:              warnings,
		EstimatedSteps:        steps,
	}, nil
}

func (ms *MigrationService) migrateWireguard(ctx context.Context, job *MigrationJob, db *sql.DB, req MigrationRequest) error {
	ms.updateJobProgress(job.ID, 5, "Copying interface record...")

	// Determine target port
	targetPort := ms.resolveTargetPort(ctx, db, req, "wireguard_interfaces")

	// Generate unique interface name for the target agent.
	// Linux WireGuard interface names are limited to 15 characters.
	targetName := ms.generateUniqueInterfaceName(ctx, db, req)

	// Phase 1: Copy interface record (including PostUp/PostDown for NAT/routing).
	// AWG obfuscation columns are migrated as-is from source — if the source
	// interface had `obfuscation_enabled=true` the migrated copy keeps the same
	// AWG configuration. Capability of the TARGET agent must be verified by the
	// caller before initiating migration; if the target agent is not AWG-capable
	// the interface will fall back to vanilla WireGuard at apply time and the
	// agent will reject the variant in its WS command path.
	// routing_table and enable_rotation are part of the column set the twin
	// reconciler (SyncInterfaceFieldsToClone) diffs. A clone born without them
	// starts on the DB defaults ('auto' / false) instead of the source's values:
	// the wg-quick `Table =` directive of a policy-routed interface is lost until
	// the first reconcile tick, and that tick then reports changed=true and
	// re-deploys a brand-new clone for nothing. Copying them here makes the clone
	// converged at birth, which is also what keeps the reconcile a no-op.
	//
	// country_code stays OUT on purpose: it describes where the interface
	// physically lives, and a twin is by definition on a DIFFERENT agent (the
	// twin API rejects source==target). The reconciler excludes it for the same
	// reason. status/systemd_enabled/config_file_* are host truth and are seeded
	// from the deploy, not copied.
	var targetInterfaceID int
	err := db.QueryRowContext(ctx, `
		INSERT INTO wireguard_interfaces
			(agent_id, interface_name, interface_type, interface_role, interface_mode,
			 listen_port, address, private_key_encrypted, public_key, dns, mtu,
			 pre_up, post_up, pre_down, post_down,
			 status, autostart, systemd_enabled,
			 fw_mark, routing_table, enable_rotation,
			 description, overlay_provider_interface_id, overlay_routing_policy,
			 obfuscation_enabled, obfuscation_config,
			 created_at, updated_at)
		SELECT $1, $4, interface_type, interface_role, interface_mode,
			$2, address, private_key_encrypted, public_key, dns, mtu,
			pre_up, post_up, pre_down, post_down,
			'inactive', autostart, false,
			fw_mark, routing_table, enable_rotation,
			description, overlay_provider_interface_id, overlay_routing_policy,
			obfuscation_enabled, obfuscation_config,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM wireguard_interfaces WHERE id = $3
		RETURNING id`,
		req.TargetAgentID, targetPort, req.InterfaceID, targetName,
	).Scan(&targetInterfaceID)
	if err != nil {
		return fmt.Errorf("failed to copy interface: %w", err)
	}

	rb := rollbackInfo{TargetInterfaceID: targetInterfaceID, notDeployed: true}

	// Re-point overlay_provider_interface_id via the shared heuristic:
	// user override > auto-match on target agent > NULL. The bulk INSERT
	// above copied the source's value verbatim, which on a cross-agent
	// twin would leave a dangling reference to an interface that lives
	// on the source agent.
	if err := ms.applyTwinOverlayProvider(ctx, db,
		"wireguard_interfaces", req.InterfaceID,
		"wireguard_interfaces", targetInterfaceID,
		req.TargetAgentID, req.TargetOverlayProviderID); err != nil {
		ms.rollbackWireguard(ctx, db, rb)
		return err
	}

	// Apply address overrides for clone mode
	if req.Mode == "clone" && (req.AddressOverride != "" || req.IPv6AddressOverride != "") {
		// Source-vs-target subnet remap of the copied peers happens in
		// Phase 2b (remapClonedPeerSubnets); here we only set the target
		// interface ADDRESS, whose row already exists pre-copy.
		// A bare subnet keeps the source's host number (10.8.0.1 -> 10.18.0.1).
		srcAddrList, _ := repository.NewWireGuardSQL(db).GetInterfaceAddress(ctx, req.InterfaceID)
		v4Override := cloneAddressKeepHost(req.AddressOverride, sourceAddressOfFamily(srcAddrList.String, true))
		v6Override := cloneAddressKeepHost(req.IPv6AddressOverride, sourceAddressOfFamily(srcAddrList.String, false))
		newAddress := v4Override
		if newAddress == "" {
			targetAddr, _ := repository.NewWireGuardSQL(db).GetInterfaceAddress(ctx, targetInterfaceID)
			newAddress = targetAddr.String
		}
		if v6Override != "" && newAddress != "" {
			newAddress = newAddress + "," + v6Override
		}
		if newAddress != "" {
			err = repository.NewWireGuardSQL(db).SetInterfaceAddress(ctx, targetInterfaceID, newAddress)
			if err != nil {
				return fmt.Errorf("failed to apply address override: %w", err)
			}

			// Peer AllowedIPs / wg_interface_ip subnet remap is performed
			// in Phase 2b (remapClonedPeerSubnets), AFTER the peers are
			// copied onto the target interface. Running it here matched
			// zero rows because no peer existed on targetInterfaceID yet,
			// leaving cloned peers stranded in the SOURCE subnet (wrong
			// client-config Address + broken shielded policy routing on
			// the target agent). The target interface ADDRESS update
			// above stays here: that row already exists pre-copy.
		}
	}

	// Remap PostUp/PostDown/PreDown rules: replace source interface name and subnets
	if req.Mode == "clone" {
		srcName, _ := repository.NewWireGuardSQL(db).GetInterfaceName(ctx, req.InterfaceID)
		if srcName != "" && srcName != targetName {
			// Replace interface name (e.g. wgMobile1 -> wgMobile2)
			for _, col := range []string{"post_up", "post_down", "pre_down", "pre_up"} {
				if err := checkValidIdentifier(col); err != nil {
					logger.Error("[MigrationService] skipping invalid column %q: %v", col, err)
					continue
				}
				_, _ = db.ExecContext(ctx, fmt.Sprintf(`UPDATE wireguard_interfaces SET %s = REPLACE(%s, $1, $2) WHERE id = $3`, col, col),
					srcName, targetName, targetInterfaceID)
			}
			logger.Info("[MigrationService] Remapped PostUp/PostDown interface name: %s -> %s", srcName, targetName)
		}

		// Replace IPv4 subnet in PostUp/PostDown (e.g. 10.100.110.0/24 -> 10.101.110.0/24)
		if req.AddressOverride != "" {
			srcAddrNS, _ := repository.NewWireGuardSQL(db).GetInterfaceAddress(ctx, req.InterfaceID)
			srcAddr := srcAddrNS.String
			if srcAddr != "" {
				srcParts := strings.Split(srcAddr, ",")
				oldV4Prefix := services.ExtractSubnetPrefix(strings.TrimSpace(srcParts[0]))
				newV4Prefix := services.ExtractSubnetPrefix(req.AddressOverride)
				if oldV4Prefix != "" && newV4Prefix != "" && oldV4Prefix != newV4Prefix {
					// e.g. "10.100.110." -> "10.101.110." in iptables rules and routes
					oldSubnetCIDR := oldV4Prefix + "0/24"
					newSubnetCIDR := newV4Prefix + "0/24"
					for _, col := range []string{"post_up", "post_down", "pre_down"} {
						if err := checkValidIdentifier(col); err != nil {
							logger.Error("[MigrationService] skipping invalid column %q: %v", col, err)
							continue
						}
						_, _ = db.ExecContext(ctx, fmt.Sprintf(`UPDATE wireguard_interfaces SET %s = REPLACE(REPLACE(%s, $1, $2), $3, $4) WHERE id = $5`, col, col),
							oldSubnetCIDR, newSubnetCIDR, oldV4Prefix, newV4Prefix, targetInterfaceID)
					}
					logger.Info("[MigrationService] Remapped PostUp/PostDown IPv4: %s -> %s", oldV4Prefix, newV4Prefix)
				}

				// Replace IPv6 prefix in PostUp/PostDown
				var oldV6Prefix, newV6Prefix string
				for _, s := range srcParts {
					if strings.Contains(strings.TrimSpace(s), ":") {
						oldV6Prefix = services.ExtractIPv6Prefix(strings.TrimSpace(s))
						break
					}
				}
				if req.IPv6AddressOverride != "" {
					newV6Prefix = services.ExtractIPv6Prefix(req.IPv6AddressOverride)
				}
				if oldV6Prefix != "" && newV6Prefix != "" && oldV6Prefix != newV6Prefix {
					for _, col := range []string{"post_up", "post_down", "pre_down"} {
						if err := checkValidIdentifier(col); err != nil {
							logger.Error("[MigrationService] skipping invalid column %q: %v", col, err)
							continue
						}
						_, _ = db.ExecContext(ctx, fmt.Sprintf(`UPDATE wireguard_interfaces SET %s = REPLACE(%s, $1, $2) WHERE id = $3`, col, col),
							oldV6Prefix, newV6Prefix, targetInterfaceID)
					}
					logger.Info("[MigrationService] Remapped PostUp/PostDown IPv6: %s -> %s", oldV6Prefix, newV6Prefix)
				}
			}
		}
	}

	ms.updateJobProgress(job.ID, 15, "Copying peers...")

	// Phase 2: Copy peers (including encrypted key columns for config download).
	//
	// The column list mirrors the per-peer twin synchronizer's SET list
	// (peerSyncSettingsSet): every user-authored peer setting the reconciler
	// projects onto an existing clone must already be right at birth, or a fresh
	// clone is wrong until the first tick — and that tick then reports a change
	// and re-deploys.
	//
	//   - dns_only: an exit flagged dns_only is excluded from overlay
	//     exit-selection (geo/latency/round-robin) and only serves DNS. A clone
	//     born with the default false turns a DNS-only exit into a full exit that
	//     geo_nearest can bind as the DEFAULT ROUTE — the failure mode already
	//     seen in production (client connected, DNS works, no page loads).
	//   - expires_at: the peer's expiry. Dropping it hands the twin an
	//     unlimited-lifetime copy of a time-boxed peer.
	//
	// Deliberately still excluded: routing_provider_peer_id (exit binding is
	// interface-scoped -> NULL, re-selected by the routing engine / Phase 3d),
	// is_active + overlay_veth_subnet + overlay_* status (agent/gateway-owned
	// activation state; the veth subnet must be re-allocated per agent, never
	// carried over), and all telemetry/geo columns.
	rows, err := db.QueryContext(ctx, `
		INSERT INTO wireguard_peers
			(interface_id, public_key, peer_name, preshared_key_encrypted,
			 private_key_encrypted, encryption_method, endpoint, allowed_ips,
			 persistent_keepalive, peer_type, routing_policy, routing_provider_peer_id,
			 provider_country_code, provider_city, wg_interface_ip, peer_networks, server_networks,
			 user_id, country_code, network_namespace, overlay_autostart,
			 obfuscation_overrides, dns_only, expires_at,
			 created_at, updated_at)
		SELECT $1, public_key, peer_name, preshared_key_encrypted,
			private_key_encrypted, encryption_method, endpoint, allowed_ips,
			persistent_keepalive, peer_type, routing_policy, NULL,
			provider_country_code, provider_city, wg_interface_ip, peer_networks, server_networks,
			user_id, country_code, network_namespace, overlay_autostart,
			obfuscation_overrides, COALESCE(dns_only, false), expires_at,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM wireguard_peers WHERE interface_id = $2
		RETURNING id`,
		targetInterfaceID, req.InterfaceID,
	)
	if err != nil {
		ms.rollbackWireguard(ctx, db, rb)
		return fmt.Errorf("failed to copy peers: %w", err)
	}
	// A failed INSERT can also show up here instead of at the query. Without
	// the check it counted as "no peers", and a move then deleted the source.
	if err := readRows(rows, nil, func() error {
		var peerID int
		if err := rows.Scan(&peerID); err != nil {
			return err
		}
		rb.CreatedPeerIDs = append(rb.CreatedPeerIDs, peerID)
		return nil
	}); err != nil {
		ms.rollbackWireguard(ctx, db, rb)
		return fmt.Errorf("failed to copy peers: %w", err)
	}

	peerCount := len(rb.CreatedPeerIDs)
	ms.updateJobProgress(job.ID, 30, fmt.Sprintf("Copied %d peers", peerCount))

	// Phase 2b: Remap cloned peer subnets to the target interface's
	// subnet. MUST run here (after Phase 2) — the peers now exist on
	// targetInterfaceID so the interface_id-keyed UPDATEs match. Same
	// gate as the historical inline block: clone with an address
	// override. No-op when source and target subnets already match.
	if req.Mode == "clone" && peerCount > 0 && (req.AddressOverride != "" || req.IPv6AddressOverride != "") {
		ms.updateJobProgress(job.ID, 31, "Remapping cloned peer subnets...")
		ms.remapClonedPeerSubnets(ctx, db, req.InterfaceID, targetInterfaceID)
	}

	// Phase 3: Copy connect client credentials (map old peer IDs to new)
	// A move keeps the enrolled peers themselves instead (finishMove).
	if req.IncludeConnectClients && peerCount > 0 && req.Mode != "move" {
		ms.updateJobProgress(job.ID, 35, "Copying connect client credentials...")
		err = ms.copyConnectCredentials(ctx, db, req.InterfaceID, targetInterfaceID)
		if err != nil {
			ms.rollbackWireguard(ctx, db, rb)
			return fmt.Errorf("failed to copy connect credentials: %w", err)
		}
	}

	// Phase 3b: Copy peer bypass networks (overlay_clients specific)
	if peerCount > 0 {
		ms.updateJobProgress(job.ID, 36, "Copying peer bypass networks...")
		if err := ms.copyPeerBypassNetworks(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
			ms.rollbackWireguard(ctx, db, rb)
			return fmt.Errorf("failed to copy peer bypass networks: %w", err)
		}
	}

	// Phase 3b2: Copy the INTERFACE-level split tunnel (overlay_bypass_networks).
	// This table hangs off wireguard_interfaces (its only FK) and holds the
	// bypass networks that apply to EVERY client of the interface, on top of the
	// per-peer rows of peer_bypass_networks copied above. It was copied by no
	// migration path at all, so an interface-wide split tunnel silently vanished
	// on every twin and the clone's clients routed those networks through the
	// tunnel instead of around it — one half of the "bypass networks are
	// sometimes missing on the twin" report.
	ms.updateJobProgress(job.ID, 36, "Copying interface bypass networks...")
	if err := ms.copyInterfaceOverlayBypassNetworks(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
		ms.rollbackWireguard(ctx, db, rb)
		return fmt.Errorf("failed to copy interface bypass networks: %w", err)
	}

	// Phase 3c: Copy interface pool assignments (overlay exit pool links)
	ms.updateJobProgress(job.ID, 37, "Copying interface pool assignments...")
	if err := ms.copyInterfacePoolAssignmentsForType(ctx, db, req.InterfaceID, targetInterfaceID, "wireguard"); err != nil {
		ms.rollbackWireguard(ctx, db, rb)
		return fmt.Errorf("failed to copy exit pool assignments: %w", err)
	}

	// Phase 3d: Remap client-side peer routing rules (overlay_clients peers -> same provider exits)
	if peerCount > 0 {
		ms.updateJobProgress(job.ID, 38, "Remapping client routing rules...")
		if err := ms.remapClientRoutingRules(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
			ms.rollbackWireguard(ctx, db, rb)
			return fmt.Errorf("failed to copy client routing rules: %w", err)
		}
	}

	// Phase 3e: Re-encrypt keys for target agent (cross-agent clone only)
	// Keys in DB are encrypted with source agent's key. For the target agent to decrypt
	// them (e.g., config downloads, deploy), they must be re-encrypted with the target agent's key.
	if req.SourceAgentID != req.TargetAgentID {
		ms.updateJobProgress(job.ID, 39, "Re-encrypting keys for target agent...")
		if err := ms.reEncryptKeysForTargetAgent(ctx, db, req.SourceAgentID, req.TargetAgentID, targetInterfaceID); err != nil {
			ms.rollbackWireguard(ctx, db, rb)
			return err
		}
	}

	// Phase 4: Copy enrollment tokens. A move takes the tokens along (finishMove):
	// a copy has a new secret, so tokens already handed out would stop working.
	if req.IncludeEnrollmentTokens && req.Mode != "move" {
		ms.updateJobProgress(job.ID, 40, "Copying enrollment tokens...")
		if err := ms.copyEnrollmentTokens(ctx, db, req.InterfaceID, targetInterfaceID); err != nil {
			ms.rollbackWireguard(ctx, db, rb)
			return fmt.Errorf("failed to copy enrollment tokens: %w", err)
		}
	}

	// Phase 5: Copy overlay providers
	if req.IncludeOverlayProviders {
		ms.updateJobProgress(job.ID, 45, "Copying overlay providers...")
		if err := ms.copyOverlayProviders(ctx, db, req.InterfaceID, targetInterfaceID, &rb); err != nil {
			ms.rollbackWireguard(ctx, db, rb)
			return fmt.Errorf("failed to copy overlay providers: %w", err)
		}
	}

	// Phase 5b: Remap peer routing rules to new provider peer IDs. A move
	// repoints the existing rules instead (finishMove).
	if peerCount > 0 && req.Mode != "move" {
		ms.updateJobProgress(job.ID, 48, "Remapping peer routing rules...")
		remapped, remapErr := ms.remapPeerRoutingRules(ctx, db, req.InterfaceID, targetInterfaceID)
		if remapErr != nil {
			ms.rollbackWireguard(ctx, db, rb)
			return fmt.Errorf("failed to remap peer routing rules: %w", remapErr)
		}
		if remapped > 0 {
			logger.Info("[MigrationService] Remapped %d peer routing rules to new provider peer IDs", remapped)
		}
	}

	// Save rollback data
	rbJSON, _ := json.Marshal(rb)
	_, _ = db.ExecContext(ctx, `UPDATE interface_migration_jobs SET target_interface_id = $1, rollback_data = $2,
		items_total = $3 WHERE id = $4`, targetInterfaceID, rbJSON, peerCount, job.ID)

	// Phase 6: Deploy to target agent
	rb.notDeployed = false
	ms.updateJobProgress(job.ID, 50, "Deploying interface to target agent...")
	ms.updateJobStatus(job.ID, "deploying", "")

	if err := ms.deployWireguardToAgent(ctx, db, req.SourceAgentID, req.TargetAgentID, targetInterfaceID, req.IncludeOverlayProviders); err != nil {
		ms.rollbackWireguard(ctx, db, rb)
		return fmt.Errorf("failed to deploy to target agent: %w", err)
	}

	// Defensive trigger of the overlay-routing engine for each cloned
	// WG peer that already has a routing_provider_peer_id set. WG
	// usually gets away without this because freshly-cloned peers are
	// disconnected and the per-peer setup_overlay_client_routing fires
	// at first Connect (via websocket_peer_connected_handler). But the
	// edge case where a cloned peer keeps its provider (in-agent
	// migration -- not cross-agent, where remapClientRoutingRules
	// already NULLs the provider) would otherwise rely on a future
	// reconnect to install ip rules. Mirrors the OpenVPN/IPSec branches
	// added above so the three protocols converge on the same
	// post-migration contract: clones are routing-ready before the
	// first reconnect, not after it.
	ms.updateJobProgress(job.ID, 80, "Triggering overlay-routing engine for cloned WG peers...")
	{
		rows, err := db.QueryContext(ctx, `
			SELECT prr.peer_id, prr.routing_provider_peer_id
			FROM peer_routing_rules prr
			JOIN wireguard_peers p ON p.id = prr.peer_id
			WHERE p.interface_id = $1
			  AND prr.routing_provider_peer_id IS NOT NULL
			  AND prr.enabled = true`, targetInterfaceID)
		if err == nil {
			type pair struct{ peer, exit int }
			var pairs []pair
			for rows.Next() {
				var p pair
				if rows.Scan(&p.peer, &p.exit) == nil && p.peer > 0 && p.exit > 0 {
					pairs = append(pairs, p)
				}
			}
			_ = rows.Close()
			for _, p := range pairs {
				ms.gateway.triggerRoutingUpdate(ctx, p.peer, p.exit, targetInterfaceID)
			}
			if len(pairs) > 0 {
				logger.Info("[MigrationService] Triggered overlay-routing update for %d cloned WG peer/exit pairs", len(pairs))
			}
		}
	}

	ms.updateJobProgress(job.ID, 85, "Interface deployed and running on target agent")
	return nil
}

// copyInterfaceOverlayBypassNetworks copies the source interface's
// interface-level split tunnel (overlay_bypass_networks) onto the clone.
//
// The networks are DESTINATION prefixes the operator wants to keep off the
// tunnel (LAN, printer, NAS ranges). They are NOT interface addresses, so they
// are copied verbatim — the source/target subnet re-home of Phase 2b must not
// touch them, or a bypass for the office LAN would silently become a bypass for
// a network nobody named.
//
// Idempotent by the table's UNIQUE (interface_id, network): a re-run of the
// clone (or a later reconcile that reuses this helper) inserts nothing. The
// error is RETURNED, not logged and dropped: a clone whose split tunnel failed
// to copy is exactly the broken twin this path exists to prevent, and the caller
// must be able to fail the job instead of reporting a green clone.
func (ms *MigrationService) copyInterfaceOverlayBypassNetworks(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
	result, err := db.ExecContext(ctx, `
		INSERT INTO overlay_bypass_networks
			(interface_id, network, description, enabled, priority, created_at, updated_at)
		SELECT $1, src.network, src.description, src.enabled, src.priority,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM overlay_bypass_networks src
		WHERE src.interface_id = $2
		ON CONFLICT (interface_id, network) DO NOTHING`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		return fmt.Errorf("copy overlay_bypass_networks %d -> %d: %w", sourceInterfaceID, targetInterfaceID, err)
	}
	if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d interface-level overlay bypass networks to interface %d", affected, targetInterfaceID)
	}
	return nil
}

// DeployWireguardToAgent deploys a WireGuard interface config to an agent.
// Exported for use by the migration redeploy API endpoint.
func (ms *MigrationService) DeployWireguardToAgent(ctx context.Context, db *sql.DB, sourceAgentID, agentID string, interfaceID int) error {
	return ms.deployWireguardToAgent(ctx, db, sourceAgentID, agentID, interfaceID, false)
}

func (ms *MigrationService) deployWireguardToAgent(ctx context.Context, db *sql.DB, sourceAgentID, agentID string, interfaceID int, includeOverlay bool) error {
	agent := ms.gateway.GetAgentByID(agentID)
	if agent == nil {
		return fmt.Errorf("target agent %s not connected", agentID)
	}

	// Read interface config from DB (including PostUp/PostDown for NAT/routing).
	// obfuscation_enabled drives the systemd unit choice (awg-quick@ vs wg-quick@)
	// when we later enable autostart for the migrated interface.
	var name, address, privateKeyEncrypted, publicKey, dns string
	var postUp, postDown, preDown sql.NullString
	var port, mtu int
	var autostart, obfuscationEnabled bool
	err := db.QueryRowContext(ctx, `
		SELECT interface_name, COALESCE(address, ''), COALESCE(private_key_encrypted, ''),
			public_key, COALESCE(dns, ''), COALESCE(listen_port, 51820), COALESCE(mtu, 1420),
			COALESCE(autostart, false), COALESCE(obfuscation_enabled, false),
			post_up, post_down, pre_down
		FROM wireguard_interfaces WHERE id = $1`, interfaceID).Scan(
		&name, &address, &privateKeyEncrypted, &publicKey, &dns, &port, &mtu, &autostart,
		&obfuscationEnabled, &postUp, &postDown, &preDown)
	if err != nil {
		return fmt.Errorf("failed to read interface config: %w", err)
	}

	// Decrypt interface private key before building config for the agent.
	// Order matters: after reEncryptKeysForTargetAgent has run (line ~648 in
	// CloneAndDeploy), the target row's blob is encrypted with the TARGET
	// agent's key, NOT the source agent's. Old code used sourceAgentID only
	// which silently broke cross-agent clones in 0bf6b445 when re-encryption
	// was introduced. Try TARGET first, then SOURCE as fallback (covers the
	// edge case where re-encrypt failed and target row still holds the
	// source-encrypted blob), then master key.
	privateKey := privateKeyEncrypted
	if privateKeyEncrypted != "" {
		decrypted, decErr := ms.gateway.agentKeyManager.DecryptWithAnyAgentKey(agentID, privateKeyEncrypted)
		if decErr != nil {
			decrypted, decErr = ms.gateway.agentKeyManager.DecryptWithAnyAgentKey(sourceAgentID, privateKeyEncrypted)
		}
		if decErr != nil {
			logger.Info("[MigrationService] DecryptWithAnyAgentKey failed for target=%s and source=%s: %v, trying master key", agentID, sourceAgentID, decErr)
			decrypted, decErr = ms.gateway.agentKeyManager.decryptKey(privateKeyEncrypted)
		}
		if decErr != nil {
			logger.Info("[MigrationService] ERROR: All decryption methods failed for interface private key (target=%s, source=%s, encrypted=%s...): %v", agentID, sourceAgentID, privateKeyEncrypted[:20], decErr)
			return fmt.Errorf("cannot decrypt interface private key (target=%s, source=%s): %w", agentID, sourceAgentID, decErr)
		} else {
			privateKey = decrypted
		}
	}

	// Hard-fail when the source has no usable private key. This catches the
	// data-state where the encrypted column is empty (e.g. an interface
	// whose keypair was rotated out-of-band, only the cleartext written to
	// the agent's conf file but never re-encrypted into DB). Emitting
	// `PrivateKey =` with no value produced a broken target conf that
	// wg-quick/awg-quick rejected with "Configuration parsing error" —
	// migration looked like it half-worked but actually left a zombie row.
	if privateKey == "" {
		return fmt.Errorf("source interface has no stored private key — clone requires the source keypair to be re-encrypted into DB first (interface %d, source agent %s)", interfaceID, sourceAgentID)
	}

	// Load interface_role up-front — the peer-render loop below needs it to
	// decide whether to emit Endpoint lines for each [Peer] block. The same
	// variable is also used later in the deploy branch.
	var interfaceRole string
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(interface_role, 'server') FROM wireguard_interfaces WHERE id = $1`, interfaceID).Scan(&interfaceRole); err != nil {
		return fmt.Errorf("failed to read interface role: %w", err)
	}

	// Read peers (decrypt preshared_key_encrypted for config)
	peerRows, err := db.QueryContext(ctx, `
		SELECT public_key, COALESCE(peer_name, ''),
			COALESCE(preshared_key_encrypted, ''),
			COALESCE(endpoint, ''), allowed_ips, COALESCE(persistent_keepalive, 0)
		FROM wireguard_peers WHERE interface_id = $1`, interfaceID)

	type peerData struct {
		PublicKey           string
		PeerName            string
		PresharedKey        string
		Endpoint            string
		AllowedIPs          string
		PersistentKeepalive int
	}
	var peers []peerData
	if err := readRows(peerRows, err, func() error {
		var p peerData
		var pskEncrypted string
		if err := peerRows.Scan(&p.PublicKey, &p.PeerName, &pskEncrypted, &p.Endpoint, &p.AllowedIPs, &p.PersistentKeepalive); err != nil {
			return err
		}
		// Decrypt PSK: same target-first/source-fallback/master-fallback chain
		// as the interface key above. reEncryptKeysForTargetAgent re-encrypts
		// peer PSKs with the target agent key after the migration INSERT.
		if pskEncrypted != "" {
			if decPSK, err := ms.gateway.agentKeyManager.DecryptWithAnyAgentKey(agentID, pskEncrypted); err == nil {
				p.PresharedKey = decPSK
			} else if decPSK, err := ms.gateway.agentKeyManager.DecryptWithAnyAgentKey(sourceAgentID, pskEncrypted); err == nil {
				p.PresharedKey = decPSK
			} else if decPSK, err := ms.gateway.agentKeyManager.decryptKey(pskEncrypted); err == nil {
				p.PresharedKey = decPSK
			} else {
				// A peer deployed without its PSK cannot complete a
				// handshake; deploying the rest would disconnect it
				// silently. Stop before anything reaches the agent.
				return fmt.Errorf("cannot decrypt preshared key of peer %s (target=%s, source=%s)", p.PeerName, agentID, sourceAgentID)
			}
		}
		peers = append(peers, p)
		return nil
	}); err != nil {
		return fmt.Errorf("failed to read peers: %w", err)
	}

	// In-memory remap peer AllowedIPs if this is a cloned interface with different address.
	// The source interface peers have AllowedIPs in the source subnet (e.g. 10.100.110.x).
	// We need to remap them to the target subnet (e.g. 10.101.110.x) based on the
	// interface Address which was already updated to the new value.
	// Also remap IPv6 prefixes if present.
	if sourceAgentID != agentID {
		// This is a cross-agent deploy (clone/move) — check if subnet changed
		var sourceAddress string
		// Find source interface address by matching a peer public key back to the source agent
		var firstPeerKey string
		if err := db.QueryRowContext(ctx, `SELECT public_key FROM wireguard_peers WHERE interface_id = $1 LIMIT 1`, interfaceID).Scan(&firstPeerKey); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to read source address: %w", err)
		}
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(wi.address, '') FROM wireguard_interfaces wi
			JOIN wireguard_peers wp ON wp.interface_id = wi.id
			WHERE wi.agent_id = $1 AND wp.public_key = $2 LIMIT 1`,
			sourceAgentID, firstPeerKey).Scan(&sourceAddress); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to read source address: %w", err)
		}

		if sourceAddress != "" && sourceAddress != address {
			srcParts := strings.Split(sourceAddress, ",")
			dstParts := strings.Split(address, ",")

			// IPv4 remap
			oldV4Prefix := services.ExtractSubnetPrefix(strings.TrimSpace(srcParts[0]))
			newV4Prefix := services.ExtractSubnetPrefix(strings.TrimSpace(dstParts[0]))
			if oldV4Prefix != "" && newV4Prefix != "" && oldV4Prefix != newV4Prefix {
				for i := range peers {
					peers[i].AllowedIPs = strings.ReplaceAll(peers[i].AllowedIPs, oldV4Prefix, newV4Prefix)
				}
				logger.Info("[MigrationService] In-memory IPv4 remap: %s* -> %s*", oldV4Prefix, newV4Prefix)
			}

			// IPv6 remap
			var oldV6Prefix, newV6Prefix string
			for _, s := range srcParts {
				if strings.Contains(strings.TrimSpace(s), ":") {
					oldV6Prefix = services.ExtractIPv6Prefix(strings.TrimSpace(s))
					break
				}
			}
			for _, s := range dstParts {
				if strings.Contains(strings.TrimSpace(s), ":") {
					newV6Prefix = services.ExtractIPv6Prefix(strings.TrimSpace(s))
					break
				}
			}
			if oldV6Prefix != "" && newV6Prefix != "" && oldV6Prefix != newV6Prefix {
				for i := range peers {
					peers[i].AllowedIPs = strings.ReplaceAll(peers[i].AllowedIPs, oldV6Prefix, newV6Prefix)
				}
				logger.Info("[MigrationService] In-memory IPv6 remap: %s* -> %s*", oldV6Prefix, newV6Prefix)
			}
		}
	}

	// Build WireGuard config content
	config := fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = %s\nListenPort = %d\nMTU = %d\n",
		privateKey, address, port, mtu)
	if dns != "" {
		config += fmt.Sprintf("DNS = %s\n", dns)
	}
	// AmneziaWG obfuscation. This migrate/clone deploy path hand-builds
	// the [Interface] block and never emitted the Jc/Jmin/Jmax/S/H/I
	// fields, so a cloned AWG interface silently degraded to vanilla
	// WireGuard (obfuscation_enabled=true in DB but no AWG lines in the
	// pushed config). Reuse the same resolver the working client-config
	// path uses; it loads obfuscation_config by interface id, is gated on
	// obfuscation_enabled internally, and returns "" for vanilla, so this
	// is safe to embed unconditionally.
	config += ms.gateway.resolveAWGObfuscationLines(ctx, interfaceID, 0)
	// Include PostUp/PostDown/PreDown for NAT, forwarding, routing
	if postUp.Valid && postUp.String != "" {
		for _, line := range strings.Split(postUp.String, "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				config += fmt.Sprintf("PostUp = %s\n", line)
			}
		}
	}
	if preDown.Valid && preDown.String != "" {
		for _, line := range strings.Split(preDown.String, "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				config += fmt.Sprintf("PreDown = %s\n", line)
			}
		}
	}
	if postDown.Valid && postDown.String != "" {
		for _, line := range strings.Split(postDown.String, "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				config += fmt.Sprintf("PostDown = %s\n", line)
			}
		}
	}
	// Endpoint in a SERVER-side [Peer] block only makes sense when the
	// gateway acts as a CLIENT to that peer — i.e. overlay_providers
	// interfaces, where each peer IS the external VPN exit and we need
	// to initiate handshakes outward. For every other role (overlay_clients,
	// server, routing) the server waits for the peer to initiate and the
	// kernel auto-learns the endpoint from the first valid handshake.
	// Copying the source peer's stale endpoint into the target's [Peer]
	// block makes the target server attempt outbound handshakes against
	// whatever IP the kernel last saw — usually the wrong NAT IP, often
	// even the gateway's own address from earlier buggy flows. Just omit.
	emitPeerEndpoint := interfaceRole == "overlay_providers"

	for _, p := range peers {
		config += fmt.Sprintf("\n[Peer]\nPublicKey = %s\n", p.PublicKey)
		if p.PresharedKey != "" {
			config += fmt.Sprintf("PresharedKey = %s\n", p.PresharedKey)
		}
		config += fmt.Sprintf("AllowedIPs = %s\n", p.AllowedIPs)
		if emitPeerEndpoint && p.Endpoint != "" {
			config += fmt.Sprintf("Endpoint = %s\n", p.Endpoint)
		}
		if p.PersistentKeepalive > 0 {
			config += fmt.Sprintf("PersistentKeepalive = %d\n", p.PersistentKeepalive)
		}
	}

	if interfaceRole == "overlay_providers" {
		// Overlay provider interfaces do NOT run as a host WG interface.
		// Each provider peer runs in its own network namespace.
		// Skip wg-quick entirely — just trigger overlay_config_sync which
		// creates namespaces via the standard agent boot mechanism.
		logger.Info("[MigrationService] Overlay provider interface — skipping wg-quick, triggering namespace sync")
		_ = repository.NewWireGuardSQL(db).SetInterfaceStatus(ctx, interfaceID, "active")

		go ms.gateway.sendOverlayPeersToAgent(agent)
		time.Sleep(2 * time.Second)
	} else {
		// Standard interface: write config file and start via wg-quick or
		// awg-quick depending on the variant. Without passing
		// obfuscation_enabled, the agent defaults to vanilla wg-quick —
		// `wg setconf` then chokes on the AmneziaWG-specific fields
		// (`Line unrecognized: Jc=`) and rolls back the deploy. Carrying
		// the flag through here is the same fix pattern as the
		// set_interface_autostart and HandleUpdateInterface paths.
		configTimeout := 60*time.Second + time.Duration(len(peers))*time.Second
		_, err = ms.gateway.SendCommandAndWait(agentID, "update_wireguard_config", map[string]interface{}{
			"interface":           name,
			"config":              config,
			"obfuscation_enabled": obfuscationEnabled,
		}, configTimeout)
		if err != nil {
			return fmt.Errorf("update_wireguard_config failed: %w", err)
		}

		// Note: update_wireguard_config already runs wg-quick up internally.
		// Do NOT call start_wireguard_interface again — it would fail with
		// "already exists" because the interface is already running.

		if autostart {
			// Use the agent's expected key names (interface_name, autostart)
			// and pass obfuscation_enabled so the agent picks awg-quick@ for
			// AWG interfaces. The previous "interface"/"enabled" keys were
			// silently no-ops on the agent side.
			if _, autostartErr := ms.gateway.SendCommandAndWait(agentID, "set_interface_autostart", map[string]interface{}{
				"interface_name":      name,
				"autostart":           true,
				"obfuscation_enabled": obfuscationEnabled,
			}, 10*time.Second); autostartErr == nil {
				// Mirror the host state into DB. The clone INSERT seeds
				// systemd_enabled=false because the symlink doesn't exist yet;
				// after the agent runs `systemctl enable`, the DB must catch up
				// or the UI shows a stale autostart-disabled badge.
				if dbErr := repository.NewWireGuardSQL(db).SetInterfaceSystemdEnabled(ctx, interfaceID, true); dbErr != nil {
					logger.Warning("Failed to persist systemd_enabled=true after migration for interface %d: %v", interfaceID, dbErr)
				}
			} else {
				logger.Warning("set_interface_autostart failed for interface %d (%s): %v — DB systemd_enabled left at false", interfaceID, name, autostartErr)
			}
		}

		_ = repository.NewWireGuardSQL(db).SetInterfaceStatus(ctx, interfaceID, "active")
	}

	return nil
}
