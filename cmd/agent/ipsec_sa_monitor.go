package main

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// IPSEC SA MONITOR
// ============================================================================
//
// Periodically polls strongSwan via `swanctl --list-sas` to detect IKE SA
// state changes (new client connections and disconnections). When a change is
// detected, sends ipsec_client_connected / ipsec_client_disconnected events
// to the gateway over WebSocket, mirroring the WireGuard peer_connected flow.
//
// This bridges the gap where strongSwan has no built-in event hook that the
// agent can consume, unlike WireGuard's kernel-level handshake timestamps.
// ============================================================================

const (
	// How often to poll swanctl --list-sas
	saMonitorInterval = 10 * time.Second

	// Grace period before sending disconnect events.
	// Covers transient SA drops during IKE rekeying and brief network blips.
	saDisconnectDebounce = 15 * time.Second
)

// ipsecSAState tracks a single known IKE SA
type ipsecSAState struct {
	ConnectionName string
	RemoteID       string
	VirtualIP      string // IPv4 VIP (e.g., "10.100.126.2")
	VirtualIPv6    string // IPv6 VIP (e.g., "fd0a:6400:7e00::2") - assigned from dual-stack pool
	RemoteAddress  string // Real remote IP (e.g., from "remote ... @ 2a03:...[4500]")
	State          string
	LastSeen       time.Time
}

// pendingDisconnect tracks a debounced disconnect with the VIPs at time of disappearance
type pendingDisconnect struct {
	Timer  *time.Timer
	VIP    string // IPv4 VIP when the SA disappeared
	VIPv6  string // IPv6 VIP when the SA disappeared
}

// ipsecSAMonitor manages periodic SA polling
type ipsecSAMonitor struct {
	agent              *WebSocketAgent
	known              map[string]*ipsecSAState      // key: "connectionName:remoteID"
	pendingDisconnects map[string]*pendingDisconnect  // key: same as known; debounce timers for disconnect events
	mu                 sync.Mutex
	stopCh             chan struct{}
	running            bool
}

// startIPSecSAMonitor launches the SA polling goroutine
func (w *WebSocketAgent) startIPSecSAMonitor() {
	monitor := &ipsecSAMonitor{
		agent:              w,
		known:              make(map[string]*ipsecSAState),
		pendingDisconnects: make(map[string]*pendingDisconnect),
		stopCh:             make(chan struct{}),
	}
	monitor.running = true

	logger.Info("Starting IPSec SA monitor (interval: %v)", saMonitorInterval)

	ticker := time.NewTicker(saMonitorInterval)
	defer ticker.Stop()

	// Initial check
	monitor.checkSAChanges()

	for {
		select {
		case <-ticker.C:
			monitor.checkSAChanges()
		case <-monitor.stopCh:
			logger.Info("IPSec SA monitor stopped")
			return
		case <-w.stopCh:
			logger.Info("IPSec SA monitor stopped (agent shutdown)")
			return
		}
	}
}

