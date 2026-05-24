package main

import (
	"context"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// agentLastSeenDB tracks the last time we updated last_seen in the database
// per agent, to rate-limit DB writes (at most once per 30 seconds per agent).
var (
	agentLastSeenDBMap   = make(map[string]time.Time)
	agentLastSeenDBMutex sync.Mutex
)

// getMapKeys returns the keys of a map[string]interface{} for debugging
func getMapKeys(m map[string]interface{}) []string {
	if m == nil {
		return []string{}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// processAgentMessage routes messages to appropriate handlers
func (g *Gateway) processAgentMessage(agent *AgentConnection, msg GatewayMessage) {
	// Update VPN-metrics lastSeen on every consumed message. Agent-level
	// lastSeen is updated separately in the WebSocket read loop (see
	// websocket_connection_handler.go) so a backlogged worker queue can
	// no longer masquerade as a disconnect — drops surface as metrics_stale
	// instead, which is the accurate semantic.
	if g.healthMonitor != nil && agent.ID != "" {
		g.healthMonitor.UpdateMetricsLastSeen(agent.ID, agent.Hostname)
	}

	// Rate-limited DB update for last_seen + agent_version (at most every 30s per agent)
	if agent.ID != "" && g.dbManager != nil {
		agentLastSeenDBMutex.Lock()
		lastUpdate, exists := agentLastSeenDBMap[agent.ID]
		shouldUpdate := !exists || time.Since(lastUpdate) >= 30*time.Second
		if shouldUpdate {
			agentLastSeenDBMap[agent.ID] = time.Now()
		}
		agentLastSeenDBMutex.Unlock()

		if shouldUpdate {
			go func(agentID, version string) {
				_, err := g.dbManager.GetDB().ExecContext(context.Background(),
					`UPDATE agent_configurations
					 SET last_seen = NOW(), agent_version = $2
					 WHERE agent_id = $1`,
					agentID, version,
				)
				if err != nil {
					logger.Error("Failed to update last_seen for agent %s: %v", agentID, err)
				}
			}(agent.ID, agent.Version)
		}
	}

	// Debug log for overlay_shield_metrics routing
	if msg.Type == "overlay_shield_metrics" {
		logger.Info("[ROUTE-ENTRY] Entered processAgentMessage with type: '%s' from agent %s", msg.Type, agent.ID)
		logger.Debug("[ROUTE] Processing message type: '%s' from agent %s", msg.Type, agent.ID)
	}
	switch msg.Type {
	case MessageTypeAuth:
		logger.Debug("Processing auth message from agent %s", agent.ID)
		g.handleAgentAuth(agent, msg)
	case "enroll_auth":
		logger.Info("Processing enrollment auth from %s", agent.RemoteAddr)
		g.handleAgentEnrollment(agent, msg)
	case MessageTypeMetrics:
		logger.Debug("Processing metrics message from agent %s with data keys: %v", agent.ID, getMapKeys(msg.Data))
		g.CompleteUpdateOnMetrics(agent.ID)
		g.handleAgentMetrics(agent, msg)
	case MessageTypeHeartbeat:
		logger.Debug("Processing heartbeat message from agent %s", agent.ID)
		g.handleAgentHeartbeat(agent, msg)
	case MessageTypeResponse:
		logger.Debug("Received RESPONSE message from agent %s, RequestID=%s, success=%v", agent.ID, msg.RequestID, msg.Data["success"])
		g.handleAgentCommandResponse(agent, msg)
	case MessageTypeStatus:
		g.handleAgentStatus(agent, msg)
	case MessageTypeLog:
		g.handleAgentLog(agent, msg)
	case MessageTypeLogBatch:
		g.handleAgentLogBatch(agent, msg)
	case MessageTypeWireGuardSync:

		g.handleWireGuardSync(agent, msg)
	case MessageTypePeerTraffic:

		g.handlePeerTraffic(agent, msg)
	case MessageTypeRoutingSync:
		// Agent sends routing_sync response after applying routes
		g.handleRoutingSyncResponse(agent, msg)
	case MessageTypeIPRulesSync:
		// v0.9.0.12: Agent sends ip_rules_sync response after applying rules
		g.handleIPRulesSyncResponse(agent, msg)
	case MessageTypeSiteGatewayLatency:
		logger.Debug("Processing server latency message from agent %s", agent.ID)
		g.handleSiteGatewayLatency(agent, msg)
	case MessageTypePeerHealthReport:
		g.handlePeerHealthReport(agent, msg)
	case "route_discovery":
		// Agent sends route discovery with existing kernel routes
		g.handleRouteDiscovery(agent, msg)
	case "interface_state_change":
		g.handleInterfaceStateChange(agent, msg)
	case "peer_connected":
		// Agent detected new peer connection - trigger auto-routing
		g.handlePeerConnected(agent, msg)
	case "peer_disconnected":
		// Agent detected peer disconnection
		g.handlePeerDisconnected(agent, msg)
	case "config_applied":
		g.handleConfigApplied(agent, msg)
	case "drift_detected":
		g.handleDriftDetected(agent, msg)
	case "active_firewall_rules_response":
		g.handleActiveFirewallRulesResponse(agent, msg)
	case "remove_firewall_rule_response":
		g.handleRemoveFirewallRuleResponse(agent, msg)
	case "domain_routing_test_plan":
		g.handleDomainRoutingTestPlan(agent, msg)
	case "domain_routing_test_progress":
		g.handleDomainRoutingTestProgress(agent, msg)
	case "domain_routing_test_response":
		g.handleDomainRoutingTestResponse(agent, msg)
	case "crowdsec_status_update":
		g.handleCrowdSecStatusUpdate(agent, msg)
	case "crowdsec_metrics":
		g.handleCrowdSecMetrics(agent, msg)
	case "crowdsec_alert":
		g.handleCrowdSecAlert(agent, msg)
	case "crowdsec_decision":
		g.handleCrowdSecDecision(agent, msg)
	case "crowdsec_decisions_full_sync":
		g.handleCrowdSecDecisionsFullSync(agent, msg)
	case "crowdsec_settings_update_response":
		g.handleCrowdSecSettingsUpdateResponse(agent, msg)
	case "crowdsec_check_update_response":
		g.handleCrowdSecCheckUpdateResponse(agent, msg)
	case "crowdsec_perform_update_response":
		g.handleCrowdSecPerformUpdateResponse(agent, msg)
	case "suricata_install_progress":
		g.handleSuricataInstallProgress(agent, msg)
	case "crowdsec_install_progress":
		g.handleCrowdSecInstallProgress(agent, msg)
	case "suricata_status_update":
		g.handleSuricataStatusUpdate(agent, msg)
	case "suricata_check_update_response":
		g.handleSuricataCheckUpdateResponse(agent, msg)
	case "suricata_check_ruleset_update_response":
		g.handleSuricataCheckRulesetUpdateResponse(agent, msg)
	case "suricata_update_rules_response":
		g.handleSuricataUpdateRulesResponse(agent, msg)
	case "suricata_home_net_update_result":
		g.handleSuricataHomeNetUpdateResponse(agent, msg)
	case "suricata_alert":
		g.handleSuricataAlertEvent(agent, msg)
	case "security_metrics_update":
		logger.Debug("Received security_metrics_update from agent %s", agent.ID)
		if err := g.HandleSecurityMetricsMessage(agent.ID, msg.Data); err != nil {
			logger.Error("Failed to handle security metrics from agent %s: %v", agent.ID, err)
		} else {
			logger.Debug("Successfully processed security metrics from agent %s", agent.ID)
		}
	case "get_autostart_overlay_peers":
		logger.Info("Agent %s requesting autostart overlay peers", agent.ID)
		g.handleGetAutostartOverlayPeers(agent, msg)
	case "whitelist_file_update":
		// Agent detected manual whitelist file changes and sends update to Gateway
		logger.Debug("Received whitelist_file_update from agent %s", agent.ID)
		g.handleWhitelistFileUpdate(agent, msg)
	case "command_ack":
		// Agent acknowledged command receipt (Enterprise C&C)
		logger.Debug("Received command_ack from agent %s", agent.ID)
		g.handleCommandAcknowledgment(agent, msg)
	case "command_start":
		// Agent started command execution (Enterprise C&C)
		logger.Debug("Received command_start from agent %s", agent.ID)
		g.handleCommandStart(agent, msg)
	case "command_complete":
		// Agent completed command execution (Enterprise C&C)
		logger.Debug("Received command_complete from agent %s", agent.ID)
		g.handleCommandComplete(agent, msg)
	case "openvpn_status_update":
		// Agent sends OpenVPN interface status updates
		logger.Debug("Received openvpn_status_update from agent %s", agent.ID)
		g.handleOpenVPNStatusUpdate(agent, msg)
	case "openvpn_client_connect":
		// Agent sends OpenVPN client connection event
		logger.Debug("Received openvpn_client_connect from agent %s", agent.ID)
		g.handleOpenVPNClientConnect(agent, msg)
	case "openvpn_client_disconnect":
		// Agent sends OpenVPN client disconnection event
		logger.Debug("Received openvpn_client_disconnect from agent %s", agent.ID)
		g.handleOpenVPNClientDisconnect(agent, msg)
	case "openvpn_client_stats":
		// Agent sends OpenVPN client traffic statistics
		logger.Debug("Received openvpn_client_stats from agent %s", agent.ID)
		g.handleOpenVPNClientStats(agent, msg)
	case "openvpn_status_sync":
		// Agent sends periodic status sync with currently connected clients
		logger.Debug("Received openvpn_status_sync from agent %s", agent.ID)
		g.handleOpenVPNStatusSync(agent, msg)
	case "openvpn_config_sync":
		// Agent sends OpenVPN interface configuration sync (analogous to WireGuard sync)
		logger.Debug("Received openvpn_config_sync from agent %s", agent.ID)
		g.handleOpenVPNConfigSync(agent, msg)
	case "agent_request":
		// Agent sends various requests (overlay sync, etc.)
		logger.Info("Received agent_request from agent %s: %v", agent.ID, msg.Data["request_type"])
		g.handleAgentRequest(agent, msg)
	case "system_activity_event":
		// Agent sends system activity events (OpenVPN start/stop/restart, etc.)
		logger.Debug("Received system_activity_event from agent %s", agent.ID)
		g.handleSystemActivityEvent(agent, msg)
	case "overlay_shield_metrics":
		// Agent sends overlay client connection metrics for Active Shields visualization
		logger.Info("[CASE-MATCH] Matched overlay_shield_metrics case for agent %s", agent.ID)
		logger.Debug("Received overlay_shield_metrics from agent %s", agent.ID)
		g.handleOverlayShieldMetrics(agent, msg)
	case MessageTypeDNSConfigAck:
		// Agent acknowledges DNS configuration sync
		logger.Debug("Received dns_config_ack from agent %s", agent.ID)
		g.handleDNSConfigAck(agent, msg)
	case MessageTypeDNSMetrics:
		// Agent reports DNS metrics (CoreDNS statistics)
		logger.Debug("Received dns_metrics from agent %s", agent.ID)
		g.handleDNSMetricsReport(agent, msg)
	case MessageTypeDNSTestResult:
		// Agent returns DNS test result
		logger.Debug("Received dns_test_result from agent %s", agent.ID)
		g.handleDNSTestResult(agent, msg)

	// Log Rotation Configuration Messages (v0.7.4)
	case MessageTypeLogRotationConfigAck:
		// Agent acknowledges log rotation configuration sync
		logger.Debug("Received log_rotation_config_ack from agent %s", agent.ID)
		g.HandleLogRotationConfigAck(agent, msg)
	case MessageTypeLogRotationStatus:
		// Agent reports log rotation status
		logger.Debug("Received log_rotation_status from agent %s", agent.ID)
		g.HandleLogRotationStatus(agent, msg)

	// Suricata Tuning Configuration Messages
	case MessageTypeSuricataTuningConfigAck:
		logger.Debug("Received suricata_tuning_config_ack from agent %s", agent.ID)
		g.HandleSuricataTuningConfigAck(agent, msg)

	// OpenVPN Overlay Namespace Messages (v0.7.4)
	case "ovpn_overlay_status_update":
		// Agent sends OpenVPN overlay exit status update
		logger.Debug("Received ovpn_overlay_status_update from agent %s", agent.ID)
		g.handleOvpnOverlayStatusUpdate(agent, msg)
	case "ovpn_overlay_sync":
		// Agent sends full state sync of all OpenVPN overlay exits
		logger.Debug("Received ovpn_overlay_sync from agent %s", agent.ID)
		g.handleOvpnOverlaySync(agent, msg)
	case "ovpn_overlay_activated":
		// Agent confirms exit activation
		logger.Debug("Received ovpn_overlay_activated from agent %s", agent.ID)
		g.handleOvpnOverlayActivated(agent, msg)
	case "ovpn_overlay_deactivated":
		// Agent confirms exit deactivation
		logger.Debug("Received ovpn_overlay_deactivated from agent %s", agent.ID)
		g.handleOvpnOverlayDeactivated(agent, msg)
	case "ovpn_overlay_health_check":
		// Agent reports health check results
		logger.Debug("Received ovpn_overlay_health_check from agent %s", agent.ID)
		g.handleOvpnOverlayHealthCheck(agent, msg)

	// IPSec Client Connection Events (SA monitor)
	case "ipsec_client_connected":
		// Agent detected new IPSec client SA - trigger auto-routing
		logger.Info("Received ipsec_client_connected from agent %s", agent.ID)
		go g.handleIPSecClientConnected(agent, msg)
	case "ipsec_client_disconnected":
		// Agent detected IPSec client SA removal - cleanup routing
		logger.Info("Received ipsec_client_disconnected from agent %s", agent.ID)
		go g.handleIPSecClientDisconnected(agent, msg)
	case "ipsec_metrics":
		// Agent sends periodic IPSec traffic metrics from swanctl --list-sas
		logger.Debug("Received ipsec_metrics from agent %s", agent.ID)
		go g.handleIPSecMetrics(agent, msg)

	// VPN Client IP Change Events (border-crossing auto-rerouting)
	case "openvpn_client_ip_changed":
		// Agent detected OpenVPN client public IP change (border crossing)
		logger.Info("Received openvpn_client_ip_changed from agent %s", agent.ID)
		go g.handleOpenVPNClientIPChanged(agent, msg)
	case "ipsec_client_ip_changed":
		// Agent detected IPSec client public IP change (border crossing)
		logger.Info("Received ipsec_client_ip_changed from agent %s", agent.ID)
		go g.handleIPSecClientIPChanged(agent, msg)

	// System Updates Messages (apt package management)
	case "updates_summary":
		logger.Debug("Received updates_summary from agent %s", agent.ID)
		g.handleUpdatesSummary(agent, msg)
	case "update_check_result":
		logger.Debug("Received update_check_result from agent %s", agent.ID)
		g.handleSystemUpdateResult(agent, msg)
	case "upgrade_output":
		logger.Debug("Received upgrade_output from agent %s", agent.ID)
		g.handleSystemUpdateResult(agent, msg)
	case "upgrade_complete":
		logger.Debug("Received upgrade_complete from agent %s", agent.ID)
		g.handleSystemUpdateResult(agent, msg)

	case "domain_routing_learned_ips":
		g.handleDomainRoutingLearnedIPs(agent, msg)
	case "domain_routing_ack":
		success, _ := msg.Data["success"].(bool)
		if success {
			logger.Debug("Domain routing sync acknowledged by agent %s", agent.ID)
		} else {
			errMsg, _ := msg.Data["error"].(string)
			logger.Warning("Domain routing sync failed on agent %s: %s", agent.ID, errMsg)
		}

	case "network_access_ack":
		success, _ := msg.Data["success"].(bool)
		if success {
			logger.Debug("Network access sync acknowledged by agent %s", agent.ID)
		} else {
			errMsg, _ := msg.Data["error"].(string)
			logger.Warning("Network access sync failed on agent %s: %s", agent.ID, errMsg)
		}

	// Service Discovery Messages
	case "service_health_result":
		logger.Debug("Received service_health_result from agent %s", agent.ID)
		g.handleServiceHealthResult(agent, msg)
	case "service_dns_sync_ack":
		success, _ := msg.Data["success"].(bool)
		if success {
			logger.Debug("Service DNS sync acknowledged by agent %s", agent.ID)
		} else {
			errMsg, _ := msg.Data["error"].(string)
			logger.Warning("Service DNS sync failed on agent %s: %s", agent.ID, errMsg)
		}

	// Agent Binary Self-Update Status
	case "agent_binary_update_status":
		logger.Debug("Received agent_binary_update_status from agent %s", agent.ID)
		g.handleAgentBinaryUpdateStatusMessage(agent, msg)

	// Agent Binary Update Health Check (post-update verification)
	case "agent_binary_update_health":
		logger.Debug("Received agent_binary_update_health from agent %s", agent.ID)
		g.handleAgentBinaryUpdateHealthMessage(agent, msg)

	// Agent Config Backup Responses
	case "agent_backup_status":
		logger.Debug("Received agent_backup_status from agent %s", agent.ID)
		g.handleAgentBackupStatus(agent, msg)
	case "agent_backup_list":
		logger.Debug("Received agent_backup_list from agent %s", agent.ID)
		g.handleAgentBackupListResponse(agent, msg)
	case "agent_backup_data":
		logger.Debug("Received agent_backup_data from agent %s", agent.ID)
		g.handleAgentBackupDataResponse(agent, msg)
	case "agent_backup_delete_result":
		logger.Debug("Received agent_backup_delete_result from agent %s", agent.ID)
		g.handleAgentBackupDeleteResponse(agent, msg)

	// Device Posture and Traffic Flow reports
	case "posture_report":
		logger.Debug("Received posture_report from agent %s", agent.ID)
		if g.postureReportHandler != nil {
			g.postureReportHandler.HandlePostureReport(agent, msg)
		}

	case "traffic_flow_report":
		logger.Debug("Received traffic_flow_report from agent %s", agent.ID)
		if flows, ok := msg.Data["flows"].([]interface{}); ok {
			go g.writeTrafficFlows(agent.ID, flows)
		}

	case "mtu_discovery_progress", "mtu_discovery_result", "mtu_discovery_complete":
		// Forward MTU discovery updates to browser WebSocket clients
		g.BroadcastToFrontendClients(map[string]interface{}{
			"type": msg.Type,
			"data": msg.Data,
		})

	default:
		if msg.Type == "overlay_shield_metrics" {
			logger.Info("[DEFAULT] FELL TO DEFAULT! Message type: '%s' from agent %s", msg.Type, agent.ID)
		}
		logger.Info("Unknown message type from agent %s: %s", agent.ID, msg.Type)
	}
}
