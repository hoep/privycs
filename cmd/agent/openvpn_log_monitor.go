package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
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
	agent      *WebSocketAgent
	logFile    string
	tailCmd    *exec.Cmd
	stopCh     chan struct{}
	useJournal bool

	// Debounce mechanism for disconnect events to prevent flapping
	// Mobile clients often briefly disconnect during network switches
	pendingDisconnects     map[string]time.Time
	pendingDisconnectMutex sync.Mutex

	// Track known clients for detecting new connections in periodic sync
	// Key: common_name, Value: client details
	knownClients      map[string]OpenVPNClientInfo
	knownClientsMutex sync.RWMutex
}

// ============================================================================
// TODO-4.7.1: Implement OpenVPNLogMonitor struct
// ============================================================================

// NewOpenVPNLogMonitor creates a new log monitor
func NewOpenVPNLogMonitor(agent *WebSocketAgent, logFile string) *OpenVPNLogMonitor {
	// Check common log file locations
	logFiles := []string{
		logFile,
		"/var/log/openvpn/openvpn.log",
		"/var/log/openvpn.log",
		"/var/log/openvpn/server.log",
	}

	// Find first existing log file
	useJournal := true
	actualLogFile := ""
	for _, lf := range logFiles {
		if lf != "" && fileExists(lf) {
			actualLogFile = lf
			useJournal = false
			break
		}
	}

	return &OpenVPNLogMonitor{
		agent:              agent,
		logFile:            actualLogFile,
		stopCh:             make(chan struct{}),
		useJournal:         useJournal,
		pendingDisconnects: make(map[string]time.Time),
		knownClients:       make(map[string]OpenVPNClientInfo),
	}
}

// ============================================================================
// TODO-4.7.2: Implement Start()
// ============================================================================

// Start begins log monitoring
func (m *OpenVPNLogMonitor) Start() {
	// First, sync existing connections from status files
	// This ensures connected clients are marked as connected in the database
	go m.syncExistingConnections()

	// Start periodic status sync to catch missed disconnects
	go m.periodicStatusSync()

	if m.useJournal {
		logger.Info("Starting OpenVPN log monitor (source: journalctl)")
		go m.monitorJournal()
	} else {
		logger.Info("Starting OpenVPN log monitor (source: %s)", m.logFile)
		go m.monitorLogFile()
	}
}

// periodicStatusSync periodically reads OpenVPN status files and sends a full
// status update to the gateway. This catches any missed connect/disconnect events.
func (m *OpenVPNLogMonitor) periodicStatusSync() {
	// Wait for initial sync to complete
	time.Sleep(15 * time.Second)

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.sendFullStatusUpdate()
		}
	}
}

