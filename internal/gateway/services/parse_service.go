package services

import (
	"net"
	"strconv"
)

// String-parsing domain helpers extracted from cmd/gateway. Pure functions
// (stdlib only) for turning request/query strings into typed values.

// ParseIntParam parses a string into an int, returning defaultValue when the
// string is empty or not a valid integer.
func ParseIntParam(value string, defaultValue int) int {
	if value == "" {
		return defaultValue
	}
	if intVal, err := strconv.Atoi(value); err == nil {
		return intVal
	}
	return defaultValue
}

// ParseIPAddress parses an IP string into a net.IP, stripping an optional
// "IP:port" suffix first. Returns nil for an empty or unparseable input.
func ParseIPAddress(ipStr string) net.IP {
	if ipStr == "" {
		return nil
	}
	// Strip port if present (format: "IP:port")
	host, _, err := net.SplitHostPort(ipStr)
	if err == nil {
		ipStr = host
	}
	// Parse IP address using net package
	ip := net.ParseIP(ipStr)
	return ip
}
