package main

import (
	"reflect"
	"strings"
	"testing"
)

// ============================================================================
// OpenVPN config monitor — pure parse tests
// ============================================================================
//
// These tests exercise the PURE config-parsing logic of OpenVPNConfigMonitor:
//   - parseConfigLine: maps a single OpenVPN directive line onto the struct
//
// The line-loop wrappers parseConfigFromString / parseConfigFromReader are
// intentionally NOT exercised here because they perform file IO (os.Stat /
// os.Open) and produce no additional pure logic beyond looping parseConfigLine.
// The genuinely IO/exec-bound methods are skipped (see summary): Start, Stop,
// monitorLoop, checkAndSync, listConfigFiles, syncConfigurations,
// parseConfigFile, parseConfigFileWithSudo, getServiceStatus,
// sendConfigSyncToGateway, UpdateInterval (channel/goroutine plumbing).

// newParsedConfig builds a fresh OpenVPNInterfaceConfig exactly the way the
// production wrappers (parseConfigFromString) seed it — with the same defaults
// — then feeds each line through parseConfigLine. This mirrors real behaviour
// without touching the filesystem.
func newParsedConfig(name, raw string) *OpenVPNInterfaceConfig {
	m := &OpenVPNConfigMonitor{}
	iface := &OpenVPNInterfaceConfig{
		Name:       name,
		Protocol:   "udp", // production default
		Device:     "tun", // production default
		DNSServers: []string{},
		Routes:     []string{},
	}
	for _, line := range strings.Split(raw, "\n") {
		m.parseConfigLine(iface, line)
	}
	return iface
}

// TestParseConfigLine_FullServer verifies a representative, complete OpenVPN
// server config parses into the expected structured fields, including the
// quirk that `management` reads the PORT from the 3rd field (parts[2]) and
// `keepalive` is stored as "interval timeout".
func TestParseConfigLine_FullServer(t *testing.T) {
	raw := `# Sample OpenVPN server config
; another comment style

port 1194
proto tcp
dev tun0
server 10.8.0.0 255.255.255.0
management 127.0.0.1 7505
max-clients 100
cipher AES-256-GCM
auth SHA512
tls-crypt /etc/openvpn/ta.key
comp-lzo
persist-key
persist-tun
keepalive 10 120
push "dhcp-option DNS 10.8.0.1"
push "dhcp-option DNS 1.1.1.1"
push "route 192.168.10.0 255.255.255.0"
client-to-client
duplicate-cn`

	got := newParsedConfig("server", raw)

	want := &OpenVPNInterfaceConfig{
		Name:           "server",
		Protocol:       "tcp",
		Device:         "tun",
		DeviceName:     "tun0",
		Port:           1194,
		ServerNetwork:  "10.8.0.0",
		ServerNetmask:  "255.255.255.0",
		ManagementPort: 7505,
		MaxClients:     100,
		Cipher:         "AES-256-GCM",
		Auth:           "SHA512",
		TLSAuth:        true,
		CompLZO:        true,
		PersistKey:     true,
		PersistTun:     true,
		Keepalive:      "10 120",
		DNSServers:     []string{"10.8.0.1", "1.1.1.1"},
		Routes:         []string{"192.168.10.0 255.255.255.0"},
		ClientToClient: true,
		DuplicateCN:    true,
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("parsed config mismatch:\n got: %+v\nwant: %+v", got, want)
	}
}

// TestParseConfigLine_Defaults verifies that an empty / comment-only config
// keeps the seeded defaults (udp/tun) and empty (non-nil) slices.
func TestParseConfigLine_Defaults(t *testing.T) {
	raw := `# only comments here
;and here

   `
	got := newParsedConfig("empty", raw)

	if got.Protocol != "udp" {
		t.Errorf("Protocol = %q, want default udp", got.Protocol)
	}
	if got.Device != "tun" {
		t.Errorf("Device = %q, want default tun", got.Device)
	}
	if got.Port != 0 {
		t.Errorf("Port = %d, want 0", got.Port)
	}
	if got.DNSServers == nil || len(got.DNSServers) != 0 {
		t.Errorf("DNSServers = %#v, want empty non-nil slice", got.DNSServers)
	}
	if got.Routes == nil || len(got.Routes) != 0 {
		t.Errorf("Routes = %#v, want empty non-nil slice", got.Routes)
	}
}

