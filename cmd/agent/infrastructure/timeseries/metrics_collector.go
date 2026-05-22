package timeseries

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
	_ "github.com/lib/pq"
)

// CPUStat represents CPU statistics from /proc/stat
type CPUStat struct {
	user      int64
	nice      int64
	system    int64
	idle      int64
	iowait    int64
	irq       int64
	softirq   int64
	steal     int64
	guest     int64
	guestNice int64
}

// MetricsCollector handles writing time-series metrics to PostgreSQL/TimescaleDB
type MetricsCollector struct {
	db       *sql.DB
	agentID  string
	interval time.Duration
	stopChan chan struct{}

	// CPU tracking for delta calculation
	lastCPUStat *CPUStat
	cpuMutex    sync.Mutex
}

// NetworkMetric represents a timestamped network interface measurement
type NetworkMetric struct {
	Time               time.Time
	AgentID            string
	InterfaceName      string
	RxBytes            int64
	TxBytes            int64
	RxPackets          int64
	TxPackets          int64
	InterfaceStatus    string
	InterfaceSpeedMbps int
	SystemUptime       int
}

// SystemMetric represents a timestamped system-wide measurement
// CPUMetrics holds CPU-related metrics
type CPUMetrics struct {
	UsagePercent float64
	Cores        int
}

// MemoryMetrics holds memory-related metrics
type MemoryMetrics struct {
	TotalBytes     int64
	UsedBytes      int64
	AvailableBytes int64
	UsedPercent    float64
}

// NetworkTotalMetrics holds network totals
type NetworkTotalMetrics struct {
	TotalRxBytes      int64
	TotalTxBytes      int64
	ActiveConnections int
	InterfacesCount   int
}

// VPNMetrics holds VPN-related metrics
type VPNMetrics struct {
	ActiveConnections int
	TotalPeers        int
	InterfacesCount   int
}

// LoadAverageMetrics holds system load averages
type LoadAverageMetrics struct {
	LoadAvg1m  float64
	LoadAvg5m  float64
	LoadAvg15m float64
}

// SystemMetric holds aggregated system metrics
type SystemMetric struct {
	Time            time.Time
	AgentID         string
	CPU             CPUMetrics
	Memory          MemoryMetrics
	NetworkTotal    NetworkTotalMetrics
	VPN             VPNMetrics
	LoadAverage     LoadAverageMetrics
	UptimeSeconds   int
	SystemProcesses int
}

// NewMetricsCollector creates a new time-series metrics collector
func NewMetricsCollector(dbConnString, agentID string, collectionInterval time.Duration) (*MetricsCollector, error) {
	db, err := sql.Open("postgres", dbConnString)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	collector := &MetricsCollector{
		db:       db,
		agentID:  agentID,
		interval: collectionInterval,
		stopChan: make(chan struct{}),
	}

	// log.Printf("Metrics collector initialized for agent %s with %v interval", agentID, collectionInterval)
	return collector, nil
}

// Start begins the metrics collection process
func (mc *MetricsCollector) Start() {
	// log.Printf("Starting metrics collection for agent %s", mc.agentID)

	ticker := time.NewTicker(mc.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := mc.collectAndStore(); err != nil {
				// logger.Error("collecting metrics: %v", err)
			}
		case <-mc.stopChan:
			// log.Printf("Stopping metrics collection for agent %s", mc.agentID)
			return
		}
	}
}

// Stop stops the metrics collection
func (mc *MetricsCollector) Stop() {
	close(mc.stopChan)
	if mc.db != nil {
		if err := mc.db.Close(); err != nil {
			logger.Warning("Failed to close metrics database: %v", err)
		}
	}
}

// collectAndStore collects current metrics and stores them in the database
func (mc *MetricsCollector) collectAndStore() error {
	now := time.Now()

	// Collect network interface metrics
	networkMetrics, err := mc.collectNetworkMetrics(now)
	if err != nil {
		// logger.Error("collecting network metrics: %v", err)
	} else {
		for _, metric := range networkMetrics {
			if err := mc.storeNetworkMetric(metric); err != nil {
				// logger.Error("storing network metric: %v", err)
			}
		}
	}

	// Collect system-wide metrics
	systemMetric, err := mc.collectSystemMetrics(now)
	if err != nil {
		// logger.Error("collecting system metrics: %v", err)
	} else {
		if err := mc.storeSystemMetric(systemMetric); err != nil {
			// logger.Error("storing system metric: %v", err)
		}
	}

	return nil
}

