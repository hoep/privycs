package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// handleAgentAuth handles agent authentication
func (g *Gateway) handleAgentAuth(agent *AgentConnection, msg GatewayMessage) {
	agentID, ok := msg.Data["agent_id"].(string)
	if !ok {
		logger.Info("Invalid auth message from %s", agent.RemoteAddr)
		g.sendAuthResponse(agent, false, "Invalid agent ID")
		return
	}

	location, _ := msg.Data["location"].(string)
	token, _ := msg.Data["token"].(string)
	version, _ := msg.Data["version"].(string)
	buildNumber, _ := msg.Data["build_number"].(string)

	// Pinned gateway-signing pubkey baked into the agent binary at build
	// time. Empty for legacy agents that pre-date the embed. Drift between
	// this and the gateway's currently-active pubkey means the NEXT
	// agent_binary_update for this agent will fail signature verification
	// (the v0.9.0.3 fleet-update outage). Logging a Warning here surfaces
	// it BEFORE the broken update gets attempted.
	agentPinnedPubKey, _ := msg.Data["agent_signing_pub_key_hex"].(string)
	// Agents from the public release embed no key; they pin the key this
	// gateway announces in the auth response on first use (TOFU). Such an
	// agent reports an empty key on its very first connect.
	agentDoesTOFU, _ := msg.Data["agent_signing_tofu"].(bool)
	// AmneziaWG capability — agent reports whether the host has the
	// amneziawg kernel module loaded plus awg/awg-quick on PATH. Older
	// agents that pre-date this field send no value and we conservatively
	// store false. Persisted to agent_configurations.awg_capable so the
	// frontend can disable the obfuscation toggle for non-capable agents.
	awgCapable, _ := msg.Data["awg_capable"].(bool)

	// Container/VM awareness — agent reports systemd-detect-virt --container
	// (true inside LXC/docker, false on host/VM). Older agents send nothing
	// and we conservatively store false (host/VM). Persisted to
	// agent_configurations.is_container so the frontend can disable the
	// WireGuard/AmneziaWG kernel-module install option on containers.
	isContainer, _ := msg.Data["is_container"].(bool)

	// DNS-stack capability — agent reports whether the host can run the
	// domain-routing DNS stack (dnsmasq + ipset + ip-rule) and whether the
	// optional CoreDNS resolver is installed. Older agents send nothing and we
	// conservatively store false. Persisted to
	// agent_configurations.dns_routing_capable / coredns_installed so the
	// frontend can filter valid copy-to-agent / deploy-stack targets.
	dnsRoutingCapable, _ := msg.Data["dns_routing_capable"].(bool)
	coreDNSInstalled, _ := msg.Data["coredns_installed"].(bool)

	// Local subnet list — non-VPN physical interface CIDRs the agent runs
	// on. validateSubnetNotLocalForAgent uses this list to reject a VPN
	// create whose tunnel range would collide with a physical interface
	// on the host. JSON unmarshals []string into []interface{} so we
	// flatten back to []string before persisting as JSONB.
	var localSubnets []string
	if raw, ok := msg.Data["local_subnets"].([]interface{}); ok {
		for _, v := range raw {
			if s, ok := v.(string); ok && s != "" {
				localSubnets = append(localSubnets, s)
			}
		}
	}

	// Validate JWT token if not using mTLS
	if !agent.Authenticated {
		verifiedAgentID, ok := g.validateAgentJWTReturningID(token)
		if !ok {
			g.sendAuthResponse(agent, false, "Invalid token")
			return
		}
		// SECURITY: bind the connection to the identity cryptographically proven by the
		// token, NOT the attacker-controllable message agent_id. A non-empty message
		// agent_id that disagrees with the verified claim is a cross-agent impersonation
		// attempt (a valid token for agent A trying to register the connection as B).
		if agentID != "" && agentID != verifiedAgentID {
			logger.Warning("[AUTH] agent_id mismatch: message=%q token=%q from %s -- possible impersonation, rejecting", agentID, verifiedAgentID, agent.RemoteAddr)
			g.sendAuthResponse(agent, false, "agent_id does not match token")
			return
		}
		agentID = verifiedAgentID // bind identity from the verified token claim
		agent.Authenticated = true
	} else {
		// Logged in already, by certificate or an earlier login: a further auth
		// message cannot turn the connection into another agent.
		if agentID != "" && agentID != agent.ID {
			logger.Warning("[AUTH] agent %s tried to log in as %q from %s, rejecting", agent.ID, agentID, agent.RemoteAddr)
			g.sendAuthResponse(agent, false, "agent_id does not match token")
			return
		}
		agentID = agent.ID
	}

	agent.ID = agentID
	agent.Location = location
	agent.Hostname = agentID // Use agent ID for notifications (e.g., agent-example)
	agent.Version = version
	agent.BuildNumber = buildNumber
	agent.PinnedAgentSigningPubKeyHex = effectivePinnedAgentKey(agentPinnedPubKey, agentDoesTOFU, announcedAgentSigningPubKeyHex())
	agent.loggedIn.Store(true) // after ID: other workers read it once this is set

	// Persist AWG capability + local subnets so the gateway/frontend can
	// read them without an in-memory lookup of the live agent connection.
	// The UPSERT-style query touches only these two columns; other
	// agent_configurations fields are left to other code paths to manage.
	if g.dbManager != nil {
		// Marshal localSubnets to JSON for the JSONB column. Empty slice
		// becomes "[]" (not NULL) so the validator query can rely on a
		// non-null value when the column exists.
		subnetsJSON, _ := json.Marshal(localSubnets)
		if subnetsJSON == nil {
			subnetsJSON = []byte("[]")
		}
		// Capture the PRIOR awg_capable and the current count of
		// obfuscation-enabled (AmneziaWG) interfaces this agent owns BEFORE
		// the upsert below overwrites awg_capable. A true->false transition
		// on an agent that still owns AmneziaWG interfaces means those
		// interfaces can no longer be deployed and operators must be alerted.
		// On a fresh agent (no agent_configurations row yet) the SELECT
		// returns no rows, leaving prevAwgCapable=false so no alert fires.
		var prevAwgCapable bool
		var awgIfaceCount int
		_ = g.dbManager.GetDB().QueryRowContext(context.Background(), `
			SELECT COALESCE(ac.awg_capable, false),
			       (SELECT COUNT(*) FROM wireguard_interfaces wi
			          WHERE wi.agent_id = $1 AND wi.obfuscation_enabled = true)
			FROM agent_configurations ac WHERE ac.agent_id = $1`,
			agentID).Scan(&prevAwgCapable, &awgIfaceCount)

		authSQL := repository.NewWebsocketAuthSQL(g.dbManager.GetDB())
		dbErr := authSQL.UpsertAgentCapabilities(context.Background(),
			agentID, awgCapable, isContainer, string(subnetsJSON))
		if dbErr != nil {
			logger.Warning("Failed to persist agent capability/subnets for %s: %v", agentID, dbErr)
		}

		// AmneziaWG capability regression alert: only when the agent LOST the
		// capability (true->false) AND still owns obfuscation-enabled
		// interfaces. The DB-observed true->false transition is the anti-spam
		// guard — auth fires on every reconnect, but a bare awgCapable==false
		// (never had it) must not alert.
		if prevAwgCapable && !awgCapable && awgIfaceCount > 0 && g.notificationDispatcher != nil {
			g.notificationDispatcher.Dispatch(CreateAWGCapabilityLostEvent(agentID, awgIfaceCount))
		}

		// DNS-stack capability flags (separate upsert so the awg/is_container/
		// subnets query above stays byte-identical). Runs after it so the
		// agent_configurations row already exists for the ON CONFLICT update.
		// A (re)registration always writes; heartbeats then write on change.
		agentDNSCapsSeen.Delete(agentID)
		var dnsErr error
		if _, reported := msg.Data["coredns_installed"]; reported {
			dnsErr = persistAgentDNSCapabilities(authSQL, agentID, msg.Data)
		} else {
			// Older agents send nothing: store false as before.
			dnsErr = authSQL.UpsertAgentDNSCapabilities(context.Background(),
				agentID, dnsRoutingCapable, coreDNSInstalled)
		}
		if dnsErr != nil {
			logger.Warning("Failed to persist agent DNS capability for %s: %v", agentID, dnsErr)
		}
	}

	// Drift check: compare the agent's pinned pubkey to the gateway's
	// currently-active pubkey. Mismatch means the next auto-update for
	// this agent WILL fail signature verify. Logging a Warning here gives
	// operators a chance to react before the failure manifests (proactive
	// detection of the v0.9.0.3 silent-key-drift failure mode).
	if agentPinnedPubKey != "" {
		activePubKey := agentSigningSvc.PubKeyHex()
		if activePubKey != "" && !strings.EqualFold(agentPinnedPubKey, activePubKey) {
			logger.Warning(
				"[AgentSign] DRIFT: agent %s pinned pubkey %s, gateway active %s -- next agent_binary_update WILL fail signature verify (this agent must be re-deployed before next release)",
				agentID, agentPinnedPubKey, activePubKey,
			)
		}
	}

	// Register agent
	g.RegisterAgent(agent)

	// Check if agent was restarting from a binary update and mark complete
	g.checkAndCompleteBinaryUpdate(agent)

	// (Auto-update is NOT triggered on agent reconnect by design -- the
	// gateway sweeps connected agents proactively at start AND when the
	// operator flips the toggle from OFF to ON. Triggering on every
	// reconnect would push updates to agents whose link is flaky, and
	// would also push to agents that were intentionally pinned to an
	// older version for testing or rollback purposes.)

	// Send auth confirmation
	g.sendAuthResponse(agent, true, "Authenticated successfully")

	// Send overlay configuration from DB to agent (replaces overlay-state.json file)
	go g.sendOverlayPeersToAgent(agent)

	// Send OpenVPN overlay exits configuration from DB to agent
	go g.sendOpenVPNOverlayExitsToAgent(agent)

	// Enhanced authentication logging
	logger.Info("Agent authenticated successfully: %s from %s", agent.ID, agent.Location)
	logger.Debug("Agent %s authentication completed with token validation", agent.ID)
}