// TestParseConfigLine_TapDevice verifies tap devices are classified correctly.
func TestParseConfigLine_TapDevice(t *testing.T) {
	got := newParsedConfig("tapsrv", "dev tap5")
	if got.Device != "tap" {
		t.Errorf("Device = %q, want tap", got.Device)
	}
	if got.DeviceName != "tap5" {
		t.Errorf("DeviceName = %q, want tap5", got.DeviceName)
	}
}

// TestParseConfigLine_UnknownDevIgnored verifies a non tun/tap dev value is
// ignored (neither Device nor DeviceName is overwritten from the default).
func TestParseConfigLine_UnknownDevIgnored(t *testing.T) {
	got := newParsedConfig("x", "dev null")
	if got.Device != "tun" {
		t.Errorf("Device = %q, want default tun (unknown dev ignored)", got.Device)
	}
	if got.DeviceName != "" {
		t.Errorf("DeviceName = %q, want empty (unknown dev ignored)", got.DeviceName)
	}
}

// TestParseConfigLine_TLSAuthDirective verifies the legacy tls-auth directive
// also sets the TLSAuth flag (aliased with tls-crypt).
func TestParseConfigLine_TLSAuthDirective(t *testing.T) {
	got := newParsedConfig("x", "tls-auth /etc/openvpn/ta.key 0")
	if !got.TLSAuth {
		t.Errorf("TLSAuth = false, want true for tls-auth directive")
	}
}

// TestParseConfigLine_MalformedAndTruncated verifies robustness:
//   - directives missing their argument are ignored (no panic, no garbage)
//   - non-numeric numeric fields are ignored
//   - `server` with only one arg leaves network/netmask empty
//   - `keepalive` with only one arg leaves Keepalive empty
//   - case-insensitive directive matching (PROTO upper-case)
func TestParseConfigLine_MalformedAndTruncated(t *testing.T) {
	raw := `port
proto
PROTO TCP
max-clients abc
management 127.0.0.1
server 10.9.0.0
keepalive 10`

	got := newParsedConfig("x", raw)

	if got.Port != 0 {
		t.Errorf("Port = %d, want 0 (bare 'port' ignored)", got.Port)
	}
	// "PROTO TCP" must match case-insensitively and lower-case the value.
	if got.Protocol != "tcp" {
		t.Errorf("Protocol = %q, want tcp (case-insensitive directive + value)", got.Protocol)
	}
	if got.MaxClients != 0 {
		t.Errorf("MaxClients = %d, want 0 (non-numeric ignored)", got.MaxClients)
	}
	if got.ManagementPort != 0 {
		t.Errorf("ManagementPort = %d, want 0 (truncated management ignored)", got.ManagementPort)
	}
	if got.ServerNetwork != "" || got.ServerNetmask != "" {
		t.Errorf("Server net/mask = %q/%q, want empty (truncated server ignored)", got.ServerNetwork, got.ServerNetmask)
	}
	if got.Keepalive != "" {
		t.Errorf("Keepalive = %q, want empty (truncated keepalive ignored)", got.Keepalive)
	}
}

// TestParseConfigLine_PushNonDNSNonRoute verifies push directives that are
// neither DNS nor route options are simply ignored (not collected anywhere).
func TestParseConfigLine_PushNonDNSNonRoute(t *testing.T) {
	raw := `push "redirect-gateway def1 bypass-dhcp"
push "dhcp-option DOMAIN example.local"`
	got := newParsedConfig("x", raw)
	if len(got.DNSServers) != 0 {
		t.Errorf("DNSServers = %#v, want empty (non-DNS push ignored)", got.DNSServers)
	}
	if len(got.Routes) != 0 {
		t.Errorf("Routes = %#v, want empty (non-route push ignored)", got.Routes)
	}
}

// TestParseConfigLine_IndentedDirective verifies leading whitespace on a line
// is trimmed before the directive is matched.
func TestParseConfigLine_IndentedDirective(t *testing.T) {
	got := newParsedConfig("x", "    port 443")
	if got.Port != 443 {
		t.Errorf("Port = %d, want 443 (indented directive must parse)", got.Port)
	}
}
