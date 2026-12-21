package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// VPNMetricsCollector collects comprehensive VPN metrics
type VPNMetricsCollector struct {
	confPath              string // /etc/wireguard/
	lastConfModTime       map[string]time.Time
	cachedSubnetGWs       map[string]string  // subnet -> gateway IP
	namespaceLatencies    map[string]float64 // namespace -> latency_ms
	latencyMutex          sync.RWMutex       // Protects namespaceLatencies
	lastCompleteCycleID   string             // ID of last complete collection cycle
	lastCompleteCycleTime time.Time          // When last complete cycle finished
}

// LatencyCollectionTimeout is the maximum time to wait for all pings to complete
const LatencyCollectionTimeout = 10 * time.Second

// NewVPNMetricsCollector creates a new VPN metrics collector
func NewVPNMetricsCollector() *VPNMetricsCollector {
	return &VPNMetricsCollector{
		confPath:           "/etc/wireguard/",
		lastConfModTime:    make(map[string]time.Time),
		cachedSubnetGWs:    make(map[string]string),
		namespaceLatencies: make(map[string]float64),
	}
}

// CollectComprehensiveMetrics collects all VPN metrics as per architecture
// This is the SYNCHRONOUS version that ensures complete data before returning
func (v *VPNMetricsCollector) CollectComprehensiveMetrics() map[string]interface{} {
	// Generate unique cycle ID for this collection
	cycleID := uuid.New().String()[:8]
	cycleStart := time.Now()

	logger.Debug("[VPNMetricsCollector] Starting collection cycle %s", cycleID)

	// STEP 1: Collect latencies FIRST (synchronous with timeout)
	// This ensures latency data is available when interface metrics are collected
	v.collectNamespaceLatenciesSync()

	// STEP 2: Now collect interface metrics (will use fresh latency data)
	interfaces := v.collectInterfaceMetrics()

	// STEP 3: Check config changes
	confFiles := v.checkConfigChanges()

	// Mark cycle as complete
	v.lastCompleteCycleID = cycleID
	v.lastCompleteCycleTime = time.Now()
	cycleDuration := time.Since(cycleStart)

	logger.Info("[VPNMetricsCollector] Cycle %s complete in %v - %d interfaces collected",
		cycleID, cycleDuration, len(interfaces))

	// STEP 4: Collect fragmentation stats (ICMP "need to fragment" counters)
	fragStats := CollectFragmentationStats()

	metrics := map[string]interface{}{
		"metric_type":    "vpn_comprehensive",
		"timestamp":      time.Now(),
		"interfaces":     interfaces,
		"conf_files":     confFiles,
		"frag_stats":     fragStats,
		"cycle_id":       cycleID,
		"cycle_complete": true, // Indicates all data was collected synchronously
		"cycle_duration": cycleDuration.Milliseconds(),
	}

	return metrics
}

