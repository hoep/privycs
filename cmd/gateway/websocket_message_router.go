package main

import (
	"context"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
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

// messageTypeEnrollAuth is the first login of an agent, with an enrollment token.
const messageTypeEnrollAuth = "enroll_auth"

// isSiteMetrics reports whether msg carries the readings of a site (system,
// network, VPN). The health status of the agent has the same message type.
func isSiteMetrics(msg GatewayMessage) bool {
	return msg.Type == MessageTypeMetrics && msg.Data["metric_type"] != "health_status"
}

// processAgentMessage routes messages to appropriate handlers
func (g *Gateway) processAgentMessage(agent *AgentConnection, msg GatewayMessage) {
	// An inbound message proves this connection is alive. If it is nonetheless
	// absent from the registry, the gateway can read this agent and cannot command
	// it -- a state that otherwise shows as perfectly healthy everywhere, because
	// every liveness signal there is is inbound. See
	// agent_orphaned_connection_watch.go.
	g.noteAgentConnectionIfOrphaned(agent)

	// Counted here, where the message is consumed, and not where it is read: what
	// a full queue drops does not arrive. Only the metrics themselves count. Every
	// message did, so a site that still sent logs was never reported.
	if g.healthMonitor != nil && agent.ID != "" && isSiteMetrics(msg) {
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
				err := repository.NewAgentSQL(g.dbManager.GetDB()).UpdateAgentLastSeenAndVersion(context.Background(), agentID, version)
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
	case messageTypeEnrollAuth:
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
	case MessageTypePortForwardSync:
		// Agent sends port_forward_sync response after applying inbound forwards
		g.handlePortForwardSyncResponse(agent, msg)
	case MessageTypeSiteGatewayLatency:
		logger.Debug("Processing server latency message from agent %s", agent.ID)
		g.handleSiteGatewayLatency(agent, msg)
	case MessageTypePeerHealthReport:
		g.handlePeerHealthReport(agent, msg)
	case "public_endpoints_report":
		// Agent reports its public addresses over the authenticated socket.
		go safelyHandle(agent.ID, msg.Type, func() { g.handleAgentPublicEndpointsReport(agent, msg) })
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
	case "peer_endpoint_conflict":
		// Agent saw a peer's endpoint alternate: config used on two devices
		go safelyHandle(agent.ID, msg.Type, func() { g.handlePeerEndpointConflict(agent, msg) })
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
		go safelyHandle(agent.ID, msg.Type, func() { g.handleIPSecClientConnected(agent, msg) })
	case "ipsec_loaded_conns":
		// Which IPsec connections strongSwan has loaded on the site.
		go safelyHandle(agent.ID, msg.Type, func() { g.handleIPSecLoadedConns(agent.ID, msg.Data) })
	case "ipsec_live_clients":
		// Who is connected, sent once after each login of the site.
		go safelyHandle(agent.ID, msg.Type, func() { g.handleIPSecLiveClients(agent, msg) })
	case "ipsec_client_disconnected":
		// Agent detected IPSec client SA removal - cleanup routing
		logger.Info("Received ipsec_client_disconnected from agent %s", agent.ID)
		go safelyHandle(agent.ID, msg.Type, func() { g.handleIPSecClientDisconnected(agent, msg) })
	case "ipsec_metrics":
		// Agent sends periodic IPSec traffic metrics from swanctl --list-sas
		logger.Debug("Received ipsec_metrics from agent %s", agent.ID)
		go safelyHandle(agent.ID, msg.Type, func() { g.handleIPSecMetrics(agent, msg) })

	// VPN Client IP Change Events (border-crossing auto-rerouting)
	case "openvpn_client_ip_changed":
		// Agent detected OpenVPN client public IP change (border crossing)
		logger.Info("Received openvpn_client_ip_changed from agent %s", agent.ID)
		go safelyHandle(agent.ID, msg.Type, func() { g.handleOpenVPNClientIPChanged(agent, msg) })
	case "ipsec_client_ip_changed":
		// Agent detected IPSec client public IP change (border crossing)
		logger.Info("Received ipsec_client_ip_changed from agent %s", agent.ID)
		go safelyHandle(agent.ID, msg.Type, func() { g.handleIPSecClientIPChanged(agent, msg) })

	// System Updates Messages (apt package management)
	case "updates_summary":
		logger.Debug("Received updates_summary from agent %s", agent.ID)
		g.handleUpdatesSummary(agent, msg)
	case "update_check_result", "update_check_error":
		logger.Debug("Received update check answer from agent %s", agent.ID)
		g.handleSystemUpdateResult(agent, msg)
	case "upgrade_output":
		logger.Debug("Received upgrade_output from agent %s", agent.ID)
		g.handleSystemUpdateResult(agent, msg)
	case "upgrade_complete":
		logger.Debug("Received upgrade_complete from agent %s", agent.ID)
		g.handleSystemUpdateResult(agent, msg)
	case "dkms_host_action_required":
		// A containerised agent found DKMS packages it can never build. It cannot
		// fix that from the inside, so the finding travels to the UI with the
		// commands an operator has to run on the host.
		logger.Debug("Received dkms_host_action_required from agent %s", agent.ID)
		g.handleSystemUpdateResult(agent, msg)

	case "domain_routing_learned_ips":
		g.handleDomainRoutingLearnedIPs(agent, msg)
	case "domain_routing_ack":
		g.handleDomainRoutingAck(agent, msg)

	case "network_access_ack":
		g.handleNetworkAccessAck(agent, msg)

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

	case "posture_sync_ack":
		// Agent answers a posture_sync request with the ACTUAL outcome of the
		// collection. Never drop this into the default branch: a failed ack is
		// the only signal that the posture on record is stale.
		g.handlePostureSyncAck(agent, msg)

	case "killswitch_status":
		// Agent answers killswitch.enable/disable/update with the ACTUAL outcome
		// of the iptables work. The kill-switch HTTP handlers dispatch through
		// SendCommandToAgent, which never registers a pendingCommands channel, so
		// this message is the ONLY report of that outcome that ever reaches the
		// gateway. Dropping it into the default branch (the previous behaviour)
		// meant a kill switch that failed to install was recorded as enabled.
		g.handleKillSwitchStatus(agent, msg)

	case "whitelist_sync_response":
		// Agent answers crowdsec_whitelist_sync with the ACTUAL outcome of writing
		// the parser file and reloading CrowdSec. The sync is dispatched
		// fire-and-forget (crowdsec_whitelist_api.go), so this message is the only
		// report of that outcome that ever reaches the gateway.
		g.handleWhitelistSyncResponse(agent, msg)

	case "suricata_config_update_result":
		// Agent answers suricata_config_update with the ACTUAL outcome of writing
		// suricata.yaml and reloading the engine. The gateway persists the config
		// BEFORE dispatching, so a failure here means the stored config describes an
		// engine that is not running it.
		g.handleSuricataConfigUpdateResult(agent, msg)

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

// handlePostureSyncAck consumes the agent's answer to a posture_sync request.
//
// A posture_sync is triggered manually (see handleTriggerPostureCheck in
// posture_policy_api.go), which replies to the operator as soon as the message
// is written to the socket -- i.e. before the agent has collected anything. The
// ack is therefore the ONLY place where the real outcome of that collection is
// known to the gateway.
//
// A failed collection means no posture_report follows, so the compliance status
// stored for this agent keeps showing the PREVIOUS result. The UI would present
// a stale posture as if it had just been re-verified. That is precisely the
// failure that must not stay in a log line, so the failure is dispatched as a
// notification: the dispatcher persists it to system_alert_history and delivers
// it to the admins whose preferences include the category.
//
// On failure we deliberately do NOT overwrite the stored compliance state: the
// agent reported that it could not measure, not that the device became
// non-compliant. Inventing a posture verdict here would be the same class of lie
// this handler exists to expose.
func (g *Gateway) handlePostureSyncAck(agent *AgentConnection, msg GatewayMessage) {
	success, _ := msg.Data["success"].(bool)
	if success {
		logger.Debug("Posture sync acknowledged by agent %s -- collection reported successful", agent.ID)
		return
	}

	errMsg, _ := msg.Data["error"].(string)
	if errMsg == "" {
		errMsg = "agent reported the posture collection as failed without a reason"
	}
	logger.Error("Posture sync FAILED on agent %s (%s): %s -- posture on record is stale, not re-verified",
		agent.ID, agent.Hostname, errMsg)

	if g.notificationDispatcher == nil {
		return
	}
	g.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     "posture_sync_failed",
		Severity: SeverityWarning,
		Category: CategorySecurityAlerts,
		Title:    "Posture check failed: " + agent.Hostname,
		Message: "The requested device posture check did not run on agent " + agent.Hostname +
			": " + errMsg + ". The compliance status shown for this device is from the previous check and has not been re-verified.",
		Source:    agent.Hostname,
		SourceID:  agent.ID,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"agent_id": agent.ID,
			"error":    errMsg,
		},
	})
}

