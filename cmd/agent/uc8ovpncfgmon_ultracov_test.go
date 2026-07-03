package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// ============================================================================
// Coverage for cmd/agent/openvpn_config_monitor.go
// All identifiers prefixed Uc8OvpnCfgMon to avoid collisions with other
// *_ultracov_test.go files in package main. No t.Parallel() because we swap
// process-global vars (execCommand); always restored via t.Cleanup.
// ============================================================================

func Uc8OvpnCfgMonNewMonitor() *OpenVPNConfigMonitor {
	return NewOpenVPNConfigMonitor(nil)
}

func TestUc8OvpnCfgMonNewMonitor(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor()
	if m == nil {
		t.Fatal("NewOpenVPNConfigMonitor returned nil")
	}
	if m.configDir != "/etc/openvpn/server" {
		t.Errorf("unexpected configDir: %q", m.configDir)
	}
	if m.checkInterval != 2*time.Second {
		t.Errorf("unexpected default interval: %v", m.checkInterval)
	}
	if m.configTimestamps == nil {
		t.Error("configTimestamps map not initialized")
	}
	if m.stopCh == nil || m.restartCh == nil {
		t.Error("channels not initialized")
	}
}

func TestUc8OvpnCfgMonUpdateIntervalAndGet(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor()

	if got := m.getInterval(); got != 2*time.Second {
		t.Errorf("initial getInterval = %v", got)
	}

	// Change interval -> should push to restartCh (buffered cap 1).
	m.UpdateInterval(5 * time.Second)
	if got := m.getInterval(); got != 5*time.Second {
		t.Errorf("after update getInterval = %v", got)
	}
	select {
	case <-m.restartCh:
		// good, signal was queued
	default:
		t.Error("expected restart signal after interval change")
	}

	// Same interval -> no change, no signal (also exercises no-op branch).
	m.UpdateInterval(5 * time.Second)
	select {
	case <-m.restartCh:
		t.Error("did not expect restart signal when interval unchanged")
	default:
	}

	// Multiple rapid changes must not block on the full buffered channel.
	m.UpdateInterval(7 * time.Second)
	m.UpdateInterval(9 * time.Second)
	if got := m.getInterval(); got != 9*time.Second {
		t.Errorf("final getInterval = %v", got)
	}
}

func TestUc8OvpnCfgMonParseConfigLine(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor()
	iface := &OpenVPNInterfaceConfig{
		Protocol:   "udp",
		Device:     "tun",
		DNSServers: []string{},
		Routes:     []string{},
	}

	lines := []string{
		"# a comment",
		"; another comment",
		"",
		"   ",
		"port 1194",
		"proto TCP",
		"dev tun0",
		"server 10.8.0.0 255.255.255.0",
		"management 127.0.0.1 7505",
		"max-clients 100",
		"cipher AES-256-GCM",
		"auth SHA512",
		"tls-crypt ta.key",
		"comp-lzo",
		"persist-key",
		"persist-tun",
		"keepalive 10 120",
		`push "dhcp-option DNS 1.1.1.1"`,
		`push "route 192.168.1.0 255.255.255.0"`,
		"client-to-client",
		"duplicate-cn",
	}
	for _, l := range lines {
		m.parseConfigLine(iface, l)
	}

	if iface.Port != 1194 {
		t.Errorf("Port = %d", iface.Port)
	}
	if iface.Protocol != "tcp" {
		t.Errorf("Protocol = %q", iface.Protocol)
	}
	if iface.Device != "tun" || iface.DeviceName != "tun0" {
		t.Errorf("Device=%q DeviceName=%q", iface.Device, iface.DeviceName)
	}
	if iface.ServerNetwork != "10.8.0.0" || iface.ServerNetmask != "255.255.255.0" {
		t.Errorf("server net=%q mask=%q", iface.ServerNetwork, iface.ServerNetmask)
	}
	if iface.ManagementPort != 7505 {
		t.Errorf("ManagementPort = %d", iface.ManagementPort)
	}
	if iface.MaxClients != 100 {
		t.Errorf("MaxClients = %d", iface.MaxClients)
	}
	if iface.Cipher != "AES-256-GCM" {
		t.Errorf("Cipher = %q", iface.Cipher)
	}
	if iface.Auth != "SHA512" {
		t.Errorf("Auth = %q", iface.Auth)
	}
	if !iface.TLSAuth || !iface.CompLZO || !iface.PersistKey || !iface.PersistTun {
		t.Errorf("bool flags: TLSAuth=%v CompLZO=%v PersistKey=%v PersistTun=%v",
			iface.TLSAuth, iface.CompLZO, iface.PersistKey, iface.PersistTun)
	}
	if iface.Keepalive != "10 120" {
		t.Errorf("Keepalive = %q", iface.Keepalive)
	}
	if len(iface.DNSServers) != 1 || iface.DNSServers[0] != "1.1.1.1" {
		t.Errorf("DNSServers = %v", iface.DNSServers)
	}
	if len(iface.Routes) != 1 || iface.Routes[0] != "192.168.1.0 255.255.255.0" {
		t.Errorf("Routes = %v", iface.Routes)
	}
	if !iface.ClientToClient || !iface.DuplicateCN {
		t.Errorf("ClientToClient=%v DuplicateCN=%v", iface.ClientToClient, iface.DuplicateCN)
	}
}

