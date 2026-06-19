package main

import (
	"strings"
	"testing"
)

// These tests focus on the PURE string-building generators in
// openvpn_config_generator.go (GenerateServerConfig / GenerateClientConfig /
// GenerateCCDConfig) plus the pure CIDR/IPv6 helpers cidrToNetmask and
// parseIPv6Network. They assert the ACTUAL directives the text/template emits
// for representative role/protocol/MTU/DNS inputs -- not just non-emptiness.
//
// A distinct TestOvpnGen* prefix avoids symbol collisions with the existing
// openvpn_config_generator_test.go in the same package.

// assertOvpnGenContains fails if want is not a substring of got.
func assertOvpnGenContains(t *testing.T, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Errorf("expected output to contain %q\n---full output---\n%s", want, got)
	}
}

// assertOvpnGenNotContains fails if unwanted IS a substring of got.
func assertOvpnGenNotContains(t *testing.T, got, unwanted string) {
	t.Helper()
	if strings.Contains(got, unwanted) {
		t.Errorf("expected output NOT to contain %q\n---full output---\n%s", unwanted, got)
	}
}

// baseServerData returns a minimally-populated server config in "server" mode
// with an IPv4 gateway, suitable for tweaking per-test.
func baseServerData() ServerConfigData {
	d := getServerConfigDefaults()
	d.InterfaceName = "ovpn0"
	d.Port = 1194
	d.Protocol = "udp6"
	d.DeviceType = "tun"
	d.Topology = "subnet"
	d.GatewayIP = "10.100.150.254"
	d.Netmask = "255.255.255.0"
	d.PoolStart = "10.100.150.1"
	d.PoolEnd = "10.100.150.253"
	d.InterfaceMode = "server"
	d.InterfaceRole = "routing"
	return d
}

// TestOvpnGenServerRoutingRole verifies the routing role emits client-to-client,
// server-mode core directives, the ifconfig/pool pair, and the cipher/auth/keepalive
// lines from the defaults.
func TestOvpnGenServerRoutingRole(t *testing.T) {
	d := baseServerData()
	d.InterfaceRole = "routing"

	out, err := GenerateServerConfig(d)
	if err != nil {
		t.Fatalf("GenerateServerConfig returned error: %v", err)
	}

	// Server-mode skeleton (mode server + tls-server, not "client").
	assertOvpnGenContains(t, out, "mode server")
	assertOvpnGenContains(t, out, "tls-server")
	assertOvpnGenContains(t, out, "multihome")
	assertOvpnGenContains(t, out, "dev tun")
	assertOvpnGenContains(t, out, "port 1194")
	assertOvpnGenContains(t, out, "proto udp6")
	assertOvpnGenContains(t, out, "topology subnet")
	assertOvpnGenContains(t, out, `push "topology subnet"`)

	// ifconfig + pool + route-gateway pushed (wintun fix).
	assertOvpnGenContains(t, out, "ifconfig 10.100.150.254 255.255.255.0")
	assertOvpnGenContains(t, out, "ifconfig-pool 10.100.150.1 10.100.150.253")
	assertOvpnGenContains(t, out, `push "route-gateway 10.100.150.254"`)

	// routing role -> client-to-client and NO redirect-gateway / NAT scripts.
	assertOvpnGenContains(t, out, "client-to-client")
	assertOvpnGenNotContains(t, out, "redirect-gateway")
	assertOvpnGenNotContains(t, out, "nat-up.sh")

	// Security/connection defaults.
	assertOvpnGenContains(t, out, "cipher AES-256-GCM")
	assertOvpnGenContains(t, out, "auth SHA256")
	assertOvpnGenContains(t, out, "tls-version-min 1.2")
	assertOvpnGenContains(t, out, "remote-cert-tls client")
	assertOvpnGenContains(t, out, "keepalive 10 120")
	assertOvpnGenContains(t, out, "max-clients 100")
	assertOvpnGenContains(t, out, "disable-dco")
	assertOvpnGenContains(t, out, "float")
}