// sendAuthResponse sends authentication response to agent
func (g *Gateway) sendAuthResponse(agent *AgentConnection, success bool, message string) {
	response := authResponseMessage(agent.ID, success, message, announcedAgentSigningPubKeyHex())
	if err := agent.SendMessage(response); err != nil {
		logger.Warning("Failed to send WebSocket message: %v", err)
	}

	// If authentication successful, send configurations after a small delay
	// to ensure agent's message handler is ready
	if success {
		go func() {
			time.Sleep(100 * time.Millisecond)
			g.sendLogLevelConfig(agent)
			g.sendSystemConfig(agent)
			// Trigger routing sync after successful authentication
			time.Sleep(50 * time.Millisecond)
			g.sendRoutingSyncToAgent(agent)

			// IP rules sync (v0.9.0.12): push per-agent Policy Routing entries
			// right after the route sync so the agent has a coherent picture
			// of both routes AND rules in the same connect window.
			time.Sleep(20 * time.Millisecond)
			g.sendIPRulesSyncToAgent(agent)

			// NEW: Sync WireGuard AllowedIPs with route assignments (Task 5.5.2)
			// This ensures WireGuard peers have the correct AllowedIPs for all assigned routes
			time.Sleep(50 * time.Millisecond)
			go g.syncAssignedPeerNetworks(context.Background(), agent.ID)

			// DNS Configuration Sync: Push CoreDNS config to agent on connect
			time.Sleep(50 * time.Millisecond)
			g.SyncDNSConfigOnAgentConnect(agent.ID)

			// Log Rotation Configuration Sync: Push logrotate config on connect
			time.Sleep(50 * time.Millisecond)
			g.SyncLogRotationOnAgentConnect(agent.ID)

			// Suricata Tuning Sync: Push worker/ring/block-size config on connect.
			// Agent auto-detects effective cpuset and applies if mismatch.
			time.Sleep(50 * time.Millisecond)
			g.SyncSuricataTuningOnAgentConnect(agent.ID)

			// Posture and traffic flow intervals: agents keep them in memory only.
			time.Sleep(50 * time.Millisecond)
			g.SyncCollectorIntervalsOnAgentConnect(agent.ID)

			// Stored modules and TCP tunnels the agent keeps no copy of.
			time.Sleep(50 * time.Millisecond)
			g.ReplayAgentConfigOnConnect(agent.ID)

			// Site-to-site tunnels created before autostart was applied.
			go g.repairS2SAutostartOnAgentConnect(agent.ID)

			// Domain Routing Sync: Push domain routing groups + DoH block list on connect
			time.Sleep(50 * time.Millisecond)
			_ = g.syncDomainRoutingToAgent(agent.ID) // logs its errors

			// Network Access Enforcement Sync: Push per-client iptables rules on connect
			time.Sleep(50 * time.Millisecond)
			g.syncNetworkAccessToAgent(agent.ID)

			// Port-forward sync (inbound ingress): pushed LAST on purpose. The
			// network-access sync above re-inserts the PRIVYCS-ACCESS jump at
			// FORWARD position 1; running the port-forward sync afterwards lets it
			// re-assert the PRIVYCS-PORTFWD-FWD jump ABOVE PRIVYCS-ACCESS (H2
			// ordering contract). Declarative desired-state; re-running on every
			// connect is also what makes it survive agent/host restarts (H5).
			time.Sleep(50 * time.Millisecond)
			g.syncPortForwardsToAgent(agent.ID)
		}()
	}
}

