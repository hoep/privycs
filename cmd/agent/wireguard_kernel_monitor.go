package main

import (
	"bufio"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// WIREGUARD KERNEL LOG MONITOR - ENHANCED FOR REAL-TIME CONNECTION DETECTION
// ============================================================================
// This file monitors WireGuard kernel logs from dmesg for real-time peer
// connection state detection. This is significantly more accurate than
// polling `wg show` because the kernel reports events as they happen.
//
// Key Events for Connection Detection:
// - "Keypair X created for peer Y" = PEER CONNECTED (definitive)
// - "Receiving handshake response from peer" = PEER CONNECTING
// - "Receiving keepalive packet from peer" = PEER STILL CONNECTED
// - "Handshake did not complete after 5 seconds, retrying (try N)" = PEER UNSTABLE
// - "giving up" after 20 attempts = PEER DISCONNECTED (definitive)
//
// Timing Improvements:
// - Old method: 180 second handshake timeout detection
// - New method: 5 seconds for first warning, ~100s for disconnect confirmation
//
// CLAUDE.md Compliance:
// - Uses sudo for dmesg access
// - Command injection prevention via security.ValidateCommand
// - Structured logging with appropriate levels
// - No hardcoded values (configurable intervals)

// KernelPeerState tracks peer connection state from kernel events
type KernelPeerState struct {
	InterfaceName    string
	PeerIndex        int
	Endpoint         string
	LastKeypair      time.Time // Last successful keypair creation
	LastKeepalive    time.Time // Last keepalive received
	LastHandshakeTry int       // Current retry count (0 = connected)
	IsConnected      bool      // Definitive connection state
	LastStateChange  time.Time // When state last changed
	GaveUp           bool      // True if kernel gave up on handshake
}

// WireGuardKernelMonitor monitors WireGuard kernel logs
type WireGuardKernelMonitor struct {
	agent              *WebSocketAgent
	checkInterval      time.Duration
	stopCh             chan struct{}
	lastKernelTime     float64 // Last processed kernel timestamp (monotonic)
	isRunning          bool
	runMu              sync.Mutex                  // guards isRunning (Start / Stop / IsRunning)
	peerStates         map[string]*KernelPeerState // key: "interface:peerIndex"
	peerStatesMutex    sync.RWMutex
	connectionCallback func(iface string, peerIdx int, endpoint string, connected bool)
}

// WireGuard / AmneziaWG kernel log patterns.
//
// Both kernel modules emit dmesg lines with a per-module prefix:
//
//	wireguard:  ([iface]: ...)        — vanilla WireGuard
//	amneziawg:  ([iface]: ...)        — AmneziaWG (DPI-bypass fork)
//
// Each pattern uses the non-capturing group `(?:wireguard|amneziawg):` so the
// kernel monitor catches handshake/keypair/keepalive/security/module events
// for both variants. Without this, AWG interfaces would silently bypass the
// connection-state tracking and metric emission paths.
var (
	// Kernel timestamp pattern: [177097.366456]
	kernelTimestampPattern = regexp.MustCompile(`^\[\s*(\d+\.\d+)\]`)

	// Handshake initiation patterns
	handshakeInitReceivedPattern = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Receiving handshake initiation from peer (\d+) \(([^)]+)\)`)
	handshakeInitSentPattern     = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Sending handshake initiation to peer (\d+) \(([^)]+)\)`)

	// Handshake response patterns - KEY CONNECTION INDICATOR
	handshakeResponseReceivedPattern = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Receiving handshake response from peer (\d+) \(([^)]+)\)`)
	handshakeResponseSentPattern     = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Sending handshake response to peer (\d+) \(([^)]+)\)`)

	// Keypair patterns - DEFINITIVE CONNECTION INDICATOR
	keypairCreatedPattern   = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Keypair (\d+) created for peer (\d+)`)
	keypairDestroyedPattern = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Keypair (\d+) destroyed for peer (\d+)`)

	// Keepalive pattern - ONGOING CONNECTION INDICATOR
	keepaliveReceivedPattern = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Receiving keepalive packet from peer (\d+) \(([^)]+)\)`)

	// Handshake failure patterns - DISCONNECTION INDICATORS
	// Format: "Handshake for peer X (endpoint) did not complete after 5 seconds, retrying (try N)"
	handshakeRetryPattern = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Handshake for peer (\d+) \(([^)]+)\) did not complete after (\d+) seconds, retrying \(try (\d+)\)`)
	// Format: "Handshake for peer X (endpoint) did not complete after 20 attempts, giving up"
	handshakeGaveUpPattern = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Handshake for peer (\d+) \([^)]+\) did not complete after (\d+) attempts, giving up`)

	// Interface state patterns
	interfaceCreatedPattern   = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Interface created`)
	interfaceDestroyedPattern = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Interface destroyed`)

	// Security patterns
	invalidKeyPattern  = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Invalid (public key|handshake|MAC)`)
	cookieReplyPattern = regexp.MustCompile(`(?:wireguard|amneziawg): ([\w-]+): Sending cookie reply to ([^)]+)`)

	// Module patterns
	moduleLoadedPattern   = regexp.MustCompile(`(?:wireguard: WireGuard|amneziawg: AmneziaWG) [0-9.]+ loaded`)
	moduleUnloadedPattern = regexp.MustCompile(`(?:wireguard: WireGuard|amneziawg: AmneziaWG) [0-9.]+ unloaded`)

	// Generic prefix pattern to catch other events of either variant.
	wireGuardPattern = regexp.MustCompile(`(?:wireguard|amneziawg):`)
)

