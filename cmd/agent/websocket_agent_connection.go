package main

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// connect establishes WebSocket connection to gateway
func (w *WebSocketAgent) connect() error {
	// CRITICAL: Check if shutting down FIRST before attempting connection
	select {
	case <-w.stopCh:
		logger.Info("connect() ABORTED - shutting down")
		return fmt.Errorf("agent shutting down")
	default:
		// Not shutting down, proceed
	}

	// Prevent concurrent connection attempts
	w.connectMutex.Lock()
	defer w.connectMutex.Unlock()

	// The first attempts after the start and connectionManager can both get here.
	// Whoever comes second must not replace a connection that works.
	if w.LoggedIn() {
		logger.Info("connect() - already connected")
		return nil
	}

	logger.Info("connect() STARTING - URL: %s", w.config.GatewayURL)

	// Parse URL
	u, err := url.Parse(w.config.GatewayURL)
	if err != nil {
		logger.Info("connect() FAILED - invalid URL: %v", err)
		return fmt.Errorf("invalid gateway URL: %w", err)
	}
	logger.Info("connect() - URL parsed successfully")

	// Configure TLS
	tlsConfig := &tls.Config{
		InsecureSkipVerify: w.config.SkipTLSVerify, // #nosec G402 - User-configurable for internal gateways
		MinVersion:         tls.VersionTLS13,
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_AES_128_GCM_SHA256,
			tls.TLS_CHACHA20_POLY1305_SHA256,
		},
	}

	// Create dialer with TLS config - shorter timeout for faster reconnection on failures
	// Buffer sizes increased to 64KB to handle large VPN metrics messages (169+ interfaces)
	dialer := &websocket.Dialer{
		TLSClientConfig:  tlsConfig,
		HandshakeTimeout: 10 * time.Second,
		ReadBufferSize:   65536, // 64KB for large incoming messages
		WriteBufferSize:  65536, // 64KB for large VPN metrics (169 interfaces ~50-100KB)
	}

	logger.Info("connect() - Dialing WebSocket... (timeout: 10s)")
	// Connect to gateway
	dialStart := time.Now()
	conn, _, err := dialer.Dial(u.String(), nil)
	dialDuration := time.Since(dialStart)
	logger.Info("connect() - Dial completed in %v", dialDuration)
	if err != nil {
		logger.Info("connect() FAILED - Dial error after %v: %v", dialDuration, err)
		return fmt.Errorf("failed to connect to gateway: %w", err)
	}

	logger.Info("connect() - WebSocket connected, setting conn...")
	w.mutex.Lock()
	w.conn = conn
	w.mutex.Unlock()

	// Initialize liveness tracker
	w.lastMessageMutex.Lock()
	w.lastMessageAt = time.Now()
	w.lastMessageMutex.Unlock()

	// Configure Ping/Pong for connection health detection
	// This is critical for detecting gateway restarts on remote agents
	// Note: Gateway HeartbeatInterval is 60s, agent heartbeat is 30s.
	// pongWait must be long enough to not expire between normal messages,
	// but short enough to detect a dead gateway quickly.
	pingInterval := 20 * time.Second
	pongWait := 45 * time.Second // Must be > pingInterval, allows 2 missed pings

	// Set initial read deadline - will be extended by each pong
	if err := conn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		logger.Warning("Failed to set initial read deadline: %v", err)
	}

	// PongHandler resets the read deadline AND the application-level liveness
	// timestamp when we receive a pong from gateway.
	//
	// Without updating lastMessageAt here, an idle gateway (sending only pong
	// frames in response to our pings, no JSON data) caused the connection
	// manager's >45s liveness check to force a reconnect every ~60s. The pong
	// IS proof the gateway is alive, so it counts as a "message received" for
	// the purpose of the liveness check.
	conn.SetPongHandler(func(appData string) error {
		logger.Info("[WS] Pong received from gateway")
		if err := conn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
			logger.Warning("Failed to reset read deadline on pong: %v", err)
		}
		w.lastMessageMutex.Lock()
		w.lastMessageAt = time.Now()
		w.lastMessageMutex.Unlock()
		return nil
	})

	// Start ping sender to detect dead connections
	go w.pingSender(pingInterval)

	// Initialise the inbound dispatch queue + worker for this connection.
	// Sized at 256 messages — large enough to buffer a config-sync burst but
	// small enough to surface backpressure quickly via the inline fallback log.
	// We replace it on every connect so stale messages from a dead connection
	// can't leak across reconnects.
	w.inboundQueue = make(chan GatewayMessage, 256)
	go w.inboundDispatchWorker()

	// CRITICAL: Drain any stale auth response from previous connection attempt
	// This prevents reading an old auth result when reconnecting
	select {
	case <-w.authResponseCh:
		logger.Debug("connect() - Drained stale auth response from channel")
	default:
		// Channel is empty, proceed
	}

	logger.Info("DEBUG: connect() - Starting messageHandler goroutine first...")
	// Start message handler BEFORE sending auth (so it can receive the response)
	go w.messageHandler()

	logger.Info("DEBUG: connect() - Sending authentication...")
	// Send authentication
	if err := w.authenticate(); err != nil {
		logger.Debug("connect() FAILED - Auth error: %v", err)
		_ = conn.Close()
		return err
	}

	// Wait for authentication response with timeout
	logger.Info("DEBUG: connect() - Waiting for authentication response...")
	select {
	case authResult := <-w.authResponseCh:
		if !authResult {
			logger.Error("Authentication failed - closing connection")
			_ = conn.Close()
			return fmt.Errorf("authentication failed")
		}
		logger.Info("DEBUG: connect() - Authentication successful!")
	case <-time.After(10 * time.Second):
		logger.Error("Authentication timeout - closing connection")
		_ = conn.Close()
		return fmt.Errorf("authentication timeout")
	}

	// Tell the gateway where clients can reach this agent. On every connect:
	// an address change usually breaks the connection, so the next connect
	// reports the new address.
	go func() {
		if err := w.reportPublicEndpoints(); err != nil {
			logger.Warning("Failed to report public endpoints: %v", err)
		}
	}()

	logger.Info("DEBUG: connect() - Sending route discovery...")
	// Send route discovery to Gateway (discover existing kernel routes)
	go w.discoverAndSendRoutes()

	logger.Info("DEBUG: connect() - Syncing overlay client routing...")
	// Sync overlay client routing for already-connected peers
	go w.syncOverlayClientRouting()

	// Start IPSec SA monitor to detect IKEv2 client connections/disconnections
	go w.startIPSecSAMonitor()

	// Run post-update health check if the agent was just updated (or rolled back).
	// This runs in a goroutine because it includes stabilization delays and should
	// not block the connection flow.
	go w.postUpdateHealthCheck()

	// Start hourly updates summary collector for dashboard card
	go w.startUpdatesSummaryCollector()

	// SECURITY (open-resolver prevention) -- runs on EVERY (re)connect: if a DNS resolver
	// (dnsmasq or CoreDNS) is present on this host, ensure the DNS firewall rules are in
	// place so port 53 is never reachable from the public IP (IPv4 + IPv6). This does NOT
	// depend on the Gateway pushing a dns_config_sync, so an agent that reconnects without
	// any DNS config push still gets its firewall verified/repaired. ensureDNSFirewallProtection
	// is per-rule idempotent, so a partial state (e.g. IPv6 rules that failed to apply at an
	// earlier boot) is healed here, and hosts without a resolver are left untouched.
	go func() {
		if isDnsmasqPresent() || isCoreDNSPresent() {
			w.ensureDNSFirewallProtection()
		}
	}()

	// DNS-RESPONSE-ROUTING -- runs now and then periodically. On the gateway host, dnsmasq
	// replies are policy-routed through table 100 (rule `from <dns-ip> lookup 100`); that table
	// must carry a return route to every agent's s2s transit subnet, or the reply falls to the
	// LAN default and never arrives -- the symptom where an agent can ping 10.100.10.254 (LAN
	// gateway) but NOT 10.100.10.150 (the DNS host), breaking DNS for the host AND its shielded
	// clients. ensureVPNSubnetRoutesInTable100() installs the CONNECTED subnets of wg*/tun*
	// tunnels (the s2s transit /31s) -- safe: connected subnets only, never peer/external-router
	// LANs (so it does NOT reintroduce the Phase-1c regression). It was otherwise only event-
	// driven, so a NEW agent's s2s link coming up on the gateway host afterwards was never
	// picked up; this periodic refresh makes it self-heal for every agent, restart-proof.
	go w.periodicVPNSubnetTable100Refresh()

	logger.Info("DEBUG: connect() COMPLETED successfully")
	return nil
}