// sendLogLevelConfig sends current log level configuration to agent
func (g *Gateway) sendLogLevelConfig(agent *AgentConnection) {
	// First send gateway-global config
	configMsg := GatewayMessage{
		Type:      MessageTypeConfig,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"log_level":    g.config.LogLevel,
			"enable_debug": g.config.EnableDebug,
		},
	}

	logger.Debug("Sending log level config to agent %s: level=%s, debug=%v",
		agent.ID, g.config.LogLevel, g.config.EnableDebug)

	if err := agent.SendMessage(configMsg); err != nil {
		logger.Error("Failed to send log level config to agent %s: %v", agent.ID, err)
	}

	// Then push agent-specific persisted log config (overrides global if set)
	g.pushLogConfigToAgent(agent)
}

// sendSystemConfig sends system configuration to agent (intervals, etc.)
func (g *Gateway) sendSystemConfig(agent *AgentConnection) {
	// Load agent-specific intervals and overlay config from database
	var metricsInterval, vpnMonitorInterval, crowdsecInterval, firewallInterval string
	var vpnTrafficInterval, overlayHealthInterval string
	var overlayVethBaseSubnet string
	var overlayVethPrefixLength int
	var dnsEnforcementMode, dnsIPv4Primary, dnsIPv6Primary string

	err := repository.NewWebsocketAuthSQL(g.dbManager.GetDB()).
		GetAgentSystemConfigRow(context.Background(), agent.ID).Scan(
		&metricsInterval,
		&vpnMonitorInterval,
		&crowdsecInterval,
		&firewallInterval,
		&vpnTrafficInterval,
		&overlayHealthInterval,
		&overlayVethBaseSubnet,
		&overlayVethPrefixLength,
		&dnsEnforcementMode,
		&dnsIPv4Primary,
		&dnsIPv6Primary,
	)

	if err != nil {
		// If agent not found in DB, use defaults
		logger.Warning("Failed to load config from DB for agent %s: %v, using defaults", agent.ID, err)
		metricsInterval = "2s"
		vpnMonitorInterval = "2s"
		crowdsecInterval = "5m"
		firewallInterval = "30s"
		vpnTrafficInterval = "30s"
		overlayHealthInterval = "1m"
		overlayVethBaseSubnet = "10.200.0.0/16"
		overlayVethPrefixLength = 30
		dnsEnforcementMode = "off"
	}

	// Load DNS networks from agent_configurations or derive from common bypass networks
	dnsNetworks := g.getDNSNetworksForAgent(agent.ID)

	systemConfigMsg := GatewayMessage{
		Type:      "system_config",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metrics_collection_interval":   metricsInterval,
			"vpn_monitor_interval":          vpnMonitorInterval,
			"crowdsec_report_interval":      crowdsecInterval,
			"firewall_drift_check_interval": firewallInterval,
			"vpn_traffic_metrics_interval":  vpnTrafficInterval,
			"overlay_health_check_interval": overlayHealthInterval,
			"overlay_veth_base_subnet":      overlayVethBaseSubnet,
			"overlay_veth_prefix_length":    overlayVethPrefixLength,
			"dns_networks":                  dnsNetworks,
			// v0.8.3.0 — per-agent DNS bypass enforcement. Agent translates
			// the mode string into iptables/ipset rules that drop client-side
			// DoT/DoH attempts to public resolvers, forcing all DNS through
			// the agent's pushed resolver (and hence through any local
			// blocklists like AdGuard).
			"dns_enforcement_mode": dnsEnforcementMode,
			"dns_ipv4_primary":     dnsIPv4Primary,
			"dns_ipv6_primary":     dnsIPv6Primary,
		},
	}

	logger.Info("Sending system config to agent %s: Metrics=%s, VPNMonitor=%s, CrowdSec=%s, Firewall=%s, VPNTraffic=%s, OverlayHealth=%s",
		agent.ID, metricsInterval, vpnMonitorInterval, crowdsecInterval, firewallInterval, vpnTrafficInterval, overlayHealthInterval)

	if err := agent.SendMessage(systemConfigMsg); err != nil {
		logger.Error("Failed to send system config to agent %s: %v", agent.ID, err)
	} else {
		logger.Debug("System config sent successfully to agent %s", agent.ID)
	}
}

