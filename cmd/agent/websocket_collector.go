package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

// WSMetricsCollector collects metrics and sends them via WebSocket
type WSMetricsCollector struct {
	agentID       string
	location      string
	wsAgent       *WebSocketAgent
	vpnManager    VPNManagerInterface  // Add VPN manager for interface stats
	vpnCollector  *VPNMetricsCollector // Comprehensive VPN metrics collector
	collectTicker *time.Ticker
	stopCh        chan bool
}

// VPNManagerInterface defines methods needed from VPN manager
type VPNManagerInterface interface {
	GetInterfaceStats() []map[string]interface{}
}

// NewWSMetricsCollector creates a new WebSocket metrics collector
func NewWSMetricsCollector(agentID, location string, wsAgent *WebSocketAgent, vpnManager VPNManagerInterface) *WSMetricsCollector {
	return &WSMetricsCollector{
		agentID:      agentID,
		location:     location,
		wsAgent:      wsAgent,
		vpnManager:   vpnManager,
		vpnCollector: NewVPNMetricsCollector(),
		stopCh:       make(chan bool),
	}
}

// Start starts the metrics collection
func (c *WSMetricsCollector) Start() {
	// log.Printf("Starting WebSocket metrics collector for agent %s", c.agentID)

	c.collectTicker = time.NewTicker(5 * time.Second)

	go func() {
		for {
			select {
			case <-c.collectTicker.C:
				c.collectAndSend()
			case <-c.stopCh:
				return
			}
		}
	}()
}

// Stop stops the metrics collection
func (c *WSMetricsCollector) Stop() {
	// log.Println("Stopping WebSocket metrics collector")
	close(c.stopCh)
	if c.collectTicker != nil {
		c.collectTicker.Stop()
	}
}

// collectAndSend collects system metrics and sends them to gateway
func (c *WSMetricsCollector) collectAndSend() {
	ctx := context.Background()

	// Collect system metrics
	systemMetrics := c.collectSystemMetrics(ctx)
	networkMetrics := c.collectNetworkMetrics(ctx)
	vpnMetrics := c.collectVPNInterfaceMetrics(ctx)

	// WebSocket collector handles system, network, and VPN interface metrics

	// Create consolidated metrics message with clean JSON structure
	consolidatedMetrics := map[string]interface{}{
		"metric_type": "agent_metrics",
		"timestamp":   time.Now(),
		"agent_id":    c.agentID,
		"location":    c.location,
	}

	// Add system metrics
	if systemMetrics != nil {
		consolidatedMetrics["system"] = map[string]interface{}{
			"cpu_usage":      systemMetrics.CPUUsage,
			"memory_usage":   systemMetrics.MemoryUsage,
			"memory_total":   systemMetrics.MemoryTotal,
			"disk_usage":     systemMetrics.DiskUsage,
			"disk_total":     systemMetrics.DiskTotal,
			"load_average":   systemMetrics.LoadAverage,
			"process_count":  systemMetrics.ProcessCount,
			"uptime_seconds": systemMetrics.UptimeSeconds,
		}
	}

	// Add VPN metrics
	if len(vpnMetrics) > 0 {
		// Calculate totals
		totalConnected := 0
		totalPeers := 0
		vpnInterfaces := make([]map[string]interface{}, 0, len(vpnMetrics))

		for _, metric := range vpnMetrics {
			totalConnected += metric.ConnectedPeers
			totalPeers += metric.TotalPeers

			vpnInterface := map[string]interface{}{
				"name":                metric.InterfaceName,
				"type":                metric.InterfaceType,
				"status":              metric.Status,
				"connected_peers":     metric.ConnectedPeers,
				"total_peers":         metric.TotalPeers,
				"bytes_received":      metric.BytesReceived,
				"bytes_sent":          metric.BytesSent,
				"last_handshake":      metric.LastHandshake,
				"throughput_mbps":     metric.ThroughputMbps,
				"latency_ms":          metric.LatencyMs,
				"packet_loss_percent": metric.PacketLossPercent,
			}
			vpnInterfaces = append(vpnInterfaces, vpnInterface)
		}

		// Get performance metrics from system
		// Use enterprise-grade parallel latency collection for active peers
		latencyData := c.collectPeerLatencies()
		avgLatency := latencyData["average_latency"].(float64)
		activePeerCount := int(latencyData["active_peers"].(int)) // This should be peer count, not IP count
		throughput := c.calculateRealThroughput()
		packetLoss := c.calculateRealPacketLoss()

		consolidatedMetrics["vpn"] = map[string]interface{}{
			"summary": map[string]interface{}{
				"connected_peers": activePeerCount,
				"total_peers":     totalPeers,
				"latency":         avgLatency,
				"throughput":      throughput,
				"packet_loss":     packetLoss,
			},
			"interfaces": vpnInterfaces,
		}

		// log.Printf("DEBUG: WebSocket collector sending consolidated metrics - VPN: %d/%d, Latency: %.1fms, Throughput: %s, Loss: %s",
		//	totalConnected, totalPeers, avgLatency, throughput, packetLoss)
	}

	// Add network metrics
	if len(networkMetrics) > 0 {
		networkInterfaces := make([]map[string]interface{}, 0, len(networkMetrics))

		for _, netMetric := range networkMetrics {
			networkInterface := map[string]interface{}{
				"name":             netMetric.InterfaceName,
				"bytes_received":   netMetric.BytesReceived,
				"bytes_sent":       netMetric.BytesSent,
				"packets_received": netMetric.PacketsReceived,
				"packets_sent":     netMetric.PacketsSent,
				"errors_in":        netMetric.ErrorsIn,
				"errors_out":       netMetric.ErrorsOut,
				"drop_in":          netMetric.DropIn,
				"drop_out":         netMetric.DropOut,
			}
			networkInterfaces = append(networkInterfaces, networkInterface)
		}

		consolidatedMetrics["network"] = map[string]interface{}{
			"interfaces": networkInterfaces,
		}
	}

	// Send single consolidated metrics message
	// log.Printf("DEBUG: WebSocket collector sending consolidated agent metrics")
	c.wsAgent.SendMetrics(consolidatedMetrics)

	// WebSocket collector only handles system metrics - VPN metrics are handled by VPN metrics collector exclusively
}