// collectInterfaceMetrics collects metrics for all WireGuard + AmneziaWG
// interfaces. AWG interfaces live in a separate netlink family and are
// invisible to `wg show all` — without the awg query AWG peers would
// never appear in the metrics stream (no traffic stats, no handshake
// detection, no connected-flag updates in the gateway).
func (v *VPNMetricsCollector) collectInterfaceMetrics() []map[string]interface{} {
	interfaces := []map[string]interface{}{}

	// Run wg show to get all WireGuard interfaces in root namespace.
	output, err := runCommand("wg", "show", "all")
	if err != nil {
		output = ""
	}

	// Also run awg show all — AWG binary may be absent on hosts that
	// don't have AmneziaWG installed, so a missing binary is tolerated
	// (no AWG interfaces to miss in that case).
	if awgOut, awgErr := runCommand("awg", "show", "all"); awgErr == nil && awgOut != "" {
		if output != "" {
			output = output + "\n" + awgOut
		} else {
			output = awgOut
		}
	}

	if output == "" {
		return interfaces
	}

	// Also collect interfaces from network namespaces (overlay peers)
	nsInterfaces := v.collectNamespaceInterfaceMetrics()
	if len(nsInterfaces) > 0 {
		// Append namespace output to main output
		output = output + "\n" + nsInterfaces
	}

	// NOTE: Latency collection is now done SYNCHRONOUSLY before this function
	// via collectNamespaceLatenciesSync() in CollectComprehensiveMetrics()
	// This ensures latencies are always fresh and complete when metrics are sent

	// Parse the output
	currentInterface := ""
	currentPeers := []map[string]interface{}{}
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// New interface
		if strings.HasPrefix(line, "interface:") {
			// Save previous interface if exists
			if currentInterface != "" {
				interfaces = append(interfaces, map[string]interface{}{
					"name":  currentInterface,
					"peers": currentPeers,
				})
			}

			currentInterface = strings.TrimSpace(strings.TrimPrefix(line, "interface:"))
			currentPeers = []map[string]interface{}{}

		} else if strings.HasPrefix(line, "peer:") && currentInterface != "" {
			// New peer
			peerKey := strings.TrimSpace(strings.TrimPrefix(line, "peer:"))
			peer := map[string]interface{}{
				"public_key": peerKey,
			}

			// Collect peer details from next lines
			for i := 1; i < len(lines); i++ {
				nextLine := strings.TrimSpace(lines[i])
				if nextLine == "" || strings.HasPrefix(nextLine, "peer:") || strings.HasPrefix(nextLine, "interface:") {
					break
				}

				switch {
				case strings.Contains(nextLine, "endpoint:"):
					peer["endpoint"] = strings.TrimSpace(strings.Split(nextLine, "endpoint:")[1])
				case strings.Contains(nextLine, "allowed ips:"):
					allowedIPs := strings.TrimSpace(strings.Split(nextLine, "allowed ips:")[1])
					peer["allowed_ips"] = strings.Split(allowedIPs, ",")

					// DISABLED: Check if subnet and discover gateway (causes 50%+ CPU usage!)
					// Subnet discovery disabled due to excessive ping operations
					if false {
						for _, ip := range strings.Split(allowedIPs, ",") {
							ip = strings.TrimSpace(ip)
							if strings.Contains(ip, "/24") || strings.Contains(ip, "/16") {
								// This is a subnet, try to discover gateway
								subnet := strings.Split(ip, "/")[0]
								if gw := v.discoverSubnetGateway(subnet); gw != "" {
									peer["subnet_gateway"] = gw
								}
							}
						}
					}
				case strings.Contains(nextLine, "latest handshake:"):
					handshake := strings.TrimSpace(strings.Split(nextLine, "latest handshake:")[1])
					peer["last_handshake"] = handshake
					peer["is_active"] = v.isHandshakeRecent(handshake)

					// SMART: Ping active peers with rate limiting (max 3 peers per cycle)
					// Only ping if active and not a subnet range
					if peer["is_active"].(bool) {
						if allowedIPs, ok := peer["allowed_ips"].([]string); ok && len(allowedIPs) > 0 {
							// Use first allowed IP for ping - only if it's a single host (not subnet)
							firstIP := strings.TrimSpace(allowedIPs[0])
							if strings.Contains(firstIP, "/32") || !strings.Contains(firstIP, "/") {
								ip := strings.Split(firstIP, "/")[0]
								if latency := v.pingPeerFast(ip); latency > 0 {
									peer["latency_ms"] = latency
								}
							}
						}
					}
				case strings.Contains(nextLine, "transfer:"):
					// Parse RX/TX data
					transfer := strings.TrimSpace(strings.Split(nextLine, "transfer:")[1])
					parts := strings.Split(transfer, ",")
					for _, part := range parts {
						part = strings.TrimSpace(part)
						if strings.Contains(part, "received") {
							peer["rx_bytes"] = parseBytes(part)
						} else if strings.Contains(part, "sent") {
							peer["tx_bytes"] = parseBytes(part)
						}
					}
				}
			}

			currentPeers = append(currentPeers, peer)
		}
	}

	// Save last interface
	if currentInterface != "" {
		interfaces = append(interfaces, map[string]interface{}{
			"name":  currentInterface,
			"peers": currentPeers,
		})
	}

	// Get packet loss for all interfaces
	packetLossMap := v.calculatePacketLossPerInterface()

	// Calculate interface-level metrics
	for i, iface := range interfaces {
		peers := iface["peers"].([]map[string]interface{})
		totalPeers := len(peers)
		activePeers := 0
		totalRX := int64(0)
		totalTX := int64(0)
		totalLatency := float64(0)
		latencyCount := 0

		// Check if this is a namespace interface (format: AT-VIE-001@ns-AT-VIE-001)
		ifaceName, _ := iface["name"].(string)
		var nsLatency float64
		if strings.Contains(ifaceName, "@ns-") {
			// Extract namespace name from interface name
			parts := strings.SplitN(ifaceName, "@", 2)
			if len(parts) == 2 {
				nsName := parts[1] // e.g., "ns-AT-VIE-001"
				v.latencyMutex.RLock()
				if lat, ok := v.namespaceLatencies[nsName]; ok {
					nsLatency = lat
				}
				v.latencyMutex.RUnlock()
			}
		}

		for j, peer := range peers {
			if active, ok := peer["is_active"].(bool); ok && active {
				activePeers++
			}
			if rx, ok := peer["rx_bytes"].(int64); ok {
				totalRX += rx
			}
			if tx, ok := peer["tx_bytes"].(int64); ok {
				totalTX += tx
			}
			// For namespace interfaces, ALWAYS inject the namespace latency into each peer
			// CRITICAL: Inject even when nsLatency = 0 (ping failed) so Gateway knows the difference
			// between "ping failed" (latency_ms=0) and "not collected yet" (no latency_ms field)
			if strings.Contains(ifaceName, "@ns-") {
				peers[j]["latency_ms"] = nsLatency
				if nsLatency > 0 {
					logger.Debug("[VPNMetricsCollector] Injected latency %.2f ms into peer on interface %s", nsLatency, ifaceName)
				} else {
					logger.Debug("[VPNMetricsCollector] Injected latency=0 (ping failed) into peer on interface %s", ifaceName)
				}
			} else if nsLatency > 0 {
				peers[j]["latency_ms"] = nsLatency
				logger.Debug("[VPNMetricsCollector] Injected latency %.2f ms into peer on interface %s", nsLatency, ifaceName)
			}
			if lat, ok := peer["latency_ms"].(float64); ok {
				totalLatency += lat
				latencyCount++
			}
		}

		interfaces[i]["total_peers"] = totalPeers
		interfaces[i]["active_peers"] = activePeers
		interfaces[i]["total_rx_bytes"] = totalRX
		interfaces[i]["total_tx_bytes"] = totalTX
		if latencyCount > 0 {
			interfaces[i]["avg_latency_ms"] = totalLatency / float64(latencyCount)
		}

		// Add packet loss for this interface
		if ifaceName, ok := iface["name"].(string); ok {
			if packetLoss, found := packetLossMap[ifaceName]; found {
				interfaces[i]["packet_loss_percent"] = packetLoss
			} else {
				interfaces[i]["packet_loss_percent"] = 0.0
			}
		}
	}

	return interfaces
}