func TestUc8OvpnCfgMonParseConfigLineEdgeCases(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor()
	iface := &OpenVPNInterfaceConfig{Protocol: "udp", Device: "tun"}

	// Directives with missing / malformed args must not panic and leave defaults.
	m.parseConfigLine(iface, "port notanumber")
	m.parseConfigLine(iface, "port")
	m.parseConfigLine(iface, "max-clients xyz")
	m.parseConfigLine(iface, "management 127.0.0.1 notaport")
	m.parseConfigLine(iface, "server 10.9.0.0") // too few fields, ignored
	m.parseConfigLine(iface, "dev tap5")        // tap device branch
	m.parseConfigLine(iface, "dev unknown9")    // neither tun nor tap
	m.parseConfigLine(iface, "unknown-directive value")
	m.parseConfigLine(iface, `push "unrelated-option foo"`)

	if iface.Port != 0 {
		t.Errorf("Port should remain 0, got %d", iface.Port)
	}
	if iface.MaxClients != 0 {
		t.Errorf("MaxClients should remain 0, got %d", iface.MaxClients)
	}
	if iface.ManagementPort != 0 {
		t.Errorf("ManagementPort should remain 0, got %d", iface.ManagementPort)
	}
	if iface.Device != "tap" || iface.DeviceName != "tap5" {
		t.Errorf("tap branch: Device=%q DeviceName=%q", iface.Device, iface.DeviceName)
	}
	if len(iface.DNSServers) != 0 || len(iface.Routes) != 0 {
		t.Errorf("push unrelated should add nothing: DNS=%v Routes=%v", iface.DNSServers, iface.Routes)
	}
}

const uc8OvpnCfgMonSample = `# sample openvpn server config
port 443
proto udp
dev tun1
server 10.20.0.0 255.255.0.0
max-clients 250
cipher AES-128-GCM
auth SHA256
tls-auth ta.key 0
push "dhcp-option DNS 9.9.9.9"
push "route 10.0.0.0 255.0.0.0"
client-to-client
`

func TestUc8OvpnCfgMonParseConfigFromString(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor()
	iface, err := m.parseConfigFromString("/etc/openvpn/server/vpn0.conf", uc8OvpnCfgMonSample)
	if err != nil {
		t.Fatalf("parseConfigFromString error: %v", err)
	}
	if iface.Name != "vpn0" {
		t.Errorf("Name = %q, want vpn0", iface.Name)
	}
	if iface.ConfigFilePath != "/etc/openvpn/server/vpn0.conf" {
		t.Errorf("ConfigFilePath = %q", iface.ConfigFilePath)
	}
	if iface.Port != 443 || iface.Protocol != "udp" || iface.DeviceName != "tun1" {
		t.Errorf("Port=%d Protocol=%q DeviceName=%q", iface.Port, iface.Protocol, iface.DeviceName)
	}
	if iface.MaxClients != 250 || iface.Cipher != "AES-128-GCM" || iface.Auth != "SHA256" {
		t.Errorf("MaxClients=%d Cipher=%q Auth=%q", iface.MaxClients, iface.Cipher, iface.Auth)
	}
	if !iface.TLSAuth || !iface.ClientToClient {
		t.Errorf("TLSAuth=%v ClientToClient=%v", iface.TLSAuth, iface.ClientToClient)
	}
	if len(iface.DNSServers) != 1 || iface.DNSServers[0] != "9.9.9.9" {
		t.Errorf("DNSServers = %v", iface.DNSServers)
	}
	if len(iface.Routes) != 1 {
		t.Errorf("Routes = %v", iface.Routes)
	}
}