// TestOvpnGenServerFullTunnelRole verifies the "server" role emits the
// redirect-gateway push (IPv4-only when no GatewayIPv6) and NAT up/down scripts.
func TestOvpnGenServerFullTunnelRole(t *testing.T) {
	d := baseServerData()
	d.InterfaceRole = "server"

	out, err := GenerateServerConfig(d)
	if err != nil {
		t.Fatalf("GenerateServerConfig returned error: %v", err)
	}

	// IPv4-only: redirect-gateway must NOT carry the ipv6 flag.
	assertOvpnGenContains(t, out, `push "redirect-gateway def1 bypass-dhcp"`)
	assertOvpnGenNotContains(t, out, "redirect-gateway ipv6")

	// NAT scripts reference the interface name.
	assertOvpnGenContains(t, out, "script-security 2")
	assertOvpnGenContains(t, out, "up /etc/openvpn/scripts/ovpn0-nat-up.sh")
	assertOvpnGenContains(t, out, "down /etc/openvpn/scripts/ovpn0-nat-down.sh")

	// server role is NOT routing -> no client-to-client.
	assertOvpnGenNotContains(t, out, "client-to-client")
}

// TestOvpnGenServerFullTunnelDualStack verifies that when GatewayIPv6 is set the
// "server" role's redirect-gateway push carries the ipv6 flag (dual-stack), and
// the ifconfig-ipv6 / pool pair is emitted.
func TestOvpnGenServerFullTunnelDualStack(t *testing.T) {
	d := baseServerData()
	d.InterfaceRole = "server"
	d.GatewayIPv6 = "fd47:42:42::1"
	d.GatewayIPv6Prefix = 64
	d.PeerIPv6 = "fd47:42:42::2"
	d.PoolStartIPv6 = "fd47:42:42::2"
	d.PoolPrefixIPv6 = 64

	out, err := GenerateServerConfig(d)
	if err != nil {
		t.Fatalf("GenerateServerConfig returned error: %v", err)
	}

	assertOvpnGenContains(t, out, `push "redirect-gateway ipv6 def1 bypass-dhcp"`)
	assertOvpnGenContains(t, out, "ifconfig-ipv6 fd47:42:42::1/64 fd47:42:42::2")
	assertOvpnGenContains(t, out, "ifconfig-ipv6-pool fd47:42:42::2/64")
}

// TestOvpnGenOverlayClientsMTU verifies the overlay_clients role emits the
// reduced-MTU directives required for OpenVPN-over-WireGuard double encapsulation:
// default tun-mtu 1320, the matching push, mtu-disc yes, and mssfix 1260 (+push).
// It also verifies the generic "Custom MTU" block is suppressed for this role so
// tun-mtu is not emitted twice with conflicting values.
func TestOvpnGenOverlayClientsMTU(t *testing.T) {
	d := baseServerData()
	d.InterfaceRole = "overlay_clients"
	// TunMTU left 0 -> default 1320 path.

	out, err := GenerateServerConfig(d)
	if err != nil {
		t.Fatalf("GenerateServerConfig returned error: %v", err)
	}

	assertOvpnGenContains(t, out, "tun-mtu 1320")
	assertOvpnGenContains(t, out, `push "tun-mtu 1320"`)
	assertOvpnGenContains(t, out, "mtu-disc yes")
	assertOvpnGenContains(t, out, "mssfix 1260")
	assertOvpnGenContains(t, out, `push "mssfix 1260"`)

	// The generic custom-MTU block (lines guarded by ne overlay_clients) must be
	// suppressed: tun-mtu should appear exactly twice (config line + push), never
	// more, so the double-encap MTU is not clobbered.
	if got := strings.Count(out, "tun-mtu 1320"); got != 2 {
		t.Errorf("expected exactly 2 occurrences of 'tun-mtu 1320' (config + push), got %d\n%s", got, out)
	}
}

// TestOvpnGenOverlayClientsCustomMTU verifies a non-zero TunMTU overrides the
// 1320 default in BOTH the config line and the push for the overlay_clients role.
func TestOvpnGenOverlayClientsCustomMTU(t *testing.T) {
	d := baseServerData()
	d.InterfaceRole = "overlay_clients"
	d.TunMTU = 1280

	out, err := GenerateServerConfig(d)
	if err != nil {
		t.Fatalf("GenerateServerConfig returned error: %v", err)
	}

	assertOvpnGenContains(t, out, "tun-mtu 1280")
	assertOvpnGenContains(t, out, `push "tun-mtu 1280"`)
	assertOvpnGenNotContains(t, out, "tun-mtu 1320")
}