// handleKillSwitchStatus consumes the agent's answer to killswitch.enable /
// killswitch.disable / killswitch.update.
//
// Why this must exist at all: the kill-switch HTTP handlers (killswitch_api.go)
// dispatch via SendCommandToAgent, which writes the command to the socket and
// returns. It registers no pendingCommands channel, so no caller is waiting on a
// RequestID and the agent's reply cannot be correlated back to the request. The
// handlers therefore answer the operator 200 {"success": true} and persist
// killswitch_enabled to the DB while the iptables work is still outstanding.
//
// The agent is honest -- applyKillSwitchRules failing makes it send
// killswitch_status{status:"error"} naming the reason. Until now the gateway had
// no case for that type, so the message fell into the router's default branch
// and was logged as "Unknown message type". A kill switch that failed to install
// was thus indistinguishable from one that installed: the UI showed it enabled,
// the DB agreed, and the device was in fact routing traffic outside the tunnel.
// That is the whole point of a kill switch, so the failure is escalated as a
// CRITICAL notification: the dispatcher persists it to system_alert_history and
// fans it out to the admins.
//
// We deliberately do NOT flip killswitch_enabled back in the DB here. The status
// message carries no user_id (the agent is not told which user the request was
// for), so we cannot know which row to correct, and guessing would substitute a
// new lie for the old one. Naming the failure loudly is the honest action.
func (g *Gateway) handleKillSwitchStatus(agent *AgentConnection, msg GatewayMessage) {
	status, _ := msg.Data["status"].(string)
	message, _ := msg.Data["message"].(string)

	// Hand the outcome to an enable/disable request that is waiting on it. Without this
	// the request never learns what the agent did and has to fall back to reading the
	// agent's live iptables rules -- still truthful, but it burns the full timeout first.
	g.DeliverKillSwitchStatus(agent.ID, status, message)

	if status != "error" {
		logger.Info("Kill switch on agent %s (%s): %s -- %s", agent.ID, agent.Hostname, status, message)
		return
	}

	if message == "" {
		message = "agent reported the kill-switch operation as failed without a reason"
	}
	logger.Error("Kill switch FAILED on agent %s (%s): %s -- the stored kill-switch state does not match this device",
		agent.ID, agent.Hostname, message)

	if g.notificationDispatcher == nil {
		return
	}
	g.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     "killswitch_failed",
		Severity: SeverityCritical,
		Category: CategorySecurityAlerts,
		Title:    "Kill switch not applied: " + agent.Hostname,
		Message: "The kill-switch command sent to agent " + agent.Hostname +
			" was not applied: " + message +
			". The kill switch is shown as configured but is NOT active on this device - traffic can leave outside the VPN tunnel.",
		Source:    agent.Hostname,
		SourceID:  agent.ID,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"agent_id": agent.ID,
			"status":   status,
			"error":    message,
		},
		NotifyAll: true,
	})
}

