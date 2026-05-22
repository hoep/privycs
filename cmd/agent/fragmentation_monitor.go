package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// FragmentationStats holds IP-level and per-interface fragmentation counters
type FragmentationStats struct {
	// Global IP layer stats from /proc/net/snmp
	IPFragFails   int64 `json:"ip_frag_fails"`   // DF-bit set, couldn't fragment
	IPFragCreates int64 `json:"ip_frag_creates"` // Fragments created
	IPReasmFails  int64 `json:"ip_reasm_fails"`  // Reassembly failures
	// Per-interface stats
	PerInterface map[string]*InterfaceFragStats `json:"per_interface"`
}

// InterfaceFragStats holds per-interface error counters that indicate fragmentation issues
type InterfaceFragStats struct {
	InterfaceName string `json:"interface_name"`
	TxErrors      int64  `json:"tx_errors"`
	TxDropped     int64  `json:"tx_dropped"`
	RxErrors      int64  `json:"rx_errors"`
	MTU           int    `json:"mtu"`
}

// CollectFragmentationStats reads kernel fragmentation counters
func CollectFragmentationStats() *FragmentationStats {
	stats := &FragmentationStats{
		PerInterface: make(map[string]*InterfaceFragStats),
	}

	// Read global IP fragmentation stats from /proc/net/snmp
	stats.IPFragFails, stats.IPFragCreates, stats.IPReasmFails = readIPFragStats()

	// Read per-interface stats for WireGuard and tun interfaces
	collectInterfaceStats(stats)

	return stats
}

// readIPFragStats reads IP fragmentation counters from /proc/net/snmp
func readIPFragStats() (fragFails, fragCreates, reasmFails int64) {
	data, err := os.ReadFile("/proc/net/snmp")
	if err != nil {
		return 0, 0, 0
	}

	lines := strings.Split(string(data), "\n")
	var headerFields []string

	for i, line := range lines {
		if strings.HasPrefix(line, "Ip:") && i+1 < len(lines) {
			if headerFields == nil {
				// First "Ip:" line is the header
				headerFields = strings.Fields(line)
				continue
			}
			// Second "Ip:" line is the data
			valueFields := strings.Fields(line)

			for j, header := range headerFields {
				if j >= len(valueFields) {
					break
				}
				val, _ := strconv.ParseInt(valueFields[j], 10, 64)
				switch header {
				case "FragFails":
					fragFails = val
				case "FragCreates":
					fragCreates = val
				case "ReasmFails":
					reasmFails = val
				}
			}
			return
		}
	}
	return
}

// collectInterfaceStats reads per-interface tx/rx error counters from /sys/class/net
func collectInterfaceStats(stats *FragmentationStats) {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return
	}

	for _, entry := range entries {
		name := entry.Name()
		// Only monitor WireGuard and tunnel interfaces
		if !strings.HasPrefix(name, "wg") && !strings.HasPrefix(name, "tun") {
			continue
		}

		ifStats := &InterfaceFragStats{
			InterfaceName: name,
		}

		basePath := filepath.Join("/sys/class/net", name, "statistics")
		ifStats.TxErrors = readSysCounter(filepath.Join(basePath, "tx_errors"))
		ifStats.TxDropped = readSysCounter(filepath.Join(basePath, "tx_dropped"))
		ifStats.RxErrors = readSysCounter(filepath.Join(basePath, "rx_errors"))

		// Read MTU
		mtuPath := filepath.Join("/sys/class/net", name, "mtu")
		ifStats.MTU = int(readSysCounter(mtuPath))

		stats.PerInterface[name] = ifStats
	}
}

// readSysCounter reads a single integer counter from a sysfs file
func readSysCounter(path string) int64 {
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	val, _ := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	return val
}

// FormatFragWarning returns a human-readable warning if fragmentation is detected
func (s *FragmentationStats) FormatFragWarning() string {
	if s.IPFragFails > 0 {
		return fmt.Sprintf("IP fragmentation failures detected: %d packets dropped (DF bit set, MTU too low)", s.IPFragFails)
	}
	if s.IPFragCreates > 100 {
		return fmt.Sprintf("High fragmentation rate: %d fragments created (consider lowering MTU)", s.IPFragCreates)
	}
	return ""
}
