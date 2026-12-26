package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ----------------------------------------------------------------------------
// config.go : LoadFromConfFile
// ----------------------------------------------------------------------------

func TestLoadFromConfFile_ParsesEndpointAndPort(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "wg.conf")
	content := `# comment line
[Interface]
PrivateKey = abc

[Peer]
PublicKey = xyz
Endpoint = vpn.example.com:51899
AllowedIPs = 0.0.0.0/0
`
	if err := os.WriteFile(confPath, []byte(content), 0600); err != nil {
		t.Fatalf("write conf: %v", err)
	}

	cfg, err := LoadFromConfFile(confPath)
	if err != nil {
		t.Fatalf("LoadFromConfFile: %v", err)
	}
	if cfg.ServerEndpoint != "vpn.example.com:51899" {
		t.Errorf("endpoint = %q, want vpn.example.com:51899", cfg.ServerEndpoint)
	}
	if cfg.ServerPort != 51899 {
		t.Errorf("port = %d, want 51899", cfg.ServerPort)
	}
}

func TestLoadFromConfFile_DefaultPortWhenNoColon(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "wg.conf")
	// Endpoint without a port -> ServerPort stays at default 51820
	content := "Endpoint = 10.0.0.1\n"
	if err := os.WriteFile(confPath, []byte(content), 0600); err != nil {
		t.Fatalf("write conf: %v", err)
	}
	cfg, err := LoadFromConfFile(confPath)
	if err != nil {
		t.Fatalf("LoadFromConfFile: %v", err)
	}
	if cfg.ServerEndpoint != "10.0.0.1" {
		t.Errorf("endpoint = %q", cfg.ServerEndpoint)
	}
	if cfg.ServerPort != 51820 {
		t.Errorf("port = %d, want default 51820", cfg.ServerPort)
	}
}

func TestLoadFromConfFile_NoEndpointIsError(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "wg.conf")
	if err := os.WriteFile(confPath, []byte("[Interface]\nPrivateKey = k\n"), 0600); err != nil {
		t.Fatalf("write conf: %v", err)
	}
	if _, err := LoadFromConfFile(confPath); err == nil {
		t.Fatal("expected error for missing Endpoint, got nil")
	}
}

