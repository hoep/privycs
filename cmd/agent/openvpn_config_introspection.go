package main

import (
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"strings"
)

// OpenVPNInterfaceNetworkInfo is the agent's view of an OpenVPN interface's
// runtime server-network configuration. Collected from the on-disk config
// file in /etc/openvpn/server/<name>.conf and sent back to the gateway in
// status sync messages so that stale or missing database values can be
// backfilled.
type OpenVPNInterfaceNetworkInfo struct {
	InterfaceName     string `json:"interface_name"`
	ServerNetwork     string `json:"server_network,omitempty"`      // e.g. "10.100.130.0/24"
	ServerNetworkIPv6 string `json:"server_network_ipv6,omitempty"` // e.g. "fd42:43:45::/64"
}

// collectOpenVPNInterfaceNetworkInfos reads every *.conf under
// /etc/openvpn/server/ and extracts its server-network configuration.
// Returns a slice suitable for inclusion in an openvpn_status_sync message
// to the gateway.
//
// The function is best-effort: unreadable files are skipped silently. Files
// that parse but contain no recognisable network directive are emitted with
// empty network fields — the gateway will simply have nothing to backfill
// for that interface.
//
// Must use execCommand (which wraps sudo) because the agent runs as the
// privycs user while OpenVPN config files are typically owned by root with
// mode 0600.
func collectOpenVPNInterfaceNetworkInfos() []OpenVPNInterfaceNetworkInfo {
	// Enumerate files via sudo ls (agent user cannot readdir root-mode dirs
	// in some setups).
	lsOut, err := execCommand("ls", "-1", "/etc/openvpn/server").Output()
	if err != nil {
		return nil
	}
	var out []OpenVPNInterfaceNetworkInfo
	for _, name := range strings.Split(string(lsOut), "\n") {
		name = strings.TrimSpace(name)
		if name == "" || !strings.HasSuffix(name, ".conf") {
			continue
		}
		ifaceName := strings.TrimSuffix(name, ".conf")
		info := parseOpenVPNConfigNetworks(filepath.Join("/etc/openvpn/server", name))
		info.InterfaceName = ifaceName
		out = append(out, info)
	}
	return out
}

// parseOpenVPNConfigNetworks scans an OpenVPN server config for network
// directives and returns the gateway IP with prefix (Privycs convention),
// e.g. "10.100.130.254/24" — NOT the masked network address. This format
// matches what AddOpenVPNInterface.vue stores as `server_network` and what
// parseGatewayIPConfig in openvpn_config_generator.go expects as input.
//
// Supports the two forms used by Privycs-generated configs:
//
//  1. `ifconfig <gateway-ip> <netmask>` + `topology subnet` — the primary
//     form Privycs emits. Returns "<gateway-ip>/<prefix>".
//  2. `server <network> <netmask>` — fallback for configs not generated
//     by Privycs. Since this directive carries the network address (not
//     the gateway IP), the returned value is "<network>/<prefix>" and
//     will only be used if no ifconfig directive is present.
//
// For IPv6, `server-ipv6 <cidr>` is the canonical directive.
//
// Unknown or non-matching directives are ignored. Parse errors return an
// empty info struct rather than failing so one bad config cannot block
// the entire status sync.
func parseOpenVPNConfigNetworks(path string) OpenVPNInterfaceNetworkInfo {
	var info OpenVPNInterfaceNetworkInfo
	// Agent runs as privycs but the config files are root-owned mode 0600,
	// so direct os.ReadFile fails with EACCES. execCommand wraps sudo.
	raw, err := execCommand("cat", path).Output()
	if err != nil {
		return info
	}
	lines := strings.Split(string(raw), "\n")
	var ifconfigLocal, ifconfigMask, serverNet, serverMask string
	var ifconfigIPv6Local, serverIPv6CIDR string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "server":
			if len(fields) >= 3 {
				serverNet = fields[1]
				serverMask = fields[2]
			}
		case "ifconfig":
			if len(fields) >= 3 {
				ifconfigLocal = fields[1]
				ifconfigMask = fields[2]
			}
		case "ifconfig-ipv6":
			// ifconfig-ipv6 <local>/<prefix> <remote>
			if len(fields) >= 2 {
				ifconfigIPv6Local = fields[1]
			}
		case "server-ipv6":
			// server-ipv6 <network>/<prefix> — OpenVPN auto-assigns ::1
			// to the server, so the effective gateway IP is <base>::1.
			serverIPv6CIDR = fields[1]
		}
	}

	// IPv4: preferred source is the `ifconfig <local> <netmask>` pair.
	// Privycs emits this together with `topology subnet` and expects the
	// stored value to be "<gateway-ip>/<prefix>" (e.g. 10.100.130.254/24),
	// NOT the masked network address. parseGatewayIPConfig in the
	// generator derives the pool from the gateway IP + netmask pair.
	if ifconfigLocal != "" && ifconfigMask != "" {
		if cidr := ipAndMaskToHostCIDR(ifconfigLocal, ifconfigMask); cidr != "" {
			info.ServerNetwork = cidr
		}
	}
	// Fallback: `server <network> <netmask>` — not Privycs-native. Keep
	// the host portion (it's the network address, which is still a valid
	// CIDR form the UI can display).
	if info.ServerNetwork == "" && serverNet != "" && serverMask != "" {
		if cidr := ipAndMaskToHostCIDR(serverNet, serverMask); cidr != "" {
			info.ServerNetwork = cidr
		}
	}

	// IPv6: same convention as IPv4 — store "<gateway-ipv6>/<prefix>",
	// not the masked network. Two possible sources:
	//   1. `ifconfig-ipv6 <local>/<prefix> <remote>` — explicit gateway IP.
	//   2. `server-ipv6 <network>/<prefix>` — OpenVPN pool directive; the
	//      server auto-binds to <network>::1, so that is the gateway.
	if ifconfigIPv6Local != "" {
		if _, _, err := net.ParseCIDR(ifconfigIPv6Local); err == nil {
			info.ServerNetworkIPv6 = ifconfigIPv6Local
		}
	}
	if info.ServerNetworkIPv6 == "" && serverIPv6CIDR != "" {
		if gw := ipv6NetworkToGatewayCIDR(serverIPv6CIDR); gw != "" {
			info.ServerNetworkIPv6 = gw
		}
	}
	return info
}

