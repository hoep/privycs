package main

import (
	"bufio"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OPENVPN LOG MONITOR - PHASE 4.7
// ============================================================================
//
// This file implements real-time OpenVPN log monitoring.
// Detects client connect/disconnect events, auth failures, and errors.
// Sends events to Gateway via WebSocket.
//
// Architecture Compliance:
// - Monitors log files or journalctl
// - Parses events and sends to Gateway
// - NO direct database access
// - WebSocket-only communication

// OpenVPNLogMonitor monitors OpenVPN logs for events
type OpenVPNLogMonitor struct {
	agent       *WebSocketAgent
	logFile     string
	tailCmd     *exec.Cmd
	stopCh      chan struct{}
	useJournal  bool
}

// ============================================================================
// TODO-4.7.1: Implement OpenVPNLogMonitor struct
// ============================================================================

// NewOpenVPNLogMonitor creates a new log monitor
func NewOpenVPNLogMonitor(agent *WebSocketAgent, logFile string) *OpenVPNLogMonitor {
	// Check if we should use journalctl instead of log file
	useJournal := false
	if logFile == "" || !fileExists(logFile) {
		useJournal = true
		logFile = "" // Will use journalctl
	}

	return &OpenVPNLogMonitor{
		agent:      agent,
		logFile:    logFile,
		stopCh:     make(chan struct{}),
		useJournal: useJournal,
	}
}

// ============================================================================
// TODO-4.7.2: Implement Start()
// ============================================================================

// Start begins log monitoring
func (m *OpenVPNLogMonitor) Start() {
	if m.useJournal {
		logger.Info("Starting OpenVPN log monitor (source: journalctl)")
		go m.monitorJournal()
	} else {
		logger.Info("Starting OpenVPN log monitor (source: %s)", m.logFile)
		go m.monitorLogFile()
	}
}

// ============================================================================
// TODO-4.7.3: Implement Stop()
// ============================================================================

// Stop stops log monitoring
func (m *OpenVPNLogMonitor) Stop() {
	logger.Info("Stopping OpenVPN log monitor")
	close(m.stopCh)

	if m.tailCmd != nil && m.tailCmd.Process != nil {
		m.tailCmd.Process.Kill()
	}
}

// monitorLogFile monitors log file using tail -f
func (m *OpenVPNLogMonitor) monitorLogFile() {
	// Use tail -f to follow log file
	m.tailCmd = exec.Command("sudo", "tail", "-f", "-n", "0", m.logFile)

	stdout, err := m.tailCmd.StdoutPipe()
	if err != nil {
		logger.Error("Failed to create stdout pipe for log monitor: %v", err)
		return
	}

	if err := m.tailCmd.Start(); err != nil {
		logger.Error("Failed to start tail command: %v", err)
		return
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		select {
		case <-m.stopCh:
			return
		default:
			line := scanner.Text()
			m.parseLine(line)
		}
	}

	if err := scanner.Err(); err != nil {
		logger.Debug("Log scanner error: %v", err)
	}
}

// monitorJournal monitors OpenVPN logs via journalctl
func (m *OpenVPNLogMonitor) monitorJournal() {
	// Use journalctl -f to follow OpenVPN logs
	m.tailCmd = exec.Command("sudo", "journalctl", "-u", "openvpn-server@*", "-f", "-n", "0", "--no-pager")

	stdout, err := m.tailCmd.StdoutPipe()
	if err != nil {
		logger.Error("Failed to create stdout pipe for journalctl: %v", err)
		return
	}

	if err := m.tailCmd.Start(); err != nil {
		logger.Error("Failed to start journalctl command: %v", err)
		return
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		select {
		case <-m.stopCh:
			return
		default:
			line := scanner.Text()
			m.parseLine(line)
		}
	}

	if err := scanner.Err(); err != nil {
		logger.Debug("Journal scanner error: %v", err)
	}
}

// ============================================================================
// TODO-4.7.4: Implement parseLine()
// ============================================================================

// parseLine parses a log line and sends events
func (m *OpenVPNLogMonitor) parseLine(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}

	// Detect client connection
	if m.detectClientConnect(line) {
		return
	}

	// Detect client disconnection
	if m.detectClientDisconnect(line) {
		return
	}

	// Detect auth failure
	if m.detectAuthFailure(line) {
		return
	}

	// Detect TLS/certificate errors
	if m.detectTLSError(line) {
		return
	}
}

// ============================================================================
// TODO-4.7.5: Define log patterns
// ============================================================================

