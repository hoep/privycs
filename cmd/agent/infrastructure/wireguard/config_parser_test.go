package wireguard

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// canReadPrivileged reports whether privCommand("cat", ...) can read a file in
// this environment. When not root, it relies on passwordless sudo; if that is
// unavailable the parsing tests are skipped rather than failing.
func canReadPrivileged(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		return
	}
	if err := exec.Command("sudo", "-n", "true").Run(); err != nil {
		t.Skip("passwordless sudo unavailable; skipping privileged file-read test")
	}
}

const sampleServerConfig = `# WireGuard server config
[Interface]
PrivateKey = aPrivateKeyValue
ListenPort = 51820
Address = 10.0.0.1/24
Address = fd00::1/64
DNS = 10.0.0.1
PostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE
PostDown = iptables -t nat -D POSTROUTING -o eth0 -j MASQUERADE

[Peer]
PublicKey = peerOnePubKey
AllowedIPs = 10.0.0.2/32
AllowedIPs = fd00::2/128

[Peer]
PublicKey = peerTwoPubKey
AllowedIPs = 10.0.0.3/32
Endpoint = 1.2.3.4:51820
`

func TestParseWireGuardConfig(t *testing.T) {
	canReadPrivileged(t)

	dir := t.TempDir()
	path := filepath.Join(dir, "wg0.conf")
	if err := os.WriteFile(path, []byte(sampleServerConfig), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := ParseWireGuardConfig(path)
	if err != nil {
		t.Fatalf("ParseWireGuardConfig: %v", err)
	}

	if cfg.Interface.ListenPort != 51820 {
		t.Errorf("ListenPort = %d, want 51820", cfg.Interface.ListenPort)
	}
	if cfg.Interface.PrivateKey != "aPrivateKeyValue" {
		t.Errorf("PrivateKey = %q", cfg.Interface.PrivateKey)
	}
	if len(cfg.Interface.Address) != 2 {
		t.Errorf("Address count = %d, want 2", len(cfg.Interface.Address))
	}
	if len(cfg.Interface.DNS) != 1 {
		t.Errorf("DNS count = %d, want 1", len(cfg.Interface.DNS))
	}
	if len(cfg.Interface.PostUp) != 1 || len(cfg.Interface.PostDown) != 1 {
		t.Errorf("PostUp/PostDown counts = %d/%d, want 1/1", len(cfg.Interface.PostUp), len(cfg.Interface.PostDown))
	}
	if len(cfg.Peers) != 2 {
		t.Fatalf("Peers count = %d, want 2", len(cfg.Peers))
	}
	if cfg.Peers[0].PublicKey != "peerOnePubKey" {
		t.Errorf("Peer0 PublicKey = %q", cfg.Peers[0].PublicKey)
	}
	if len(cfg.Peers[0].AllowedIPs) != 2 {
		t.Errorf("Peer0 AllowedIPs count = %d, want 2", len(cfg.Peers[0].AllowedIPs))
	}
	if cfg.Peers[1].Endpoint != "1.2.3.4:51820" {
		t.Errorf("Peer1 Endpoint = %q", cfg.Peers[1].Endpoint)
	}
}

func TestParseWireGuardConfig_EmptyFile(t *testing.T) {
	canReadPrivileged(t)

	dir := t.TempDir()
	path := filepath.Join(dir, "empty.conf")
	if err := os.WriteFile(path, []byte(""), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := ParseWireGuardConfig(path)
	if err != nil {
		t.Fatalf("ParseWireGuardConfig: %v", err)
	}
	if cfg.Interface.ListenPort != 0 {
		t.Errorf("ListenPort = %d, want 0", cfg.Interface.ListenPort)
	}
	if len(cfg.Peers) != 0 {
		t.Errorf("Peers count = %d, want 0", len(cfg.Peers))
	}
}

func TestParseWireGuardConfig_MalformedLines(t *testing.T) {
	canReadPrivileged(t)

	// Lines without '=' and key=value pairs outside any section must be ignored
	// without error.
	content := `orphan line no equals
KeyOutsideSection = value
[Interface]
ListenPort = 99
NotAKnownKey = ignored
[Peer]
PublicKey = onlyPeer
`
	dir := t.TempDir()
	path := filepath.Join(dir, "malformed.conf")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := ParseWireGuardConfig(path)
	if err != nil {
		t.Fatalf("ParseWireGuardConfig: %v", err)
	}
	if cfg.Interface.ListenPort != 99 {
		t.Errorf("ListenPort = %d, want 99", cfg.Interface.ListenPort)
	}
	if len(cfg.Peers) != 1 || cfg.Peers[0].PublicKey != "onlyPeer" {
		t.Errorf("unexpected peers: %+v", cfg.Peers)
	}
}

func TestParseWireGuardConfig_ReadError(t *testing.T) {
	canReadPrivileged(t)

	_, err := ParseWireGuardConfig(filepath.Join(t.TempDir(), "does-not-exist.conf"))
	if err == nil {
		t.Fatal("expected error reading nonexistent file, got nil")
	}
}

func TestDetectRoleAndMode(t *testing.T) {
	canReadPrivileged(t)

	dir := t.TempDir()
	path := filepath.Join(dir, "wg0.conf")
	if err := os.WriteFile(path, []byte(sampleServerConfig), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	role, mode, err := DetectRoleAndMode(path)
	if err != nil {
		t.Fatalf("DetectRoleAndMode: %v", err)
	}
	// Config listens (port 51820) and has a peer endpoint -> hybrid mode.
	if mode != "hybrid" {
		t.Errorf("mode = %q, want hybrid", mode)
	}
	// Has IPv4 NAT (MASQUERADE) -> server role wins via the ipv4-nat branch.
	if role != "server" {
		t.Errorf("role = %q, want server", role)
	}
}

func TestDetectRoleAndMode_ReadError(t *testing.T) {
	canReadPrivileged(t)

	_, _, err := DetectRoleAndMode(filepath.Join(t.TempDir(), "missing.conf"))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestDetectNAT(t *testing.T) {
	tests := []struct {
		name        string
		postUpRules []string
		wantV4      bool
		wantV6      bool
		wantType    string
	}{
		{
			name:        "no rules",
			postUpRules: nil,
			wantV4:      false,
			wantV6:      false,
			wantType:    "none",
		},
		{
			name:        "unrelated rules",
			postUpRules: []string{"echo hello", "iptables -A FORWARD -i wg0 -j ACCEPT"},
			wantV4:      false,
			wantV6:      false,
			wantType:    "none",
		},
		{
			name:        "ipv4 masquerade",
			postUpRules: []string{"iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE"},
			wantV4:      true,
			wantV6:      false,
			wantType:    "ipv4",
		},
		{
			name:        "ipv4 snat",
			postUpRules: []string{"iptables -t nat -A POSTROUTING -o eth0 -j SNAT --to 1.2.3.4"},
			wantV4:      true,
			wantV6:      false,
			wantType:    "ipv4",
		},
		{
			name:        "ipv6 masquerade",
			postUpRules: []string{"ip6tables -t nat -A POSTROUTING -o eth0 -j MASQUERADE"},
			wantV4:      false,
			wantV6:      true,
			wantType:    "ipv6",
		},
		{
			name: "both v4 and v6",
			postUpRules: []string{
				"iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE",
				"ip6tables -t nat -A POSTROUTING -o eth0 -j MASQUERADE",
			},
			wantV4:   true,
			wantV6:   true,
			wantType: "both",
		},
		{
			name:        "nat table without masquerade or snat is not NAT",
			postUpRules: []string{"iptables -t nat -A PREROUTING -j DNAT --to 10.0.0.1"},
			wantV4:      false,
			wantV6:      false,
			wantType:    "none",
		},
		{
			name:        "masquerade without nat table is not detected",
			postUpRules: []string{"iptables -A POSTROUTING -j MASQUERADE"},
			wantV4:      false,
			wantV6:      false,
			wantType:    "none",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetectNAT(tt.postUpRules)
			if got.HasIPv4NAT != tt.wantV4 {
				t.Errorf("HasIPv4NAT = %v, want %v", got.HasIPv4NAT, tt.wantV4)
			}
			if got.HasIPv6NAT != tt.wantV6 {
				t.Errorf("HasIPv6NAT = %v, want %v", got.HasIPv6NAT, tt.wantV6)
			}
			if got.NATType != tt.wantType {
				t.Errorf("NATType = %q, want %q", got.NATType, tt.wantType)
			}
		})
	}
}

func TestDetectMode(t *testing.T) {
	tests := []struct {
		name     string
		config   *WireGuardConfig
		wantMode string
	}{
		{
			name: "listen port only is server",
			config: &WireGuardConfig{
				Interface: InterfaceSection{ListenPort: 51820},
				Peers:     []PeerSection{{PublicKey: "k", AllowedIPs: []string{"10.0.0.2/32"}}},
			},
			wantMode: "server",
		},
		{
			name: "endpoint only is client",
			config: &WireGuardConfig{
				Interface: InterfaceSection{ListenPort: 0},
				Peers:     []PeerSection{{PublicKey: "k", Endpoint: "1.2.3.4:51820"}},
			},
			wantMode: "client",
		},
		{
			name: "listen port and endpoint is hybrid",
			config: &WireGuardConfig{
				Interface: InterfaceSection{ListenPort: 51820},
				Peers:     []PeerSection{{PublicKey: "k", Endpoint: "1.2.3.4:51820"}},
			},
			wantMode: "hybrid",
		},
		{
			name: "no port and no endpoints falls back to server",
			config: &WireGuardConfig{
				Interface: InterfaceSection{ListenPort: 0},
				Peers:     []PeerSection{{PublicKey: "k", AllowedIPs: []string{"10.0.0.2/32"}}},
			},
			wantMode: "server",
		},
		{
			name: "no peers no port is server",
			config: &WireGuardConfig{
				Interface: InterfaceSection{ListenPort: 0},
				Peers:     nil,
			},
			wantMode: "server",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectMode(tt.config); got != tt.wantMode {
				t.Errorf("DetectMode() = %q, want %q", got, tt.wantMode)
			}
		})
	}
}

func TestDetectRole(t *testing.T) {
	natV4 := NATDetection{HasIPv4NAT: true, NATType: "ipv4"}
	natV6 := NATDetection{HasIPv6NAT: true, NATType: "ipv6"}
	natNone := NATDetection{NATType: "none"}

	tests := []struct {
		name     string
		config   *WireGuardConfig
		nat      NATDetection
		wantRole string
	}{
		{
			name: "nat with single hosts no endpoints is server",
			config: &WireGuardConfig{
				Peers: []PeerSection{
					{PublicKey: "a", AllowedIPs: []string{"10.0.0.2/32"}},
					{PublicKey: "b", AllowedIPs: []string{"10.0.0.3/32"}},
				},
			},
			nat:      natV4,
			wantRole: "server",
		},
		{
			name: "no nat networks with endpoints is routing",
			config: &WireGuardConfig{
				Peers: []PeerSection{
					{PublicKey: "a", AllowedIPs: []string{"192.168.1.0/24"}, Endpoint: "1.2.3.4:51820"},
				},
			},
			nat:      natNone,
			wantRole: "routing",
		},
		{
			name: "ipv4 nat with networks is server",
			config: &WireGuardConfig{
				Peers: []PeerSection{
					{PublicKey: "a", AllowedIPs: []string{"192.168.1.0/24"}},
				},
			},
			nat:      natV4,
			wantRole: "server",
		},
		{
			name: "ipv6-only nat with networks is routing",
			config: &WireGuardConfig{
				Peers: []PeerSection{
					{PublicKey: "a", AllowedIPs: []string{"fd00::/64"}},
				},
			},
			nat:      natV6,
			wantRole: "routing",
		},
		{
			name: "endpoints no nat single host is overlay",
			config: &WireGuardConfig{
				Peers: []PeerSection{
					{PublicKey: "a", AllowedIPs: []string{"10.0.0.2/32"}, Endpoint: "1.2.3.4:51820"},
				},
			},
			nat:      natNone,
			wantRole: "overlay",
		},
		{
			name: "nat only no peers fallback server",
			config: &WireGuardConfig{
				Peers: nil,
			},
			nat:      natV4,
			wantRole: "server",
		},
		{
			name: "no nat no peers fallback routing",
			config: &WireGuardConfig{
				Peers: nil,
			},
			nat:      natNone,
			wantRole: "routing",
		},
		{
			name: "ipv128 single host counts as single",
			config: &WireGuardConfig{
				Peers: []PeerSection{
					{PublicKey: "a", AllowedIPs: []string{"fd00::2/128"}},
				},
			},
			nat:      natV4,
			wantRole: "server",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectRole(tt.config, tt.nat); got != tt.wantRole {
				t.Errorf("DetectRole() = %q, want %q", got, tt.wantRole)
			}
		})
	}
}