// authenticate sends authentication message to gateway
func (w *WebSocketAgent) authenticate() error {
	// Detect AmneziaWG availability fresh on every (re)auth so an
	// operator who runs install_amneziawg.sh on a live host sees the
	// flag flip without restarting the agent. The capability cache is
	// invalidated explicitly here so we never report a stale value
	// across a reconnect.
	InvalidateAWGCapabilityCache()
	awgCap := DetectAWGCapability()

	// Enumerate non-VPN local subnets so the gateway can reject a
	// VPN-interface create whose tunnel range would overlap a physical
	// interface on this host. Without this list the gateway only knows
	// its own subnets — the agent might run on a different network and
	// the gap shows up as "interface created but won't come up".
	localSubnets := EnumerateLocalSubnets()

	authMsg := GatewayMessage{
		Type:      "auth",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"agent_id":      w.config.AgentID,
			"location":      w.config.Location,
			"token":         w.config.Token,
			"version":       version.Version,
			"build_number":  version.BuildNumber,
			"awg_capable":   awgCap.Capable(),
			"is_container":  detectIsContainer(),
			"local_subnets": localSubnets,
			// Deployable DNS stack capability flags. dns_routing_capable is
			// true iff the dnsmasq binary is present (the agent can only
			// intercept/route VPN DNS through dnsmasq). coredns_installed is
			// true iff the CoreDNS binary AND its systemd service are active.
			// The gateway uses these to decide whether to offer/trigger the
			// deploy_dns_stack command for this agent.
			"dns_routing_capable": isDnsmasqPresent(),
			"coredns_installed":   isCoreDNSPresent(),
			"coredns_version":     reportedCoreDNSVersion(),
			// Gateway-signing pubkey this agent verifies updates against:
			// the one embedded at build time, else the one pinned on first
			// use (empty before the first pin). Lets the gateway log a
			// Warning on drift BEFORE the first failed agent_binary_update
			// -- proactive detection of the v0.9.0.3 silent-key-drift
			// failure mode.
			"agent_signing_pub_key_hex": effectiveSigningPubKeyHexOnly(),
			// This agent pins the key announced in the auth response when it
			// has none yet (agent_signing_tofu.go). The gateway then treats
			// it as pinned to its active key right away instead of skipping
			// it in auto-update rollouts until the next reconnect.
			"agent_signing_tofu": true,
		},
	}

	return w.sendMessageDirect(authMsg)
}

// messageHandler handles incoming messages from gateway
func (w *WebSocketAgent) messageHandler() {
	logger.Debug("messageHandler STARTED for connection")
	defer func() {
		// Only trigger reconnect if not shutting down
		select {
		case <-w.stopCh:
			logger.Info("DEBUG: messageHandler STOPPED - shutting down, no reconnect")
		default:
			logger.Info("DEBUG: messageHandler STOPPED - triggering reconnect")
			// Non-blocking send to prevent deadlock if reconnectCh already has a signal
			select {
			case w.reconnectCh <- true:
			default:
				logger.Debug("reconnectCh already has pending signal, skipping")
			}
		}
	}()

	for {
		// Check connection state on EVERY iteration to prevent race conditions
		w.mutex.RLock()
		conn := w.conn
		w.mutex.RUnlock()

		// Check for nil connection to prevent panic
		if conn == nil {
			logger.Debug("messageHandler EXIT - connection is nil")
			return
		}

		var msg GatewayMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			logger.Debug("messageHandler EXIT - ReadJSON error: %v", err)
			return
		}

		// Extend read deadline on every received message (connection is alive)
		_ = conn.SetReadDeadline(time.Now().Add(45 * time.Second))

		// Track last message time for application-level liveness check
		w.lastMessageMutex.Lock()
		w.lastMessageAt = time.Now()
		w.lastMessageMutex.Unlock()

		logger.Debug("messageHandler received message type: %s", msg.Type)

		// Replay check before the message reaches any handler. Agent commands run
		// privileged system operations, so a repeated or stale one must be stopped
		// here rather than after it has taken effect. Warn-only unless
		// PRIVYCS_REPLAY_GUARD=enforce, so a gateway that does not stamp cannot
		// silence this agent.
		if !w.replayGuard.Allow(msg) {
			continue
		}

		// Hand off to the dispatch worker via the inbound queue so the read
		// loop never blocks on a slow handler. If the queue is full we fall
		// back to dispatching inline rather than dropping the message — that
		// will throttle the read loop but never lose data.
		if w.inboundQueue != nil {
			select {
			case w.inboundQueue <- msg:
				continue
			default:
				logger.Warning("messageHandler: inbound queue full (cap=%d), dispatching inline; gateway may be overwhelming this agent", cap(w.inboundQueue))
			}
		}

		w.dispatchInboundMessage(msg)
	}
}

