package wireguard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// collectMetrics collects current WireGuard metrics
func (m *WireGuardMonitor) collectMetrics() error {
	logger.Debug("agent: collectMetrics() starting")
	// enumerateActiveInterfaces never aborts: it collects whatever it can and
	// reports a completeness flag. A partial enumeration must NEVER be used to
	// infer that an interface went down (guardrail against the v0.9.0.12 class
	// of false-negative down-flips), so the DOWN-edge detection below is gated
	// on `complete`.
	interfaces, complete := m.enumerateActiveInterfaces()
	logger.Debug("agent: Got %d active interfaces (complete=%v)", len(interfaces), complete)

	// Build current active interfaces set
	currentInterfaces := make(map[string]bool)
	for _, iface := range interfaces {
		currentInterfaces[iface] = true
	}

	// Detect interface state changes
	logger.Debug("agent: Acquiring lock for state detection")
	m.mu.Lock()
	logger.Debug("agent: Lock acquired")

	// Check for new interfaces (interface_up events). Safe to fire even from an
	// incomplete enumeration: an interface we can see is genuinely up.
	for iface := range currentInterfaces {
		if !m.lastSeenInterfaces[iface] {
			// Interface came up
			logger.Info("agent: Interface %s came UP - notifying gateway", iface)
			m.mu.Unlock() // Unlock before sending message
			logger.Debug("agent: Lock released before sending UP message")
			m.sendInterfaceStateChange(iface, "up")
			m.mu.Lock() // Re-lock
			logger.Debug("agent: Lock re-acquired after sending UP message")
		}
	}

	// Check for removed interfaces (interface_down events). ONLY when the
	// enumeration was complete — an absent entry in a FAILED/partial poll is
	// not evidence that the interface went down.
	if complete {
		for iface := range m.lastSeenInterfaces {
			if !currentInterfaces[iface] {
				// Interface went down
				logger.Info("agent: Interface %s went DOWN - notifying gateway", iface)
				m.mu.Unlock() // Unlock before sending message
				logger.Debug("agent: Lock released before sending DOWN message")
				m.sendInterfaceStateChange(iface, "down")
				m.mu.Lock() // Re-lock
				logger.Debug("agent: Lock re-acquired after sending DOWN message")
			}
		}
	}

	// Update last seen interfaces. On a complete poll replace outright; on an
	// incomplete poll only ADD newly-seen interfaces so we never "forget" an
	// interface that a partial enumeration happened to miss.
	if complete {
		m.lastSeenInterfaces = currentInterfaces
	} else {
		for iface := range currentInterfaces {
			m.lastSeenInterfaces[iface] = true
		}
	}
	m.mu.Unlock()
	logger.Debug("agent: collectMetrics() completed")

	// Emit the authoritative live-state snapshot for the gateway to reconcile
	// desired-vs-actual interface status + autostart. Sent every poll (and thus
	// shortly after any reconnect).
	m.sendInterfaceSnapshot(interfaces, complete, m.buildAutostartMap(interfaces))

	// Collect metrics for active interfaces
	for _, iface := range interfaces {
		// Get runtime stats from wg show
		stats, err := m.getInterfaceStats(iface)
		if err != nil {
			// logger.Error("getting stats for %s: %v", iface, err)
			continue
		}

		// Skip database peer metrics update in WebSocket-only mode
		// Metrics are sent via WebSocket to gateway instead

		// Detect peer connections for auto-routing trigger
		if err := m.detectPeerConnections(iface, stats); err != nil {
			logger.Warning("detecting peer connections for %s: %v", iface, err)
		}

		// Measure latency to connected peers
		_ = m.measurePeerLatency(iface)

		// Store time series metrics
		_ = m.storeMetrics(iface, stats)
	}

	return nil
}