// NewWireGuardKernelMonitor creates a new WireGuard kernel log monitor
func NewWireGuardKernelMonitor(agent *WebSocketAgent, checkInterval time.Duration) *WireGuardKernelMonitor {
	if checkInterval == 0 {
		checkInterval = 5 * time.Second // Default: check every 5 seconds for real-time detection
	}

	return &WireGuardKernelMonitor{
		agent:         agent,
		checkInterval: checkInterval,
		stopCh:        make(chan struct{}),
		isRunning:     false,
		peerStates:    make(map[string]*KernelPeerState),
	}
}

// SetConnectionCallback sets a callback for connection state changes
func (m *WireGuardKernelMonitor) SetConnectionCallback(cb func(iface string, peerIdx int, endpoint string, connected bool)) {
	m.connectionCallback = cb
}

// Start begins monitoring WireGuard kernel logs
func (m *WireGuardKernelMonitor) Start() {
	m.runMu.Lock()
	if m.isRunning {
		m.runMu.Unlock()
		logger.Warning("WireGuard kernel monitor already running")
		return
	}
	m.isRunning = true
	m.runMu.Unlock()

	logger.Info("WireGuard kernel monitor started (interval: %v) - real-time connection detection enabled", m.checkInterval)

	go m.monitorLoop()
}

// Stop stops the kernel log monitor
func (m *WireGuardKernelMonitor) Stop() {
	m.runMu.Lock()
	defer m.runMu.Unlock()
	if !m.isRunning {
		return
	}

	logger.Info("Stopping WireGuard kernel monitor")
	close(m.stopCh)
	m.isRunning = false
}

// IsRunning reports whether the monitor is currently running (thread-safe).
func (m *WireGuardKernelMonitor) IsRunning() bool {
	m.runMu.Lock()
	defer m.runMu.Unlock()
	return m.isRunning
}

// monitorLoop is the main monitoring loop
func (m *WireGuardKernelMonitor) monitorLoop() {
	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	// Initial scan - don't process old events, just establish baseline
	m.initializeKernelTime()

	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.scanKernelLogs()
		}
	}
}

// initializeKernelTime sets the initial kernel timestamp to skip old events
func (m *WireGuardKernelMonitor) initializeKernelTime() {
	if err := security.ValidateCommand("sudo"); err != nil {
		logger.Warning("Cannot validate sudo for kernel monitor: %v", err)
		return
	}
	if err := security.ValidateCommand("dmesg"); err != nil {
		logger.Warning("Cannot validate dmesg for kernel monitor: %v", err)
		return
	}

	// Get dmesg with monotonic timestamps - include debug level for WireGuard events
	cmd := execCommand("dmesg") // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Warning("Failed to read dmesg for kernel time init: %v", err)
		return
	}

	// Find the last WG/AWG line to get current timestamp. wireGuardPattern
	// matches both `wireguard:` and `amneziawg:` so AWG interfaces also
	// anchor the monitor's initial timestamp.
	lines := strings.Split(string(output), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := lines[i]
		if wireGuardPattern.MatchString(line) {
			if matches := kernelTimestampPattern.FindStringSubmatch(line); matches != nil {
				m.lastKernelTime, _ = strconv.ParseFloat(matches[1], 64)
				logger.Info("Kernel monitor initialized at timestamp: %.2f (skipping old events)", m.lastKernelTime)
				return
			}
		}
	}

	// No WG/AWG events found - start from 0 to catch all future events
	logger.Info("No previous WireGuard/AmneziaWG events in dmesg - kernel monitor will catch all new events")
}

