package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// getInterfaceTrafficBytes reads actual traffic bytes from /proc/net/dev for a specific interface
func (c *WSMetricsCollector) getInterfaceTrafficBytes(interfaceName string) (uint64, uint64) {
	file, err := os.Open("/proc/net/dev") // #nosec G304 -- static system proc path
	if err != nil {
		return 0, 0
	}
	defer func() {
		if err := file.Close(); err != nil {
			// Log error but don't fail since we're returning data
		}
	}()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, interfaceName+":") {
			fields := strings.Fields(line)
			if len(fields) >= 10 {
				rxBytes, _ := strconv.ParseUint(fields[1], 10, 64)
				txBytes, _ := strconv.ParseUint(fields[9], 10, 64)
				return rxBytes, txBytes
			}
		}
	}
	return 0, 0
}

// getInterfacePacketLoss calculates packet loss percentage for a specific interface
func (c *WSMetricsCollector) getInterfacePacketLoss(interfaceName string) float64 {
	file, err := os.Open("/proc/net/dev") // #nosec G304 -- static system proc path
	if err != nil {
		return 0.0
	}
	defer func() {
		if err := file.Close(); err != nil {
			// Log error but don't fail since we're returning data
		}
	}()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, interfaceName+":") {
			fields := strings.Fields(line)
			if len(fields) >= 12 {
				rxPackets, _ := strconv.ParseUint(fields[2], 10, 64)
				txPackets, _ := strconv.ParseUint(fields[10], 10, 64)
				rxErrors, _ := strconv.ParseUint(fields[3], 10, 64)
				txErrors, _ := strconv.ParseUint(fields[11], 10, 64)

				totalPackets := rxPackets + txPackets
				totalErrors := rxErrors + txErrors

				if totalPackets > 0 {
					loss := (float64(totalErrors) / float64(totalPackets)) * 100.0
					return loss
				}
			}
		}
	}
	return 0.0
}