// sendFullStatusUpdate reads all status files and sends current connected clients to gateway
// Also detects new connections and disconnections by comparing with previous state
func (m *OpenVPNLogMonitor) sendFullStatusUpdate() {
	statusFiles := []string{
		"/var/log/openvpn/status.log",
		"/var/log/openvpn/openvpn-status.log",
		"/run/openvpn/status.log",
	}

	// Check for interface-specific status files (e.g., status-ovnShield1.log)
	interfaceStatusGlob := "/var/log/openvpn/status-*.log"
	if matches, err := glob(interfaceStatusGlob); err == nil {
		statusFiles = append(statusFiles, matches...)
	}

	// Also check for status files in interface subdirectories
	subDirStatusGlob := "/var/log/openvpn/*/status.log"
	if matches, err := glob(subDirStatusGlob); err == nil {
		statusFiles = append(statusFiles, matches...)
	}

	// Check systemd runtime status files (used by openvpn-server@.service)
	systemdStatusGlob := "/run/openvpn-server/status-*.log"
	if matches, err := glob(systemdStatusGlob); err == nil {
		statusFiles = append(statusFiles, matches...)
	}

	// Collect all currently connected clients with details
	// Use map to deduplicate by common name
	clientsMap := make(map[string]OpenVPNClientInfo)
	for _, statusFile := range statusFiles {
		exists := fileExists(statusFile)
		if exists {
			clients := m.getConnectedClientsWithDetailsFromStatus(statusFile)
			log.Printf("[DEBUG] agent: OpenVPN status sync - file %s: found %d clients", statusFile, len(clients))
			for _, client := range clients {
				client.InterfaceName = m.extractInterfaceFromPath(statusFile)
				clientsMap[client.CommonName] = client
			}
		}
	}

	// Detect new connections and disconnections by comparing with known clients
	m.detectClientChanges(clientsMap)

	// Build lists for the message
	clientList := make([]string, 0, len(clientsMap))
	clientDetails := make([]OpenVPNClientInfo, 0, len(clientsMap))
	for _, client := range clientsMap {
		clientList = append(clientList, client.CommonName)
		clientDetails = append(clientDetails, client)
	}

	log.Printf("[INFO] agent: OpenVPN periodic sync: sending %d clients to gateway: %v", len(clientList), clientList)

	// Also report the agent's view of each interface's server_network /
	// server_network_ipv6 so the gateway can backfill DB rows whose
	// network columns were never populated by older create flows.
	interfaceNetworks := collectOpenVPNInterfaceNetworkInfos()

	err := m.agent.SendMessage(GatewayMessage{
		Type: "openvpn_status_sync",
		Data: map[string]interface{}{
			"connected_clients":  clientList,
			"client_details":     clientDetails,
			"interface_networks": interfaceNetworks,
			"timestamp":          time.Now().Unix(),
		},
	})
	if err != nil {
		logNotSent(logger.Error, "Failed to send openvpn_status_sync: %v", err)
	}
}

// detectClientChanges compares current clients with known clients and sends
// openvpn_client_connect events for new clients and openvpn_client_disconnect
// events for clients that have disconnected. This ensures routing is applied
// even if real-time log detection missed the connection event.
func (m *OpenVPNLogMonitor) detectClientChanges(currentClients map[string]OpenVPNClientInfo) {
	m.knownClientsMutex.Lock()
	defer m.knownClientsMutex.Unlock()

	// Detect NEW clients (in current but not in known)
	for cn, client := range currentClients {
		if _, existed := m.knownClients[cn]; !existed {
			log.Printf("[INFO] agent: OpenVPN periodic sync detected new client: %s (VirtAddr: %s)", cn, client.VirtualAddress)

			// Send openvpn_client_connect event
			err := m.agent.SendMessage(GatewayMessage{
				Type: "openvpn_client_connect",
				Data: map[string]interface{}{
					"interface_name":  client.InterfaceName,
					"client_name":     cn,
					"common_name":     cn,
					"real_address":    client.RealAddress,
					"virtual_address": client.VirtualAddress,
					"timestamp":       time.Now().Unix(),
					"source":          "periodic_sync", // Distinguish from real-time detection
				},
			})
			if err != nil {
				log.Printf("[ERROR] agent: Failed to send openvpn_client_connect for %s: %v", cn, err)
			} else {
				log.Printf("[INFO] agent: Sent openvpn_client_connect event for client %s (from periodic sync)", cn)
			}
		}
	}

	// Detect DISCONNECTED clients (in known but not in current)
	for cn, client := range m.knownClients {
		if _, exists := currentClients[cn]; !exists {
			log.Printf("[INFO] agent: OpenVPN periodic sync detected disconnected client: %s", cn)

			// Send openvpn_client_disconnect event
			err := m.agent.SendMessage(GatewayMessage{
				Type: "openvpn_client_disconnect",
				Data: map[string]interface{}{
					"interface_name":  client.InterfaceName,
					"client_name":     cn,
					"common_name":     cn,
					"real_address":    client.RealAddress,
					"virtual_address": client.VirtualAddress,
					"timestamp":       time.Now().Unix(),
					"source":          "periodic_sync",
				},
			})
			if err != nil {
				log.Printf("[ERROR] agent: Failed to send openvpn_client_disconnect for %s: %v", cn, err)
			} else {
				log.Printf("[INFO] agent: Sent openvpn_client_disconnect event for client %s (from periodic sync)", cn)
			}
		}
	}

	// Update known clients to current state
	m.knownClients = make(map[string]OpenVPNClientInfo)
	for cn, client := range currentClients {
		m.knownClients[cn] = client
	}
}