// getPeerStateKey generates a unique key for peer state map
func getPeerStateKey(iface string, peerIdx int) string {
	return iface + ":" + strconv.Itoa(peerIdx)
}

// scanKernelLogs scans dmesg for new WireGuard events
func (m *WireGuardKernelMonitor) scanKernelLogs() {
	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		logger.Error("Failed to validate sudo command: %v", err)
		return
	}

	if err := security.ValidateCommand("dmesg"); err != nil {
		logger.Error("Failed to validate dmesg command: %v", err)
		return
	}

	// Run dmesg with sudo - no level filter because WireGuard events are at debug level
	cmd := execCommand("dmesg") // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("Failed to read kernel logs: %v", err)
		return
	}

	// Parse output line by line
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	newEvents := 0
	connectionChanges := 0

	for scanner.Scan() {
		line := scanner.Text()

		// Only process lines from the wireguard or amneziawg kernel module.
		if !wireGuardPattern.MatchString(line) {
			continue
		}

		// Extract kernel timestamp and skip if already processed
		kernelTime := m.extractKernelTime(line)
		if kernelTime <= m.lastKernelTime {
			continue
		}

		// Parse and handle the event
		if m.parseAndHandleEvent(line, kernelTime) {
			newEvents++
		}

		// Update last processed timestamp
		m.lastKernelTime = kernelTime
	}

	if newEvents > 0 {
		logger.Debug("Processed %d new WireGuard kernel events (%d connection changes)", newEvents, connectionChanges)
	}
}

// extractKernelTime extracts the monotonic timestamp from a dmesg line
func (m *WireGuardKernelMonitor) extractKernelTime(line string) float64 {
	if matches := kernelTimestampPattern.FindStringSubmatch(line); matches != nil {
		if ts, err := strconv.ParseFloat(matches[1], 64); err == nil {
			return ts
		}
	}
	return 0
}

// parseAndHandleEvent parses a kernel log line and updates peer state
func (m *WireGuardKernelMonitor) parseAndHandleEvent(line string, kernelTime float64) bool {
	// Try connection-related events first (most important for detection)
	if m.parseKeypairEvents(line) {
		return true
	}
	if m.parseKeepaliveEvents(line) {
		return true
	}
	if m.parseHandshakeFailureEvents(line) {
		return true
	}
	if m.parseHandshakeSuccessEvents(line) {
		return true
	}
	if m.parseInterfaceEvents(line) {
		return true
	}
	if m.parseSecurityEvents(line) {
		return true
	}
	if m.parseModuleEvents(line) {
		return true
	}

	return false
}

// parseKeypairEvents parses keypair created/destroyed events - DEFINITIVE connection indicator
func (m *WireGuardKernelMonitor) parseKeypairEvents(line string) bool {
	// Keypair created = PEER CONNECTED (definitive)
	if matches := keypairCreatedPattern.FindStringSubmatch(line); matches != nil {
		iface := matches[1]
		peerIdx, _ := strconv.Atoi(matches[3])
		keypairID := matches[2]

		m.updatePeerConnected(iface, peerIdx, "", keypairID)
		return true
	}

	// Keypair destroyed is normal during rekey, don't treat as disconnect
	if matches := keypairDestroyedPattern.FindStringSubmatch(line); matches != nil {
		iface := matches[1]
		keypairID := matches[2]
		peerIdx, _ := strconv.Atoi(matches[3])
		logger.Debug("WireGuard kernel: Keypair %s destroyed for peer %d on %s (normal rekey)", keypairID, peerIdx, iface)
		return true
	}

	return false
}

// parseKeepaliveEvents parses keepalive packet reception - ongoing connection indicator
func (m *WireGuardKernelMonitor) parseKeepaliveEvents(line string) bool {
	if matches := keepaliveReceivedPattern.FindStringSubmatch(line); matches != nil {
		iface := matches[1]
		peerIdx, _ := strconv.Atoi(matches[2])
		endpoint := matches[3]

		m.updatePeerKeepalive(iface, peerIdx, endpoint)
		return true
	}
	return false
}

// parseHandshakeFailureEvents parses handshake retry/failure events - disconnection indicators
func (m *WireGuardKernelMonitor) parseHandshakeFailureEvents(line string) bool {
	// Handshake retry - peer becoming unstable
	if matches := handshakeRetryPattern.FindStringSubmatch(line); matches != nil {
		iface := matches[1]
		peerIdx, _ := strconv.Atoi(matches[2])
		endpoint := matches[3]
		retryCount, _ := strconv.Atoi(matches[5])

		m.updatePeerRetrying(iface, peerIdx, endpoint, retryCount)
		return true
	}

	// Gave up after 20 attempts - PEER DISCONNECTED (definitive)
	if matches := handshakeGaveUpPattern.FindStringSubmatch(line); matches != nil {
		iface := matches[1]
		peerIdx, _ := strconv.Atoi(matches[2])

		m.updatePeerDisconnected(iface, peerIdx, "gave up after max retries")
		return true
	}

	return false
}

