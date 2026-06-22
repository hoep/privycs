package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// WireGuardPeerData represents peer data from wg show dump
type WireGuardPeerData struct {
	PublicKey     string
	Endpoint      string
	AllowedIPs    string
	HandshakeTime int64
	RxBytes       uint64
	TxBytes       uint64
	IsActive      bool
	LatencyMs     float64
}

// WireGuardInterfaceData represents interface data from wg show dump
type WireGuardInterfaceData struct {
	Name  string
	Peers []WireGuardPeerData
}

// WireGuardData caches all WireGuard data from single wg show all dump call
type WireGuardData struct {
	Interfaces []WireGuardInterfaceData
	Timestamp  time.Time
}

// VPNPeerMetric represents VPN peer metrics
type VPNPeerMetric struct {
	InterfaceName string    `json:"interface_name"`
	PeerPublicKey string    `json:"peer_public_key"`
	PeerEndpoint  string    `json:"peer_endpoint"`
	AllowedIPs    string    `json:"allowed_ips"`
	Status        string    `json:"status"`
	BytesReceived uint64    `json:"bytes_received"`
	BytesSent     uint64    `json:"bytes_sent"`
	LastHandshake time.Time `json:"last_handshake"`
	HandshakeAgo  string    `json:"handshake_ago"`
	LatencyMs     float64   `json:"latency_ms"`
	IsActive      bool      `json:"is_active"`
}

// VPNInterfaceMetric represents VPN interface metrics with peer counts
type VPNInterfaceMetric struct {
	InterfaceName     string          `json:"interface_name"`
	InterfaceType     string          `json:"interface_type"`
	Status            string          `json:"status"`
	ConnectedPeers    int             `json:"connected_peers"`
	TotalPeers        int             `json:"total_peers"`
	BytesReceived     uint64          `json:"bytes_received"`
	BytesSent         uint64          `json:"bytes_sent"`
	LastHandshake     time.Time       `json:"last_handshake"`
	ThroughputMbps    float64         `json:"throughput_mbps"`
	LatencyMs         float64         `json:"latency_ms"`
	PacketLossPercent float64         `json:"packet_loss_percent"`
	Peers             []VPNPeerMetric `json:"peers"`
}

// updateWireGuardCache updates cached WireGuard data using single wg show all dump call.
//
// As of v0.8.4.5 also runs `awg show all dump` to include AmneziaWG interfaces.
// `wg` and `awg` use separate netlink families so each tool is blind to the
// other variant — without the second dump, AWG interfaces would be silently
// missing from all VPN metrics, peer counters, handshake monitoring, and
// bandwidth statistics.
func (c *WSMetricsCollector) updateWireGuardCache() {
	// Cache data for 1 second to avoid multiple calls per collection cycle
	if c.cachedWgData != nil && time.Since(c.lastWgUpdate) < time.Second {
		return
	}

	// WG dump (root namespace)
	wgCmd := execCommand("wg", "show", "all", "dump")
	wgOutput, wgErr := wgCmd.Output()
	if wgErr != nil {
		wgOutput = []byte{}
	}

	// AWG dump (root namespace) — same output format, separate netlink family.
	// Silent on systems without AWG installed; that's expected.
	awgCmd := execCommand("awg", "show", "all", "dump")
	awgOutput, _ := awgCmd.Output() // ignore error: missing awg binary is normal

	output := wgOutput
	if len(awgOutput) > 0 {
		if len(output) > 0 {
			output = append(output, '\n')
		}
		output = append(output, awgOutput...)
	}

	// Also collect from network namespaces (overlay peer interfaces)
	nsOutput := c.collectNamespaceWireGuardDump()
	if nsOutput != "" {
		output = append(output, []byte("\n"+nsOutput)...)
	}

	if len(output) == 0 {
		// Don't overwrite existing cache with empty data — keeps previous valid state
		// This prevents total_peers=0 flicker when wg show temporarily fails
		if c.cachedWgData == nil {
			c.cachedWgData = &WireGuardData{Interfaces: []WireGuardInterfaceData{}, Timestamp: time.Now()}
		}
		c.lastWgUpdate = time.Now()
		return
	}

	c.cachedWgData = c.parseWireGuardDump(string(output))
	c.lastWgUpdate = time.Now()
}