var (
	// Pattern: "peer_id=1, real_address=192.168.1.100:12345, common_name=client1"
	connectPattern = regexp.MustCompile(`peer_id=(\d+).*real_address=([\d\.:]+).*common_name=(\S+)`)

	// Pattern: "SIGTERM[soft,remote-exit] received, client-instance exiting"
	disconnectPattern = regexp.MustCompile(`SIGTERM\[soft,.*\].*client-instance exiting`)

	// Pattern: "TLS: Initial packet from [AF_INET]192.168.1.100:12345"
	tlsInitPattern = regexp.MustCompile(`TLS: Initial packet from.*\[([\d\.:]+)\]`)

	// Pattern: "AUTH-FAILURE" or "VERIFY ERROR"
	authFailurePattern = regexp.MustCompile(`(AUTH-FAILURE|VERIFY ERROR)`)

	// Pattern: "TLS Error" or "Certificate verification failed"
	tlsErrorPattern = regexp.MustCompile(`(TLS Error|Certificate verification failed)`)
)

// detectClientConnect detects client connection events
func (m *OpenVPNLogMonitor) detectClientConnect(line string) bool {
	matches := connectPattern.FindStringSubmatch(line)
	if len(matches) >= 4 {
		peerID := matches[1]
		realAddress := matches[2]
		commonName := matches[3]

		logger.Info("OpenVPN client connected: %s from %s (peer_id: %s)", commonName, realAddress, peerID)

		// Extract interface name from line context (if available)
		interfaceName := m.extractInterfaceName(line)

		// Send event to Gateway
		m.agent.SendMessage(GatewayMessage{
			Type: "openvpn_client_connect",
			Data: map[string]interface{}{
				"interface_name": interfaceName,
				"common_name":    commonName,
				"real_address":   realAddress,
				"peer_id":        peerID,
				"timestamp":      time.Now().Unix(),
			},
		})

		return true
	}

	return false
}

// detectClientDisconnect detects client disconnection events
func (m *OpenVPNLogMonitor) detectClientDisconnect(line string) bool {
	if disconnectPattern.MatchString(line) {
		logger.Debug("OpenVPN client disconnected (detected from log)")

		// Extract more details if available (CN, stats)
		commonName := m.extractCommonName(line)
		interfaceName := m.extractInterfaceName(line)

		// Send event to Gateway
		m.agent.SendMessage(GatewayMessage{
			Type: "openvpn_client_disconnect",
			Data: map[string]interface{}{
				"interface_name": interfaceName,
				"common_name":    commonName,
				"timestamp":      time.Now().Unix(),
			},
		})

		return true
	}

	return false
}

// detectAuthFailure detects authentication failures
func (m *OpenVPNLogMonitor) detectAuthFailure(line string) bool {
	if authFailurePattern.MatchString(line) {
		logger.Warning("OpenVPN authentication failure detected: %s", line)

		interfaceName := m.extractInterfaceName(line)
		realAddress := m.extractRealAddress(line)

		// Send event to Gateway
		m.agent.SendMessage(GatewayMessage{
			Type: "openvpn_error",
			Data: map[string]interface{}{
				"interface_name": interfaceName,
				"error_type":     "auth_failure",
				"real_address":   realAddress,
				"message":        line,
				"timestamp":      time.Now().Unix(),
			},
		})

		return true
	}

	return false
}

// detectTLSError detects TLS/certificate errors
func (m *OpenVPNLogMonitor) detectTLSError(line string) bool {
	if tlsErrorPattern.MatchString(line) {
		logger.Warning("OpenVPN TLS error detected: %s", line)

		interfaceName := m.extractInterfaceName(line)
		realAddress := m.extractRealAddress(line)

		// Send event to Gateway
		m.agent.SendMessage(GatewayMessage{
			Type: "openvpn_error",
			Data: map[string]interface{}{
				"interface_name": interfaceName,
				"error_type":     "tls_error",
				"real_address":   realAddress,
				"message":        line,
				"timestamp":      time.Now().Unix(),
			},
		})

		return true
	}

	return false
}

// Helper functions to extract data from log lines

func (m *OpenVPNLogMonitor) extractInterfaceName(line string) string {
	// Try to extract from journalctl format: "openvpn-server@interface_name"
	if strings.Contains(line, "openvpn-server@") {
		start := strings.Index(line, "openvpn-server@") + len("openvpn-server@")
		rest := line[start:]
		end := strings.IndexAny(rest, "[] \t")
		if end > 0 {
			return rest[:end]
		}
	}
	return "unknown"
}

func (m *OpenVPNLogMonitor) extractCommonName(line string) string {
	if strings.Contains(line, "common_name=") {
		start := strings.Index(line, "common_name=") + len("common_name=")
		rest := line[start:]
		end := strings.IndexAny(rest, " ,\t")
		if end > 0 {
			return rest[:end]
		}
		return rest
	}
	return ""
}

func (m *OpenVPNLogMonitor) extractRealAddress(line string) string {
	// Try to extract IP:port from various formats
	matches := tlsInitPattern.FindStringSubmatch(line)
	if len(matches) >= 2 {
		return matches[1]
	}

	if strings.Contains(line, "real_address=") {
		start := strings.Index(line, "real_address=") + len("real_address=")
		rest := line[start:]
		end := strings.IndexAny(rest, " ,\t")
		if end > 0 {
			return rest[:end]
		}
	}

	return ""
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
