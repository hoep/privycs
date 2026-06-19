package main

import "testing"

// saveOvpnOverlayConfig snapshots the global overlay config so tests that mutate
// it can restore the original values, keeping the shared global state clean for
// other tests in the package.
func saveOvpnOverlayConfig(t *testing.T) {
	t.Helper()
	base, prefix, dir := GetOvpnOverlayNetworkConfig()
	t.Cleanup(func() {
		ovpnOverlayNetConfig.mutex.Lock()
		ovpnOverlayNetConfig.VethBaseSubnet = base
		ovpnOverlayNetConfig.VethPrefixLength = prefix
		ovpnOverlayNetConfig.ConfigDir = dir
		ovpnOverlayNetConfig.mutex.Unlock()
	})
}

// resetOvpnOverlayConfigToDefaults forces the global config back to the documented
// defaults so individual cases are deterministic regardless of prior mutations.
func resetOvpnOverlayConfigToDefaults() {
	ovpnOverlayNetConfig.mutex.Lock()
	ovpnOverlayNetConfig.VethBaseSubnet = "10.201.0.0/16"
	ovpnOverlayNetConfig.VethPrefixLength = 30
	ovpnOverlayNetConfig.ConfigDir = "/etc/openvpn/overlays"
	ovpnOverlayNetConfig.mutex.Unlock()
}

func TestOvpnOverlayDefaults(t *testing.T) {
	saveOvpnOverlayConfig(t)
	resetOvpnOverlayConfigToDefaults()

	base, prefix, dir := GetOvpnOverlayNetworkConfig()
	if base != "10.201.0.0/16" {
		t.Errorf("default base subnet = %q, want 10.201.0.0/16", base)
	}
	if prefix != 30 {
		t.Errorf("default prefix length = %d, want 30", prefix)
	}
	if dir != "/etc/openvpn/overlays" {
		t.Errorf("default config dir = %q, want /etc/openvpn/overlays", dir)
	}
	// The overlay base MUST differ from WireGuard's 10.200.x.x range to avoid
	// veth-subnet collisions when both overlay types run on the same host.
	if base == "10.200.0.0/16" {
		t.Errorf("OpenVPN overlay base collides with WireGuard range: %q", base)
	}
}

func TestSetOvpnOverlayNetworkConfig(t *testing.T) {
	saveOvpnOverlayConfig(t)

	cases := []struct {
		name       string
		base       string
		prefix     int
		dir        string
		wantBase   string
		wantPrefix int
		wantDir    string
	}{
		{
			name:       "all fields set",
			base:       "10.150.0.0/16",
			prefix:     29,
			dir:        "/tmp/ovpn",
			wantBase:   "10.150.0.0/16",
			wantPrefix: 29,
			wantDir:    "/tmp/ovpn",
		},
		{
			name:       "empty base keeps default",
			base:       "",
			prefix:     28,
			dir:        "/var/ovpn",
			wantBase:   "10.201.0.0/16",
			wantPrefix: 28,
			wantDir:    "/var/ovpn",
		},
		{
			name:       "zero prefix keeps default",
			base:       "10.99.0.0/16",
			prefix:     0,
			dir:        "/opt/ovpn",
			wantBase:   "10.99.0.0/16",
			wantPrefix: 30,
			wantDir:    "/opt/ovpn",
		},
		{
			name:       "empty dir keeps default",
			base:       "10.88.0.0/16",
			prefix:     27,
			dir:        "",
			wantBase:   "10.88.0.0/16",
			wantPrefix: 27,
			wantDir:    "/etc/openvpn/overlays",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetOvpnOverlayConfigToDefaults()
			SetOvpnOverlayNetworkConfig(tc.base, tc.prefix, tc.dir)
			base, prefix, dir := GetOvpnOverlayNetworkConfig()
			if base != tc.wantBase {
				t.Errorf("base = %q, want %q", base, tc.wantBase)
			}
			if prefix != tc.wantPrefix {
				t.Errorf("prefix = %d, want %d", prefix, tc.wantPrefix)
			}
			if dir != tc.wantDir {
				t.Errorf("dir = %q, want %q", dir, tc.wantDir)
			}
		})
	}
}

