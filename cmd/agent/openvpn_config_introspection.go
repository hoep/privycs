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
// directives and returns the resulting CIDR subnets. Supports the two
// canonical forms used by Privycs-generated configs:
//
//  1. `server <network> <netmask>` — OpenVPN's built-in directive. The
//     returned CIDR is <network>/<prefix> where prefix is derived from the
//     netmask.
//  2. `ifconfig <local> <remote-or-netmask>` + `topology subnet` — the
//     form Privycs actually emits. The subnet is derived by masking
//     <local> with <netmask> and prepending the prefix from <netmask>.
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
	var ifconfigLocal, ifconfigMask string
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
				if cidr := networkAndMaskToCIDR(fields[1], fields[2]); cidr != "" {
					info.ServerNetwork = cidr
				}
			}
		case "ifconfig":
			if len(fields) >= 3 {
				ifconfigLocal = fields[1]
				ifconfigMask = fields[2]
			}
		case "server-ipv6":
			if _, _, err := net.ParseCIDR(fields[1]); err == nil {
				info.ServerNetworkIPv6 = fields[1]
			}
		}
	}
	// If we didn't see a `server` directive but we did see `ifconfig`,
	// derive the network from the ifconfig pair. Privycs configs use this
	// form together with `topology subnet`.
	if info.ServerNetwork == "" && ifconfigLocal != "" && ifconfigMask != "" {
		if cidr := networkAndMaskToCIDR(ifconfigLocal, ifconfigMask); cidr != "" {
			info.ServerNetwork = cidr
		}
	}
	return info
}

// networkAndMaskToCIDR combines an IP and a dotted-decimal netmask into a
// normalised CIDR string (e.g. "10.100.130.254" + "255.255.255.0" ->
// "10.100.130.0/24"). Returns empty string if either input is invalid.
func networkAndMaskToCIDR(ipStr, maskStr string) string {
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
	network := ip4.Mask(mask)
	ones, bits := mask.Size()
	if bits == 0 {
		return ""
	}
	return fmt.Sprintf("%s/%d", network.String(), ones)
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
