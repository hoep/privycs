package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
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

// The service status must reach the gateway even when NO config file changed.
//
// checkAndSync used to trigger on mtime alone. But liveness changes without the
// config being touched -- a crash, a reboot with autostart never enabled, an
// operator stopping the unit. The agent therefore reported nothing and the gateway
// kept serving a stale "active" forever: ovnShield2/3/US displayed as running while
// no OpenVPN process existed on any of the three hosts.
//
// What was seen counts as reported only once the report is on its way: a change
// during a lost connection used to be remembered and never sent.
func TestOpenVPNConfigMonitorReportsEveryStatusFlip(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ovnShield9.conf"), []byte("port 1194\nproto udp\ndev tun\n"), 0o600); err != nil {
		t.Fatalf("write conf: %v", err)
	}

	serviceState := "active"
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) >= 1 && args[0] == "is-active" {
			return exec.Command("printf", "%s", serviceState)
		}
		return exec.Command("true")
	}

	agent := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "site-a"}, prioritySendCh: make(chan []byte, 1)}
	m := NewOpenVPNConfigMonitor(agent)
	m.configDir = dir
	check := func(step, want string) {
		t.Helper()
		err := m.checkAndSync()
		got := ""
		select {
		case raw := <-agent.prioritySendCh:
			var msg struct {
				Data struct {
					Interfaces []struct {
						Status string `json:"status"`
					} `json:"interfaces"`
				} `json:"data"`
			}
			if jsonErr := json.Unmarshal(raw, &msg); jsonErr != nil || len(msg.Data.Interfaces) != 1 {
				t.Fatalf("%s: unexpected report %s (%v)", step, raw, jsonErr)
			}
			got = msg.Data.Interfaces[0].Status
		default:
		}
		if err != nil || got != want {
			t.Fatalf("%s: reported %q (err %v), want %q", step, got, err, want)
		}
	}

	check("not logged in", "")
	agent.conn, agent.authenticated = &websocket.Conn{}, true
	check("after the login", "active")
	check("nothing changed", "")
	serviceState = "inactive"
	check("the service died, its config is untouched", "inactive")
	check("still down", "")

	agent.authenticated = false
	serviceState = "active"
	check("back up while the connection is lost", "")
	agent.conn, agent.authenticated = &websocket.Conn{}, true
	check("after the reconnect", "active")

	// The queue is full: not sent, so the next check reports it.
	serviceState = "inactive"
	agent.prioritySendCh <- []byte("x")
	if err := m.checkAndSync(); err == nil {
		t.Fatal("a report that could not be queued must be an error")
	}
	<-agent.prioritySendCh
	check("after the queue is free again", "inactive")

	// Reports queued on the old connection may be lost with it.
	agent.conn = &websocket.Conn{}
	check("new connection, nothing changed", "inactive")
}