// sendInterfaceStateChange sends interface up/down event to gateway
func (m *WireGuardMonitor) sendInterfaceStateChange(interfaceName, state string) {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		logger.Warning("agent: Cannot send interface state change - WebSocket agent not available")
		return
	}

	// Namespaced interfaces are NOT reported through this path.
	//
	// enumerateActiveInterfaces returns per-namespace entries as
	// "ns-<peer>:<iface>". This function used to strip the prefix and send the
	// bare name, which the gateway then looked up in wireguard_interfaces. Those
	// names are virtual overlay-provider exits, tracked as PEERS -- they have no
	// row in that table, so every event produced
	// "Failed to query interface status for <name>: sql: no rows in result set"
	// at Error level: 38 of the last 400 gateway error lines on 2026-09-20.
	//
	// The noise was the smaller half. A stripped name that happens to match a
	// real main-namespace interface would have flipped THAT interface's status
	// from an event about a different one in a namespace. sendInterfaceSnapshot
	// already excludes namespaced interfaces for precisely this reason ("so they
	// can never be accidentally flipped"); this path now agrees with it. Overlay
	// interfaces are reconciled through the overlay path, not this one.
	if strings.Contains(interfaceName, ":") {
		logger.Debug("agent: Not reporting state change for namespaced interface %s "+
			"(overlay provider interfaces are reconciled separately)", interfaceName)
		return
	}
	actualInterfaceName := interfaceName

	message := GatewayMessage{
		Type:      "interface_state_change",
		AgentID:   m.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"interface_name": actualInterfaceName,
			"state":          state, // "up" or "down"
			"timestamp":      time.Now().Unix(),
		},
	}

	if err := wsAgent.SendMessage(message); err != nil {
		logger.Error("agent: Failed to send interface state change for %s: %v", actualInterfaceName, err)
	} else {
		logger.Debug("agent: Sent interface %s state change: %s", actualInterfaceName, state)
	}
}

// getActiveInterfaces returns list of active WireGuard + AmneziaWG
// interfaces (main namespace + network namespaces). Kept as a thin,
// never-erroring wrapper over enumerateActiveInterfaces for the existing
// callers that only need the list.
func (m *WireGuardMonitor) getActiveInterfaces() ([]string, error) {
	ifaces, _ := m.enumerateActiveInterfaces()
	return ifaces, nil
}

