package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// updateExternalLatency tests connectivity to external providers in parallel
func (smc *SystemMetricsChecker) updateExternalLatency() {
	var wg sync.WaitGroup

	for i := range smc.latencyProviders {
		wg.Add(1)
		go func(provider *LatencyProvider) {
			defer wg.Done()
			provider.Latency = smc.pingHost(provider.Host)
		}(&smc.latencyProviders[i])
	}

	wg.Wait()
}

// pingHost tests connectivity to external host
func (smc *SystemMetricsChecker) pingHost(host string) float64 {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("ping", "-c", "1", "-W", "2", host)
	output, err := cmd.Output()
	if err != nil {
		return 0.0 // Connection failed
	}

	return smc.parseLatencyFromPingOutput(string(output))
}

// parseLatencyFromPingOutput extracts latency from ping command output
func (smc *SystemMetricsChecker) parseLatencyFromPingOutput(output string) float64 {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		// Look for line containing "time=" (e.g., "64 bytes from 1.1.1.1: icmp_seq=1 ttl=59 time=15.2 ms")
		if strings.Contains(line, "time=") {
			parts := strings.Split(line, "time=")
			if len(parts) > 1 {
				timePart := strings.TrimSpace(parts[1])
				// Remove "ms" suffix
				timePart = strings.Replace(timePart, "ms", "", -1)
				timePart = strings.TrimSpace(timePart)

				if latency, err := strconv.ParseFloat(timePart, 64); err == nil {
					return latency
				}
			}
		}
	}
	return 0.0
}

// getActiveNetworkConnections counts active TCP/UDP connections for the Gateway server
func (smc *SystemMetricsChecker) getActiveNetworkConnections() int {
	connections := 0
	tcpCount := 0
	tcp6Count := 0
	udpCount := 0

	// Count TCP connections directly from /proc/net/tcp (state 01 = ESTABLISHED)
	if data, err := os.ReadFile("/proc/net/tcp"); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines[1:] { // Skip header
			if strings.Contains(line, " 01 ") {
				tcpCount++
			}
		}
		connections += tcpCount
	}

	// Count TCP6 connections if available
	if data, err := os.ReadFile("/proc/net/tcp6"); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines[1:] { // Skip header
			if strings.Contains(line, " 01 ") {
				tcp6Count++
			}
		}
		connections += tcp6Count
	}

	// Count UDP connections (active sockets)
	if data, err := os.ReadFile("/proc/net/udp"); err == nil {
		lines := strings.Split(string(data), "\n")
		udpCount = len(lines) - 2 // Subtract header and empty line
		if udpCount < 0 {
			udpCount = 0
		}
		connections += udpCount
	}

	return connections
}

// DEPRECATED: Direct WireGuard access removed - VPN metrics come from agents only
// The gateway should NEVER directly read WireGuard data
// All VPN metrics are collected by agents and sent to gateway for DB storage
func (smc *SystemMetricsChecker) getWireGuardPeerCount() int {
	// This function should not be used anymore
	// VPN data comes from agents via WebSocket
	return 0
}

// getVPNPeerCountFromAgents retrieves VPN peer count from connected agents
func (smc *SystemMetricsChecker) getVPNPeerCountFromAgents() int {
	// This will query agent metrics from database
	// For now returns 0 as agents report their own metrics
	return 0
}

// getCPUUsageFromProc reads CPU usage directly from /proc/stat like `top` does
// Returns average CPU usage as percentage (0-100)
func getCPUUsageFromProc() float64 {
	// Read /proc/stat twice with 1 second interval
	stat1, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0.0
	}

	time.Sleep(time.Second)

	stat2, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0.0
	}

	// Parse CPU line: "cpu  user nice system idle iowait irq softirq steal guest guest_nice"
	getCPUTime := func(data []byte) (idle, total uint64) {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "cpu ") {
				fields := strings.Fields(line)
				if len(fields) < 5 {
					return 0, 0
				}

				user, _ := strconv.ParseUint(fields[1], 10, 64)
				nice, _ := strconv.ParseUint(fields[2], 10, 64)
				system, _ := strconv.ParseUint(fields[3], 10, 64)
				idle, _ = strconv.ParseUint(fields[4], 10, 64)
				iowait, _ := strconv.ParseUint(fields[5], 10, 64)

				// Total = user + nice + system + idle + iowait + irq + softirq
				total = user + nice + system + idle + iowait
				if len(fields) > 6 {
					irq, _ := strconv.ParseUint(fields[6], 10, 64)
					total += irq
				}
				if len(fields) > 7 {
					softirq, _ := strconv.ParseUint(fields[7], 10, 64)
					total += softirq
				}

				return idle, total
			}
		}
		return 0, 0
	}

	idle1, total1 := getCPUTime(stat1)
	idle2, total2 := getCPUTime(stat2)

	if total2 <= total1 {
		return 0.0
	}

	// Calculate CPU usage percentage
	idleDiff := idle2 - idle1
	totalDiff := total2 - total1

	cpuUsage := 100.0 * (1.0 - float64(idleDiff)/float64(totalDiff))
	return cpuUsage
}