func TestUc8OvpnCfgMonParseConfigFileDirect(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor()
	dir := t.TempDir()
	path := filepath.Join(dir, "srv7.conf")
	if err := os.WriteFile(path, []byte(uc8OvpnCfgMonSample), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	iface, err := m.parseConfigFile(path)
	if err != nil {
		t.Fatalf("parseConfigFile error: %v", err)
	}
	if iface.Name != "srv7" {
		t.Errorf("Name = %q, want srv7", iface.Name)
	}
	if iface.Port != 443 {
		t.Errorf("Port = %d", iface.Port)
	}
	if iface.ConfigFileMTime == 0 {
		t.Error("ConfigFileMTime should be set from stat")
	}
}

func TestUc8OvpnCfgMonParseConfigFileSudoFallback(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor()

	// Non-existent path forces os.Open failure -> parseConfigFileWithSudo,
	// which calls execCommand("cat", path). Swap it to emit sample content.
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", uc8OvpnCfgMonSample)
	}

	iface, err := m.parseConfigFile("/etc/openvpn/server/does-not-exist-uc8.conf")
	if err != nil {
		t.Fatalf("parseConfigFile (sudo fallback) error: %v", err)
	}
	if iface.Name != "does-not-exist-uc8" {
		t.Errorf("Name = %q", iface.Name)
	}
	if iface.Port != 443 || iface.Cipher != "AES-128-GCM" {
		t.Errorf("parsed via sudo fallback: Port=%d Cipher=%q", iface.Port, iface.Cipher)
	}
}

func TestUc8OvpnCfgMonParseConfigFileWithSudoError(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor()

	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false") // exits non-zero -> Output() error
	}

	_, err := m.parseConfigFileWithSudo("/etc/openvpn/server/whatever.conf")
	if err == nil {
		t.Error("expected error when sudo cat fails")
	}
}

func TestUc8OvpnCfgMonListConfigFiles(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor()
	dir := t.TempDir()
	m.configDir = dir

	// Empty directory -> no matches.
	files, err := m.listConfigFiles()
	if err != nil {
		t.Fatalf("listConfigFiles error: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("expected 0 files, got %d", len(files))
	}

	// Create two .conf files and one non-conf file.
	for _, n := range []string{"a.conf", "b.conf"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("port 1"), 0o600); err != nil {
			t.Fatalf("write %s: %v", n, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "ignore.txt"), []byte("x"), 0o600); err != nil {
		t.Fatalf("write ignore.txt: %v", err)
	}

	files, err = m.listConfigFiles()
	if err != nil {
		t.Fatalf("listConfigFiles error: %v", err)
	}
	if len(files) != 2 {
		t.Errorf("expected 2 .conf files, got %d: %v", len(files), files)
	}
}

func TestUc8OvpnCfgMonGetServiceStatus(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor()

	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	// Active branch.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "active\n")
	}
	if got := m.getServiceStatus("vpn0"); got != "active" {
		t.Errorf("getServiceStatus active branch = %q", got)
	}

	// Inactive / anything else branch.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "failed\n")
	}
	if got := m.getServiceStatus("vpn0"); got != "inactive" {
		t.Errorf("getServiceStatus inactive branch = %q", got)
	}
}

func TestUc8OvpnCfgMonSendConfigSyncNilAgent(t *testing.T) {
	m := Uc8OvpnCfgMonNewMonitor() // agent is nil
	err := m.sendConfigSyncToGateway([]*OpenVPNInterfaceConfig{{Name: "x"}})
	if err == nil {
		t.Error("expected error when agent is nil")
	}
}

func TestUc8OvpnCfgMonSendConfigSyncUnauthenticated(t *testing.T) {
	// Non-nil but unauthenticated agent: builds the message map and returns
	// the "not authenticated" error from SendMessage (no real socket used).
	agent := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "agent-uc8"}}
	m := NewOpenVPNConfigMonitor(agent)

	ifaces := []*OpenVPNInterfaceConfig{
		{
			Name:           "vpn0",
			ConfigFilePath: "/etc/openvpn/server/vpn0.conf",
			Port:           1194,
			Protocol:       "udp",
			Device:         "tun",
			DeviceName:     "tun0",
			DNSServers:     []string{"1.1.1.1"},
			Routes:         []string{"10.0.0.0 255.0.0.0"},
			TLSAuth:        true,
		},
	}
	err := m.sendConfigSyncToGateway(ifaces)
	if err == nil {
		t.Error("expected 'not authenticated' error from unauthenticated agent")
	}
}