// checkSAChanges polls swanctl and diffs against known state
func (m *ipsecSAMonitor) checkSAChanges() {
	// Run swanctl --list-sas
	cmd := execCommand("swanctl", "--list-sas") // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		// strongSwan may not be running - that is normal
		logger.Debug("IPSec SA monitor: swanctl --list-sas failed (strongSwan may not be running): %v", err)

		// If we had known SAs, they are all gone now - no point debouncing if daemon is down
		m.mu.Lock()
		// Cancel all pending debounce timers and fire disconnects immediately
		for key, pd := range m.pendingDisconnects {
			pd.Timer.Stop()
			delete(m.pendingDisconnects, key)
		}
		for key, sa := range m.known {
			logger.Info("IPSec SA removed (strongSwan stopped): %s (vip=%s)", sa.ConnectionName, sa.VirtualIP)
			m.sendDisconnectedEvent(sa)
			delete(m.known, key)
		}
		m.mu.Unlock()
		return
	}

	outputStr := string(output)
	currentSAs := m.parseSAStates(outputStr)

	m.mu.Lock()
	defer m.mu.Unlock()

	// Detect new SAs
	for key, sa := range currentSAs {
		if existing, exists := m.known[key]; !exists {
			// Check if this SA reappeared while a disconnect was pending (rekey / brief blip)
			if pd, pending := m.pendingDisconnects[key]; pending {
				pd.Timer.Stop()
				delete(m.pendingDisconnects, key)
				// Restore into known map with updated state
				sa.LastSeen = time.Now()
				m.known[key] = sa
				// If VIP changed during debounce, notify gateway so routing gets updated
				vipChanged := sa.VirtualIP != pd.VIP && sa.VirtualIP != ""
				vip6Changed := sa.VirtualIPv6 != pd.VIPv6 && sa.VirtualIPv6 != ""
				if vipChanged || vip6Changed {
					logger.Info("IPSec SA reappeared with different VIP during debounce: %s %s/%s -> %s/%s, sending routing update",
						sa.ConnectionName, pd.VIP, pd.VIPv6, sa.VirtualIP, sa.VirtualIPv6)
					m.sendConnectedEvent(sa)
				} else {
					logger.Info("IPSec SA reappeared during debounce window (same VIP %s), cancelled disconnect: %s",
						sa.VirtualIP, sa.ConnectionName)
				}
				continue
			}

			// Genuinely new SA detected - store full state
			sa.LastSeen = time.Now()
			m.known[key] = sa
			logger.Info("IPSec SA state change detected: %s (remote=%s, vip=%s)",
				sa.ConnectionName, sa.RemoteID, sa.VirtualIP)
			m.sendConnectedEvent(sa)
		} else {
			// Existing SA - check if VIP changed (happens during rekey when
			// strongSwan pool assigns a different address)
			vipChanged := sa.VirtualIP != "" && existing.VirtualIP != sa.VirtualIP
			vip6Changed := sa.VirtualIPv6 != "" && existing.VirtualIPv6 != sa.VirtualIPv6
			if vipChanged || vip6Changed {
				logger.Info("IPSec SA VIP changed: %s %s/%s -> %s/%s (remote=%s), sending routing update",
					sa.ConnectionName, existing.VirtualIP, existing.VirtualIPv6, sa.VirtualIP, sa.VirtualIPv6, sa.RemoteID)
				existing.VirtualIP = sa.VirtualIP
				existing.VirtualIPv6 = sa.VirtualIPv6
				existing.RemoteAddress = sa.RemoteAddress
				m.sendConnectedEvent(existing)
			}
			existing.LastSeen = time.Now()
		}
	}

	// Detect removed SAs - debounce disconnects to handle rekey transients
	for key, sa := range m.known {
		if _, exists := currentSAs[key]; !exists {
			// Skip if a disconnect timer is already pending for this key
			if _, pending := m.pendingDisconnects[key]; pending {
				continue
			}
			logger.Info("IPSec SA disappeared, starting %v debounce: %s (remote=%s, vip=%s)",
				saDisconnectDebounce, sa.ConnectionName, sa.RemoteID, sa.VirtualIP)
			// Remove from known immediately so we can detect it as "new" if it reappears
			delete(m.known, key)
			// Capture for closure
			capturedKey := key
			capturedSA := &ipsecSAState{
				ConnectionName: sa.ConnectionName,
				RemoteID:       sa.RemoteID,
				VirtualIP:      sa.VirtualIP,
				VirtualIPv6:    sa.VirtualIPv6,
				RemoteAddress:  sa.RemoteAddress,
				State:          sa.State,
				LastSeen:       sa.LastSeen,
			}
			m.pendingDisconnects[key] = &pendingDisconnect{
				VIP:   sa.VirtualIP,
				VIPv6: sa.VirtualIPv6,
				Timer: time.AfterFunc(saDisconnectDebounce, func() {
					m.mu.Lock()
					defer m.mu.Unlock()
					delete(m.pendingDisconnects, capturedKey)
					logger.Info("IPSec SA debounce expired, sending disconnect: %s (remote=%s, vip=%s)",
						capturedSA.ConnectionName, capturedSA.RemoteID, capturedSA.VirtualIP)
					m.sendDisconnectedEvent(capturedSA)
				}),
			}
		}
	}

	// Collect and send traffic metrics to gateway (reuses same swanctl output)
	m.collectAndSendIPSecMetricsFromOutput(outputStr)
}