// OpenVPNClientInfo contains detailed client information from status file
type OpenVPNClientInfo struct {
	CommonName         string `json:"common_name"`
	RealAddress        string `json:"real_address"`
	VirtualAddress     string `json:"virtual_address"`
	VirtualAddressIPv6 string `json:"virtual_address_ipv6,omitempty"` // OpenVPN 2.5+ status-file column
	BytesReceived      string `json:"bytes_received"`
	BytesSent          string `json:"bytes_sent"`
	ConnectedSince     string `json:"connected_since"`
	InterfaceName      string `json:"interface_name,omitempty"` // "unknown" when the status file does not tell
}

// getConnectedClientsFromStatus reads a status file and returns list of connected client names
// This is a backwards-compatible wrapper that returns only client names
func (m *OpenVPNLogMonitor) getConnectedClientsFromStatus(statusFile string) []string {
	clients := m.getConnectedClientsWithDetailsFromStatus(statusFile)
	names := make([]string, 0, len(clients))
	for _, c := range clients {
		names = append(names, c.CommonName)
	}
	return names
}

// getConnectedClientsWithDetailsFromStatus reads a status file and returns detailed client info
func (m *OpenVPNLogMonitor) getConnectedClientsWithDetailsFromStatus(statusFile string) []OpenVPNClientInfo {
	// execCommand already prepends sudo
	cmd := execCommand("cat", statusFile)
	output, err := cmd.Output()
	if err != nil {
		log.Printf("[ERROR] agent: Failed to read status file %s: %v", statusFile, err)
		return nil
	}

	log.Printf("[DEBUG] agent: Status file %s output length: %d bytes", statusFile, len(output))

	var clients []OpenVPNClientInfo
	lines := strings.Split(string(output), "\n")
	inClientList := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "HEADER,CLIENT_LIST") {
			inClientList = true
			continue
		}

		if strings.HasPrefix(line, "HEADER,") && !strings.HasPrefix(line, "HEADER,CLIENT_LIST") {
			inClientList = false
			continue
		}

		// CLIENT_LIST format: Common Name,Real Address,Virtual Address,Virtual IPv6 Address,Bytes Received,Bytes Sent,Connected Since,...
		if inClientList && strings.HasPrefix(line, "CLIENT_LIST,") {
			fields := strings.Split(line, ",")
			if len(fields) >= 8 {
				commonName := fields[1]
				log.Printf("[DEBUG] agent: Found CLIENT_LIST entry, commonName: %s, realAddr: %s, virtAddr: %s, virtV6: %s",
					commonName, fields[2], fields[3], fields[4])
				if commonName != "" && commonName != "UNDEF" {
					clients = append(clients, OpenVPNClientInfo{
						CommonName:         commonName,
						RealAddress:        fields[2], // Real Address (IP:port)
						VirtualAddress:     fields[3], // Virtual Address (VPN IP)
						VirtualAddressIPv6: fields[4], // Virtual IPv6 Address (OpenVPN 2.5+)
						BytesReceived:      fields[5], // Bytes Received
						BytesSent:          fields[6], // Bytes Sent
						ConnectedSince:     fields[7], // Connected Since
					})
				}
			}
		}
	}

	return clients
}