// TestOvpnGenCustomMTUNonOverlayRole verifies the generic custom-MTU block fires
// for non-overlay roles when TunMTU > 0.
func TestOvpnGenCustomMTUNonOverlayRole(t *testing.T) {
	d := baseServerData()
	d.InterfaceRole = "routing"
	d.TunMTU = 1400

	out, err := GenerateServerConfig(d)
	if err != nil {
		t.Fatalf("GenerateServerConfig returned error: %v", err)
	}

	assertOvpnGenContains(t, out, "# Custom MTU configuration")
	assertOvpnGenContains(t, out, "tun-mtu 1400")
	assertOvpnGenContains(t, out, `push "tun-mtu 1400"`)
}

// TestOvpnGenPushRoutesAndDNS verifies that IPv4 and IPv6 push routes and DNS
// servers are emitted with the correct directive per address family, including
// the longest-prefix-match DNS tunnel pin.
func TestOvpnGenPushRoutesAndDNS(t *testing.T) {
	d := baseServerData()
	d.PushRoutes = []string{"192.168.1.0 255.255.255.0", "fd00:abcd::/48"}
	d.PushDNS = []string{"10.100.10.8", "fd00:abcd::53"}

	out, err := GenerateServerConfig(d)
	if err != nil {
		t.Fatalf("GenerateServerConfig returned error: %v", err)
	}

	// IPv4 route uses plain "route", IPv6 (contains colon) uses "route-ipv6".
	assertOvpnGenContains(t, out, `push "route 192.168.1.0 255.255.255.0"`)
	assertOvpnGenContains(t, out, `push "route-ipv6 fd00:abcd::/48"`)

	// IPv4 DNS: dhcp-option DNS + /32 tunnel pin.
	assertOvpnGenContains(t, out, `push "dhcp-option DNS 10.100.10.8"`)
	assertOvpnGenContains(t, out, `push "route 10.100.10.8 255.255.255.255 vpn_gateway"`)

	// IPv6 DNS: dhcp-option DNS6 + /128 tunnel pin.
	assertOvpnGenContains(t, out, `push "dhcp-option DNS6 fd00:abcd::53"`)
	assertOvpnGenContains(t, out, `push "route-ipv6 fd00:abcd::53/128 vpn_gateway"`)
}

// TestOvpnGenServerNetworkFallback verifies that when no GatewayIP is set but a
// ServerNetwork is present, the template falls back to the "server <net>" shortcut.
func TestOvpnGenServerNetworkFallback(t *testing.T) {
	d := baseServerData()
	d.GatewayIP = ""
	d.Netmask = ""
	d.PoolStart = ""
	d.PoolEnd = ""
	d.ServerNetwork = "10.8.0.0 255.255.255.0"

	out, err := GenerateServerConfig(d)
	if err != nil {
		t.Fatalf("GenerateServerConfig returned error: %v", err)
	}

	assertOvpnGenContains(t, out, "server 10.8.0.0 255.255.255.0")
	assertOvpnGenNotContains(t, out, "ifconfig-pool")
}

// TestOvpnGenClientModeSkeleton verifies that InterfaceMode "client" flips the
// server template into client mode: emits "client" and "remote-cert-tls server",
// and suppresses server-only directives (multihome / max-clients / float / CCD).
func TestOvpnGenClientModeSkeleton(t *testing.T) {
	d := baseServerData()
	d.InterfaceMode = "client"
	d.CCDDir = "/etc/openvpn/ccd"

	out, err := GenerateServerConfig(d)
	if err != nil {
		t.Fatalf("GenerateServerConfig returned error: %v", err)
	}

	assertOvpnGenContains(t, out, "remote-cert-tls server")
	assertOvpnGenNotContains(t, out, "mode server")
	assertOvpnGenNotContains(t, out, "multihome")
	assertOvpnGenNotContains(t, out, "max-clients")
	assertOvpnGenNotContains(t, out, "client-config-dir")
	// "float" is server-only.
	if strings.Contains(out, "\nfloat\n") {
		t.Errorf("client mode should not emit standalone 'float' directive\n%s", out)
	}
}

