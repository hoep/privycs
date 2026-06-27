package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Tests for pure IP/CIDR extraction, config-path validation, and config-file
// reader helpers in cmd/agent. All functions under test are pure or operate
// only on caller-provided os.File / os.ReadFile handles (no sudo / exec /
// network). Method receivers are tested only on code paths that never touch
// receiver fields or shell out.

func TestExtractClientIPFromNetwork_WS5(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"ipv4 with cidr", "10.8.0.2/24", "10.8.0.2"},
		{"ipv4 no cidr", "192.168.1.5", "192.168.1.5"},
		{"ipv6 with cidr", "fd43:43:45::6/128", "fd43:43:45::6"},
		{"ipv6 no cidr", "fd43:43:45::6", "fd43:43:45::6"},
		{"cidr only slash", "10.0.0.0/8", "10.0.0.0"},
		{"garbage", "not-an-ip", ""},
		{"garbage with slash", "hello/world", ""},
		{"trailing slash empty host", "/24", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractClientIPFromNetwork(tc.in); got != tc.want {
				t.Errorf("extractClientIPFromNetwork(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestExtractIPFromVeth_WS5(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"ipv4 with cidr", "10.200.1.2/30", "10.200.1.2"},
		{"ipv4 no cidr", "10.200.1.2", "10.200.1.2"},
		{"veth name", "v1-123", ""},
		{"ipv6 not 3 dots", "fd43:43:45::6/128", ""},
		{"three dots host only", "1.2.3.4", "1.2.3.4"},
		{"two dots", "1.2.3", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractIPFromVeth(tc.in); got != tc.want {
				t.Errorf("extractIPFromVeth(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestExtractClientIP_WS5(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"single ipv4 cidr", "10.100.113.4/32", "10.100.113.4"},
		{"ipv4 no cidr", "10.100.113.4", "10.100.113.4"},
		{"v4 then v6", "10.100.113.4/32,fd43:43:45::4/128", "10.100.113.4"},
		{"v6 then v4", "fd43:43:45::4/128, 10.100.113.4/32", "10.100.113.4"},
		{"only ipv6", "fd43:43:45::4/128", ""},
		{"whitespace padded", "  10.0.0.9/32  ", "10.0.0.9"},
		{"garbage", "abc,def", ""},
		{"too few octets", "1.2.3/24", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractClientIP(tc.in); got != tc.want {
				t.Errorf("extractClientIP(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestExtractClientIPv6_WS5(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"v4 then v6", "10.100.113.4/32,fd43:43:45::4/128", "fd43:43:45::4"},
		{"only ipv4", "10.100.113.4/32", ""},
		{"ipv6 no cidr", "fd43:43:45::4", "fd43:43:45::4"},
		{"link local skipped, then global", "fe80::1/64,fd43:43:45::4/128", "fd43:43:45::4"},
		{"link local upper case skipped", "FE80::1/64", ""},
		{"only link local", "fe80::1/64", ""},
		{"v6 with spaces", " fd00::5/64 ", "fd00::5"},
		{"v4 mapped not returned", "::ffff:1.2.3.4/128", ""},
		{"garbage colon", "not:an:ip", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractClientIPv6(tc.in); got != tc.want {
				t.Errorf("extractClientIPv6(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestIsAllowedRestorePath_WS5(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"/etc/wireguard/wg0.conf", true},
		{"/etc/swanctl/conf.d/x.conf", true},
		{"/etc/openvpn/server.conf", true},
		{"/etc/iptables/rules.v4", true},
		{"/etc/sysctl.d/99-privycs.conf", true},
		{"/etc/coredns/Corefile", true},
		{"/etc/dnsmasq.d/00-base.conf", true},
		{"/var/lib/privycs/state.json", true},
		{"/etc/passwd", false},
		{"/root/.ssh/authorized_keys", false},
		{"/var/lib/other/x", false},
		{"", false},
		{"etc/wireguard/wg0.conf", false}, // relative, no leading slash
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			if got := isAllowedRestorePath(tc.path); got != tc.want {
				t.Errorf("isAllowedRestorePath(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

func TestExtractEndpointFromConfig_WS5(t *testing.T) {
	dir := t.TempDir()

	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return p
	}

	t.Run("endpoint with port", func(t *testing.T) {
		p := write("a.conf", "[Peer]\nEndpoint = 203.0.113.5:51820\nAllowedIPs = 0.0.0.0/0\n")
		if got := extractEndpointFromConfig(p); got != "203.0.113.5" {
			t.Errorf("got %q, want %q", got, "203.0.113.5")
		}
	})

	t.Run("endpoint without port", func(t *testing.T) {
		p := write("b.conf", "Endpoint = vpn.example.com\n")
		if got := extractEndpointFromConfig(p); got != "vpn.example.com" {
			t.Errorf("got %q, want %q", got, "vpn.example.com")
		}
	})

	t.Run("hostname with port", func(t *testing.T) {
		p := write("c.conf", "Endpoint=vpn.example.com:4500\n")
		if got := extractEndpointFromConfig(p); got != "vpn.example.com" {
			t.Errorf("got %q, want %q", got, "vpn.example.com")
		}
	})

	t.Run("no endpoint line", func(t *testing.T) {
		p := write("d.conf", "[Interface]\nPrivateKey = abc\n")
		if got := extractEndpointFromConfig(p); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if got := extractEndpointFromConfig(filepath.Join(dir, "nope.conf")); got != "" {
			t.Errorf("got %q, want empty for missing file", got)
		}
	})
}

func TestParseConfigFromReader_WS5(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "tun5.conf")
	content := "# comment\n; semicolon comment\n" +
		"proto tcp\n" +
		"dev tap\n" +
		"port 1194\n" +
		"server 10.8.0.0 255.255.255.0\n" +
		"\n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer f.Close()

	m := &OpenVPNConfigMonitor{}
	iface, err := m.parseConfigFromReader(p, f)
	if err != nil {
		t.Fatalf("parseConfigFromReader err: %v", err)
	}
	if iface == nil {
		t.Fatal("nil iface")
	}
	if iface.Name != "tun5" {
		t.Errorf("Name = %q, want tun5", iface.Name)
	}
	if iface.ConfigFilePath != p {
		t.Errorf("ConfigFilePath = %q, want %q", iface.ConfigFilePath, p)
	}
	if iface.Protocol != "tcp" {
		t.Errorf("Protocol = %q, want tcp", iface.Protocol)
	}
	if iface.Device != "tap" {
		t.Errorf("Device = %q, want tap", iface.Device)
	}
	if iface.Port != 1194 {
		t.Errorf("Port = %d, want 1194", iface.Port)
	}
}

func TestResolveClientIPv6_PureBranches_WS5(t *testing.T) {
	w := &WebSocketAgent{}

	// Non-openvpn protocol returns "" before any file/exec access.
	if got := w.resolveClientIPv6("wireguard", 7, "10.0.0.5"); got != "" {
		t.Errorf("non-openvpn protocol: got %q, want empty", got)
	}

	// Empty clientIPv4 returns "" before any file/exec access.
	if got := w.resolveClientIPv6("openvpn", 7, ""); got != "" {
		t.Errorf("empty clientIPv4: got %q, want empty", got)
	}
}
