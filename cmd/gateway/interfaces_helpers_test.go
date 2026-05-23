package main

// Tests for interfaces_helpers.go -- targets the 3 testable funcs (out
// of 5). 0%% -> 75-100%%. Skipped:
//   - buildWireGuardConfig (delegates to convertToVPNInterface +
//     InterfaceConfigGenerator -- needs domain-bridge wiring that
//     itself touches several adapter layers).
//   - sendCommandWithTimeout (waits on a real *AgentConnection
//     SendMessage; goroutine/timeout dance, not unit-testable
//     without a fake WebSocket).

import (
	"strings"
	"testing"
)

// ============================================================================
// extractInterfaceHooksFromConf -- pure parser
// ============================================================================

func TestExtractInterfaceHooksFromConf_EmptyReturnsNil(t *testing.T) {
	t.Parallel()
	// CONTRACT PIN: empty input returns nil (callers branch on this
	// to skip the hook-merge step entirely).
	if got := extractInterfaceHooksFromConf(""); got != nil {
		t.Errorf("empty input must return nil, got %+v", got)
	}
}

func TestExtractInterfaceHooksFromConf_NoHookLinesReturnsZeroValuedStruct(t *testing.T) {
	t.Parallel()
	// CONTRACT PIN: an otherwise-valid conf with no hook lines must
	// return a non-nil *interfaceHooks with all fields empty. Callers
	// distinguish 'no hooks emitted' (zero struct) from 'no input'
	// (nil) -- merging behaviour differs.
	conf := "[Interface]\nAddress = 10.0.0.1/24\nListenPort = 51820\n"
	got := extractInterfaceHooksFromConf(conf)
	if got == nil {
		t.Fatal("non-empty input must NOT return nil even without hooks")
	}
	if got.PreUp != "" || got.PostUp != "" || got.PreDown != "" || got.PostDown != "" {
		t.Errorf("all hooks should be empty, got %+v", got)
	}
}

func TestExtractInterfaceHooksFromConf_HarvestsAllFourHooks(t *testing.T) {
	t.Parallel()
	conf := `[Interface]
Address = 10.0.0.1/24
PreUp = echo pre-up
PostUp = iptables -A FORWARD -i %i -j ACCEPT
PreDown = echo pre-down
PostDown = iptables -D FORWARD -i %i -j ACCEPT
`
	got := extractInterfaceHooksFromConf(conf)
	if got.PreUp != "echo pre-up" {
		t.Errorf("PreUp = %q", got.PreUp)
	}
	if got.PostUp != "iptables -A FORWARD -i %i -j ACCEPT" {
		t.Errorf("PostUp = %q", got.PostUp)
	}
	if got.PreDown != "echo pre-down" {
		t.Errorf("PreDown = %q", got.PreDown)
	}
	if got.PostDown != "iptables -D FORWARD -i %i -j ACCEPT" {
		t.Errorf("PostDown = %q", got.PostDown)
	}
}

func TestExtractInterfaceHooksFromConf_MultipleSameHooksAreNewlineJoined(t *testing.T) {
	t.Parallel()
	// CONTRACT PIN: multiple PostUp lines (Role+Mode-generated configs
	// often have several) get joined with '\n' so the agent runs them
	// in order. A regression that overwrote earlier hooks would silently
	// strip iptables rules and leave the agent half-configured.
	conf := `[Interface]
PostUp = first-rule
PostUp = second-rule
PostUp = third-rule
`
	got := extractInterfaceHooksFromConf(conf)
	want := "first-rule\nsecond-rule\nthird-rule"
	if got.PostUp != want {
		t.Errorf("PostUp join failed:\ngot %q\nwant %q", got.PostUp, want)
	}
}

func TestExtractInterfaceHooksFromConf_IgnoresCommentsAndBlanks(t *testing.T) {
	t.Parallel()
	conf := `# header comment
[Interface]

# leading blank then comment
PostUp = real-rule

# another comment
`
	got := extractInterfaceHooksFromConf(conf)
	if got.PostUp != "real-rule" {
		t.Errorf("PostUp = %q want only the real-rule line", got.PostUp)
	}
}

func TestExtractInterfaceHooksFromConf_IgnoresLinesWithoutEquals(t *testing.T) {
	t.Parallel()
	// CONTRACT PIN: continuation lines (no `=`) are explicitly ignored
	// because wg-quick conf doesn't use them and emitting one back
	// would break the agent's parser.
	conf := `PostUp = real-rule
continuation line with no equals
PreUp = pre
`
	got := extractInterfaceHooksFromConf(conf)
	if got.PostUp != "real-rule" {
		t.Errorf("PostUp = %q", got.PostUp)
	}
	if got.PreUp != "pre" {
		t.Errorf("PreUp = %q", got.PreUp)
	}
}