// syncExistingConnections reads OpenVPN status files and sends connect events
// for all currently connected clients. This synchronizes the database on startup.
func (m *OpenVPNLogMonitor) syncExistingConnections() {
	// Wait a moment for WebSocket connection to be established
	log.Printf("[INFO] agent: OpenVPN startup sync: waiting 5 seconds for WebSocket connection...")
	time.Sleep(5 * time.Second)

	log.Printf("[INFO] agent: OpenVPN startup sync: checking status files...")

	// Check common status file locations
	statusFiles := []string{
		"/var/log/openvpn/status.log",
		"/var/log/openvpn/openvpn-status.log",
		"/run/openvpn/status.log",
	}

	// Check for interface-specific status files (e.g., status-ovnShield1.log)
	interfaceStatusGlob := "/var/log/openvpn/status-*.log"
	if matches, err := glob(interfaceStatusGlob); err == nil {
		statusFiles = append(statusFiles, matches...)
		log.Printf("[INFO] agent: OpenVPN startup sync: found %d interface-specific status files", len(matches))
	}

	// Also check for status files in interface subdirectories
	subDirStatusGlob := "/var/log/openvpn/*/status.log"
	if matches, err := glob(subDirStatusGlob); err == nil {
		statusFiles = append(statusFiles, matches...)
	}

	// Check systemd runtime status files (used by openvpn-server@.service)
	// These are typically at /run/openvpn-server/status-<interface>.log
	systemdStatusGlob := "/run/openvpn-server/status-*.log"
	if matches, err := glob(systemdStatusGlob); err == nil {
		statusFiles = append(statusFiles, matches...)
		log.Printf("[INFO] agent: OpenVPN startup sync: found %d systemd status files", len(matches))
	}

	foundFiles := 0
	for _, statusFile := range statusFiles {
		exists := fileExists(statusFile)
		log.Printf("[INFO] agent: OpenVPN startup sync: checking %s (exists=%v)", statusFile, exists)
		if exists {
			foundFiles++
			m.parseStatusFile(statusFile)
		}
	}

	log.Printf("[INFO] agent: OpenVPN startup sync: completed, found %d status files", foundFiles)
}

// glob is a simple wrapper around filepath.Glob using Go's native implementation
// instead of shell ls (which was vulnerable to shell injection via pattern).
func glob(pattern string) ([]string, error) {
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no matches")
	}
	return matches, nil
}

// parseStatusFile reads an OpenVPN status file and sends connect events for connected clients
func (m *OpenVPNLogMonitor) parseStatusFile(statusFile string) {
	// Use cat to read status file (execCommand already prepends sudo)
	cmd := execCommand("cat", statusFile)
	output, err := cmd.Output()
	if err != nil {
		log.Printf("[ERROR] agent: Failed to read OpenVPN status file %s: %v", statusFile, err)
		return
	}

	log.Printf("[INFO] agent: Syncing existing OpenVPN connections from %s (%d bytes)", statusFile, len(output))

	// Extract interface name from status file path if possible
	interfaceName := m.extractInterfaceFromPath(statusFile)

	lines := strings.Split(string(output), "\n")
	inClientList := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Detect CLIENT_LIST header
		if strings.HasPrefix(line, "HEADER,CLIENT_LIST") {
			inClientList = true
			continue
		}

		// Detect next header (end of client list)
		if strings.HasPrefix(line, "HEADER,") && !strings.HasPrefix(line, "HEADER,CLIENT_LIST") {
			inClientList = false
			continue
		}

		// Parse CLIENT_LIST entries
		// Format: CLIENT_LIST,Common Name,Real Address,Virtual Address,Virtual IPv6,Bytes Recv,Bytes Sent,...
		if inClientList && strings.HasPrefix(line, "CLIENT_LIST,") {
			m.parseClientListEntry(line, interfaceName)
		}
	}
}

// parseClientListEntry parses a CLIENT_LIST line and sends a connect event
func (m *OpenVPNLogMonitor) parseClientListEntry(line, interfaceName string) {
	// CLIENT_LIST,Common Name,Real Address,Virtual Address,Virtual IPv6,Bytes Recv,Bytes Sent,Connected Since,...
	fields := strings.Split(line, ",")
	if len(fields) < 4 {
		return
	}

	commonName := fields[1]
	realAddress := fields[2]
	virtualAddress := fields[3]

	// Skip empty or placeholder entries
	if commonName == "" || commonName == "UNDEF" {
		return
	}

	// Clean up real address (remove udp4:/udp6: prefix if present)
	realAddress = strings.TrimPrefix(realAddress, "udp4:")
	realAddress = strings.TrimPrefix(realAddress, "udp6:")
	realAddress = strings.TrimPrefix(realAddress, "tcp4:")
	realAddress = strings.TrimPrefix(realAddress, "tcp6:")

	log.Printf("[INFO] agent: OpenVPN startup sync: client %s connected from %s (VPN IP: %s)", commonName, realAddress, virtualAddress)

	// Send connect event to Gateway
	err := m.agent.SendMessage(GatewayMessage{
		Type: "openvpn_client_connect",
		Data: map[string]interface{}{
			"interface_name":  interfaceName,
			"client_name":     commonName,
			"common_name":     commonName,
			"real_address":    realAddress,
			"virtual_address": virtualAddress,
			"timestamp":       time.Now().Unix(),
			"startup_sync":    true, // Flag to indicate this is from startup sync
		},
	})
	if err != nil {
		log.Printf("[ERROR] agent: Failed to send openvpn_client_connect for %s: %v", commonName, err)
	} else {
		log.Printf("[INFO] agent: Sent openvpn_client_connect event for client %s", commonName)
	}
}

