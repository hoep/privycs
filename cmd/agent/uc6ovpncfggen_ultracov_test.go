package main

import (
	"strings"
	"testing"
)

// ============================================================================
// Coverage tests for cmd/agent/openvpn_config_generator.go
// All functions in the target file are pure (generators/parsers/formatters),
// so no package-level var swaps are needed here.
// ============================================================================

func Uc6OvpnCfgGenAssertContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Errorf("expected output to contain %q\n--- output ---\n%s", needle, haystack)
	}
}

func Uc6OvpnCfgGenAssertNotContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if strings.Contains(haystack, needle) {
		t.Errorf("expected output NOT to contain %q\n--- output ---\n%s", needle, haystack)
	}
}

func TestUc6OvpnCfgGenCidrToNetmask(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"slash24", "10.100.150.0/24", "10.100.150.0 255.255.255.0"},
		{"slash16", "172.16.0.0/16", "172.16.0.0 255.255.0.0"},
		{"slash8", "10.0.0.0/8", "10.0.0.0 255.0.0.0"},
		{"host_bits_masked", "10.100.150.5/24", "10.100.150.0 255.255.255.0"},
		{"invalid_passthrough", "not-a-cidr", "not-a-cidr"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cidrToNetmask(tc.in); got != tc.want {
				t.Errorf("cidrToNetmask(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestUc6OvpnCfgGenParseIPAndMask(t *testing.T) {
	comp, err := parseIPAndMask("10.100.150.254/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if comp.gatewayIP.String() != "10.100.150.254" {
		t.Errorf("gatewayIP = %q, want 10.100.150.254", comp.gatewayIP.String())
	}
	if comp.networkIP.String() != "10.100.150.0" {
		t.Errorf("networkIP = %q, want 10.100.150.0", comp.networkIP.String())
	}
	if comp.netmaskStr != "255.255.255.0" {
		t.Errorf("netmaskStr = %q, want 255.255.255.0", comp.netmaskStr)
	}
}

func TestUc6OvpnCfgGenParseIPAndMaskErrors(t *testing.T) {
	if _, err := parseIPAndMask("garbage"); err == nil {
		t.Error("expected error for invalid CIDR")
	}
	// IPv6 CIDR: ip.To4() returns nil -> error path.
	if _, err := parseIPAndMask("fd47:42:42::1/64"); err == nil {
		t.Error("expected error for IPv6 CIDR (not IPv4)")
	}
}

func TestUc6OvpnCfgGenCalculateClientPoolGatewayLow(t *testing.T) {
	// Gateway .1 -> pool starts at .2, ends at broadcast-1.
	comp, err := parseIPAndMask("10.100.150.1/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	start, end := calculateClientPool(comp)
	if start != "10.100.150.2" {
		t.Errorf("poolStart = %q, want 10.100.150.2", start)
	}
	if end != "10.100.150.254" {
		t.Errorf("poolEnd = %q, want 10.100.150.254", end)
	}
}

func TestUc6OvpnCfgGenCalculateClientPoolGatewayMiddle(t *testing.T) {
	// Gateway .254 (middle/high) -> pool .1 .. gateway-1.
	comp, err := parseIPAndMask("10.100.150.254/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	start, end := calculateClientPool(comp)
	if start != "10.100.150.1" {
		t.Errorf("poolStart = %q, want 10.100.150.1", start)
	}
	if end != "10.100.150.253" {
		t.Errorf("poolEnd = %q, want 10.100.150.253", end)
	}
}

func TestUc6OvpnCfgGenParseGatewayIPConfig(t *testing.T) {
	gw, nm, ps, pe := parseGatewayIPConfig("10.100.150.254/24")
	if gw != "10.100.150.254" || nm != "255.255.255.0" || ps != "10.100.150.1" || pe != "10.100.150.253" {
		t.Errorf("got gw=%q nm=%q ps=%q pe=%q", gw, nm, ps, pe)
	}
}

func TestUc6OvpnCfgGenParseGatewayIPConfigEmptyAndInvalid(t *testing.T) {
	if gw, _, _, _ := parseGatewayIPConfig(""); gw != "" {
		t.Errorf("empty input should yield empty gateway, got %q", gw)
	}
	// IPv6 -> parseIPAndMask errors -> all empty.
	if gw, nm, ps, pe := parseGatewayIPConfig("fd47::1/64"); gw != "" || nm != "" || ps != "" || pe != "" {
		t.Errorf("ipv6 input should yield empties, got gw=%q nm=%q ps=%q pe=%q", gw, nm, ps, pe)
	}
}

func TestUc6OvpnCfgGenParseIPv6NetworkPureNetwork(t *testing.T) {
	gw, prefix, peer, poolStart, ok := parseIPv6Network("fd47:42:42::/64")
	if !ok {
		t.Fatal("expected ok=true")
	}
	if prefix != 64 {
		t.Errorf("prefix = %d, want 64", prefix)
	}
	// Pure network: server synthesised to ::1.
	if gw != "fd47:42:42::1" {
		t.Errorf("gateway = %q, want fd47:42:42::1", gw)
	}
	// server collides with network+1, so pool starts at ::2.
	if poolStart != "fd47:42:42::2" {
		t.Errorf("poolStart = %q, want fd47:42:42::2", poolStart)
	}
	if peer != poolStart {
		t.Errorf("peer %q should equal poolStart %q", peer, poolStart)
	}
}

func TestUc6OvpnCfgGenParseIPv6NetworkMaxHost(t *testing.T) {
	// WG-style max-host input: host bits preserved as the gateway address.
	gw, prefix, peer, poolStart, ok := parseIPv6Network("fd47:42:42::ffff:ffff:ffff:ffff/64")
	if !ok {
		t.Fatal("expected ok=true")
	}
	if prefix != 64 {
		t.Errorf("prefix = %d, want 64", prefix)
	}
	if gw != "fd47:42:42:0:ffff:ffff:ffff:ffff" {
		t.Errorf("gateway = %q", gw)
	}
	// Server does not collide with network+1 -> pool starts at ::1.
	if poolStart != "fd47:42:42::1" {
		t.Errorf("poolStart = %q, want fd47:42:42::1", poolStart)
	}
	if peer != poolStart {
		t.Errorf("peer %q should equal poolStart %q", peer, poolStart)
	}
}

func TestUc6OvpnCfgGenParseIPv6NetworkErrors(t *testing.T) {
	if _, _, _, _, ok := parseIPv6Network("10.0.0.0/24"); ok {
		t.Error("IPv4 CIDR should return ok=false")
	}
	if _, _, _, _, ok := parseIPv6Network("garbage"); ok {
		t.Error("garbage should return ok=false")
	}
}

func TestUc6OvpnCfgGenGenerateServerConfigServerRole(t *testing.T) {
	data := getServerConfigDefaults()
	data.InterfaceName = "ovpn0"
	data.InterfaceRole = "server"
	data.InterfaceMode = "server"
	data.GatewayIP = "10.100.150.254"
	data.Netmask = "255.255.255.0"
	data.PoolStart = "10.100.150.1"
	data.PoolEnd = "10.100.150.253"
	data.PushRoutes = []string{"192.168.1.0 255.255.255.0", "fd00::/64"}
	data.PushDNS = []string{"10.100.10.8", "fd00::8"}
	data.CAPath = "/etc/openvpn/ca.crt"
	data.ServerCertPath = "/etc/openvpn/server.crt"
	data.ServerKeyPath = "/etc/openvpn/server.key"
	data.TLSCryptKeyPath = "/etc/openvpn/tc.key"
	data.CCDDir = "/etc/openvpn/ccd"
	data.LogFile = "/var/log/openvpn/ovpn0.log"
	data.StatusFile = "/var/log/openvpn/ovpn0-status.log"
	data.ManagementPort = 7194
	data.CRLPath = "/etc/openvpn/crl.pem"

	out, err := GenerateServerConfig(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	Uc6OvpnCfgGenAssertContains(t, out, "mode server")
	Uc6OvpnCfgGenAssertContains(t, out, "ifconfig 10.100.150.254 255.255.255.0")
	Uc6OvpnCfgGenAssertContains(t, out, "ifconfig-pool 10.100.150.1 10.100.150.253")
	Uc6OvpnCfgGenAssertContains(t, out, `push "route-gateway 10.100.150.254"`)
	Uc6OvpnCfgGenAssertContains(t, out, `push "redirect-gateway def1 bypass-dhcp"`)
	// IPv6 route uses route-ipv6 directive via containsColon.
	Uc6OvpnCfgGenAssertContains(t, out, `push "route-ipv6 fd00::/64"`)
	Uc6OvpnCfgGenAssertContains(t, out, `push "route 192.168.1.0 255.255.255.0"`)
	// DNS: v4 and v6 forms.
	Uc6OvpnCfgGenAssertContains(t, out, `push "dhcp-option DNS 10.100.10.8"`)
	Uc6OvpnCfgGenAssertContains(t, out, `push "dhcp-option DNS6 fd00::8"`)
	Uc6OvpnCfgGenAssertContains(t, out, "ca /etc/openvpn/ca.crt")
	Uc6OvpnCfgGenAssertContains(t, out, "tls-crypt /etc/openvpn/tc.key")
	Uc6OvpnCfgGenAssertContains(t, out, "client-config-dir /etc/openvpn/ccd")
	Uc6OvpnCfgGenAssertContains(t, out, "management 127.0.0.1 7194")
	Uc6OvpnCfgGenAssertContains(t, out, "crl-verify /etc/openvpn/crl.pem")
	// NAT scripts for server role.
	Uc6OvpnCfgGenAssertContains(t, out, "up /etc/openvpn/scripts/ovpn0-nat-up.sh")
}

func TestUc6OvpnCfgGenGenerateServerConfigDualStack(t *testing.T) {
	data := getServerConfigDefaults()
	data.InterfaceRole = "server"
	data.InterfaceMode = "server"
	data.GatewayIP = "10.100.150.254"
	data.Netmask = "255.255.255.0"
	data.PoolStart = "10.100.150.1"
	data.PoolEnd = "10.100.150.253"
	data.GatewayIPv6 = "fd47:42:42::1"
	data.GatewayIPv6Prefix = 64
	data.PeerIPv6 = "fd47:42:42::2"
	data.PoolStartIPv6 = "fd47:42:42::2"
	data.PoolPrefixIPv6 = 64

	out, err := GenerateServerConfig(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	Uc6OvpnCfgGenAssertContains(t, out, "ifconfig-ipv6 fd47:42:42::1/64 fd47:42:42::2")
	Uc6OvpnCfgGenAssertContains(t, out, "ifconfig-ipv6-pool fd47:42:42::2/64")
	// dual-stack redirect-gateway includes ipv6 keyword.
	Uc6OvpnCfgGenAssertContains(t, out, `push "redirect-gateway ipv6 def1 bypass-dhcp"`)
}

func TestUc6OvpnCfgGenGenerateServerConfigRoutingRole(t *testing.T) {
	data := getServerConfigDefaults()
	data.InterfaceRole = "routing"
	data.InterfaceMode = "server"
	data.ServerNetwork = "10.8.0.0 255.255.255.0"

	out, err := GenerateServerConfig(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	Uc6OvpnCfgGenAssertContains(t, out, "client-to-client")
	// No GatewayIP -> falls back to server directive.
	Uc6OvpnCfgGenAssertContains(t, out, "server 10.8.0.0 255.255.255.0")
	Uc6OvpnCfgGenAssertNotContains(t, out, "redirect-gateway")
}

func TestUc6OvpnCfgGenGenerateServerConfigOverlayClients(t *testing.T) {
	data := getServerConfigDefaults()
	data.InterfaceRole = "overlay_clients"
	data.InterfaceMode = "server"

	out, err := GenerateServerConfig(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Default MTU 1320 branch when TunMTU is 0.
	Uc6OvpnCfgGenAssertContains(t, out, "tun-mtu 1320")
	Uc6OvpnCfgGenAssertContains(t, out, "mtu-disc yes")
	Uc6OvpnCfgGenAssertContains(t, out, "mssfix 1260")
}

func TestUc6OvpnCfgGenGenerateServerConfigOverlayClientsCustomMTU(t *testing.T) {
	data := getServerConfigDefaults()
	data.InterfaceRole = "overlay_clients"
	data.InterfaceMode = "server"
	data.TunMTU = 1400

	out, err := GenerateServerConfig(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	Uc6OvpnCfgGenAssertContains(t, out, "tun-mtu 1400")
}

func TestUc6OvpnCfgGenGenerateServerConfigClientMode(t *testing.T) {
	data := getServerConfigDefaults()
	data.InterfaceMode = "client"

	out, err := GenerateServerConfig(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	Uc6OvpnCfgGenAssertContains(t, out, "remote-cert-tls server")
	Uc6OvpnCfgGenAssertNotContains(t, out, "mode server")
	Uc6OvpnCfgGenAssertNotContains(t, out, "max-clients")
}

func TestUc6OvpnCfgGenGenerateServerConfigCustomMTUNonOverlay(t *testing.T) {
	data := getServerConfigDefaults()
	data.InterfaceRole = "server"
	data.InterfaceMode = "server"
	data.TunMTU = 1450

	out, err := GenerateServerConfig(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	Uc6OvpnCfgGenAssertContains(t, out, "# Custom MTU configuration")
	Uc6OvpnCfgGenAssertContains(t, out, "tun-mtu 1450")
}

func TestUc6OvpnCfgGenGenerateClientConfigEmbedded(t *testing.T) {
	data := ClientConfigData{
		ClientName:    "alice",
		Protocol:      "udp",
		ServerAddress: "vpn.example.com",
		ServerPort:    1194,
		Cipher:        "AES-256-GCM",
		AuthDigest:    "SHA256",
		TLSVersionMin: "1.2",
		EmbedCerts:    true,
		CACert:        "CA-PEM",
		ClientCert:    "CERT-PEM",
		ClientKey:     "KEY-PEM",
		TLSAuth:       "TA-PEM",
	}
	out, err := GenerateClientConfig(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	Uc6OvpnCfgGenAssertContains(t, out, "# Client: alice")
	Uc6OvpnCfgGenAssertContains(t, out, "remote vpn.example.com 1194")
	Uc6OvpnCfgGenAssertContains(t, out, "cipher AES-256-GCM")
	Uc6OvpnCfgGenAssertContains(t, out, "tls-version-min 1.2")
	Uc6OvpnCfgGenAssertContains(t, out, "key-direction 1")
	Uc6OvpnCfgGenAssertContains(t, out, "<ca>")
	Uc6OvpnCfgGenAssertContains(t, out, "CA-PEM")
	Uc6OvpnCfgGenAssertContains(t, out, "<tls-auth>")
	Uc6OvpnCfgGenAssertContains(t, out, "TA-PEM")
}

func TestUc6OvpnCfgGenGenerateClientConfigFileRefs(t *testing.T) {
	data := ClientConfigData{
		ClientName:    "bob",
		Protocol:      "tcp",
		ServerAddress: "10.0.0.1",
		ServerPort:    443,
		Cipher:        "AES-128-GCM",
		AuthDigest:    "SHA512",
		EmbedCerts:    false,
	}
	out, err := GenerateClientConfig(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	Uc6OvpnCfgGenAssertContains(t, out, "ca ca.crt")
	Uc6OvpnCfgGenAssertContains(t, out, "cert bob.crt")
	Uc6OvpnCfgGenAssertContains(t, out, "key bob.key")
	// No TLSVersionMin -> directive omitted.
	Uc6OvpnCfgGenAssertNotContains(t, out, "tls-version-min")
	// No TLSAuth -> no ta.key line.
	Uc6OvpnCfgGenAssertNotContains(t, out, "ta.key")
}

func TestUc6OvpnCfgGenGenerateCCDConfig(t *testing.T) {
	out := GenerateCCDConfig("10.100.150.42", []string{"192.168.0.0 255.255.0.0", ""}, []string{"172.16.0.0 255.240.0.0", ""})
	Uc6OvpnCfgGenAssertContains(t, out, "ifconfig-push 10.100.150.42 255.255.255.0")
	Uc6OvpnCfgGenAssertContains(t, out, `push "route 192.168.0.0 255.255.0.0"`)
	Uc6OvpnCfgGenAssertContains(t, out, "iroute 172.16.0.0 255.240.0.0")
}

func TestUc6OvpnCfgGenGenerateCCDConfigEmpty(t *testing.T) {
	out := GenerateCCDConfig("", nil, nil)
	if out != "" {
		t.Errorf("expected empty CCD, got %q", out)
	}
}

func TestUc6OvpnCfgGenGetServerConfigDefaults(t *testing.T) {
	d := getServerConfigDefaults()
	if d.Port != 1194 {
		t.Errorf("Port = %d, want 1194", d.Port)
	}
	if d.Protocol != "udp6" {
		t.Errorf("Protocol = %q, want udp6", d.Protocol)
	}
	if d.Topology != "subnet" {
		t.Errorf("Topology = %q, want subnet", d.Topology)
	}
	if d.Cipher != "AES-256-GCM" || d.AuthDigest != "SHA256" || d.TLSVersionMin != "1.2" {
		t.Errorf("security defaults wrong: %+v", d.SecurityServerConfig)
	}
	if d.KeepaliveInterval != 10 || d.KeepaliveTimeout != 120 || d.MaxClients != 100 {
		t.Errorf("connection defaults wrong: %+v", d.ConnectionServerConfig)
	}
}

func TestUc6OvpnCfgGenParseServerConfigFromArgsFull(t *testing.T) {
	args := map[string]interface{}{
		"interface_name":     "ovpn5",
		"listen_port":        float64(1195),
		"protocol":           "tcp",
		"device_type":        "tap",
		"topology":           "net30",
		"server_network":     "10.100.150.254/24",
		"push_routes":        "10.1.0.0 255.255.0.0, 10.2.0.0 255.255.0.0",
		"push_dns":           []interface{}{"10.100.10.8", "10.100.11.8"},
		"ca_path":            "/x/ca.crt",
		"cipher":             "AES-128-GCM",
		"auth_digest":        "SHA512",
		"tls_version_min":    "1.3",
		"keepalive_interval": float64(15),
		"keepalive_timeout":  float64(60),
		"max_clients":        float64(50),
		"duplicate_cn":       true,
		"tun_mtu":            float64(1400),
		"log_file":           "/var/log/x.log",
		"status_file":        "/var/log/x-status.log",
		"status_interval":    float64(5),
		"log_verbosity":      float64(4),
		"management_port":    float64(9999),
		"ccd_dir":            "/etc/openvpn/ccd",
		"crl_path":           "/etc/openvpn/crl.pem",
		"interface_role":     "server",
		"interface_mode":     "server",
		"tls_mode":           "tls-crypt",
		"tls_crypt_key_path": "/etc/openvpn/tc.key",
	}
	d := ParseServerConfigFromArgs(args)
	if d.InterfaceName != "ovpn5" || d.Port != 1195 || d.Protocol != "tcp" || d.DeviceType != "tap" || d.Topology != "net30" {
		t.Errorf("basic parse wrong: %+v", d.BasicServerConfig)
	}
	if d.GatewayIP != "10.100.150.254" || d.PoolStart != "10.100.150.1" {
		t.Errorf("network parse wrong: gw=%q ps=%q", d.GatewayIP, d.PoolStart)
	}
	if len(d.PushRoutes) != 2 || d.PushRoutes[1] != "10.2.0.0 255.255.0.0" {
		t.Errorf("push_routes parse wrong: %v", d.PushRoutes)
	}
	if len(d.PushDNS) != 2 || d.PushDNS[0] != "10.100.10.8" {
		t.Errorf("push_dns parse wrong: %v", d.PushDNS)
	}
	if d.Cipher != "AES-128-GCM" || d.AuthDigest != "SHA512" || d.TLSVersionMin != "1.3" {
		t.Errorf("security parse wrong: %+v", d.SecurityServerConfig)
	}
	if d.KeepaliveInterval != 15 || d.MaxClients != 50 || !d.DuplicateCN || d.TunMTU != 1400 {
		t.Errorf("connection parse wrong: %+v", d.ConnectionServerConfig)
	}
	if d.ManagementPort != 9999 || d.CCDDir != "/etc/openvpn/ccd" || d.CRLPath != "/etc/openvpn/crl.pem" {
		t.Errorf("scripts parse wrong: %+v", d.ManagementServerConfig)
	}
	if d.TLSCryptKeyPath != "/etc/openvpn/tc.key" {
		t.Errorf("tls-crypt path wrong: %q", d.TLSCryptKeyPath)
	}
	if d.InterfaceRole != "server" || d.InterfaceMode != "server" {
		t.Errorf("role/mode parse wrong: %+v", d.RoleModeServerConfig)
	}
}

func TestUc6OvpnCfgGenParseNetworkConfigServerDirectiveFallback(t *testing.T) {
	// A pure network (gateway .0) yields poolStart .1 etc, so gatewayIP is set.
	// To exercise the server-directive fallback, use a network the gateway
	// parse yields empty for is not possible with valid IPv4; instead cover
	// the array-form push_routes + []string push_dns branches.
	args := map[string]interface{}{
		"server_network": "10.100.150.254/24",
		"push_routes":    []interface{}{"10.9.0.0 255.255.0.0", ""},
		"push_dns":       []string{"1.1.1.1", ""},
	}
	d := getServerConfigDefaults()
	parseNetworkConfig(args, &d)
	if len(d.PushRoutes) != 1 || d.PushRoutes[0] != "10.9.0.0 255.255.0.0" {
		t.Errorf("array push_routes wrong: %v", d.PushRoutes)
	}
	if len(d.PushDNS) != 1 || d.PushDNS[0] != "1.1.1.1" {
		t.Errorf("[]string push_dns wrong: %v", d.PushDNS)
	}
}

func TestUc6OvpnCfgGenParseNetworkConfigStringArrayRoutesAndIPv6(t *testing.T) {
	args := map[string]interface{}{
		"push_routes":         []string{"10.5.0.0 255.255.0.0", ""},
		"push_dns":            "8.8.8.8, 8.8.4.4",
		"server_network_ipv6": "fd47:42:42::/64",
	}
	d := getServerConfigDefaults()
	parseNetworkConfig(args, &d)
	if len(d.PushRoutes) != 1 || d.PushRoutes[0] != "10.5.0.0 255.255.0.0" {
		t.Errorf("[]string push_routes wrong: %v", d.PushRoutes)
	}
	if len(d.PushDNS) != 2 {
		t.Errorf("string push_dns wrong: %v", d.PushDNS)
	}
	if d.GatewayIPv6 != "fd47:42:42::1" || d.GatewayIPv6Prefix != 64 || d.PoolStartIPv6 != "fd47:42:42::2" {
		t.Errorf("ipv6 parse wrong: gw=%q prefix=%d pool=%q", d.GatewayIPv6, d.GatewayIPv6Prefix, d.PoolStartIPv6)
	}
}

func TestUc6OvpnCfgGenParseNetworkConfigInvalidIPv6(t *testing.T) {
	args := map[string]interface{}{
		"server_network_ipv6": "not-a-v6-cidr",
	}
	d := getServerConfigDefaults()
	parseNetworkConfig(args, &d)
	if d.GatewayIPv6 != "" {
		t.Errorf("invalid ipv6 should leave GatewayIPv6 empty, got %q", d.GatewayIPv6)
	}
	// ServerNetworkIPv6 is still recorded raw.
	if d.ServerNetworkIPv6 != "not-a-v6-cidr" {
		t.Errorf("raw ServerNetworkIPv6 = %q", d.ServerNetworkIPv6)
	}
}

func TestUc6OvpnCfgGenParsePKIConfigModes(t *testing.T) {
	// tls-auth mode
	d := getServerConfigDefaults()
	parsePKIConfig(map[string]interface{}{
		"tls_mode":           "tls-auth",
		"tls_auth_key_path":  "/ta.key",
		"tls_crypt_key_path": "/tc.key",
	}, &d)
	if d.TLSAuthKeyPath != "/ta.key" || d.TLSCryptKeyPath != "" {
		t.Errorf("tls-auth mode wrong: ta=%q tc=%q", d.TLSAuthKeyPath, d.TLSCryptKeyPath)
	}

	// tls-crypt-v2 mode
	d2 := getServerConfigDefaults()
	parsePKIConfig(map[string]interface{}{
		"tls_mode":                     "tls-crypt-v2",
		"tls_crypt_v2_server_key_path": "/tcv2.key",
	}, &d2)
	if d2.TLSCryptV2ServerKeyPath != "/tcv2.key" {
		t.Errorf("tls-crypt-v2 mode wrong: %q", d2.TLSCryptV2ServerKeyPath)
	}

	// none mode
	d3 := getServerConfigDefaults()
	parsePKIConfig(map[string]interface{}{
		"tls_mode":          "none",
		"tls_auth_key_path": "/ta.key",
	}, &d3)
	if d3.TLSAuthKeyPath != "" {
		t.Errorf("none mode should emit nothing, got %q", d3.TLSAuthKeyPath)
	}

	// default (legacy, no explicit mode): honour supplied paths
	d4 := getServerConfigDefaults()
	parsePKIConfig(map[string]interface{}{
		"ca_path":            "/ca",
		"server_cert_path":   "/cert",
		"server_key_path":    "/key",
		"dh_params_path":     "/dh",
		"tls_auth_key_path":  "/ta",
		"tls_crypt_key_path": "/tc",
	}, &d4)
	if d4.CAPath != "/ca" || d4.ServerCertPath != "/cert" || d4.ServerKeyPath != "/key" || d4.DHParamsPath != "/dh" {
		t.Errorf("pki paths wrong: %+v", d4.PKIServerConfig)
	}
	if d4.TLSAuthKeyPath != "/ta" || d4.TLSCryptKeyPath != "/tc" {
		t.Errorf("legacy tls paths wrong: ta=%q tc=%q", d4.TLSAuthKeyPath, d4.TLSCryptKeyPath)
	}
}

func TestUc6OvpnCfgGenParseScriptsConfigAutoManagementPort(t *testing.T) {
	d := getServerConfigDefaults()
	d.Port = 1194
	parseScriptsConfig(map[string]interface{}{
		"management_password":      "secret",
		"client_connect_script":    "/cc.sh",
		"client_disconnect_script": "/cd.sh",
	}, &d)
	// No management_port -> auto 6000 + Port.
	if d.ManagementPort != 7194 {
		t.Errorf("auto management port = %d, want 7194", d.ManagementPort)
	}
	if d.ManagementPassword != "secret" || d.ClientConnectScript != "/cc.sh" || d.ClientDisconnectScript != "/cd.sh" {
		t.Errorf("scripts parse wrong: %+v", d.ManagementServerConfig)
	}
}

func TestUc6OvpnCfgGenParseConnectionConfigZeroMTUIgnored(t *testing.T) {
	d := getServerConfigDefaults()
	parseConnectionConfig(map[string]interface{}{
		"tun_mtu": float64(0),
	}, &d)
	if d.TunMTU != 0 {
		t.Errorf("tun_mtu 0 should be ignored, got %d", d.TunMTU)
	}
}

func TestUc6OvpnCfgGenParseLoggingConfig(t *testing.T) {
	d := getServerConfigDefaults()
	parseLoggingConfig(map[string]interface{}{
		"log_file":        "/l.log",
		"status_file":     "/s.log",
		"status_interval": float64(7),
		"log_verbosity":   float64(5),
	}, &d)
	if d.LogFile != "/l.log" || d.StatusFile != "/s.log" || d.StatusInterval != 7 || d.LogVerbosity != 5 {
		t.Errorf("logging parse wrong: %+v", d.LoggingServerConfig)
	}
}