// getInterfaceStatus returns the operational status of a network interface
func getInterfaceStatus(interfaceName string) string {
	// Validate interface name to prevent path traversal
	if err := security.ValidateInterface(interfaceName); err != nil {
		return "down"
	}
	// Read sysfs directly (no shell)
	path := fmt.Sprintf("/sys/class/net/%s/operstate", interfaceName)
	// #nosec G304 G703 -- interfaceName validated by security.ValidateInterface above
	data, err := os.ReadFile(path)
	if err != nil {
		return "down"
	}
	if strings.TrimSpace(string(data)) == "up" {
		return "up"
	}
	return "down"
}

// getInterfaceSpeed returns the speed in Mbps for a network interface
func getInterfaceSpeed(interfaceName string) int {
	// Validate interface name to prevent path traversal
	if err := security.ValidateInterface(interfaceName); err != nil {
		return 0
	}
	// Read sysfs directly (no shell)
	path := fmt.Sprintf("/sys/class/net/%s/speed", interfaceName)
	// #nosec G304 G703 -- interfaceName validated by security.ValidateInterface above
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	if s, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
		return s
	}
	return 0
}

// collectNetworkMetrics collects current network interface metrics
func (mc *MetricsCollector) collectNetworkMetrics(timestamp time.Time) ([]NetworkMetric, error) {
	var metrics []NetworkMetric

	// Read /proc/net/dev directly (no shell)
	procData, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc/net/dev: %w", err)
	}

	allLines := strings.Split(strings.TrimSpace(string(procData)), "\n")
	// Skip first 2 header lines (equivalent to tail -n +3)
	var lines []string
	if len(allLines) > 2 {
		lines = allLines[2:]
	}
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 17 {
			continue
		}

		interfaceName := strings.TrimSuffix(fields[0], ":")
		if interfaceName == "lo" {
			continue
		}

		rxBytes, _ := strconv.ParseInt(fields[1], 10, 64)
		rxPackets, _ := strconv.ParseInt(fields[2], 10, 64)
		txBytes, _ := strconv.ParseInt(fields[9], 10, 64)
		txPackets, _ := strconv.ParseInt(fields[10], 10, 64)

		metrics = append(metrics, NetworkMetric{
			Time:               timestamp,
			AgentID:            mc.agentID,
			InterfaceName:      interfaceName,
			RxBytes:            rxBytes,
			TxBytes:            txBytes,
			RxPackets:          rxPackets,
			TxPackets:          txPackets,
			InterfaceStatus:    getInterfaceStatus(interfaceName),
			InterfaceSpeedMbps: getInterfaceSpeed(interfaceName),
			SystemUptime:       mc.getSystemUptimeSeconds(),
		})
	}

	return metrics, nil
}

// collectSystemMetrics collects system-wide metrics
func (mc *MetricsCollector) collectSystemMetrics(timestamp time.Time) (SystemMetric, error) {
	// Use htop/free/Proxmox compatible memory calculation
	memTotal, memUsed, memAvailable := mc.getMemoryStats()

	var memUsedPercent float64
	if memTotal > 0 {
		memUsedPercent = float64(memUsed) / float64(memTotal) * 100.0
	}

	rxBytes, txBytes := mc.getTotalNetworkBytes()
	loadAvg1, loadAvg5, loadAvg15 := mc.getLoadAverages()

	return SystemMetric{
		Time:    timestamp,
		AgentID: mc.agentID,
		CPU: CPUMetrics{
			UsagePercent: mc.getCPUUsage(),
			Cores:        mc.getCPUCores(),
		},
		Memory: MemoryMetrics{
			TotalBytes:     memTotal,
			UsedBytes:      memUsed,
			AvailableBytes: memAvailable,
			UsedPercent:    memUsedPercent,
		},
		NetworkTotal: NetworkTotalMetrics{
			TotalRxBytes:      rxBytes,
			TotalTxBytes:      txBytes,
			ActiveConnections: mc.getActiveConnections(),
			InterfacesCount:   mc.getNetworkInterfacesCount(),
		},
		VPN: VPNMetrics{
			ActiveConnections: mc.getVPNActiveConnections(),
			TotalPeers:        mc.getVPNTotalPeers(),
			InterfacesCount:   mc.getVPNInterfacesCount(),
		},
		LoadAverage: LoadAverageMetrics{
			LoadAvg1m:  loadAvg1,
			LoadAvg5m:  loadAvg5,
			LoadAvg15m: loadAvg15,
		},
		UptimeSeconds:   mc.getSystemUptimeSeconds(),
		SystemProcesses: mc.getProcessCount(),
	}, nil
}

