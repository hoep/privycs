package openvpn

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestManager returns a manager suitable for exercising the pure helper
// methods. No directories or sockets are touched by the helpers under test.
func newTestManager() *OpenVPNManager {
	return NewOpenVPNManager("agent-test", "/etc/openvpn", "/etc/openvpn/pki")
}

func TestNewOpenVPNManager(t *testing.T) {
	tests := []struct {
		name              string
		agentID           string
		configDir         string
		pkiDir            string
		expectedConfigDir string
		expectedPKIDir    string
	}{
		{
			name:              "explicit directories are kept",
			agentID:           "agent-1",
			configDir:         "/custom/openvpn",
			pkiDir:            "/custom/pki",
			expectedConfigDir: "/custom/openvpn",
			expectedPKIDir:    "/custom/pki",
		},
		{
			name:              "empty directories fall back to defaults",
			agentID:           "agent-2",
			configDir:         "",
			pkiDir:            "",
			expectedConfigDir: "/etc/openvpn",
			expectedPKIDir:    "/etc/openvpn/pki",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewOpenVPNManager(tt.agentID, tt.configDir, tt.pkiDir)
			require.NotNil(t, m)
			assert.Equal(t, tt.agentID, m.agentID)
			assert.Equal(t, tt.expectedConfigDir, m.configDir)
			assert.Equal(t, tt.expectedPKIDir, m.pkiDir)
			assert.NotNil(t, m.instances)
			assert.NotNil(t, m.instanceStatuses)
			assert.NotNil(t, m.lastSeenClients)
			assert.NotNil(t, m.stopChan)
			assert.Equal(t, 10*1000*1000*1000, int(m.checkInterval))
		})
	}
}

func TestSetWebSocketAgent(t *testing.T) {
	m := newTestManager()
	assert.Nil(t, m.wsAgent)
	m.SetWebSocketAgent(nil)
	assert.Nil(t, m.wsAgent)
}

func TestJoinLines(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		expected string
	}{
		{name: "empty slice", lines: nil, expected: ""},
		{name: "single line", lines: []string{"a"}, expected: "a\n"},
		{name: "multiple lines", lines: []string{"a", "b", "c"}, expected: "a\nb\nc\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, joinLines(tt.lines))
		})
	}
}

func TestGenerateConfigContent_ServerBasics(t *testing.T) {
	m := newTestManager()
	cfg := &Instance{
		Name:          "server0",
		Type:          "server",
		Protocol:      "udp",
		DeviceType:    "tun",
		ListenAddress: "192.0.2.10",
		ListenPort:    1194,
		ServerNetwork: "10.8.0.0",
		ServerNetmask: "255.255.255.0",
		Topology:      "subnet",
		LogVerbosity:  3,
	}

	out := m.generateConfigContent(cfg)

	assert.Contains(t, out, "# OpenVPN Configuration for server0")
	assert.Contains(t, out, "dev tun")
	assert.Contains(t, out, "proto udp")
	assert.Contains(t, out, "port 1194")
	assert.Contains(t, out, "local 192.0.2.10")
	assert.Contains(t, out, "topology subnet")
	assert.Contains(t, out, "server 10.8.0.0 255.255.255.0")
	assert.Contains(t, out, "verb 3")
	// Standard trailer directives are always present.
	assert.Contains(t, out, "persist-key")
	assert.Contains(t, out, "persist-tun")
	assert.Contains(t, out, "user nobody")
	assert.Contains(t, out, "group nogroup")
}

func TestGenerateConfigContent_ClientOmitsServerDirectives(t *testing.T) {
	m := newTestManager()
	cfg := &Instance{
		Name:          "client0",
		Type:          "client",
		Protocol:      "tcp",
		DeviceType:    "tap",
		ListenAddress: "203.0.113.5",
		ListenPort:    1195,
		LogVerbosity:  1,
	}

	out := m.generateConfigContent(cfg)

	assert.Contains(t, out, "dev tap")
	assert.Contains(t, out, "proto tcp")
	// Client type must not emit server-only listen directives.
	assert.NotContains(t, out, "port 1195")
	assert.NotContains(t, out, "local 203.0.113.5")
}