// getDNSNetworksForAgent derives DNS networks from the configured DNS servers
// Uses existing dns_ipv4_primary/secondary from agent_configurations
// Converts DNS server IPs to /24 networks for namespace routing
func (g *Gateway) getDNSNetworksForAgent(agentID string) []string {
	if g.dbManager == nil {
		return []string{}
	}

	db := g.dbManager.GetDB()
	if db == nil {
		return []string{}
	}

	// Read existing DNS server configuration from agent_configurations
	var dnsPrimary, dnsSecondary sql.NullString
	err := repository.NewWebsocketAuthSQL(db).
		GetAgentDNSServersRow(context.Background(), agentID).Scan(&dnsPrimary, &dnsSecondary)

	if err != nil {
		logger.Warning("Failed to query DNS servers for agent %s: %v", agentID, err)
		return []string{}
	}

	// Convert DNS server IPs to /24 networks
	// e.g., 10.100.10.8 -> 10.100.10.0/24
	networkSet := make(map[string]bool)

	if dnsPrimary.Valid && dnsPrimary.String != "" {
		if network := ipToNetwork(dnsPrimary.String); network != "" {
			networkSet[network] = true
		}
	}

	if dnsSecondary.Valid && dnsSecondary.String != "" {
		if network := ipToNetwork(dnsSecondary.String); network != "" {
			networkSet[network] = true
		}
	}

	// Convert map to slice
	var dnsNetworks []string
	for network := range networkSet {
		dnsNetworks = append(dnsNetworks, network)
	}

	logger.Debug("Derived DNS networks for agent %s from configured servers: %v", agentID, dnsNetworks)
	return dnsNetworks
}

