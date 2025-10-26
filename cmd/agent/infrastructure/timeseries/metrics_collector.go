package timeseries

import (
	"database/sql"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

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
type SystemMetric struct {
	Time                     time.Time
	AgentID                  string
	CPUUsagePercent          float64
	CPUCores                 int
	MemoryTotalBytes         int64
	MemoryUsedBytes          int64
	MemoryAvailableBytes     int64
	MemoryUsedPercent        float64
	NetworkTotalRxBytes      int64
	NetworkTotalTxBytes      int64
	NetworkActiveConnections int
	NetworkInterfacesCount   int
	VPNActiveConnections     int
	VPNTotalPeers            int
	VPNInterfacesCount       int
	SystemUptimeSeconds      int
	SystemLoadAvg1m          float64
	SystemLoadAvg5m          float64
	SystemLoadAvg15m         float64
	SystemProcesses          int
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
				// log.Printf("Error collecting metrics: %v", err)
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
			log.Printf("Warning: Failed to close metrics database: %v", err)
		}
	}
}

// collectAndStore collects current metrics and stores them in the database
func (mc *MetricsCollector) collectAndStore() error {
	now := time.Now()

	// Collect network interface metrics
	networkMetrics, err := mc.collectNetworkMetrics(now)
	if err != nil {
		// log.Printf("Error collecting network metrics: %v", err)
	} else {
		for _, metric := range networkMetrics {
			if err := mc.storeNetworkMetric(metric); err != nil {
				// log.Printf("Error storing network metric: %v", err)
			}
		}
	}

	// Collect system-wide metrics
	systemMetric, err := mc.collectSystemMetrics(now)
	if err != nil {
		// log.Printf("Error collecting system metrics: %v", err)
	} else {
		if err := mc.storeSystemMetric(systemMetric); err != nil {
			// log.Printf("Error storing system metric: %v", err)
		}
	}

	return nil
}

// collectNetworkMetrics collects current network interface metrics
func (mc *MetricsCollector) collectNetworkMetrics(timestamp time.Time) ([]NetworkMetric, error) {
	var metrics []NetworkMetric

	// Read network interfaces from /proc/net/dev
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | tail -n +3")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc/net/dev: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 17 {
			continue
		}

		interfaceName := strings.TrimSuffix(fields[0], ":")
		// Skip loopback
		if interfaceName == "lo" {
			continue
		}

		rxBytes, _ := strconv.ParseInt(fields[1], 10, 64)
		rxPackets, _ := strconv.ParseInt(fields[2], 10, 64)
		txBytes, _ := strconv.ParseInt(fields[9], 10, 64)
		txPackets, _ := strconv.ParseInt(fields[10], 10, 64)

		// Get interface status
		status := "down"
		if err := security.ValidateCommand("sh"); err == nil {
			statusShellCmd := fmt.Sprintf("cat /sys/class/net/%s/operstate 2>/dev/null || echo unknown", interfaceName)
			statusArgs := []string{"-c", statusShellCmd}
			if err := security.ValidateArguments(statusArgs); err == nil {
				statusCmd := exec.Command("sh", statusArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
				if statusOut, err := statusCmd.Output(); err == nil {
					if strings.TrimSpace(string(statusOut)) == "up" {
						status = "up"
					}
				}
			}
		}

		// Get interface speed
		speedMbps := 0
		if err := security.ValidateCommand("sh"); err == nil {
			speedShellCmd := fmt.Sprintf("cat /sys/class/net/%s/speed 2>/dev/null || echo 0", interfaceName)
			speedArgs := []string{"-c", speedShellCmd}
			if err := security.ValidateArguments(speedArgs); err == nil {
				speedCmd := exec.Command("sh", speedArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
				if speedOut, err := speedCmd.Output(); err == nil {
					if s, err := strconv.Atoi(strings.TrimSpace(string(speedOut))); err == nil {
						speedMbps = s
					}
				}
			}
		}

		metric := NetworkMetric{
			Time:               timestamp,
			AgentID:            mc.agentID,
			InterfaceName:      interfaceName,
			RxBytes:            rxBytes,
			TxBytes:            txBytes,
			RxPackets:          rxPackets,
			TxPackets:          txPackets,
			InterfaceStatus:    status,
			InterfaceSpeedMbps: speedMbps,
			SystemUptime:       mc.getSystemUptimeSeconds(),
		}

		metrics = append(metrics, metric)
	}

	return metrics, nil
}

