package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

// collectInterfacePacketLoss calculates packet loss for WireGuard interfaces
func (c *WSMetricsCollector) collectInterfacePacketLoss() map[string]interface{} {
	file, err := os.Open("/proc/net/dev") // #nosec G304 -- static system proc path
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	defer func() {
		_ = file.Close()
	}()

	packetLoss := make(map[string]float64)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "wg") {
			fields := strings.Fields(line)
			if len(fields) >= 12 {
				interfaceName := strings.TrimSuffix(fields[0], ":")
				if strings.HasPrefix(interfaceName, "wg") {
					rxPackets, _ := strconv.ParseUint(fields[2], 10, 64)
					txPackets, _ := strconv.ParseUint(fields[10], 10, 64)
					rxErrors, _ := strconv.ParseUint(fields[3], 10, 64)
					txErrors, _ := strconv.ParseUint(fields[11], 10, 64)

					totalPackets := rxPackets + txPackets
					totalErrors := rxErrors + txErrors

					if totalPackets > 0 {
						loss := (float64(totalErrors) / float64(totalPackets)) * 100.0
						packetLoss[interfaceName] = loss
					} else {
						packetLoss[interfaceName] = 0.0
					}
				}
			}
		}
	}

	return map[string]interface{}{
		"interface_packet_loss": packetLoss,
		"timestamp":             time.Now(),
	}
}