// enumerateActiveInterfaces returns the union of currently-UP WireGuard and
// AmneziaWG interfaces (main namespace + network namespaces) together with a
// `complete` flag that is TRUE only if every enumeration step that can host a
// real host interface succeeded.
//
// It NEVER aborts: a failing enumeration step is recorded as partial and the
// remaining steps still run. `complete` is the gateway's licence to down-flip
// stale interfaces — if it is false the gateway must not infer any interface
// is down from its absence here.
//
// AWG lives in a separate netlink family, invisible to `wg show interfaces`,
// so both binaries are queried and unioned. When the amneziawg kernel module
// is NOT loaded, AWG interfaces cannot be up — that is an authoritative DOWN,
// not an enumeration gap, so it does not taint completeness. Namespace
// enumeration errors do NOT taint completeness either: per-peer namespaces
// only ever host virtual overlay-provider interfaces, which the gateway
// excludes from down-flipping.
func (m *WireGuardMonitor) enumerateActiveInterfaces() ([]string, bool) {
	var allInterfaces []string
	seen := make(map[string]bool)
	complete := true
	add := func(name string) {
		if !seen[name] {
			allInterfaces = append(allInterfaces, name)
			seen[name] = true
		}
	}

	awgModule := amneziaModuleLoaded()

	// 1. Main namespace — wg (required for a trustworthy up-set).
	wgOut, wgErr := privCommand("wg", "show", "interfaces").Output()
	if wgErr != nil {
		logger.Warning("agent: 'wg show interfaces' failed: %v (snapshot marked incomplete)", wgErr)
		complete = false
	} else {
		for _, iface := range strings.Fields(strings.TrimSpace(string(wgOut))) {
			add(iface)
		}
	}

	// 1b. Main namespace — awg. Only meaningful when AWG could actually be in
	// use here, which takes BOTH the module and the userspace tool.
	//
	// WHY THE TOOL IS CHECKED TOO, AND CHECKED FIRST: an AmneziaWG interface
	// cannot exist without `awg`, because that is what creates and configures it.
	// So "awg is not installed" is authoritatively "there are no AWG interfaces
	// here" -- the same conclusion as a missing module, and not an enumeration
	// failure.
	//
	// The module test alone is wrong on a container, and wrongly in the direction
	// that hurts: /proc/modules inside an LXC container lists the HOST's modules.
	// A Proxmox host with amneziawg loaded for one container makes EVERY container
	// on it report the module as present. On the site2site container -- no awg
	// installed, amneziawg visible from the host -- that produced
	// "'awg show interfaces' failed with module loaded" once a second, 86374 lines
	// in 24 hours, 22.8% of that agent's entire log volume.
	//
	// The log noise was the smaller half. Each of those failures set
	// complete = false, and the gateway acts on a snapshot's completeness: the
	// "interface is set to autostart and is not active" notification is skipped
	// for an incomplete snapshot, and reconcileSnapshotStatus never down-flips an
	// absent interface to inactive. So the alert added in v0.9.5.90 could never
	// fire on this host -- the one host that keeps failing to bring its tunnel up
	// at boot. Nobody was told about a nine-hour outage on 2026-09-16, nor about
	// wg0 being down for twelve minutes after the reboot that followed.
	//
	// An `awg` that EXISTS and fails is still a genuine enumeration failure and
	// still taints completeness.
	awgTool := awgToolInstalled()
	if awgModule && awgTool {
		awgOut, awgErr := privCommand("awg", "show", "interfaces").Output()
		if awgErr != nil {
			logger.Warning("agent: 'awg show interfaces' failed although awg is installed and the module is loaded: %v (snapshot marked incomplete)", awgErr)
			complete = false
		} else {
			for _, iface := range strings.Fields(strings.TrimSpace(string(awgOut))) {
				add(iface)
			}
		}
	}

	// 2. Network namespaces (overlay provider monitoring). Per-peer namespaces
	// stay vanilla-WG even when the host parent is AWG, so wg-only is correct
	// inside namespaces — but we still try awg as a fallback for customised
	// setups. Errors here do NOT taint completeness (see doc comment).
	if m.NamespaceInterfaces != nil {
		names, err := m.NamespaceInterfaces()
		if err == nil {
			for _, name := range names {
				add(name)
			}
			return allInterfaces, complete
		}
		logger.Warning("agent: Asking for the namespace interfaces with ip and wg instead: %v", err)
	}
	namespaces, nsErr := m.getNetworkNamespaces()
	if nsErr != nil {
		logger.Warning("Failed to list network namespaces: %v", nsErr)
		return allInterfaces, complete
	}

	for _, ns := range namespaces {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		nsWgOut, nsWgErr := privCommand("ip", "netns", "exec", ns, "wg", "show", "interfaces").Output()
		if nsWgErr == nil {
			for _, iface := range strings.Fields(strings.TrimSpace(string(nsWgOut))) {
				add(ns + ":" + iface)
			}
		}
		if awgModule {
			// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
			nsAwgOut, nsAwgErr := privCommand("ip", "netns", "exec", ns, "awg", "show", "interfaces").Output()
			if nsAwgErr == nil {
				for _, iface := range strings.Fields(strings.TrimSpace(string(nsAwgOut))) {
					add(ns + ":" + iface)
				}
			}
		}
	}

	return allInterfaces, complete
}

// amneziaModuleLoaded reports whether the amneziawg kernel module is loaded.
// Mirrors cmd/agent's isAmneziaWGModuleLoaded (which lives in a different
// package and cannot be imported from here). Reads /proc/modules and falls
// back to lsmod when /proc/modules is unreadable.
// awgToolInstalled reports whether the AmneziaWG userspace tool is available.
//
// This is the authoritative test for "can AWG be in use on this host", because an
// AWG interface cannot be created without it. It is deliberately independent of
// amneziaModuleLoaded, whose /proc/modules reading cannot distinguish this
// container's modules from its host's.
func awgToolInstalled() bool {
	_, err := exec.LookPath("awg")
	return err == nil
}