// collectSystemMetrics collects system-wide metrics
func (mc *MetricsCollector) collectSystemMetrics(timestamp time.Time) (SystemMetric, error) {
	metric := SystemMetric{
		Time:    timestamp,
		AgentID: mc.agentID,
	}

	// CPU usage
	metric.CPUUsagePercent = mc.getCPUUsage()
	metric.CPUCores = mc.getCPUCores()

	// Memory metrics
	metric.MemoryTotalBytes = mc.getTotalMemory()
	metric.MemoryAvailableBytes = mc.getAvailableMemory()
	metric.MemoryUsedBytes = metric.MemoryTotalBytes - metric.MemoryAvailableBytes
	if metric.MemoryTotalBytes > 0 {
		metric.MemoryUsedPercent = float64(metric.MemoryUsedBytes) / float64(metric.MemoryTotalBytes) * 100.0
	}

	// Network totals
	metric.NetworkTotalRxBytes, metric.NetworkTotalTxBytes = mc.getTotalNetworkBytes()
	metric.NetworkActiveConnections = mc.getActiveConnections()
	metric.NetworkInterfacesCount = mc.getNetworkInterfacesCount()

	// VPN metrics
	metric.VPNActiveConnections = mc.getVPNActiveConnections()
	metric.VPNTotalPeers = mc.getVPNTotalPeers()
	metric.VPNInterfacesCount = mc.getVPNInterfacesCount()

	// System metrics
	metric.SystemUptimeSeconds = mc.getSystemUptimeSeconds()
	metric.SystemLoadAvg1m, metric.SystemLoadAvg5m, metric.SystemLoadAvg15m = mc.getLoadAverages()
	metric.SystemProcesses = mc.getProcessCount()

	return metric, nil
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
		metric.CPUUsagePercent, metric.CPUCores,
		metric.MemoryTotalBytes, metric.MemoryUsedBytes, metric.MemoryAvailableBytes, metric.MemoryUsedPercent,
		metric.NetworkTotalRxBytes, metric.NetworkTotalTxBytes, metric.NetworkActiveConnections, metric.NetworkInterfacesCount,
		metric.VPNActiveConnections, metric.VPNTotalPeers, metric.VPNInterfacesCount,
		metric.SystemUptimeSeconds, metric.SystemLoadAvg1m, metric.SystemLoadAvg5m, metric.SystemLoadAvg15m, metric.SystemProcesses,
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
	cmd := exec.Command("sh", "-c", "head -1 /proc/stat")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	line := strings.TrimSpace(string(output))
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
	cmd := exec.Command("sh", "-c", "grep '^MemTotal:' /proc/meminfo | awk '{print $2}'")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	memKB, _ := strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
	return memKB * 1024
}

func (mc *MetricsCollector) getAvailableMemory() int64 {
	cmd := exec.Command("sh", "-c", "grep '^MemAvailable:' /proc/meminfo | awk '{print $2}'")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	memKB, _ := strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
	return memKB * 1024
}

func (mc *MetricsCollector) getTotalNetworkBytes() (int64, int64) {
	// Read current /proc/net/dev counters
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | tail -n +3 | grep -v 'lo:' | awk '{rx+=$2; tx+=$10} END {printf \"%.0f %.0f\\n\", rx, tx}'")
	output, err := cmd.Output()
	if err != nil {
		return 0, 0
	}
	fields := strings.Fields(strings.TrimSpace(string(output)))
	if len(fields) < 2 {
		return 0, 0
	}

	currentRx, _ := strconv.ParseInt(fields[0], 10, 64)
	currentTx, _ := strconv.ParseInt(fields[1], 10, 64)

	// TODO: Implement reboot-persistent cumulative calculation
	// For now, return current counters (will be enhanced later)
	return currentRx, currentTx
}

func (mc *MetricsCollector) getActiveConnections() int {
	cmd := exec.Command("sh", "-c", "netstat -ant | grep ESTABLISHED | wc -l")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	connections, _ := strconv.Atoi(strings.TrimSpace(string(output)))
	return connections
}

func (mc *MetricsCollector) getNetworkInterfacesCount() int {
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | tail -n +3 | grep -v 'lo:' | wc -l")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	count, _ := strconv.Atoi(strings.TrimSpace(string(output)))
	return count
}

func (mc *MetricsCollector) getVPNActiveConnections() int {
	cmd := exec.Command("sh", "-c", "wg show all | grep peer | wc -l 2>/dev/null || echo 0")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	connections, _ := strconv.Atoi(strings.TrimSpace(string(output)))
	return connections
}

func (mc *MetricsCollector) getVPNTotalPeers() int {
	return mc.getVPNActiveConnections() // Same as active connections for now
}

func (mc *MetricsCollector) getVPNInterfacesCount() int {
	cmd := exec.Command("sh", "-c", "wg show interfaces 2>/dev/null | wc -l || echo 0")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	count, _ := strconv.Atoi(strings.TrimSpace(string(output)))
	return count
}

func (mc *MetricsCollector) getSystemUptimeSeconds() int {
	cmd := exec.Command("sh", "-c", "awk '{print $1}' /proc/uptime")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	uptime, _ := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	return int(uptime)
}

func (mc *MetricsCollector) getLoadAverages() (float64, float64, float64) {
	cmd := exec.Command("sh", "-c", "awk '{print $1, $2, $3}' /proc/loadavg")
	output, err := cmd.Output()
	if err != nil {
		return 0, 0, 0
	}
	fields := strings.Fields(strings.TrimSpace(string(output)))
	if len(fields) < 3 {
		return 0, 0, 0
	}
	load1, _ := strconv.ParseFloat(fields[0], 64)
	load5, _ := strconv.ParseFloat(fields[1], 64)
	load15, _ := strconv.ParseFloat(fields[2], 64)
	return load1, load5, load15
}

func (mc *MetricsCollector) getProcessCount() int {
	cmd := exec.Command("sh", "-c", "ps aux | wc -l")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}
	count, _ := strconv.Atoi(strings.TrimSpace(string(output)))
	return count - 1 // Subtract header line
}
