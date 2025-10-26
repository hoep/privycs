package main

import (
	"strconv"
	"strings"
	"time"
)

// isRecentHandshake determines if a handshake time indicates an active connection
func (c *WSMetricsCollector) isRecentHandshake(handshakeStr string) bool {
	if handshakeStr == "" || handshakeStr == "never" {
		return false
	}

	// Parse the handshake time string to determine if peer is active
	// WireGuard formats: "X seconds ago", "X minutes ago", "X minute, Y seconds ago", "X hours ago", "X days ago"

	// Use 3 minutes (180 seconds) threshold for consistency with collectActiveLatencies()
	totalSeconds := c.parseHandshakeToSeconds(handshakeStr)
	return totalSeconds >= 0 && totalSeconds <= 180
}

// parseHandshakeToSeconds parses handshake strings and returns total seconds elapsed
func (c *WSMetricsCollector) parseHandshakeToSeconds(handshakeStr string) int {
	if handshakeStr == "" || handshakeStr == "never" {
		return -1
	}

	// Remove "ago" suffix and split by commas
	handshakeStr = strings.TrimSuffix(handshakeStr, " ago")
	parts := strings.Split(handshakeStr, ",")

	totalSeconds := 0

	for _, part := range parts {
		part = strings.TrimSpace(part)
		fields := strings.Fields(part)

		if len(fields) < 2 {
			continue
		}

		// Get the numeric value
		value, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}

		// Check the time unit and convert to seconds
		unit := fields[1]
		switch {
		case strings.Contains(unit, "second"):
			totalSeconds += value
		case strings.Contains(unit, "minute"):
			totalSeconds += value * 60
		case strings.Contains(unit, "hour"):
			totalSeconds += value * 3600
		case strings.Contains(unit, "day"):
			totalSeconds += value * 86400
		}
	}

	return totalSeconds
}

// parseHandshakeTime parses handshake timestamp from line
func (c *WSMetricsCollector) parseHandshakeTime(line string) time.Time {
	handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
	if handshakeStr != "never" {
		if t, err := time.Parse("2006-01-02 15:04:05", handshakeStr); err == nil {
			return t
		}
	}
	return time.Time{}
}

// parseTransferBytes parses rx/tx bytes from transfer line
func (c *WSMetricsCollector) parseTransferBytes(line string) (uint64, uint64) {
	transferStr := strings.TrimPrefix(line, "transfer: ")
	parts := strings.Split(transferStr, " received, ")
	if len(parts) != 2 {
		return 0, 0
	}

	rxBytes := c.parseByteValue(parts[0])
	txBytes := c.parseByteValue(strings.TrimSuffix(parts[1], " sent"))
	return rxBytes, txBytes
}

// parseByteValue parses byte value with unit suffix
func (c *WSMetricsCollector) parseByteValue(input string) uint64 {
	cleanInput := strings.TrimSuffix(input, " KiB")
	cleanInput = strings.TrimSuffix(cleanInput, " MiB")
	cleanInput = strings.TrimSuffix(cleanInput, " GiB")

	if value, err := strconv.ParseUint(cleanInput, 10, 64); err == nil {
		return value * 1024 // Convert to bytes
	}
	return 0
}