func TestCalculateOvpnVethSubnet(t *testing.T) {
	saveOvpnOverlayConfig(t)

	cases := []struct {
		name             string
		base             string
		prefix           int
		exitID           int
		wantHostIP       string
		wantNsIP         string
		wantHostIPNoMask string
		wantSubnetCIDR   string
	}{
		{
			name:             "exit 0 default base -> index 1",
			base:             "10.201.0.0/16",
			prefix:           30,
			exitID:           0,
			wantHostIP:       "10.201.1.1/30",
			wantNsIP:         "10.201.1.2/30",
			wantHostIPNoMask: "10.201.1.1",
			wantSubnetCIDR:   "10.201.1.0/30",
		},
		{
			name:             "exit 5 default base -> index 6",
			base:             "10.201.0.0/16",
			prefix:           30,
			exitID:           5,
			wantHostIP:       "10.201.6.1/30",
			wantNsIP:         "10.201.6.2/30",
			wantHostIPNoMask: "10.201.6.1",
			wantSubnetCIDR:   "10.201.6.0/30",
		},
		{
			name:             "exit 249 -> index 250 (top of range)",
			base:             "10.201.0.0/16",
			prefix:           30,
			exitID:           249,
			wantHostIP:       "10.201.250.1/30",
			wantNsIP:         "10.201.250.2/30",
			wantHostIPNoMask: "10.201.250.1",
			wantSubnetCIDR:   "10.201.250.0/30",
		},
		{
			name:             "exit 250 wraps to index 1 (modulo 250)",
			base:             "10.201.0.0/16",
			prefix:           30,
			exitID:           250,
			wantHostIP:       "10.201.1.1/30",
			wantNsIP:         "10.201.1.2/30",
			wantHostIPNoMask: "10.201.1.1",
			wantSubnetCIDR:   "10.201.1.0/30",
		},
		{
			name:             "custom base octets and prefix honored",
			base:             "172.16.0.0/16",
			prefix:           29,
			exitID:           9,
			wantHostIP:       "172.16.10.1/29",
			wantNsIP:         "172.16.10.2/29",
			wantHostIPNoMask: "172.16.10.1",
			wantSubnetCIDR:   "172.16.10.0/29",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetOvpnOverlayConfigToDefaults()
			SetOvpnOverlayNetworkConfig(tc.base, tc.prefix, "")
			hostIP, nsIP, hostIPNoMask, subnetCIDR := CalculateOvpnVethSubnet(tc.exitID)
			if hostIP != tc.wantHostIP {
				t.Errorf("hostIP = %q, want %q", hostIP, tc.wantHostIP)
			}
			if nsIP != tc.wantNsIP {
				t.Errorf("nsIP = %q, want %q", nsIP, tc.wantNsIP)
			}
			if hostIPNoMask != tc.wantHostIPNoMask {
				t.Errorf("hostIPNoMask = %q, want %q", hostIPNoMask, tc.wantHostIPNoMask)
			}
			if subnetCIDR != tc.wantSubnetCIDR {
				t.Errorf("subnetCIDR = %q, want %q", subnetCIDR, tc.wantSubnetCIDR)
			}
		})
	}
}