// collectNamespaceWireGuardDump collects WireGuard dump data from all ns-* namespaces
// Interface names are tagged with namespace: "AT-VIE-001@ns-AT-VIE-001" for gateway identification
// Uses parallel execution for performance with many namespaces
func (c *WSMetricsCollector) collectNamespaceWireGuardDump() string {
	// Get list of network namespaces (execCommand adds sudo)
	cmd := execCommand("ip", "netns", "list")
	nsOutput, err := cmd.Output()
	if err != nil || len(strings.TrimSpace(string(nsOutput))) == 0 {
		return ""
	}

	// Parse namespaces - format: "ns-AT-VIE-001 (id: 1)"
	lines := strings.Split(string(nsOutput), "\n")
	var namespaces []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Extract namespace name (before space or end of line)
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		nsName := fields[0]

		// Only process ns-* namespaces (overlay peer namespaces)
		if !strings.HasPrefix(nsName, "ns-") {
			continue
		}
		namespaces = append(namespaces, nsName)
	}

	if len(namespaces) == 0 {
		return ""
	}

	// OPTIMIZATION: Use ONE sudo call with a shell loop for ALL namespaces
	// instead of 124 individual sudo+ip+netns+exec+wg process spawns.
	// This reduces process spawns from ~500/cycle to ~5/cycle.

	// Build shell script: for each namespace, print "NS:nsname" header then wg dump
	// Validate all namespace names first to prevent shell injection
	var script strings.Builder
	for _, ns := range namespaces {
		if err := validateShellIdentifier(ns); err != nil {
			logger.Warning("Skipping invalid namespace name %q: %v", ns, err)
			continue
		}
		// Per namespace: dump both wg AND awg interfaces. Either may be empty;
		// both blind to the other variant, so we need to ask each tool.
		script.WriteString(fmt.Sprintf(
			`echo "NS:%s";ip netns exec %s wg show all dump 2>/dev/null;ip netns exec %s awg show all dump 2>/dev/null;`,
			ns, ns, ns,
		))
	}

	batchCmd := execCommand("bash", "-c", script.String())
	batchOutput, batchErr := batchCmd.Output()
	if batchErr != nil {
		logger.Warning("Batch namespace wg show failed, falling back to individual: %v", batchErr)
		return c.collectNamespaceWireGuardDumpFallback(namespaces)
	}

	// Parse output: sections separated by "NS:nsname" headers
	var allOutput strings.Builder
	currentNS := ""
	for _, line := range strings.Split(string(batchOutput), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "NS:") {
			currentNS = line[3:]
			continue
		}
		if currentNS == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		// Tag the interface name with namespace
		fields[0] = fields[0] + "@" + currentNS
		allOutput.WriteString(strings.Join(fields, "\t"))
		allOutput.WriteString("\n")
	}

	return allOutput.String()
}

// collectNamespaceWireGuardDumpFallback uses the original per-namespace approach
func (c *WSMetricsCollector) collectNamespaceWireGuardDumpFallback(namespaces []string) string {
	type nsResult struct {
		output string
	}

	resultChan := make(chan nsResult, len(namespaces))
	semaphore := make(chan struct{}, 50)

	var wg sync.WaitGroup
	for _, nsName := range namespaces {
		wg.Add(1)
		go func(ns string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// Collect both WG and AWG dumps from this namespace; either may be empty.
			nsCmd := execCommand("ip", "netns", "exec", ns, "wg", "show", "all", "dump")
			wgOut, _ := nsCmd.Output()
			nsAwgCmd := execCommand("ip", "netns", "exec", ns, "awg", "show", "all", "dump")
			awgOut, _ := nsAwgCmd.Output()
			combined := append([]byte{}, wgOut...)
			if len(awgOut) > 0 {
				if len(combined) > 0 && combined[len(combined)-1] != '\n' {
					combined = append(combined, '\n')
				}
				combined = append(combined, awgOut...)
			}
			if len(strings.TrimSpace(string(combined))) == 0 {
				return
			}

			var taggedOutput strings.Builder
			for _, outputLine := range strings.Split(string(combined), "\n") {
				outputLine = strings.TrimSpace(outputLine)
				if outputLine == "" {
					continue
				}
				outputFields := strings.Fields(outputLine)
				if len(outputFields) < 2 {
					continue
				}
				outputFields[0] = outputFields[0] + "@" + ns
				taggedOutput.WriteString(strings.Join(outputFields, "\t"))
				taggedOutput.WriteString("\n")
			}
			if taggedOutput.Len() > 0 {
				resultChan <- nsResult{output: taggedOutput.String()}
			}
		}(nsName)
	}

	go func() { wg.Wait(); close(resultChan) }()

	var allOutput strings.Builder
	for result := range resultChan {
		allOutput.WriteString(result.output)
	}
	return allOutput.String()
}