// ipv6NetworkToGatewayCIDR takes an IPv6 network CIDR like "fd42::/64" and
// returns the gateway-IP form "fd42::1/64" — OpenVPN's server-ipv6
// directive auto-assigns ::1 to the server, so synthesising ::1 makes the
// stored value reflect the actual gateway address and keeps the storage
// convention symmetric with IPv4.
func ipv6NetworkToGatewayCIDR(cidr string) string {
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil || ipNet.IP.To4() != nil {
		return ""
	}
	ones, bits := ipNet.Mask.Size()
	if bits != 128 {
		return ""
	}
	// Set the last byte to 1 to form the ::1 gateway address within the
	// network. Mutating a copy so we don't affect the parsed value.
	gw := make(net.IP, len(ipNet.IP))
	copy(gw, ipNet.IP)
	gw[len(gw)-1] = 1
	return fmt.Sprintf("%s/%d", gw.String(), ones)
}

// ipAndMaskToHostCIDR combines a host IP and a dotted-decimal netmask into
// a CIDR string that keeps the host portion intact. Example:
// "10.100.130.254" + "255.255.255.0" -> "10.100.130.254/24".
// Returns empty string if either input is invalid.
//
// This deliberately does NOT mask the IP down to the network address —
// Privycs stores the gateway IP in server_network, and downstream code
// (parseGatewayIPConfig) relies on that host portion to derive the pool.
func ipAndMaskToHostCIDR(ipStr, maskStr string) string {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return ""
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return ""
	}
	mask := parseDottedMask(maskStr)
	if mask == nil {
		return ""
	}
	ones, bits := mask.Size()
	if bits == 0 {
		return ""
	}
	return fmt.Sprintf("%s/%d", ip4.String(), ones)
}

// parseDottedMask parses a dotted-decimal netmask like "255.255.255.0"
// into a net.IPMask. Returns nil on invalid input.
var dottedOctetRe = regexp.MustCompile(`^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$`)

func parseDottedMask(s string) net.IPMask {
	m := dottedOctetRe.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	var b [4]byte
	for i := 0; i < 4; i++ {
		var v int
		if _, err := fmt.Sscanf(m[i+1], "%d", &v); err != nil || v < 0 || v > 255 {
			return nil
		}
		b[i] = byte(v)
	}
	return net.IPv4Mask(b[0], b[1], b[2], b[3])
}