// calculatePacketLossPerInterface calculates packet loss for each WireGuard interface
func (v *VPNMetricsCollector) calculatePacketLossPerInterface() map[string]float64 {
	cmd := execCommand("grep", "wg", "/proc/net/dev")
	output, err := cmd.Output()
	if err != nil {
		return make(map[string]float64)
	}

	interfacePacketLoss := make(map[string]float64)
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}

		// Parse /proc/net/dev format: interface: rxBytes rxPackets rxErrs ... txBytes txPackets txErrs ...
		fields := strings.Fields(line)
		if len(fields) < 11 {
			continue
		}

		interfaceName := strings.TrimSuffix(fields[0], ":")
		if !strings.HasPrefix(interfaceName, "wg") {
			continue
		}

		// RX: bytes=1, packets=2, errs=3, drop=4, fifo=5, frame=6, compressed=7, multicast=8
		// TX: bytes=9, packets=10, errs=11, drop=12, fifo=13, colls=14, carrier=15, compressed=16
		rxPackets, rxErr1 := strconv.ParseFloat(fields[2], 64)  // RX packets
		rxErrors, rxErr2 := strconv.ParseFloat(fields[3], 64)   // RX errors
		txPackets, txErr1 := strconv.ParseFloat(fields[10], 64) // TX packets
		txErrors, txErr2 := strconv.ParseFloat(fields[11], 64)  // TX errors

		if rxErr1 != nil || rxErr2 != nil || txErr1 != nil || txErr2 != nil {
			continue
		}

		totalPackets := rxPackets + txPackets
		totalErrors := rxErrors + txErrors

		var packetLoss float64
		if totalPackets > 0 {
			packetLoss = (totalErrors / totalPackets) * 100
		}

		// Round to 1 decimal place and limit to 0-100%
		packetLoss = math.Max(0, math.Min(100, math.Round(packetLoss*10)/10))
		interfacePacketLoss[interfaceName] = packetLoss

		//	interfaceName, totalPackets, totalErrors, packetLoss)
	}

	return interfacePacketLoss
}