// parseWireGuardDump parses `wg show all dump` AND `awg show all dump` output
// into structured data. Both tools share the same line-oriented format with
// per-line tab-separated fields. They differ in interface header column count:
//
//	WG interface header:   iface privkey pubkey listenport fwmark            (5 fields)
//	AWG interface header:  iface privkey pubkey listenport jc jmin jmax s1   (22 fields)
//	                       s2 s3 s4 h1 h2 h3 h4 i1 i2 i3 i4 i5 fwmark
//	Peer line:             iface pubkey psk endpoint allowedips handshake    (9 fields)
//	                       rx tx keepalive
//
// We identify lines by column count: exactly 9 fields = peer, otherwise =
// interface header (registered but no peer data parsed).
func (c *WSMetricsCollector) parseWireGuardDump(output string) *WireGuardData {
	lines := strings.Split(output, "\n")
	interfaceMap := make(map[string]*WireGuardInterfaceData)

	// Helper: ensure interface entry exists in the map.
	ensureInterface := func(name string) {
		if _, exists := interfaceMap[name]; !exists {
			interfaceMap[name] = &WireGuardInterfaceData{
				Name:  name,
				Peers: []WireGuardPeerData{},
			}
		}
	}

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		interfaceName := fields[0]

		// Interface header line: 5 fields (WG) or 22 fields (AWG). Register the
		// interface so it shows up in metrics even with zero peers, but do not
		// parse as a peer (column meanings differ — would produce garbage).
		if len(fields) != 9 {
			ensureInterface(interfaceName)
			continue
		}

		// Peer line. Defensive: skip if first two fields are identical (legacy
		// safety; should not happen in real dumps).
		peerKey := fields[1]
		if interfaceName == peerKey {
			continue
		}

		ensureInterface(interfaceName)

		peer := WireGuardPeerData{
			PublicKey:  peerKey,
			Endpoint:   fields[3],
			AllowedIPs: fields[4],
		}

		// Parse handshake timestamp
		var handshakeTime time.Time
		if handshakeStr := fields[5]; handshakeStr != "0" {
			if handshakeUnix, err := strconv.ParseInt(handshakeStr, 10, 64); err == nil {
				peer.HandshakeTime = handshakeUnix
				handshakeTime = time.Unix(handshakeUnix, 0)
			}
		}

		// Parse transfer bytes
		peer.RxBytes, _ = strconv.ParseUint(fields[6], 10, 64)
		peer.TxBytes, _ = strconv.ParseUint(fields[7], 10, 64)

		// Connection state: RX-counter-primary with hysteresis, NOT a bare
		// handshake-age threshold (which flaps). See peer_connection_tracker.go.
		peer.IsActive = peerConnTracker.evaluatePeerConnected(
			interfaceName+"|"+peerKey, peer.RxBytes, handshakeTime, time.Now())

		interfaceMap[interfaceName].Peers = append(interfaceMap[interfaceName].Peers, peer)
	}

	// Convert map to slice
	var interfaces []WireGuardInterfaceData
	for _, iface := range interfaceMap {
		interfaces = append(interfaces, *iface)
	}

	return &WireGuardData{
		Interfaces: interfaces,
		Timestamp:  time.Now(),
	}
}

