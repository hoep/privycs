package main

import (
	"fmt"
	"net"
	"regexp"
	"strings"
)

// Server-side checks for values that the gateway writes into VPN
// configuration files on a site (OpenVPN server.conf, swanctl.conf,
// wg/awg conf). The request structs carry `validate:` tags, but nothing in
// cmd/gateway evaluates them: a newline in a DNS entry injected arbitrary
// directives into a root-owned config, and a malformed value stopped the
// service on the site. Admin-only endpoints, so this is integrity, not
// privilege escalation; the checks are deliberately strict.

// configTokenUnsafe matches characters that end a line, open/close a block
// or quote a value in any of the three config formats.
var configTokenUnsafe = regexp.MustCompile(`[\x00-\x1f\x7f"{}\\]`)

// validateConfigToken rejects control characters, quotes, braces and
// backslashes in a single value written into a config file.
func validateConfigToken(field, value string) error {
	if configTokenUnsafe.MatchString(value) {
		return fmt.Errorf("%s contains characters that are not allowed (line breaks, quotes, braces or backslashes)", field)
	}
	return nil
}

func validateIPList(field string, values []string) error {
	for _, v := range values {
		if net.ParseIP(strings.TrimSpace(v)) == nil {
			return fmt.Errorf("%s: %q is not an IP address", field, v)
		}
	}
	return nil
}

func validateCIDRList(field string, values []string) error {
	for _, v := range values {
		if _, _, err := net.ParseCIDR(strings.TrimSpace(v)); err != nil {
			return fmt.Errorf("%s: %q is not a network in CIDR notation", field, v)
		}
	}
	return nil
}

func validatePortRange(field string, port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("%s must be between 1 and 65535", field)
	}
	return nil
}

var (
	openvpnProtocols = map[string]bool{"udp": true, "udp4": true, "udp6": true, "tcp": true, "tcp4": true, "tcp6": true,
		"tcp-server": true, "tcp4-server": true, "tcp6-server": true}
	openvpnCompress = map[string]bool{"": true, "none": true, "lz4": true, "lz4-v2": true, "lzo": true, "comp-lzo": true,
		"stub": true, "stub-v2": true}
	openvpnTLSModes = map[string]bool{"tls-auth": true, "tls-crypt": true, "tls-crypt-v2": true}
	// Cipher / digest names are OpenSSL identifiers like AES-256-GCM, SHA256.
	openvpnAlgoName = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)
)

// openvpnConfigValues are the effective values of an OpenVPN create/edit.
type openvpnConfigValues struct {
	ListenPort        int
	Protocol          string
	Cipher            string
	AuthDigest        string
	Compress          string
	TLSMode           string
	KeepaliveInterval int
	KeepaliveTimeout  int
	PushDNS           []string
	PushRoutes        []string
	Description       string
}

func validateOpenVPNConfigValues(v openvpnConfigValues) error {
	if err := validatePortRange("listen_port", v.ListenPort); err != nil {
		return err
	}
	if !openvpnProtocols[v.Protocol] {
		return fmt.Errorf("protocol %q is not supported", v.Protocol)
	}
	if v.Cipher != "" && !openvpnAlgoName.MatchString(v.Cipher) {
		return fmt.Errorf("cipher %q is not a valid cipher name", v.Cipher)
	}
	if v.AuthDigest != "" && !openvpnAlgoName.MatchString(v.AuthDigest) {
		return fmt.Errorf("auth digest %q is not a valid digest name", v.AuthDigest)
	}
	if !openvpnCompress[v.Compress] {
		return fmt.Errorf("compression %q is not supported", v.Compress)
	}
	if v.TLSMode != "" && !openvpnTLSModes[v.TLSMode] {
		return fmt.Errorf("TLS mode %q is not supported", v.TLSMode)
	}
	if v.KeepaliveInterval < 0 || v.KeepaliveTimeout < 0 {
		return fmt.Errorf("keepalive values must not be negative")
	}
	// OpenVPN refuses to start when the timeout is shorter than twice the
	// ping interval.
	if v.KeepaliveInterval > 0 && v.KeepaliveTimeout > 0 && v.KeepaliveTimeout < 2*v.KeepaliveInterval {
		return fmt.Errorf("keepalive timeout (%d s) must be at least twice the interval (%d s)", v.KeepaliveTimeout, v.KeepaliveInterval)
	}
	if err := validateIPList("push_dns", v.PushDNS); err != nil {
		return err
	}
	for _, r := range v.PushRoutes {
		if err := validateOpenVPNPushRoute(r); err != nil {
			return err
		}
	}
	return validateConfigToken("description", v.Description)
}