// ipToNetwork converts an IP address to its /24 network
// e.g., "10.100.10.8" -> "10.100.10.0/24"
func ipToNetwork(ipStr string) string {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return ""
	}

	// Convert to IPv4 if possible
	ip4 := ip.To4()
	if ip4 == nil {
		return "" // Skip IPv6 for now
	}

	// Create /24 network
	network := net.IPNet{
		IP:   net.IPv4(ip4[0], ip4[1], ip4[2], 0),
		Mask: net.CIDRMask(24, 32),
	}

	return network.String()
}

// sendOverlayPeersToAgent sends overlay VPN exit point configuration from DB to agent
// This replaces the need for /var/lib/privycs/overlay-state.json file
func (g *Gateway) sendOverlayPeersToAgent(agent *AgentConnection) {
	// Small delay to ensure agent is ready to receive commands after auth
	time.Sleep(500 * time.Millisecond)

	if g.dbManager == nil {
		logger.Error("Cannot send overlay config to agent %s: database not available", agent.ID)
		return
	}

	db := g.dbManager.GetDB()
	if db == nil {
		logger.Error("Cannot send overlay config to agent %s: database connection not available", agent.ID)
		return
	}

	// Query all VPN exit points (overlay_providers) for this agent
	// COALESCE on overlay_autostart: NULL or false in legacy data defaults to true for VPN exits
	rows, err := repository.NewWebsocketAuthSQL(db).ListAgentOverlayProviderPeersRows(context.Background(), agent.ID)

	if err != nil {
		logger.Error("Failed to query overlay config for agent %s: %v", agent.ID, err)
		return
	}
	defer rows.Close()

	var peers []map[string]interface{}
	for rows.Next() {
		var peerID, interfaceID int
		var peerName string
		var autostart bool
		var publicKey, endpoint, allowedIPs string
		var keepalive sql.NullInt64
		var presharedKey, privateKey, vethSubnet sql.NullString
		var wgInterfaceIP string

		err := rows.Scan(&peerID, &peerName, &interfaceID, &autostart,
			&publicKey, &endpoint, &allowedIPs, &keepalive,
			&presharedKey, &privateKey, &vethSubnet, &wgInterfaceIP)

		if err != nil {
			logger.Error("Failed to scan overlay peer row: %v", err)
			continue
		}

		// Allocate subnet if not already assigned (collision-free allocation)
		if !vethSubnet.Valid || vethSubnet.String == "" {
			if g.subnetAllocator != nil {
				allocatedSubnet, _, allocErr := g.subnetAllocator.AllocateSubnetForAgent(context.Background(), peerID, agent.ID)
				if allocErr != nil {
					logger.Error("Failed to allocate subnet for peer %d: %v", peerID, allocErr)
				} else {
					vethSubnet.Valid = true
					vethSubnet.String = allocatedSubnet
					logger.Info("Allocated subnet %s for peer %s (ID: %d)", allocatedSubnet, peerName, peerID)
				}
			}
		}

		peer := map[string]interface{}{
			"peer_id":      peerID,
			"peer_name":    peerName,
			"interface_id": interfaceID,
			"autostart":    autostart,
			"public_key":   publicKey,
			"endpoint":     endpoint,
			"allowed_ips":  allowedIPs,
		}

		if keepalive.Valid {
			peer["persistent_keepalive"] = keepalive.Int64
		}
		if presharedKey.Valid && presharedKey.String != "" {
			// Decrypt PSK before sending to agent (DB stores encrypted values)
			if decPSK, err := g.agentKeyManager.DecryptWithAgentKey(agent.ID, presharedKey.String); err == nil {
				peer["preshared_key"] = decPSK
			} else if decPSK, err := g.agentKeyManager.decryptKey(presharedKey.String); err == nil {
				peer["preshared_key"] = decPSK
			}
		}
		if privateKey.Valid && privateKey.String != "" {
			// Decrypt private key before sending to agent
			if decKey, err := g.agentKeyManager.DecryptWithAgentKey(agent.ID, privateKey.String); err == nil {
				peer["private_key"] = decKey
			} else if decKey, err := g.agentKeyManager.decryptKey(privateKey.String); err == nil {
				peer["private_key"] = decKey
			}
		}
		if vethSubnet.Valid && vethSubnet.String != "" {
			peer["veth_subnet"] = vethSubnet.String
		}
		if wgInterfaceIP != "" {
			peer["wg_interface_ip"] = wgInterfaceIP
		}

		peers = append(peers, peer)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query overlay config for agent %s: %v", agent.ID, err)
		return
	}

	logger.Info("Sending overlay config to agent %s: %d VPN exit points", agent.ID, len(peers))

	// Send overlay_config_sync command to agent
	message := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command": "overlay_config_sync",
			"args": map[string]interface{}{
				"peers": peers,
			},
		},
		RequestID: generateRequestID(),
	}

	if err := agent.SendMessage(message); err != nil {
		logger.Error("Failed to send overlay config to agent %s: %v", agent.ID, err)
	} else {
		logger.Info("Overlay config sent successfully to agent %s (%d peers)", agent.ID, len(peers))
	}
}

