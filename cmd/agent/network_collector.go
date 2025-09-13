package main

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// NetworkMetric represents network interface metrics
type NetworkMetric struct {
	InterfaceName   string `json:"interface_name"`
	BytesReceived   uint64 `json:"bytes_received"`
	BytesSent       uint64 `json:"bytes_sent"`
	PacketsReceived uint64 `json:"packets_received"`
	PacketsSent     uint64 `json:"packets_sent"`
	ErrorsIn        uint64 `json:"errors_in"`
	ErrorsOut       uint64 `json:"errors_out"`
	DroppedIn       uint64 `json:"dropped_in"`
	DroppedOut      uint64 `json:"dropped_out"`
}

// collectNetworkMetrics gathers network interface statistics
func (c *WSMetricsCollector) collectNetworkMetrics(ctx context.Context) []*NetworkMetric {
	var metrics []*NetworkMetric

	cmd := exec.CommandContext(ctx, "cat", "/proc/net/dev")
	output, err := cmd.Output()
	if err != nil {
		return metrics
	}

	lines := strings.Split(string(output), "\n")
	for i, line := range lines {
		if i < 2 || strings.TrimSpace(line) == "" {
			continue // Skip header lines and empty lines
		}

		fields := strings.Fields(line)
		if len(fields) < 17 {
			continue
		}

		interfaceName := strings.TrimSuffix(fields[0], ":")

		// Parse interface statistics
		bytesReceived, _ := strconv.ParseUint(fields[1], 10, 64)
		packetsReceived, _ := strconv.ParseUint(fields[2], 10, 64)
		errorsIn, _ := strconv.ParseUint(fields[3], 10, 64)
		droppedIn, _ := strconv.ParseUint(fields[4], 10, 64)

		bytesSent, _ := strconv.ParseUint(fields[9], 10, 64)
		packetsSent, _ := strconv.ParseUint(fields[10], 10, 64)
		errorsOut, _ := strconv.ParseUint(fields[11], 10, 64)
		droppedOut, _ := strconv.ParseUint(fields[12], 10, 64)

		metric := &NetworkMetric{
			InterfaceName:   interfaceName,
			BytesReceived:   bytesReceived,
			BytesSent:       bytesSent,
			PacketsReceived: packetsReceived,
			PacketsSent:     packetsSent,
			ErrorsIn:        errorsIn,
			ErrorsOut:       errorsOut,
			DroppedIn:       droppedIn,
			DroppedOut:      droppedOut,
		}

		metrics = append(metrics, metric)
	}

	return metrics
}

// collectInterfacePacketLoss collects packet loss statistics per interface
func (c *WSMetricsCollector) collectInterfacePacketLoss() map[string]interface{} {
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | grep 'wg'")
	output, err := cmd.Output()
	if err != nil {
		return map[string]interface{}{
			"interface_packet_loss": make(map[string]float64),
			"overall_packet_loss":   0.0,
		}
	}

	interfacePacketLoss := make(map[string]float64)
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}

		// Parse /proc/net/dev format: interface: rxBytes rxPackets rxErrs ... txBytes txPackets txErrs ...
		fields := strings.Fields(line)
		if len(fields) < 11 {
			continue
		}

		interfaceName := strings.TrimSuffix(fields[0], ":")
		if !strings.HasPrefix(interfaceName, "wg") {
			continue
		}

		// RX: bytes=1, packets=2, errs=3, drop=4, fifo=5, frame=6, compressed=7, multicast=8
		// TX: bytes=9, packets=10, errs=11, drop=12, fifo=13, colls=14, carrier=15, compressed=16
		rxPackets, rxErr1 := strconv.ParseFloat(fields[2], 64)  // RX packets
		rxErrors, rxErr2 := strconv.ParseFloat(fields[3], 64)   // RX errors
		txPackets, txErr1 := strconv.ParseFloat(fields[10], 64) // TX packets
		txErrors, txErr2 := strconv.ParseFloat(fields[11], 64)  // TX errors

		if rxErr1 != nil || rxErr2 != nil || txErr1 != nil || txErr2 != nil {
			continue
		}

		totalPackets := rxPackets + txPackets
		totalErrors := rxErrors + txErrors

		var packetLoss float64
		if totalPackets > 0 {
			packetLoss = (totalErrors / totalPackets) * 100
		}

		// Round to 1 decimal place and limit to 0-100%
		if packetLoss < 0 {
			packetLoss = 0
		} else if packetLoss > 100 {
			packetLoss = 100
		}
		packetLoss = float64(int(packetLoss*10)) / 10
		interfacePacketLoss[interfaceName] = packetLoss
	}

	// Calculate overall packet loss
	var totalLoss float64
	var interfaceCount int
	for _, loss := range interfacePacketLoss {
		totalLoss += loss
		interfaceCount++
	}

	var overallLoss float64
	if interfaceCount > 0 {
		overallLoss = totalLoss / float64(interfaceCount)
	}

	return map[string]interface{}{
		"interface_packet_loss": interfacePacketLoss,
		"overall_packet_loss":   overallLoss,
	}
}

// formatThroughput formats throughput value with appropriate units
func (c *WSMetricsCollector) formatThroughput(bytesPerSecond float64) string {
	if bytesPerSecond < 1024 {
		return fmt.Sprintf("%.1f B/s", bytesPerSecond)
	} else if bytesPerSecond < 1024*1024 {
		return fmt.Sprintf("%.1f KB/s", bytesPerSecond/1024)
	} else if bytesPerSecond < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB/s", bytesPerSecond/(1024*1024))
	}
	return fmt.Sprintf("%.1f GB/s", bytesPerSecond/(1024*1024*1024))
}
