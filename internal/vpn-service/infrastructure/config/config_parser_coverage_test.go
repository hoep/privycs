package config

import (
	"context"
	"net"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// validPubKey is a 44-char base64 placeholder accepted by ConfigValidator
// (Base64 of a 32-byte key). It is not a real WireGuard key; the parser and
// validator only check length/presence, never cryptographic validity.
const validPubKey = "QUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUE="

// ---------------------------------------------------------------------------
// ParseWireGuardConfig
// ---------------------------------------------------------------------------

func TestParseWireGuardConfig(t *testing.T) {
	p := NewDefaultConfigParser()

	t.Run("full interface and two peers", func(t *testing.T) {
		content := `# leading comment
[Interface]
PrivateKey = abc123
Address = 10.0.0.1/24
Address = fd00::1/64
ListenPort = 51820
DNS = 1.1.1.1
DNS = 8.8.8.8
MTU = 1420
Table = off
PreUp = echo preup
PostUp = echo postup
PreDown = echo predown
PostDown = echo postdown

[Peer]
PublicKey = peerkey1
PresharedKey = psk1
AllowedIPs = 10.0.0.2/32
AllowedIPs = 10.0.0.3/32
Endpoint = 1.2.3.4:51820
PersistentKeepalive = 25

[Peer]
PublicKey = peerkey2
AllowedIPs = 10.0.0.4/32
`
		cfg, err := p.ParseWireGuardConfig(content)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		iface := cfg.Interface
		if iface.PrivateKey != "abc123" {
			t.Errorf("PrivateKey = %q, want abc123", iface.PrivateKey)
		}
		if len(iface.Address) != 2 || iface.Address[0] != "10.0.0.1/24" || iface.Address[1] != "fd00::1/64" {
			t.Errorf("Address = %v, want [10.0.0.1/24 fd00::1/64]", iface.Address)
		}
		if iface.ListenPort != "51820" {
			t.Errorf("ListenPort = %q, want 51820", iface.ListenPort)
		}
		if len(iface.DNS) != 2 || iface.DNS[0] != "1.1.1.1" || iface.DNS[1] != "8.8.8.8" {
			t.Errorf("DNS = %v, want [1.1.1.1 8.8.8.8]", iface.DNS)
		}
		if iface.MTU != "1420" {
			t.Errorf("MTU = %q, want 1420", iface.MTU)
		}
		if iface.Table != "off" {
			t.Errorf("Table = %q, want off", iface.Table)
		}
		if len(iface.PreUp) != 1 || iface.PreUp[0] != "echo preup" {
			t.Errorf("PreUp = %v", iface.PreUp)
		}
		if len(iface.PostUp) != 1 || iface.PostUp[0] != "echo postup" {
			t.Errorf("PostUp = %v", iface.PostUp)
		}
		if len(iface.PreDown) != 1 || iface.PreDown[0] != "echo predown" {
			t.Errorf("PreDown = %v", iface.PreDown)
		}
		if len(iface.PostDown) != 1 || iface.PostDown[0] != "echo postdown" {
			t.Errorf("PostDown = %v", iface.PostDown)
		}

		if len(cfg.Peers) != 2 {
			t.Fatalf("len(Peers) = %d, want 2", len(cfg.Peers))
		}
		p0 := cfg.Peers[0]
		if p0.PublicKey != "peerkey1" {
			t.Errorf("Peer0 PublicKey = %q", p0.PublicKey)
		}
		if p0.PresharedKey != "psk1" {
			t.Errorf("Peer0 PresharedKey = %q", p0.PresharedKey)
		}
		if len(p0.AllowedIPs) != 2 {
			t.Errorf("Peer0 AllowedIPs = %v", p0.AllowedIPs)
		}
		if p0.Endpoint != "1.2.3.4:51820" {
			t.Errorf("Peer0 Endpoint = %q", p0.Endpoint)
		}
		if p0.PersistentKeepalive != "25" {
			t.Errorf("Peer0 PersistentKeepalive = %q", p0.PersistentKeepalive)
		}
		if cfg.Peers[1].PublicKey != "peerkey2" {
			t.Errorf("Peer1 PublicKey = %q", cfg.Peers[1].PublicKey)
		}
	})

	t.Run("empty content yields empty config", func(t *testing.T) {
		cfg, err := p.ParseWireGuardConfig("")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.Interface.PrivateKey != "" {
			t.Errorf("expected empty PrivateKey, got %q", cfg.Interface.PrivateKey)
		}
		if len(cfg.Peers) != 0 {
			t.Errorf("expected zero peers, got %d", len(cfg.Peers))
		}
	})

	t.Run("comments and blank lines skipped", func(t *testing.T) {
		content := "\n# only comments\n   \n# another\n"
		cfg, err := p.ParseWireGuardConfig(content)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cfg.Peers) != 0 || cfg.Interface.PrivateKey != "" {
			t.Errorf("expected nothing parsed from comments")
		}
	})

	t.Run("directive without section is ignored", func(t *testing.T) {
		// PrivateKey before any [Interface] header => currentSection ""
		content := "PrivateKey = orphan\n[Interface]\nAddress = 10.0.0.1/24\n"
		cfg, err := p.ParseWireGuardConfig(content)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.Interface.PrivateKey != "" {
			t.Errorf("orphan directive should be ignored, got %q", cfg.Interface.PrivateKey)
		}
		if len(cfg.Interface.Address) != 1 {
			t.Errorf("Address = %v", cfg.Interface.Address)
		}
	})

	t.Run("malformed directive without equals is ignored", func(t *testing.T) {
		content := "[Interface]\nthislinehasnoequals\nAddress = 10.0.0.1/24\n"
		cfg, err := p.ParseWireGuardConfig(content)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cfg.Interface.Address) != 1 {
			t.Errorf("Address = %v", cfg.Interface.Address)
		}
	})

	t.Run("unknown keys ignored", func(t *testing.T) {
		content := "[Interface]\nFwMark = 0x1234\nSaveConfig = true\nAddress = 10.0.0.1/24\n[Peer]\nUnknownKey = x\nPublicKey = k\n"
		cfg, err := p.ParseWireGuardConfig(content)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cfg.Peers) != 1 || cfg.Peers[0].PublicKey != "k" {
			t.Errorf("peer parsing affected by unknown keys: %+v", cfg.Peers)
		}
	})

	t.Run("section names are case-insensitive", func(t *testing.T) {
		content := "[INTERFACE]\nADDRESS = 10.9.9.9/24\n[PEER]\nPUBLICKEY = K\n"
		cfg, err := p.ParseWireGuardConfig(content)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cfg.Interface.Address) != 1 || cfg.Interface.Address[0] != "10.9.9.9/24" {
			t.Errorf("Address = %v", cfg.Interface.Address)
		}
		if len(cfg.Peers) != 1 || cfg.Peers[0].PublicKey != "K" {
			t.Errorf("Peers = %+v", cfg.Peers)
		}
	})
}