// sendOpenVPNOverlayExitsToAgent sends OpenVPN overlay exit configuration from DB to agent
// This allows the agent to rebuild its state after restart and track running namespaces
func (g *Gateway) sendOpenVPNOverlayExitsToAgent(agent *AgentConnection) {
	logger.Debug("sendOpenVPNOverlayExitsToAgent called for agent %s", agent.ID)

	// Small delay to ensure agent is ready to receive commands after auth
	time.Sleep(600 * time.Millisecond)

	logger.Debug("sendOpenVPNOverlayExitsToAgent after delay for agent %s", agent.ID)

	if g.dbManager == nil {
		logger.Error("Cannot send OpenVPN overlay exits to agent %s: database not available", agent.ID)
		return
	}

	db := g.dbManager.GetDB()
	if db == nil {
		logger.Error("Cannot send OpenVPN overlay exits to agent %s: database connection not available", agent.ID)
		return
	}

	// Query all OpenVPN overlay exits for this agent (via provider)
	rows, err := repository.NewWebsocketAuthSQL(db).ListAgentOpenVPNOverlayExitsRows(context.Background(), agent.ID)

	if err != nil {
		logger.Error("Failed to query OpenVPN overlay exits for agent %s: %v", agent.ID, err)
		return
	}
	defer rows.Close()

	var exits []map[string]interface{}
	for rows.Next() {
		var exitID, providerID int
		var exitName string
		var autostart, useDCO bool
		var configHash, vethSubnet sql.NullString

		err := rows.Scan(&exitID, &exitName, &providerID, &autostart, &configHash, &useDCO, &vethSubnet)
		if err != nil {
			logger.Error("Failed to scan OpenVPN overlay exit row: %v", err)
			continue
		}

		exit := map[string]interface{}{
			"exit_id":     exitID,
			"exit_name":   exitName,
			"provider_id": providerID,
			"autostart":   autostart,
			"use_dco":     useDCO,
		}

		if configHash.Valid {
			exit["config_hash"] = configHash.String
		}

		// Forward the Gateway-allocated veth subnet (authoritative) so the agent applies it
		// verbatim instead of recomputing locally on rebuild. NULL for legacy exits not yet
		// reported back, in which case the agent falls back to its local math.
		if vethSubnet.Valid && vethSubnet.String != "" {
			exit["veth_subnet"] = vethSubnet.String
		}

		exits = append(exits, exit)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query OpenVPN overlay exits for agent %s: %v", agent.ID, err)
		return
	}

	if len(exits) == 0 {
		logger.Debug("No OpenVPN overlay exits to send to agent %s", agent.ID)
		return
	}

	logger.Info("Sending OpenVPN overlay config to agent %s: %d exits", agent.ID, len(exits))

	// Send ovpn_overlay_config_sync command to agent
	message := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command": "ovpn_overlay_config_sync",
			"args": map[string]interface{}{
				"exits": exits,
			},
		},
		RequestID: generateRequestID(),
	}

	if err := agent.SendMessage(message); err != nil {
		logger.Error("Failed to send OpenVPN overlay exits to agent %s: %v", agent.ID, err)
	} else {
		logger.Info("OpenVPN overlay exits sent successfully to agent %s (%d exits)", agent.ID, len(exits))
	}
}