// handleWhitelistSyncResponse consumes the agent's answer to a
// crowdsec_whitelist_sync command.
//
// The sync is dispatched fire-and-forget (crowdsec_whitelist_api.go writes the
// command to the socket and returns), so this reply is the ONLY report of the
// real outcome. Until now the router had no case for it: the agent honestly said
// the parser file could not be written or CrowdSec would not load it, and the
// gateway dropped that into the default branch. A whitelist that never reached
// the agent looks exactly like one that did -- and CrowdSec then bans the very
// IPs the operator whitelisted.
//
// A sync counts as APPLIED only when the agent both wrote the entries AND
// verified the parser loaded. Entries written without the parser loading means
// CrowdSec is not consulting the whitelist at all, so recording that as "synced"
// would be the same lie in a quieter form. That case is persisted as failed, with
// the reason, and named in the notification.
func (g *Gateway) handleWhitelistSyncResponse(agent *AgentConnection, msg GatewayMessage) {
	// No CrowdSec on the site: nothing was applied for it and nothing is
	// wrong -- no "synced" mark, no failure alarm (this runs on every
	// reconnect). Suricata's HOME_NET may still have been updated.
	if installed, ok := msg.Data["crowdsec_installed"].(bool); ok && !installed {
		logger.Info("Whitelist sync on agent %s (%s): CrowdSec is not installed, nothing applied for it", agent.ID, agent.Hostname)
		if hn, ok := msg.Data["suricata_home_net"].(string); ok && hn != "" {
			g.persistEffectiveSuricataHomeNet(agent.ID, hn)
		}
		return
	}
	success, _ := msg.Data["success"].(bool)
	parserLoaded, _ := msg.Data["parser_loaded"].(bool)
	entriesWritten := getIntValue(msg.Data, "entries_written", 0)
	errMsg, _ := msg.Data["error"].(string)

	applied := success && parserLoaded
	if !applied && errMsg == "" {
		if success {
			errMsg = "the whitelist entries were written but CrowdSec did not load the parser, " +
				"so the whitelist is NOT in effect"
		} else {
			errMsg = "agent reported the whitelist sync as failed without a reason"
		}
	}

	// Persist the truth first, so the state survives even if nobody is watching
	// the log or the notification channel.
	g.persistWhitelistSyncStatus(agent.ID, applied, entriesWritten, parserLoaded, errMsg)

	if applied {
		syncID, _ := msg.Data["sync_id"].(string)
		if sentAt, ok := whitelistSyncDispatchTime(syncID); ok {
			g.markWhitelistEntriesSynced(agent.ID, sentAt)
		}
		logger.Info("Whitelist sync applied on agent %s (%s): %d entries written, parser verified",
			agent.ID, agent.Hostname, entriesWritten)
		// Record the HOME_NET the agent actually applied, so suricata_config.home_net
		// stops drifting stale: the whitelist sync overwrites HOME_NET on the box, but
		// the DB previously only knew the value last set via the home-networks API.
		if hn, ok := msg.Data["suricata_home_net"].(string); ok && hn != "" {
			g.persistEffectiveSuricataHomeNet(agent.ID, hn)
		}
		return
	}

	logger.Error("Whitelist sync FAILED on agent %s (%s): %s -- CrowdSec on this device is NOT honouring the whitelist",
		agent.ID, agent.Hostname, errMsg)
	g.notifyWhitelistSyncFailed(agent, errMsg, entriesWritten, parserLoaded)
}