// dispatchInboundMessage routes a single inbound message to its handler.
// Called either from the worker goroutine (normal path) or inline from
// messageHandler as a fallback when the queue is full.
func (w *WebSocketAgent) dispatchInboundMessage(msg GatewayMessage) {
	switch msg.Type {
	case "auth":
		w.handleAuth(msg)
	case "command":
		logger.Info("messageHandler: Received COMMAND message, forwarding to handleCommand")
		go w.handleCommand(msg)
	case "heartbeat":
		w.handleHeartbeat(msg)
	case "config":
		w.handleConfig(msg)
	case "interface_inventory":
		w.handleInterfaceInventory(msg)
	case "system_config":
		w.handleSystemConfig(msg)
	case "overlay_config_update":
		w.handleOverlayConfigUpdate(msg)
	case "encryption_key":
		w.handleEncryptionKey(msg)
	case "config_update":
		w.handleConfigUpdate(msg)
	case "config_updated":
		w.handleConfigUpdated(msg)
	case "config_applied":
		w.handleConfigApplied(msg)
	case "get_active_firewall_rules":
		w.handleGetActiveFirewallRules(msg)
	case "remove_firewall_rule":
		w.handleRemoveFirewallRule(msg)
	case "crowdsec_service_control":
		w.handleCrowdSecServiceControl(msg)
	case "crowdsec_settings_update":
		w.handleCrowdSecSettingsUpdate(msg.Data)
	case "suricata_install":
		w.handleSuricataInstall(msg)
	case "suricata_start", "suricata_stop", "suricata_restart":
		w.handleSuricataServiceControl(msg)
	case "suricata_get_status":
		w.handleSuricataGetStatus(msg)
	case "suricata_get_alerts":
		w.handleSuricataGetAlerts(msg)
	case "suricata_reload_rules":
		w.handleSuricataReloadRules(msg)
	case "suricata_config_update":
		w.handleSuricataConfigUpdate(msg)
	case "dns_blocklist_config":
		w.handleDNSBlocklistConfig(msg)
	case "suricata_update_home_net":
		w.handleSuricataUpdateHomeNet(msg)
	case "routing_sync":
		w.handleRoutingSync(msg)
	case "ip_rules_sync":
		// v0.9.0.12: per-agent ip rule (Policy Routing) reconciliation
		w.handleIPRulesSync(msg)
	case "port_forward_sync":
		// Inbound port-forwarding / ingress: reconcile the relay-side (and,
		// when this agent is the target, target-side) iptables/ip-rule state.
		w.handlePortForwardSync(msg)
	case "log_config_update":
		w.handleLogConfigUpdate(msg)
	// DNS Configuration Management (CoreDNS)
	case "dns_config_sync":
		w.handleDNSConfigSyncMessage(msg)
	case "dns_test":
		w.handleDNSTest(msg)
	// Log Rotation Configuration Management (CrowdSec/Suricata)
	case "log_rotation_config_sync":
		w.handleLogRotationConfigSyncMessage(msg)
	// Suricata Tuning (auto-tune workers to LXC cpuset)
	case "suricata_tuning_config_sync":
		w.handleSuricataTuningConfigSyncMessage(msg)
	case "autostart_overlay_peers_response":
		w.handleAutostartOverlayPeersResponse(msg)
	// OpenVPN Interface Management Commands
	case "openvpn_create_interface":
		w.handleOpenvpnCreateInterface(msg)
	case "openvpn_update_interface":
		w.handleOpenvpnUpdateInterface(msg)
	case "openvpn_delete_interface":
		w.handleOpenvpnDeleteInterface(msg)
	case "openvpn_start":
		w.handleOpenvpnStart(msg)
	case "openvpn_stop":
		w.handleOpenvpnStop(msg)
	case "openvpn_restart":
		w.handleOpenvpnRestart(msg)
	case "openvpn_reload":
		w.handleOpenvpnReload(msg)
	case "openvpn_status":
		w.handleOpenvpnStatus(msg)
	case "openvpn_set_autostart":
		w.handleOpenvpnSetAutostart(msg)
	// OpenVPN Client Management Commands
	case "openvpn_create_client":
		w.handleOpenvpnClientCommand(msg, "openvpn_create_client")
	case "openvpn_delete_client":
		w.handleOpenvpnClientCommand(msg, "openvpn_delete_client")
	case "openvpn_disconnect_client":
		w.handleOpenvpnClientCommand(msg, "openvpn_disconnect_client")
	case "openvpn_revoke_cert", "openvpn_revoke_client":
		w.handleOpenvpnClientCommand(msg, "openvpn_revoke_client")
	case "openvpn_regenerate_cert":
		w.handleOpenvpnClientCommand(msg, "openvpn_regenerate_cert")
	case "openvpn_update_crl":
		w.handleOpenvpnClientCommand(msg, "openvpn_update_crl")
	// OpenVPN PKI Commands
	case "openvpn_create_ca":
		w.handleOpenvpnClientCommand(msg, "openvpn_create_ca")
	case "openvpn_generate_dh":
		w.handleOpenvpnClientCommand(msg, "openvpn_generate_dh")
	case "openvpn_generate_tls_auth":
		w.handleOpenvpnClientCommand(msg, "openvpn_generate_tls_auth")
	case "openvpn_generate_tls_crypt_v2_server":
		w.handleOpenvpnClientCommand(msg, "openvpn_generate_tls_crypt_v2_server")
	case "openvpn_generate_tls_crypt_v2_client":
		w.handleOpenvpnClientCommand(msg, "openvpn_generate_tls_crypt_v2_client")
	// IPSec/IKEv2 Interface Management Commands
	case "ipsec_create_interface":
		w.handleIPSecCommand(msg, "ipsec_create_interface")
	case "ipsec_update_interface":
		w.handleIPSecCommand(msg, "ipsec_update_interface")
	case "ipsec_delete_interface":
		w.handleIPSecCommand(msg, "ipsec_delete_interface")
	case "ipsec_start_interface", "ipsec_start":
		w.handleIPSecCommand(msg, "ipsec_start_interface")
	case "ipsec_stop_interface", "ipsec_stop":
		w.handleIPSecCommand(msg, "ipsec_stop_interface")
	case "ipsec_set_autostart":
		w.handleIPSecCommand(msg, "ipsec_set_autostart")
	case "ipsec_restart_interface", "ipsec_restart":
		w.handleIPSecCommand(msg, "ipsec_restart_interface")
	case "ipsec_get_status", "ipsec_status":
		w.handleIPSecCommand(msg, "ipsec_get_status")
	case "ipsec_get_stats", "ipsec_stats":
		w.handleIPSecCommand(msg, "ipsec_get_stats")
	case "ipsec_list_sas":
		w.handleIPSecCommand(msg, "ipsec_list_sas")
	case "ipsec_list_conns":
		w.handleIPSecCommand(msg, "ipsec_list_conns")
	// IPSec Certificate and Key Management Commands
	case "ipsec_load_cert":
		w.handleIPSecCommand(msg, "ipsec_load_cert")
	case "ipsec_remove_creds":
		w.handleIPSecCommand(msg, "ipsec_remove_creds")
	case "ipsec_load_crl":
		w.handleIPSecCommand(msg, "ipsec_load_crl")
	case "ipsec_load_key":
		w.handleIPSecCommand(msg, "ipsec_load_key")
	case "ipsec_load_shared":
		w.handleIPSecCommand(msg, "ipsec_load_shared")
	// IPSec Child SA Management Commands
	case "ipsec_add_connection":
		w.handleIPSecCommand(msg, "ipsec_add_connection")
	case "ipsec_remove_connection":
		w.handleIPSecCommand(msg, "ipsec_remove_connection")
	case "ipsec_initiate":
		w.handleIPSecCommand(msg, "ipsec_initiate")
	case "ipsec_terminate":
		w.handleIPSecCommand(msg, "ipsec_terminate")
	case "domain_routing_sync":
		w.handleDomainRoutingSync(msg)
	case "domain_routing_test":
		w.handleDomainRoutingTest(msg)
	case "network_access_sync":
		w.handleNetworkAccessSync(msg)
	// Service Discovery Messages (split-DNS and health checks)
	case "service_dns_sync":
		w.handleServiceDNSSync(msg)
	case "service_health_check":
		w.handleServiceHealthCheck(msg)
	case "killswitch.enable":
		w.handleKillSwitchEnable(msg.Data)
	case "killswitch.disable":
		w.handleKillSwitchDisable(msg.Data)
	case "killswitch.update":
		w.handleKillSwitchUpdate(msg.Data)
	// Agent Config Backup/Restore Commands
	case "agent_backup.create":
		go w.handleAgentBackupCreate(msg.Data)
	case "agent_backup.list":
		go w.handleAgentBackupList(msg.Data)
	case "agent_backup.download":
		go w.handleAgentBackupDownload(msg.Data)
	case "agent_backup.restore":
		go w.handleAgentBackupRestore(msg.Data)
	case "agent_backup.delete":
		go w.handleAgentBackupDelete(msg.Data)
	// Agent Binary Self-Update (gateway pushes new binary)
	case "agent_binary_update":
		go w.handleAgentBinaryUpdate(msg)
	// TCP Tunnel for NAT Traversal (WireGuard UDP-over-TCP)
	case "tcp_tunnel_config_sync":
		w.handleTCPTunnelConfigSync(msg)
	case "tcp_tunnels_sync":
		w.handleTCPTunnelsSync(msg)
	// Device Posture and Traffic Flow
	case "posture_sync":
		go w.handlePostureSync(msg)
	case "posture_config":
		go w.handlePostureConfig(msg)
	case "posture_enforcement":
		go w.handlePostureEnforcement(msg)
	case "traffic_flow_config":
		go w.handleTrafficFlowConfig(msg)
	case "mtu_discovery_start":
		go w.handleMTUDiscovery(msg.Data)
	default:
		logger.Debug("Unknown message type from gateway: %s", msg.Type)
	}
}