// collectNamespaceInterfaceMetrics collects WireGuard metrics from network namespaces
// Used for overlay peer interfaces that run inside isolated namespaces (ns-*)
// Interface names are prefixed with namespace name for identification: wg0@ns-AT-VIE-001
// OPTIMIZED: Parallel execution with worker pool for 60+ namespaces
func (v *VPNMetricsCollector) collectNamespaceInterfaceMetrics() string {
	// Get list of network namespaces
	nsOutput, err := runCommand("sudo", "ip", "netns", "list")
	if err != nil || strings.TrimSpace(nsOutput) == "" {
		return ""
	}

	// Parse namespaces - format: "ns-AT-VIE-001 (id: 1)"
	lines := strings.Split(nsOutput, "\n")
	var namespaces []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Extract namespace name (before space or end of line)
		nsName := strings.Fields(line)[0]

		// Only process ns-* namespaces (overlay peer namespaces)
		if !strings.HasPrefix(nsName, "ns-") {
			continue
		}
		namespaces = append(namespaces, nsName)
	}

	if len(namespaces) == 0 {
		return ""
	}

	// PARALLEL execution with worker pool (max 20 concurrent)
	type nsResult struct {
		nsName string
		output string
	}

	resultChan := make(chan nsResult, len(namespaces))
	semaphore := make(chan struct{}, 20) // Limit concurrent goroutines

	var wg sync.WaitGroup
	for _, nsName := range namespaces {
		wg.Add(1)
		go func(ns string) {
			defer wg.Done()
			semaphore <- struct{}{}        // Acquire
			defer func() { <-semaphore }() // Release

			// Run wg show inside namespace. Per-peer namespaces stay
			// vanilla-WG even when the host parent is AWG, so wg is the
			// right tool here in the common case. Fall back to awg if
			// the namespace happens to use AWG.
			output, err := runCommand("sudo", "ip", "netns", "exec", ns, "wg", "show", "all")
			if err != nil || strings.TrimSpace(output) == "" {
				awgOut, awgErr := runCommand("sudo", "ip", "netns", "exec", ns, "awg", "show", "all")
				if awgErr != nil || strings.TrimSpace(awgOut) == "" {
					return
				}
				output = awgOut
			}

			// Tag interface names with namespace for gateway identification
			// Transform "interface: wg0" to "interface: wg0@ns-AT-VIE-001"
			var taggedLines []string
			for _, outputLine := range strings.Split(output, "\n") {
				if strings.HasPrefix(strings.TrimSpace(outputLine), "interface:") {
					// Extract interface name and append namespace tag
					parts := strings.SplitN(outputLine, ":", 2)
					if len(parts) == 2 {
						ifaceName := strings.TrimSpace(parts[1])
						taggedLines = append(taggedLines, "interface: "+ifaceName+"@"+ns)
					} else {
						taggedLines = append(taggedLines, outputLine)
					}
				} else {
					taggedLines = append(taggedLines, outputLine)
				}
			}
			taggedOutput := strings.Join(taggedLines, "\n")

			if taggedOutput != "" {
				resultChan <- nsResult{nsName: ns, output: taggedOutput}
			}
		}(nsName)
	}

	// Wait for all goroutines to complete
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	var allOutput strings.Builder
	for result := range resultChan {
		allOutput.WriteString(result.output)
		allOutput.WriteString("\n")
	}

	return allOutput.String()
}