// collectVPNInterfaceMetricsFromCache creates VPN metrics from cached WireGuard data
// Optimized: Collects all latency measurements in a single batch, then processes interfaces in parallel
func (c *WSMetricsCollector) collectVPNInterfaceMetricsFromCache(ctx context.Context) []*VPNInterfaceMetric {
	if c.cachedWgData == nil {
		return nil
	}

	// Phase 1: Collect all latency measurements in a single parallel batch
	latencyMap := c.collectAllLatenciesBatch(c.cachedWgData.Interfaces)

	// Phase 2: Process interfaces in parallel using the pre-collected latency data
	metrics := make([]*VPNInterfaceMetric, len(c.cachedWgData.Interfaces))
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 20) // Limit concurrent processing

	for i, iface := range c.cachedWgData.Interfaces {
		wg.Add(1)
		go func(idx int, ifaceData WireGuardInterfaceData) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			metrics[idx] = c.createInterfaceMetricFromCacheWithLatency(ifaceData, latencyMap)
		}(i, iface)
	}

	wg.Wait()

	// Filter out nil entries
	var result []*VPNInterfaceMetric
	for _, m := range metrics {
		if m != nil {
			result = append(result, m)
		}
	}

	return result
}

// LatencyKey uniquely identifies a peer for latency lookup
type LatencyKey struct {
	InterfaceName string
	PeerIndex     int
}

// collectAllLatenciesBatch collects all latency measurements in a single parallel batch
// This avoids the per-interface 3-second timeout by doing all pings at once
func (c *WSMetricsCollector) collectAllLatenciesBatch(interfaces []WireGuardInterfaceData) map[LatencyKey]float64 {
	type latencyJob struct {
		key       LatencyKey
		namespace string // For namespace interfaces
		allowedIP string // For regular peers
		endpoint  string // For regular peers
		isNS      bool   // Whether this is a namespace ping
	}

	// Collect all jobs
	var jobs []latencyJob
	for _, iface := range interfaces {
		for peerIdx, peer := range iface.Peers {
			if !peer.IsActive || peer.AllowedIPs == "" || peer.AllowedIPs == "(none)" {
				continue
			}

			key := LatencyKey{InterfaceName: iface.Name, PeerIndex: peerIdx}

			// Check if this is a namespace interface (format: IF@ns-NAME)
			if strings.Contains(iface.Name, "@ns-") {
				parts := strings.SplitN(iface.Name, "@", 2)
				if len(parts) == 2 {
					jobs = append(jobs, latencyJob{
						key:       key,
						namespace: parts[1],
						isNS:      true,
					})
					continue
				}
			}

			// Regular peer - ping endpoint
			jobs = append(jobs, latencyJob{
				key:       key,
				allowedIP: peer.AllowedIPs,
				endpoint:  peer.Endpoint,
				isNS:      false,
			})
		}
	}

	if len(jobs) == 0 {
		return make(map[LatencyKey]float64)
	}

	// Execute all pings in parallel with single global timeout
	results := make(map[LatencyKey]float64)
	resultsMu := sync.Mutex{}
	resultChan := make(chan struct {
		key     LatencyKey
		latency float64
	}, len(jobs))

	semaphore := make(chan struct{}, 30) // Allow more concurrent pings
	var wg sync.WaitGroup

	for _, job := range jobs {
		wg.Add(1)
		go func(j latencyJob) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			var latency float64
			if j.isNS {
				latency = c.collectNamespaceLatency(j.namespace)
			} else {
				latency = c.collectPeerLatencyWithEndpoint(j.allowedIP, j.endpoint)
			}

			if latency > 0 {
				resultChan <- struct {
					key     LatencyKey
					latency float64
				}{key: j.key, latency: latency}
			}
		}(job)
	}

	// Wait with global timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	// Global 1-second timeout for ALL pings combined
	// With 30 parallel workers and 800ms individual timeouts, this should capture most results
	timeout := time.After(1 * time.Second)

	// Collect results until done or timeout
collectLoop:
	for {
		select {
		case result := <-resultChan:
			resultsMu.Lock()
			results[result.key] = result.latency
			resultsMu.Unlock()
		case <-done:
			// Drain remaining results
			close(resultChan)
			for result := range resultChan {
				resultsMu.Lock()
				results[result.key] = result.latency
				resultsMu.Unlock()
			}
			break collectLoop
		case <-timeout:
			break collectLoop
		}
	}

	return results
}