// extractInterfaceFromPath tries to extract interface name from status file path
func (m *OpenVPNLogMonitor) extractInterfaceFromPath(path string) string {
	// Example paths:
	// /var/log/openvpn/status.log -> "unknown"
	// /var/log/openvpn/ovnMobile1/status.log -> "ovnMobile1"
	// /run/openvpn-server/status-ovnShield1.log -> "ovnShield1"
	// /var/log/openvpn/status-ovnShield1.log -> "ovnShield1"

	// status-<interface>.log, in the systemd runtime directory or next to the log
	filename := filepath.Base(path)
	if strings.HasPrefix(filename, "status-") && strings.HasSuffix(filename, ".log") {
		if name := strings.TrimSuffix(strings.TrimPrefix(filename, "status-"), ".log"); name != "" {
			return name
		}
	}

	// Check for traditional format: /var/log/openvpn/<interface>/status.log
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if part == "openvpn" && i+2 < len(parts) && parts[i+2] == "status.log" {
			return parts[i+1]
		}
	}
	return "unknown"
}

// ============================================================================
// TODO-4.7.3: Implement Stop()
// ============================================================================

// Stop stops log monitoring
func (m *OpenVPNLogMonitor) Stop() {
	logger.Info("Stopping OpenVPN log monitor")
	close(m.stopCh)

	if m.tailCmd != nil && m.tailCmd.Process != nil {
		_ = m.tailCmd.Process.Kill()
	}
}

// monitorLogFile monitors log file using tail -f
func (m *OpenVPNLogMonitor) monitorLogFile() {
	// Use tail -f to follow log file
	m.tailCmd = execCommand("tail", "-f", "-n", "0", m.logFile)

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
	m.tailCmd = execCommand("journalctl", "-u", "openvpn-server@*", "-f", "-n", "0", "--no-pager")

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
	// Pattern 1: "[client-device] Peer Connection Initiated with [AF_INET]192.168.1.100:12345"
	// This is the OpenVPN 2.6+ format for client connections
	connectPattern = regexp.MustCompile(`\[([^\]]+)\] Peer Connection Initiated with \[AF_INET[46]?\]([^:]+):(\d+)`)

	// Pattern 2: Legacy format "peer_id=1, real_address=192.168.1.100:12345, common_name=client1"
	connectPatternLegacy = regexp.MustCompile(`peer_id=(\d+).*real_address=([\d\.:]+).*common_name=(\S+)`)

	// Pattern: "client-device/udp4:IP:PORT SIGTERM[soft,delayed-exit] received, client-instance exiting"
	// Captures client name at the beginning of the line
	disconnectPattern = regexp.MustCompile(`^([^/]+)/(?:udp[46]?|tcp[46]?):[^:]+:\d+\s+SIGTERM\[soft,.*\].*client-instance exiting`)

	// Pattern: "client-device/udp4:IP:PORT CC-EEN exit message received by peer"
	disconnectPatternCCEEN = regexp.MustCompile(`^([^/]+)/(?:udp[46]?|tcp[46]?):[^:]+:\d+\s+CC-EEN exit message received`)

	// Pattern: "TLS: Initial packet from [AF_INET]192.168.1.100:12345"
	tlsInitPattern = regexp.MustCompile(`TLS: Initial packet from.*\[([\d\.:]+)\]`)

	// Pattern: "AUTH-FAILURE" or "VERIFY ERROR"
	authFailurePattern = regexp.MustCompile(`(AUTH-FAILURE|VERIFY ERROR)`)

	// Pattern: "TLS Error" or "Certificate verification failed"
	tlsErrorPattern = regexp.MustCompile(`(TLS Error|Certificate verification failed)`)
)