// persistEffectiveSuricataHomeNet records the HOME_NET an agent actually applied
// (reported back on a whitelist sync) into suricata_config.home_net, using the
// same repository path the home-networks API uses so all other config fields are
// preserved. Only updates an EXISTING config row -- it records reality, it does
// not invent a config the operator never created.
func (g *Gateway) persistEffectiveSuricataHomeNet(agentID, homeNet string) {
	if g.dbManager == nil || homeNet == "" {
		return
	}
	repo := NewSuricataRepository(g.dbManager.GetDB)
	cfg, err := repo.GetConfig(context.Background(), agentID)
	if err != nil || cfg == nil {
		return
	}
	if cfg.HomeNet == homeNet {
		return // already accurate
	}
	cfg.HomeNet = homeNet
	if err := repo.UpsertConfig(context.Background(), cfg); err != nil {
		logger.Error("[Whitelist] failed to record effective HOME_NET for agent %s: %v", agentID, err)
		return
	}
	logger.Info("[Whitelist] recorded effective HOME_NET for agent %s", agentID)
}

// persistWhitelistSyncStatus records the outcome of a whitelist sync in
// crowdsec_whitelist_sync. The table (and repository) already existed for exactly
// this purpose and had no writer at all -- every row kept whatever value it was
// first given, which is why a failed sync was invisible.
//
// The status vocabulary is kept to the two states this reply can actually prove:
// "synced" (entries written and parser verified) and "failed". The column default
// is already 'pending'; promoting pending -> synced/failed is what makes that
// default meaningful. parser_verified records the nuance separately, so a
// write-succeeded/parser-did-not-load sync is distinguishable from a total failure.
func (g *Gateway) persistWhitelistSyncStatus(agentID string, applied bool, entriesWritten int, parserLoaded bool, errMsg string) {
	if g.dbManager == nil {
		return
	}

	status := &repository.WhitelistSyncStatus{
		AgentID:        agentID,
		SyncStatus:     "failed",
		EntriesCount:   entriesWritten,
		ParserVerified: parserLoaded,
	}
	now := time.Now()
	status.LastSyncAt = &now
	if applied {
		status.SyncStatus = "synced"
	} else {
		reason := errMsg
		status.SyncError = &reason
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := repository.NewWhitelistRepository(g.dbManager.GetDB)
	if err := repo.CreateOrUpdateSyncStatus(ctx, status); err != nil {
		// The sync state could not be recorded. Say so: silently failing here would
		// leave the previous (possibly stale) status standing as if it were current.
		logger.Error("Failed to persist whitelist sync status for agent %s (status=%s): %v",
			agentID, status.SyncStatus, err)
	}
}

// notifyWhitelistSyncFailed escalates a failed whitelist sync to the admins.
//
// A whitelist that did not reach CrowdSec is not a cosmetic defect: CrowdSec goes
// on banning the addresses the operator explicitly exempted, which is how a
// site-to-site peer gets its IP banned and the tunnel dies. The DB row alone is
// not enough -- nothing surfaces that table in the UI today -- so the failure is
// dispatched as a notification, which the dispatcher persists to
// system_alert_history and fans out to the admins.
func (g *Gateway) notifyWhitelistSyncFailed(agent *AgentConnection, errMsg string, entriesWritten int, parserLoaded bool) {
	if g.notificationDispatcher == nil {
		return
	}
	g.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     "crowdsec_whitelist_sync_failed",
		Severity: SeverityWarning,
		Category: CategorySecurityAlerts,
		Title:    "CrowdSec whitelist not applied: " + agent.Hostname,
		Message: "The CrowdSec whitelist sent to agent " + agent.Hostname +
			" was not applied: " + errMsg +
			". The whitelist is shown as configured but is NOT in effect on this device - CrowdSec can still ban the addresses it lists.",
		Source:    agent.Hostname,
		SourceID:  agent.ID,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"agent_id":        agent.ID,
			"entries_written": entriesWritten,
			"parser_loaded":   parserLoaded,
			"error":           errMsg,
		},
		NotifyAll: true,
	})
}