// calculateAverageLatency calculates average latency from peer latency data
func (c *WSMetricsCollector) calculateAverageLatency(peerLatencies map[string]interface{}) float64 {
	if peerLatencies == nil || len(peerLatencies) == 0 {
		return 0.0
	}

	// Check if data is already nested under "peer_latencies"
	var latenciesMap map[string]float64
	var ok bool

	// Try nested structure first
	if latenciesData, exists := peerLatencies["peer_latencies"]; exists {
		latenciesMap, ok = latenciesData.(map[string]float64)
	}

	// If not found in nested structure, check if peerLatencies contains direct float64 values
	if !ok {
		latenciesMap = make(map[string]float64)
		for key, value := range peerLatencies {
			if latency, isFloat := value.(float64); isFloat {
				latenciesMap[key] = latency
			}
		}
		ok = len(latenciesMap) > 0
	}

	if len(latenciesMap) == 0 {
		return 0.0
	}

	var totalLatency float64
	var count int

	for _, latency := range latenciesMap {
		if latency > 0 {
			totalLatency += latency
			count++
		}
	}

	if count == 0 {
		return 0.0
	}

	return totalLatency / float64(count)
}

// calculatePacketLoss calculates packet loss percentage from interface data
func (c *WSMetricsCollector) calculatePacketLoss(packetLossData map[string]interface{}) float64 {
	if packetLossData == nil || len(packetLossData) == 0 {
		return 0.0
	}

	// Extract the actual packet loss map from the nested structure
	lossData, ok := packetLossData["interface_packet_loss"]
	if !ok {
		return 0.0
	}

	lossMap, ok := lossData.(map[string]float64)
	if !ok {
		return 0.0
	}

	var totalLoss float64
	var count int

	for _, loss := range lossMap {
		if loss >= 0 {
			totalLoss += loss
			count++
		}
	}

	if count == 0 {
		return 0.0
	}

	return totalLoss / float64(count)
}

