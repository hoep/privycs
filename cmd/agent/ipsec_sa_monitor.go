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

	// Number of consecutive polls the SA must be missing before sending disconnect.
	// At 10s poll interval, 3 misses = 30 seconds of confirmed absence.
	// This is more robust than a timer-based debounce because it avoids race
	// conditions between async timers and poll cycles, and tolerates transient
	// swanctl output issues (truncated output, VICI protocol hiccups).
	saDisconnectMissThreshold = 3

	// saPhantomThreshold is the maximum time without ANY inbound bytes from
	// the client before we treat the SA as a zombie and actively terminate
	// it. strongSwan's own DPD eventually catches dead peers but in
	// practice has been observed to take 1+ hour, during which the gateway
	// UI shows the client as "connected" via two protocols simultaneously
	// (IPSec zombie + the protocol the user actually switched to). The
	// 5-minute threshold is wide enough to tolerate normal idle (mobile
	// data screen-off, quiet desktop) without termination, but narrow
	// enough that a phone roam from mobile→WiFi where the IPSec mobile
	// session never DPD-fails gets cleaned up before the user notices.
	// Bytes_in (NOT bytes_out) is what we measure — server-emitted DPD
	// probes increment bytes_out and would falsely refresh otherwise.
	saPhantomThreshold = 5 * time.Minute
)

// ipsecSAState tracks a single known IKE SA
type ipsecSAState struct {
	ConnectionName      string
	RemoteID            string
	VirtualIP           string // IPv4 VIP (e.g., "10.100.126.2")
	VirtualIPv6         string // IPv6 VIP (e.g., "fd0a:6400:7e00::2") - assigned from dual-stack pool
	RemoteAddress       string // Real remote IP (e.g., from "remote ... @ 2a03:...[4500]")
	State               string
	LastSeen            time.Time
	IKEUniqueID         string    // strongSwan IKE_SA unique ID ("469" from `ipsShield1: #469, ESTABLISHED`). Used by swanctl --terminate --ike-id for surgical zombie cleanup.
	BytesIn             uint64    // Inbound byte counter scraped from child SA `in  X, NNN bytes` line. Sum across child SAs of the connection.
	LastInboundGrowthAt time.Time // Wall-clock time of the last poll where BytesIn was observed to GROW vs the previous poll. Drives phantom detection.
}

// pendingDisconnect tracks consecutive poll misses for a disappeared SA
type pendingDisconnect struct {
	MissCount int           // Number of consecutive polls where SA was not seen
	VIP       string        // IPv4 VIP when the SA disappeared
	VIPv6     string        // IPv6 VIP when the SA disappeared
	SA        *ipsecSAState // Full SA state snapshot for disconnect event
}

// ipsecSAMonitor manages periodic SA polling
type ipsecSAMonitor struct {
	agent              *WebSocketAgent
	known              map[string]*ipsecSAState      // key: "connectionName:remoteID"
	pendingDisconnects map[string]*pendingDisconnect // key: same as known; debounce timers for disconnect events
	mu                 sync.Mutex
	stopCh             chan struct{}
	running            bool
	lastLoaded         string // loaded connection names last reported
	loadedSent         bool
	liveSent           bool // the connected clients were sent on this connection
}