// handleNetworkAccessAck consumes the agent's answer to a network_access_sync
// push and reconciles firewall_rules_cache against it.
//
// The rules are cached as PENDING (is_applied=false) at dispatch. This handler is
// the ONLY thing that promotes them to applied. Previously this reply was logged
// and discarded while cacheAccessRulesForAgent had already written is_applied=TRUE
// from a goroutine fired right after the socket write -- so an agent whose
// PRIVYCS-ACCESS chain rebuild failed still showed, in the Firewall Rules UI, an
// enforced ACL that did not exist in its kernel. A device read as protected while
// its traffic was unrestricted.
func (g *Gateway) handleNetworkAccessAck(agent *AgentConnection, msg GatewayMessage) {
	success, _ := msg.Data["success"].(bool)
	errMsg, _ := msg.Data["error"].(string)

	if g.dbManager == nil {
		logger.Warning("Network access ack from agent %s: no DB manager, cannot reconcile cache", agent.ID)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	repo := repository.NewNetworkAccessSyncSQL(g.dbManager.GetDB())

	if err := repo.MarkAgentFirewallRulesApplied(ctx, agent.ID, success); err != nil {
		// Reconciliation itself failed. Say so -- leaving it silent would let the
		// pending/applied state drift from what the agent actually did.
		logger.Error("Failed to reconcile firewall_rules_cache for agent %s (applied=%v): %v",
			agent.ID, success, err)
		return
	}

	if success {
		logger.Debug("Network access sync applied on agent %s (%s); cache promoted to applied",
			agent.ID, agent.Hostname)
		return
	}

	if errMsg == "" {
		errMsg = "agent reported the network access sync as failed without a reason"
	}
	logger.Error("Network access sync FAILED on agent %s (%s): %s -- the access ACL is NOT enforced on this device",
		agent.ID, agent.Hostname, errMsg)

	if g.notificationDispatcher == nil {
		return
	}
	g.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     "network_access_sync_failed",
		Severity: SeverityCritical,
		Category: CategorySecurityAlerts,
		Title:    "Access rules not applied: " + agent.Hostname,
		Message: "The network access rules sent to agent " + agent.Hostname +
			" were not applied: " + errMsg +
			". The rules are shown as configured but are NOT enforced on this device - " +
			"clients can reach networks the ACL is meant to block.",
		Source:    agent.Hostname,
		SourceID:  agent.ID,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"agent_id": agent.ID,
			"error":    errMsg,
		},
		NotifyAll: true,
	})
}