// SystemMetrics represents collected system metrics
type SystemMetrics struct {
	CPUUsage      float64
	MemoryUsage   float64
	MemoryTotal   int64
	DiskUsage     float64
	DiskTotal     int64
	LoadAverage   float64
	ProcessCount  int
	UptimeSeconds int64
}

// NetworkMetric represents network interface metrics
type NetworkMetric struct {
	InterfaceName   string
	BytesReceived   uint64
	BytesSent       uint64
	PacketsReceived uint64
	PacketsSent     uint64
	ErrorsIn        uint64
	ErrorsOut       uint64
	DropIn          uint64
	DropOut         uint64
}

// collectSystemMetrics collects system-level metrics
func (c *WSMetricsCollector) collectSystemMetrics(ctx context.Context) *SystemMetrics {
	metrics := &SystemMetrics{}

	// CPU usage
	cpuPercent, err := cpu.PercentWithContext(ctx, time.Second, false)
	if err == nil && len(cpuPercent) > 0 {
		metrics.CPUUsage = cpuPercent[0]
	}

	// Memory usage
	memInfo, err := mem.VirtualMemoryWithContext(ctx)
	if err == nil {
		metrics.MemoryUsage = memInfo.UsedPercent
		metrics.MemoryTotal = int64(memInfo.Total)
	}

	// Disk usage
	diskInfo, err := disk.UsageWithContext(ctx, "/")
	if err == nil {
		metrics.DiskUsage = diskInfo.UsedPercent
		metrics.DiskTotal = int64(diskInfo.Total)
	}

	// Load average
	loadInfo, err := load.AvgWithContext(ctx)
	if err == nil {
		metrics.LoadAverage = loadInfo.Load1
	}

	// Process count
	processes, err := process.ProcessesWithContext(ctx)
	if err == nil {
		metrics.ProcessCount = len(processes)
	}

	// System uptime
	hostInfo, err := host.InfoWithContext(ctx)
	if err == nil {
		metrics.UptimeSeconds = int64(hostInfo.Uptime)
	}

	// Network connections

	return metrics
}

// collectNetworkMetrics collects network interface metrics
func (c *WSMetricsCollector) collectNetworkMetrics(ctx context.Context) []*NetworkMetric {
	var metrics []*NetworkMetric

	// Get network interfaces
	interfaces, err := net.InterfacesWithContext(ctx)
	if err != nil {
		// log.Printf("Failed to get network interfaces: %v", err)
		return metrics
	}

	// Get network I/O counters
	ioCounters, err := net.IOCountersWithContext(ctx, true)
	if err != nil {
		// log.Printf("Failed to get network I/O counters: %v", err)
		return metrics
	}

	// Create map for quick lookup
	counterMap := make(map[string]net.IOCountersStat)
	for _, counter := range ioCounters {
		counterMap[counter.Name] = counter
	}

	// Process each interface
	for _, iface := range interfaces {
		// Skip loopback and down interfaces
		flags := iface.Flags
		if len(flags) == 0 {
			continue
		}

		// Check if interface is up and not loopback
		isUp := false
		isLoopback := false

		for _, flag := range flags {
			if flag == "up" {
				isUp = true
			}
			if flag == "loopback" {
				isLoopback = true
			}
		}

		if !isUp || isLoopback {
			continue
		}

		counter, exists := counterMap[iface.Name]
		if !exists {
			continue
		}

		metric := &NetworkMetric{
			InterfaceName:   iface.Name,
			BytesReceived:   counter.BytesRecv,
			BytesSent:       counter.BytesSent,
			PacketsReceived: counter.PacketsRecv,
			PacketsSent:     counter.PacketsSent,
			ErrorsIn:        counter.Errin,
			ErrorsOut:       counter.Errout,
			DropIn:          counter.Dropin,
			DropOut:         counter.Dropout,
		}

		metrics = append(metrics, metric)
	}

	return metrics
}

