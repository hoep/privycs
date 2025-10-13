package vpn

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// getSystemMetrics collects current system performance metrics
func (ws *MetricsWebSocketService) getSystemMetrics() SystemMetrics {
	return SystemMetrics{
		CPU:       ws.getCPUMetrics(),
		Memory:    ws.getMemoryMetrics(),
		Network:   ws.getNetworkMetrics(),
		Disk:      ws.getDiskMetrics(),
		VPN:       ws.getVPNMetrics(),
		Processes: ws.getProcessCount(),
		Uptime:    ws.getSystemUptime(),
		LoadAvg:   ws.getLoadAverage(),
		Timestamp: time.Now(),
	}
}

// getCPUMetrics retrieves CPU usage statistics efficiently
func (ws *MetricsWebSocketService) getCPUMetrics() CPUMetrics {
	data, err := os.ReadFile("/proc/stat") // #nosec G304 -- static system proc path
	if err != nil {
		return CPUMetrics{
			Cores:   runtime.NumCPU(),
			Threads: runtime.NumCPU(),
		}
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) > 0 {
		fields := strings.Fields(lines[0])
		if len(fields) >= 8 {
			user, _ := strconv.ParseUint(fields[1], 10, 64)
			nice, _ := strconv.ParseUint(fields[2], 10, 64)
			system, _ := strconv.ParseUint(fields[3], 10, 64)
			idle, _ := strconv.ParseUint(fields[4], 10, 64)
			iowait, _ := strconv.ParseUint(fields[5], 10, 64)
			irq, _ := strconv.ParseUint(fields[6], 10, 64)
			softirq, _ := strconv.ParseUint(fields[7], 10, 64)

			currentTotal := user + nice + system + idle + iowait + irq + softirq
			currentIdle := idle + iowait
			currentUser := user + nice
			currentSystem := system + irq + softirq

			// Calculate CPU percentage from previous measurement
			if lastCPUTotal > 0 {
				totalDelta := currentTotal - lastCPUTotal
				idleDelta := currentIdle - lastCPUIdle
				userDelta := currentUser - lastCPUUser
				systemDelta := currentSystem - lastCPUSystem

				if totalDelta > 0 {
					cpuUsage := 100.0 * (float64(totalDelta-idleDelta) / float64(totalDelta))
					userUsage := 100.0 * (float64(userDelta) / float64(totalDelta))
					systemUsage := 100.0 * (float64(systemDelta) / float64(totalDelta))
					idleUsage := 100.0 * (float64(idleDelta) / float64(totalDelta))

					// Update previous values for next calculation
					lastCPUTotal = currentTotal
					lastCPUIdle = currentIdle
					lastCPUUser = currentUser
					lastCPUSystem = currentSystem

					return CPUMetrics{
						Usage:   cpuUsage,
						User:    userUsage,
						System:  systemUsage,
						Idle:    idleUsage,
						Cores:   runtime.NumCPU(),
						Threads: runtime.NumCPU(),
					}
				}
			}

			// Initialize previous values on first run
			lastCPUTotal = currentTotal
			lastCPUIdle = currentIdle
			lastCPUUser = currentUser
			lastCPUSystem = currentSystem
		}
	}

	return CPUMetrics{
		Usage:   0.0,
		User:    0.0,
		System:  0.0,
		Idle:    100.0,
		Cores:   runtime.NumCPU(),
		Threads: runtime.NumCPU(),
	}
}

// getMemoryMetrics retrieves memory usage statistics efficiently
func (ws *MetricsWebSocketService) getMemoryMetrics() MemoryMetrics {
	data, err := os.ReadFile("/proc/meminfo") // #nosec G304 -- static system proc path
	if err != nil {
		return MemoryMetrics{}
	}

	memInfo := parseMemInfo(string(data))
	return calculateMemoryMetrics(memInfo)
}

// parseMemInfo parses /proc/meminfo output
func parseMemInfo(output string) map[string]uint64 {
	info := make(map[string]uint64)
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) >= 3 {
			fieldName := strings.TrimSuffix(fields[0], ":")
			if value, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
				info[fieldName] = value * 1024 // Convert KB to bytes
			}
		}
	}
	return info
}

// calculateMemoryMetrics calculates memory usage metrics
func calculateMemoryMetrics(info map[string]uint64) MemoryMetrics {
	total := info["MemTotal"]
	available := info["MemAvailable"]
	used := total - available

	var usedPercent float64
	if total > 0 {
		usedPercent = (float64(used) / float64(total)) * 100
	}

	return MemoryMetrics{
		Total:       total,
		Available:   available,
		Used:        used,
		UsedPercent: usedPercent,
		Free:        info["MemFree"],
		Cached:      info["Cached"],
		Buffers:     info["Buffers"],
	}
}

// getNetworkMetrics retrieves network interface statistics
func (ws *MetricsWebSocketService) getNetworkMetrics() NetworkMetrics {
	cmd := exec.Command("cat", "/proc/net/dev")
	output, err := cmd.Output()
	if err != nil {
		return NetworkMetrics{}
	}

	interfaces, totalRx, totalTx := ws.parseNetworkDevOutput(string(output))
	activeConnections := ws.getActiveNetworkConnections()

	return NetworkMetrics{
		Interfaces:        interfaces,
		TotalRxBytes:      totalRx,
		TotalTxBytes:      totalTx,
		ActiveConnections: activeConnections,
	}
}

