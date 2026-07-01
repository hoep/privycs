package main

import (
	"testing"
)

// ipsec_sa_monitor_test.go covers the PURE parse functions of the IPSec SA
// monitor: swanctl --list-sas parsing, VIP/remote-address extraction, IKE
// unique-ID extraction, and child-SA byte-counter parsing. Exec/timer/event
// functions (checkSAChanges, startIPSecSAMonitor, terminateIKESAByUniqueID,
// sendConnectedEvent, sendIPChangedEvent, sendDisconnectedEvent,
// collectAndSendIPSecMetricsFromOutput) are skipped — they shell out to
// swanctl or send WebSocket messages over a live agent and are not pure.

// ---------------------------------------------------------------------------
// parseIKEUniqueIDFromHeader
// ---------------------------------------------------------------------------

func TestSAMParseIKEUniqueIDFromHeader(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"simple", "ipsShield1: #469, ESTABLISHED, IKEv2, ...", "469"},
		{"four digits", "ipsShield1: #1041, ESTABLISHED, IKEv2", "1041"},
		{"single digit", "conn: #7, ESTABLISHED", "7"},
		{"no hash", "ipsShield1: no id here", ""},
		{"hash then non-digit", "conn: #abc, ESTABLISHED", ""},
		{"empty string", "", ""},
		{"hash at end no digits", "conn: #", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseIKEUniqueIDFromHeader(tt.in); got != tt.want {
				t.Errorf("parseIKEUniqueIDFromHeader(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// parseChildSABytesField
// ---------------------------------------------------------------------------

func TestSAMParseChildSABytesField(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		want   uint64
		wantOK bool
	}{
		{"typical", "in  c107b80f,    922 bytes,     6 packets,  4615s ago", 922, true},
		{"zero bytes", "in  00000000,    0 bytes,     0 packets", 0, true},
		{"large value", "in  deadbeef, 1234567 bytes", 1234567, true},
		{"no bytes literal", "in  c107b80f, 922 octets", 0, false},
		{"bytes but no number before it", "in  abc bytes", 0, false},
		{"empty", "", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseChildSABytesField(tt.in)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("parseChildSABytesField(%q) = (%d, %v), want (%d, %v)", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// extractVIPsFromBrackets / extractVIPFromBrackets
// ---------------------------------------------------------------------------

func TestSAMExtractVIPsFromBrackets(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		wantV4 string
		wantV6 string
	}{
		{
			name:   "ipv4 only with port bracket skipped",
			in:     "remote 'u@d' @ 203.0.113.5[4500] [10.100.126.2]",
			wantV4: "10.100.126.2",
			wantV6: "",
		},
		{
			name:   "dual stack single bracket group",
			in:     "remote 'u@d' @ 2a03::1[4500] [10.100.126.3 fd0a:647e::1]",
			wantV4: "10.100.126.3",
			wantV6: "fd0a:647e::1",
		},
		{
			name:   "dual stack separate bracket groups",
			in:     "remote 'u@d' @ 2a03::1[4500] [10.100.126.3] [fd0a:647e::1]",
			wantV4: "10.100.126.3",
			wantV6: "fd0a:647e::1",
		},
		{
			name:   "only port bracket - no vips",
			in:     "remote 'u@d' @ 203.0.113.5[4500]",
			wantV4: "",
			wantV6: "",
		},
		{
			name:   "no brackets at all",
			in:     "remote 'u@d' @ 203.0.113.5",
			wantV4: "",
			wantV6: "",
		},
		{
			name:   "ipv6 only vip",
			in:     "remote 'u@d' @ 2a03::1[4500] [fd0a:647e::5]",
			wantV4: "",
			wantV6: "fd0a:647e::5",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotV4, gotV6 := extractVIPsFromBrackets(tt.in)
			if gotV4 != tt.wantV4 || gotV6 != tt.wantV6 {
				t.Errorf("extractVIPsFromBrackets(%q) = (%q, %q), want (%q, %q)", tt.in, gotV4, gotV6, tt.wantV4, tt.wantV6)
			}
			// legacy wrapper must agree on ipv4
			if got := extractVIPFromBrackets(tt.in); got != tt.wantV4 {
				t.Errorf("extractVIPFromBrackets(%q) = %q, want %q", tt.in, got, tt.wantV4)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// extractRemoteAddressFromLine
// ---------------------------------------------------------------------------

func TestSAMExtractRemoteAddressFromLine(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "ipv6 with port bracket and vip",
			in:   "remote 'user@domain' @ 2001:db8:f604:8bff:1cb1:3dde:2a91:4e3a[4500] [10.100.126.2]",
			want: "2001:db8:f604:8bff:1cb1:3dde:2a91:4e3a",
		},
		{
			name: "ipv4 with port bracket",
			in:   "remote 'user@domain' @ 203.0.113.5[4500] [10.100.126.2]",
			want: "203.0.113.5",
		},
		{
			name: "no at marker",
			in:   "remote 'user@domain' 203.0.113.5",
			want: "",
		},
		{
			name: "at marker no bracket returns trimmed rest",
			in:   "remote 'user@domain' @ 203.0.113.5",
			want: "203.0.113.5",
		},
		{
			name: "percent-any address rejected",
			in:   "remote 'user@domain' @ %any[4500]",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractRemoteAddressFromLine(tt.in); got != tt.want {
				t.Errorf("extractRemoteAddressFromLine(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// extractVIPFromTrafficSelector
// ---------------------------------------------------------------------------

func TestSAMExtractVIPFromTrafficSelector(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"single /32", "10.100.126.1/32", "10.100.126.1"},
		{"multiple takes first", "10.100.126.1/32 10.100.126.2/32", "10.100.126.1"},
		{"subnet not single host rejected", "10.100.126.0/24", ""},
		{"no cidr suffix rejected", "10.100.126.1", ""},
		{"ipv6 /128 rejected (only /32 accepted)", "fd0a:647e::1/128", ""},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractVIPFromTrafficSelector(tt.in); got != tt.want {
				t.Errorf("extractVIPFromTrafficSelector(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// parseSAStates (the core swanctl --list-sas parser)
// ---------------------------------------------------------------------------

func TestSAMParseSAStatesEstablishedDualStack(t *testing.T) {
	m := &ipsecSAMonitor{}
	output := `ipsShield1: #469, ESTABLISHED, IKEv2, spi
  local  'ipsShield1.example' @ 2a01::1[4500]
  remote 'client-device@example' @ 2001:db8:f604::42[4500] [10.100.126.2 fd0a:6400:7e00::2]
  ipsShield1-child: #335, reqid 2, INSTALLED, TUNNEL, ESP:AES_GCM_16-256
    in  c107b80f,    922 bytes,     6 packets,  4615s ago
    out d2e3f4a5,    100 bytes,     2 packets
    local  0.0.0.0/0 ::/0
    remote 10.100.126.2/32 fd0a:6400:7e00::2/128
`
	states := m.parseSAStates(output)
	if len(states) != 1 {
		t.Fatalf("expected 1 SA, got %d: %+v", len(states), states)
	}
	key := "ipsShield1:client-device@example"
	sa, ok := states[key]
	if !ok {
		t.Fatalf("missing key %q; got keys %v", key, keysOf(states))
	}
	if sa.ConnectionName != "ipsShield1" {
		t.Errorf("ConnectionName = %q, want ipsShield1", sa.ConnectionName)
	}
	if sa.RemoteID != "client-device@example" {
		t.Errorf("RemoteID = %q", sa.RemoteID)
	}
	if sa.VirtualIP != "10.100.126.2" {
		t.Errorf("VirtualIP = %q, want 10.100.126.2", sa.VirtualIP)
	}
	if sa.VirtualIPv6 != "fd0a:6400:7e00::2" {
		t.Errorf("VirtualIPv6 = %q, want fd0a:6400:7e00::2", sa.VirtualIPv6)
	}
	if sa.RemoteAddress != "2001:db8:f604::42" {
		t.Errorf("RemoteAddress = %q", sa.RemoteAddress)
	}
	if sa.State != "ESTABLISHED" {
		t.Errorf("State = %q", sa.State)
	}
	if sa.IKEUniqueID != "469" {
		t.Errorf("IKEUniqueID = %q, want 469", sa.IKEUniqueID)
	}
	if sa.BytesIn != 922 {
		t.Errorf("BytesIn = %d, want 922 (only inbound, not outbound)", sa.BytesIn)
	}
}

func TestSAMParseSAStatesVIPFromChildSelectorWhenNoBracket(t *testing.T) {
	// No bracket VIP on the remote line — must fall back to the child SA
	// "remote" traffic selector.
	m := &ipsecSAMonitor{}
	output := `ipsShield1: #500, ESTABLISHED, IKEv2
  remote 'client@example' @ 203.0.113.9[4500]
  ipsShield1-child: #1, reqid 1, INSTALLED, TUNNEL
    in  abc,    50 bytes,     1 packets
    remote 10.100.126.7/32
`
	states := m.parseSAStates(output)
	sa, ok := states["ipsShield1:client@example"]
	if !ok {
		t.Fatalf("missing SA; keys=%v", keysOf(states))
	}
	if sa.VirtualIP != "10.100.126.7" {
		t.Errorf("VirtualIP = %q, want 10.100.126.7 (from child selector)", sa.VirtualIP)
	}
	if sa.RemoteAddress != "203.0.113.9" {
		t.Errorf("RemoteAddress = %q, want 203.0.113.9", sa.RemoteAddress)
	}
	if sa.BytesIn != 50 {
		t.Errorf("BytesIn = %d, want 50", sa.BytesIn)
	}
}

func TestSAMParseSAStatesMultipleConnections(t *testing.T) {
	m := &ipsecSAMonitor{}
	output := `connA: #1, ESTABLISHED, IKEv2
  remote 'a@x' @ 203.0.113.1[4500] [10.100.126.1]
  connA-child: #1, INSTALLED, TUNNEL
    in  aa,    10 bytes,     1 packets
    remote 10.100.126.1/32
connB: #2, ESTABLISHED, IKEv2
  remote 'b@x' @ 203.0.113.2[4500] [10.100.126.2]
  connB-child: #2, INSTALLED, TUNNEL
    in  bb,    20 bytes,     1 packets
    remote 10.100.126.2/32
`
	states := m.parseSAStates(output)
	if len(states) != 2 {
		t.Fatalf("expected 2 SAs, got %d: keys=%v", len(states), keysOf(states))
	}
	if states["connA:a@x"].VirtualIP != "10.100.126.1" {
		t.Errorf("connA VIP = %q", states["connA:a@x"].VirtualIP)
	}
	if states["connB:b@x"].VirtualIP != "10.100.126.2" {
		t.Errorf("connB VIP = %q", states["connB:b@x"].VirtualIP)
	}
}

func TestSAMParseSAStatesBytesSummedAcrossChildren(t *testing.T) {
	// Multi-child setup: inbound bytes must be summed across child SAs.
	m := &ipsecSAMonitor{}
	output := `conn: #1, ESTABLISHED, IKEv2
  remote 'c@x' @ 203.0.113.1[4500] [10.100.126.5]
  conn-child: #1, INSTALLED, TUNNEL
    in  aa,    100 bytes,     1 packets
    remote 10.100.126.5/32
  conn-child2: #2, INSTALLED, TUNNEL
    in  bb,    250 bytes,     2 packets
    remote 10.100.126.5/32
`
	states := m.parseSAStates(output)
	sa, ok := states["conn:c@x"]
	if !ok {
		t.Fatalf("missing SA; keys=%v", keysOf(states))
	}
	if sa.BytesIn != 350 {
		t.Errorf("BytesIn = %d, want 350 (100+250 summed across children)", sa.BytesIn)
	}
}

func TestSAMParseSAStatesNonEstablishedIgnored(t *testing.T) {
	// A CONNECTING (not ESTABLISHED) SA is not emitted by the parser, which
	// only saves blocks whose header contains "ESTABLISHED".
	m := &ipsecSAMonitor{}
	output := `conn: #1, CONNECTING, IKEv2
  remote 'c@x' @ 203.0.113.1[4500] [10.100.126.5]
  conn-child: #1, INSTALLING, TUNNEL
    remote 10.100.126.5/32
`
	states := m.parseSAStates(output)
	if len(states) != 0 {
		t.Errorf("expected 0 SAs for CONNECTING state, got %d: keys=%v", len(states), keysOf(states))
	}
}

func TestSAMParseSAStatesNoVIPDropped(t *testing.T) {
	// ESTABLISHED but no VIP anywhere -> parser requires currentVIP != "" to
	// save, so the block is dropped.
	m := &ipsecSAMonitor{}
	output := `conn: #1, ESTABLISHED, IKEv2
  remote 'c@x' @ 203.0.113.1[4500]
  conn-child: #1, INSTALLED, TUNNEL
    remote 0.0.0.0/0
`
	states := m.parseSAStates(output)
	if len(states) != 0 {
		t.Errorf("expected 0 SAs when no VIP present, got %d: keys=%v", len(states), keysOf(states))
	}
}

func TestSAMParseSAStatesDedupLowerVIPWins(t *testing.T) {
	// Same connection+identity appears twice (e.g. iOS over both IPv4 and IPv6
	// transport). Dedup keeps the lower VIP for deterministic tie-breaking.
	m := &ipsecSAMonitor{}
	output := `conn: #1, ESTABLISHED, IKEv2
  remote 'dup@x' @ 203.0.113.1[4500] [10.100.126.9]
  conn-child: #1, INSTALLED, TUNNEL
    in  aa,    10 bytes,     1 packets
    remote 10.100.126.9/32
conn: #2, ESTABLISHED, IKEv2
  remote 'dup@x' @ 203.0.113.2[4500] [10.100.126.3]
  conn-child: #2, INSTALLED, TUNNEL
    in  bb,    20 bytes,     1 packets
    remote 10.100.126.3/32
`
	states := m.parseSAStates(output)
	if len(states) != 1 {
		t.Fatalf("expected 1 deduped SA, got %d: keys=%v", len(states), keysOf(states))
	}
	sa := states["conn:dup@x"]
	if sa.VirtualIP != "10.100.126.3" {
		t.Errorf("VirtualIP = %q, want 10.100.126.3 (lower VIP wins)", sa.VirtualIP)
	}
}

func TestSAMParseSAStatesEmptyAndGarbage(t *testing.T) {
	m := &ipsecSAMonitor{}
	for _, in := range []string{"", "\n\n", "no connections.\n", "   \n  garbage line\n"} {
		if states := m.parseSAStates(in); len(states) != 0 {
			t.Errorf("parseSAStates(%q) = %d SAs, want 0", in, len(states))
		}
	}
}

func TestSAMParseSAStatesKeyFallsBackToVIPWhenNoRemoteID(t *testing.T) {
	// No quoted remote identity -> key uses VIP instead of remote ID.
	m := &ipsecSAMonitor{}
	output := `conn: #1, ESTABLISHED, IKEv2
  remote @ 203.0.113.1[4500] [10.100.126.4]
  conn-child: #1, INSTALLED, TUNNEL
    in  aa,    10 bytes,     1 packets
    remote 10.100.126.4/32
`
	states := m.parseSAStates(output)
	sa, ok := states["conn:10.100.126.4"]
	if !ok {
		t.Fatalf("expected key fallback to VIP; keys=%v", keysOf(states))
	}
	if sa.RemoteID != "" {
		t.Errorf("RemoteID = %q, want empty", sa.RemoteID)
	}
}

// keysOf is a small test helper for clearer failure messages.
func keysOf(m map[string]*ipsecSAState) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