// parseHandshakeSuccessEvents parses successful handshake events
func (m *WireGuardKernelMonitor) parseHandshakeSuccessEvents(line string) bool {
	// Receiving handshake response = peer is responding
	if matches := handshakeResponseReceivedPattern.FindStringSubmatch(line); matches != nil {
		iface := matches[1]
		peerIdx, _ := strconv.Atoi(matches[2])
		endpoint := matches[3]

		logger.Debug("WireGuard kernel: Handshake response from peer %d on %s (%s)", peerIdx, iface, endpoint)
		// Note: Keypair created event will follow and mark as connected
		return true
	}

	// Sending handshake response = we're responding to peer
	if matches := handshakeResponseSentPattern.FindStringSubmatch(line); matches != nil {
		iface := matches[1]
		peerIdx, _ := strconv.Atoi(matches[2])
		endpoint := matches[3]

		logger.Debug("WireGuard kernel: Sending handshake response to peer %d on %s (%s)", peerIdx, iface, endpoint)
		return true
	}

	// Receiving handshake initiation = peer is trying to connect
	if matches := handshakeInitReceivedPattern.FindStringSubmatch(line); matches != nil {
		iface := matches[1]
		peerIdx, _ := strconv.Atoi(matches[2])
		endpoint := matches[3]

		logger.Debug("WireGuard kernel: Handshake init from peer %d on %s (%s)", peerIdx, iface, endpoint)
		return true
	}

	return false
}

// parseInterfaceEvents parses interface state events
func (m *WireGuardKernelMonitor) parseInterfaceEvents(line string) bool {
	if matches := interfaceCreatedPattern.FindStringSubmatch(line); matches != nil {
		logger.Info("WireGuard kernel: Interface %s created", matches[1])
		return true
	}
	if matches := interfaceDestroyedPattern.FindStringSubmatch(line); matches != nil {
		logger.Info("WireGuard kernel: Interface %s destroyed", matches[1])
		return true
	}
	return false
}

// parseSecurityEvents parses security-related events
func (m *WireGuardKernelMonitor) parseSecurityEvents(line string) bool {
	if matches := invalidKeyPattern.FindStringSubmatch(line); matches != nil {
		logger.Warning("WireGuard kernel: Invalid %s on interface %s", matches[2], matches[1])
		return true
	}
	if matches := cookieReplyPattern.FindStringSubmatch(line); matches != nil {
		logger.Debug("WireGuard kernel: Cookie reply to %s on %s (DoS protection)", matches[2], matches[1])
		return true
	}
	return false
}

// parseModuleEvents parses kernel module load/unload events
func (m *WireGuardKernelMonitor) parseModuleEvents(line string) bool {
	if moduleLoadedPattern.MatchString(line) {
		logger.Info("WireGuard kernel module loaded")
		return true
	}
	if moduleUnloadedPattern.MatchString(line) {
		logger.Info("WireGuard kernel module unloaded")
		return true
	}
	return false
}

// ============================================================================
// PEER STATE MANAGEMENT
// ============================================================================

// updatePeerConnected marks a peer as connected
func (m *WireGuardKernelMonitor) updatePeerConnected(iface string, peerIdx int, endpoint, keypairID string) {
	key := getPeerStateKey(iface, peerIdx)

	m.peerStatesMutex.Lock()
	state, exists := m.peerStates[key]
	wasConnected := exists && state.IsConnected

	if !exists {
		state = &KernelPeerState{
			InterfaceName: iface,
			PeerIndex:     peerIdx,
		}
		m.peerStates[key] = state
	}

	state.Endpoint = endpoint
	state.LastKeypair = time.Now()
	state.LastHandshakeTry = 0
	state.IsConnected = true
	state.GaveUp = false

	if !wasConnected {
		state.LastStateChange = time.Now()
		logger.Info("WireGuard kernel: PEER CONNECTED - peer %d on %s (keypair %s)", peerIdx, iface, keypairID)
	}
	m.peerStatesMutex.Unlock()

	// Fire callback if state changed
	if !wasConnected && m.connectionCallback != nil {
		m.connectionCallback(iface, peerIdx, endpoint, true)
	}
}

