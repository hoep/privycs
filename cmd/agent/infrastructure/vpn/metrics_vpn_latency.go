package vpn

import (
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// calculateAverageLatency calculates average latency for connected WireGuard peers with caching
func (ws *MetricsWebSocketService) calculateAverageLatency() int {
	// Load gateways from configuration with fallback
	gateways, err := loadNetworkConstants()
	if err != nil {
		gateways = loadFallbackGateways()
	}

	// Validate ping command
	if err := security.ValidateCommand("ping"); err != nil {
		return lastVPNLatency
	}

	for _, gateway := range gateways {
		pingArgs := []string{"-c", "1", "-W", "1", gateway}
		if err := security.ValidateArguments(pingArgs); err != nil {
			continue
		}
		pingCmd := exec.Command("ping", pingArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
		if pingOutput, pingErr := pingCmd.Output(); pingErr == nil {
			pingLines := strings.Split(string(pingOutput), "\n")
			for _, pingLine := range pingLines {
				if strings.Contains(pingLine, "time=") {
					parts := strings.Split(pingLine, "time=")
					if len(parts) > 1 {
						timeStr := strings.Split(parts[1], " ")[0]
						if latencyFloat, parseErr := strconv.ParseFloat(timeStr, 64); parseErr == nil {
							return int(latencyFloat)
						}
					}
				}
			}
		}
	}

	// Return current cached value immediately
	return lastVPNLatency
}

// calculateLatencyAsync performs ping calculation in background
func (ws *MetricsWebSocketService) calculateLatencyAsync(startTime time.Time) {
	lastLatencyCheck = startTime

	// Get active WireGuard peer IPs
	peerIPs := ws.getActivePeerIPs()

	// Add discovered subnet gateways for routing interfaces
	routingGateways := ws.getSubnetGateways("wgRouter1", ws.getRoutingSubnets("wgRouter1"))
	peerIPs = append(peerIPs, routingGateways...)

	if len(peerIPs) == 0 {
		// Load fallback targets from configuration
		if fallbackTargets, err := vpnConfigLoader.LoadFallbackTargets(); err == nil {
			peerIPs = fallbackTargets
		}
	}

	var totalLatency float64
	var count int

	for _, target := range peerIPs {
		latency := ws.pingTarget(target)
		if latency > 0 {
			totalLatency += latency
			count++
		}
	}

	if count > 0 {
		lastVPNLatency = int(totalLatency / float64(count))
	} else {
	}
}

// pingTarget pings a single target and returns average latency
func (ws *MetricsWebSocketService) pingTarget(target string) float64 {
	// Validate ping command
	if err := security.ValidateCommand("ping"); err != nil {
		return 0
	}

	args := []string{"-c", "1", "-W", "1", target}
	if err := security.ValidateArguments(args); err != nil {
		return 0
	}

	cmd := exec.Command("ping", args...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	return ws.parseLatencyFromPingOutput(string(output))
}

// parseLatencyFromPingOutput extracts average latency from ping output
func (ws *MetricsWebSocketService) parseLatencyFromPingOutput(output string) float64 {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if !strings.Contains(line, "min/avg/max") {
			continue
		}

		parts := strings.Split(line, "=")
		if len(parts) < 2 {
			continue
		}

		return ws.extractAverageLatency(parts[1])
	}
	return 0
}

// extractAverageLatency extracts average from ping statistics line
func (ws *MetricsWebSocketService) extractAverageLatency(statLine string) float64 {
	values := strings.TrimSpace(statLine)
	values = strings.TrimSuffix(values, " ms")
	nums := strings.Split(values, "/")

	if len(nums) >= 2 {
		if avg, err := strconv.ParseFloat(nums[1], 64); err == nil {
			return avg
		}
	}
	return 0
}

// getActivePeerIPs extracts IP addresses from active WireGuard + AmneziaWG peers.
// `wg` and `awg` use separate netlink families so we run both and merge output.
func (ws *MetricsWebSocketService) getActivePeerIPs() []string {
	wgOut, _ := exec.Command("sudo", "wg", "show", "all").Output()
	awgOut, _ := exec.Command("sudo", "awg", "show", "all").Output()
	combined := string(wgOut) + "\n" + string(awgOut)
	if combined == "\n" {
		return nil
	}
	return ws.parseActivePeerIPs(strings.Split(combined, "\n"))
}

// parseActivePeerIPs parses wg output to extract active peer IPs
func (ws *MetricsWebSocketService) parseActivePeerIPs(lines []string) []string {
	var peerIPs []string
	var isActivePeer bool
	var currentPeerIPs []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		peerIPs, isActivePeer, currentPeerIPs = ws.processPeerLine(
			line, peerIPs, isActivePeer, currentPeerIPs)
	}

	// Handle last peer after the loop
	if isActivePeer && len(currentPeerIPs) > 0 {
		peerIPs = append(peerIPs, currentPeerIPs...)
		for range currentPeerIPs {
		}
	}

	return peerIPs
}

// processPeerLine processes a single line from wg output for peer IP extraction
func (ws *MetricsWebSocketService) processPeerLine(line string, peerIPs []string,
	isActivePeer bool, currentPeerIPs []string) ([]string, bool, []string) {
	if strings.HasPrefix(line, "peer: ") {
		// When starting a new peer, add previous peer's IPs if it was active
		if isActivePeer && len(currentPeerIPs) > 0 {
			peerIPs = append(peerIPs, currentPeerIPs...)
			for range currentPeerIPs {
			}
		}
		isActivePeer = false
		currentPeerIPs = nil
	} else if strings.HasPrefix(line, "allowed ips: ") {
		currentPeerIPs = ws.extractAllowedIPs(line)
	} else if strings.HasPrefix(line, "latest handshake: ") {
		handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
		if ws.isRecentHandshake(handshakeStr) {
			isActivePeer = true
		}
	}
	return peerIPs, isActivePeer, currentPeerIPs
}

// extractAllowedIPs extracts pingable host IPs from allowed ips line
func (ws *MetricsWebSocketService) extractAllowedIPs(line string) []string {
	var currentPeerIPs []string
	allowedIPs := strings.TrimPrefix(line, "allowed ips: ")
	ipList := strings.Split(allowedIPs, ", ")

	for _, ipRange := range ipList {
		if !strings.Contains(ipRange, "/") || strings.Contains(ipRange, ":") {
			continue
		}

		parts := strings.Split(ipRange, "/")
		ip := parts[0]
		subnet := parts[1]

		if subnet == "32" && (strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "192.168.")) {
			currentPeerIPs = append(currentPeerIPs, ip)
		} else if subnet != "32" {
		}
	}

	return currentPeerIPs
}