func TestExtractInterfaceHooksFromConf_IgnoresUnknownKeys(t *testing.T) {
	t.Parallel()
	conf := `Address = 10.0.0.1/24
ListenPort = 51820
DNS = 1.1.1.1
PostUp = real-rule
PrivateKey = abc=
`
	got := extractInterfaceHooksFromConf(conf)
	// Only PostUp should be harvested; Address/ListenPort/DNS/PrivateKey
	// should NOT bleed into any hook field.
	if got.PostUp != "real-rule" {
		t.Errorf("PostUp = %q", got.PostUp)
	}
	if got.PreUp != "" || got.PreDown != "" || got.PostDown != "" {
		t.Errorf("non-hook keys leaked into hook fields: %+v", got)
	}
}

// ============================================================================
// GetAgentByID -- map-walk with read mutex
// ============================================================================

func TestGateway_GetAgentByID_FindsExisting(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{
		"connKey1": {ID: "agent-a"},
		"connKey2": {ID: "agent-b"},
		"connKey3": {ID: "agent-c"},
	}}
	got := g.GetAgentByID("agent-b")
	if got == nil || got.ID != "agent-b" {
		t.Errorf("got %+v, want agent-b", got)
	}
}

func TestGateway_GetAgentByID_MissingReturnsNil(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{
		"connKey1": {ID: "agent-a"},
	}}
	if got := g.GetAgentByID("unknown"); got != nil {
		t.Errorf("missing agent should return nil, got %+v", got)
	}
}

func TestGateway_GetAgentByID_EmptyMapReturnsNil(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	if got := g.GetAgentByID("anything"); got != nil {
		t.Errorf("empty map should return nil, got %+v", got)
	}
}

// CONTRACT PIN: the lookup walks values (not keys). Storing an agent
// under one map key and querying by AgentConnection.ID with a different
// value must still find it. This protects against the bug where the
// connection-key happens to differ from agent.ID (it sometimes does
// during re-registration handshakes).
func TestGateway_GetAgentByID_WalksByConnectionID(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{
		"connection-handle-xyz": {ID: "real-agent-id"},
	}}
	got := g.GetAgentByID("real-agent-id")
	if got == nil {
		t.Fatal("lookup should walk values by .ID, not map keys")
	}
	// Looking up by the map key (connection handle) MUST NOT match
	// because we're searching by AgentConnection.ID.
	if g.GetAgentByID("connection-handle-xyz") != nil {
		t.Error("lookup should NOT match the map key as an agent ID")
	}
}

// ============================================================================
// buildLegacyWireGuardConfig -- pure conf builder (fallback path)
// ============================================================================

func TestGateway_buildLegacyWireGuardConfig_MinimalShape(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := InterfaceCreateRequest{
		InterfaceName: "wg0",
		Address:       []string{"10.0.0.1/24"},
		ListenPort:    51820,
	}
	got := g.buildLegacyWireGuardConfig(req)
	if !strings.Contains(got, "[Interface]") {
		t.Error("missing [Interface] header")
	}
	if !strings.Contains(got, "Address = 10.0.0.1/24") {
		t.Error("missing Address line")
	}
	if !strings.Contains(got, "ListenPort = 51820") {
		t.Error("missing ListenPort line")
	}
	// Optional fields should NOT appear when zero-valued.
	if strings.Contains(got, "DNS =") {
		t.Error("DNS should not be emitted when not provided")
	}
	if strings.Contains(got, "MTU =") {
		t.Error("MTU should not be emitted when 0")
	}
}