// SendStatusUpdate sends a status update to the gateway
func (c *WSMetricsCollector) SendStatusUpdate() {
	status := map[string]interface{}{
		"agent_id":       c.agentID,
		"location":       c.location,
		"timestamp":      time.Now(),
		"status":         "operational",
		"go_version":     runtime.Version(),
		"num_cpu":        runtime.NumCPU(),
		"num_goroutines": runtime.NumGoroutine(),
	}

	if err := c.wsAgent.SendStatus(status); err != nil {
		// log.Printf("Failed to send status update: %v", err)
	}
}

// collectWgShowData collects raw wg show output for Gateway processing
func (c *WSMetricsCollector) collectWgShowData() map[string]interface{} {
	cmd := exec.Command("sudo", "wg", "show")
	output, err := cmd.Output()
	if err != nil {
		// log.Printf("ERROR: Failed to run sudo wg show: %v", err)
		return map[string]interface{}{"raw_output": "", "error": err.Error()}
	}

	return map[string]interface{}{
		"raw_output": string(output),
		"timestamp":  time.Now(),
	}
}

// collectInterfaceTraffic collects traffic data from /proc/net/dev for WireGuard interfaces
func (c *WSMetricsCollector) collectInterfaceTraffic() map[string]interface{} {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	defer file.Close()

	interfaces := make(map[string]interface{})
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "wg") {
			fields := strings.Fields(line)
			if len(fields) >= 10 {
				interfaceName := strings.TrimSuffix(fields[0], ":")
				if strings.HasPrefix(interfaceName, "wg") {
					rxBytes, _ := strconv.ParseUint(fields[1], 10, 64)
					txBytes, _ := strconv.ParseUint(fields[9], 10, 64)
					rxPackets, _ := strconv.ParseUint(fields[2], 10, 64)
					txPackets, _ := strconv.ParseUint(fields[10], 10, 64)

					interfaces[interfaceName] = map[string]interface{}{
						"rx_bytes":   rxBytes,
						"tx_bytes":   txBytes,
						"rx_packets": rxPackets,
						"tx_packets": txPackets,
					}
				}
			}
		}
	}

	return map[string]interface{}{
		"interfaces": interfaces,
		"timestamp":  time.Now(),
	}
}

// collectPeerLatencies pings active peers and collects latency data - enterprise implementation
func (c *WSMetricsCollector) collectPeerLatencies() map[string]interface{} {
	// Get ONLY ACTIVE peers with recent handshakes (< 3 minutes) - enterprise implementation
	activePeerCount, avgLatency := c.collectActiveLatencies()

	// Format for frontend
	latencyStr := "0.0ms"
	if avgLatency > 0 {
		latencyStr = fmt.Sprintf("%.1fms", avgLatency)
	}

	return map[string]interface{}{
		"latency":         latencyStr,      // For display
		"average_latency": avgLatency,      // Raw value
		"active_peers":    activePeerCount, // Number of active PEERS
		"timestamp":       time.Now(),
	}
}

// collectActiveLatencies - Enterprise parallel latency collection with timeout
func (c *WSMetricsCollector) collectActiveLatencies() (int, float64) {
	// Get WireGuard dump with handshake times
	cmd := exec.Command("sudo", "wg", "show", "all", "dump")
	output, err := cmd.Output()
	if err != nil {
		return 0, 0
	}

	// Parse active peers (handshake < 3 minutes) - count PEERS not IPs
	activePeerCount := 0
	activePeerIPs := []string{} // For latency testing - use only first IP per peer
	lines := strings.Split(string(output), "\n")

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) >= 6 && fields[0] != fields[1] { // Skip interface lines
			// Get handshake timestamp (field 5)
			if handshakeStr := fields[5]; handshakeStr != "0" {
				if handshakeUnix, err := strconv.ParseInt(handshakeStr, 10, 64); err == nil {
					handshakeTime := time.Unix(handshakeUnix, 0)
					// Only count if handshake < 3 minutes old
					if time.Since(handshakeTime) < 3*time.Minute {
						activePeerCount++ // Count the PEER (not IPs)

						// For latency testing, pick first available IP
						if allowedIPs := fields[4]; allowedIPs != "(none)" {
							ips := strings.Split(allowedIPs, ",")
							for _, ip := range ips {
								ip = strings.TrimSpace(ip)
								if strings.Contains(ip, "/32") {
									// Single host IP - use directly
									peerIP := strings.Split(ip, "/")[0]
									activePeerIPs = append(activePeerIPs, peerIP)
									break // Only use FIRST IP per peer
								} else if strings.Contains(ip, "/24") {
									// Network range - ping gateway (.1)
									networkIP := strings.Split(ip, "/")[0]
									if strings.HasSuffix(networkIP, ".0") {
										gatewayIP := strings.TrimSuffix(networkIP, ".0") + ".1"
										activePeerIPs = append(activePeerIPs, gatewayIP)
										break // Only use FIRST IP per peer
									}
								}
							}
						}
					}
				}
			}
		}
	}

	if activePeerCount == 0 {
		return 0, 0
	}

	// Parallel ping with timeout - use IPs for latency testing
	latencies := c.parallelPingWithTimeout(activePeerIPs)

	// Calculate average
	if len(latencies) == 0 {
		return activePeerCount, 0
	}

	var sum float64
	for _, lat := range latencies {
		sum += lat
	}

	return activePeerCount, sum / float64(len(latencies))
}