func TestGenerateConfigContent_ListenAddressDefaultsOmitted(t *testing.T) {
	m := newTestManager()

	// Empty listen address: no "local" directive.
	emptyAddr := m.generateConfigContent(&Instance{
		Name: "s", Type: "server", Protocol: "udp", DeviceType: "tun", ListenPort: 1194,
	})
	assert.NotContains(t, emptyAddr, "\nlocal ")

	// Wildcard 0.0.0.0: no "local" directive.
	wildcard := m.generateConfigContent(&Instance{
		Name: "s", Type: "server", Protocol: "udp", DeviceType: "tun",
		ListenAddress: "0.0.0.0", ListenPort: 1194,
	})
	assert.NotContains(t, wildcard, "local 0.0.0.0")
}

func TestGenerateConfigContent_PKIPaths(t *testing.T) {
	m := newTestManager()
	cfg := &Instance{
		Name:            "pki",
		Type:            "server",
		Protocol:        "udp",
		DeviceType:      "tun",
		CACertPath:      "/pki/ca.crt",
		ServerCertPath:  "/pki/server.crt",
		ServerKeyPath:   "/pki/server.key",
		DHParamsPath:    "/pki/dh.pem",
		TLSAuthKeyPath:  "/pki/ta.key",
		TLSCryptKeyPath: "/pki/tc.key",
		CRLPath:         "/pki/crl.pem",
	}

	out := m.generateConfigContent(cfg)

	assert.Contains(t, out, "ca /pki/ca.crt")
	assert.Contains(t, out, "cert /pki/server.crt")
	assert.Contains(t, out, "key /pki/server.key")
	assert.Contains(t, out, "dh /pki/dh.pem")
	assert.Contains(t, out, "tls-auth /pki/ta.key 0")
	assert.Contains(t, out, "tls-crypt /pki/tc.key")
	assert.Contains(t, out, "crl-verify /pki/crl.pem")
}

func TestGenerateConfigContent_SecurityAndConnection(t *testing.T) {
	m := newTestManager()
	cfg := &Instance{
		Name:              "sec",
		Type:              "server",
		Protocol:          "udp",
		DeviceType:        "tun",
		Cipher:            "AES-256-GCM",
		AuthDigest:        "SHA256",
		TLSVersionMin:     "1.2",
		TLSCipher:         "TLS-ECDHE-RSA-WITH-AES-256-GCM-SHA384",
		KeepaliveInterval: 10,
		KeepaliveTimeout:  120,
		MaxClients:        50,
		DuplicateCN:       true,
		ClientToClient:    true,
	}

	out := m.generateConfigContent(cfg)

	assert.Contains(t, out, "cipher AES-256-GCM")
	assert.Contains(t, out, "auth SHA256")
	assert.Contains(t, out, "tls-version-min 1.2")
	assert.Contains(t, out, "tls-cipher TLS-ECDHE-RSA-WITH-AES-256-GCM-SHA384")
	assert.Contains(t, out, "keepalive 10 120")
	assert.Contains(t, out, "max-clients 50")
	assert.Contains(t, out, "duplicate-cn")
	assert.Contains(t, out, "client-to-client")
}

func TestGenerateConfigContent_KeepaliveRequiresBothValues(t *testing.T) {
	m := newTestManager()
	// Only interval set -> no keepalive directive.
	out := m.generateConfigContent(&Instance{
		Name: "k", Type: "server", Protocol: "udp", DeviceType: "tun",
		KeepaliveInterval: 10,
	})
	assert.NotContains(t, out, "keepalive ")
}

func TestGenerateConfigContent_PushAndCompression(t *testing.T) {
	m := newTestManager()
	cfg := &Instance{
		Name:        "push",
		Type:        "server",
		Protocol:    "udp",
		DeviceType:  "tun",
		PushRoutes:  []string{"10.0.0.0 255.0.0.0", "172.16.0.0 255.240.0.0"},
		PushDNS:     []string{"1.1.1.1", "8.8.8.8"},
		PushOptions: []string{"redirect-gateway def1"},
		Compress:    "lz4-v2",
	}

	out := m.generateConfigContent(cfg)

	assert.Contains(t, out, `push "route 10.0.0.0 255.0.0.0"`)
	assert.Contains(t, out, `push "route 172.16.0.0 255.240.0.0"`)
	assert.Contains(t, out, `push "dhcp-option DNS 1.1.1.1"`)
	assert.Contains(t, out, `push "dhcp-option DNS 8.8.8.8"`)
	assert.Contains(t, out, `push "redirect-gateway def1"`)
	assert.Contains(t, out, "compress lz4-v2")
}

