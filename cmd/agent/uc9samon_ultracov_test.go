package main

import (
	"os/exec"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/ipsec_sa_monitor.go
//
// Strategy: exercise the PURE parsing/extraction helpers directly (cheap,
// deterministic coverage), the full parseSAStates state machine over several
// realistic swanctl --list-sas layouts, the exec-backed
// terminateIKESAByUniqueID via an execCommand swap, and the send* event
// methods against a WebSocketAgent whose prioritySendCh is a plain buffered
// channel (no live WebSocket loop required).
//
// NEVER t.Parallel() here: execCommand is a process-global var. Every swap is
// restored via t.Cleanup. No Start()/goroutine/ticker is touched — only the
// direct worker methods — so `go test -race` stays clean.
// ============================================================================

// uc9SaMonSwapExec swaps the package-level execCommand var and restores it.
func uc9SaMonSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc9SaMonAgent builds a WebSocketAgent with a buffered priority channel so
// send* methods succeed without a real connection.
func uc9SaMonAgent() *WebSocketAgent {
	return &WebSocketAgent{prioritySendCh: make(chan []byte, 16)}
}

// ---------------------------------------------------------------------------
// parseIKEUniqueIDFromHeader
// ---------------------------------------------------------------------------

func TestUc9SaMonParseIKEUniqueIDFromHeader(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"ipsShield1: #469, ESTABLISHED, IKEv2, ...", "469"},
		{"ipsShield1: #1041, ESTABLISHED", "1041"},
		{"#7", "7"},
		{"no hash at all", ""},
		{"trailing #", ""},             // hash present but no digits
		{"#abc def", ""},               // non-numeric right after hash
		{"conn: #0, ESTABLISHED", "0"}, // zero is a valid unique id
	}
	for _, c := range cases {
		if got := parseIKEUniqueIDFromHeader(c.in); got != c.want {
			t.Errorf("parseIKEUniqueIDFromHeader(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// ---------------------------------------------------------------------------
// parseChildSABytesField
// ---------------------------------------------------------------------------

func TestUc9SaMonParseChildSABytesField(t *testing.T) {
	cases := []struct {
		in     string
		want   uint64
		wantOK bool
	}{
		{"in  c107b80f,    922 bytes,     6 packets,  4615s ago", 922, true},
		{"in  ff,    0 bytes,  0 packets", 0, true},
		{"in  aa,    18446744073709551615 bytes", 18446744073709551615, true}, // max uint64
		{"no bytes marker here", 0, false},
		{" bytes with no digits", 0, false}, // idx>0 but no preceding digit
		{"", 0, false},
	}
	for _, c := range cases {
		got, ok := parseChildSABytesField(c.in)
		if ok != c.wantOK || (ok && got != c.want) {
			t.Errorf("parseChildSABytesField(%q) = (%d,%v), want (%d,%v)", c.in, got, ok, c.want, c.wantOK)
		}
	}
}

// ---------------------------------------------------------------------------
// extractVIPsFromBrackets / extractVIPFromBrackets
// ---------------------------------------------------------------------------

func TestUc9SaMonExtractVIPsFromBrackets(t *testing.T) {
	cases := []struct {
		name   string
		in     string
		wantV4 string
		wantV6 string
	}{
		{
			name:   "single group both families",
			in:     "remote 'u@d' @ 2a03::1[4500] [10.100.126.3 fd0a:647e::1]",
			wantV4: "10.100.126.3",
			wantV6: "fd0a:647e::1",
		},
		{
			name:   "port-only bracket skipped, v4 in second group",
			in:     "remote 'u@d' @ 203.0.113.5[4500] [10.100.126.2]",
			wantV4: "10.100.126.2",
			wantV6: "",
		},
		{
			name:   "separate bracket groups per family",
			in:     "@ x[4500] [10.0.0.9] [fd00::9]",
			wantV4: "10.0.0.9",
			wantV6: "fd00::9",
		},
		{
			name:   "no brackets at all",
			in:     "remote 'u@d' @ 203.0.113.5",
			wantV4: "",
			wantV6: "",
		},
		{
			name:   "empty bracket ignored",
			in:     "foo [] [10.1.2.3]",
			wantV4: "10.1.2.3",
			wantV6: "",
		},
		{
			name:   "unterminated bracket ignored",
			in:     "foo [10.1.2.3",
			wantV4: "",
			wantV6: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v4, v6 := extractVIPsFromBrackets(c.in)
			if v4 != c.wantV4 || v6 != c.wantV6 {
				t.Errorf("extractVIPsFromBrackets(%q) = (%q,%q), want (%q,%q)", c.in, v4, v6, c.wantV4, c.wantV6)
			}
			// Legacy wrapper must agree on the IPv4 result.
			if legacy := extractVIPFromBrackets(c.in); legacy != c.wantV4 {
				t.Errorf("extractVIPFromBrackets(%q) = %q, want %q", c.in, legacy, c.wantV4)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// extractRemoteAddressFromLine
// ---------------------------------------------------------------------------

func TestUc9SaMonExtractRemoteAddressFromLine(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"remote 'u@d' @ 2001:db8:f604:8bff:1cb1:3dde:2a91:4e3a[4500] [10.100.126.2]", "2001:db8:f604:8bff:1cb1:3dde:2a91:4e3a"},
		{"remote 'u@d' @ 203.0.113.5[4500] [10.100.126.2]", "203.0.113.5"},
		{"remote 'u@d' @ 203.0.113.5", "203.0.113.5"}, // no bracket, trailing addr
		{"remote 'u@d' @ %any[4500]", ""},             // %any => empty
		{"no at marker", ""},
		{"@ ", ""}, // marker but nothing after
	}
	for _, c := range cases {
		if got := extractRemoteAddressFromLine(c.in); got != c.want {
			t.Errorf("extractRemoteAddressFromLine(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// ---------------------------------------------------------------------------
// extractVIPFromTrafficSelector
// ---------------------------------------------------------------------------

func TestUc9SaMonExtractVIPFromTrafficSelector(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"10.100.126.1/32", "10.100.126.1"},
		{"10.100.126.1/32 10.100.126.2/32", "10.100.126.1"}, // first entry
		{"10.100.126.0/24", ""},                             // subnet, not /32
		{"10.100.126.1", ""},                                // no CIDR suffix
		{"", ""},
		{"   ", ""},
	}
	for _, c := range cases {
		if got := extractVIPFromTrafficSelector(c.in); got != c.want {
			t.Errorf("extractVIPFromTrafficSelector(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// ---------------------------------------------------------------------------
// parseSAStates — full state machine
// ---------------------------------------------------------------------------

func TestUc9SaMonParseSAStatesBracketVIP(t *testing.T) {
	m := &ipsecSAMonitor{}
	output := `ipsShield1: #750, ESTABLISHED, IKEv2, spi_x
  local  'ipsShield1.siteA.example.com' @ 2a01:1[500]
  remote 'client-iphone@example.com' @ 2001:db8::1[4500] [10.100.126.2 fd0a:6400:7e00::2]
  ipsShield1-child: #335, reqid 2, INSTALLED, TUNNEL, ESP:AES_GCM_16-256
    in  c107b80f,    922 bytes,     6 packets,  4615s ago
    out d1e2,   100 bytes,     2 packets
    local  0.0.0.0/0
    remote 10.100.126.2/32
`
	states := m.parseSAStates(output)
	key := "ipsShield1:client-iphone@example.com"
	sa, ok := states[key]
	if !ok {
		t.Fatalf("expected key %q in %v", key, states)
	}
	if sa.VirtualIP != "10.100.126.2" {
		t.Errorf("VirtualIP = %q, want 10.100.126.2", sa.VirtualIP)
	}
	if sa.VirtualIPv6 != "fd0a:6400:7e00::2" {
		t.Errorf("VirtualIPv6 = %q, want fd0a:6400:7e00::2", sa.VirtualIPv6)
	}
	if sa.RemoteAddress != "2001:db8::1" {
		t.Errorf("RemoteAddress = %q, want 2001:db8::1", sa.RemoteAddress)
	}
	if sa.IKEUniqueID != "750" {
		t.Errorf("IKEUniqueID = %q, want 750", sa.IKEUniqueID)
	}
	if sa.BytesIn != 922 {
		t.Errorf("BytesIn = %d, want 922 (out line must not count)", sa.BytesIn)
	}
	if sa.State != "ESTABLISHED" {
		t.Errorf("State = %q, want ESTABLISHED", sa.State)
	}
}

func TestUc9SaMonParseSAStatesChildTrafficSelectorVIP(t *testing.T) {
	m := &ipsecSAMonitor{}
	// remote line has NO bracket VIP => VIP comes from child traffic selector.
	output := `ipsShield2: #10, ESTABLISHED, IKEv2
  remote 'user2@example.com' @ 203.0.113.5[4500]
  ipsShield2-child: #11, reqid 1, INSTALLED, TUNNEL
    in  ff,    500 bytes,  1 packets
    remote 10.100.126.5/32
`
	states := m.parseSAStates(output)
	key := "ipsShield2:user2@example.com"
	sa, ok := states[key]
	if !ok {
		t.Fatalf("expected key %q in %v", key, states)
	}
	if sa.VirtualIP != "10.100.126.5" {
		t.Errorf("VirtualIP = %q, want 10.100.126.5", sa.VirtualIP)
	}
	if sa.RemoteAddress != "203.0.113.5" {
		t.Errorf("RemoteAddress = %q, want 203.0.113.5", sa.RemoteAddress)
	}
	if sa.BytesIn != 500 {
		t.Errorf("BytesIn = %d, want 500", sa.BytesIn)
	}
}

func TestUc9SaMonParseSAStatesMultiChildBytesSummed(t *testing.T) {
	m := &ipsecSAMonitor{}
	output := `ipsShield3: #20, ESTABLISHED, IKEv2
  remote 'multi@example.com' @ 198.51.100.7[4500] [10.100.126.7]
  ipsShield3-child: #21, reqid 1, INSTALLED, TUNNEL
    in  aa,    100 bytes,  1 packets
  ipsShield3-child: #22, reqid 2, INSTALLED, TUNNEL
    in  bb,    250 bytes,  2 packets
`
	states := m.parseSAStates(output)
	sa, ok := states["ipsShield3:multi@example.com"]
	if !ok {
		t.Fatalf("missing state: %v", states)
	}
	if sa.BytesIn != 350 {
		t.Errorf("BytesIn = %d, want 350 (100+250 summed across child SAs)", sa.BytesIn)
	}
}

func TestUc9SaMonParseSAStatesDedupPrefersLowerVIP(t *testing.T) {
	m := &ipsecSAMonitor{}
	// Same connection + identity appears twice (dual-transport). Lower VIP wins.
	output := `ipsShield4: #30, ESTABLISHED, IKEv2
  remote 'dup@example.com' @ 203.0.113.9[4500] [10.100.126.9]
ipsShield4: #31, ESTABLISHED, IKEv2
  remote 'dup@example.com' @ 203.0.113.2[4500] [10.100.126.2]
`
	states := m.parseSAStates(output)
	sa, ok := states["ipsShield4:dup@example.com"]
	if !ok {
		t.Fatalf("missing state: %v", states)
	}
	if sa.VirtualIP != "10.100.126.2" {
		t.Errorf("VirtualIP = %q, want 10.100.126.2 (deterministic lower-VIP tie-break)", sa.VirtualIP)
	}
}

func TestUc9SaMonParseSAStatesEmptyAndNonEstablished(t *testing.T) {
	m := &ipsecSAMonitor{}
	if got := m.parseSAStates(""); len(got) != 0 {
		t.Errorf("empty input => %d states, want 0", len(got))
	}
	// CONNECTING (not ESTABLISHED) header is ignored; no VIP is captured.
	output := `ipsShield9: #99, CONNECTING, IKEv2
  remote 'pending@example.com' @ 203.0.113.1[4500] [10.100.126.1]
`
	if got := m.parseSAStates(output); len(got) != 0 {
		t.Errorf("non-ESTABLISHED input => %d states, want 0: %v", len(got), got)
	}
}

func TestUc9SaMonParseSAStatesNoRemoteIDKeyedByVIP(t *testing.T) {
	m := &ipsecSAMonitor{}
	// No quoted identity on the remote line => key falls back to conn:VIP.
	output := `ipsShield5: #40, ESTABLISHED, IKEv2
  remote  @ 203.0.113.11[4500] [10.100.126.11]
`
	states := m.parseSAStates(output)
	sa, ok := states["ipsShield5:10.100.126.11"]
	if !ok {
		t.Fatalf("expected key ipsShield5:10.100.126.11 in %v", states)
	}
	if sa.RemoteID != "" {
		t.Errorf("RemoteID = %q, want empty", sa.RemoteID)
	}
}

// ---------------------------------------------------------------------------
// terminateIKESAByUniqueID — exec-backed
// ---------------------------------------------------------------------------

func TestUc9SaMonTerminateIKESAByUniqueIDValidation(t *testing.T) {
	if err := terminateIKESAByUniqueID(""); err == nil {
		t.Error("empty uniqueID should error")
	}
	if err := terminateIKESAByUniqueID("12a"); err == nil {
		t.Error("non-numeric uniqueID should error")
	}
	if err := terminateIKESAByUniqueID("-5"); err == nil {
		t.Error("uniqueID with sign should error")
	}
}

func TestUc9SaMonTerminateIKESAByUniqueIDSuccess(t *testing.T) {
	uc9SaMonSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	})
	if err := terminateIKESAByUniqueID("469"); err != nil {
		t.Errorf("expected nil on exit0, got %v", err)
	}
}

func TestUc9SaMonTerminateIKESAByUniqueIDNoMatchingTreatedAsSuccess(t *testing.T) {
	uc9SaMonSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// Non-zero exit but the "already gone" message on stdout.
		return exec.Command("sh", "-c", "printf 'no matching SAs to terminate found'; exit 1")
	})
	if err := terminateIKESAByUniqueID("470"); err != nil {
		t.Errorf("no-matching-SAs must be treated as success, got %v", err)
	}
}

func TestUc9SaMonTerminateIKESAByUniqueIDRealFailure(t *testing.T) {
	uc9SaMonSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "printf 'daemon unreachable'; exit 1")
	})
	if err := terminateIKESAByUniqueID("471"); err == nil {
		t.Error("expected error when swanctl fails with an unexpected message")
	}
}

// ---------------------------------------------------------------------------
// send* event methods — enqueue onto a buffered channel
// ---------------------------------------------------------------------------

func TestUc9SaMonSendConnectedEvent(t *testing.T) {
	agent := uc9SaMonAgent()
	m := &ipsecSAMonitor{agent: agent}
	m.sendConnectedEvent(&ipsecSAState{
		ConnectionName: "ipsShield1",
		RemoteID:       "u@example.com",
		VirtualIP:      "10.100.126.2",
		VirtualIPv6:    "fd0a::2",
		RemoteAddress:  "203.0.113.5",
	})
	select {
	case data := <-agent.prioritySendCh:
		if len(data) == 0 {
			t.Error("empty message enqueued")
		}
	default:
		t.Error("expected a message on prioritySendCh")
	}
}

func TestUc9SaMonSendDisconnectedEvent(t *testing.T) {
	agent := uc9SaMonAgent()
	m := &ipsecSAMonitor{agent: agent}
	// No IPv6 branch exercised here.
	m.sendDisconnectedEvent(&ipsecSAState{
		ConnectionName: "ipsShield1",
		RemoteID:       "u@example.com",
		VirtualIP:      "10.100.126.2",
	})
	select {
	case <-agent.prioritySendCh:
	default:
		t.Error("expected a disconnected message on prioritySendCh")
	}
}

func TestUc9SaMonSendIPChangedEvent(t *testing.T) {
	agent := uc9SaMonAgent()
	m := &ipsecSAMonitor{agent: agent}
	m.sendIPChangedEvent(&ipsecSAState{
		ConnectionName: "ipsShield1",
		RemoteID:       "u@example.com",
		VirtualIP:      "10.100.126.2",
		VirtualIPv6:    "fd0a::2",
		RemoteAddress:  "203.0.113.5",
	}, "203.0.113.9")
	select {
	case <-agent.prioritySendCh:
	default:
		t.Error("expected an ip_changed message on prioritySendCh")
	}
}

// send* methods must not panic when the channel is full (sendMessage returns
// an error which is only logged).
func TestUc9SaMonSendEventChannelFull(t *testing.T) {
	agent := &WebSocketAgent{prioritySendCh: make(chan []byte)} // unbuffered, no reader
	m := &ipsecSAMonitor{agent: agent}
	m.sendConnectedEvent(&ipsecSAState{ConnectionName: "c", VirtualIP: "10.0.0.1"})
	m.sendDisconnectedEvent(&ipsecSAState{ConnectionName: "c", VirtualIP: "10.0.0.1"})
	m.sendIPChangedEvent(&ipsecSAState{ConnectionName: "c", VirtualIP: "10.0.0.1"}, "10.0.0.2")
}