// createInterfaceMetricFromCacheWithLatency creates interface metrics using pre-collected latency data
func (c *WSMetricsCollector) createInterfaceMetricFromCacheWithLatency(iface WireGuardInterfaceData, latencyMap map[LatencyKey]float64) *VPNInterfaceMetric {
	totalPeers := len(iface.Peers)
	activePeers := 0
	var totalRxBytes, totalTxBytes uint64
	var lastHandshake time.Time
	var totalLatency float64
	var latencyCount int

	// Convert cached peers to VPNPeerMetric format
	peers := make([]VPNPeerMetric, 0, len(iface.Peers))

	for peerIdx, cachedPeer := range iface.Peers {
		peer := VPNPeerMetric{
			InterfaceName: iface.Name,
			PeerPublicKey: cachedPeer.PublicKey,
			PeerEndpoint:  cachedPeer.Endpoint,
			AllowedIPs:    cachedPeer.AllowedIPs,
			BytesReceived: cachedPeer.RxBytes,
			BytesSent:     cachedPeer.TxBytes,
			IsActive:      cachedPeer.IsActive,
		}

		if cachedPeer.HandshakeTime > 0 {
			peer.LastHandshake = time.Unix(cachedPeer.HandshakeTime, 0)
			peer.HandshakeAgo = c.formatHandshakeAgo(peer.LastHandshake)
		}

		if peer.IsActive {
			peer.Status = "active"
			activePeers++

			// Use pre-collected latency from batch
			key := LatencyKey{InterfaceName: iface.Name, PeerIndex: peerIdx}
			if latency, ok := latencyMap[key]; ok && latency > 0 {
				peer.LatencyMs = latency
				totalLatency += latency
				latencyCount++
			}
		} else {
			peer.Status = "inactive"
		}

		totalRxBytes += peer.BytesReceived
		totalTxBytes += peer.BytesSent
		if peer.LastHandshake.After(lastHandshake) {
			lastHandshake = peer.LastHandshake
		}

		peers = append(peers, peer)
	}

	// Get real traffic data from /proc/net/dev for this interface
	interfaceTrafficRx, interfaceTrafficTx := c.getInterfaceTrafficBytes(iface.Name)

	// Use interface traffic if peer traffic is minimal
	if totalRxBytes < interfaceTrafficRx || totalTxBytes < interfaceTrafficTx {
		totalRxBytes = interfaceTrafficRx
		totalTxBytes = interfaceTrafficTx
	}

	// Calculate average latency
	avgLatency := 0.0
	if latencyCount > 0 {
		avgLatency = totalLatency / float64(latencyCount)
	}

	// Calculate packet loss for this specific interface
	interfacePacketLoss := c.getInterfacePacketLoss(iface.Name)

	return &VPNInterfaceMetric{
		InterfaceName:     iface.Name,
		InterfaceType:     "wireguard",
		Status:            "active",
		ConnectedPeers:    activePeers,
		TotalPeers:        totalPeers,
		BytesReceived:     totalRxBytes,
		BytesSent:         totalTxBytes,
		LastHandshake:     lastHandshake,
		ThroughputMbps:    0.0,
		LatencyMs:         avgLatency,
		PacketLossPercent: interfacePacketLoss,
		Peers:             peers,
	}
}