// parallelPingWithTimeout - Execute pings in parallel with hard timeout
func (c *WSMetricsCollector) parallelPingWithTimeout(peers []string) map[string]float64 {
	results := make(map[string]float64)
	resultsMu := sync.Mutex{}

	// Limit concurrent pings
	maxConcurrent := 20
	if len(peers) < maxConcurrent {
		maxConcurrent = len(peers)
	}

	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup

	// Create context with 2 second total timeout
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	for _, peer := range peers {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }()

			// Create ping with 500ms timeout
			pingCtx, pingCancel := context.WithTimeout(ctx, 500*time.Millisecond)
			defer pingCancel()

			// Use ping with context
			cmd := exec.CommandContext(pingCtx, "ping", "-c", "1", "-W", "1", ip)
			output, err := cmd.Output()

			if err == nil {
				// Parse latency
				if latency := c.parseLatencyFromOutput(string(output)); latency > 0 {
					resultsMu.Lock()
					results[ip] = latency
					resultsMu.Unlock()
				}
			}
		}(peer)
	}

	// Wait for all or timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// All completed
	case <-ctx.Done():
		// Timeout reached
	}

	return results
}

// parseLatencyFromOutput - Extract latency from ping output
func (c *WSMetricsCollector) parseLatencyFromOutput(output string) float64 {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "time=") {
			parts := strings.Split(line, "time=")
			if len(parts) > 1 {
				timeStr := strings.Split(parts[1], " ")[0]
				if latency, err := strconv.ParseFloat(timeStr, 64); err == nil {
					return latency
				}
			}
		}
	}
	return 0
}

// collectInterfacePacketLoss calculates packet loss for WireGuard interfaces
func (c *WSMetricsCollector) collectInterfacePacketLoss() map[string]interface{} {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	defer file.Close()

	packetLoss := make(map[string]float64)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "wg") {
			fields := strings.Fields(line)
			if len(fields) >= 12 {
				interfaceName := strings.TrimSuffix(fields[0], ":")
				if strings.HasPrefix(interfaceName, "wg") {
					rxPackets, _ := strconv.ParseUint(fields[2], 10, 64)
					txPackets, _ := strconv.ParseUint(fields[10], 10, 64)
					rxErrors, _ := strconv.ParseUint(fields[3], 10, 64)
					txErrors, _ := strconv.ParseUint(fields[11], 10, 64)

					totalPackets := rxPackets + txPackets
					totalErrors := rxErrors + txErrors

					if totalPackets > 0 {
						loss := (float64(totalErrors) / float64(totalPackets)) * 100.0
						packetLoss[interfaceName] = loss
					} else {
						packetLoss[interfaceName] = 0.0
					}
				}
			}
		}
	}

	return map[string]interface{}{
		"interface_packet_loss": packetLoss,
		"timestamp":             time.Now(),
	}
}

// Previous network bytes for throughput delta calculation
var lastNetworkBytes map[string]uint64 = make(map[string]uint64)
var lastThroughputTime time.Time