func amneziaModuleLoaded() bool {
	data, err := os.ReadFile("/proc/modules")
	if err != nil {
		out, lsmodErr := exec.Command("lsmod").Output()
		if lsmodErr != nil {
			return false
		}
		data = out
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == "amneziawg" {
			return true
		}
	}
	return false
}

// buildAutostartMap returns, per configured host interface, whether its
// wg-quick@ / awg-quick@ systemd unit is enabled (autostart at boot). The set
// of interfaces covered is the union of the configured .conf files in
// /etc/wireguard and any currently-up main-namespace interface (covers AWG,
// whose .conf lives under /etc/amnezia). Namespaced interfaces are skipped —
// they have no host systemd unit.
func (m *WireGuardMonitor) buildAutostartMap(upInterfaces []string) map[string]bool {
	names := make(map[string]bool)
	if files, err := m.listConfigFiles(); err == nil {
		for _, f := range files {
			names[strings.TrimSuffix(filepath.Base(f), ".conf")] = true
		}
	}
	for _, iface := range upInterfaces {
		if strings.Contains(iface, ":") {
			continue // namespaced/overlay — no host systemd unit
		}
		names[iface] = true
	}

	result := make(map[string]bool, len(names))
	for name := range names {
		result[name] = m.unitAutostartEnabled(name)
	}
	return result
}

// unitAutostartEnabled reports whether the interface's boot-autostart systemd
// unit is enabled. An interface is enabled if EITHER variant's unit is enabled;
// a "disabled" from the other variant is not evidence of anything.
//
// This deliberately does NOT stop at "the first variant whose unit exists":
// wg-quick@ and awg-quick@ are systemd TEMPLATE units, and a template instance
// always resolves as long as the template is installed. Since wireguard-tools
// (and therefore wg-quick@.service) is present on every host that runs
// AmneziaWG, `systemctl is-enabled wg-quick@awgShield1` answers "disabled" --
// not the empty output that would mean "no such unit". Treating that first
// answer as authoritative reported EVERY AmneziaWG interface as autostart=false
// while its awg-quick@ unit was in fact enabled, which the gateway then wrote
// into wireguard_interfaces.autostart. Mirrors IsSystemdEnabled in
// cmd/agent/websocket_agent_autostart.go.
func (m *WireGuardMonitor) unitAutostartEnabled(name string) bool {
	for _, unit := range []string{"wg-quick@" + name, "awg-quick@" + name} {
		out, _ := privCommand("systemctl", "is-enabled", unit).Output()
		switch strings.TrimSpace(string(out)) {
		case "enabled", "enabled-runtime", "alias":
			return true
		}
	}
	return false
}

// sendInterfaceSnapshot emits the authoritative live-state snapshot to the
// gateway. It reuses the "interface_state_change" message type (state
// "snapshot") so no new router wiring is required; the gateway dispatches on
// the presence of "up_interfaces". Only real main-namespace interfaces are
// reported in the up-set — namespaced/overlay interfaces are reconciled
// elsewhere and are excluded here so they can never be accidentally flipped.
func (m *WireGuardMonitor) sendInterfaceSnapshot(interfaces []string, complete bool, enabled map[string]bool) {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		logger.Warning("agent: Cannot send interface snapshot - WebSocket agent not available")
		return
	}
	if !m.canSend() {
		return // the next round sends the state as it is then
	}

	upNames := make([]string, 0, len(interfaces))
	seen := make(map[string]bool)
	for _, iface := range interfaces {
		if strings.Contains(iface, ":") {
			continue // namespaced/overlay — reconciled elsewhere
		}
		if !seen[iface] {
			upNames = append(upNames, iface)
			seen[iface] = true
		}
	}

	message := GatewayMessage{
		Type:      "interface_state_change",
		AgentID:   m.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"state":           "snapshot",
			"up_interfaces":   upNames,
			"complete":        complete,
			"systemd_enabled": enabled,
			"timestamp":       time.Now().Unix(),
		},
	}

	if err := wsAgent.SendMessage(message); err != nil {
		logger.Error("agent: Failed to send interface snapshot: %v", err)
	} else {
		logger.Debug("agent: Sent interface snapshot (up=%d, complete=%v)", len(upNames), complete)
	}
}

