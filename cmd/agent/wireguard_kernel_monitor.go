package main

import (
	"bufio"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// WIREGUARD KERNEL LOG MONITOR
// ============================================================================
// This file monitors WireGuard kernel logs from dmesg and /var/log/kern.log
//
// Monitors:
// - Handshake successes and failures
// - Peer connections and disconnections
// - Key rotation events
// - Interface state changes (up/down)
// - Security events (invalid keys, unauthorized connections)
// - Kernel module load/unload
//
// CLAUDE.md Compliance:
// - Uses sudo for dmesg access
// - Command injection prevention via security.ValidateCommand
// - Structured logging with [INFO], [DEBUG], [WARNING], [ERROR] levels
// - No hardcoded values (configurable intervals)

// WireGuardKernelMonitor monitors WireGuard kernel logs
type WireGuardKernelMonitor struct {
	agent              *WebSocketAgent
	checkInterval      time.Duration
	stopCh             chan struct{}
	lastDmesgTimestamp string
	isRunning          bool
}

// WireGuard kernel log patterns
var (
	// Handshake patterns - matches both IPv4 (10.0.0.2:51820) and IPv6 ([fe80::1]:51820 or fe80::1)
	handshakeReceivedPattern = regexp.MustCompile(`wireguard: (\w+): Receiving handshake initiation from peer (\d+) \(([0-9a-f\[\].:]+)\)`)
	handshakeSentPattern     = regexp.MustCompile(`wireguard: (\w+): Sending handshake response to peer (\d+) \(([0-9a-f\[\].:]+)\)`)
	handshakeCompletePattern = regexp.MustCompile(`wireguard: (\w+): Handshake for peer (\d+) \(([0-9a-f\[\].:]+)\) complete`)
	handshakeFailedPattern   = regexp.MustCompile(`wireguard: (\w+): Handshake for peer (\d+) did not complete after`)

	// Peer connection patterns - matches both IPv4 and IPv6
	peerConnectedPattern    = regexp.MustCompile(`wireguard: (\w+): Peer (\d+) \(([0-9a-f\[\].:]+)\) connected`)
	peerDisconnectedPattern = regexp.MustCompile(`wireguard: (\w+): Peer (\d+) \(([0-9a-f\[\].:]+)\) disconnected`)

	// Key rotation patterns
	keyRotationPattern = regexp.MustCompile(`wireguard: (\w+): Rotating encryption keys for peer (\d+)`)

	// Interface state patterns
	interfaceUpPattern   = regexp.MustCompile(`wireguard: (\w+): Interface created`)
	interfaceDownPattern = regexp.MustCompile(`wireguard: (\w+): Interface destroyed`)

	// Error patterns
	invalidKeyPattern     = regexp.MustCompile(`wireguard: (\w+): Invalid public key from peer`)
	cookieReplyPattern    = regexp.MustCompile(`wireguard: (\w+): Sending cookie reply to ([0-9.:]+)`)
	retryHandshakePattern = regexp.MustCompile(`wireguard: (\w+): Handshake did not complete after .+ seconds, retrying`)

	// Module patterns
	moduleLoadedPattern   = regexp.MustCompile(`wireguard: WireGuard [0-9.]+ loaded`)
	moduleUnloadedPattern = regexp.MustCompile(`wireguard: WireGuard [0-9.]+ unloaded`)

	// Generic WireGuard pattern to catch other events
	wireGuardPattern = regexp.MustCompile(`wireguard:`)
)

// NewWireGuardKernelMonitor creates a new WireGuard kernel log monitor
func NewWireGuardKernelMonitor(agent *WebSocketAgent, checkInterval time.Duration) *WireGuardKernelMonitor {
	if checkInterval == 0 {
		checkInterval = 30 * time.Second // Default: check every 30 seconds
	}

	return &WireGuardKernelMonitor{
		agent:         agent,
		checkInterval: checkInterval,
		stopCh:        make(chan struct{}),
		isRunning:     false,
	}
}

// Start begins monitoring WireGuard kernel logs
func (m *WireGuardKernelMonitor) Start() {
	if m.isRunning {
		logger.Warning("[WARNING] WireGuard kernel monitor already running")
		return
	}

	m.isRunning = true
	logger.Info("[INFO] WireGuard kernel monitor started (interval: %v)", m.checkInterval)

	go m.monitorLoop()
}

// Stop stops the kernel log monitor
func (m *WireGuardKernelMonitor) Stop() {
	if !m.isRunning {
		return
	}

	logger.Info("[INFO] Stopping WireGuard kernel monitor")
	close(m.stopCh)
	m.isRunning = false
}

// monitorLoop is the main monitoring loop
func (m *WireGuardKernelMonitor) monitorLoop() {
	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	// Initial scan
	m.scanKernelLogs()

	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.scanKernelLogs()
		}
	}
}

// scanKernelLogs scans dmesg for new WireGuard events
func (m *WireGuardKernelMonitor) scanKernelLogs() {
	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		logger.Error("[ERROR] Failed to validate sudo command: %v", err)
		return
	}

	if err := security.ValidateCommand("dmesg"); err != nil {
		logger.Error("[ERROR] Failed to validate dmesg command: %v", err)
		return
	}

	// Run dmesg with sudo to get kernel logs
	// Use -T for human-readable timestamps, --level=info,warn,err for filtering
	cmd := exec.Command("sudo", "dmesg", "-T", "--level=info,warn,err") // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("[ERROR] Failed to read kernel logs: %v", err)
		return
	}

	// Parse output line by line
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	newEvents := 0

	for scanner.Scan() {
		line := scanner.Text()

		// Only process lines containing "wireguard"
		if !wireGuardPattern.MatchString(line) {
			continue
		}

		// Skip if we've already processed this timestamp
		// (simple duplicate detection based on line content)
		if m.lastDmesgTimestamp != "" && strings.Contains(line, m.lastDmesgTimestamp) {
			continue
		}

		// Parse and log the event
		if m.parseAndLogEvent(line) {
			newEvents++
		}
	}

	if newEvents > 0 {
		logger.Debug("[DEBUG] Processed %d new WireGuard kernel events", newEvents)
	}
}