// inboundDispatchWorker drains the inbound queue and routes each message to
// its handler in its own goroutine. The fan-out is critical: dispatchInbound
// Message contains many synchronous handlers (system_config, routing_sync,
// overlay_config_update, etc.) that can run for seconds. A single sequential
// worker would block on the first slow handler — the second observation of
// that bug was the trigger for this fix: only 2 commands processed in 4+
// minutes because a sync handler hung up the dispatch queue.
//
// Per-message goroutine is acceptable here because (a) the handler dispatch
// rate is bounded by the WS read rate (gateway-throttled), (b) each handler
// already serialises its own state internally where ordering matters, and
// (c) Go's scheduler trivially handles thousands of short-lived goroutines.
func (w *WebSocketAgent) inboundDispatchWorker() {
	logger.Debug("inboundDispatchWorker started")
	for {
		select {
		case msg, ok := <-w.inboundQueue:
			if !ok {
				logger.Debug("inboundDispatchWorker exiting — queue closed")
				return
			}
			go w.dispatchInboundMessage(msg)
		case <-w.stopCh:
			logger.Debug("inboundDispatchWorker exiting — stop signal")
			return
		}
	}
}

// sendMessage sends a message to gateway
// sendMessage enqueues a message to the PRIORITY send channel (small, critical messages).
// JSON serialization happens here (in the caller's goroutine), not in the writer loop.
// This means the writer loop only does I/O, freeing CPU for collectors.
func (w *WebSocketAgent) sendMessage(msg GatewayMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to serialize message: %w", err)
	}
	select {
	case w.prioritySendCh <- data:
		return nil
	default:
		return fmt.Errorf("priority send channel full (type=%s)", msg.Type)
	}
}