func TestLoadFromConfFile_MissingFileIsError(t *testing.T) {
	if _, err := LoadFromConfFile(filepath.Join(t.TempDir(), "does-not-exist.conf")); err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

// ----------------------------------------------------------------------------
// enroll.go : isFullTunnel, toParent16, extractEndpointIP, resolveEndpointIP,
//             WriteWireGuardConf
// ----------------------------------------------------------------------------

func TestIsFullTunnel(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"0.0.0.0/0", true},
		{"0.0.0.0/0, ::/0", true},
		{"::/0", true},
		{"10.0.0.0/24", false},
		{"192.168.1.0/24, 10.8.0.0/16", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isFullTunnel(c.in); got != c.want {
			t.Errorf("isFullTunnel(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestToParent16(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"10.100.11.0/24", "10.100.0.0/16"},
		{"192.168.5.0/24", "192.168.0.0/16"},
		{"10.0.0.0/16", ""},          // already /16
		{"10.0.0.0/8", ""},           // broader than /16
		{"not-a-cidr", ""},           // no slash
		{"10.1.1.1", ""},             // no slash
		{"a.b.c.d/24", "a.b.0.0/16"}, // octet split still 4 parts; func only zeroes octets
	}
	for _, c := range cases {
		if got := toParent16(c.in); got != c.want {
			t.Errorf("toParent16(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestToParent16_BadOctetCount(t *testing.T) {
	if got := toParent16("10.1/24"); got != "" {
		t.Errorf("toParent16 with bad octet count = %q, want empty", got)
	}
}

func TestExtractEndpointIP(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"1.2.3.4:51820", "1.2.3.4"},
		{"1.2.3.4", "1.2.3.4"},
		{"[2001:db8::1]:51820", "2001:db8::1"},
	}
	for _, c := range cases {
		if got := extractEndpointIP(c.in); got != c.want {
			t.Errorf("extractEndpointIP(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestResolveEndpointIP_LiteralIPv4(t *testing.T) {
	if got := resolveEndpointIP("203.0.113.7:51823"); got != "203.0.113.7" {
		t.Errorf("resolveEndpointIP literal = %q, want 203.0.113.7", got)
	}
}

func TestResolveEndpointIP_LiteralNoPort(t *testing.T) {
	if got := resolveEndpointIP("10.0.0.9"); got != "10.0.0.9" {
		t.Errorf("resolveEndpointIP literal no-port = %q, want 10.0.0.9", got)
	}
}

func TestWriteWireGuardConf_SplitTunnel(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "out.conf")

	cfg := &EnrolledConfig{}
	cfg.Interface.PrivateKey = "PRIVKEY=="
	cfg.Interface.Address = "10.8.0.2/32"
	cfg.Interface.DNS = "10.8.0.1"
	cfg.Peer.PublicKey = "PUBKEY=="
	cfg.Peer.PresharedKey = "PSK=="
	cfg.Peer.Endpoint = "10.0.0.1:51820"
	cfg.Peer.AllowedIPs = "10.8.0.0/24" // split tunnel -> no PostUp
	cfg.Peer.PersistentKeepalive = 25

	if err := WriteWireGuardConf(cfg, confPath); err != nil {
		t.Fatalf("WriteWireGuardConf: %v", err)
	}
	data, err := os.ReadFile(confPath)
	if err != nil {
		t.Fatalf("read out: %v", err)
	}
	out := string(data)

	for _, want := range []string{
		"[Interface]",
		"PrivateKey = PRIVKEY==",
		"Address = 10.8.0.2/32",
		"DNS = 10.8.0.1",
		"[Peer]",
		"PublicKey = PUBKEY==",
		"PresharedKey = PSK==",
		"Endpoint = 10.0.0.1:51820",
		"AllowedIPs = 10.8.0.0/24",
		"PersistentKeepalive = 25",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("conf missing %q\n---\n%s", want, out)
		}
	}
	// split tunnel must NOT contain route-preservation PostUp lines
	if strings.Contains(out, "PostUp") {
		t.Errorf("split-tunnel conf should not contain PostUp\n%s", out)
	}
}

func TestWriteWireGuardConf_OmitsOptionalEmptyFields(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "out.conf")

	cfg := &EnrolledConfig{}
	cfg.Interface.PrivateKey = "k"
	cfg.Interface.Address = "10.8.0.2/32"
	// no DNS, no PSK, no keepalive
	cfg.Peer.PublicKey = "p"
	cfg.Peer.Endpoint = "10.0.0.1:51820"
	cfg.Peer.AllowedIPs = "10.8.0.0/24"

	if err := WriteWireGuardConf(cfg, confPath); err != nil {
		t.Fatalf("WriteWireGuardConf: %v", err)
	}
	data, _ := os.ReadFile(confPath)
	out := string(data)
	if strings.Contains(out, "DNS =") {
		t.Errorf("empty DNS should be omitted\n%s", out)
	}
	if strings.Contains(out, "MTU") {
		t.Errorf("without an MTU from the gateway the choice is WireGuard's\n%s", out)
	}
	if strings.Contains(out, "PresharedKey") {
		t.Errorf("empty PSK should be omitted\n%s", out)
	}
	if strings.Contains(out, "PersistentKeepalive") {
		t.Errorf("zero keepalive should be omitted\n%s", out)
	}
}

// A device of a shield gets its MTU from the gateway.
func TestWriteWireGuardConf_MTU(t *testing.T) {
	confPath := filepath.Join(t.TempDir(), "out.conf")
	cfg := &EnrolledConfig{}
	cfg.Interface.MTU = 1280
	cfg.Peer.AllowedIPs = "10.8.0.0/24"
	if err := WriteWireGuardConf(cfg, confPath); err != nil {
		t.Fatal(err)
	}
	out, _ := os.ReadFile(confPath)
	if i, p := strings.Index(string(out), "MTU = 1280\n"), strings.Index(string(out), "[Peer]"); i < 0 || i > p {
		t.Errorf("no MTU in [Interface]:\n%s", out)
	}
}

// ----------------------------------------------------------------------------
// proxy.go : formatBytes
// ----------------------------------------------------------------------------

func TestFormatBytes(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{512, "512.0 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1024 * 1024, "1.0 MB"},
		{1024 * 1024 * 1024, "1.0 GB"},
		{1024 * 1024 * 1024 * 1024, "1.0 TB"},
	}
	for _, c := range cases {
		if got := formatBytes(c.in); got != c.want {
			t.Errorf("formatBytes(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

// ----------------------------------------------------------------------------
// protocol_wireguard.go : parseBytes, parseWgTransfer
// ----------------------------------------------------------------------------

func TestParseBytes(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"0 B", 0},
		{"512 B", 512},
		{"1 KiB", 1024},
		{"2 MiB", 2 * 1024 * 1024},
		{"3 GiB", 3 * 1024 * 1024 * 1024},
		{"100 B received", 100},
		{"5 KiB sent", 5 * 1024},
	}
	for _, c := range cases {
		if got := parseBytes(c.in); got != c.want {
			t.Errorf("parseBytes(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestParseWgTransfer(t *testing.T) {
	rx, tx := parseWgTransfer("transfer: 1 KiB received, 2 KiB sent")
	if rx != 1024 {
		t.Errorf("rx = %d, want 1024", rx)
	}
	if tx != 2048 {
		t.Errorf("tx = %d, want 2048", tx)
	}
}

func TestParseWgTransfer_OnlyRx(t *testing.T) {
	rx, tx := parseWgTransfer("transfer: 4 KiB received")
	if rx != 4096 {
		t.Errorf("rx = %d, want 4096", rx)
	}
	if tx != 0 {
		t.Errorf("tx = %d, want 0", tx)
	}
}

// ----------------------------------------------------------------------------
// daemon.go : splitString, splitLines
// ----------------------------------------------------------------------------

func TestSplitString(t *testing.T) {
	got := splitString("a,b,c", ',')
	want := []string{"a", "b", "c"}
	if !equalStrSlice(got, want) {
		t.Errorf("splitString = %v, want %v", got, want)
	}
}

func TestSplitString_TrailingSep(t *testing.T) {
	// trailing separator: nothing after the last sep is appended (start == len)
	got := splitString("a,b,", ',')
	want := []string{"a", "b"}
	if !equalStrSlice(got, want) {
		t.Errorf("splitString trailing = %v, want %v", got, want)
	}
}

func TestSplitString_Empty(t *testing.T) {
	if got := splitString("", ','); len(got) != 0 {
		t.Errorf("splitString(\"\") = %v, want empty", got)
	}
}

func TestSplitLines(t *testing.T) {
	got := splitLines("line1\nline2\n\nline3\n")
	want := []string{"line1", "line2", "line3"}
	if !equalStrSlice(got, want) {
		t.Errorf("splitLines = %v, want %v (blank lines must be dropped)", got, want)
	}
}

// ----------------------------------------------------------------------------
// protocol.go : ProtocolManager + ProtocolError
// ----------------------------------------------------------------------------

// fakeProtocol is a deterministic in-memory VPNProtocol for manager tests.
type fakeProtocol struct {
	name      string
	available bool
	upErr     error
	downErr   error
}

func (f *fakeProtocol) Name() string                 { return f.name }
func (f *fakeProtocol) Up(_ context.Context) error   { return f.upErr }
func (f *fakeProtocol) Down(_ context.Context) error { return f.downErr }
func (f *fakeProtocol) Status() ProtocolStatus {
	return ProtocolStatus{Protocol: f.name, Connected: true}
}
func (f *fakeProtocol) IsAvailable() bool        { return f.available }
func (f *fakeProtocol) Configure(_ []byte) error { return nil }

func TestProtocolError_Error(t *testing.T) {
	e := &ProtocolError{Protocol: "wireguard", Message: "boom"}
	if e.Error() != "wireguard: boom" {
		t.Errorf("Error() = %q", e.Error())
	}
}

func TestProtocolManager_RegisterGetActive(t *testing.T) {
	pm := NewProtocolManager(NewLogger(false))
	wg := &fakeProtocol{name: "wireguard", available: true}
	ov := &fakeProtocol{name: "openvpn", available: false}
	pm.Register(wg)
	pm.Register(ov)

	if _, ok := pm.Get("wireguard"); !ok {
		t.Error("Get(wireguard) not found")
	}
	if _, ok := pm.Get("nope"); ok {
		t.Error("Get(nope) should not be found")
	}

	if pm.Active() != nil {
		t.Error("Active() should be nil before SetActive")
	}
	if pm.ActiveName() != "" {
		t.Errorf("ActiveName() = %q, want empty", pm.ActiveName())
	}

	if err := pm.SetActive("wireguard"); err != nil {
		t.Fatalf("SetActive: %v", err)
	}
	if pm.ActiveName() != "wireguard" {
		t.Errorf("ActiveName() = %q", pm.ActiveName())
	}
	if pm.Active() != wg {
		t.Error("Active() did not return registered protocol")
	}
}

func TestProtocolManager_SetActiveUnknown(t *testing.T) {
	pm := NewProtocolManager(NewLogger(false))
	if err := pm.SetActive("ghost"); err == nil {
		t.Fatal("SetActive(ghost) expected error")
	}
}

func TestProtocolManager_Available(t *testing.T) {
	pm := NewProtocolManager(NewLogger(false))
	pm.Register(&fakeProtocol{name: "wireguard", available: true})
	pm.Register(&fakeProtocol{name: "openvpn", available: false})
	pm.Register(&fakeProtocol{name: "ipsec", available: true})

	avail := pm.Available()
	if len(avail) != 2 {
		t.Fatalf("Available() = %v, want 2 entries", avail)
	}
	for _, n := range avail {
		if n == "openvpn" {
			t.Errorf("openvpn (unavailable) must not be listed: %v", avail)
		}
	}
}

func TestProtocolManager_StatusNoActive(t *testing.T) {
	pm := NewProtocolManager(NewLogger(false))
	st := pm.Status()
	if st.Error == "" {
		t.Error("Status() with no active protocol should report an error")
	}
}

func TestProtocolManager_StatusActive(t *testing.T) {
	pm := NewProtocolManager(NewLogger(false))
	pm.Register(&fakeProtocol{name: "wireguard", available: true})
	_ = pm.SetActive("wireguard")
	st := pm.Status()
	if !st.Connected || st.Protocol != "wireguard" {
		t.Errorf("Status() = %+v, want connected wireguard", st)
	}
}

// ----------------------------------------------------------------------------
// helpers.go : getOSName, getArchName, getConnectVersion
// ----------------------------------------------------------------------------

func TestOSAndArchHelpers(t *testing.T) {
	if getOSName() != runtime.GOOS {
		t.Errorf("getOSName() = %q, want %q", getOSName(), runtime.GOOS)
	}
	if getArchName() != runtime.GOARCH {
		t.Errorf("getArchName() = %q, want %q", getArchName(), runtime.GOARCH)
	}
	if getConnectVersion() == "" {
		t.Error("getConnectVersion() returned empty string")
	}
}

func TestWriteAndReadFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "data.bin")
	payload := []byte("hello-privycs")
	if err := writeFile(p, payload); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	got, err := readFile(p)
	if err != nil {
		t.Fatalf("readFile: %v", err)
	}
	if string(got) != string(payload) {
		t.Errorf("readFile = %q, want %q", got, payload)
	}
}

// ----------------------------------------------------------------------------
// state.go : statePath / stateDir relationship (path composition only)
// ----------------------------------------------------------------------------

func TestStatePathJoinsStateDir(t *testing.T) {
	got := statePath("connect.json")
	if filepath.Base(got) != "connect.json" {
		t.Errorf("statePath base = %q, want connect.json", filepath.Base(got))
	}
	if filepath.Dir(got) != stateDir() {
		t.Errorf("statePath dir = %q, want %q", filepath.Dir(got), stateDir())
	}
}

// ----------------------------------------------------------------------------
// JSON struct mapping round-trips (config.go / state.go / protocol_ipsec.go)
// ----------------------------------------------------------------------------

func TestNATTraversalInfo_JSONRoundTrip(t *testing.T) {
	orig := &NATTraversalInfo{
		STUNServer:    "stun:1.2.3.4:3478",
		TURNServer:    "turn:1.2.3.4:3478",
		TURNUsername:  "user",
		ExpiresAt:     1700000000,
		TCPTunnelHost: "1.2.3.4",
		TCPTunnelPort: 443,
	}
	data, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back NATTraversalInfo
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back != *orig {
		t.Errorf("round trip mismatch:\n got  %+v\n want %+v", back, *orig)
	}
}

func TestEnrolledConfig_JSONRoundTrip(t *testing.T) {
	var orig EnrolledConfig
	orig.Interface.PrivateKey = "pk"
	orig.Interface.Address = "10.8.0.2/32"
	orig.Peer.PublicKey = "pub"
	orig.Peer.AllowedIPs = "0.0.0.0/0"
	orig.Peer.PersistentKeepalive = 25

	data, err := json.Marshal(&orig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back EnrolledConfig
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back.Interface.PrivateKey != "pk" || back.Peer.AllowedIPs != "0.0.0.0/0" || back.Peer.PersistentKeepalive != 25 {
		t.Errorf("round trip mismatch: %+v", back)
	}
}

func TestIPSecConfig_JSONUnmarshal(t *testing.T) {
	raw := `{"connection_name":"c","remote_address":"1.2.3.4","remote_id":"rid","local_id":"lid","ike_proposals":"aes256-sha256-modp2048"}`
	var cfg IPSecConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if cfg.ConnectionName != "c" || cfg.RemoteAddress != "1.2.3.4" || cfg.IKEProposals != "aes256-sha256-modp2048" {
		t.Errorf("unexpected IPSecConfig: %+v", cfg)
	}
}

// ----------------------------------------------------------------------------
// helpers
// ----------------------------------------------------------------------------

func equalStrSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