// calculateRealThroughput calculates actual network throughput delta for WireGuard interfaces
func (c *WSMetricsCollector) calculateRealThroughput() string {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		return "0 B/s"
	}
	defer file.Close()

	currentBytes := make(map[string]uint64)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "wg") {
			fields := strings.Fields(line)
			if len(fields) >= 10 {
				interfaceName := strings.TrimSuffix(fields[0], ":")
				if strings.HasPrefix(interfaceName, "wg") {
					rxBytes, _ := strconv.ParseUint(fields[1], 10, 64)
					txBytes, _ := strconv.ParseUint(fields[9], 10, 64)
					currentBytes[interfaceName] = rxBytes + txBytes
				}
			}
		}
	}

	now := time.Now()
	if lastThroughputTime.IsZero() {
		lastThroughputTime = now
		lastNetworkBytes = currentBytes
		return "0 B/s"
	}

	timeDelta := now.Sub(lastThroughputTime).Seconds()
	if timeDelta < 1.0 {
		return "0 B/s"
	}

	var totalBytesDelta uint64
	for ifName, currentBytesValue := range currentBytes {
		if lastBytes, exists := lastNetworkBytes[ifName]; exists {
			if currentBytesValue >= lastBytes {
				totalBytesDelta += currentBytesValue - lastBytes
			} else {
				// Handle counter wrap-around or interface reset
				totalBytesDelta += currentBytesValue
			}
		}
	}

	// Update for next calculation
	lastThroughputTime = now
	lastNetworkBytes = currentBytes

	throughputBps := float64(totalBytesDelta) / timeDelta

	if throughputBps > 1024*1024 {
		return fmt.Sprintf("%.1f MB/s", throughputBps/1024.0/1024.0)
	} else if throughputBps > 1024 {
		return fmt.Sprintf("%.1f KB/s", throughputBps/1024.0)
	}
	return fmt.Sprintf("%.0f B/s", throughputBps)
}

// calculateRealPacketLoss calculates actual packet loss percentage
func (c *WSMetricsCollector) calculateRealPacketLoss() string {
	interfaceStats := c.collectInterfacePacketLoss()
	if packetLossMap, ok := interfaceStats["interface_packet_loss"].(map[string]float64); ok {
		var totalLoss float64
		var interfaceCount int

		for _, loss := range packetLossMap {
			totalLoss += loss
			interfaceCount++
		}

		if interfaceCount > 0 {
			avgLoss := totalLoss / float64(interfaceCount)
			return fmt.Sprintf("%.1f%%", avgLoss)
		}
	}
	return "0.0%"
}

// VPNInterfaceMetric represents VPN interface metrics with peer counts
type VPNInterfaceMetric struct {
	InterfaceName     string    `json:"interface_name"`
	InterfaceType     string    `json:"interface_type"`
	Status            string    `json:"status"`
	ConnectedPeers    int       `json:"connected_peers"`
	TotalPeers        int       `json:"total_peers"`
	BytesReceived     uint64    `json:"bytes_received"`
	BytesSent         uint64    `json:"bytes_sent"`
	LastHandshake     time.Time `json:"last_handshake"`
	ThroughputMbps    float64   `json:"throughput_mbps"`
	LatencyMs         float64   `json:"latency_ms"`
	PacketLossPercent float64   `json:"packet_loss_percent"`
}