// validateJWTToken reports whether the token is a valid per-agent enrollment JWT.
func (g *Gateway) validateJWTToken(token string) bool {
	_, ok := g.validateAgentJWTReturningID(token)
	return ok
}

// validateAgentJWTReturningID validates a per-agent enrollment JWT and, on success,
// returns the agent_id cryptographically bound INSIDE the verified token. Callers
// MUST bind the connection identity to this returned value -- never to a separate,
// attacker-controllable message field -- to prevent cross-agent impersonation
// (a valid token for agent A being used to register a connection as agent B).
func (g *Gateway) validateAgentJWTReturningID(token string) (string, bool) {
	if token == "" {
		return "", false
	}

	// Strategy 1: Try real per-agent JWT validation
	if g.dbManager != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		svc := g.enrollmentService()
		agentID, err := svc.ValidateAgentJWT(ctx, token)
		if err == nil && agentID != "" {
			logger.Debug("Agent %s authenticated via per-agent JWT", agentID)
			return agentID, true
		}
		// Surface WHY the per-agent JWT was rejected. This used to be swallowed,
		// so the gateway only ever logged a generic "Invalid token" and agent-auth
		// failures were undiagnosable. The error text distinguishes the real cause:
		// no credentials for the agent (needs re-enrollment), signature invalid
		// (rotated secret / wrong gateway+DB behind the FQDN), expired, or revoked.
		if err != nil {
			logger.Warning("[AUTH] per-agent JWT rejected: %v", err)
		} else {
			logger.Warning("[AUTH] per-agent JWT rejected: token did not resolve to an agent_id")
		}
	}

	// SECURITY (P0-2): the legacy "agent-token-" prefix bypass was REMOVED. It accepted
	// ANY token with that prefix without a cryptographic check, letting an on-network
	// attacker impersonate any agent. Only per-agent enrollment JWTs (Strategy 1) are
	// accepted now; agents without a JWT must (re-)enroll.
	if strings.HasPrefix(token, "agent-token-") {
		logger.Warning("Rejected deprecated agent-token- authentication (P0-2 enforced) -- agent must re-enroll for a JWT")
	}

	return "", false
}