// detectClientConnect detects client connection events
func (m *OpenVPNLogMonitor) detectClientConnect(line string) bool {
	// Try new pattern first: "[client-device] Peer Connection Initiated with [AF_INET]192.168.1.100:12345"
	matches := connectPattern.FindStringSubmatch(line)
	if len(matches) >= 4 {
		commonName := matches[1]
		ipAddress := matches[2]
		port := matches[3]
		realAddress := ipAddress + ":" + port

		logger.Info("OpenVPN client connected: %s from %s", commonName, realAddress)

		// Cancel any pending disconnect for this client (prevents flapping)
		m.cancelPendingDisconnect(commonName)

		// Extract interface name from line context (if available)
		interfaceName := m.extractInterfaceName(line)

		// Send event to Gateway
		err := m.agent.SendMessage(GatewayMessage{
			Type: "openvpn_client_connect",
			Data: map[string]interface{}{
				"interface_name": interfaceName,
				"client_name":    commonName,
				"common_name":    commonName,
				"real_address":   realAddress,
				"timestamp":      time.Now().Unix(),
			},
		})
		if err != nil {
			logger.Error("Failed to send openvpn_client_connect for %s: %v", commonName, err)
		} else {
			logger.Info("Sent openvpn_client_connect event for client %s", commonName)
		}

		return true
	}

	// Try legacy pattern: "peer_id=1, real_address=192.168.1.100:12345, common_name=client1"
	matchesLegacy := connectPatternLegacy.FindStringSubmatch(line)
	if len(matchesLegacy) >= 4 {
		peerID := matchesLegacy[1]
		realAddress := matchesLegacy[2]
		commonName := matchesLegacy[3]

		logger.Info("OpenVPN client connected (legacy format): %s from %s (peer_id: %s)", commonName, realAddress, peerID)

		// Cancel any pending disconnect for this client (prevents flapping)
		m.cancelPendingDisconnect(commonName)

		// Extract interface name from line context (if available)
		interfaceName := m.extractInterfaceName(line)

		// Send event to Gateway
		err := m.agent.SendMessage(GatewayMessage{
			Type: "openvpn_client_connect",
			Data: map[string]interface{}{
				"interface_name": interfaceName,
				"client_name":    commonName,
				"common_name":    commonName,
				"real_address":   realAddress,
				"peer_id":        peerID,
				"timestamp":      time.Now().Unix(),
			},
		})
		if err != nil {
			logger.Error("Failed to send openvpn_client_connect (legacy) for %s: %v", commonName, err)
		} else {
			logger.Info("Sent openvpn_client_connect event (legacy) for client %s", commonName)
		}

		return true
	}

	return false
}

// detectClientDisconnect detects client disconnection events
// Uses a debounce mechanism to prevent flapping during mobile client reconnects
func (m *OpenVPNLogMonitor) detectClientDisconnect(line string) bool {
	var commonName string

	// Try SIGTERM pattern: "client-device/udp4:IP:PORT SIGTERM[soft,...]"
	matches := disconnectPattern.FindStringSubmatch(line)
	if len(matches) >= 2 {
		commonName = matches[1]
	}

	// Try CC-EEN pattern: "client-device/udp4:IP:PORT CC-EEN exit message received"
	if commonName == "" {
		matches = disconnectPatternCCEEN.FindStringSubmatch(line)
		if len(matches) >= 2 {
			commonName = matches[1]
		}
	}

	if commonName != "" {
		// CRITICAL: Before sending disconnect, verify client is not still connected
		// Mobile clients often reconnect immediately after disconnect (network switch, wake-up)
		// The log shows old session disconnect, but new session is already established
		if m.isClientStillConnected(commonName) {
			log.Printf("[DEBUG] agent: Ignoring stale disconnect for %s - client still connected in status file", commonName)
			return false
		}

		interfaceName := m.extractInterfaceName(line)

		// Use debounce mechanism - schedule disconnect for later verification
		// This prevents flapping when clients briefly disconnect and reconnect
		m.scheduleDisconnect(commonName, interfaceName)

		return true
	}

	return false
}