// getNetworkNamespaces returns list of network namespaces
func (m *WireGuardMonitor) getNetworkNamespaces() ([]string, error) {
	cmd := privCommand("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list namespaces: %w", err)
	}

	var namespaces []string
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		// Parse "ns-HK-PR-034 (id: 58)" -> "ns-HK-PR-034"
		fields := strings.Fields(line)
		if len(fields) > 0 {
			namespaces = append(namespaces, fields[0])
		}
	}

	return namespaces, nil
}

// getInterfaceStats gets runtime statistics for an interface. Tries wg
// first and falls back to awg when the interface is AmneziaWG (separate
// netlink family — wg show returns "Operation not supported"). Either
// binary's dump output is identical in shape, so the parser below works
// for both.
func (m *WireGuardMonitor) getInterfaceStats(interfaceName string) (*InterfaceStats, error) {
	var namespace, actualInterfaceName string
	isNamespaced := strings.Contains(interfaceName, ":")
	if isNamespaced {
		parts := strings.SplitN(interfaceName, ":", 2)
		namespace = parts[0]
		actualInterfaceName = parts[1]
	} else {
		actualInterfaceName = interfaceName
	}

	tryDump := func(bin string) ([]byte, error) {
		if isNamespaced {
			// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
			return privCommand("ip", "netns", "exec", namespace, bin, "show", actualInterfaceName, "dump").Output()
		}
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		return privCommand(bin, "show", actualInterfaceName, "dump").Output()
	}

	output, err := tryDump("wg")
	if err != nil {
		// "Operation not supported" — try awg.
		awgOut, awgErr := tryDump("awg")
		if awgErr != nil {
			return nil, fmt.Errorf("failed to get interface stats (wg: %v, awg: %v)", err, awgErr)
		}
		output = awgOut
	}

	stats := &InterfaceStats{
		Peers: make(map[string]*PeerStats),
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for i, line := range lines {
		fields := strings.Split(line, "\t")

		if i == 0 {
			// Interface line: private-key public-key listen-port fwmark
			if len(fields) >= 2 {
				stats.PublicKey = fields[1]
			}
		} else {
			// Peer line: public-key preshared-key endpoint allowed-ips latest-handshake rx tx keepalive
			if len(fields) >= 8 {
				peer := &PeerStats{
					Endpoint:    fields[2],
					ConnectedIP: m.extractIPFromEndpoint(fields[2]),
				}

				// Parse allowed IPs
				if fields[3] != "(none)" {
					peer.AllowedIPs = strings.Split(fields[3], ",")
				}

				// Parse handshake time
				if fields[4] != "0" {
					handshakeUnix, _ := strconv.ParseInt(fields[4], 10, 64)
					if handshakeUnix > 0 {
						hs := time.Unix(handshakeUnix, 0)
						peer.LastHandshake = &hs
					}
				}

				// Parse rx/tx bytes
				peer.RxBytes, _ = strconv.ParseInt(fields[5], 10, 64)
				peer.TxBytes, _ = strconv.ParseInt(fields[6], 10, 64)

				// Traffic parsing completed

				// Parse keepalive
				if fields[7] != "off" {
					if ka, err := strconv.Atoi(fields[7]); err == nil {
						peer.PersistentKeepalive = &ka
					}
				}

				stats.Peers[fields[0]] = peer
			}
		}
	}

	return stats, nil
}

// canSend reports whether the agent is logged in to the gateway at the moment. An
// implementation that does not tell counts as logged in.
func (m *WireGuardMonitor) canSend() bool {
	a, tells := m.getWebSocketAgent().(interface{ LoggedIn() bool })
	return !tells || a.LoggedIn()
}

// collectPeerTrafficMetrics collects individual peer traffic statistics
func (m *WireGuardMonitor) collectPeerTrafficMetrics() error {
	if !m.canSend() {
		return nil // every peer would fail and log it, in every round
	}
	// Get active interfaces first
	interfaces, err := m.getActiveInterfaces()
	if err != nil {
		return fmt.Errorf("failed to get active interfaces: %w", err)
	}

	// Collect traffic for each interface
	for _, interfaceName := range interfaces {
		stats, err := m.getInterfaceStats(interfaceName)
		if err != nil {
			logger.Error("getting interface stats for %s: %v", interfaceName, err)
			continue
		}

		// Strip namespace prefix for gateway communication (ns-XXX:interfaceName -> interfaceName)
		actualInterfaceName := interfaceName
		if strings.Contains(interfaceName, ":") {
			parts := strings.SplitN(interfaceName, ":", 2)
			actualInterfaceName = parts[1]
		}

		// Send peer traffic metrics to gateway for timestamp-based storage
		for peerPublicKey, peer := range stats.Peers {
			// Send all peers (including those with 0 traffic for status tracking)
			{
				// Calculate connection status based on last handshake
				isConnected := false
				if peer.LastHandshake != nil {
					// Consider connected if handshake was within last 3 minutes
					isConnected = time.Since(*peer.LastHandshake) < 3*time.Minute
				}

				// Create peer traffic message
				trafficMessage := GatewayMessage{
					Type:      "peer_traffic",
					AgentID:   m.agentID,
					Timestamp: time.Now(),
					Data: map[string]interface{}{
						"interface_name":  actualInterfaceName, // Use stripped interface name
						"peer_public_key": peerPublicKey,
						"rx_bytes":        peer.RxBytes,
						"tx_bytes":        peer.TxBytes,
						"last_handshake":  peer.LastHandshake,
						"connected_ip":    peer.ConnectedIP,
						"is_connected":    isConnected,
						"timestamp":       time.Now().Unix(),
					},
				}

				// Send to gateway via WebSocket
				if m.wsAgent != nil {
					if err := m.wsAgent.SendMessage(trafficMessage); err != nil {
						logger.Error("sending peer traffic metrics to gateway: %v", err)
					}
				}
			}
		}
	}

	return nil
}

// detectPeerConnections detects new peer connections and triggers auto-routing
func (m *WireGuardMonitor) detectPeerConnections(interfaceName string, stats *InterfaceStats) error {
	// Threshold: consider peer newly connected if handshake within last 3 minutes.
	const newConnectionThreshold = 3 * time.Minute
	// rxDisconnectGrace keeps a peer connected for this long after its last RX
	// growth even when the handshake is stale — bridges the gaps between
	// keepalives (~25s) so an active peer never flaps. Time-based, so independent
	// of the poll interval.
	const rxDisconnectGrace = 2 * time.Minute

	m.mu.Lock()
	defer m.mu.Unlock()

	// Initialize map if nil (defensive)
	if m.lastSeenPeers == nil {
		m.lastSeenPeers = make(map[string]*PeerConnectionState)
	}

	for peerPublicKey, peerStats := range stats.Peers {
		// Skip peers without recent handshake
		if peerStats.LastHandshake == nil {
			continue
		}

		// Create peer key for tracking
		peerKey := interfaceName + ":" + peerPublicKey

		// Get previous state
		prevState, existed := m.lastSeenPeers[peerKey]

		now := time.Now()
		handshakeFresh := time.Since(*peerStats.LastHandshake) < newConnectionThreshold
		rxGrew := existed && peerStats.RxBytes > prevState.LastRx

		// Carry the last-RX-growth timestamp forward; advance it on real growth.
		lastRxSignal := time.Time{}
		if existed {
			lastRxSignal = prevState.LastRxSignal
		}
		if rxGrew {
			lastRxSignal = now
		}

		// RX-counter-primary connection state with a time-based grace. A peer
		// whose cumulative RX grew has demonstrably sent traffic (data or a
		// keepalive) and is connected even with a stale handshake; the grace
		// bridges the ~25s gaps between keepalives so an active peer never flaps
		// when its handshake ages past the window. Pure handshake-age flapped.
		isConnected := handshakeFresh || rxGrew ||
			(!lastRxSignal.IsZero() && now.Sub(lastRxSignal) < rxDisconnectGrace)

		// Detect NEW connection (wasn't connected before, is connected now)
		switch {
		case isConnected && (!existed || !prevState.Connected):
			logger.Info("Detected new peer connection: interface=%s, endpoint=%s",
				interfaceName, peerStats.Endpoint)

			// Update state
			m.lastSeenPeers[peerKey] = &PeerConnectionState{
				PublicKey:     peerPublicKey,
				InterfaceName: interfaceName,
				Endpoint:      peerStats.Endpoint,
				EndpointIP:    peerStats.ConnectedIP,
				LastHandshake: *peerStats.LastHandshake,
				Connected:     true,
				FirstSeenAt:   now,
				LastRx:        peerStats.RxBytes,
				LastRxSignal:  lastRxSignal,
			}

			// Send peer_connected event to gateway (unlock before sending)
			m.mu.Unlock()
			m.sendPeerConnectedEvent(interfaceName, peerPublicKey, peerStats)
			m.mu.Lock()
		case !isConnected && existed && prevState.Connected:
			// Peer disconnected
			logger.Info("Peer disconnected: interface=%s, public_key=%s, last_endpoint=%s",
				interfaceName, peerPublicKey[:16], prevState.EndpointIP)

			// Update state to disconnected
			prevState.Connected = false
			prevState.LastRx = peerStats.RxBytes
			prevState.LastRxSignal = lastRxSignal

			// Send peer_disconnected event to gateway
			m.mu.Unlock()
			m.sendPeerDisconnectedEvent(interfaceName, peerPublicKey, prevState)
			m.mu.Lock()
		case isConnected && existed:
			// Check if endpoint IP changed. We deliberately ignore port changes:
			// mobile carrier NAT rotates source ports constantly (every few seconds
			// on some networks) without any change in routing-relevant state. The
			// auto-routing logic in the gateway keys off endpoint IP for geo-IP
			// selection; port doesn't matter. Treating port changes as "endpoint
			// change" caused a reroute storm (peer_connected fired every 30 s),
			// each reroute teardown+rebuilt the per-client routing table, and
			// active TCP sessions saw 2–10 s outages while the table was half-
			// built. Observed 2026-05-06: Android-Shielded peer flapped between
			// ports 22826/22827/22828 every 30–90 s, "kein Internet" symptom.
			endpointChanged := prevState.EndpointIP != peerStats.ConnectedIP

			if endpointChanged {
				logger.Info("Peer reconnected with new endpoint IP: interface=%s, old=%s, new=%s",
					interfaceName, prevState.EndpointIP, peerStats.ConnectedIP)

				// Endpoint IP changed → resend peer_connected event for auto-routing update
				m.mu.Unlock()
				m.sendPeerConnectedEvent(interfaceName, peerPublicKey, peerStats)
				m.mu.Lock()
			}

			if endpoints := m.checkEndpointConflict(peerKey, peerStats.Endpoint, now); endpoints != nil {
				m.mu.Unlock()
				m.sendEndpointConflictEvent(interfaceName, peerPublicKey, endpoints, endpointConflictReturns)
				m.mu.Lock()
			}

			// Update existing connected state
			prevState.LastHandshake = *peerStats.LastHandshake
			prevState.Endpoint = peerStats.Endpoint
			prevState.EndpointIP = peerStats.ConnectedIP
			prevState.LastRx = peerStats.RxBytes
			prevState.LastRxSignal = lastRxSignal
		}
	}

	return nil
}

// sendPeerConnectedEvent sends peer connection event to gateway for auto-routing
func (m *WireGuardMonitor) sendPeerConnectedEvent(interfaceName, peerPublicKey string, peerStats *PeerStats) {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		logger.Warning("Cannot send peer_connected event - WebSocket agent not available")
		return
	}

	// Strip namespace prefix if present (ns-XXX:interfaceName -> interfaceName)
	actualInterfaceName := interfaceName
	if strings.Contains(interfaceName, ":") {
		parts := strings.SplitN(interfaceName, ":", 2)
		actualInterfaceName = parts[1]
	}

	message := GatewayMessage{
		Type:      "peer_connected",
		AgentID:   m.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"interface_name":  actualInterfaceName,
			"peer_public_key": peerPublicKey,
			"endpoint":        peerStats.Endpoint,
			"endpoint_ip":     peerStats.ConnectedIP,
			"last_handshake":  peerStats.LastHandshake,
			"allowed_ips":     peerStats.AllowedIPs,
			"timestamp":       time.Now().Unix(),
		},
	}

	if err := wsAgent.SendMessage(message); err != nil {
		logger.Error("Failed to send peer_connected event: %v", err)
	} else {
		logger.Info("Sent peer_connected event for peer on %s (endpoint: %s)",
			actualInterfaceName, peerStats.ConnectedIP)
	}
}