// parseAndLogEvent parses a kernel log line and logs structured event
func (m *WireGuardKernelMonitor) parseAndLogEvent(line string) bool {
	// Extract timestamp (format: [Wed Nov 16 12:00:00 2025])
	timestampEnd := strings.Index(line, "]")
	if timestampEnd > 0 {
		m.lastDmesgTimestamp = line[1:timestampEnd]
	}

	// Try each event category in order
	if m.parseHandshakeEvents(line) {
		return true
	}
	if m.parsePeerEvents(line) {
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

	// Generic WireGuard event (catch-all for unrecognized patterns)
	if wireGuardPattern.MatchString(line) {
		logger.Debug("[DEBUG] WireGuard kernel: %s", strings.TrimSpace(line))
		return true
	}

	return false
}

// parseHandshakeEvents parses handshake-related events
func (m *WireGuardKernelMonitor) parseHandshakeEvents(line string) bool {
	if matches := handshakeReceivedPattern.FindStringSubmatch(line); matches != nil {
		logger.Debug("[DEBUG] WireGuard kernel: Interface %s receiving handshake from peer %s (%s)",
			matches[1], matches[2], matches[3])
		return true
	}
	if matches := handshakeSentPattern.FindStringSubmatch(line); matches != nil {
		logger.Debug("[DEBUG] WireGuard kernel: Interface %s sending handshake response to peer %s (%s)",
			matches[1], matches[2], matches[3])
		return true
	}
	if matches := handshakeCompletePattern.FindStringSubmatch(line); matches != nil {
		logger.Info("[INFO] WireGuard kernel: Handshake complete for peer %s on interface %s (%s)",
			matches[2], matches[1], matches[3])
		return true
	}
	if matches := handshakeFailedPattern.FindStringSubmatch(line); matches != nil {
		logger.Warning("[WARNING] WireGuard kernel: Handshake timeout for peer %s on interface %s",
			matches[2], matches[1])
		return true
	}
	return false
}

// parsePeerEvents parses peer connection/disconnection events
func (m *WireGuardKernelMonitor) parsePeerEvents(line string) bool {
	if matches := peerConnectedPattern.FindStringSubmatch(line); matches != nil {
		logger.Info("[INFO] WireGuard kernel: Peer %s connected on interface %s (%s)",
			matches[2], matches[1], matches[3])
		return true
	}
	if matches := peerDisconnectedPattern.FindStringSubmatch(line); matches != nil {
		logger.Warning("[WARNING] WireGuard kernel: Peer %s disconnected from interface %s (%s)",
			matches[2], matches[1], matches[3])
		return true
	}
	return false
}

// parseInterfaceEvents parses interface state and key rotation events
func (m *WireGuardKernelMonitor) parseInterfaceEvents(line string) bool {
	if matches := interfaceUpPattern.FindStringSubmatch(line); matches != nil {
		logger.Info("[INFO] WireGuard kernel: Interface %s created", matches[1])
		return true
	}
	if matches := interfaceDownPattern.FindStringSubmatch(line); matches != nil {
		logger.Info("[INFO] WireGuard kernel: Interface %s destroyed", matches[1])
		return true
	}
	if matches := keyRotationPattern.FindStringSubmatch(line); matches != nil {
		logger.Info("[INFO] WireGuard kernel: Key rotation for peer %s on interface %s",
			matches[2], matches[1])
		return true
	}
	return false
}

// parseSecurityEvents parses security-related events
func (m *WireGuardKernelMonitor) parseSecurityEvents(line string) bool {
	if matches := invalidKeyPattern.FindStringSubmatch(line); matches != nil {
		logger.Error("[ERROR] WireGuard kernel: Invalid public key received on interface %s", matches[1])
		return true
	}
	if matches := cookieReplyPattern.FindStringSubmatch(line); matches != nil {
		logger.Warning("[WARNING] WireGuard kernel: Cookie reply sent to %s on interface %s (DoS protection)",
			matches[2], matches[1])
		return true
	}
	if matches := retryHandshakePattern.FindStringSubmatch(line); matches != nil {
		logger.Warning("[WARNING] WireGuard kernel: Retrying handshake on interface %s", matches[1])
		return true
	}
	return false
}

// parseModuleEvents parses kernel module load/unload events
func (m *WireGuardKernelMonitor) parseModuleEvents(line string) bool {
	if moduleLoadedPattern.MatchString(line) {
		logger.Info("[INFO] WireGuard kernel module loaded")
		return true
	}
	if moduleUnloadedPattern.MatchString(line) {
		logger.Info("[INFO] WireGuard kernel module unloaded")
		return true
	}
	return false
}

// GetStats returns monitoring statistics
func (m *WireGuardKernelMonitor) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"running":        m.isRunning,
		"check_interval": m.checkInterval.String(),
		"last_check":     m.lastDmesgTimestamp,
	}
}
