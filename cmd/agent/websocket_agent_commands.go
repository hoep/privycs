package main

import (
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET AGENT COMMANDS - CORE COMMAND ROUTING
// ============================================================================
//
// This file implements the core command routing and basic agent commands.
// Protocol-specific commands are in their respective files.
//
// Supported command categories:
// - Agent Status: get_status
// - Network Detection: detect_public_ip
// - WireGuard Management: (see websocket_agent_wireguard.go)
// - OpenVPN Management: (see websocket_agent_openvpn.go, websocket_agent_openvpn_pki.go)
// - IPSec/IKEv2 Management: (see ipsec_commands.go) - strongSwan/charon integration via VICI
// - Overlay Multi-Hop VPN: (see websocket_agent_overlay.go, websocket_agent_overlay_routing.go)
// - Overlay Namespace (WireGuard): (see websocket_agent_overlay_namespace.go)
// - Overlay Namespace (OpenVPN): (see websocket_agent_ovpn_overlay_namespace.go)
// - Overlay Client Routing: (see websocket_agent_overlay_client_routing.go)
// - Cross-Protocol Routing: (see websocket_agent_cross_protocol_routing.go)
// - CrowdSec Integration: (see crowdsec_commands.go)
// - Suricata IDS/IPS: (see suricata_commands.go)
// - VPN Software Management: (see vpn_software_commands.go) - Install/Enable WireGuard, OpenVPN, strongSwan
//
// NOT supported (dispatched, but rejected with an error -- see restartService and
// updateConfig below): restart_service, update_config. Both were stubs that
// reported success while doing nothing. They are kept in the switch so the caller
// gets a specific, actionable error instead of a bare "Unknown command".

// executeCommand executes a command received from gateway
func (w *WebSocketAgent) executeCommand(command string, args map[string]interface{}) *CommandResult {
	logger.Info("Executing command: %s", command)

	switch command {
	case "restart_service":
		return w.restartService(args)
	case "get_status":
		return w.getStatus()
	case "update_config":
		return w.updateConfig(args)
	case "update_wireguard_config":
		return w.updateWireguardConfig(args)
	case "add_wireguard_peer":
		return w.addWireguardPeer(args)
	case "peer.add":
		return w.addPeerToInterface(args)
	case "delete_peer":
		return w.deletePeerFromInterface(args)
	case "remove_wireguard_peer":
		return w.removeWireguardPeer(args)
	case "delete_overlay_namespace":
		return w.deleteOverlayNamespace(args)
	case "rename_overlay_namespace":
		return w.renameOverlayNamespace(args)
	case "start_wireguard_interface":
		return w.startWireguardInterface(args)
	case "restart_wireguard_interface":
		return w.restartWireguardInterface(args)
	case "stop_wireguard_interface":
		return w.stopWireguardInterface(args)
	case "delete_wireguard_interface":
		return w.deleteWireguardInterface(args)
	case "delete_wireguard_config":
		// Migration-rollback teardown; delegates to deleteWireguardInterface.
		// See cmd/agent/migration_rollback_commands.go.
		return w.deleteWireguardConfigCommand(args)
	case "generate_wireguard_keypair":
		return w.generateWireguardKeypair(args)
	case "read_wireguard_preshared_keys":
		return w.readWireGuardPresharedKeysCommand(args)
	case "set_wireguard_peer_psk":
		return w.setWireguardPeerPSK(args)
	case "update_interface_mtu":
		return w.updateInterfaceMTU(args)
	case "crowdsec_block_ip":
		return w.crowdsecBlockIP(args)
	case "crowdsec_unblock_ip":
		return w.crowdsecUnblockIP(args)
	case "crowdsec_deploy":
		return w.crowdsecDeploy(args)
	case "crowdsec_check_update":
		return w.crowdsecCheckUpdate(args)
	case "crowdsec_perform_update":
		return w.crowdsecPerformUpdate(args)
	case "crowdsec_whitelist_sync":
		// Handle whitelist sync - this is special case handled differently
		if err := w.handleWhitelistSync(args); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("Whitelist sync failed: %v", err),
			}
		}
		return &CommandResult{
			Success: true,
			Result:  "Whitelist sync initiated",
		}
	case "detect_public_ip":
		return w.detectPublicIP(args)
	case "suricata_install":
		return w.suricataInstall(args)
	case "suricata_start":
		return w.suricataStart(args)
	case "suricata_stop":
		return w.suricataStop(args)
	case "suricata_restart":
		return w.suricataRestart(args)
	case "suricata_get_status":
		return w.suricataGetStatus(args)
	case "suricata_get_alerts":
		return w.suricataGetAlerts(args)
	case "suricata_reload_rules":
		return w.suricataReloadRules(args)
	case "suricata_check_update":
		return w.suricataCheckUpdate(args)
	case "suricata_update":
		return w.suricataUpdate(args)
	case "suricata_check_ruleset_update":
		return w.suricataCheckRulesetUpdate(args)
	case "suricata_update_rules":
		return w.suricataUpdateRules(args)
	case "overlay_configure":
		return w.overlayConfigureCommand(args)
	case "overlay_switch_endpoint":
		return w.overlaySwitchEndpointCommand(args)
	case "multi_hop_setup":
		return w.multiHopSetupCommand(args)
	case "interface_import_conf":
		return w.interfaceImportConfCommand(args)
	// Overlay Namespace Commands (for VPN provider peers in isolated namespaces)
	case "overlay_namespace_create":
		return w.overlayNamespaceCreateCommand(args)
	case "overlay_namespace_setup_routing":
		return w.overlayNamespaceSetupRoutingCommand(args)
	case "overlay_namespace_start_wireguard":
		return w.overlayNamespaceStartWireguardCommand(args)
	case "overlay_namespace_stop_wireguard":
		return w.overlayNamespaceStopWireguardCommand(args)
	case "overlay_namespace_delete":
		return w.overlayNamespaceDeleteCommand(args)
	case "overlay_namespace_status":
		return w.overlayNamespaceStatusCommand(args)
	// New overlay commands with autostart and sync support
	case "overlay_namespace_activate":
		return w.overlayNamespaceActivateCommand(args)
	case "overlay_namespace_deactivate":
		return w.overlayNamespaceDeactivateCommand(args)
	case "overlay_namespace_sync":
		return w.overlayNamespaceSyncCommand(args)
	case "overlay_namespace_list":
		return w.overlayNamespaceListCommand(args)
	case "overlay_config_sync":
		return w.overlayConfigSyncCommand(args)
	// OpenVPN Overlay Namespace Commands (for OpenVPN overlay exits in isolated namespaces)
	case "ovpn_overlay_namespace_create":
		return w.ovpnOverlayNamespaceCreateCommand(args)
	case "ovpn_overlay_setup_routing":
		return w.ovpnOverlaySetupRoutingCommand(args)
	case "ovpn_overlay_start":
		return w.ovpnOverlayStartCommand(args)
	case "ovpn_overlay_stop":
		return w.ovpnOverlayStopCommand(args)
	case "ovpn_overlay_namespace_delete":
		return w.ovpnOverlayNamespaceDeleteCommand(args)
	case "ovpn_overlay_status":
		return w.ovpnOverlayStatusCommand(args)
	case "ovpn_overlay_activate":
		return w.ovpnOverlayActivateCommand(args)
	case "ovpn_overlay_deactivate":
		return w.ovpnOverlayDeactivateCommand(args)
	case "ovpn_overlay_list":
		return w.ovpnOverlayListCommand(args)
	case "ovpn_overlay_config_sync":
		return w.ovpnOverlayConfigSyncCommand(args)
	case "ovpn_overlay_rename":
		return w.ovpnOverlayRenameCommand(args)
	// Interface Autostart Commands
	case "set_interface_autostart":
		return w.setInterfaceAutostartCommand(args)
	case "set_overlay_autostart":
		return w.setOverlayAutostartCommand(args)
	// Overlay Client Routing Commands (policy-based routing through VPN exits)
	case "setup_overlay_client_routing":
		return w.setupOverlayClientRoutingCommand(args)
	case "update_bypass_networks", "update_peer_bypass_networks":
		return w.updatePeerBypassNetworksCommand(args)
	case "update_overlay_client_bypass_networks":
		return w.updateOverlayClientBypassNetworksCommand(args)
	case "prune_orphan_bypass_rules":
		// Gateway cleanup worker supplies the authoritative valid-VIP
		// set; agent removes priority-500 bypass rules whose source is
		// no longer a valid client (exact-IP delete, never a sweep).
		return w.pruneOrphanBypassRulesCommand(args)
	case "remove_overlay_client_routing":
		return w.removeOverlayClientRoutingCommand(args)
	case "get_overlay_client_routing_status":
		return w.getOverlayClientRoutingStatusCommand(args)
	case "exit_identity_check":
		// Read-only: fetch a provider's "where do I leave from" URL through
		// each named exit namespace (exit_identity_check.go).
		return w.exitIdentityCheckCommand(args)
	case "list_overlay_client_routing":
		// Read-only inventory of kernel-level overlay-client routing
		// artefacts. Used by the Gateway cleanup worker (ADR-008) to
		// diff kernel state against DB state. Agent performs no DB
		// access of its own — only `ip rule` and `ip route` queries
		// against the local kernel.
		return w.listOverlayClientRoutingCommand(args)
	case "remove_orphan_routing_artefacts":
		// Enforcement counterpart to list_overlay_client_routing. The
		// Gateway cleanup worker (ADR-008) sends this after diffing
		// kernel state against DB state. Indexed by table_name, not
		// peer_id, because true orphans have lost their peer row.
		return w.removeOrphanRoutingArtefactsCommand(args)
	case "sync_bypass_routing_table":
		return w.syncBypassRoutingTableCommand(args)
	// Round-Robin Rotation Command (automatic exit rotation for round-robin policy)
	case "rotate_round_robin_exit":
		return w.rotateRoundRobinExitCommand(args)
	// IPSec Overlay Client Routing Commands (policy-based routing through VPN exits)
	case "setup_ipsec_overlay_client_routing":
		return w.setupIPSecOverlayClientRoutingCommand(args)
	case "remove_ipsec_overlay_client_routing":
		return w.removeIPSecOverlayClientRoutingCommand(args)
	case "update_ipsec_bypass_networks":
		return w.updateIPSecBypassNetworksCommand(args)
	case "get_ipsec_overlay_client_status":
		return w.getIPSecOverlayClientRoutingStatusCommand(args)
	// Cross-Protocol Routing Commands (Phase 7.2 - WireGuard/OpenVPN client to any exit)
	case "apply_cross_protocol_routing":
		return w.applyCrossProtocolRoutingCommand(args)
	case "remove_cross_protocol_routing":
		return w.removeCrossProtocolRoutingCommand(args)
	case "check_routing_table_empty":
		return w.checkRoutingTableEmptyCommand(args)
	// OpenVPN Interface Management Commands (Phase 4.1)
	case "openvpn_create_interface":
		return w.createOpenVPNInterfaceCommand(args)
	case "openvpn_update_interface":
		return w.updateOpenVPNInterfaceCommand(args)
	case "openvpn_delete_interface":
		return w.deleteOpenVPNInterfaceCommand(args)
	case "openvpn_start":
		return w.startOpenVPNInterfaceCommand(args)
	case "openvpn_stop":
		return w.stopOpenVPNInterfaceCommand(args)
	case "openvpn_restart":
		return w.restartOpenVPNInterfaceCommand(args)
	case "openvpn_reload":
		return w.reloadOpenVPNInterfaceCommand(args)
	case "openvpn_status":
		return w.getOpenVPNStatusCommand(args)
	case "openvpn_set_autostart":
		return w.setOpenVPNAutostartCommand(args)

	// Access-expiry revocation. Both of these were dispatched by the gateway's
	// PeerExpiryWorker and had NO handler: they fell through to the default branch,
	// came back as "Unknown command", and the worker marked the grant revoked anyway.
	// An expired OpenVPN or IPSec session therefore kept running while the database
	// said it was gone. See cmd/agent/access_expiry_commands.go.
	case "openvpn_kill_client":
		return w.killOpenVPNClientCommand(args)
	case "ipsec_terminate_sa":
		return w.terminateIPSecSACommand(args)
	// OpenVPN Client Management Commands (Phase 4.2)
	case "openvpn_generate_client_cert":
		return w.generateOpenVPNClientCertCommand(args)
	case "openvpn_create_client": // Gateway sends this - alias for generate_client_cert
		return w.generateOpenVPNClientCertCommand(args)
	case "openvpn_update_client_ccd":
		return w.updateOpenVPNClientCCDCommand(args)
	case "openvpn_revoke_client":
		return w.revokeOpenVPNClientCommand(args)
	case "openvpn_revoke_cert": // Gateway sends this - alias for revoke_client
		return w.revokeOpenVPNClientCommand(args)
	case "openvpn_delete_client": // Gateway sends this - revoke cert + cleanup
		return w.deleteOpenVPNClientCommand(args)
	case "openvpn_disconnect_client":
		return w.disconnectOpenVPNClientCommand(args)
	case "openvpn_regenerate_cert": // Gateway sends this - regenerate client cert
		return w.regenerateOpenVPNClientCertCommand(args)
	case "openvpn_update_crl": // Gateway sends this - update CRL
		return w.updateOpenVPNCRLCommand(args)
	// OpenVPN PKI Management Commands (Phase 4.3)
	case "openvpn_create_ca":
		return w.createOpenVPNCACommand(args)
	case "openvpn_generate_server_cert":
		return w.generateOpenVPNServerCertCommand(args)
	case "openvpn_generate_dh":
		return w.generateOpenVPNDHCommand(args)
	case "openvpn_generate_tls_auth":
		return w.generateOpenVPNTLSAuthCommand(args)
	case "openvpn_generate_tls_crypt_v2_server":
		return w.generateOpenVPNTLSCryptV2ServerCommand(args)
	case "openvpn_generate_tls_crypt_v2_client":
		return w.generateOpenVPNTLSCryptV2ClientCommand(args)
	case "openvpn_get_pki_data": // Read existing PKI data from filesystem for import
		return w.getOpenVPNPKIDataCommand(args)
	case "openvpn_deploy_pki": // Gateway sends this - write a cloned interface's PKI to disk
		return w.deployOpenVPNPKICommand(args)
	// System Updates Commands (apt package management)
	case "system_check_updates":
		return w.systemCheckUpdates(args)
	case "system_upgrade":
		return w.systemUpgrade(args)
	case "refresh_updates_summary":
		go w.collectAndSendUpdatesSummary()
		return &CommandResult{Success: true, Result: "Updates summary refresh triggered"}
	// Shield-Provider Link Commands (universal routing for WG/OVPN shield to WG/OVPN provider)
	case "shield_provider_link_activate":
		return w.shieldProviderLinkActivateCommand(args)
	case "shield_provider_link_deactivate":
		return w.shieldProviderLinkDeactivateCommand(args)
	case "shield_update_bypass_networks":
		return w.shieldUpdateBypassNetworksCommand(args)
	// IPSec/IKEv2 Interface Management Commands (see ipsec_commands.go)
	case "ipsec_create_interface":
		return w.ipsecCreateInterfaceCommand(args)
	case "ipsec_update_interface":
		return w.ipsecUpdateInterfaceCommand(args)
	case "ipsec_delete_interface":
		return w.ipsecDeleteInterfaceCommand(args)
	case "ipsec_start_interface", "ipsec_start":
		return w.ipsecStartInterfaceCommand(args)
	case "ipsec_stop_interface", "ipsec_stop":
		return w.ipsecStopInterfaceCommand(args)
	case "ipsec_restart_interface", "ipsec_restart":
		return w.ipsecRestartInterfaceCommand(args)
	// IPSec Status and Metrics Commands
	case "ipsec_get_status", "ipsec_status":
		return w.ipsecGetStatusCommand(args)
	case "ipsec_get_stats", "ipsec_stats":
		return w.ipsecGetStatsCommand(args)
	case "ipsec_list_sas":
		return w.ipsecListSAsCommand(args)
	case "ipsec_list_conns":
		return w.ipsecListConnsCommand(args)
	// IPSec Child SA Management Commands
	case "ipsec_add_connection":
		return w.ipsecAddConnectionCommand(args)
	case "ipsec_remove_connection":
		return w.ipsecRemoveConnectionCommand(args)
	case "ipsec_initiate":
		return w.ipsecInitiateCommand(args)
	case "ipsec_terminate":
		return w.ipsecTerminateCommand(args)
	// IPSec Certificate and Key Management Commands
	case "ipsec_load_cert":
		return w.ipsecLoadCertCommand(args)
	case "ipsec_load_key":
		return w.ipsecLoadKeyCommand(args)
	case "ipsec_load_shared":
		return w.ipsecLoadSharedCommand(args)
	// IPSec Overlay Namespace Commands (see ipsec_overlay_commands.go)
	case "ipsec_overlay_create":
		return w.ipsecOverlayCreateCommand(args)
	case "ipsec_overlay_setup_routing":
		return w.ipsecOverlaySetupRoutingCommand(args)
	case "ipsec_overlay_start":
		return w.ipsecOverlayStartCommand(args)
	case "ipsec_overlay_stop":
		return w.ipsecOverlayStopCommand(args)
	case "ipsec_overlay_delete":
		return w.ipsecOverlayDeleteCommand(args)
	case "ipsec_overlay_status":
		return w.ipsecOverlayStatusCommand(args)
	case "ipsec_overlay_activate":
		return w.ipsecOverlayActivateCommand(args)
	case "ipsec_overlay_deactivate":
		return w.ipsecOverlayDeactivateCommand(args)
	case "ipsec_overlay_health_check":
		return w.ipsecOverlayHealthCheckCommand(args)
	case "ipsec_overlay_list":
		return w.ipsecOverlayListCommand(args)
	// VPN Software Management Commands (Install/Enable WireGuard, OpenVPN, strongSwan)
	case "vpn_software_status":
		return w.vpnSoftwareStatusCommand(args)
	case "vpn_software_install":
		return w.vpnSoftwareInstallCommand(args)
	case "vpn_software_enable":
		return w.vpnSoftwareEnableCommand(args)
	case "vpn_software_disable":
		return w.vpnSoftwareDisableCommand(args)
	case "deploy_dns_stack":
		return w.deployDNSStack(args)

	// ------------------------------------------------------------------
	// WAVE 5 -- router-only declarative pushes, unblocked for the tracked path
	// ------------------------------------------------------------------
	//
	// These three were handled ONLY on the msg.Type connection router
	// (websocket_agent_connection.go) and had no case here at all. That made them
	// unreachable from the tracked path: delegateToLegacy resolves exclusively
	// through this switch, so a commandBridgeTable entry for any of them would have
	// landed in the default branch and reported a tracked FAILURE on every send --
	// strictly worse than the fire-and-forget it replaced.
	//
	// Each is now a *CommandResult function that IS the old router body; the router
	// handler calls it and discards the result, so an older gateway pushing the bare
	// msg.Type frame is unaffected. All three bail on their PAYLOAD before any host
	// I/O, which is what keeps TestTrackedBridgeTargetsAreAllLive hermetic.
	case "dns_blocklist_config":
		return w.dnsBlocklistConfigCommand(args)
	case "tcp_tunnels_sync":
		return w.tcpTunnelsSyncCommand(args)
	case "service_dns_sync":
		return w.serviceDNSSyncCommand(args)
	default:
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown command: %s", command),
		}
	}
}

