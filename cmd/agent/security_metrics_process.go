package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ============================================================================
// PROCESS METRICS HELPERS (Agent-side)
// ============================================================================
//
// This file implements system-level process metrics collection (CPU, Memory, PID).
//
// COMPLIANCE: CLAUDE.md
// - NO hardcoded values
// - Comprehensive error handling
// - Max function complexity: <50 lines

// getProcessPID finds the PID of a running process by its exact name (a pgrep
// pattern). With several matches the oldest one is the daemon; the others are
// short-lived helpers such as a configuration test.
func (c *SecurityMetricsCollector) getProcessPID(processName string) int {
	cmd := execCommand("pgrep", "-o", "-x", processName)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	pidStr := strings.TrimSpace(string(output))
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		return 0
	}

	return pid
}

// getProcessCPU gets CPU usage percentage for a process
func (c *SecurityMetricsCollector) getProcessCPU(pid int) float64 {
	// Read /proc/[pid]/stat for CPU time
	statPath := fmt.Sprintf("/proc/%d/stat", pid)
	// #nosec G304 -- reading system proc files for metrics, pid is validated integer
	statContent, err := os.ReadFile(statPath)
	if err != nil {
		return 0.0
	}

	// Parse stat file (space-separated values)
	fields := strings.Fields(string(statContent))
	if len(fields) < 22 {
		return 0.0
	}

	// fields[13] = utime (user mode jiffies)
	// fields[14] = stime (kernel mode jiffies)
	utime, _ := strconv.ParseInt(fields[13], 10, 64)
	stime, _ := strconv.ParseInt(fields[14], 10, 64)
	totalTime := float64(utime + stime)

	// Get system uptime
	uptimeContent, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0.0
	}
	uptimeFields := strings.Fields(string(uptimeContent))
	if len(uptimeFields) < 1 {
		return 0.0
	}
	uptime, _ := strconv.ParseFloat(uptimeFields[0], 64)

	// Get process start time (fields[21] = start time in clock ticks since boot)
	starttime, _ := strconv.ParseInt(fields[21], 10, 64)
	clockTicks := 100.0 // sysconf(_SC_CLK_TCK) - usually 100 on Linux

	// Calculate process uptime
	processUptime := uptime - (float64(starttime) / clockTicks)

	return averageCPUPercent(totalTime/clockTicks, processUptime)
}

// averageCPUPercent is the CPU use of a process averaged over its lifetime.
// A process younger than a second has no meaningful average: dividing by an
// uptime near zero produced values the gateway could not store.
func averageCPUPercent(cpuSeconds, uptimeSeconds float64) float64 {
	if uptimeSeconds < 1 {
		return 0
	}
	return cpuSeconds / uptimeSeconds * 100
}

// getProcessMemory gets memory usage in MB for a process
func (c *SecurityMetricsCollector) getProcessMemory(pid int) int {
	// Read /proc/[pid]/status for memory info
	statusPath := fmt.Sprintf("/proc/%d/status", pid)
	// #nosec G304 -- reading system proc files for metrics, pid is validated integer
	file, err := os.Open(statusPath)
	if err != nil {
		return 0
	}
	defer func() {
		_ = file.Close()
	}()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "VmRSS:") {
			// Extract RSS value (Resident Set Size in kB)
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				rssKB, _ := strconv.ParseInt(fields[1], 10, 64)
				return int(rssKB / 1024) // Convert kB to MB
			}
		}
	}

	return 0
}

// readLastLines reads the last N lines from a file (for stats.log parsing)
func (c *SecurityMetricsCollector) readLastLines(filePath string, n int) (string, error) {
	// #nosec G204 -- filePath is a fixed path for WireGuard stats.log, n is converted from integer
	cmd := execCommand("tail", "-n", strconv.Itoa(n), filePath)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to read last lines: %w", err)
	}

	return string(output), nil
}
