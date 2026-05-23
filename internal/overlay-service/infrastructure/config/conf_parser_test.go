package config

import (
	"strings"
	"testing"
)

func TestWireGuardConfigParser_Parse_HappyPath(t *testing.T) {
	t.Parallel()
	cfg := `
[Interface]
PrivateKey = test-key
Address = 10.0.0.1/24, fd00::1/64
DNS = 1.1.1.1, 8.8.8.8
MTU = 1420
ListenPort = 51820
PostUp = iptables -A FORWARD -i wg0 -j ACCEPT
PostDown = iptables -D FORWARD -i wg0 -j ACCEPT
PreUp = echo "starting"
PreDown = echo "stopping"
Table = off
SaveConfig = true

[Peer]
PublicKey = peer-key-1
PresharedKey = psk
Endpoint = 1.2.3.4:51820
AllowedIPs = 0.0.0.0/0, ::/0
PersistentKeepalive = 25

[Peer]
PublicKey = peer-key-2
Endpoint = 5.6.7.8:51820
AllowedIPs = 10.0.0.0/24
`
	p := NewWireGuardConfigParser()
	parsed, err := p.Parse(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.InterfaceSection.PrivateKey != "test-key" || parsed.InterfaceSection.MTU != 1420 {
		t.Errorf("interface section wrong: %+v", parsed.InterfaceSection)
	}
	if len(parsed.InterfaceSection.Address) != 2 || parsed.InterfaceSection.Address[0] != "10.0.0.1/24" {
		t.Errorf("address list wrong: %v", parsed.InterfaceSection.Address)
	}
	if !parsed.InterfaceSection.SaveConfig {
		t.Error("SaveConfig should be true")
	}
	if len(parsed.InterfaceSection.PostUp) != 1 || len(parsed.InterfaceSection.PreDown) != 1 {
		t.Error("hooks not collected")
	}
	if len(parsed.Peers) != 2 {
		t.Fatalf("want 2 peers, got %d", len(parsed.Peers))
	}
	if parsed.Peers[0].PersistentKeepalive != 25 {
		t.Error("keepalive not parsed")
	}
}

func TestWireGuardConfigParser_Parse_Failures(t *testing.T) {
	t.Parallel()
	p := NewWireGuardConfigParser()

	if _, err := p.Parse(""); err == nil {
		t.Error("empty content should fail")
	}

	tests := map[string]string{
		"no interface": `[Peer]
PublicKey = k
Endpoint = 1:1`,
		"no peer": `[Interface]
PrivateKey = k`,
		"invalid mtu": `[Interface]
MTU = not-an-int
[Peer]
PublicKey = k
Endpoint = 1:1`,
		"invalid port": `[Interface]
ListenPort = 100k
[Peer]
PublicKey = k
Endpoint = 1:1`,
		"missing peer pubkey": `[Interface]
PrivateKey = k
[Peer]
Endpoint = 1:1`,
		"missing peer endpoint": `[Interface]
PrivateKey = k
[Peer]
PublicKey = k`,
		"invalid line": `[Interface]
this is not a kv`,
		"no section": `something = value`,
		"bad keepalive": `[Interface]
PrivateKey = k
[Peer]
PublicKey = k
Endpoint = 1:1
PersistentKeepalive = nope`,
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := p.Parse(content); err == nil {
				t.Errorf("expected error for %q", name)
			}
		})
	}
}

func TestWireGuardConfigParser_CommentsAndBlanks(t *testing.T) {
	t.Parallel()
	cfg := `
# This is a comment
; And so is this

[Interface]
PrivateKey = k
# inline-ish comment
Address = 10.0.0.1/24

[Peer]
PublicKey = k
Endpoint = 1:1
`
	p := NewWireGuardConfigParser()
	parsed, err := p.Parse(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.InterfaceSection.PrivateKey != "k" {
		t.Error("key not parsed")
	}
}

func TestWireGuardConfigParser_UnknownFieldsIgnored(t *testing.T) {
	t.Parallel()
	cfg := `[Interface]
PrivateKey = k
UnknownField = whatever
[Peer]
PublicKey = k
Endpoint = 1:1
SomeNewExtension = future
`
	p := NewWireGuardConfigParser()
	parsed, err := p.Parse(cfg)
	if err != nil {
		t.Errorf("unknown fields should be ignored, got %v", err)
	}
	if parsed.InterfaceSection.PrivateKey != "k" {
		t.Error("known field still works")
	}
}

func TestSplitCommaList(t *testing.T) {
	t.Parallel()
	p := NewWireGuardConfigParser()
	got := p.splitCommaList("a, b ,c,,d")
	want := []string{"a", "b", "c", "d"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i, v := range got {
		if v != want[i] {
			t.Errorf("idx %d: got %q want %q", i, v, want[i])
		}
	}
	if r := p.splitCommaList(""); len(r) != 0 {
		t.Errorf("empty list = %v", r)
	}
}

func TestParsedConfig_Helpers(t *testing.T) {
	t.Parallel()
	pc := &ParsedConfig{Peers: []PeerConfig{{PublicKey: "a"}, {PublicKey: "b"}}}
	if pc.GetFirstPeer() == nil || pc.GetFirstPeer().PublicKey != "a" {
		t.Error("GetFirstPeer wrong")
	}
	if !pc.HasMultiplePeers() {
		t.Error("HasMultiplePeers")
	}
	empty := &ParsedConfig{}
	if empty.GetFirstPeer() != nil {
		t.Error("empty -> nil")
	}
	if empty.HasMultiplePeers() {
		t.Error("0 peers != multiple")
	}
}

func TestPeerConfig_GetAllowedIPsString(t *testing.T) {
	t.Parallel()
	p := &PeerConfig{}
	if got := p.GetAllowedIPsString(); !strings.Contains(got, "0.0.0.0/0") {
		t.Errorf("default = %q", got)
	}
	p.AllowedIPs = []string{"10.0.0.0/8", "192.168.0.0/16"}
	got := p.GetAllowedIPsString()
	if !strings.Contains(got, "10.0.0.0/8") || !strings.Contains(got, "192.168.0.0/16") {
		t.Errorf("custom = %q", got)
	}
}