var (
	ipsecInterfaceName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,15}$`)
	// strongSwan proposal tokens: aes256gcm16-prfsha384-ecp384, default, ...
	ipsecProposal = regexp.MustCompile(`^[A-Za-z0-9_-]{1,200}$`)
	ipsecTSSuffix = regexp.MustCompile(`^\[[A-Za-z0-9]*(/[A-Za-z0-9%-]*)?\]$`)
)

// ipsecConfigValues are the effective values of an IPsec create/edit.
type ipsecConfigValues struct {
	InterfaceName string
	LocalID       string
	RemoteID      string
	IKEProposals  []string
	ESPProposals  []string
	LocalTS       []string
	RemoteTS      []string
	PushDNS       []string
	LocalAddrs    []string
	RemoteAddrs   []string
}

func validateIPSecConfigValues(v ipsecConfigValues) error {
	if v.InterfaceName != "" && !ipsecInterfaceName.MatchString(v.InterfaceName) {
		return fmt.Errorf("interface name must be 1-15 characters: letters, digits, '-' or '_'")
	}
	if err := validateConfigToken("local_id", v.LocalID); err != nil {
		return err
	}
	if err := validateConfigToken("remote_id", v.RemoteID); err != nil {
		return err
	}
	for _, p := range append(append([]string{}, v.IKEProposals...), v.ESPProposals...) {
		if !ipsecProposal.MatchString(strings.TrimSpace(p)) {
			return fmt.Errorf("proposal %q is not valid (letters, digits, '-' and '_' only)", p)
		}
	}
	for _, ts := range append(append([]string{}, v.LocalTS...), v.RemoteTS...) {
		t := strings.TrimSpace(ts)
		// Optional strongSwan protocol/port suffix: 10.0.0.0/24[udp/53].
		if i := strings.IndexByte(t, '['); i > 0 && strings.HasSuffix(t, "]") {
			if !ipsecTSSuffix.MatchString(t[i:]) {
				return fmt.Errorf("traffic selector %q has an invalid [protocol/port] suffix", ts)
			}
			t = t[:i]
		}
		if t == "dynamic" {
			continue
		}
		if _, _, err := net.ParseCIDR(t); err != nil && net.ParseIP(t) == nil {
			return fmt.Errorf("traffic selector %q must be a CIDR, an IP address or 'dynamic'", ts)
		}
	}
	if err := validateIPList("push_dns", v.PushDNS); err != nil {
		return err
	}
	for _, a := range append(append([]string{}, v.LocalAddrs...), v.RemoteAddrs...) {
		if err := validateConfigToken("address", a); err != nil {
			return err
		}
	}
	return nil
}

// validateWireGuardConfigValues checks the numeric fields of a WireGuard
// create/edit (0 = keep the stored or default value) and the DNS entries.
// wg-quick accepts search domains next to IP addresses in DNS =.
func validateWireGuardConfigValues(listenPort, mtu int, dns []string) error {
	if listenPort != 0 {
		if err := validatePortRange("listen_port", listenPort); err != nil {
			return err
		}
	}
	if mtu != 0 && (mtu < 576 || mtu > 9000) {
		return fmt.Errorf("MTU must be between 576 and 9000")
	}
	for _, d := range dns {
		d = strings.TrimSpace(d)
		if net.ParseIP(d) != nil {
			continue
		}
		if !wireguardDNSSearchDomain.MatchString(d) {
			return fmt.Errorf("DNS entry %q is neither an IP address nor a search domain", d)
		}
	}
	return nil
}

var wireguardDNSSearchDomain = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,62}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,62}[A-Za-z0-9])?)*$`)

// validateOpenVPNPushRoute accepts a push route in CIDR form (what the edit
// form asks for) or in OpenVPN's own syntax "network netmask [gateway]".
// The second form is what the agent's config sync stores for the DNS pin
// routes ("10.100.10.150 255.255.255.255 vpn_gateway"); rejecting it made
// every edit of such an interface fail (0.9.6.45).
func validateOpenVPNPushRoute(route string) error {
	r := strings.TrimSpace(route)
	if err := validateConfigToken("push_routes", r); err != nil {
		return err
	}
	if _, _, err := net.ParseCIDR(r); err == nil {
		return nil
	}
	f := strings.Fields(r)
	if len(f) >= 1 && len(f) <= 3 && net.ParseIP(f[0]) != nil && net.ParseIP(f[0]).To4() != nil {
		maskOK := len(f) < 2 || isIPv4Netmask(f[1])
		gwOK := len(f) < 3 || openvpnRouteGateways[f[2]] || net.ParseIP(f[2]) != nil
		if maskOK && gwOK {
			return nil
		}
	}
	return fmt.Errorf("push_routes: %q is neither a CIDR network nor \"network netmask [gateway]\"", route)
}

var openvpnRouteGateways = map[string]bool{"vpn_gateway": true, "net_gateway": true, "remote_host": true}

func isIPv4Netmask(s string) bool {
	ip := net.ParseIP(s).To4()
	if ip == nil {
		return false
	}
	ones, bits := net.IPMask(ip).Size()
	return bits == 32 && ones >= 0
}
