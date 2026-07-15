package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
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

// ResolveOvpnVethSubnet returns the veth subnet IPs for an OpenVPN overlay exit,
// PREFERRING the Gateway-sent CIDR (entry.VethSubnet) over local recomputation.
//
// The agent has NO DB access: the Gateway is the authority for veth allocation.
// When entry.VethSubnet is set, it is applied verbatim via parseSubnetToVethIPs
// (which yields host .1 / ns .2 for the exit's base.base.idx.0/30 network,
// matching CalculateOvpnVethSubnet). Local recomputation via CalculateOvpnVethSubnet
// is used ONLY as a backward-compatible fallback when no CIDR was sent (legacy
// exits / older Gateways) — preserving today's behavior exactly.
//
// Returns: hostIP (with mask), nsIP (with mask), hostIPNoMask, subnetCIDR.
func ResolveOvpnVethSubnet(entry *OvpnOverlayExitEntry) (string, string, string, string) {
	if entry != nil && entry.VethSubnet != "" {
		return parseSubnetToVethIPs(entry.VethSubnet)
	}
	exitID := 0
	if entry != nil {
		exitID = entry.ExitID
	}
	return CalculateOvpnVethSubnet(exitID)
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

// exitVethNames returns the host- and namespace-side veth device names for an
// overlay exit, protocol-aware. This is the single naming authority for
// exit-side veth resolution across the cross-protocol/IPv6 routing helpers.
// OpenVPN exits use the v0-ovpn-<id>/v1-ovpn-<id> shape (delegates to
// GetOvpnVethNames); every other protocol (WireGuard/AmneziaWG/IPSec shield)
// uses the WireGuard shape v0-<id>/v1-<id>.
func exitVethNames(exitProtocol string, exitID int) (string, string) {
	if exitProtocol == "openvpn" {
		return GetOvpnVethNames(exitID)
	}
	return fmt.Sprintf("v0-%d", exitID), fmt.Sprintf("v1-%d", exitID)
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

// OvpnOverlayTrafficStats holds traffic statistics for an OpenVPN overlay exit
type OvpnOverlayTrafficStats struct {
	RxBytes uint64 // Bytes received (from namespace perspective = sent TO VPN)
	TxBytes uint64 // Bytes transmitted (from namespace perspective = received FROM VPN)
}

// GetOvpnOverlayTrafficStats reads traffic statistics from the host-side veth interface.
// Traffic flows: Client -> Host veth (v0) -> Namespace veth (v1) -> OpenVPN tun0 -> Internet
// We measure on the host-side veth (v0):
//   - TX bytes on v0 = traffic going TO the VPN (upstream from client perspective)
//   - RX bytes on v0 = traffic coming FROM the VPN (downstream to client)
//
// This is the cumulative counter from /sys/class/net/{interface}/statistics/
func GetOvpnOverlayTrafficStats(exitID int) (*OvpnOverlayTrafficStats, error) {
	vethHost, _ := GetOvpnVethNames(exitID)

	// Read RX bytes (traffic received by host veth = traffic FROM the VPN/namespace)
	rxBytes, err := readInterfaceStatistic(vethHost, "rx_bytes")
	if err != nil {
		return nil, fmt.Errorf("failed to read rx_bytes for %s: %w", vethHost, err)
	}

	// Read TX bytes (traffic sent by host veth = traffic TO the VPN/namespace)
	txBytes, err := readInterfaceStatistic(vethHost, "tx_bytes")
	if err != nil {
		return nil, fmt.Errorf("failed to read tx_bytes for %s: %w", vethHost, err)
	}

	return &OvpnOverlayTrafficStats{
		// From the host veth perspective:
		// - RX = data coming back from VPN to clients (download from client perspective)
		// - TX = data going into VPN from clients (upload from client perspective)
		// We store as bytes_received/bytes_sent from the tunnel perspective:
		// - BytesReceived = data received by the tunnel = TX on host veth (upload)
		// - BytesSent = data sent by the tunnel = RX on host veth (download)
		RxBytes: txBytes, // TX on host veth = data going INTO the VPN tunnel
		TxBytes: rxBytes, // RX on host veth = data coming OUT of the VPN tunnel
	}, nil
}

// readInterfaceStatistic reads a single statistic from /sys/class/net/{interface}/statistics/
func readInterfaceStatistic(ifName string, statName string) (uint64, error) {
	path := fmt.Sprintf("/sys/class/net/%s/statistics/%s", ifName, statName)

	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	value, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return 0, err
	}

	return value, nil
}
