package main

import (
	"fmt"
	"net"
	"strings"
	"sync"
)

// OvpnOverlayNetworkConfig holds the configurable OpenVPN overlay network settings
type OvpnOverlayNetworkConfig struct {
	VethBaseSubnet   string // Base subnet for veth pairs (e.g., "10.201.0.0/16")
	VethPrefixLength int    // Prefix length for individual veth subnets (e.g., 30 for /30)
	ConfigDir        string // Directory for OpenVPN configs
	mutex            sync.RWMutex
}

// Global OpenVPN overlay network configuration
var ovpnOverlayNetConfig = &OvpnOverlayNetworkConfig{
	VethBaseSubnet:   "10.201.0.0/16", // Different from WireGuard (10.200.x.x)
	VethPrefixLength: 30,
	ConfigDir:        "/etc/openvpn/overlays",
}

// SetOvpnOverlayNetworkConfig updates the global OpenVPN overlay network configuration
func SetOvpnOverlayNetworkConfig(baseSubnet string, prefixLength int, configDir string) {
	ovpnOverlayNetConfig.mutex.Lock()
	defer ovpnOverlayNetConfig.mutex.Unlock()

	if baseSubnet != "" {
		ovpnOverlayNetConfig.VethBaseSubnet = baseSubnet
	}
	if prefixLength > 0 {
		ovpnOverlayNetConfig.VethPrefixLength = prefixLength
	}
	if configDir != "" {
		ovpnOverlayNetConfig.ConfigDir = configDir
	}
}

// GetOvpnOverlayNetworkConfig returns the current OpenVPN overlay network configuration
func GetOvpnOverlayNetworkConfig() (string, int, string) {
	ovpnOverlayNetConfig.mutex.RLock()
	defer ovpnOverlayNetConfig.mutex.RUnlock()

	return ovpnOverlayNetConfig.VethBaseSubnet, ovpnOverlayNetConfig.VethPrefixLength, ovpnOverlayNetConfig.ConfigDir
}

// CalculateOvpnVethSubnet calculates the veth subnet IPs for a given exit ID
// Returns: hostIP (with mask), nsIP (with mask), hostIPNoMask, subnetCIDR
func CalculateOvpnVethSubnet(exitID int) (string, string, string, string) {
	ovpnOverlayNetConfig.mutex.RLock()
	baseSubnet := ovpnOverlayNetConfig.VethBaseSubnet
	prefixLength := ovpnOverlayNetConfig.VethPrefixLength
	ovpnOverlayNetConfig.mutex.RUnlock()

	// Parse base subnet to extract network portion
	// e.g., "10.201.0.0/16" -> base octets are 10.201
	baseIP, _, err := net.ParseCIDR(baseSubnet)
	if err != nil {
		// Fallback to default if parsing fails
		baseIP = net.ParseIP("10.201.0.0")
	}

	// Get the base octets (first two octets for a /16)
	baseOctets := baseIP.To4()
	if baseOctets == nil {
		baseOctets = net.ParseIP("10.201.0.0").To4()
	}

	// Calculate subnet index based on exit ID
	// For /30 subnets within a /16, we have 16384 possible subnets
	subnetIndex := (exitID % 250) + 1

	// Build the veth IPs
	// Format: baseOctet1.baseOctet2.subnetIndex.{1,2}/prefixLength
	hostIP := fmt.Sprintf("%d.%d.%d.1/%d", baseOctets[0], baseOctets[1], subnetIndex, prefixLength)
	nsIP := fmt.Sprintf("%d.%d.%d.2/%d", baseOctets[0], baseOctets[1], subnetIndex, prefixLength)
	hostIPNoMask := fmt.Sprintf("%d.%d.%d.1", baseOctets[0], baseOctets[1], subnetIndex)
	subnetCIDR := fmt.Sprintf("%d.%d.%d.0/%d", baseOctets[0], baseOctets[1], subnetIndex, prefixLength)

	return hostIP, nsIP, hostIPNoMask, subnetCIDR
}

// GetOvpnVethBasePrefix returns the base prefix for OpenVPN overlay veth subnets (e.g., "10.201.")
// Used for filtering in route discovery
func GetOvpnVethBasePrefix() string {
	ovpnOverlayNetConfig.mutex.RLock()
	baseSubnet := ovpnOverlayNetConfig.VethBaseSubnet
	ovpnOverlayNetConfig.mutex.RUnlock()

	// Parse base subnet to extract prefix
	baseIP, _, err := net.ParseCIDR(baseSubnet)
	if err != nil {
		return "10.201."
	}

	baseOctets := baseIP.To4()
	if baseOctets == nil {
		return "10.201."
	}

	return fmt.Sprintf("%d.%d.", baseOctets[0], baseOctets[1])
}

// IsOvpnOverlayVethSubnet checks if a CIDR is part of the OpenVPN overlay veth infrastructure
func IsOvpnOverlayVethSubnet(cidr string) bool {
	prefix := GetOvpnVethBasePrefix()
	return strings.HasPrefix(cidr, prefix)
}

// GetOvpnOverlayConfigDir returns the OpenVPN overlay config directory
func GetOvpnOverlayConfigDir() string {
	ovpnOverlayNetConfig.mutex.RLock()
	defer ovpnOverlayNetConfig.mutex.RUnlock()
	return ovpnOverlayNetConfig.ConfigDir
}

// GetOvpnNamespaceName generates the namespace name for an OpenVPN overlay exit
// Uses same naming convention as WireGuard: ns-{exit_name}
func GetOvpnNamespaceName(exitName string) string {
	return fmt.Sprintf("ns-%s", exitName)
}

// GetOvpnVethNames generates veth pair names for an OpenVPN overlay exit
// v0-ovpn-{exit_id} (host) <-> v1-ovpn-{exit_id} (namespace)
func GetOvpnVethNames(exitID int) (string, string) {
	return fmt.Sprintf("v0-ovpn-%d", exitID), fmt.Sprintf("v1-ovpn-%d", exitID)
}

// GetOvpnConfigPath returns the config file path for an OpenVPN overlay exit
func GetOvpnConfigPath(exitName string) string {
	return fmt.Sprintf("%s/%s.conf", GetOvpnOverlayConfigDir(), exitName)
}

// GetOvpnPidPath returns the PID file path for an OpenVPN overlay exit
func GetOvpnPidPath(exitName string) string {
	return fmt.Sprintf("/var/run/openvpn-ovpn-%s.pid", exitName)
}

// GetOvpnLogPath returns the log file path for an OpenVPN overlay exit
func GetOvpnLogPath(exitName string) string {
	return fmt.Sprintf("/var/log/openvpn-ovpn-%s.log", exitName)
}

// GetOvpnAuthPath returns the auth file path for username/password authentication
func GetOvpnAuthPath(exitName string) string {
	return fmt.Sprintf("%s/%s-auth.txt", GetOvpnOverlayConfigDir(), exitName)
}