// sendMessageBulk enqueues a GZIP-compressed message to the BULK send channel.
// Large payloads (VPN metrics with 100+ interfaces) are compressed before sending,
// reducing WebSocket I/O time and gateway JSON parse time by ~80%.
// Compressed messages are sent as BinaryMessage (gateway detects and decompresses).
func (w *WebSocketAgent) sendMessageBulk(msg GatewayMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to serialize bulk message: %w", err)
	}

	// Gzip compress for large payloads
	var buf bytes.Buffer
	gz, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed) // BestSpeed for minimal CPU overhead
	_, _ = gz.Write(data)
	_ = gz.Close()

	compressed := buf.Bytes()
	logger.Debug("sendMessageBulk: %d bytes -> %d bytes (%.0f%% reduction)",
		len(data), len(compressed), 100-float64(len(compressed))*100/float64(len(data)))

	select {
	case w.bulkSendCh <- compressed:
		return nil
	default:
		return fmt.Errorf("bulk send channel full (type=%s)", msg.Type)
	}
}

// writerLoop is the SINGLE goroutine that writes to the WebSocket connection.
// It always drains priority messages first, then processes bulk messages.
// No writeMutex needed -- only this goroutine writes to conn.
func (w *WebSocketAgent) writerLoop() {
	logger.Info("writerLoop STARTED - priority queue enabled")
	for {
		// Phase 1: Drain ALL priority messages first (non-blocking)
		drained := true
		for drained {
			select {
			case data := <-w.prioritySendCh:
				w.waitForLogin()
				w.writeRawToConn(data, websocket.TextMessage)
			default:
				drained = false
			}
		}

		// Phase 2: Wait for any message (blocking)
		select {
		case data := <-w.prioritySendCh:
			w.waitForLogin()
			w.writeRawToConn(data, websocket.TextMessage)
		case data := <-w.bulkSendCh:
			w.waitForLogin()
			w.writeRawToConn(data, websocket.BinaryMessage) // Gzip-compressed
		case <-w.stopCh:
			logger.Info("writerLoop STOPPED")
			return
		}
	}
}

// loginWait is how long a queued message waits for the login of a new
// connection.
const loginWait = 10 * time.Second