// ---------------------------------------------------------------------------
// ParseOpenVPNConfig
// ---------------------------------------------------------------------------

func TestParseOpenVPNConfig(t *testing.T) {
	p := NewDefaultConfigParser()

	t.Run("valid directives", func(t *testing.T) {
		content := `# comment
; semicolon comment
client
dev tun
proto udp
remote vpn.example.com 1194
push "route 10.0.0.0 255.255.255.0"
`
		cfg, err := p.ParseOpenVPNConfig(content)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := cfg.Directives["client"]; len(got) != 1 || got[0] != "" {
			t.Errorf("client directive = %v", got)
		}
		if got := cfg.Directives["dev"]; len(got) != 1 || got[0] != "tun" {
			t.Errorf("dev directive = %v", got)
		}
		if got := cfg.Directives["remote"]; len(got) != 1 || got[0] != "vpn.example.com 1194" {
			t.Errorf("remote directive = %v", got)
		}
		if got := cfg.Directives["push"]; len(got) != 1 || !strings.Contains(got[0], "route") {
			t.Errorf("push directive = %v", got)
		}
	})

	t.Run("duplicate directives accumulate", func(t *testing.T) {
		content := "route 10.0.0.0\nroute 10.1.0.0\n"
		cfg, err := p.ParseOpenVPNConfig(content)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := cfg.Directives["route"]; len(got) != 2 {
			t.Errorf("route directives = %v, want 2", got)
		}
	})

	t.Run("empty content", func(t *testing.T) {
		cfg, err := p.ParseOpenVPNConfig("\n\n   \n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cfg.Directives) != 0 {
			t.Errorf("expected no directives, got %v", cfg.Directives)
		}
	})
}

// ---------------------------------------------------------------------------
// GenerateConfig (serialization) + round-trip
// ---------------------------------------------------------------------------