// sendPeerDisconnectedEvent sends peer disconnection event to gateway
func (m *WireGuardMonitor) sendPeerDisconnectedEvent(interfaceName, peerPublicKey string, prevState *PeerConnectionState) {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		logger.Warning("Cannot send peer_disconnected event - WebSocket agent not available")
		return
	}

	// Strip namespace prefix if present (ns-XXX:interfaceName -> interfaceName)
	actualInterfaceName := interfaceName
	if strings.Contains(interfaceName, ":") {
		parts := strings.SplitN(interfaceName, ":", 2)
		actualInterfaceName = parts[1]
	}

	message := GatewayMessage{
		Type:      "peer_disconnected",
		AgentID:   m.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"interface_name":   actualInterfaceName,
			"peer_public_key":  peerPublicKey,
			"last_endpoint":    prevState.Endpoint,
			"last_endpoint_ip": prevState.EndpointIP,
			"last_handshake":   prevState.LastHandshake,
			"timestamp":        time.Now().Unix(),
		},
	}

	if err := wsAgent.SendMessage(message); err != nil {
		logger.Error("Failed to send peer_disconnected event: %v", err)
	} else {
		logger.Info("Sent peer_disconnected event for peer on %s (last_endpoint: %s)",
			actualInterfaceName, prevState.EndpointIP)
	}
}