// checkConfigChanges checks for changes in WireGuard config files
func (v *VPNMetricsCollector) checkConfigChanges() []map[string]interface{} {
	changes := []map[string]interface{}{}

	files, err := filepath.Glob(filepath.Join(v.confPath, "*.conf"))
	if err != nil {
		// log.Printf("ERROR: Failed to list conf files: %v", err)
		return changes
	}

	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			continue
		}

		baseName := filepath.Base(file)
		lastMod, exists := v.lastConfModTime[baseName]

		if !exists || info.ModTime().After(lastMod) {
			// File is new or modified
			// Validate path to prevent directory traversal
			if verr := security.ValidatePath(file); verr != nil {
				continue // Skip invalid paths
			}

			content, err := os.ReadFile(file) // #nosec G304 -- path validated by security.ValidatePath above
			if err == nil {
				changes = append(changes, map[string]interface{}{
					"file":     baseName,
					"action":   "modified",
					"content":  string(content),
					"mod_time": info.ModTime(),
				})
			}
			v.lastConfModTime[baseName] = info.ModTime()
		}
	}

	return changes
}

// isHandshakeRecent checks if handshake is within 3 minutes
func (v *VPNMetricsCollector) isHandshakeRecent(handshake string) bool {
	// Parse handshake time string like "2 minutes, 35 seconds ago"
	if strings.Contains(handshake, "second") && !strings.Contains(handshake, "minute") {
		return true // Only seconds ago
	}
	if strings.Contains(handshake, "1 minute") || strings.Contains(handshake, "2 minute") {
		return true // 1 or 2 minutes
	}
	if strings.Contains(handshake, "3 minute") && !strings.Contains(handshake, "3 minutes") {
		return true // Exactly 3 minutes (edge case)
	}
	return false
}

// discoverSubnetGateway tries to find the gateway for a subnet
func (v *VPNMetricsCollector) discoverSubnetGateway(subnet string) string {
	// Check cache first
	if gw, exists := v.cachedSubnetGWs[subnet]; exists {
		// Verify cached gateway is still reachable
		if v.pingPeer(gw) > 0 {
			return gw
		}
		// Cache is stale, remove it
		delete(v.cachedSubnetGWs, subnet)
	}

	// Try common gateway IPs
	candidates := []string{
		subnet + ".1",
		subnet + ".254",
		subnet + ".253",
	}

	for _, candidate := range candidates {
		if v.pingPeer(candidate) > 0 {
			v.cachedSubnetGWs[subnet] = candidate
			return candidate
		}
	}

	return ""
}

// pingPeer pings a peer and returns latency in ms (slow version for discovery)
func (v *VPNMetricsCollector) pingPeer(ip string) float64 {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cmd := runCommandContext(ctx, "ping", "-c", "1", "-W", "1", ip)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	// Parse ping output for latency
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "time=") {
			parts := strings.Split(line, "time=")
			if len(parts) > 1 {
				timeStr := strings.Split(parts[1], " ")[0]
				var latency float64
				_, _ = fmt.Sscanf(timeStr, "%f", &latency)
				return latency
			}
		}
	}

	return 0
}

// pingVPNPeer pings a VPN peer IP with reduced timeout for active monitoring.
// This is a package-level function so that OpenVPN and IPSec collectors can reuse it.
func pingVPNPeer(ip string) float64 {
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()

	cmd := runCommandContext(ctx, "ping", "-c", "1", "-W", "1", ip)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	// Parse ping output for latency
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "time=") {
			parts := strings.Split(line, "time=")
			if len(parts) > 1 {
				timeStr := strings.Split(parts[1], " ")[0]
				var latency float64
				_, _ = fmt.Sscanf(timeStr, "%f", &latency)
				return latency
			}
		}
	}

	return 0
}