func TestGenerateConfig(t *testing.T) {
	p := NewDefaultConfigParser()

	t.Run("full config serializes expected fields", func(t *testing.T) {
		cfg := &WireGuardConfig{
			Interface: WireGuardInterface{
				PrivateKey: "priv",
				Address:    []string{"10.0.0.1/24", "fd00::1/64"},
				ListenPort: "51820",
				DNS:        []string{"1.1.1.1"},
				MTU:        "1420",
				Table:      "off",
				PostUp:     []string{"echo up"},
				PreDown:    []string{"echo down"},
			},
			Peers: []WireGuardPeer{
				{
					PublicKey:           "pk",
					PresharedKey:        "psk",
					AllowedIPs:          []string{"10.0.0.2/32", "10.0.0.3/32"},
					Endpoint:            "1.2.3.4:51820",
					PersistentKeepalive: "25",
				},
			},
		}
		out := p.GenerateConfig(cfg)
		for _, want := range []string{
			"[Interface]",
			"PrivateKey = priv",
			"Address = 10.0.0.1/24",
			"Address = fd00::1/64",
			"ListenPort = 51820",
			"DNS = 1.1.1.1",
			"MTU = 1420",
			"Table = off",
			"PostUp = echo up",
			"PreDown = echo down",
			"[Peer]",
			"PublicKey = pk",
			"PresharedKey = psk",
			"AllowedIPs = 10.0.0.2/32, 10.0.0.3/32",
			"Endpoint = 1.2.3.4:51820",
			"PersistentKeepalive = 25",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output missing %q\n--- output ---\n%s", want, out)
			}
		}
	})

	t.Run("empty fields are omitted", func(t *testing.T) {
		cfg := &WireGuardConfig{
			Interface: WireGuardInterface{Address: []string{"10.0.0.1/24"}},
			Peers:     []WireGuardPeer{{}},
		}
		out := p.GenerateConfig(cfg)
		if strings.Contains(out, "PrivateKey") {
			t.Errorf("empty PrivateKey should be omitted:\n%s", out)
		}
		if strings.Contains(out, "ListenPort") {
			t.Errorf("empty ListenPort should be omitted:\n%s", out)
		}
		if strings.Contains(out, "Endpoint") {
			t.Errorf("empty peer Endpoint should be omitted:\n%s", out)
		}
	})

	t.Run("obfuscation fields rendered when enabled", func(t *testing.T) {
		cfg := &WireGuardConfig{
			Interface: WireGuardInterface{
				PrivateKey:         "priv",
				Address:            []string{"10.0.0.1/24"},
				ObfuscationEnabled: true,
				Obfuscation: &entities.AWGObfuscationConfig{
					Jc: 4, Jmin: 8, Jmax: 80, S1: 15, H1: 1234567,
				},
			},
		}
		out := p.GenerateConfig(cfg)
		if !strings.Contains(out, "Jc = 4") || !strings.Contains(out, "H1 = 1234567") {
			t.Errorf("expected AWG fields rendered:\n%s", out)
		}
	})

	t.Run("obfuscation skipped when nil", func(t *testing.T) {
		cfg := &WireGuardConfig{
			Interface: WireGuardInterface{
				PrivateKey:         "priv",
				Address:            []string{"10.0.0.1/24"},
				ObfuscationEnabled: true, // enabled but nil pointer => skipped
				Obfuscation:        nil,
			},
		}
		out := p.GenerateConfig(cfg)
		if strings.Contains(out, "Jc =") {
			t.Errorf("nil obfuscation must not render AWG fields:\n%s", out)
		}
	})

	t.Run("round-trip parse(generate(x))", func(t *testing.T) {
		orig := &WireGuardConfig{
			Interface: WireGuardInterface{
				PrivateKey: "rtpriv",
				Address:    []string{"10.5.5.1/24"},
				ListenPort: "51999",
				DNS:        []string{"9.9.9.9"},
				MTU:        "1400",
				Table:      "auto",
			},
			Peers: []WireGuardPeer{
				{
					PublicKey:           "rtpub",
					AllowedIPs:          []string{"10.5.5.2/32"},
					Endpoint:            "5.6.7.8:51999",
					PersistentKeepalive: "21",
				},
			},
		}
		generated := p.GenerateConfig(orig)
		parsed, err := p.ParseWireGuardConfig(generated)
		if err != nil {
			t.Fatalf("re-parse failed: %v", err)
		}
		if parsed.Interface.PrivateKey != orig.Interface.PrivateKey {
			t.Errorf("PrivateKey round-trip mismatch: %q", parsed.Interface.PrivateKey)
		}
		if parsed.Interface.ListenPort != orig.Interface.ListenPort {
			t.Errorf("ListenPort round-trip mismatch: %q", parsed.Interface.ListenPort)
		}
		if len(parsed.Peers) != 1 || parsed.Peers[0].PublicKey != "rtpub" {
			t.Errorf("peer round-trip mismatch: %+v", parsed.Peers)
		}
		if parsed.Peers[0].Endpoint != "5.6.7.8:51999" {
			t.Errorf("endpoint round-trip mismatch: %q", parsed.Peers[0].Endpoint)
		}
	})
}