func TestGenerateConfigContent_LoggingManagementCCDScripts(t *testing.T) {
	m := newTestManager()
	cfg := &Instance{
		Name:                   "full",
		Type:                   "server",
		Protocol:               "udp",
		DeviceType:             "tun",
		LogFile:                "/var/log/openvpn.log",
		LogVerbosity:           4,
		StatusFile:             "/var/run/status.log",
		StatusInterval:         5,
		ManagementPort:         7505,
		CCDDir:                 "/etc/openvpn/ccd",
		ClientConnectScript:    "/scripts/connect.sh",
		ClientDisconnectScript: "/scripts/disconnect.sh",
		UpScript:               "/scripts/up.sh",
		DownScript:             "/scripts/down.sh",
	}

	out := m.generateConfigContent(cfg)

	assert.Contains(t, out, "log /var/log/openvpn.log")
	assert.Contains(t, out, "verb 4")
	assert.Contains(t, out, "status /var/run/status.log 5")
	// Management address defaults to 127.0.0.1 when unset.
	assert.Contains(t, out, "management 127.0.0.1 7505")
	assert.Contains(t, out, "client-config-dir /etc/openvpn/ccd")
	assert.Contains(t, out, "client-connect /scripts/connect.sh")
	assert.Contains(t, out, "client-disconnect /scripts/disconnect.sh")
	assert.Contains(t, out, "up /scripts/up.sh")
	assert.Contains(t, out, "down /scripts/down.sh")
}

func TestGenerateConfigContent_ManagementAddressExplicit(t *testing.T) {
	m := newTestManager()
	out := m.generateConfigContent(&Instance{
		Name: "mgmt", Type: "server", Protocol: "udp", DeviceType: "tun",
		ManagementAddress: "10.0.0.1", ManagementPort: 7505,
	})
	assert.Contains(t, out, "management 10.0.0.1 7505")
}

func TestGenerateCCDContent_Disable(t *testing.T) {
	m := newTestManager()
	out := m.generateCCDContent(&ClientConfig{
		CommonName: "blocked",
		Disable:    true,
		// IfconfigPush is present but must be ignored when disabled.
		IfconfigPush: "10.8.0.5 255.255.255.0",
	})

	assert.Equal(t, "disable\n", out)
	assert.NotContains(t, out, "ifconfig-push")
}

func TestGenerateCCDContent_IfconfigAndRoutes(t *testing.T) {
	m := newTestManager()
	out := m.generateCCDContent(&ClientConfig{
		CommonName:     "client-a",
		IfconfigPush:   "10.8.0.5 255.255.255.0",
		IfconfigPushV6: "fd00::5/64",
		PushRoutes:     []string{"192.168.10.0 255.255.255.0"},
		IRoutes:        []string{"192.168.50.0 255.255.255.0"},
		PushOptions:    []string{"comp-lzo no"},
	})

	assert.Contains(t, out, "ifconfig-push 10.8.0.5 255.255.255.0")
	assert.Contains(t, out, "ifconfig-ipv6-push fd00::5/64")
	assert.Contains(t, out, `push "route 192.168.10.0 255.255.255.0"`)
	assert.Contains(t, out, "iroute 192.168.50.0 255.255.255.0")
	assert.Contains(t, out, `push "comp-lzo no"`)
	assert.NotContains(t, out, "disable")
}

func TestGenerateCCDContent_PushResetComputesGateway(t *testing.T) {
	m := newTestManager()
	out := m.generateCCDContent(&ClientConfig{
		CommonName:   "client-b",
		IfconfigPush: "10.100.121.3 255.255.255.0",
		PushReset:    true,
	})

	assert.Contains(t, out, "push-reset")
	assert.Contains(t, out, `push "topology subnet"`)
	// Gateway is derived as the .254 host of the client's /24.
	assert.Contains(t, out, `push "route-gateway 10.100.121.254"`)
}

func TestGenerateCCDContent_PushResetWithoutIfconfigOmitsGateway(t *testing.T) {
	m := newTestManager()
	out := m.generateCCDContent(&ClientConfig{
		CommonName: "client-c",
		PushReset:  true,
	})

	assert.Contains(t, out, "push-reset")
	assert.Contains(t, out, `push "topology subnet"`)
	assert.NotContains(t, out, "route-gateway")
}

