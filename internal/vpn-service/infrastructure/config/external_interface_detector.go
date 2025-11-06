package config

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

// DefaultExternalInterfaceDetector detects the external network interface
type DefaultExternalInterfaceDetector struct{}

// NewDefaultExternalInterfaceDetector creates a new default detector
func NewDefaultExternalInterfaceDetector() *DefaultExternalInterfaceDetector {
	return &DefaultExternalInterfaceDetector{}
}

// DetectExternalInterface detects the primary external network interface
// by finding the interface with the default route
func (d *DefaultExternalInterfaceDetector) DetectExternalInterface() (string, error) {
	// Try to get default route first
	if iface, err := d.GetDefaultRoute(); err == nil {
		return iface, nil
	}

	// Fallback: Find first non-loopback interface with global unicast address
	return d.detectFromInterfaces()
}

// GetDefaultRoute reads /proc/net/route to find the default route interface
func (d *DefaultExternalInterfaceDetector) GetDefaultRoute() (string, error) {
	file, err := os.Open("/proc/net/route")
	if err != nil {
		return "", fmt.Errorf("failed to open /proc/net/route: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()

	scanner := bufio.NewScanner(file)

	// Skip header line
	if !scanner.Scan() {
		return "", fmt.Errorf("empty /proc/net/route file")
	}

	// Find line with default route (destination 00000000)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}

		// Default route has destination 00000000
		if fields[1] == "00000000" {
			return fields[0], nil
		}
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("error reading /proc/net/route: %w", err)
	}

	return "", fmt.Errorf("no default route found")
}

// detectFromInterfaces finds the first suitable external interface
func (d *DefaultExternalInterfaceDetector) detectFromInterfaces() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", fmt.Errorf("failed to get network interfaces: %w", err)
	}

	for _, iface := range interfaces {
		// Skip loopback, down interfaces, and WireGuard interfaces
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		if strings.HasPrefix(iface.Name, "wg") || strings.HasPrefix(iface.Name, "tun") {
			continue
		}

		// Check if interface has a global unicast address
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}

			// Check for global unicast IPv4 address
			if ip != nil && ip.To4() != nil && ip.IsGlobalUnicast() {
				return iface.Name, nil
			}
		}
	}

	return "", fmt.Errorf("no suitable external interface found")
}

// DetectAllExternalInterfaces returns all potential external interfaces
// Useful for multi-homed systems
func (d *DefaultExternalInterfaceDetector) DetectAllExternalInterfaces() ([]string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to get network interfaces: %w", err)
	}

	var externalInterfaces []string

	for _, iface := range interfaces {
		// Skip loopback, down interfaces, and VPN interfaces
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		if strings.HasPrefix(iface.Name, "wg") || strings.HasPrefix(iface.Name, "tun") || strings.HasPrefix(iface.Name, "tap") {
			continue
		}

		// Check if interface has a global unicast address
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}

			// Check for global unicast IPv4 address
			if ip != nil && ip.To4() != nil && ip.IsGlobalUnicast() {
				externalInterfaces = append(externalInterfaces, iface.Name)
				break // Found one address, add interface once
			}
		}
	}

	if len(externalInterfaces) == 0 {
		return nil, fmt.Errorf("no external interfaces found")
	}

	return externalInterfaces, nil
}