// ---------------------------------------------------------------------------
// ValidateConfig
// ---------------------------------------------------------------------------

func TestValidateConfig(t *testing.T) {
	p := NewDefaultConfigParser()

	valid := &WireGuardConfig{
		Interface: WireGuardInterface{
			PrivateKey: "priv",
			Address:    []string{"10.0.0.1/24"},
			ListenPort: "51820",
		},
		Peers: []WireGuardPeer{{PublicKey: "pk"}},
	}

	t.Run("valid config passes", func(t *testing.T) {
		if err := p.ValidateConfig(valid); err != nil {
			t.Errorf("expected no error, got %v", err)
		}
	})

	tests := []struct {
		name    string
		mutate  func(c *WireGuardConfig)
		wantErr string
	}{
		{
			name:    "nil config",
			mutate:  nil,
			wantErr: "configuration cannot be nil",
		},
		{
			name:    "missing private key",
			mutate:  func(c *WireGuardConfig) { c.Interface.PrivateKey = "" },
			wantErr: "interface must have a private key",
		},
		{
			name:    "missing address",
			mutate:  func(c *WireGuardConfig) { c.Interface.Address = nil },
			wantErr: "interface must have at least one address",
		},
		{
			name:    "port out of range",
			mutate:  func(c *WireGuardConfig) { c.Interface.ListenPort = "70000" },
			wantErr: "port out of valid range",
		},
		{
			name:    "peer missing public key",
			mutate:  func(c *WireGuardConfig) { c.Peers = []WireGuardPeer{{PublicKey: ""}} },
			wantErr: "peer 0 must have a public key",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var c *WireGuardConfig
			if tc.mutate != nil {
				clone := *valid
				clone.Interface = valid.Interface
				clone.Peers = append([]WireGuardPeer(nil), valid.Peers...)
				c = &clone
				tc.mutate(c)
			}
			err := p.ValidateConfig(c)
			if err == nil {
				t.Fatalf("expected error %q, got nil", tc.wantErr)
			}
			if err.Error() != tc.wantErr {
				t.Errorf("error = %q, want %q", err.Error(), tc.wantErr)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// GenerateWireGuardPeerConfig / GenerateOpenVPNPeerConfig
// ---------------------------------------------------------------------------

func newTestPeerWithEndpoint(t *testing.T) *entities.Peer {
	t.Helper()
	_, ipnet, err := net.ParseCIDR("10.0.0.2/32")
	if err != nil {
		t.Fatalf("ParseCIDR: %v", err)
	}
	peer, err := entities.NewPeer("iface-1", "Test Peer", validPubKey, []net.IPNet{*ipnet})
	if err != nil {
		t.Fatalf("NewPeer: %v", err)
	}
	peer.Endpoint = &net.UDPAddr{IP: net.ParseIP("1.2.3.4"), Port: 51820}
	peer.PersistentKeepalive = 25
	return peer
}

func newTestWireGuardInterface(t *testing.T) *entities.VPNInterface {
	t.Helper()
	cfg := entities.InterfaceConfig{
		Address:    []string{"10.0.0.1/24"},
		ListenPort: 51820,
		PublicKey:  "SERVERPUBKEY",
		DNS:        []string{"1.1.1.1"},
		MTU:        1420,
	}
	iface, err := entities.NewVPNInterface("wg0", entities.VPNTypeWireGuard,
		entities.InterfaceRoleServer, entities.InterfaceModeServer, cfg, "eth0")
	if err != nil {
		t.Fatalf("NewVPNInterface: %v", err)
	}
	return iface
}

func TestGenerateWireGuardPeerConfig(t *testing.T) {
	p := NewDefaultConfigParser()

	t.Run("missing public key errors", func(t *testing.T) {
		iface := newTestWireGuardInterface(t)
		peer := newTestPeerWithEndpoint(t)
		peer.PublicKey = ""
		_, err := p.GenerateWireGuardPeerConfig(iface, peer)
		if err == nil || !strings.Contains(err.Error(), "public key") {
			t.Fatalf("expected public key error, got %v", err)
		}
	})

	t.Run("valid peer renders interface and peer blocks", func(t *testing.T) {
		iface := newTestWireGuardInterface(t)
		peer := newTestPeerWithEndpoint(t)
		out, err := p.GenerateWireGuardPeerConfig(iface, peer)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, want := range []string{
			"[Interface]",
			"Address = 10.0.0.2/32",
			"DNS = 1.1.1.1",
			"[Peer]",
			"PublicKey = SERVERPUBKEY",
			"Endpoint = 1.2.3.4:51820",
			"AllowedIPs = 10.0.0.1/24",
			"PersistentKeepalive = 25",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output missing %q\n--- output ---\n%s", want, out)
			}
		}
	})

	t.Run("zero keepalive omitted", func(t *testing.T) {
		iface := newTestWireGuardInterface(t)
		peer := newTestPeerWithEndpoint(t)
		peer.PersistentKeepalive = 0
		out, err := p.GenerateWireGuardPeerConfig(iface, peer)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if strings.Contains(out, "PersistentKeepalive") {
			t.Errorf("keepalive=0 must be omitted:\n%s", out)
		}
	})

	t.Run("obfuscation enabled renders AWG fields in peer interface block", func(t *testing.T) {
		iface := newTestWireGuardInterface(t)
		iface.Config.ObfuscationEnabled = true
		iface.Config.Obfuscation = &entities.AWGObfuscationConfig{Jc: 5, Jmin: 10, Jmax: 50, S1: 12}
		peer := newTestPeerWithEndpoint(t)
		jc := 7
		peer.ObfuscationOverrides = &entities.AWGPeerObfuscationOverrides{Jc: &jc}
		out, err := p.GenerateWireGuardPeerConfig(iface, peer)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// merged Jc override -> 7, interface S1 -> 12
		if !strings.Contains(out, "Jc = 7") {
			t.Errorf("expected merged Jc=7:\n%s", out)
		}
		if !strings.Contains(out, "S1 = 12") {
			t.Errorf("expected S1=12 from interface:\n%s", out)
		}
	})

	t.Run("no DNS on interface omits DNS line", func(t *testing.T) {
		iface := newTestWireGuardInterface(t)
		iface.Config.DNS = nil
		peer := newTestPeerWithEndpoint(t)
		out, err := p.GenerateWireGuardPeerConfig(iface, peer)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if strings.Contains(out, "DNS =") {
			t.Errorf("DNS line should be omitted:\n%s", out)
		}
	})
}

func TestGenerateOpenVPNPeerConfig(t *testing.T) {
	p := NewDefaultConfigParser()
	cfg := entities.InterfaceConfig{Address: []string{"10.8.0.1/24"}, ListenPort: 1194}
	iface, err := entities.NewVPNInterface("ovpn0", entities.VPNTypeOpenVPN,
		entities.InterfaceRoleServer, entities.InterfaceModeServer, cfg, "eth0")
	if err != nil {
		t.Fatalf("NewVPNInterface: %v", err)
	}
	peer := newTestPeerWithEndpoint(t)

	out, err := p.GenerateOpenVPNPeerConfig(iface, peer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{"client", "dev tun", "proto udp", "remote 1.2.3.4 51820", "persist-key", "verb 3"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n--- output ---\n%s", want, out)
		}
	}
}

// ---------------------------------------------------------------------------
// wireguard_config_utils.go
// ---------------------------------------------------------------------------

func TestConvertIPNetsToStrings(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		got := ConvertIPNetsToStrings(nil)
		if len(got) != 0 {
			t.Errorf("expected empty, got %v", got)
		}
	})

	t.Run("multiple nets", func(t *testing.T) {
		_, n1, _ := net.ParseCIDR("10.0.0.0/24")
		_, n2, _ := net.ParseCIDR("192.168.1.0/24")
		got := ConvertIPNetsToStrings([]net.IPNet{*n1, *n2})
		want := []string{"10.0.0.0/24", "192.168.1.0/24"}
		if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}

func TestFormatKeepalive(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{0, ""},
		{25, "25"},
		{1, "1"},
	}
	for _, tc := range tests {
		if got := FormatKeepalive(tc.in); got != tc.want {
			t.Errorf("FormatKeepalive(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// PeerConfigEngine (filesystem via t.TempDir)
// ---------------------------------------------------------------------------

func newEngineWithTempDirs(t *testing.T) *PeerConfigEngine {
	t.Helper()
	return NewPeerConfigEngine(
		t.TempDir(), // configDir
		t.TempDir(), // backupDir
		t.TempDir(), // templateDir
	)
}

func TestPeerConfigEngine_GenerateAndLifecycle(t *testing.T) {
	engine := newEngineWithTempDirs(t)
	ctx := context.Background()
	iface := newTestWireGuardInterface(t)
	peer := newTestPeerWithEndpoint(t)
	// Align the peer's parent interface ID with the generated interface ID so
	// that GeneratePeerConfig (keyed on peer.InterfaceID) and ListPeerConfigs
	// (keyed on iface.ID) resolve to the same on-disk directory.
	peer.InterfaceID = iface.ID
	// Pre-create the backup directory tree; the engine only creates the config
	// directory, not the backup directory, so backup-on-delete needs it present.
	if err := engine.fileManager.MkdirAll(engine.getInterfaceBackupDir(iface.ID, entities.VPNTypeWireGuard), 0750); err != nil {
		t.Fatalf("MkdirAll backup dir: %v", err)
	}

	t.Run("GeneratePeerConfig writes file", func(t *testing.T) {
		info, err := engine.GeneratePeerConfig(ctx, iface, peer)
		if err != nil {
			t.Fatalf("GeneratePeerConfig: %v", err)
		}
		if info.PeerID != peer.ID {
			t.Errorf("PeerID = %q, want %q", info.PeerID, peer.ID)
		}
		if info.InterfaceID != iface.ID {
			t.Errorf("InterfaceID = %q, want %q", info.InterfaceID, iface.ID)
		}
		if info.ConfigType != entities.VPNTypeWireGuard {
			t.Errorf("ConfigType = %q", info.ConfigType)
		}
		if info.Size == 0 {
			t.Error("Size should be > 0")
		}
		if info.QRCode == "" {
			t.Error("WireGuard config should have a QR code placeholder")
		}
		if !engine.fileManager.Exists(info.ConfigPath) {
			t.Errorf("config file should exist at %s", info.ConfigPath)
		}
	})

	t.Run("GetPeerConfig returns metadata", func(t *testing.T) {
		info, err := engine.GetPeerConfig(ctx, peer, entities.VPNTypeWireGuard)
		if err != nil {
			t.Fatalf("GetPeerConfig: %v", err)
		}
		if info.PeerID != peer.ID {
			t.Errorf("PeerID = %q", info.PeerID)
		}
		if info.QRCode == "" {
			t.Error("expected QR code for WireGuard")
		}
	})

	t.Run("ListPeerConfigs finds the written config", func(t *testing.T) {
		configs, err := engine.ListPeerConfigs(ctx, iface.ID, entities.VPNTypeWireGuard)
		if err != nil {
			t.Fatalf("ListPeerConfigs: %v", err)
		}
		if len(configs) != 1 {
			t.Fatalf("expected 1 config, got %d", len(configs))
		}
		if configs[0].PeerID != peer.ID {
			t.Errorf("listed PeerID = %q, want %q", configs[0].PeerID, peer.ID)
		}
	})

	// NOTE: UpdatePeerConfig is intentionally NOT exercised here. It acquires
	// e.mutex.Lock() and then calls GeneratePeerConfig, which also acquires
	// e.mutex.Lock(). sync.RWMutex is not reentrant, so calling it deadlocks.
	// This is a latent defect in the production code, not in this test. Per
	// task scope we only add tests and must not modify production code.

	t.Run("DeletePeerConfig removes file", func(t *testing.T) {
		if err := engine.DeletePeerConfig(ctx, peer, entities.VPNTypeWireGuard); err != nil {
			t.Fatalf("DeletePeerConfig: %v", err)
		}
		path := engine.getPeerConfigPath(peer, entities.VPNTypeWireGuard)
		if engine.fileManager.Exists(path) {
			t.Error("config file should be removed after delete")
		}
	})
}

func TestPeerConfigEngine_ErrorPaths(t *testing.T) {
	engine := newEngineWithTempDirs(t)
	ctx := context.Background()

	t.Run("invalid peer fails validation", func(t *testing.T) {
		iface := newTestWireGuardInterface(t)
		bad := newTestPeerWithEndpoint(t)
		bad.PublicKey = "tooshort"
		_, err := engine.GeneratePeerConfig(ctx, iface, bad)
		if err == nil || !strings.Contains(err.Error(), "peer validation failed") {
			t.Fatalf("expected validation error, got %v", err)
		}
	})

	t.Run("unsupported VPN type errors", func(t *testing.T) {
		cfg := entities.InterfaceConfig{Address: []string{"10.0.0.1/24"}, ListenPort: 500}
		iface, err := entities.NewVPNInterface("ipsec0", entities.VPNTypeIPSec,
			entities.InterfaceRoleServer, entities.InterfaceModeServer, cfg, "eth0")
		if err != nil {
			t.Fatalf("NewVPNInterface: %v", err)
		}
		peer := newTestPeerWithEndpoint(t)
		_, err = engine.GeneratePeerConfig(ctx, iface, peer)
		if err == nil || !strings.Contains(err.Error(), "IPSec peer config generation not yet implemented") {
			t.Fatalf("expected IPSec not-implemented error, got %v", err)
		}
	})

	t.Run("GetPeerConfig missing file errors", func(t *testing.T) {
		peer := newTestPeerWithEndpoint(t)
		_, err := engine.GetPeerConfig(ctx, peer, entities.VPNTypeWireGuard)
		if err == nil || !strings.Contains(err.Error(), "not found") {
			t.Fatalf("expected not-found error, got %v", err)
		}
	})

	t.Run("ListPeerConfigs on missing dir returns empty", func(t *testing.T) {
		configs, err := engine.ListPeerConfigs(ctx, "nonexistent-iface", entities.VPNTypeWireGuard)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(configs) != 0 {
			t.Errorf("expected empty list, got %d", len(configs))
		}
	})

	t.Run("DeletePeerConfig on missing file is a no-op", func(t *testing.T) {
		peer := newTestPeerWithEndpoint(t)
		if err := engine.DeletePeerConfig(ctx, peer, entities.VPNTypeWireGuard); err != nil {
			t.Errorf("delete of missing file should not error, got %v", err)
		}
	})
}

func TestPeerConfigEngine_PathHelpers(t *testing.T) {
	engine := NewPeerConfigEngine("/cfg", "/bak", "/tpl")
	peer := newTestPeerWithEndpoint(t)

	cfgPath := engine.getPeerConfigPath(peer, entities.VPNTypeWireGuard)
	if !strings.HasPrefix(cfgPath, "/cfg/wireguard/iface-1/peer-") || !strings.HasSuffix(cfgPath, ".conf") {
		t.Errorf("unexpected config path: %s", cfgPath)
	}

	bakPath := engine.getPeerBackupPath(peer, entities.VPNTypeWireGuard)
	if !strings.HasPrefix(bakPath, "/bak/wireguard/iface-1/peer-") || !strings.HasSuffix(bakPath, ".conf") {
		t.Errorf("unexpected backup path: %s", bakPath)
	}

	if dir := engine.getInterfaceConfigDir("if9", entities.VPNTypeOpenVPN); dir != "/cfg/openvpn/if9" {
		t.Errorf("getInterfaceConfigDir = %q", dir)
	}
	if dir := engine.getInterfaceBackupDir("if9", entities.VPNTypeOpenVPN); dir != "/bak/openvpn/if9" {
		t.Errorf("getInterfaceBackupDir = %q", dir)
	}
}

func TestPeerConfigEngine_AddQRCodeIfSupported(t *testing.T) {
	engine := NewPeerConfigEngine("/cfg", "/bak", "/tpl")

	t.Run("WireGuard gets QR code", func(t *testing.T) {
		info := &PeerConfigInfo{}
		engine.addQRCodeIfSupported(entities.VPNTypeWireGuard, "config", info)
		if info.QRCode == "" {
			t.Error("expected QR code for WireGuard")
		}
	})

	t.Run("OpenVPN does not get QR code", func(t *testing.T) {
		info := &PeerConfigInfo{}
		engine.addQRCodeIfSupported(entities.VPNTypeOpenVPN, "config", info)
		if info.QRCode != "" {
			t.Errorf("OpenVPN should not get QR code, got %q", info.QRCode)
		}
	})
}