func TestGenerateCCDContent_Empty(t *testing.T) {
	m := newTestManager()
	out := m.generateCCDContent(&ClientConfig{CommonName: "bare"})
	assert.Equal(t, "", out)
}

func TestGetSystemdUnit(t *testing.T) {
	m := newTestManager()
	tests := []struct {
		name     string
		instance *Instance
		expected string
	}{
		{
			name:     "server type",
			instance: &Instance{Name: "vpn0", Type: "server"},
			expected: "openvpn-server@vpn0",
		},
		{
			name:     "client type",
			instance: &Instance{Name: "vpn1", Type: "client"},
			expected: "openvpn-client@vpn1",
		},
		{
			name:     "unknown type defaults to server",
			instance: &Instance{Name: "vpn2", Type: "p2p"},
			expected: "openvpn-server@vpn2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, m.getSystemdUnit(tt.instance))
		})
	}
}

func TestReadPIDFile(t *testing.T) {
	m := newTestManager()
	dir := t.TempDir()

	tests := []struct {
		name     string
		content  string
		write    bool
		expected int
	}{
		{name: "valid pid", content: "12345", write: true, expected: 12345},
		{name: "pid with surrounding whitespace", content: "  6789\n", write: true, expected: 6789},
		{name: "non-numeric content", content: "not-a-pid", write: true, expected: 0},
		{name: "empty file", content: "", write: true, expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(dir, strings.ReplaceAll(tt.name, " ", "_")+".pid")
			require.NoError(t, os.WriteFile(path, []byte(tt.content), 0600))
			assert.Equal(t, tt.expected, m.readPIDFile(path))
		})
	}

	t.Run("missing file returns zero", func(t *testing.T) {
		assert.Equal(t, 0, m.readPIDFile(filepath.Join(dir, "does-not-exist.pid")))
	})
}

func TestParseStatusFile_MissingFileIsNoop(t *testing.T) {
	m := newTestManager()
	status := &InstanceStatus{Name: "s0"}

	// Non-existent path: parser returns early, status untouched, no panic.
	m.parseStatusFile(filepath.Join(t.TempDir(), "absent.status"), status)
	assert.Equal(t, "s0", status.Name)
	assert.Equal(t, 0, status.ConnectedClients)
	assert.Equal(t, int64(0), status.TotalBytesIn)
	assert.Equal(t, int64(0), status.TotalBytesOut)
}

func TestParseStatusFile_ExistingFilesDoNotPanic(t *testing.T) {
	m := newTestManager()
	dir := t.TempDir()

	// OpenVPN status-version 2 sample.
	v2 := strings.Join([]string{
		"TITLE,OpenVPN 2.5.1",
		"TIME,2026-06-25 10:00:00,1750838400",
		"HEADER,CLIENT_LIST,Common Name,Real Address,Virtual Address,Virtual IPv6 Address,Bytes Received,Bytes Sent,Connected Since,Connected Since (time_t),Username,Client ID,Peer ID,Data Channel Cipher",
		"CLIENT_LIST,client-a,198.51.100.7:51820,10.8.0.5,,102400,204800,2026-06-25 09:00:00,1750834800,client-a,1,0,AES-256-GCM",
		"GLOBAL_STATS,Max bcast/mcast queue length,0",
		"END",
	}, "\n")

	// OpenVPN status-version 3 sample (tab-delimited).
	v3 := strings.Join([]string{
		"TITLE\tOpenVPN 2.5.1",
		"TIME\t2026-06-25 10:00:00\t1750838400",
		"HEADER\tCLIENT_LIST\tCommon Name\tReal Address\tVirtual Address\tVirtual IPv6 Address\tBytes Received\tBytes Sent\tConnected Since\tConnected Since (time_t)\tUsername\tClient ID\tPeer ID\tData Channel Cipher",
		"CLIENT_LIST\tclient-b\t203.0.113.9:1194\t10.8.0.6\t\t512\t1024\t2026-06-25 09:30:00\t1750836600\tclient-b\t2\t1\tAES-256-GCM",
		"END",
	}, "\n")

	for name, content := range map[string]string{"v2.status": v2, "v3.status": v3, "empty.status": ""} {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(content), 0600))
		status := &InstanceStatus{Name: "s"}
		// The current parser is a stub that reads and discards; assert it
		// completes without panicking on each well-formed input.
		assert.NotPanics(t, func() { m.parseStatusFile(path, status) })
	}
}