// TestOvpnGenPKIAndManagement verifies optional PKI paths and the management
// interface line render when populated.
func TestOvpnGenPKIAndManagement(t *testing.T) {
	d := baseServerData()
	d.CAPath = "/etc/openvpn/ca.crt"
	d.ServerCertPath = "/etc/openvpn/server.crt"
	d.ServerKeyPath = "/etc/openvpn/server.key"
	d.TLSCryptKeyPath = "/etc/openvpn/tc.key"
	d.CRLPath = "/etc/openvpn/crl.pem"
	d.ManagementPort = 7194
	d.StatusFile = "/var/log/ovpn0-status.log"
	d.StatusInterval = 5

	out, err := GenerateServerConfig(d)
	if err != nil {
		t.Fatalf("GenerateServerConfig returned error: %v", err)
	}

	assertOvpnGenContains(t, out, "ca /etc/openvpn/ca.crt")
	assertOvpnGenContains(t, out, "cert /etc/openvpn/server.crt")
	assertOvpnGenContains(t, out, "key /etc/openvpn/server.key")
	assertOvpnGenContains(t, out, "tls-crypt /etc/openvpn/tc.key")
	assertOvpnGenContains(t, out, "crl-verify /etc/openvpn/crl.pem")
	assertOvpnGenContains(t, out, "management 127.0.0.1 7194")
	assertOvpnGenContains(t, out, "status /var/log/ovpn0-status.log 5")
}

// TestOvpnGenClientConfig verifies the client .ovpn template: remote line,
// cipher/auth, and the embedded-certs vs file-reference branches.
func TestOvpnGenClientConfig(t *testing.T) {
	t.Run("embedded certs", func(t *testing.T) {
		d := ClientConfigData{
			ClientName:    "alice",
			Protocol:      "udp",
			ServerAddress: "vpn.example.com",
			ServerPort:    1194,
			Cipher:        "AES-256-GCM",
			AuthDigest:    "SHA256",
			TLSVersionMin: "1.2",
			EmbedCerts:    true,
			CACert:        "CA-PEM-DATA",
			ClientCert:    "CERT-PEM-DATA",
			ClientKey:     "KEY-PEM-DATA",
			TLSAuth:       "TA-KEY-DATA",
		}
		out, err := GenerateClientConfig(d)
		if err != nil {
			t.Fatalf("GenerateClientConfig error: %v", err)
		}
		assertOvpnGenContains(t, out, "remote vpn.example.com 1194")
		assertOvpnGenContains(t, out, "proto udp")
		assertOvpnGenContains(t, out, "cipher AES-256-GCM")
		assertOvpnGenContains(t, out, "auth SHA256")
		assertOvpnGenContains(t, out, "tls-version-min 1.2")
		assertOvpnGenContains(t, out, "remote-cert-tls server")
		// Embedded blocks present.
		assertOvpnGenContains(t, out, "<ca>")
		assertOvpnGenContains(t, out, "CA-PEM-DATA")
		assertOvpnGenContains(t, out, "<cert>")
		assertOvpnGenContains(t, out, "CERT-PEM-DATA")
		assertOvpnGenContains(t, out, "<key>")
		assertOvpnGenContains(t, out, "KEY-PEM-DATA")
		assertOvpnGenContains(t, out, "<tls-auth>")
		assertOvpnGenContains(t, out, "key-direction 1")
		// File-reference branch must NOT appear.
		assertOvpnGenNotContains(t, out, "ca ca.crt")
	})

	t.Run("file references", func(t *testing.T) {
		d := ClientConfigData{
			ClientName:    "bob",
			Protocol:      "tcp",
			ServerAddress: "10.0.0.1",
			ServerPort:    443,
			Cipher:        "AES-128-GCM",
			AuthDigest:    "SHA512",
			EmbedCerts:    false,
		}
		out, err := GenerateClientConfig(d)
		if err != nil {
			t.Fatalf("GenerateClientConfig error: %v", err)
		}
		assertOvpnGenContains(t, out, "remote 10.0.0.1 443")
		assertOvpnGenContains(t, out, "proto tcp")
		assertOvpnGenContains(t, out, "ca ca.crt")
		assertOvpnGenContains(t, out, "cert bob.crt")
		assertOvpnGenContains(t, out, "key bob.key")
		// No TLSAuth -> no key-direction / tls-auth line.
		assertOvpnGenNotContains(t, out, "key-direction 1")
		assertOvpnGenNotContains(t, out, "tls-auth ta.key 1")
		// EmbedCerts false -> no inline <ca> block.
		assertOvpnGenNotContains(t, out, "<ca>")
	})
}