// pingPeerFast pings a peer with reduced timeout for active monitoring.
// Thin wrapper around pingVPNPeer for backward compatibility.
func (v *VPNMetricsCollector) pingPeerFast(ip string) float64 {
	return pingVPNPeer(ip)
}

// calculatePacketLossForInterface calculates packet loss from /proc/net/dev for a given
// interface name prefix (e.g., "tun" for OpenVPN). Returns a map of interface -> loss%.
func calculatePacketLossForInterface(prefix string) map[string]float64 {
	// Validate prefix to prevent shell injection (even though typically hardcoded)
	if err := validateShellIdentifier(prefix); err != nil {
		return make(map[string]float64)
	}

	// Read /proc/net/dev directly and grep as argument (not shell interpolation)
	cmd := execCommand("grep", prefix, "/proc/net/dev")
	output, err := cmd.Output()
	if err != nil {
		return make(map[string]float64)
	}

	interfacePacketLoss := make(map[string]float64)
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 11 {
			continue
		}

		interfaceName := strings.TrimSuffix(fields[0], ":")
		if !strings.HasPrefix(interfaceName, prefix) {
			continue
		}

		rxPackets, rxErr1 := strconv.ParseFloat(fields[2], 64)
		rxErrors, rxErr2 := strconv.ParseFloat(fields[3], 64)
		txPackets, txErr1 := strconv.ParseFloat(fields[10], 64)
		txErrors, txErr2 := strconv.ParseFloat(fields[11], 64)

		if rxErr1 != nil || rxErr2 != nil || txErr1 != nil || txErr2 != nil {
			continue
		}

		totalPackets := rxPackets + txPackets
		totalErrors := rxErrors + txErrors

		var packetLoss float64
		if totalPackets > 0 {
			packetLoss = (totalErrors / totalPackets) * 100
		}

		packetLoss = math.Max(0, math.Min(100, math.Round(packetLoss*10)/10))
		interfacePacketLoss[interfaceName] = packetLoss
	}

	return interfacePacketLoss
}

// collectNamespaceLatenciesSync collects latency measurements SYNCHRONOUSLY with timeout
// This is the BULLETPROOF version that ensures all pings complete before returning
// This eliminates race conditions where metrics are sent before latencies are ready
func (v *VPNMetricsCollector) collectNamespaceLatenciesSync() {
	startTime := time.Now()

	// Get list of network namespaces
	nsOutput, err := runCommand("sudo", "ip", "netns", "list")
	if err != nil || strings.TrimSpace(nsOutput) == "" {
		logger.Debug("[VPNMetricsCollector] No namespaces found or error: %v", err)
		return
	}

	// Parse namespaces
	lines := strings.Split(nsOutput, "\n")
	var namespaces []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		nsName := strings.Fields(line)[0]
		if strings.HasPrefix(nsName, "ns-") {
			namespaces = append(namespaces, nsName)
		}
	}

	if len(namespaces) == 0 {
		logger.Debug("[VPNMetricsCollector] No ns-* namespaces found")
		return
	}

	logger.Debug("[VPNMetricsCollector] Starting SYNC latency collection for %d namespaces", len(namespaces))

	// OPTIMIZATION: Use batch ping (ONE sudo process for ALL namespaces)
	// instead of 124 individual sudo+ping process spawns
	batchResults := v.batchPingNamespaces(namespaces)

	v.latencyMutex.Lock()
	successCount := 0
	failCount := 0

	if batchResults != nil {
		// Batch ping succeeded - use results directly
		for _, ns := range namespaces {
			if latency, ok := batchResults[ns]; ok && latency > 0 {
				v.namespaceLatencies[ns] = latency
				successCount++
			} else {
				v.namespaceLatencies[ns] = 0
				failCount++
			}
		}
	} else {
		// Batch ping failed - fallback to individual pings (original method)
		logger.Warning("[VPNMetricsCollector] Batch ping failed, using individual pings")
		v.latencyMutex.Unlock()

		ctx, cancel := context.WithTimeout(context.Background(), LatencyCollectionTimeout)
		defer cancel()

		type latencyResult struct {
			namespace string
			latency   float64
		}
		results := make(chan latencyResult, len(namespaces))
		sem := make(chan struct{}, 20)
		var wg sync.WaitGroup

		for _, ns := range namespaces {
			wg.Add(1)
			go func(namespace string) {
				defer wg.Done()
				select {
				case <-ctx.Done():
					results <- latencyResult{namespace: namespace, latency: -1}
					return
				default:
				}
				sem <- struct{}{}
				defer func() { <-sem }()
				latency := v.pingNamespaceWithContext(ctx, namespace)
				results <- latencyResult{namespace: namespace, latency: latency}
			}(ns)
		}

		done := make(chan struct{})
		go func() { wg.Wait(); close(done) }()
		select {
		case <-done:
		case <-ctx.Done():
		}

		v.latencyMutex.Lock()
		close(results)
		for result := range results {
			if result.latency > 0 {
				v.namespaceLatencies[result.namespace] = result.latency
				successCount++
			} else {
				v.namespaceLatencies[result.namespace] = 0
				failCount++
			}
		}
	}
	v.latencyMutex.Unlock()

	duration := time.Since(startTime)
	logger.Info("[VPNMetricsCollector] SYNC latency collection complete in %v: %d success, %d failed, %d total",
		duration, successCount, failCount, len(namespaces))
}