// collectVPNInterfaceMetrics collects VPN interface metrics with peer counts using wg show all
func (c *WSMetricsCollector) collectVPNInterfaceMetrics(ctx context.Context) []*VPNInterfaceMetric {
	cmd := exec.Command("sudo", "wg", "show", "all")
	output, err := cmd.Output()
	if err != nil {
		// log.Printf("DEBUG: wg show all failed: %v", err)
		return nil
	}

	var metrics []*VPNInterfaceMetric
	lines := strings.Split(string(output), "\n")

	var currentInterface string
	var totalPeers int
	var activePeers int
	var lastHandshake time.Time
	var rxBytes, txBytes uint64

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "interface: ") {
			// Process previous interface
			if currentInterface != "" {
				metric := &VPNInterfaceMetric{
					InterfaceName:     currentInterface,
					InterfaceType:     "wireguard",
					Status:            "active",
					ConnectedPeers:    activePeers,
					TotalPeers:        totalPeers,
					BytesReceived:     rxBytes,
					BytesSent:         txBytes,
					LastHandshake:     lastHandshake,
					ThroughputMbps:    0.0, // Calculated elsewhere
					LatencyMs:         0.0, // Calculated elsewhere
					PacketLossPercent: 0.0, // Calculated elsewhere
				}
				metrics = append(metrics, metric)
			}

			// Start new interface
			currentInterface = strings.TrimPrefix(line, "interface: ")
			totalPeers = 0
			activePeers = 0
			lastHandshake = time.Time{}
			rxBytes = 0
			txBytes = 0

		} else if strings.HasPrefix(line, "peer: ") {
			totalPeers++
		} else if strings.HasPrefix(line, "latest handshake: ") {
			handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
			if c.isRecentHandshake(handshakeStr) {
				activePeers++
			}
			peerHandshake := c.parseHandshakeTime(line)
			if peerHandshake.After(lastHandshake) {
				lastHandshake = peerHandshake
			}
		} else if strings.HasPrefix(line, "transfer: ") {
			rxBytes, txBytes = c.parseTransferBytes(line)
		}
	}

	// Process last interface
	if currentInterface != "" {
		metric := &VPNInterfaceMetric{
			InterfaceName:     currentInterface,
			InterfaceType:     "wireguard",
			Status:            "active",
			ConnectedPeers:    activePeers,
			TotalPeers:        totalPeers,
			BytesReceived:     rxBytes,
			BytesSent:         txBytes,
			LastHandshake:     lastHandshake,
			ThroughputMbps:    0.0,
			LatencyMs:         0.0,
			PacketLossPercent: 0.0,
		}
		metrics = append(metrics, metric)
	}

	return metrics
}

// isRecentHandshake determines if a handshake time indicates an active connection
func (c *WSMetricsCollector) isRecentHandshake(handshakeStr string) bool {
	if handshakeStr == "" || handshakeStr == "never" {
		return false
	}

	// Parse the handshake time string to determine if peer is active
	// WireGuard shows: "X seconds ago", "X minutes ago", "X hours ago", "X days ago"
	parts := strings.Fields(handshakeStr)
	if len(parts) < 2 {
		return false
	}

	// Get the numeric value
	value, err := strconv.Atoi(parts[0])
	if err != nil {
		return false
	}

	// Check the time unit and determine if active
	// Consider peers active if handshake was within last 3 hours
	switch {
	case strings.Contains(parts[1], "second"):
		return true
	case strings.Contains(parts[1], "minute"):
		return true
	case strings.Contains(parts[1], "hour"):
		return value <= 3 // Active if less than 3 hours
	default:
		return false // Days or anything else is considered inactive
	}
}

// parseHandshakeTime parses handshake timestamp from line
func (c *WSMetricsCollector) parseHandshakeTime(line string) time.Time {
	handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
	if handshakeStr != "never" {
		if t, err := time.Parse("2006-01-02 15:04:05", handshakeStr); err == nil {
			return t
		}
	}
	return time.Time{}
}

// parseTransferBytes parses rx/tx bytes from transfer line
func (c *WSMetricsCollector) parseTransferBytes(line string) (uint64, uint64) {
	transferStr := strings.TrimPrefix(line, "transfer: ")
	parts := strings.Split(transferStr, " received, ")
	if len(parts) != 2 {
		return 0, 0
	}

	rxBytes := c.parseByteValue(parts[0])
	txBytes := c.parseByteValue(strings.TrimSuffix(parts[1], " sent"))
	return rxBytes, txBytes
}

// parseByteValue parses byte value with unit suffix
func (c *WSMetricsCollector) parseByteValue(input string) uint64 {
	cleanInput := strings.TrimSuffix(input, " KiB")
	cleanInput = strings.TrimSuffix(cleanInput, " MiB")
	cleanInput = strings.TrimSuffix(cleanInput, " GiB")

	if value, err := strconv.ParseUint(cleanInput, 10, 64); err == nil {
		return value * 1024 // Convert to bytes
	}
	return 0
}