// waitForLogin holds a queued message back while the connection is open but not
// logged in yet: the gateway ignores everything before the login.
func (w *WebSocketAgent) waitForLogin() {
	for deadline := time.Now().Add(loginWait); time.Now().Before(deadline); {
		w.mutex.RLock()
		pending := w.conn != nil && !w.authenticated
		w.mutex.RUnlock()
		if !pending {
			return
		}
		select {
		case <-w.stopCh:
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// writeRawToConn writes pre-serialized bytes to the WebSocket connection.
// messageType: websocket.TextMessage for JSON, websocket.BinaryMessage for gzip-compressed.
func (w *WebSocketAgent) writeRawToConn(data []byte, messageType int) {
	w.mutex.RLock()
	conn := w.conn
	w.mutex.RUnlock()

	if conn == nil {
		return
	}

	w.writeMutex.Lock()
	err := conn.WriteMessage(websocket.TextMessage, data)
	w.writeMutex.Unlock()

	if err != nil {
		logger.Debug("writerLoop: write failed: %v", err)
		select {
		case w.reconnectCh <- true:
		default:
		}
	}
}

// sendMessageDirect writes a message directly using the writeMutex (bypasses queue).
// Only used during authentication before writerLoop is started.
func (w *WebSocketAgent) sendMessageDirect(msg GatewayMessage) error {
	w.mutex.RLock()
	conn := w.conn
	w.mutex.RUnlock()

	if conn == nil {
		return fmt.Errorf("no connection to gateway")
	}

	w.writeMutex.Lock()
	defer w.writeMutex.Unlock()

	return conn.WriteJSON(msg)
}

// dropReconnectSignal forgets a request to reconnect. It is called right before
// connecting: whatever is waiting then is about the connection that was just
// closed, whose messageHandler asks for a new one when it ends. Left in the
// channel, it closed the new connection, whose messageHandler asked again, and so
// on until the agent was restarted.
func (w *WebSocketAgent) dropReconnectSignal() {
	select {
	case <-w.reconnectCh:
	default:
	}
}

// reconnect closes the current connection and opens a new one after a pause. It
// returns false if the agent is stopping.
func (w *WebSocketAgent) reconnect(connect func() error) bool {
	// CRITICAL: Check if shutting down FIRST before attempting reconnect
	select {
	case <-w.stopCh:
		logger.Info("DEBUG: connectionManager - shutdown detected, aborting reconnect")
		return false
	default:
		// Not shutting down, proceed with reconnect
	}

	logger.Info("DEBUG: Connection lost, attempting to reconnect...")

	w.mutex.Lock()
	w.authenticated = false // CRITICAL: Stop other goroutines from trying to send
	if w.conn != nil {
		_ = w.conn.Close()
		w.conn = nil
	}
	w.mutex.Unlock()

	// Wait before reconnecting
	time.Sleep(w.config.ReconnectInterval)

	// Check again before connect() - shutdown might have started during sleep
	select {
	case <-w.stopCh:
		logger.Info("DEBUG: connectionManager - shutdown detected during reconnect sleep")
		return false
	default:
		// Not shutting down, proceed
	}

	// Attempt to reconnect
	w.dropReconnectSignal()
	if err := connect(); err != nil {
		logger.Debug("Reconnection failed: %v", err)
		// Don't send to channel - ticker will handle periodic retries
	} else {
		logger.Info("DEBUG: Reconnection successful!")
	}
	return true
}

// connectionManager handles reconnection logic
func (w *WebSocketAgent) connectionManager() {
	ticker := time.NewTicker(w.config.ReconnectInterval)
	defer ticker.Stop()

	logger.Info("DEBUG: connectionManager STARTED with interval: %v", w.config.ReconnectInterval)

	for {
		select {
		case <-w.reconnectCh:
			logger.Info("DEBUG: connectionManager - received reconnectCh signal")
			if !w.reconnect(w.connect) {
				return
			}

		case <-ticker.C:
			logger.Info("DEBUG: connectionManager - ticker fired")
			// CRITICAL: Check if shutting down FIRST before periodic check
			select {
			case <-w.stopCh:
				logger.Info("DEBUG: connectionManager - shutdown detected, aborting periodic check")
				return
			default:
				// Not shutting down, proceed
			}

			w.mutex.RLock()
			conn := w.conn
			w.mutex.RUnlock()

			if conn == nil {
				logger.Info("Connection check: no connection object, attempting to reconnect...")
				if err := w.connect(); err != nil {
					logger.Debug("Periodic reconnection failed: %v", err)
				} else {
					logger.Info("Periodic reconnection successful!")
				}
			} else {
				// Application-level liveness check: if no message received for the
				// configured threshold, the connection is likely dead (e.g. nginx
				// holding a stale proxy connection). Force-close and reconnect.
				//
				// Threshold history:
				//   v0.8.4.10 — bumped 45s → 180s after the WireGuard agent
				//   hairpinning back through nginx revealed that pong frames are
				//   silently dropped at some buffering layer (gateway WriteControl
				//   succeeds, agent PongHandler is never called). The underlying
				//   WS-level read deadline is auto-extended by gorilla on every
				//   pong-frame read, so the wire IS healthy — but this app-level
				//   counter (driven by JSON messages we explicitly log) was racing
				//   ahead. 180s is generous enough to absorb typical Gateway-idle
				//   periods while still detecting a truly dead peer in time for the
				//   next user action to find a live connection.
				w.lastMessageMutex.RLock()
				lastMsg := w.lastMessageAt
				w.lastMessageMutex.RUnlock()

				if !lastMsg.IsZero() && time.Since(lastMsg) > 180*time.Second {
					logger.Warning("No message received for %v - connection presumed dead, forcing reconnect",
						time.Since(lastMsg).Round(time.Second))
					w.mutex.Lock()
					w.authenticated = false
					if w.conn != nil {
						_ = w.conn.Close()
						w.conn = nil
					}
					w.mutex.Unlock()

					// Don't wait for messageHandler to exit — directly attempt reconnect
					time.Sleep(2 * time.Second) // Brief pause before reconnect
					w.dropReconnectSignal()
					if err := w.connect(); err != nil {
						logger.Debug("Liveness reconnection failed: %v", err)
					} else {
						logger.Info("Liveness reconnection successful!")
					}
				}
			}

		case <-w.stopCh:
			logger.Info("DEBUG: connectionManager - shutdown signal received, exiting")
			return
		}
	}
}

// pingSender sends WebSocket ping frames at regular intervals to detect dead connections.
// If the gateway is unreachable, the pong will not arrive, the read deadline expires,
// and messageHandler exits with a read error — triggering automatic reconnection.
// periodicVPNSubnetTable100Refresh keeps table 100 (the DNS-response policy table) stocked
// with a return route to every VPN/agent s2s transit subnet. ensureVPNSubnetRoutesInTable100()
// is otherwise only invoked on DNS/interface events, so a new agent's s2s link that comes up on
// the gateway host afterwards is never picked up -- which is exactly why "every new agent"
// cannot reach the gateway DNS IP until something else re-triggers the function. Running it once
// on (re)connect plus every 2 minutes closes that gap idempotently and survives restarts. Stops
// when the connection drops (a fresh worker starts on reconnect, mirroring pingSender) or on
// agent shutdown.
func (w *WebSocketAgent) periodicVPNSubnetTable100Refresh() {
	w.ensureVPNSubnetRoutesInTable100() // immediate on (re)connect
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-w.stopCh:
			return
		case <-ticker.C:
			w.mutex.RLock()
			conn := w.conn
			w.mutex.RUnlock()
			if conn == nil {
				return // connection gone; a new worker starts on reconnect
			}
			w.ensureVPNSubnetRoutesInTable100()
		}
	}
}

func (w *WebSocketAgent) pingSender(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.mutex.RLock()
			conn := w.conn
			w.mutex.RUnlock()

			if conn == nil {
				return
			}

			w.writeMutex.Lock()
			pingErr := conn.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(5*time.Second))
			w.writeMutex.Unlock()
			if pingErr == nil {
				logger.Info("[WS] Ping sent to gateway")
			}
			if pingErr != nil {
				logger.Warning("Ping write failed - forcing connection close for reconnect: %v", pingErr)
				// CRITICAL: Force-close the connection so messageHandler exits and triggers reconnect.
				// Without this, pingSender exits silently and the dead connection lingers.
				w.mutex.Lock()
				w.authenticated = false
				if w.conn != nil {
					_ = w.conn.Close()
					w.conn = nil
				}
				w.mutex.Unlock()
				return
			}
		case <-w.stopCh:
			return
		}
	}
}

// ============================================================================
// SURICATA MESSAGE HANDLERS
// ============================================================================

// handleSuricataInstall handles Suricata installation request from gateway
func (w *WebSocketAgent) handleSuricataInstall(msg GatewayMessage) {
	logger.Info("Received Suricata installation request from gateway")

	// Call the existing suricataInstall function with msg.Data
	result := w.suricataInstall(msg.Data)

	if !result.Success {
		logger.Error("Suricata installation failed: %s", result.Error)
	}
}

// handleSuricataServiceControl handles Suricata service control (start/stop/restart)
func (w *WebSocketAgent) handleSuricataServiceControl(msg GatewayMessage) {
	action := msg.Type // "suricata_start", "suricata_stop", "suricata_restart"
	logger.Info("Received Suricata service control request: %s", action)

	var result *CommandResult
	switch action {
	case "suricata_start":
		result = w.suricataStart(msg.Data)
	case "suricata_stop":
		result = w.suricataStop(msg.Data)
	case "suricata_restart":
		result = w.suricataRestart(msg.Data)
	}

	if result != nil && !result.Success {
		logger.Error("Suricata service control (%s) failed: %s", action, result.Error)
	}
}

// handleSuricataGetStatus handles Suricata status query
func (w *WebSocketAgent) handleSuricataGetStatus(msg GatewayMessage) {
	logger.Info("Received Suricata status query from gateway")

	result := w.suricataGetStatus(msg.Data)

	if !result.Success {
		logger.Error("Suricata status query failed: %s", result.Error)
	}
}

// handleSuricataGetAlerts handles Suricata alerts query
func (w *WebSocketAgent) handleSuricataGetAlerts(msg GatewayMessage) {
	logger.Info("Received Suricata alerts query from gateway")

	result := w.suricataGetAlerts(msg.Data)

	if !result.Success {
		logger.Error("Suricata alerts query failed: %s", result.Error)
	}
}

