package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// collectWgShowData collects raw `wg show` plus `awg show` output for Gateway
// processing. `wg` and `awg` use separate netlink families and are blind to
// the other variant, so we concatenate both outputs. Gateway-side parser
// treats sections additively — order doesn't matter.
func (c *WSMetricsCollector) collectWgShowData() map[string]interface{} {
	wgCmd := execCommand("wg", "show")
	wgOut, wgErr := wgCmd.Output()
	if wgErr != nil {
		wgOut = nil
	}

	awgCmd := execCommand("awg", "show")
	awgOut, _ := awgCmd.Output() // missing awg binary is normal

	if len(wgOut) == 0 && len(awgOut) == 0 {
		errMsg := ""
		if wgErr != nil {
			errMsg = wgErr.Error()
		}
		return map[string]interface{}{"raw_output": "", "error": errMsg}
	}

	combined := append([]byte{}, wgOut...)
	if len(awgOut) > 0 {
		if len(combined) > 0 && combined[len(combined)-1] != '\n' {
			combined = append(combined, '\n')
		}
		combined = append(combined, awgOut...)
	}

	return map[string]interface{}{
		"raw_output": string(combined),
		"timestamp":  time.Now(),
	}
}

// collectInterfaceTraffic collects traffic data from /proc/net/dev for WireGuard interfaces
func (c *WSMetricsCollector) collectInterfaceTraffic() map[string]interface{} {
	file, err := os.Open("/proc/net/dev") // #nosec G304 -- static system proc path
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	defer func() {
		if err := file.Close(); err != nil {
			// Log error but don't fail since we're returning data
		}
	}()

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

// collectPeerLatencies gets peer latency data from cached WireGuard data
func (c *WSMetricsCollector) collectPeerLatencies() map[string]interface{} {
	// Ensure cache is updated
	c.updateWireGuardCache()

	if c.cachedWgData == nil {
		return map[string]interface{}{
			"latency":         "0.0ms",
			"average_latency": 0.0,
			"active_peers":    0,
			"timestamp":       time.Now(),
		}
	}

	// Count active peers and collect latency from cached data
	activePeerCount := 0
	var totalLatency float64
	var latencyCount int

	for _, iface := range c.cachedWgData.Interfaces {
		for _, peer := range iface.Peers {
			if peer.IsActive {
				activePeerCount++
				if peer.LatencyMs > 0 {
					totalLatency += peer.LatencyMs
					latencyCount++
				}
			}
		}
	}

	// Calculate average latency
	avgLatency := 0.0
	if latencyCount > 0 {
		avgLatency = totalLatency / float64(latencyCount)
	}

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

// collectInterfacePacketLoss calculates packet loss for WireGuard interfaces
func (c *WSMetricsCollector) collectInterfacePacketLoss() map[string]interface{} {
	file, err := os.Open("/proc/net/dev") // #nosec G304 -- static system proc path
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	defer func() {
		if err := file.Close(); err != nil {
			// Log error but don't fail since we're returning data
		}
	}()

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