// storeNetworkMetric stores a network metric in the database
func (mc *MetricsCollector) storeNetworkMetric(metric NetworkMetric) error {
	// Skip database operations in WebSocket-only mode
	if mc.db == nil {
		return nil
	}

	query := `
		INSERT INTO network_metrics_timeseries (
			time, agent_id, interface_name, rx_bytes, tx_bytes, rx_packets, tx_packets,
			interface_status, interface_speed_mbps, system_uptime_seconds
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
			rx_bytes = EXCLUDED.rx_bytes,
			tx_bytes = EXCLUDED.tx_bytes,
			rx_packets = EXCLUDED.rx_packets,
			tx_packets = EXCLUDED.tx_packets,
			interface_status = EXCLUDED.interface_status,
			interface_speed_mbps = EXCLUDED.interface_speed_mbps,
			system_uptime_seconds = EXCLUDED.system_uptime_seconds
	`

	_, err := mc.db.Exec(query,
		metric.Time, metric.AgentID, metric.InterfaceName,
		metric.RxBytes, metric.TxBytes, metric.RxPackets, metric.TxPackets,
		metric.InterfaceStatus, metric.InterfaceSpeedMbps, metric.SystemUptime,
	)

	return err
}

// storeSystemMetric stores a system metric in the database
func (mc *MetricsCollector) storeSystemMetric(metric SystemMetric) error {
	// Skip database operations in WebSocket-only mode
	if mc.db == nil {
		return nil
	}

	query := `
		INSERT INTO system_metrics_timeseries (
			time, agent_id, cpu_usage_percent, cpu_cores,
			memory_total_bytes, memory_used_bytes, memory_available_bytes, memory_used_percent,
			network_total_rx_bytes, network_total_tx_bytes, network_active_connections, network_interfaces_count,
			vpn_active_connections, vpn_total_peers, vpn_interfaces_count,
			system_uptime_seconds, system_load_avg_1m, system_load_avg_5m, system_load_avg_15m, system_processes
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
		ON CONFLICT (time, agent_id) DO UPDATE SET
			cpu_usage_percent = EXCLUDED.cpu_usage_percent,
			cpu_cores = EXCLUDED.cpu_cores,
			memory_total_bytes = EXCLUDED.memory_total_bytes,
			memory_used_bytes = EXCLUDED.memory_used_bytes,
			memory_available_bytes = EXCLUDED.memory_available_bytes,
			memory_used_percent = EXCLUDED.memory_used_percent,
			network_total_rx_bytes = EXCLUDED.network_total_rx_bytes,
			network_total_tx_bytes = EXCLUDED.network_total_tx_bytes,
			network_active_connections = EXCLUDED.network_active_connections,
			network_interfaces_count = EXCLUDED.network_interfaces_count,
			vpn_active_connections = EXCLUDED.vpn_active_connections,
			vpn_total_peers = EXCLUDED.vpn_total_peers,
			vpn_interfaces_count = EXCLUDED.vpn_interfaces_count,
			system_uptime_seconds = EXCLUDED.system_uptime_seconds,
			system_load_avg_1m = EXCLUDED.system_load_avg_1m,
			system_load_avg_5m = EXCLUDED.system_load_avg_5m,
			system_load_avg_15m = EXCLUDED.system_load_avg_15m,
			system_processes = EXCLUDED.system_processes
	`

	_, err := mc.db.Exec(query,
		metric.Time, metric.AgentID,
		metric.CPU.UsagePercent, metric.CPU.Cores,
		metric.Memory.TotalBytes, metric.Memory.UsedBytes, metric.Memory.AvailableBytes, metric.Memory.UsedPercent,
		metric.NetworkTotal.TotalRxBytes, metric.NetworkTotal.TotalTxBytes, metric.NetworkTotal.ActiveConnections, metric.NetworkTotal.InterfacesCount,
		metric.VPN.ActiveConnections, metric.VPN.TotalPeers, metric.VPN.InterfacesCount,
		metric.UptimeSeconds, metric.LoadAverage.LoadAvg1m, metric.LoadAverage.LoadAvg5m, metric.LoadAverage.LoadAvg15m, metric.SystemProcesses,
	)

	return err
}

// Helper methods for collecting system metrics (reuse existing implementations)

