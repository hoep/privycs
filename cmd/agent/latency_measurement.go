package main

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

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

// collectPeerLatency pings a peer's IP to measure latency (legacy function - kept for compatibility)
func (c *WSMetricsCollector) collectPeerLatency(allowedIPs string) float64 {
	return c.collectPeerLatencyWithEndpoint(allowedIPs, "")
}

// pingIP pings an IP address and returns latency in milliseconds
func (c *WSMetricsCollector) pingIP(ip string) float64 {
	// 800ms context timeout allows for high-latency servers while keeping collection fast
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()

	// 1 second ping timeout - context will cancel earlier if needed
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

// collectNamespaceLatency pings 1.1.1.1 from inside a network namespace to measure VPN tunnel latency
// This is used for overlay/VPN exit points where the traffic goes through the VPN provider's tunnel
func (c *WSMetricsCollector) collectNamespaceLatency(namespace string) float64 {
	// 800ms context timeout allows for high-latency servers (AU, SA) while keeping collection fast
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()

	// Ping 1.1.1.1 through the VPN tunnel inside the namespace
	cmd := exec.CommandContext(ctx, "sudo", "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "1", "1.1.1.1")
	output, err := cmd.Output()
	if err != nil {
		return 0.0
	}

	// Parse ping output for latency
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "time=") {
			parts := strings.Split(line, "time=")
			if len(parts) > 1 {
				timeStr := strings.Split(parts[1], " ")[0]
				timeStr = strings.TrimSuffix(timeStr, "ms")
				if latency, err := strconv.ParseFloat(timeStr, 64); err == nil {
					logger.Debug("[LatencyMeasurement] Namespace %s latency: %.2f ms", namespace, latency)
					return latency
				}
			}
		}
	}

	return 0.0
}