// parseSAStates extracts SA state info from swanctl --list-sas output.
//
// Parses the actual swanctl output format directly, which looks like:
//
//	ipsShield1: #750, ESTABLISHED, IKEv2, ...
//	  local  'ipsShield1.vpn1.example.com' @ 2a01:...
//	  remote 'alice-iphone-shielded@privycs.com' @ 2a03:...[4500] [10.100.126.2]
//	  ...
//	  ipsShield1-child: #335, reqid 2, INSTALLED, TUNNEL, ESP:AES_GCM_16-256
//	    ...
//	    remote 10.100.126.2/32
//
// Key fields extracted:
//   - Connection name from the first line (before ":")
//   - Remote ID from the "remote" line (quoted string)
//   - Virtual IP from brackets on the "remote" line, OR from child SA "remote" traffic selector
func (m *ipsecSAMonitor) parseSAStates(output string) map[string]*ipsecSAState {
	states := make(map[string]*ipsecSAState)

	lines := strings.Split(output, "\n")

	var currentConn string
	var currentRemoteID string
	var currentVIP string
	var currentVIPv6 string
	var currentRemoteAddr string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Connection header line: "ipsShield1: #750, ESTABLISHED, IKEv2, ..."
		// Not indented, starts at column 0
		if !strings.HasPrefix(line, " ") && strings.Contains(trimmed, "ESTABLISHED") {
			// Save previous connection if complete
			if currentConn != "" && currentVIP != "" {
				key := currentConn + ":" + currentRemoteID
				if currentRemoteID == "" {
					key = currentConn + ":" + currentVIP
				}
				newState := &ipsecSAState{
					ConnectionName: currentConn,
					RemoteID:       currentRemoteID,
					VirtualIP:      currentVIP,
					VirtualIPv6:    currentVIPv6,
					RemoteAddress:  currentRemoteAddr,
					State:          "ESTABLISHED",
					LastSeen:       time.Now(),
				}
				// Deduplicate: when multiple IKE SAs exist for the same connection+identity
				// (e.g., iOS connecting via both IPv4 and IPv6 transport), pick the one with
				// the lower VIP for deterministic tie-breaking to prevent VIP alternation.
				if existing, ok := states[key]; ok {
					if currentVIP >= existing.VirtualIP {
						newState = nil // keep existing, skip this one
					}
				}
				if newState != nil {
					states[key] = newState
				}
			}

			// Start new connection
			if colonIdx := strings.Index(trimmed, ":"); colonIdx > 0 {
				currentConn = trimmed[:colonIdx]
			}
			currentRemoteID = ""
			currentVIP = ""
			currentVIPv6 = ""
			currentRemoteAddr = ""
			continue
		}

		if currentConn == "" {
			continue
		}

		// IKE SA "remote" line (2 spaces indent):
		// "  remote 'user@domain' @ 2a03:...[4500] [10.100.126.2] [fd0a:6400:7e00::2]"
		if strings.HasPrefix(line, "  remote ") && !strings.HasPrefix(line, "    ") {
			// Extract remote ID from quoted string
			if idx1 := strings.Index(trimmed, "'"); idx1 >= 0 {
				if idx2 := strings.Index(trimmed[idx1+1:], "'"); idx2 >= 0 {
					currentRemoteID = trimmed[idx1+1 : idx1+1+idx2]
				}
			}

			// Extract remote address from "@ <IP>[port]" pattern
			// e.g., "@ 2001:db8:f604:8bff:1cb1:3dde:2a91:4e3a[4500]"
			currentRemoteAddr = extractRemoteAddressFromLine(trimmed)

			// Extract both IPv4 and IPv6 VIPs from bracket groups
			currentVIP, currentVIPv6 = extractVIPsFromBrackets(trimmed)
			continue
		}

		// Child SA "remote" traffic selector line (4+ spaces indent):
		// "    remote 10.100.126.2/32" or "    remote 10.100.126.2/32 fd0a:6400:7e00::2/128"
		if strings.HasPrefix(line, "    ") && strings.HasPrefix(trimmed, "remote ") && currentVIP == "" {
			// Parse traffic selectors for VIPs (may contain both IPv4 and IPv6)
			parts := strings.Fields(trimmed)
			for i := 1; i < len(parts); i++ {
				ts := parts[i]
				if strings.Contains(ts, ":") && currentVIPv6 == "" {
					// IPv6 traffic selector
					currentVIPv6 = extractVIPFromTrafficSelector(ts)
				} else if strings.Contains(ts, ".") && currentVIP == "" {
					// IPv4 traffic selector
					currentVIP = extractVIPFromTrafficSelector(ts)
				}
			}
		}
	}

	// Save last connection
	if currentConn != "" && currentVIP != "" {
		key := currentConn + ":" + currentRemoteID
		if currentRemoteID == "" {
			key = currentConn + ":" + currentVIP
		}
		newState := &ipsecSAState{
			ConnectionName: currentConn,
			RemoteID:       currentRemoteID,
			VirtualIP:      currentVIP,
			VirtualIPv6:    currentVIPv6,
			RemoteAddress:  currentRemoteAddr,
			State:          "ESTABLISHED",
			LastSeen:       time.Now(),
		}
		// Deduplicate: same logic as mid-loop save
		if existing, ok := states[key]; ok {
			if currentVIP >= existing.VirtualIP {
				newState = nil
			}
		}
		if newState != nil {
			states[key] = newState
		}
	}

	return states
}