// ============================================================================
// BASIC AGENT COMMANDS
// ============================================================================

// restartService REJECTS the restart_service command: it has no implementation.
//
// It used to return Success:true with "Service <name> restarted" while never
// touching systemd -- it did not even shell out. The command is reachable by an
// administrator through POST /api/command (gateway_core_routes_auth.go:29 ->
// APIHandlers.HandleCommand -> Gateway.SendCommandToAgent), which forwards an
// arbitrary command map to the agent, so an operator restarting strongswan or
// wg-quick@wg0 was told it worked and the service never moved. With no
// service_name at all it still answered "Service  restarted".
//
// It fails loudly instead of being faked. Restarting an arbitrary systemd unit
// by name is a privileged operation that needs an explicit allowlist (an
// attacker-supplied unit name must never reach systemctl); implementing that is
// a separate, deliberate change. Until then the honest answer is an error the
// caller can see -- the same call the tracked path already makes for
// config.reload (command_acknowledgment.go:360).
func (w *WebSocketAgent) restartService(args map[string]interface{}) *CommandResult {
	serviceName, _ := args["service_name"].(string)

	logger.Warning("Rejected restart_service for %q: the agent has no service-restart implementation", serviceName)

	return &CommandResult{
		Success: false,
		Error: fmt.Sprintf("restart_service is not implemented by this agent (requested service: %q) - "+
			"no service was restarted; use the protocol-specific restart commands "+
			"(restart_wireguard_interface, openvpn_restart, ipsec_restart_interface)", serviceName),
	}
}