func TestGateway_buildLegacyWireGuardConfig_AllOptionalFields(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	keepAlive := 25
	req := InterfaceCreateRequest{
		InterfaceName: "wg0",
		Address:       []string{"10.0.0.1/24", "fd00::1/64"},
		DNS:           []string{"1.1.1.1", "8.8.8.8"},
		MTU:           1420,
		ListenPort:    51820,
		PreUp:         "echo pre-up",
		PostUp:        "iptables -A FORWARD",
		PreDown:       "echo pre-down",
		PostDown:      "iptables -D FORWARD",
		Peers: []PeerCreateRequest{
			{
				PublicKey:           "PEER_PUBLIC_KEY",
				PresharedKey:        "PEER_PSK",
				AllowedIPs:          []string{"10.0.0.2/32", "fd00::2/128"},
				Endpoint:            "peer.example.com:51820",
				PersistentKeepalive: &keepAlive,
			},
		},
	}
	got := g.buildLegacyWireGuardConfig(req)

	// Multi-address join with ', '.
	if !strings.Contains(got, "Address = 10.0.0.1/24, fd00::1/64") {
		t.Error("multi-address join missing")
	}
	if !strings.Contains(got, "DNS = 1.1.1.1, 8.8.8.8") {
		t.Error("multi-DNS join missing")
	}
	if !strings.Contains(got, "MTU = 1420") {
		t.Error("MTU missing")
	}
	// All four hooks rendered.
	for _, line := range []string{
		"PreUp = echo pre-up",
		"PostUp = iptables -A FORWARD",
		"PreDown = echo pre-down",
		"PostDown = iptables -D FORWARD",
	} {
		if !strings.Contains(got, line) {
			t.Errorf("missing %q", line)
		}
	}
	// Peer section.
	if !strings.Contains(got, "[Peer]") {
		t.Error("missing [Peer] header")
	}
	if !strings.Contains(got, "PublicKey = PEER_PUBLIC_KEY") {
		t.Error("missing PublicKey")
	}
	if !strings.Contains(got, "PresharedKey = PEER_PSK") {
		t.Error("missing PresharedKey")
	}
	if !strings.Contains(got, "AllowedIPs = 10.0.0.2/32, fd00::2/128") {
		t.Error("missing AllowedIPs join")
	}
	if !strings.Contains(got, "Endpoint = peer.example.com:51820") {
		t.Error("missing Endpoint")
	}
	if !strings.Contains(got, "PersistentKeepalive = 25") {
		t.Error("missing PersistentKeepalive")
	}
}

// CONTRACT PIN: an empty PresharedKey on a peer MUST NOT emit the
// PresharedKey= line (writing 'PresharedKey = ' would crash wg-quick
// on bring-up, which would manifest as agent-side 'failed to parse
// preshared key' loops).
func TestGateway_buildLegacyWireGuardConfig_EmptyPresharedKeyOmitted(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := InterfaceCreateRequest{
		InterfaceName: "wg0",
		Address:       []string{"10.0.0.1/24"},
		ListenPort:    51820,
		Peers: []PeerCreateRequest{
			{PublicKey: "ABC=", AllowedIPs: []string{"10.0.0.2/32"}},
		},
	}
	got := g.buildLegacyWireGuardConfig(req)
	if strings.Contains(got, "PresharedKey") {
		t.Errorf("empty PresharedKey should NOT be emitted; got conf:\n%s", got)
	}
}

// CONTRACT PIN: zero or negative PersistentKeepalive is omitted (writing
// '0' would tell wg-quick to send keep-alives every 0 seconds, which is
// rejected and tears the tunnel down).
func TestGateway_buildLegacyWireGuardConfig_ZeroKeepaliveOmitted(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	zero := 0
	req := InterfaceCreateRequest{
		InterfaceName: "wg0",
		Address:       []string{"10.0.0.1/24"},
		ListenPort:    51820,
		Peers: []PeerCreateRequest{
			{PublicKey: "ABC=", AllowedIPs: []string{"10.0.0.2/32"}, PersistentKeepalive: &zero},
		},
	}
	got := g.buildLegacyWireGuardConfig(req)
	if strings.Contains(got, "PersistentKeepalive") {
		t.Errorf("zero PersistentKeepalive should NOT be emitted; got conf:\n%s", got)
	}
}

// CONTRACT PIN: when PersistentKeepalive is nil (not provided) we
// must NOT emit the line either.
func TestGateway_buildLegacyWireGuardConfig_NilKeepaliveOmitted(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := InterfaceCreateRequest{
		InterfaceName: "wg0",
		Address:       []string{"10.0.0.1/24"},
		ListenPort:    51820,
		Peers: []PeerCreateRequest{
			{PublicKey: "ABC=", AllowedIPs: []string{"10.0.0.2/32"}, PersistentKeepalive: nil},
		},
	}
	got := g.buildLegacyWireGuardConfig(req)
	if strings.Contains(got, "PersistentKeepalive") {
		t.Errorf("nil PersistentKeepalive should NOT be emitted; got conf:\n%s", got)
	}
}