// extractVIPFromBrackets extracts an IPv4 virtual IP from bracket groups (legacy wrapper).
func extractVIPFromBrackets(line string) string {
	ipv4, _ := extractVIPsFromBrackets(line)
	return ipv4
}

// extractVIPsFromBrackets extracts both IPv4 and IPv6 VIPs from bracket groups in a remote line.
// Input:  "remote 'user@domain' @ 2a03:...[4500] [10.100.126.3 fd0a:647e::1]"
// Output: "10.100.126.3", "fd0a:647e::1"
// strongSwan puts multiple VIPs in a single bracket group separated by spaces.
// Bracket groups that are just port numbers (e.g., [4500]) are skipped.
func extractVIPsFromBrackets(line string) (ipv4VIP, ipv6VIP string) {
	// Extract all bracket contents
	var brackets []string
	for i := 0; i < len(line); i++ {
		if line[i] == '[' {
			for j := i + 1; j < len(line); j++ {
				if line[j] == ']' {
					brackets = append(brackets, strings.TrimSpace(line[i+1:j]))
					i = j
					break
				}
			}
		}
	}

	// Classify each token from bracket contents.
	// A single bracket group may contain multiple space-separated VIPs,
	// e.g. "[10.100.126.3 fd0a:647e::1]" -> tokens ["10.100.126.3", "fd0a:647e::1"]
	for _, content := range brackets {
		if content == "" {
			continue
		}
		tokens := strings.Fields(content)
		for _, token := range tokens {
			// Skip pure port numbers (e.g., "4500")
			if !strings.Contains(token, ".") && !strings.Contains(token, ":") {
				continue
			}
			// IPv4 VIP: contains dots, no colons
			if strings.Contains(token, ".") && !strings.Contains(token, ":") && ipv4VIP == "" {
				ipv4VIP = token
			}
			// IPv6 VIP: 2+ colons means it's an IPv6 address
			if strings.Count(token, ":") >= 2 && ipv6VIP == "" {
				ipv6VIP = token
			}
		}
	}
	return
}

