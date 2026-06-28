package main

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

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

// collectPeerLatencyWithEndpoint pings router gateway behind VPN tunnel or client allowed IP
func (c *WSMetricsCollector) collectPeerLatencyWithEndpoint(allowedIPs, endpoint string) float64 {
	if allowedIPs == "" || allowedIPs == "(none)" {
		return 0.0
	}

	ips := strings.Split(allowedIPs, ",")
	for _, ip := range ips {
		ip = strings.TrimSpace(ip)
		if latency := c.pingAllowedIP(ip); latency > 0 {
			return latency
		}
	}
	return 0.0
}

// pingAllowedIP determines ping target based on IP type and pings it
func (c *WSMetricsCollector) pingAllowedIP(ip string) float64 {
	if strings.Contains(ip, "/32") || strings.Contains(ip, "/128") {
		return c.pingClientPeer(ip)
	}
	if strings.Contains(ip, "/24") || strings.Contains(ip, "/16") {
		return c.pingRouterGateway(ip)
	}
	return 0.0
}

// pingClientPeer pings single host IP directly through VPN tunnel
func (c *WSMetricsCollector) pingClientPeer(ip string) float64 {
	targetIP := strings.Split(ip, "/")[0]
	return c.pingIP(targetIP)
}

// pingRouterGateway discovers and pings gateway behind VPN tunnel
func (c *WSMetricsCollector) pingRouterGateway(ip string) float64 {
	networkIP := strings.Split(ip, "/")[0]
	if !strings.HasSuffix(networkIP, ".0") {
		return 0.0
	}

	baseIP := strings.TrimSuffix(networkIP, ".0")
	candidates := []string{baseIP + ".254", baseIP + ".1"}

	for _, candidate := range candidates {
		if latency := c.pingIP(candidate); latency > 0 {
			return latency
		}
	}
	return 0.0
}

// pingIP pings an IP address and returns latency in milliseconds
func (c *WSMetricsCollector) pingIP(ip string) float64 {
	// 500ms context timeout - with 30 parallel workers, most pings complete quickly
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	// 1 second ping timeout - context will cancel earlier if needed
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "ping", "-c", "1", "-W", "1", ip)
	output, err := cmd.Output()
	if err != nil {
		return 0.0
	}

	// Parse ping output for latency
	// Look for "time=X.Xms" pattern
	outputStr := string(output)
	lines := strings.Split(outputStr, "\n")
	for _, line := range lines {
		if strings.Contains(line, "time=") {
			parts := strings.Split(line, "time=")
			if len(parts) > 1 {
				timeStr := strings.Split(parts[1], " ")[0]
				timeStr = strings.TrimSuffix(timeStr, "ms")
				if latency, err := strconv.ParseFloat(timeStr, 64); err == nil {
					return latency
				}
			}
		}
	}

	return 0.0
}

// collectNamespaceLatency measures VPN tunnel latency via ns-checker subprocess.
func (c *WSMetricsCollector) collectNamespaceLatency(namespace string) float64 {
	ok, latency := GetNSChecker().Check(namespace, "1.1.1.1:443", 500*time.Millisecond)
	if ok {
		logger.Debug("[LatencyMeasurement] Namespace %s latency: %.2f ms", namespace, latency)
		return latency
	}
	return 0.0
}