// createInterfaceMetricFromCache creates interface metrics from cached data
func (c *WSMetricsCollector) createInterfaceMetricFromCache(iface WireGuardInterfaceData) *VPNInterfaceMetric {
	totalPeers := len(iface.Peers)
	activePeers := 0
	var totalRxBytes, totalTxBytes uint64
	var lastHandshake time.Time
	var totalLatency float64
	var latencyCount int

	// Convert cached peers to VPNPeerMetric format
	peers := make([]VPNPeerMetric, 0, len(iface.Peers))

	// Collect latency measurements in parallel for all active peers
	type latencyResult struct {
		index   int
		latency float64
	}
	latencyChan := make(chan latencyResult, len(iface.Peers))
	activeCount := 0

	for i, cachedPeer := range iface.Peers {
		peer := VPNPeerMetric{
			InterfaceName: iface.Name,
			PeerPublicKey: cachedPeer.PublicKey,
			PeerEndpoint:  cachedPeer.Endpoint,
			AllowedIPs:    cachedPeer.AllowedIPs,
			BytesReceived: cachedPeer.RxBytes,
			BytesSent:     cachedPeer.TxBytes,
			LatencyMs:     cachedPeer.LatencyMs,
			IsActive:      cachedPeer.IsActive,
		}

		if cachedPeer.HandshakeTime > 0 {
			peer.LastHandshake = time.Unix(cachedPeer.HandshakeTime, 0)
			peer.HandshakeAgo = c.formatHandshakeAgo(peer.LastHandshake)
		}

		if peer.IsActive {
			peer.Status = "active"
			activePeers++
			// Launch parallel latency collection for active peers
			if peer.AllowedIPs != "" && peer.AllowedIPs != "(none)" {
				activeCount++
				// Check if this is a namespace interface (format: IF@ns-NAME)
				if strings.Contains(iface.Name, "@ns-") {
					// For namespace interfaces (VPN exit points), ping from inside the namespace
					parts := strings.SplitN(iface.Name, "@", 2)
					if len(parts) == 2 {
						nsName := parts[1] // e.g., "ns-AT-VIE-001"
						go func(idx int, namespace string) {
							latency := c.collectNamespaceLatency(namespace)
							latencyChan <- latencyResult{index: idx, latency: latency}
						}(i, nsName)
					} else {
						// Fallback to endpoint ping
						go func(idx int, allowedIPs, endpoint string) {
							latency := c.collectPeerLatencyWithEndpoint(allowedIPs, endpoint)
							latencyChan <- latencyResult{index: idx, latency: latency}
						}(i, peer.AllowedIPs, peer.PeerEndpoint)
					}
				} else {
					// For regular peers, ping the endpoint
					go func(idx int, allowedIPs, endpoint string) {
						latency := c.collectPeerLatencyWithEndpoint(allowedIPs, endpoint)
						latencyChan <- latencyResult{index: idx, latency: latency}
					}(i, peer.AllowedIPs, peer.PeerEndpoint)
				}
			}
		} else {
			peer.Status = "inactive"
		}

		totalRxBytes += peer.BytesReceived
		totalTxBytes += peer.BytesSent
		if peer.LastHandshake.After(lastHandshake) {
			lastHandshake = peer.LastHandshake
		}

		peers = append(peers, peer)
	}

	// Collect all latency results with timeout
	latencyMap := make(map[int]float64)
	timeout := time.After(3 * time.Second) // Max 3s total wait for all parallel pings through VPN tunnel
	for i := 0; i < activeCount; i++ {
		select {
		case result := <-latencyChan:
			latencyMap[result.index] = result.latency
		case <-timeout:
			// Timeout - use whatever results we got
			break
		}
	}

	// Apply latency results to peers
	for idx, latency := range latencyMap {
		if idx < len(peers) && latency > 0 {
			peers[idx].LatencyMs = latency
			totalLatency += latency
			latencyCount++
		}
	}

	// Get real traffic data from /proc/net/dev for this interface
	interfaceTrafficRx, interfaceTrafficTx := c.getInterfaceTrafficBytes(iface.Name)

	// Use interface traffic if peer traffic is minimal
	if totalRxBytes < interfaceTrafficRx || totalTxBytes < interfaceTrafficTx {
		totalRxBytes = interfaceTrafficRx
		totalTxBytes = interfaceTrafficTx
	}

	// Calculate average latency
	avgLatency := 0.0
	if latencyCount > 0 {
		avgLatency = totalLatency / float64(latencyCount)
	}

	// Calculate packet loss for this specific interface
	interfacePacketLoss := c.getInterfacePacketLoss(iface.Name)

	return &VPNInterfaceMetric{
		InterfaceName:     iface.Name,
		InterfaceType:     "wireguard",
		Status:            "active",
		ConnectedPeers:    activePeers,
		TotalPeers:        totalPeers,
		BytesReceived:     totalRxBytes,
		BytesSent:         totalTxBytes,
		LastHandshake:     lastHandshake,
		ThroughputMbps:    0.0,
		LatencyMs:         avgLatency,
		PacketLossPercent: interfacePacketLoss,
		Peers:             peers,
	}
}

// formatHandshakeAgo formats time since handshake
func (c *WSMetricsCollector) formatHandshakeAgo(handshakeTime time.Time) string {
	if handshakeTime.IsZero() {
		return "never"
	}
	duration := time.Since(handshakeTime)
	if duration < time.Minute {
		return fmt.Sprintf("%d seconds ago", int(duration.Seconds()))
	} else if duration < time.Hour {
		return fmt.Sprintf("%d minutes ago", int(duration.Minutes()))
	} else if duration < 24*time.Hour {
		return fmt.Sprintf("%d hours ago", int(duration.Hours()))
	}
	return fmt.Sprintf("%d days ago", int(duration.Hours()/24))
}