// handleSuricataConfigUpdateResult consumes the agent's answer to a
// suricata_config_update command.
//
// The HTTP handler (suricata_api_service_handlers.go) upserts suricata_config and
// THEN pushes the config to the agent with a bare SendMessage, treating a
// successful socket write as a successful config update. The agent replies
// suricata_config_update_result{success,message} -- and the router had no case for
// it, so a config the engine rejected was recorded as the running config.
//
// There is no room to persist a pending/failed state: suricata_config has no
// sync-status column and suricata_status is a telemetry table (see the report
// accompanying this change). So the honest action available here is to READ the
// success flag and escalate the failure loudly rather than let the divergence
// stay silent. The stored config is deliberately NOT rolled back: the operator's
// intent is a legitimate thing to keep on record, and inventing a rollback would
// discard it. What must not happen is presenting it as active when it is not.
func (g *Gateway) handleSuricataConfigUpdateResult(agent *AgentConnection, msg GatewayMessage) {
	success, _ := msg.Data["success"].(bool)
	message, _ := msg.Data["message"].(string)

	if success {
		logger.Info("Suricata config update applied on agent %s (%s): %s", agent.ID, agent.Hostname, message)
		return
	}

	if message == "" {
		message = "agent reported the Suricata config update as failed without a reason"
	}
	logger.Error("Suricata config update FAILED on agent %s (%s): %s -- the stored Suricata config is NOT the one the engine is running",
		agent.ID, agent.Hostname, message)

	if g.notificationDispatcher == nil {
		return
	}
	g.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     "suricata_config_update_failed",
		Severity: SeverityWarning,
		Category: CategorySecurityAlerts,
		Title:    "Suricata config not applied: " + agent.Hostname,
		Message: "The Suricata configuration saved for agent " + agent.Hostname +
			" was not applied: " + message +
			". The settings shown for this device are stored but are NOT running in the detection engine.",
		Source:    agent.Hostname,
		SourceID:  agent.ID,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"agent_id": agent.ID,
			"error":    message,
		},
		NotifyAll: true,
	})
}