// handleSuricataReloadRules handles Suricata rules reload
func (w *WebSocketAgent) handleSuricataReloadRules(msg GatewayMessage) {
	logger.Info("Received Suricata reload rules request from gateway")

	result := w.suricataReloadRules(msg.Data)

	if !result.Success {
		logger.Error("Suricata reload rules failed: %s", result.Error)
	}
}

// handleSuricataConfigUpdate handles Suricata configuration update
func (w *WebSocketAgent) handleSuricataConfigUpdate(msg GatewayMessage) {
	logger.Info("Received Suricata config update from gateway")

	// Extract config map from message data
	configData, ok := msg.Data["config"].(map[string]interface{})
	if !ok || configData == nil {
		logger.Error("Missing or invalid config data in message")
		w.sendConfigUpdateResponse(msg.RequestID, false, "Missing or invalid config data")
		return
	}

	logger.Info("Updating Suricata configuration with %d settings", len(configData))

	// Auto-update is an agent-side timer, not engine YAML — apply it separately
	// so toggling it does not run through (and restart) the Suricata YAML updater.
	if enabled, frequency, hour, minute, present := extractSuricataAutoUpdate(configData); present {
		// The gateway also sends the stored schedule on every connect. An
		// unchanged schedule must not reconfigure: configure(..., runNow)
		// would run suricata-update on each reconnect.
		if suricataAutoUpdate.unchanged(enabled, frequency, hour, minute) {
			logger.Debug("Suricata auto-update schedule unchanged")
		} else {
			suricataAutoUpdate.configure(enabled, frequency, hour, minute, true)
		}
	}

	// Apply the YAML config only when engine-relevant fields are present, so an
	// auto-update-only change does not trigger a Suricata restart.
	if suricataConfigHasEngineFields(configData) {
		if err := updateSuricataConfig(configData); err != nil {
			logger.Error("Failed to update Suricata config: %v", err)
			w.sendConfigUpdateResponse(msg.RequestID, false, fmt.Sprintf("Failed to update config: %v", err))
			return
		}
	}

	logger.Info("Suricata configuration updated successfully")
	w.sendConfigUpdateResponse(msg.RequestID, true, "Suricata configuration updated and reloaded successfully")
}

// handleDNSBlocklistConfig handles the per-agent DNS blocklist configuration
// pushed by the gateway on the LEGACY msg.Type router. The blocklist is an
// agent-side timer (mirrors the Suricata auto-update dispatch) that downloads
// dnsmasq `local=/domain/` lists.
//
// The work itself now lives in dnsBlocklistConfigCommand, which the tracked path
// reaches through executeCommand. This wrapper is kept, and keeps discarding the
// result, so an OLDER gateway that still pushes the bare msg.Type frame behaves
// exactly as it did before.
func (w *WebSocketAgent) handleDNSBlocklistConfig(msg GatewayMessage) {
	_ = w.dnsBlocklistConfigCommand(msg.Data)
}

// sendConfigUpdateResponse sends the config update result back to gateway
func (w *WebSocketAgent) sendConfigUpdateResponse(requestID string, success bool, message string) {
	response := GatewayMessage{
		Type:      "suricata_config_update_result",
		RequestID: requestID,
		Data: map[string]interface{}{
			"success": success,
			"message": message,
		},
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send config update response to gateway: %v", err)
	} else {
		logger.Debug("Config update response sent to gateway: success=%v", success)
	}
}

// handleSuricataUpdateHomeNet handles HOME_NET configuration update
func (w *WebSocketAgent) handleSuricataUpdateHomeNet(msg GatewayMessage) {
	logger.Info("Received Suricata HOME_NET update request from gateway")

	// Extract home_net from message data
	homeNet, ok := msg.Data["home_net"].(string)
	if !ok || homeNet == "" {
		logger.Error("Missing or invalid home_net value in message")
		w.sendHomeNetUpdateResponse(msg.RequestID, false, "Missing or invalid home_net value")
		return
	}

	logger.Info("Updating HOME_NET to: %s", homeNet)

	// Call the updateSuricataHomeNet function from suricata_config_manager.go
	rememberSuricataHomeNet(homeNet)
	if err := updateSuricataHomeNet(homeNet); err != nil {
		logger.Error("Failed to update HOME_NET: %v", err)
		w.sendHomeNetUpdateResponse(msg.RequestID, false, fmt.Sprintf("Failed to update HOME_NET: %v", err))
		return
	}

	logger.Info("HOME_NET updated successfully")
	w.sendHomeNetUpdateResponse(msg.RequestID, true, "HOME_NET updated and Suricata reloaded successfully")
}

// sendHomeNetUpdateResponse sends the HOME_NET update result back to gateway
func (w *WebSocketAgent) sendHomeNetUpdateResponse(requestID string, success bool, message string) {
	response := GatewayMessage{
		Type:      "suricata_home_net_update_result",
		RequestID: requestID,
		Data: map[string]interface{}{
			"success": success,
			"message": message,
		},
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send HOME_NET update response to gateway: %v", err)
	} else {
		logger.Debug("HOME_NET update response sent to gateway: success=%v", success)
	}
}

// OpenVPN Interface Management Handlers
func (w *WebSocketAgent) handleOpenvpnCreateInterface(msg GatewayMessage) {
	logger.Info("Received OpenVPN create interface request from gateway")
	result := w.createOpenVPNInterfaceCommand(msg.Data)
	if !result.Success {
		logger.Error("OpenVPN create interface failed: %s", result.Error)
	} else {
		w.registerInterfaceFromArgs(msg.Data, "openvpn")
	}

	// Send response back to gateway
	response := GatewayMessage{
		Type:      "response",
		RequestID: msg.RequestID,
		Data: map[string]interface{}{
			"success": result.Success,
			"error":   result.Error,
			"result":  result.Result,
		},
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send openvpn_create_interface response to gateway: %v", err)
	} else {
		logger.Info("OpenVPN create interface response sent to gateway: success=%v", result.Success)
	}
}

