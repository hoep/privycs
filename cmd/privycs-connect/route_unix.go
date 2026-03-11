//go:build !windows

package main

import (
	"bufio"
	"net"
	"os/exec"
	"runtime"
	"strings"
)

// LocalRoute represents a local network route that should bypass the VPN
type LocalRoute struct {
	Network   string // CIDR notation, e.g. "10.100.11.0/24"
	Gateway   string // next-hop gateway IP, empty for directly-connected
	Device    string // e.g. "eth0"
	IsDefault bool   // true if this is the default route
}

// DetectLocalRoutes parses the routing table and returns routes for private/internal networks
// These routes should be preserved when a full tunnel (0.0.0.0/0) is activated
func DetectLocalRoutes() ([]LocalRoute, error) {
	if runtime.GOOS == "darwin" {
		return detectRoutesDarwin()
	}
	return detectRoutesLinux()
}

// detectRoutesLinux parses `ip route` output
func detectRoutesLinux() ([]LocalRoute, error) {
	cmd := exec.Command("ip", "route", "show")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var routes []LocalRoute
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		route := parseLinuxRouteLine(line)
		if route == nil {
			continue
		}

		// Keep: default route (needed for gateway detection) and private network routes
		if route.IsDefault || isPrivateNetwork(route.Network) {
			routes = append(routes, *route)
		}
	}

	return routes, nil
}

// parseLinuxRouteLine parses a single line from `ip route show`
// Examples:
//
//	default via 10.100.11.1 dev eth0
//	10.100.11.0/24 dev eth0 proto kernel scope link src 10.100.11.9
//	10.100.10.0/24 via 10.100.11.1 dev eth0
func parseLinuxRouteLine(line string) *LocalRoute {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return nil
	}

	route := &LocalRoute{}

	// Parse destination
	if fields[0] == "default" {
		route.IsDefault = true
		route.Network = "0.0.0.0/0"
	} else {
		route.Network = fields[0]
		// Ensure CIDR notation
		if !strings.Contains(route.Network, "/") {
			route.Network += "/32"
		}
	}

	// Parse via (gateway) and dev (device)
	for i := 1; i < len(fields)-1; i++ {
		switch fields[i] {
		case "via":
			if i+1 < len(fields) {
				route.Gateway = fields[i+1]
			}
		case "dev":
			if i+1 < len(fields) {
				route.Device = fields[i+1]
			}
		}
	}

	return route
}

// detectRoutesDarwin parses `netstat -rn` output on macOS
func detectRoutesDarwin() ([]LocalRoute, error) {
	cmd := exec.Command("netstat", "-rn", "-f", "inet")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var routes []LocalRoute
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	inTable := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "Destination") {
			inTable = true
			continue
		}
		if !inTable || strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		route := &LocalRoute{
			Gateway: fields[1],
			Device:  fields[3],
		}

		if fields[0] == "default" {
			route.IsDefault = true
			route.Network = "0.0.0.0/0"
		} else {
			route.Network = fields[0]
			// macOS uses dotted notation without CIDR - convert common patterns
			if !strings.Contains(route.Network, "/") {
				route.Network += "/24" // approximation for macOS
			}
		}

		if route.IsDefault || isPrivateNetwork(route.Network) {
			routes = append(routes, *route)
		}
	}

	return routes, nil
}

// isPrivateNetwork checks if a CIDR is in RFC1918 or other private/internal ranges
func isPrivateNetwork(cidr string) bool {
	// Parse the network
	ip, _, err := net.ParseCIDR(cidr)
	if err != nil {
		// Try without CIDR
		ip = net.ParseIP(strings.Split(cidr, "/")[0])
		if ip == nil {
			return false
		}
	}

	ip = ip.To4()
	if ip == nil {
		return false // Skip IPv6 for now
	}

	// RFC1918 ranges
	privateRanges := []struct {
		start net.IP
		end   net.IP
	}{
		{net.IP{10, 0, 0, 0}, net.IP{10, 255, 255, 255}},       // 10.0.0.0/8
		{net.IP{172, 16, 0, 0}, net.IP{172, 31, 255, 255}},      // 172.16.0.0/12
		{net.IP{192, 168, 0, 0}, net.IP{192, 168, 255, 255}},    // 192.168.0.0/16
		{net.IP{100, 64, 0, 0}, net.IP{100, 127, 255, 255}},     // 100.64.0.0/10 (CGNAT)
	}

	for _, r := range privateRanges {
		if bytesInRange(ip, r.start, r.end) {
			return true
		}
	}

	return false
}

// bytesInRange checks if ip is between start and end (inclusive)
func bytesInRange(ip, start, end net.IP) bool {
	for i := 0; i < 4; i++ {
		if ip[i] < start[i] {
			return false
		}
		if ip[i] > end[i] {
			return false
		}
		if ip[i] > start[i] {
			// All subsequent bytes must be <= end
			for j := i + 1; j < 4; j++ {
				if ip[j] > end[j] {
					return false
				}
			}
			return true
		}
	}
	return true // ip == start
}

// GetDefaultGateway returns the default gateway IP and device
func GetDefaultGateway(routes []LocalRoute) (gateway, device string) {
	for _, r := range routes {
		if r.IsDefault && r.Gateway != "" {
			return r.Gateway, r.Device
		}
	}
	return "", ""
}

// GetPrivateRoutes returns only the non-default private network routes
func GetPrivateRoutes(routes []LocalRoute) []LocalRoute {
	var result []LocalRoute
	for _, r := range routes {
		if !r.IsDefault {
			result = append(result, r)
		}
	}
	return result
}