func TestGetOvpnVethBasePrefix(t *testing.T) {
	saveOvpnOverlayConfig(t)

	cases := []struct {
		name string
		base string
		want string
	}{
		{name: "default base", base: "10.201.0.0/16", want: "10.201."},
		{name: "custom base", base: "172.16.0.0/16", want: "172.16."},
		{name: "another base", base: "10.50.0.0/16", want: "10.50."},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetOvpnOverlayConfigToDefaults()
			SetOvpnOverlayNetworkConfig(tc.base, 0, "")
			if got := GetOvpnVethBasePrefix(); got != tc.want {
				t.Errorf("GetOvpnVethBasePrefix() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestGetOvpnVethBasePrefix_InvalidFallsBackToDefault(t *testing.T) {
	saveOvpnOverlayConfig(t)
	resetOvpnOverlayConfigToDefaults()

	// Inject an unparseable base subnet directly (Set* validates non-empty only,
	// not CIDR validity). The getter must fall back to the documented "10.201.".
	ovpnOverlayNetConfig.mutex.Lock()
	ovpnOverlayNetConfig.VethBaseSubnet = "not-a-cidr"
	ovpnOverlayNetConfig.mutex.Unlock()

	if got := GetOvpnVethBasePrefix(); got != "10.201." {
		t.Errorf("GetOvpnVethBasePrefix() with invalid base = %q, want fallback 10.201.", got)
	}
}

func TestIsOvpnOverlayVethSubnet(t *testing.T) {
	saveOvpnOverlayConfig(t)
	resetOvpnOverlayConfigToDefaults()

	cases := []struct {
		name string
		cidr string
		want bool
	}{
		{name: "veth host IP matches", cidr: "10.201.5.1/30", want: true},
		{name: "veth subnet matches", cidr: "10.201.0.0/16", want: true},
		{name: "wireguard overlay does not match", cidr: "10.200.5.0/30", want: false},
		{name: "vpn pool does not match", cidr: "10.100.10.0/24", want: false},
		{name: "empty string does not match", cidr: "", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsOvpnOverlayVethSubnet(tc.cidr); got != tc.want {
				t.Errorf("IsOvpnOverlayVethSubnet(%q) = %v, want %v", tc.cidr, got, tc.want)
			}
		})
	}
}

func TestGetOvpnNamespaceName(t *testing.T) {
	cases := map[string]string{
		"exit1":      "ns-exit1",
		"my-overlay": "ns-my-overlay",
		"":           "ns-",
	}
	for in, want := range cases {
		if got := GetOvpnNamespaceName(in); got != want {
			t.Errorf("GetOvpnNamespaceName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGetOvpnVethNames(t *testing.T) {
	cases := []struct {
		exitID   int
		wantHost string
		wantNs   string
	}{
		{exitID: 0, wantHost: "v0-ovpn-0", wantNs: "v1-ovpn-0"},
		{exitID: 7, wantHost: "v0-ovpn-7", wantNs: "v1-ovpn-7"},
		{exitID: 123, wantHost: "v0-ovpn-123", wantNs: "v1-ovpn-123"},
	}
	for _, tc := range cases {
		host, ns := GetOvpnVethNames(tc.exitID)
		if host != tc.wantHost {
			t.Errorf("GetOvpnVethNames(%d) host = %q, want %q", tc.exitID, host, tc.wantHost)
		}
		if ns != tc.wantNs {
			t.Errorf("GetOvpnVethNames(%d) ns = %q, want %q", tc.exitID, ns, tc.wantNs)
		}
	}
}

func TestOvpnPathBuilders(t *testing.T) {
	saveOvpnOverlayConfig(t)
	resetOvpnOverlayConfigToDefaults()

	const exit = "exit1"

	if got := GetOvpnConfigPath(exit); got != "/etc/openvpn/overlays/exit1.conf" {
		t.Errorf("GetOvpnConfigPath = %q", got)
	}
	if got := GetOvpnAuthPath(exit); got != "/etc/openvpn/overlays/exit1-auth.txt" {
		t.Errorf("GetOvpnAuthPath = %q", got)
	}
	// PID and log paths are fixed under /var/run and /var/log respectively and
	// are NOT influenced by the configurable ConfigDir.
	if got := GetOvpnPidPath(exit); got != "/var/run/openvpn-ovpn-exit1.pid" {
		t.Errorf("GetOvpnPidPath = %q", got)
	}
	if got := GetOvpnLogPath(exit); got != "/var/log/openvpn-ovpn-exit1.log" {
		t.Errorf("GetOvpnLogPath = %q", got)
	}

	// Config/auth paths track the configurable ConfigDir.
	SetOvpnOverlayNetworkConfig("", 0, "/tmp/custom-ovpn")
	if got := GetOvpnConfigPath(exit); got != "/tmp/custom-ovpn/exit1.conf" {
		t.Errorf("GetOvpnConfigPath custom dir = %q", got)
	}
	if got := GetOvpnAuthPath(exit); got != "/tmp/custom-ovpn/exit1-auth.txt" {
		t.Errorf("GetOvpnAuthPath custom dir = %q", got)
	}
}