// getStatus returns agent status. Every field it reports must be true.
//
// Two value-level lies were fixed here:
//
//   - uptime was time.Since(time.Now()), which is always zero. The agent answered
//     "up 0 seconds" on every single status call, no matter how long it had been
//     running. It now reports the real uptime from the start time recorded in the
//     constructor (websocket_agent.go:45).
//   - authenticated was read without holding w.mutex, while the writer takes
//     w.mutex.Lock() (websocket_agent_handlers.go:17) and every other reader takes
//     w.mutex.RLock() (websocket_agent_senders.go:13). An unsynchronized read can
//     hand back a stale value, i.e. report an authentication state that is not the
//     current one. It now follows the same convention as the other readers.
func (w *WebSocketAgent) getStatus() *CommandResult {
	w.mutex.RLock()
	authenticated := w.authenticated
	w.mutex.RUnlock()

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"agent_id":      w.config.AgentID,
			"location":      w.config.Location,
			"authenticated": authenticated,
			"uptime":        time.Since(w.startTime).Seconds(),
		},
	}
}

// updateConfig REJECTS the update_config command: it has no implementation.
//
// It used to return Success:true with "Configuration updated" while doing
// nothing at all -- no file written, no config reloaded. The tracked command
// path already refuses to delegate config.reload to this function for exactly
// that reason ("wiring this fake to that fake would only launder the same lie
// through one more call frame", command_acknowledgment.go:281), but the legacy
// switch kept exposing the stub to POST /api/command.
//
// Both callers now get the same honest error.
func (w *WebSocketAgent) updateConfig(_ map[string]interface{}) *CommandResult {
	logger.Warning("Rejected update_config: the agent has no configuration-update implementation")

	return &CommandResult{
		Success: false,
		Error: "update_config is not implemented by this agent - no configuration was changed; " +
			"agent configuration is applied from config/privycs.json at startup",
	}
}

// ============================================================================
// NETWORK DETECTION COMMANDS
// ============================================================================

// detectPublicIP triggers public IP detection and reports to gateway
func (w *WebSocketAgent) detectPublicIP(args map[string]interface{}) *CommandResult {
	logger.Info("Received command to detect public IP")

	// Use existing PublicIPReporter
	reporter := NewPublicIPReporter(w.config.GatewayURL, w.config.AgentID)

	// Trigger detection and report
	if err := reporter.DetectAndReport(); err != nil {
		logger.Error("Failed to detect and report public IP: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to detect public IP: %v", err),
		}
	}

	logger.Info("Public IP detected and reported to gateway")
	return &CommandResult{
		Success: true,
		Result:  "Public IP detection completed successfully",
	}
}