// startIPSecSAMonitor launches the SA polling goroutine.
// Stops any previous monitor first to prevent goroutine leaks on WebSocket reconnect.
func (w *WebSocketAgent) startIPSecSAMonitor() {
	// Stop previous monitor if one is running (prevents goroutine leak on reconnect)
	w.ipsecSAMonMutex.Lock()
	if w.ipsecSAMon != nil && w.ipsecSAMon.running {
		logger.Info("Stopping previous IPSec SA monitor before starting new one")
		close(w.ipsecSAMon.stopCh)
		w.ipsecSAMon.running = false
	}
	monitor := &ipsecSAMonitor{
		agent:              w,
		known:              make(map[string]*ipsecSAState),
		pendingDisconnects: make(map[string]*pendingDisconnect),
		stopCh:             make(chan struct{}),
	}
	monitor.running = true
	w.ipsecSAMon = monitor
	w.ipsecSAMonMutex.Unlock()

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
	m.reportLoadedConns()

	// Run swanctl --list-sas
	cmd := execCommand("swanctl", "--list-sas") // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		// strongSwan may not be running - that is normal
		logger.Debug("IPSec SA monitor: swanctl --list-sas failed (strongSwan may not be running): %v", err)

		// If we had known SAs, they are all gone now - no point debouncing if daemon is down
		m.mu.Lock()
		// Fire all pending disconnects immediately (daemon is down, no point waiting)
		for key, pd := range m.pendingDisconnects {
			logger.Info("IPSec SA removed (strongSwan stopped, was pending): %s (vip=%s)", pd.SA.ConnectionName, pd.SA.VirtualIP)
			m.sendDisconnectedEvent(pd.SA)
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
	m.reportLiveClients(currentSAs)

	m.mu.Lock()
	defer m.mu.Unlock()

	// Detect new SAs
	for key, sa := range currentSAs {
		if existing, exists := m.known[key]; !exists {
			// Check if this SA reappeared while a disconnect was pending (rekey / brief blip)
			if pd, pending := m.pendingDisconnects[key]; pending {
				delete(m.pendingDisconnects, key)
				// Restore into known map with updated state.
				// CRITICAL: also reset LastInboundGrowthAt — the freshly-parsed
				// `sa` has zero-time for that field (parseSAStates doesn't set
				// it). Without this re-init, the phantom-cleanup loop later in
				// the same checkSAChanges() iteration sees `time.Since(zero) =
				// ~MaxInt64`, declares the SA "phantom" and terminates it
				// immediately — exactly the SA we just confirmed alive. The
				// terminate causes the client to reconnect, the cycle repeats
				// every 5-10 min, and the gateway UI shows the same client as
				// connected via TWO protocols simultaneously while IPSec
				// flap-cycles. Same with BytesIn (snapshot to current observed
				// value so the "grew?" check on next poll has a sensible
				// baseline rather than zero).
				sa.LastSeen = time.Now()
				sa.LastInboundGrowthAt = time.Now()
				m.known[key] = sa
				// If VIP changed during pending disconnect, notify gateway so routing gets updated
				vipChanged := sa.VirtualIP != pd.VIP && sa.VirtualIP != ""
				vip6Changed := sa.VirtualIPv6 != pd.VIPv6 && sa.VirtualIPv6 != ""
				if vipChanged || vip6Changed {
					logger.Info("IPSec SA reappeared with different VIP after %d misses: %s %s/%s -> %s/%s, sending routing update",
						pd.MissCount, sa.ConnectionName, pd.VIP, pd.VIPv6, sa.VirtualIP, sa.VirtualIPv6)
					m.sendConnectedEvent(sa)
				} else {
					logger.Info("IPSec SA reappeared after %d misses (same VIP %s), cancelled disconnect: %s",
						pd.MissCount, sa.VirtualIP, sa.ConnectionName)
				}
				continue
			}

			// Genuinely new SA detected - store full state
			sa.LastSeen = time.Now()
			sa.LastInboundGrowthAt = time.Now() // Initialize so a fresh SA isn't immediately phantom-eligible
			m.known[key] = sa
			logger.Info("IPSec SA state change detected: %s (remote=%s, vip=%s, ike-id=%s)",
				sa.ConnectionName, sa.RemoteID, sa.VirtualIP, sa.IKEUniqueID)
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

			// Check if RemoteAddress changed (border-crossing scenario).
			// When a client crosses a country border, the tunnel survives via
			// IKE MOBIKE or DPD-triggered reauth, but the client's public IP
			// changes. Send a dedicated IP change event so the gateway can
			// re-evaluate geo/latency-based routing without a full reconnect cycle.
			remoteIPChanged := sa.RemoteAddress != "" && existing.RemoteAddress != "" && sa.RemoteAddress != existing.RemoteAddress
			if remoteIPChanged {
				logger.Info("IPSec SA remote IP changed: %s %s -> %s (vip=%s), triggering reroute evaluation",
					sa.ConnectionName, existing.RemoteAddress, sa.RemoteAddress, sa.VirtualIP)
				m.sendIPChangedEvent(existing, sa.RemoteAddress)
				existing.RemoteAddress = sa.RemoteAddress
			}

			// Update the IKE unique ID if strongSwan rekeyed the IKE_SA (the
			// numeric ID changes on reauth, even though the connection-name
			// and identity stay the same). Without this the phantom-cleanup
			// path would target a stale UID and leave the actual zombie.
			if sa.IKEUniqueID != "" && existing.IKEUniqueID != sa.IKEUniqueID {
				existing.IKEUniqueID = sa.IKEUniqueID
			}

			// Phantom-detection: only INBOUND bytes growing prove the peer is
			// alive. Server-emitted DPD/keepalive packets increment bytes_out
			// and don't count. If BytesIn grew vs the previous poll, refresh
			// the timestamp; otherwise leave it untouched and let it age out
			// toward saPhantomThreshold.
			if sa.BytesIn > existing.BytesIn {
				existing.BytesIn = sa.BytesIn
				existing.LastInboundGrowthAt = time.Now()
			} else if existing.LastInboundGrowthAt.IsZero() {
				// Backfill for SAs that pre-date this code (carried over from
				// a previous agent build): treat first-seen-with-this-code as
				// "fresh", same as a brand-new SA.
				existing.LastInboundGrowthAt = time.Now()
				existing.BytesIn = sa.BytesIn
			}

			existing.LastSeen = time.Now()
		}
	}

	// Phantom termination: walk known SAs and surgically terminate any whose
	// inbound counter has been flat for longer than saPhantomThreshold. The
	// SA will disappear from the next poll, the existing miss-count logic
	// will then send a clean disconnect event to the gateway, and the UI
	// will stop showing dual-protocol "connected" for clients that have
	// actually moved to a different protocol.
	for key, sa := range m.known {
		if sa.IKEUniqueID == "" {
			// Can't surgically target — skip (the strongswan-version
			// fallback path may not expose unique IDs in this format).
			continue
		}
		idle := time.Since(sa.LastInboundGrowthAt)
		if idle <= saPhantomThreshold {
			continue
		}
		logger.Warning("IPSec SA phantom-terminate: %s (ike-id=%s, vip=%s, remote=%s) — no inbound bytes for %v (threshold %v)",
			sa.ConnectionName, sa.IKEUniqueID, sa.VirtualIP, sa.RemoteAddress, idle.Round(time.Second), saPhantomThreshold)
		if err := terminateIKESAByUniqueID(sa.IKEUniqueID); err != nil {
			logger.Warning("IPSec SA phantom-terminate failed for ike-id=%s: %v", sa.IKEUniqueID, err)
			// Don't drop from m.known — leave the next miss-count cycle to
			// catch it. Bumping LastInboundGrowthAt forward by a small
			// amount prevents the same phantom from re-triggering every
			// 10s poll while strongswan is busy honouring the previous
			// terminate request.
			sa.LastInboundGrowthAt = time.Now().Add(-saPhantomThreshold + 30*time.Second)
			continue
		}
		// Successful terminate: drop from known so next poll's "missing"
		// path sends the disconnect event (instead of waiting for the
		// 3-miss debounce on a SA we explicitly killed).
		delete(m.known, key)
		// Synthesize a disconnect event right away so the gateway DB
		// flips is_connected=false now, not after the next poll cycle.
		m.sendDisconnectedEvent(sa)
	}

	// Detect removed SAs - require multiple consecutive misses before disconnect.
	// This avoids false disconnects from transient swanctl output issues.
	for key, sa := range m.known {
		if _, exists := currentSAs[key]; !exists {
			// SA not in current poll - start or continue tracking misses
			if _, pending := m.pendingDisconnects[key]; !pending {
				logger.Info("IPSec SA disappeared (miss 1/%d): %s (remote=%s, vip=%s)",
					saDisconnectMissThreshold, sa.ConnectionName, sa.RemoteID, sa.VirtualIP)
				// Remove from known so it can be detected as "new" if it reappears
				delete(m.known, key)
				m.pendingDisconnects[key] = &pendingDisconnect{
					MissCount: 1,
					VIP:       sa.VirtualIP,
					VIPv6:     sa.VirtualIPv6,
					SA: &ipsecSAState{
						ConnectionName: sa.ConnectionName,
						RemoteID:       sa.RemoteID,
						VirtualIP:      sa.VirtualIP,
						VirtualIPv6:    sa.VirtualIPv6,
						RemoteAddress:  sa.RemoteAddress,
						State:          sa.State,
						LastSeen:       sa.LastSeen,
					},
				}
			}
			// Note: if already pending, miss count is incremented below
		}
	}

	// Increment miss counts for pending disconnects still not seen, fire if threshold reached
	for key, pd := range m.pendingDisconnects {
		if _, exists := currentSAs[key]; exists {
			// SA reappeared - this is handled in the "new SA" loop above; skip here
			continue
		}
		// SA still missing in this poll
		if pd.MissCount > 0 {
			pd.MissCount++
		}
		if pd.MissCount >= saDisconnectMissThreshold {
			logger.Info("IPSec SA confirmed disconnected after %d consecutive misses: %s (remote=%s, vip=%s)",
				pd.MissCount, pd.SA.ConnectionName, pd.SA.RemoteID, pd.SA.VirtualIP)
			m.sendDisconnectedEvent(pd.SA)
			delete(m.pendingDisconnects, key)
		} else {
			logger.Info("IPSec SA still missing (miss %d/%d): %s (remote=%s, vip=%s)",
				pd.MissCount, saDisconnectMissThreshold, pd.SA.ConnectionName, pd.SA.RemoteID, pd.SA.VirtualIP)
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
//	  local  'ipsShield1.siteA.example.com' @ 2a01:...
//	  remote 'client-iphone-shielded@example.com' @ 2a03:...[4500] [10.100.126.2]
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
	var currentIKEUniqueID string
	var currentBytesIn uint64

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
					IKEUniqueID:    currentIKEUniqueID,
					BytesIn:        currentBytesIn,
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
			// Extract IKE_SA unique ID. Format after `:` is " #469, ESTABLISHED, ..."
			// Used by `swanctl --terminate --ike-id <id>` for surgical zombie cleanup
			// (the connection name level kills ALL clients on the interface).
			currentIKEUniqueID = parseIKEUniqueIDFromHeader(trimmed)
			currentRemoteID = ""
			currentVIP = ""
			currentVIPv6 = ""
			currentRemoteAddr = ""
			currentBytesIn = 0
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

		// Child SA inbound byte counter (4+ spaces indent):
		// "    in  c107b80f,    922 bytes,     6 packets,  4615s ago"
		// Sum across all child SAs of this connection so multi-child setups
		// still get accurate phantom detection. bytes_out is intentionally
		// NOT tracked — gateway-emitted DPD probes increment it and would
		// falsely refresh the inbound-growth timestamp.
		if strings.HasPrefix(line, "    ") && strings.HasPrefix(trimmed, "in  ") {
			if n, ok := parseChildSABytesField(trimmed); ok {
				currentBytesIn += n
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
			IKEUniqueID:    currentIKEUniqueID,
			BytesIn:        currentBytesIn,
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

// sendIPChangedEvent sends ipsec_client_ip_changed to gateway when a client's
// public IP changes (border-crossing scenario) without a full disconnect/reconnect
func (m *ipsecSAMonitor) sendIPChangedEvent(sa *ipsecSAState, newRemoteAddr string) {
	data := map[string]interface{}{
		"connection_name": sa.ConnectionName,
		"remote_id":       sa.RemoteID,
		"virtual_ip":      sa.VirtualIP,
		"previous_ip":     sa.RemoteAddress,
		"new_ip":          newRemoteAddr,
	}
	if sa.VirtualIPv6 != "" {
		data["virtual_ip_ipv6"] = sa.VirtualIPv6
	}

	msg := GatewayMessage{
		Type:      "ipsec_client_ip_changed",
		Timestamp: time.Now(),
		Data:      data,
	}

	if err := m.agent.sendMessage(msg); err != nil {
		logger.Error("Failed to send ipsec_client_ip_changed event: %v", err)
	} else {
		logger.Info("Sent ipsec_client_ip_changed: connection=%s, %s -> %s (vip=%s)",
			sa.ConnectionName, sa.RemoteAddress, newRemoteAddr, sa.VirtualIP)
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

// parseIKEUniqueIDFromHeader extracts strongSwan's IKE_SA unique ID from the
// `--list-sas` header line. Format examples (after the connection-name colon
// has been stripped, so input is the part after `:`):
//
//	"ipsShield1: #469, ESTABLISHED, IKEv2, ..."   →  trimmed to " #469, ESTABLISHED, ..."
//	"ipsShield1: #1041, ESTABLISHED, IKEv2, ..."  →  "1041"
//
// Returns "" when the format doesn't match — the phantom-cleanup path treats
// empty as "can't surgically target" and skips the SA.
func parseIKEUniqueIDFromHeader(trimmed string) string {
	// Find the "#" marker after the connection-name colon
	hash := strings.Index(trimmed, "#")
	if hash < 0 {
		return ""
	}
	rest := trimmed[hash+1:]
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	if end == 0 {
		return ""
	}
	return rest[:end]
}

// parseChildSABytesField parses the byte count from a child SA `in  X, NNN bytes, ...` line.
// Example input (already trimmed):
//
//	"in  c107b80f,    922 bytes,     6 packets,  4615s ago"
//
// Returns the integer immediately preceding the literal "bytes". Returns
// (0, false) when the format doesn't match.
func parseChildSABytesField(trimmed string) (uint64, bool) {
	// Look for the literal "bytes" and walk backwards to find the number.
	idx := strings.Index(trimmed, " bytes")
	if idx <= 0 {
		return 0, false
	}
	// Walk left over digits.
	end := idx
	start := end
	for start > 0 && trimmed[start-1] >= '0' && trimmed[start-1] <= '9' {
		start--
	}
	if start == end {
		return 0, false
	}
	var n uint64
	for i := start; i < end; i++ {
		n = n*10 + uint64(trimmed[i]-'0')
	}
	return n, true
}

// terminateIKESAByUniqueID surgically terminates a single IKE_SA by its
// strongSwan unique ID, leaving other SAs of the same connection-name
// untouched. Used by the phantom-cleanup path so killing one zombie client
// doesn't drop other healthy clients sharing the interface.
//
// Calls `swanctl --terminate --ike-id <id> --force`. Treats
// "no matching SAs to terminate found" as success — the goal is "this SA
// is gone", and if it's already gone we got there.
func terminateIKESAByUniqueID(uniqueID string) error {
	if uniqueID == "" {
		return fmt.Errorf("terminateIKESAByUniqueID: empty uniqueID")
	}
	// Validate: the unique ID must be a positive integer. swanctl will
	// reject non-numeric input but be defensive about what we hand to it.
	for _, r := range uniqueID {
		if r < '0' || r > '9' {
			return fmt.Errorf("terminateIKESAByUniqueID: non-numeric uniqueID %q", uniqueID)
		}
	}
	cmd := execCommand("swanctl", "--terminate", "--ike-id", uniqueID, "--force") // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		out := string(output)
		if strings.Contains(out, "no matching SAs to terminate found") {
			return nil
		}
		return fmt.Errorf("swanctl --terminate --ike-id %s failed: %v - %s", uniqueID, err, out)
	}
	return nil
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