// updatePeerKeepalive updates peer's last keepalive time
func (m *WireGuardKernelMonitor) updatePeerKeepalive(iface string, peerIdx int, endpoint string) {
	key := getPeerStateKey(iface, peerIdx)

	m.peerStatesMutex.Lock()
	state, exists := m.peerStates[key]
	if !exists {
		state = &KernelPeerState{
			InterfaceName: iface,
			PeerIndex:     peerIdx,
			IsConnected:   true, // Receiving keepalive = definitely connected
		}
		m.peerStates[key] = state
	}

	state.Endpoint = endpoint
	state.LastKeepalive = time.Now()
	state.LastHandshakeTry = 0 // Reset retry count on keepalive
	state.GaveUp = false
	m.peerStatesMutex.Unlock()
}

// updatePeerRetrying marks a peer as retrying handshake
func (m *WireGuardKernelMonitor) updatePeerRetrying(iface string, peerIdx int, endpoint string, retryCount int) {
	key := getPeerStateKey(iface, peerIdx)

	m.peerStatesMutex.Lock()
	state, exists := m.peerStates[key]
	if !exists {
		state = &KernelPeerState{
			InterfaceName: iface,
			PeerIndex:     peerIdx,
			IsConnected:   false,
		}
		m.peerStates[key] = state
	}

	state.Endpoint = endpoint
	state.LastHandshakeTry = retryCount
	m.peerStatesMutex.Unlock()

	// Log warnings at certain thresholds
	switch retryCount {
	case 3:
		logger.Warning("WireGuard kernel: Peer %d on %s unstable (3 retries, endpoint: %s)", peerIdx, iface, endpoint)
	case 10:
		logger.Warning("WireGuard kernel: Peer %d on %s likely disconnected (10 retries)", peerIdx, iface)
	case 15:
		logger.Warning("WireGuard kernel: Peer %d on %s almost giving up (15 retries)", peerIdx, iface)
	}
}

// updatePeerDisconnected marks a peer as disconnected
func (m *WireGuardKernelMonitor) updatePeerDisconnected(iface string, peerIdx int, reason string) {
	key := getPeerStateKey(iface, peerIdx)

	m.peerStatesMutex.Lock()
	state, exists := m.peerStates[key]
	wasConnected := exists && state.IsConnected

	if !exists {
		state = &KernelPeerState{
			InterfaceName: iface,
			PeerIndex:     peerIdx,
		}
		m.peerStates[key] = state
	}

	state.IsConnected = false
	state.GaveUp = true
	state.LastStateChange = time.Now()
	endpoint := state.Endpoint
	m.peerStatesMutex.Unlock()

	logger.Warning("WireGuard kernel: PEER DISCONNECTED - peer %d on %s (%s)", peerIdx, iface, reason)

	// Fire callback if state changed
	if wasConnected && m.connectionCallback != nil {
		m.connectionCallback(iface, peerIdx, endpoint, false)
	}
}

// GetPeerState returns the current state of a peer
func (m *WireGuardKernelMonitor) GetPeerState(iface string, peerIdx int) *KernelPeerState {
	key := getPeerStateKey(iface, peerIdx)

	m.peerStatesMutex.RLock()
	defer m.peerStatesMutex.RUnlock()

	if state, exists := m.peerStates[key]; exists {
		// Return a copy to avoid race conditions
		stateCopy := *state
		return &stateCopy
	}
	return nil
}

// GetAllPeerStates returns all tracked peer states
func (m *WireGuardKernelMonitor) GetAllPeerStates() map[string]*KernelPeerState {
	m.peerStatesMutex.RLock()
	defer m.peerStatesMutex.RUnlock()

	result := make(map[string]*KernelPeerState, len(m.peerStates))
	for k, v := range m.peerStates {
		stateCopy := *v
		result[k] = &stateCopy
	}
	return result
}

// GetStats returns monitoring statistics
func (m *WireGuardKernelMonitor) GetStats() map[string]interface{} {
	m.peerStatesMutex.RLock()
	connectedCount := 0
	disconnectedCount := 0
	unstableCount := 0
	for _, state := range m.peerStates {
		if state.IsConnected {
			connectedCount++
		} else if state.GaveUp {
			disconnectedCount++
		} else if state.LastHandshakeTry > 0 {
			unstableCount++
		}
	}
	m.peerStatesMutex.RUnlock()

	return map[string]interface{}{
		"running":            m.IsRunning(),
		"check_interval":     m.checkInterval.String(),
		"last_kernel_time":   m.lastKernelTime,
		"tracked_peers":      len(m.peerStates),
		"connected_peers":    connectedCount,
		"disconnected_peers": disconnectedCount,
		"unstable_peers":     unstableCount,
	}
}