// extractRemoteAddressFromLine extracts the real remote IP address from a swanctl remote line.
// Input:  "remote 'user@domain' @ 2001:db8:f604:8bff:1cb1:3dde:2a91:4e3a[4500] [10.100.126.2]"
// Output: "2001:db8:f604:8bff:1cb1:3dde:2a91:4e3a"
// Also handles IPv4: "remote 'user@domain' @ 203.0.113.5[4500] [10.100.126.2]"
// Output: "203.0.113.5"
func extractRemoteAddressFromLine(line string) string {
	// Find "@ " marker after the quoted identity
	atIdx := strings.Index(line, "@ ")
	if atIdx < 0 {
		return ""
	}

	// The IP starts right after "@ "
	rest := line[atIdx+2:]

	// The IP ends at the first "[" (port bracket)
	bracketIdx := strings.Index(rest, "[")
	if bracketIdx <= 0 {
		// No bracket found - just trim whitespace
		rest = strings.TrimSpace(rest)
		if rest != "" {
			return rest
		}
		return ""
	}

	addr := strings.TrimSpace(rest[:bracketIdx])
	if addr == "" || addr == "%any" {
		return ""
	}
	return addr
}

// sendConnectedEvent sends ipsec_client_connected to gateway
func (m *ipsecSAMonitor) sendConnectedEvent(sa *ipsecSAState) {
	data := map[string]interface{}{
		"connection_name":   sa.ConnectionName,
		"remote_id":         sa.RemoteID,
		"client_virtual_ip": sa.VirtualIP,
		"remote_address":    sa.RemoteAddress,
		"interface_name":    sa.ConnectionName,
	}
	if sa.VirtualIPv6 != "" {
		data["client_virtual_ip_ipv6"] = sa.VirtualIPv6
	}

	msg := GatewayMessage{
		Type:      "ipsec_client_connected",
		Timestamp: time.Now(),
		Data:      data,
	}

	if err := m.agent.sendMessage(msg); err != nil {
		logger.Error("Failed to send ipsec_client_connected event: %v", err)
	} else {
		ipv6Info := ""
		if sa.VirtualIPv6 != "" {
			ipv6Info = fmt.Sprintf(", vip6=%s", sa.VirtualIPv6)
		}
		logger.Info("Sent ipsec_client_connected: connection=%s, vip=%s%s, remote=%s", sa.ConnectionName, sa.VirtualIP, ipv6Info, sa.RemoteAddress)
	}
}

// sendDisconnectedEvent sends ipsec_client_disconnected to gateway
func (m *ipsecSAMonitor) sendDisconnectedEvent(sa *ipsecSAState) {
	disconnData := map[string]interface{}{
		"connection_name":   sa.ConnectionName,
		"remote_id":         sa.RemoteID,
		"client_virtual_ip": sa.VirtualIP,
		"remote_address":    sa.RemoteAddress,
		"interface_name":    sa.ConnectionName,
	}
	if sa.VirtualIPv6 != "" {
		disconnData["client_virtual_ip_ipv6"] = sa.VirtualIPv6
	}

	msg := GatewayMessage{
		Type:      "ipsec_client_disconnected",
		Timestamp: time.Now(),
		Data:      disconnData,
	}

	if err := m.agent.sendMessage(msg); err != nil {
		logger.Error("Failed to send ipsec_client_disconnected event: %v", err)
	} else {
		logger.Info("Sent ipsec_client_disconnected: connection=%s, vip=%s", sa.ConnectionName, sa.VirtualIP)
	}
}

// extractVIPFromTrafficSelector extracts a VIP from a traffic selector string.
// Format examples: "10.100.126.1/32", "10.100.126.1/32 10.100.126.2/32"
// Returns the first IP without the CIDR suffix.
func extractVIPFromTrafficSelector(ts string) string {
	ts = strings.TrimSpace(ts)
	if ts == "" {
		return ""
	}

	// Take the first entry if multiple are listed
	parts := strings.Fields(ts)
	if len(parts) == 0 {
		return ""
	}

	entry := parts[0]

	// Strip CIDR suffix
	if idx := strings.Index(entry, "/"); idx != -1 {
		ip := entry[:idx]
		// Only return single-host VIPs (/32), not subnets
		cidr := entry[idx+1:]
		if cidr == "32" {
			return ip
		}
	}

	return ""
}