// TestOvpnGenCCDConfig verifies the CCD generator: static IP push, route pushes,
// and iroutes, plus that empty entries are skipped.
func TestOvpnGenCCDConfig(t *testing.T) {
	out := GenerateCCDConfig(
		"10.100.150.50",
		[]string{"192.168.5.0 255.255.255.0", ""},
		[]string{"172.16.0.0 255.255.0.0", ""},
	)

	assertOvpnGenContains(t, out, "ifconfig-push 10.100.150.50 255.255.255.0")
	assertOvpnGenContains(t, out, `push "route 192.168.5.0 255.255.255.0"`)
	assertOvpnGenContains(t, out, "iroute 172.16.0.0 255.255.0.0")

	// Empty assignedIP -> no ifconfig-push line.
	empty := GenerateCCDConfig("", nil, nil)
	assertOvpnGenNotContains(t, empty, "ifconfig-push")
	if empty != "" {
		t.Errorf("expected empty CCD for all-empty input, got %q", empty)
	}
}

// TestOvpnGenCidrToNetmask verifies CIDR -> "ip netmask" conversion and the
// pass-through fallback for unparseable input.
func TestOvpnGenCidrToNetmask(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{in: "10.100.150.0/24", want: "10.100.150.0 255.255.255.0"},
		{in: "192.168.0.0/16", want: "192.168.0.0 255.255.0.0"},
		{in: "172.16.0.0/12", want: "172.16.0.0 255.240.0.0"},
		{in: "", want: ""},
		{in: "not-a-cidr", want: "not-a-cidr"},
		// ParseCIDR normalises host bits to the network address.
		{in: "10.1.2.3/24", want: "10.1.2.0 255.255.255.0"},
	}
	for _, tc := range cases {
		if got := cidrToNetmask(tc.in); got != tc.want {
			t.Errorf("cidrToNetmask(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestOvpnGenParseIPv6Network verifies the IPv6 ifconfig/pool derivation for the
// three documented input forms: pure network, gateway-IP form, and WG max-host form.
func TestOvpnGenParseIPv6Network(t *testing.T) {
	cases := []struct {
		name        string
		cidr        string
		wantGateway string
		wantPrefix  int
		wantPeer    string
		wantPool    string
		wantOK      bool
	}{
		{
			name:        "pure network synthesises ::1 gateway, ::2 pool",
			cidr:        "fd47:42:42::/64",
			wantGateway: "fd47:42:42::1",
			wantPrefix:  64,
			wantPeer:    "fd47:42:42::2",
			wantPool:    "fd47:42:42::2",
			wantOK:      true,
		},
		{
			name:        "explicit ::1 gateway keeps host bits, pool moves to ::2",
			cidr:        "fd47:42:42::1/64",
			wantGateway: "fd47:42:42::1",
			wantPrefix:  64,
			wantPeer:    "fd47:42:42::2",
			wantPool:    "fd47:42:42::2",
			wantOK:      true,
		},
		{
			name:        "WG max-host form preserved as gateway, pool at ::1",
			cidr:        "fd47:42:42::ffff:ffff:ffff:ffff/64",
			wantGateway: "fd47:42:42:0:ffff:ffff:ffff:ffff",
			wantPrefix:  64,
			wantPeer:    "fd47:42:42::1",
			wantPool:    "fd47:42:42::1",
			wantOK:      true,
		},
		{
			name:   "IPv4 input rejected",
			cidr:   "10.8.0.0/24",
			wantOK: false,
		},
		{
			name:   "garbage rejected",
			cidr:   "not-a-cidr",
			wantOK: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gw, prefix, peer, pool, ok := parseIPv6Network(tc.cidr)
			if ok != tc.wantOK {
				t.Fatalf("parseIPv6Network(%q) ok = %v, want %v", tc.cidr, ok, tc.wantOK)
			}
			if !tc.wantOK {
				return
			}
			if gw != tc.wantGateway {
				t.Errorf("gateway = %q, want %q", gw, tc.wantGateway)
			}
			if prefix != tc.wantPrefix {
				t.Errorf("prefix = %d, want %d", prefix, tc.wantPrefix)
			}
			if peer != tc.wantPeer {
				t.Errorf("peer = %q, want %q", peer, tc.wantPeer)
			}
			if pool != tc.wantPool {
				t.Errorf("pool = %q, want %q", pool, tc.wantPool)
			}
		})
	}
}