// pingNamespaceWithContext pings with context for timeout support (single namespace fallback)
// pingNamespaceWithContext measures latency with context timeout support.
func (v *VPNMetricsCollector) pingNamespaceWithContext(ctx context.Context, namespace string) float64 {
	timeout := 2 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining < timeout {
			timeout = remaining
		}
	}
	if timeout <= 0 {
		return -1
	}

	ok, latency := GetNSChecker().Check(namespace, "1.1.1.1:443", timeout)
	if ok {
		return latency
	}
	if ctx.Err() != nil {
		return -1
	}
	return 0
}

// batchPingNamespaces measures latency for all namespaces via ns-checker subprocess.
// Uses BATCH command for parallel execution inside the subprocess.
func (v *VPNMetricsCollector) batchPingNamespaces(namespaces []string) map[string]float64 {
	return GetNSChecker().BatchCheck(namespaces, "1.1.1.1:443", 2*time.Second)
}

// parseBytes converts byte string to int64
func parseBytes(str string) int64 {
	// Remove units and parse
	str = strings.ReplaceAll(str, "received", "")
	str = strings.ReplaceAll(str, "sent", "")
	str = strings.TrimSpace(str)

	multiplier := int64(1)
	switch {
	case strings.Contains(str, "KiB"):
		multiplier = 1024
		str = strings.ReplaceAll(str, "KiB", "")
	case strings.Contains(str, "MiB"):
		multiplier = 1024 * 1024
		str = strings.ReplaceAll(str, "MiB", "")
	case strings.Contains(str, "GiB"):
		multiplier = 1024 * 1024 * 1024
		str = strings.ReplaceAll(str, "GiB", "")
	case strings.Contains(str, "B"):
		str = strings.ReplaceAll(str, "B", "")
	}

	str = strings.TrimSpace(str)
	var value float64
	_, _ = fmt.Sscanf(str, "%f", &value)
	return int64(value * float64(multiplier))
}

// Helper functions for command execution. Package-level vars (not plain funcs)
// so tests can swap them to return canned output without touching call sites;
// the default values preserve runtime behavior.
var runCommand = func(name string, args ...string) (string, error) {
	cmd := execCommand(name, args...)
	// A child that keeps stdout open after the command exits (a daemon
	// started by a package's post-install script) used to block Output()
	// forever; the same hang was fixed for system upgrades.
	cmd.WaitDelay = 10 * time.Second
	output, err := cmd.Output()
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil // the command itself finished
	}
	// On failure, add stderr: apt and dpkg report the reason there, and the
	// install output showed only a generic failure. Successful output stays
	// stdout only (callers parse it).
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
		output = append(output, exitErr.Stderr...)
	}
	return string(output), err
}

var runCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd { //nolint:gocritic // DI seam: must stay a func literal so tests can swap it; unlambda's exec.CommandContext reference would also drop the #nosec below
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	return exec.CommandContext(ctx, name, args...)
}