func (mc *MetricsCollector) getCPUUsage() float64 {
	mc.cpuMutex.Lock()
	defer mc.cpuMutex.Unlock()

	// Get current CPU stats from /proc/stat
	currentStat := mc.getCurrentCPUStat()
	if currentStat == nil {
		return 0.0
	}

	// If we don't have previous stats, store current and return 0
	if mc.lastCPUStat == nil {
		mc.lastCPUStat = currentStat
		return 0.0
	}

	// Calculate delta values
	prevIdle := mc.lastCPUStat.idle + mc.lastCPUStat.iowait
	currentIdle := currentStat.idle + currentStat.iowait

	prevNonIdle := mc.lastCPUStat.user + mc.lastCPUStat.nice + mc.lastCPUStat.system +
		mc.lastCPUStat.irq + mc.lastCPUStat.softirq + mc.lastCPUStat.steal
	currentNonIdle := currentStat.user + currentStat.nice + currentStat.system +
		currentStat.irq + currentStat.softirq + currentStat.steal

	prevTotal := prevIdle + prevNonIdle
	currentTotal := currentIdle + currentNonIdle

	// Calculate usage percentage
	totalDelta := currentTotal - prevTotal
	idleDelta := currentIdle - prevIdle

	var cpuUsage float64
	if totalDelta > 0 {
		cpuUsage = float64(totalDelta-idleDelta) / float64(totalDelta) * 100.0
	}

	// Store current stats for next calculation
	mc.lastCPUStat = currentStat

	return cpuUsage
}

func (mc *MetricsCollector) getCurrentCPUStat() *CPUStat {
	// Read /proc/stat directly (no shell)
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return nil
	}

	// Get first line only (equivalent to head -1)
	line := strings.TrimSpace(strings.SplitN(string(data), "\n", 2)[0])
	fields := strings.Fields(line)
	if len(fields) < 11 {
		return nil
	}

	// Parse CPU stats (skip "cpu" field at index 0)
	stat := &CPUStat{}
	stat.user, _ = strconv.ParseInt(fields[1], 10, 64)
	stat.nice, _ = strconv.ParseInt(fields[2], 10, 64)
	stat.system, _ = strconv.ParseInt(fields[3], 10, 64)
	stat.idle, _ = strconv.ParseInt(fields[4], 10, 64)
	stat.iowait, _ = strconv.ParseInt(fields[5], 10, 64)
	stat.irq, _ = strconv.ParseInt(fields[6], 10, 64)
	stat.softirq, _ = strconv.ParseInt(fields[7], 10, 64)
	stat.steal, _ = strconv.ParseInt(fields[8], 10, 64)
	stat.guest, _ = strconv.ParseInt(fields[9], 10, 64)
	stat.guestNice, _ = strconv.ParseInt(fields[10], 10, 64)

	return stat
}

func (mc *MetricsCollector) getCPUCores() int {
	cmd := exec.Command("nproc")
	output, err := cmd.Output()
	if err != nil {
		return 1
	}
	cores, _ := strconv.Atoi(strings.TrimSpace(string(output)))
	return cores
}

func (mc *MetricsCollector) getTotalMemory() int64 {
	return mc.readMeminfoField("MemTotal")
}

func (mc *MetricsCollector) getFreeMemory() int64 {
	return mc.readMeminfoField("MemFree")
}

// readMeminfoField reads a single field from /proc/meminfo and returns value in bytes
func (mc *MetricsCollector) readMeminfoField(field string) int64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	prefix := field + ":"
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, prefix) {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				val, _ := strconv.ParseInt(fields[1], 10, 64)
				return val * 1024 // kB to bytes
			}
		}
	}
	return 0
}

// getMemoryStats reads memory directly from /proc/meminfo using htop/free/Proxmox formula
// Used = MemTotal - MemFree - Buffers - Cached - SReclaimable
// For virtualized environments (Proxmox/LXC), fallback calculations are applied
func (mc *MetricsCollector) getMemoryStats() (total int64, used int64, available int64) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, 0
	}

	// Parse all relevant fields from /proc/meminfo
	memFields := make(map[string]int64)
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			key := strings.TrimSuffix(parts[0], ":")
			val, _ := strconv.ParseInt(parts[1], 10, 64)
			memFields[key] = val
		}
	}

	totalKB := memFields["MemTotal"]
	freeKB := memFields["MemFree"]
	buffersKB := memFields["Buffers"]
	cachedKB := memFields["Cached"]
	sreclaimableKB := memFields["SReclaimable"]
	availableKB := memFields["MemAvailable"]

	// Primary calculation like htop/free
	usedKB := totalKB - freeKB - buffersKB - cachedKB - sreclaimableKB

	// Fallback for virtualized environments where primary calc goes negative
	if usedKB <= 0 && availableKB > 0 && availableKB <= totalKB {
		usedKB = totalKB - availableKB
	}

	// Last resort: simple total - free minus caches
	if usedKB <= 0 && freeKB > 0 {
		usedKB = totalKB - freeKB
		if buffersKB+cachedKB < usedKB {
			usedKB = usedKB - buffersKB - cachedKB
		}
	}

	if usedKB < 0 {
		usedKB = 0
	}

	return totalKB * 1024, usedKB * 1024, availableKB * 1024
}