// updatePeerMetrics updates peer metrics in the database
// updatePeerMetrics - REMOVED: Agent operates in WebSocket-only mode
// Peer metrics are sent to gateway via WebSocket (sendInterfaceToGateway)
func (m *WireGuardMonitor) updatePeerMetrics(interfaceName string, stats *InterfaceStats) error {
	// WebSocket-only mode: no database operations
	// Peer metrics are sent to gateway via sendInterfaceToGateway()
	return nil
}

// measurePeerLatency measures latency to connected peers
// measurePeerLatency - REMOVED: Agent operates in WebSocket-only mode
// Latency measurements are handled by gateway or sent via WebSocket
func (m *WireGuardMonitor) measurePeerLatency(interfaceName string) error {
	// WebSocket-only mode: no database operations
	// Latency measurements can be included in WebSocket metrics
	return nil
}

// pingHost pings a host and returns latency in milliseconds
func (m *WireGuardMonitor) pingHost(host string) float64 {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := privCommand("ping", "-c", "3", "-W", "1", host)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	// Parse average latency from ping output
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "min/avg/max") {
			// Extract avg value: rtt min/avg/max/mdev = 0.123/0.456/0.789/0.123 ms
			parts := strings.Split(line, "=")
			if len(parts) >= 2 {
				values := strings.TrimSpace(parts[1])
				values = strings.TrimSuffix(values, " ms")
				nums := strings.Split(values, "/")
				if len(nums) >= 2 {
					if avg, err := strconv.ParseFloat(nums[1], 64); err == nil {
						return avg
					}
				}
			}
		}
	}

	return 0
}

// storeMetrics - REMOVED: Agent operates in WebSocket-only mode
// Time series metrics are sent to gateway via WebSocket for centralized storage
func (m *WireGuardMonitor) storeMetrics(interfaceName string, stats *InterfaceStats) error {
	// WebSocket-only mode: no database operations
	// Metrics are sent to gateway via WebSocket for centralized time series storage
	return nil
}