// scheduleDisconnect schedules a disconnect event with debounce
// The actual disconnect will only be sent if the client is still disconnected after a delay
func (m *OpenVPNLogMonitor) scheduleDisconnect(commonName, interfaceName string) {
	m.pendingDisconnectMutex.Lock()
	// Only schedule if not already pending
	if _, exists := m.pendingDisconnects[commonName]; !exists {
		m.pendingDisconnects[commonName] = time.Now()
		m.pendingDisconnectMutex.Unlock()

		log.Printf("[DEBUG] agent: Scheduling debounced disconnect for %s (waiting 3s)", commonName)

		// Check again after 3 seconds to confirm disconnect
		go func() {
			time.Sleep(3 * time.Second)
			m.confirmDisconnect(commonName, interfaceName)
		}()
	} else {
		m.pendingDisconnectMutex.Unlock()
		log.Printf("[DEBUG] agent: Disconnect already pending for %s", commonName)
	}
}

// confirmDisconnect confirms and sends the disconnect event if client is still disconnected
func (m *OpenVPNLogMonitor) confirmDisconnect(commonName, interfaceName string) {
	m.pendingDisconnectMutex.Lock()
	_, wasPending := m.pendingDisconnects[commonName]
	delete(m.pendingDisconnects, commonName)
	m.pendingDisconnectMutex.Unlock()

	if !wasPending {
		// Was cancelled by a connect event
		return
	}

	// Final check - verify client is really disconnected
	if m.isClientStillConnected(commonName) {
		log.Printf("[DEBUG] agent: Cancelled debounced disconnect for %s - client reconnected", commonName)
		return
	}

	logger.Info("OpenVPN client disconnected (confirmed): %s", commonName)

	// Send event to Gateway
	err := m.agent.SendMessage(GatewayMessage{
		Type: "openvpn_client_disconnect",
		Data: map[string]interface{}{
			"interface_name": interfaceName,
			"common_name":    commonName,
			"client_name":    commonName,
			"timestamp":      time.Now().Unix(),
		},
	})
	if err != nil {
		logger.Error("Failed to send openvpn_client_disconnect for %s: %v", commonName, err)
	} else {
		logger.Info("Sent openvpn_client_disconnect event for client %s", commonName)
	}
}

// cancelPendingDisconnect cancels a pending disconnect when client reconnects
func (m *OpenVPNLogMonitor) cancelPendingDisconnect(commonName string) {
	m.pendingDisconnectMutex.Lock()
	if _, exists := m.pendingDisconnects[commonName]; exists {
		delete(m.pendingDisconnects, commonName)
		log.Printf("[DEBUG] agent: Cancelled pending disconnect for %s (client reconnected)", commonName)
	}
	m.pendingDisconnectMutex.Unlock()
}

// isClientStillConnected checks if a client is currently connected in any status file
// This prevents false disconnect events when a client has already reconnected
func (m *OpenVPNLogMonitor) isClientStillConnected(clientName string) bool {
	statusFiles := []string{
		"/var/log/openvpn/status.log",
		"/var/log/openvpn/openvpn-status.log",
		"/run/openvpn/status.log",
	}

	// Also check interface-specific status files
	for _, interfaceStatusGlob := range []string{"/var/log/openvpn/status-*.log", "/var/log/openvpn/*/status.log"} {
		if matches, err := glob(interfaceStatusGlob); err == nil {
			statusFiles = append(statusFiles, matches...)
		}
	}

	// Check systemd runtime status files (used by openvpn-server@.service)
	systemdStatusGlob := "/run/openvpn-server/status-*.log"
	if matches, err := glob(systemdStatusGlob); err == nil {
		statusFiles = append(statusFiles, matches...)
	}

	for _, statusFile := range statusFiles {
		if fileExists(statusFile) {
			clients := m.getConnectedClientsFromStatus(statusFile)
			for _, client := range clients {
				if client == clientName {
					return true
				}
			}
		}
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
		_ = m.agent.SendMessage(GatewayMessage{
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
		_ = m.agent.SendMessage(GatewayMessage{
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