func (mc *MetricsCollector) getTotalNetworkBytes() (int64, int64) {
	// Read /proc/net/dev directly (no shell)
	data, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return 0, 0
	}
	var totalRx, totalTx int64
	allLines := strings.Split(string(data), "\n")
	for i, line := range allLines {
		if i < 2 { // Skip header lines
			continue
		}
		if strings.Contains(line, "lo:") || strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 10 {
			rx, _ := strconv.ParseInt(fields[1], 10, 64)
			tx, _ := strconv.ParseInt(fields[9], 10, 64)
			totalRx += rx
			totalTx += tx
		}
	}
	// TODO: Implement reboot-persistent cumulative calculation
	// For now, return current counters (will be enhanced later)
	return totalRx, totalTx
}

func (mc *MetricsCollector) getActiveConnections() int {
	// Read /proc/net/tcp directly (no shell) — count ESTABLISHED (state 01)
	data, err := os.ReadFile("/proc/net/tcp")
	if err != nil {
		return 0
	}
	count := 0
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 4 && fields[3] == "01" { // 01 = ESTABLISHED
			count++
		}
	}
	return count
}

func (mc *MetricsCollector) getNetworkInterfacesCount() int {
	// Read /proc/net/dev directly (no shell)
	data, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return 0
	}
	count := 0
	allLines := strings.Split(string(data), "\n")
	for i, line := range allLines {
		if i < 2 { // Skip headers
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "lo:") {
			count++
		}
	}
	return count
}

func (mc *MetricsCollector) getVPNActiveConnections() int {
	// Sum across both wg and awg — separate netlink families, separate tools.
	count := 0
	for _, tool := range []string{"wg", "awg"} {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		out, err := exec.Command(tool, "show", "all").Output()
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Contains(line, "peer") {
				count++
			}
		}
	}
	return count
}

func (mc *MetricsCollector) getVPNTotalPeers() int {
	return mc.getVPNActiveConnections() // Same as active connections for now
}

func (mc *MetricsCollector) getVPNInterfacesCount() int {
	// Sum across both wg and awg.
	total := 0
	for _, tool := range []string{"wg", "awg"} {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		out, err := exec.Command(tool, "show", "interfaces").Output()
		if err != nil {
			continue
		}
		total += len(strings.Fields(strings.TrimSpace(string(out))))
	}
	return total
}

func (mc *MetricsCollector) getSystemUptimeSeconds() int {
	// Read /proc/uptime directly (no shell)
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	fields := strings.Fields(strings.TrimSpace(string(data)))
	if len(fields) < 1 {
		return 0
	}
	uptime, _ := strconv.ParseFloat(fields[0], 64)
	return int(uptime)
}

func (mc *MetricsCollector) getLoadAverages() (float64, float64, float64) {
	// Read /proc/loadavg directly (no shell)
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0, 0, 0
	}
	fields := strings.Fields(strings.TrimSpace(string(data)))
	if len(fields) < 3 {
		return 0, 0, 0
	}
	load1, _ := strconv.ParseFloat(fields[0], 64)
	load5, _ := strconv.ParseFloat(fields[1], 64)
	load15, _ := strconv.ParseFloat(fields[2], 64)
	return load1, load5, load15
}

func (mc *MetricsCollector) getProcessCount() int {
	// Read /proc/stat and count processes (no shell)
	// /proc/stat has a "processes" line with total forks, but for current count
	// we read /proc/loadavg field 4 (running/total format: "1/234")
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) >= 4 {
		parts := strings.Split(fields[3], "/")
		if len(parts) == 2 {
			count, _ := strconv.Atoi(parts[1])
			return count
		}
	}
	return 0
}