func (w *WebSocketAgent) handleOpenvpnUpdateInterface(msg GatewayMessage) {
	logger.Info("Received OpenVPN update interface request from gateway")
	result := w.updateOpenVPNInterfaceCommand(msg.Data)
	if result.Success {
		w.registerInterfaceFromArgs(msg.Data, "openvpn")
	}
	w.sendOpenvpnResponse(msg.RequestID, "update_interface", result)
}

func (w *WebSocketAgent) handleOpenvpnDeleteInterface(msg GatewayMessage) {
	logger.Info("Received OpenVPN delete interface request from gateway")
	result := w.deleteOpenVPNInterfaceCommand(msg.Data)
	if result.Success {
		w.unregisterInterface(msg.Data)
	}
	w.sendOpenvpnResponse(msg.RequestID, "delete_interface", result)
}

func (w *WebSocketAgent) handleOpenvpnStart(msg GatewayMessage) {
	logger.Info("Received OpenVPN start request from gateway")
	result := w.startOpenVPNInterfaceCommand(msg.Data)
	w.sendOpenvpnResponse(msg.RequestID, "start", result)
}

func (w *WebSocketAgent) handleOpenvpnStop(msg GatewayMessage) {
	logger.Info("Received OpenVPN stop request from gateway")
	result := w.stopOpenVPNInterfaceCommand(msg.Data)
	w.sendOpenvpnResponse(msg.RequestID, "stop", result)
}

func (w *WebSocketAgent) handleOpenvpnRestart(msg GatewayMessage) {
	logger.Info("Received OpenVPN restart request from gateway")
	result := w.restartOpenVPNInterfaceCommand(msg.Data)
	w.sendOpenvpnResponse(msg.RequestID, "restart", result)
}

func (w *WebSocketAgent) handleOpenvpnReload(msg GatewayMessage) {
	logger.Info("Received OpenVPN reload request from gateway")
	result := w.reloadOpenVPNInterfaceCommand(msg.Data)
	w.sendOpenvpnResponse(msg.RequestID, "reload", result)
}

func (w *WebSocketAgent) handleOpenvpnStatus(msg GatewayMessage) {
	logger.Info("Received OpenVPN status request from gateway")
	result := w.getOpenVPNStatusCommand(msg.Data)
	w.sendOpenvpnResponse(msg.RequestID, "status", result)
}

// sendOpenvpnResponse sends a response back to the gateway for OpenVPN commands
func (w *WebSocketAgent) sendOpenvpnResponse(requestID, commandType string, result *CommandResult) {
	if !result.Success {
		logger.Error("OpenVPN %s failed: %s", commandType, result.Error)
	}

	response := GatewayMessage{
		Type:      "response",
		RequestID: requestID,
		Data: map[string]interface{}{
			"success": result.Success,
			"error":   result.Error,
			"result":  result.Result,
		},
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send openvpn_%s response to gateway: %v", commandType, err)
	} else {
		logger.Info("OpenVPN %s response sent to gateway: success=%v", commandType, result.Success)
	}
}

func (w *WebSocketAgent) handleOpenvpnSetAutostart(msg GatewayMessage) {
	logger.Info("Received OpenVPN set autostart request from gateway")

	// Extract request_id
	requestID, _ := msg.Data["request_id"].(string)

	// Execute the command
	result := w.setOpenVPNAutostartCommand(msg.Data)

	// Send response back to gateway
	response := GatewayMessage{
		Type:      "response",
		RequestID: requestID,
		Data: map[string]interface{}{
			"success": result.Success,
			"error":   result.Error,
			"result":  result.Result,
		},
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send autostart response to gateway: %v", err)
	} else {
		logger.Info("Autostart response sent to gateway: success=%v", result.Success)
	}
}

// handleOpenvpnClientCommand handles all OpenVPN client/PKI commands
func (w *WebSocketAgent) handleOpenvpnClientCommand(msg GatewayMessage, commandType string) {
	logger.Info("Received OpenVPN %s request from gateway", commandType)

	// Extract request_id
	requestID, _ := msg.Data["request_id"].(string)
	if requestID == "" {
		// Try the message-level RequestID
		requestID = msg.RequestID
	}

	// Execute the appropriate command via the command handler
	result := w.executeCommand(commandType, msg.Data)

	// Send response back to gateway
	response := GatewayMessage{
		Type:      "response",
		RequestID: requestID,
		Data: map[string]interface{}{
			"success": result.Success,
			"error":   result.Error,
			"result":  result.Result,
		},
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send %s response to gateway: %v", commandType, err)
	} else {
		logger.Info("OpenVPN %s response sent to gateway: success=%v", commandType, result.Success)
	}
}

// handleIPSecCommand handles IPSec/IKEv2 interface management commands from gateway
func (w *WebSocketAgent) handleIPSecCommand(msg GatewayMessage, commandType string) {
	logger.Info("Received IPSec %s request from gateway, msg.RequestID=%s", commandType, msg.RequestID)

	// Extract request_id from Data or use message-level RequestID
	requestID, _ := msg.Data["request_id"].(string)
	logger.Info("[DEBUG] IPSec %s: data[request_id]=%s, msg.RequestID=%s", commandType, requestID, msg.RequestID)
	if requestID == "" {
		// Try the message-level RequestID
		requestID = msg.RequestID
	}
	logger.Info("[DEBUG] IPSec %s: using final requestID=%s", commandType, requestID)

	// Execute the appropriate command via the command handler
	result := w.executeCommand(commandType, msg.Data)

	// Keep the interface registry in sync with IPSec interface lifecycle.
	if result.Success {
		switch commandType {
		case "ipsec_create_interface", "ipsec_update_interface":
			w.registerInterfaceFromArgs(msg.Data, "ipsec")
		case "ipsec_delete_interface":
			w.unregisterInterface(msg.Data)
		}
	}

	// Send response back to gateway
	response := GatewayMessage{
		Type:      "response",
		RequestID: requestID,
		Data: map[string]interface{}{
			"success": result.Success,
			"error":   result.Error,
			"result":  result.Result,
		},
	}

	logger.Info("[DEBUG] IPSec %s: Sending response Type=%s, RequestID=%s, success=%v", commandType, response.Type, response.RequestID, result.Success)
	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send IPSec %s response to gateway: %v", commandType, err)
	} else {
		logger.Info("IPSec %s response sent to gateway: success=%v, requestID=%s", commandType, result.Success, requestID)
	}
}