func (ws *MetricsWebSocketService) parseNetworkDevOutput(output string) ([]NetworkInterface, uint64, uint64) {
	var interfaces []NetworkInterface
	var totalRx, totalTx uint64

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, ":") && !strings.Contains(line, "Inter-") {
			if iface, rx, tx := ws.parseNetworkLine(line); iface != nil {
				interfaces = append(interfaces, *iface)
				totalRx += rx
				totalTx += tx
			}
		}
	}
	return interfaces, totalRx, totalTx
}

func (ws *MetricsWebSocketService) parseNetworkLine(line string) (*NetworkInterface, uint64, uint64) {
	fields := strings.Fields(line)
	if len(fields) < 10 {
		return nil, 0, 0
	}

	name := strings.TrimSuffix(fields[0], ":")
	rxBytes, _ := strconv.ParseUint(fields[1], 10, 64)
	rxPackets, _ := strconv.ParseUint(fields[2], 10, 64)
	rxErrors, _ := strconv.ParseUint(fields[3], 10, 64)
	txBytes, _ := strconv.ParseUint(fields[9], 10, 64)
	txPackets, _ := strconv.ParseUint(fields[10], 10, 64)
	txErrors, _ := strconv.ParseUint(fields[11], 10, 64)

	iface := &NetworkInterface{
		Name:          name,
		RxBytes:       rxBytes,
		TxBytes:       txBytes,
		RxPackets:     rxPackets,
		TxPackets:     txPackets,
		RxErrors:      rxErrors,
		TxErrors:      txErrors,
		IsUp:          rxBytes > 0 || txBytes > 0,
		InterfaceType: determineInterfaceType(name),
	}
	return iface, rxBytes, txBytes
}

func determineInterfaceType(name string) string {
	if strings.HasPrefix(name, "wg") {
		return "wireguard"
	} else if strings.HasPrefix(name, "lo") {
		return "loopback"
	}
	return "ethernet"
}

// getDiskMetrics retrieves disk usage statistics
func (ws *MetricsWebSocketService) getDiskMetrics() DiskMetrics {
	cmd := exec.Command("df", "-B1", "/")
	output, err := cmd.Output()
	if err != nil {
		return DiskMetrics{}
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) >= 2 {
		fields := strings.Fields(lines[1])
		if len(fields) >= 6 {
			total, _ := strconv.ParseUint(fields[1], 10, 64)
			used, _ := strconv.ParseUint(fields[2], 10, 64)
			available, _ := strconv.ParseUint(fields[3], 10, 64)

			var usedPercent float64
			if total > 0 {
				usedPercent = (float64(used) / float64(total)) * 100
			}

			return DiskMetrics{
				Total:       total,
				Used:        used,
				Available:   available,
				UsedPercent: usedPercent,
			}
		}
	}

	return DiskMetrics{}
}

// getProcessCount counts running processes
func (ws *MetricsWebSocketService) getProcessCount() int {
	cmd := exec.Command("ps", "aux")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	lines := strings.Split(string(output), "\n")
	return len(lines) - 1 // Subtract header line
}

// getSystemUptime retrieves system uptime
func (ws *MetricsWebSocketService) getSystemUptime() string {
	cmd := exec.Command("uptime", "-p")
	output, err := cmd.Output()
	if err != nil {
		return "unknown"
	}

	return strings.TrimSpace(string(output))
}

// getLoadAverage retrieves system load averages
func (ws *MetricsWebSocketService) getLoadAverage() []float64 {
	cmd := exec.Command("cat", "/proc/loadavg")
	output, err := cmd.Output()
	if err != nil {
		return []float64{0, 0, 0}
	}

	fields := strings.Fields(string(output))
	if len(fields) >= 3 {
		load1, _ := strconv.ParseFloat(fields[0], 64)
		load5, _ := strconv.ParseFloat(fields[1], 64)
		load15, _ := strconv.ParseFloat(fields[2], 64)
		return []float64{load1, load5, load15}
	}

	return []float64{0, 0, 0}
}

// getActiveNetworkConnections counts active TCP/UDP connections efficiently
func (ws *MetricsWebSocketService) getActiveNetworkConnections() int {
	connections := 0
	tcpCount := 0
	tcp6Count := 0
	udpCount := 0

	// Count TCP connections directly from /proc/net/tcp (state 01 = ESTABLISHED)
	if data, err := os.ReadFile("/proc/net/tcp"); err == nil { // #nosec G304 -- static system proc path
		lines := strings.Split(string(data), "\n")
		for _, line := range lines[1:] { // Skip header
			if strings.Contains(line, " 01 ") {
				tcpCount++
			}
		}
		connections += tcpCount
	}

	// Count TCP6 connections if available
	if data, err := os.ReadFile("/proc/net/tcp6"); err == nil { // #nosec G304 -- static system proc path
		lines := strings.Split(string(data), "\n")
		for _, line := range lines[1:] { // Skip header
			if strings.Contains(line, " 01 ") {
				tcp6Count++
			}
		}
		connections += tcp6Count
	}

	// Count UDP connections (active sockets)
	if data, err := os.ReadFile("/proc/net/udp"); err == nil { // #nosec G304 -- static system proc path
		lines := strings.Split(string(data), "\n")
		udpCount = len(lines) - 2 // Subtract header and empty line
		if udpCount < 0 {
			udpCount = 0
		}
		connections += udpCount
	}

	return connections
}