// handleAgentEnrollment handles the enroll_auth message from agents using enrollment tokens
func (g *Gateway) handleAgentEnrollment(agent *AgentConnection, msg GatewayMessage) {
	enrollmentToken, _ := msg.Data["enrollment_token"].(string)
	hostname, _ := msg.Data["hostname"].(string)
	osInfo, _ := msg.Data["os"].(string)
	arch, _ := msg.Data["arch"].(string)
	wgPubKey, _ := msg.Data["wireguard_public_key"].(string)
	version, _ := msg.Data["agent_version"].(string)

	if enrollmentToken == "" {
		logger.Error("Enrollment attempt without token from %s", agent.RemoteAddr)
		g.sendEnrollmentResponse(agent, false, "", "", nil, "Missing enrollment token")
		return
	}
	if hostname == "" {
		hostname = "unknown"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	svc := g.enrollmentService()
	result, err := svc.ValidateAndConsume(ctx, enrollmentToken, "", hostname, agent.RemoteAddr, osInfo, arch, version, wgPubKey)
	if err != nil {
		logger.Error("Enrollment failed for %s from %s: %v", hostname, agent.RemoteAddr, err)
		g.sendEnrollmentResponse(agent, false, "", "", nil, fmt.Sprintf("Enrollment failed: %v", err))
		return
	}

	// Set agent identity from enrollment result
	agent.ID = result.AgentID
	agent.Location = result.Location
	agent.Hostname = hostname
	agent.Version = version
	agent.Authenticated = true
	agent.loggedIn.Store(true)

	// Register agent
	g.RegisterAgent(agent)

	// Check if agent was restarting from a binary update and mark complete
	g.checkAndCompleteBinaryUpdate(agent)

	logger.Info("Agent enrolled and authenticated: %s (hostname=%s) from %s", result.AgentID, hostname, agent.RemoteAddr)

	// Send enrollment result
	g.sendEnrollmentResponse(agent, true, result.AgentID, result.JWTToken, map[string]interface{}{
		"server_id": result.ServerID,
		"location":  result.Location,
	}, "Enrollment successful")

	// Trigger post-enrollment configuration cascade (same as post-auth)
	go func() {
		time.Sleep(100 * time.Millisecond)
		g.sendLogLevelConfig(agent)
		g.sendSystemConfig(agent)
		time.Sleep(50 * time.Millisecond)
		g.sendRoutingSyncToAgent(agent)
		// v0.9.0.12: ip-rules sync in the post-enrollment cascade too
		time.Sleep(20 * time.Millisecond)
		g.sendIPRulesSyncToAgent(agent)
		time.Sleep(50 * time.Millisecond)
		go g.syncAssignedPeerNetworks(context.Background(), agent.ID)
		time.Sleep(50 * time.Millisecond)
		g.SyncDNSConfigOnAgentConnect(agent.ID)
		time.Sleep(50 * time.Millisecond)
		g.SyncLogRotationOnAgentConnect(agent.ID)
		time.Sleep(50 * time.Millisecond)
		g.SyncSuricataTuningOnAgentConnect(agent.ID)
		time.Sleep(50 * time.Millisecond)
		g.SyncCollectorIntervalsOnAgentConnect(agent.ID)
		time.Sleep(50 * time.Millisecond)
		g.ReplayAgentConfigOnConnect(agent.ID)
		go g.repairS2SAutostartOnAgentConnect(agent.ID)
		time.Sleep(50 * time.Millisecond)
		_ = g.syncDomainRoutingToAgent(agent.ID) // logs its errors
		time.Sleep(50 * time.Millisecond)
		g.syncNetworkAccessToAgent(agent.ID)
		// Port-forward sync last (after network-access), same H2/H5 contract as the
		// main connect sequence, so the enrollment cascade stays symmetric.
		time.Sleep(50 * time.Millisecond)
		g.syncPortForwardsToAgent(agent.ID)
	}()
}

// sendEnrollmentResponse sends the enrollment result back to the agent
func (g *Gateway) sendEnrollmentResponse(agent *AgentConnection, success bool, agentID, jwtToken string, config map[string]interface{}, message string) {
	data := map[string]interface{}{
		"success": success,
		"message": message,
	}
	if success {
		data["agent_id"] = agentID
		data["jwt_token"] = jwtToken
		if config != nil {
			data["config"] = config
		}
	}

	response := GatewayMessage{
		Type:      "enroll_result",
		Timestamp: time.Now(),
		Data:      data,
	}
	if err := agent.SendMessage(response); err != nil {
		logger.Warning("Failed to send enrollment response: %v", err)
	}
}
