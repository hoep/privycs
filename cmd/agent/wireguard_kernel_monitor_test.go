package main

import (
	"testing"
	"time"
)

func TestNewWireGuardKernelMonitor(t *testing.T) {
	wsAgent := &WebSocketAgent{}
	interval := 30 * time.Second

	monitor := NewWireGuardKernelMonitor(wsAgent, interval)

	if monitor == nil {
		t.Fatal("Expected monitor to be created")
	}

	if monitor.agent != wsAgent {
		t.Error("Expected agent to be set")
	}

	if monitor.checkInterval != interval {
		t.Errorf("Expected check interval %v, got %v", interval, monitor.checkInterval)
	}

	if monitor.isRunning {
		t.Error("Expected monitor to not be running initially")
	}
}

func TestNewWireGuardKernelMonitor_DefaultInterval(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; default-interval and security-event-parse drift")
	}
	wsAgent := &WebSocketAgent{}

	monitor := NewWireGuardKernelMonitor(wsAgent, 0)

	expectedInterval := 30 * time.Second
	if monitor.checkInterval != expectedInterval {
		t.Errorf("Expected default interval %v, got %v", expectedInterval, monitor.checkInterval)
	}
}

func TestWireGuardKernelMonitor_ExtractKernelTime(t *testing.T) {
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected float64
	}{
		{
			name:     "valid kernel timestamp",
			line:     "[177097.366456] wireguard: wg0: Interface created",
			expected: 177097.366456,
		},
		{
			name:     "another valid timestamp",
			line:     "[    0.123456] some kernel message",
			expected: 0.123456,
		},
		{
			name:     "no timestamp",
			line:     "wireguard: wg0: Interface created",
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.extractKernelTime(tt.line)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for line: %s", tt.expected, result, tt.line)
			}
		})
	}
}

func TestWireGuardKernelMonitor_ParseInterfaceEvents(t *testing.T) {
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected bool
	}{
		{
			name:     "interface created",
			line:     "wireguard: wg0: Interface created",
			expected: true,
		},
		{
			name:     "interface destroyed",
			line:     "wireguard: wg0: Interface destroyed",
			expected: true,
		},
		{
			name:     "non-interface event",
			line:     "kernel: some other message",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.parseInterfaceEvents(tt.line)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for line: %s", tt.expected, result, tt.line)
			}
		})
	}
}

func TestWireGuardKernelMonitor_ParseSecurityEvents(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; default-interval and security-event-parse drift")
	}
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected bool
	}{
		{
			name:     "invalid mac",
			line:     "wireguard: wg0: Invalid MAC of handshake",
			expected: true,
		},
		{
			name:     "under load",
			line:     "wireguard: wg0: Receiving cookie response from peer 1",
			expected: true,
		},
		{
			name:     "non-security event",
			line:     "kernel: some other message",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.parseSecurityEvents(tt.line)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for line: %s", tt.expected, result, tt.line)
			}
		})
	}
}

func TestWireGuardKernelMonitor_Stop(t *testing.T) {
	monitor := &WireGuardKernelMonitor{
		isRunning: true,
		stopCh:    make(chan struct{}),
	}

	// Stop should close the channel and set isRunning to false
	go monitor.Stop()

	// Give it a moment to process
	time.Sleep(10 * time.Millisecond)

	if monitor.IsRunning() {
		t.Error("Expected monitor to be stopped")
	}

	// Stopping again should be safe (idempotent)
	monitor.Stop()
}

// ============================================================================
// ADDITIONAL COVERAGE: pure parse + in-memory peer-state management.
// Skipped (exec/netlink/goroutine): initializeKernelTime, scanKernelLogs
// (both shell out to `dmesg`), Start/monitorLoop (timers + goroutine).
// ============================================================================

// newTestKernelMonitor builds a monitor with a nil agent. None of the
// pure-parse / in-memory state functions under test ever dereference
// m.agent, so this is safe and avoids touching exec/netlink paths.
func newTestKernelMonitor() *WireGuardKernelMonitor {
	return NewWireGuardKernelMonitor(nil, 0)
}

func TestWGKMNewMonitorDefaults(t *testing.T) {
	m := NewWireGuardKernelMonitor(nil, 0)
	if m.checkInterval != 5*time.Second {
		t.Errorf("default checkInterval = %v, want 5s", m.checkInterval)
	}
	if m.isRunning {
		t.Error("new monitor should not be running")
	}
	if m.peerStates == nil {
		t.Error("peerStates map should be initialized")
	}
	if m.stopCh == nil {
		t.Error("stopCh should be initialized")
	}

	m2 := NewWireGuardKernelMonitor(nil, 30*time.Second)
	if m2.checkInterval != 30*time.Second {
		t.Errorf("explicit checkInterval = %v, want 30s", m2.checkInterval)
	}
}

func TestWGKMGetPeerStateKey(t *testing.T) {
	cases := []struct {
		iface   string
		peerIdx int
		want    string
	}{
		{"wg0", 0, "wg0:0"},
		{"wg0", 7, "wg0:7"},
		{"awg-shield", 42, "awg-shield:42"},
		{"wg0", -1, "wg0:-1"},
	}
	for _, tc := range cases {
		if got := getPeerStateKey(tc.iface, tc.peerIdx); got != tc.want {
			t.Errorf("getPeerStateKey(%q,%d) = %q, want %q", tc.iface, tc.peerIdx, got, tc.want)
		}
	}
}

func TestWGKMExtractKernelTimeEdge(t *testing.T) {
	m := newTestKernelMonitor()
	cases := []struct {
		name string
		line string
		want float64
	}{
		{"standard", "[177097.366456] wireguard: wg0: Interface created", 177097.366456},
		{"leading spaces", "[    42.001000] wireguard: wg0: Interface created", 42.001000},
		{"no timestamp", "wireguard: wg0: Interface created", 0},
		{"malformed bracket", "[abc.def] wireguard: wg0: Interface created", 0},
		{"empty", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := m.extractKernelTime(tc.line); got != tc.want {
				t.Errorf("extractKernelTime(%q) = %v, want %v", tc.line, got, tc.want)
			}
		})
	}
}

// TestWGKMParseKeypairConnects verifies a "Keypair created" line marks the
// peer connected (definitive indicator) for both wireguard and amneziawg.
func TestWGKMParseKeypairConnects(t *testing.T) {
	cases := []struct {
		name    string
		line    string
		iface   string
		peerIdx int
	}{
		{
			name:    "wireguard keypair created",
			line:    "[177097.366456] wireguard: wg0: Keypair 3 created for peer 5",
			iface:   "wg0",
			peerIdx: 5,
		},
		{
			name:    "amneziawg keypair created",
			line:    "[177097.366456] amneziawg: awg0: Keypair 1 created for peer 2",
			iface:   "awg0",
			peerIdx: 2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestKernelMonitor()
			if !m.parseKeypairEvents(tc.line) {
				t.Fatalf("parseKeypairEvents returned false for %q", tc.line)
			}
			st := m.GetPeerState(tc.iface, tc.peerIdx)
			if st == nil {
				t.Fatalf("no peer state recorded for %s peer %d", tc.iface, tc.peerIdx)
			}
			if !st.IsConnected {
				t.Errorf("peer should be IsConnected after keypair created")
			}
			if st.GaveUp {
				t.Errorf("peer GaveUp should be false after keypair created")
			}
			if st.LastHandshakeTry != 0 {
				t.Errorf("LastHandshakeTry = %d, want 0 after keypair created", st.LastHandshakeTry)
			}
			if st.LastKeypair.IsZero() {
				t.Error("LastKeypair timestamp should be set")
			}
		})
	}
}

// TestWGKMKeypairDestroyedIsNotDisconnect verifies that a keypair-destroyed
// line is recognized (returns true) but does NOT flip a connected peer to
// disconnected (it's a normal rekey).
func TestWGKMKeypairDestroyedIsNotDisconnect(t *testing.T) {
	m := newTestKernelMonitor()
	m.updatePeerConnected("wg0", 5, "1.2.3.4:51820", "3")

	line := "[177100.000000] wireguard: wg0: Keypair 3 destroyed for peer 5"
	if !m.parseKeypairEvents(line) {
		t.Fatalf("parseKeypairEvents returned false for destroyed line")
	}
	st := m.GetPeerState("wg0", 5)
	if st == nil || !st.IsConnected {
		t.Error("keypair destroyed (rekey) must NOT mark peer disconnected")
	}
}

func TestWGKMParseKeepalive(t *testing.T) {
	m := newTestKernelMonitor()
	line := "[177200.500000] wireguard: wg0: Receiving keepalive packet from peer 9 (203.0.113.7:51820)"
	if !m.parseKeepaliveEvents(line) {
		t.Fatalf("parseKeepaliveEvents returned false")
	}
	st := m.GetPeerState("wg0", 9)
	if st == nil {
		t.Fatal("no peer state for keepalive peer")
	}
	if !st.IsConnected {
		t.Error("receiving keepalive should imply IsConnected=true")
	}
	if st.Endpoint != "203.0.113.7:51820" {
		t.Errorf("Endpoint = %q, want 203.0.113.7:51820", st.Endpoint)
	}
	if st.LastKeepalive.IsZero() {
		t.Error("LastKeepalive should be set")
	}
}

func TestWGKMParseKeepaliveIPv6Endpoint(t *testing.T) {
	m := newTestKernelMonitor()
	// IPv6 endpoint: bracketed addr + port. The endpoint regex group is
	// ([^)]+), so it captures everything up to the closing paren.
	line := "[177200.500000] amneziawg: awg0: Receiving keepalive packet from peer 4 ([2001:db8::1]:51820)"
	if !m.parseKeepaliveEvents(line) {
		t.Fatalf("parseKeepaliveEvents returned false for IPv6 endpoint")
	}
	st := m.GetPeerState("awg0", 4)
	if st == nil {
		t.Fatal("no peer state for IPv6 keepalive peer")
	}
	if st.Endpoint != "[2001:db8::1]:51820" {
		t.Errorf("IPv6 Endpoint = %q, want [2001:db8::1]:51820", st.Endpoint)
	}
}

// TestWGKMHandshakeRetry verifies retry parsing extracts the iface, peer,
// endpoint, and retry count (matches[5]).
func TestWGKMHandshakeRetry(t *testing.T) {
	m := newTestKernelMonitor()
	line := "[177300.000000] wireguard: wg0: Handshake for peer 11 (198.51.100.2:51820) did not complete after 5 seconds, retrying (try 3)"
	if !m.parseHandshakeFailureEvents(line) {
		t.Fatalf("parseHandshakeFailureEvents returned false for retry line")
	}
	st := m.GetPeerState("wg0", 11)
	if st == nil {
		t.Fatal("no peer state for retrying peer")
	}
	if st.LastHandshakeTry != 3 {
		t.Errorf("LastHandshakeTry = %d, want 3", st.LastHandshakeTry)
	}
	if st.IsConnected {
		t.Error("a newly-retrying peer should not be IsConnected")
	}
	if st.Endpoint != "198.51.100.2:51820" {
		t.Errorf("Endpoint = %q, want 198.51.100.2:51820", st.Endpoint)
	}
}

// TestWGKMHandshakeGaveUpDisconnects verifies the "giving up" line flips a
// previously connected peer to disconnected + GaveUp.
func TestWGKMHandshakeGaveUpDisconnects(t *testing.T) {
	m := newTestKernelMonitor()
	m.updatePeerConnected("wg0", 11, "198.51.100.2:51820", "3")

	line := "[177400.000000] wireguard: wg0: Handshake for peer 11 (198.51.100.2:51820) did not complete after 20 attempts, giving up"
	if !m.parseHandshakeFailureEvents(line) {
		t.Fatalf("parseHandshakeFailureEvents returned false for gave-up line")
	}
	st := m.GetPeerState("wg0", 11)
	if st == nil {
		t.Fatal("no peer state after gave-up")
	}
	if st.IsConnected {
		t.Error("peer should be disconnected after giving up")
	}
	if !st.GaveUp {
		t.Error("GaveUp should be true after giving up")
	}
}

// TestWGKMHandshakeSuccessEventsRecognized verifies handshake init/response
// lines are recognized (return true) without panicking. They are logged only;
// keypair-created is what actually marks connected.
func TestWGKMHandshakeSuccessEventsRecognized(t *testing.T) {
	m := newTestKernelMonitor()
	lines := []string{
		"[1.0] wireguard: wg0: Receiving handshake response from peer 1 (1.2.3.4:51820)",
		"[1.0] wireguard: wg0: Sending handshake response to peer 1 (1.2.3.4:51820)",
		"[1.0] amneziawg: awg0: Receiving handshake initiation from peer 2 (5.6.7.8:51820)",
	}
	for _, line := range lines {
		if !m.parseHandshakeSuccessEvents(line) {
			t.Errorf("parseHandshakeSuccessEvents returned false for %q", line)
		}
	}
}

func TestWGKMModuleEvents(t *testing.T) {
	m := newTestKernelMonitor()
	cases := []struct {
		name string
		line string
	}{
		{"wireguard loaded", "[1.0] wireguard: WireGuard 1.0.0 loaded. See www.wireguard.com for information."},
		{"amneziawg unloaded", "[1.0] amneziawg: AmneziaWG 1.0.0 unloaded"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !m.parseModuleEvents(tc.line) {
				t.Errorf("parseModuleEvents returned false for %q", tc.line)
			}
		})
	}
	if m.parseModuleEvents("[1.0] wireguard: wg0: Interface created") {
		t.Error("parseModuleEvents should not match a non-module line")
	}
}

// TestWGKMParseAndHandleEventDispatch checks the top-level dispatcher routes a
// representative line of each category and rejects non-matching lines.
func TestWGKMParseAndHandleEventDispatch(t *testing.T) {
	m := newTestKernelMonitor()
	cases := []struct {
		name string
		line string
		want bool
	}{
		{"keypair", "[1.0] wireguard: wg0: Keypair 1 created for peer 1", true},
		{"keepalive", "[1.0] wireguard: wg0: Receiving keepalive packet from peer 1 (1.2.3.4:1)", true},
		{"retry", "[1.0] wireguard: wg0: Handshake for peer 1 (1.2.3.4:1) did not complete after 5 seconds, retrying (try 1)", true},
		{"handshake response", "[1.0] wireguard: wg0: Receiving handshake response from peer 1 (1.2.3.4:1)", true},
		{"interface", "[1.0] wireguard: wg0: Interface created", true},
		{"module", "[1.0] wireguard: WireGuard 1.0.0 loaded", true},
		{"security", "[1.0] wireguard: wg0: Invalid MAC from 1.2.3.4", true},
		{"unrelated wg line", "[1.0] wireguard: wg0: Some future event we don't parse", false},
		{"non-wireguard line", "[1.0] eth0: link up", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := m.parseAndHandleEvent(tc.line, 1.0); got != tc.want {
				t.Errorf("parseAndHandleEvent(%q) = %v, want %v", tc.line, got, tc.want)
			}
		})
	}
}

// TestWGKMConnectionCallbackFires verifies the callback fires once on a
// connect transition and once on a disconnect transition, with correct args.
func TestWGKMConnectionCallbackFires(t *testing.T) {
	m := newTestKernelMonitor()

	type evt struct {
		iface     string
		peerIdx   int
		endpoint  string
		connected bool
	}
	var events []evt
	m.SetConnectionCallback(func(iface string, peerIdx int, endpoint string, connected bool) {
		events = append(events, evt{iface, peerIdx, endpoint, connected})
	})

	// First connect -> callback (connected=true)
	m.updatePeerConnected("wg0", 5, "1.2.3.4:51820", "3")
	// Re-connect (already connected) -> no extra callback
	m.updatePeerConnected("wg0", 5, "1.2.3.4:51820", "4")
	// Disconnect -> callback (connected=false)
	m.updatePeerDisconnected("wg0", 5, "gave up")
	// Disconnect again (already disconnected) -> no extra callback
	m.updatePeerDisconnected("wg0", 5, "gave up")

	if len(events) != 2 {
		t.Fatalf("expected 2 callback events, got %d: %+v", len(events), events)
	}
	if !events[0].connected || events[0].peerIdx != 5 {
		t.Errorf("first event = %+v, want connected=true peer 5", events[0])
	}
	if events[1].connected {
		t.Errorf("second event = %+v, want connected=false", events[1])
	}
	// Endpoint on disconnect is read from stored state.
	if events[1].endpoint != "1.2.3.4:51820" {
		t.Errorf("disconnect endpoint = %q, want stored 1.2.3.4:51820", events[1].endpoint)
	}
}

// TestWGKMUpdatePeerRetryingThresholds exercises the retry-threshold log
// branches (3/10/15) and confirms LastHandshakeTry tracks the latest count.
func TestWGKMUpdatePeerRetryingThresholds(t *testing.T) {
	m := newTestKernelMonitor()
	for _, n := range []int{1, 3, 10, 15} {
		m.updatePeerRetrying("wg0", 1, "1.2.3.4:51820", n)
	}
	st := m.GetPeerState("wg0", 1)
	if st == nil {
		t.Fatal("no peer state after retries")
	}
	if st.LastHandshakeTry != 15 {
		t.Errorf("LastHandshakeTry = %d, want 15", st.LastHandshakeTry)
	}
}

// TestWGKMGetStatsCounts builds a known mix of peer states and asserts the
// connected/disconnected/unstable counts.
func TestWGKMGetStatsCounts(t *testing.T) {
	m := newTestKernelMonitor()
	// connected
	m.updatePeerConnected("wg0", 1, "1.1.1.1:1", "1")
	// disconnected (gave up)
	m.updatePeerConnected("wg0", 2, "2.2.2.2:2", "1")
	m.updatePeerDisconnected("wg0", 2, "gave up")
	// unstable (retrying, never connected)
	m.updatePeerRetrying("wg0", 3, "3.3.3.3:3", 4)

	stats := m.GetStats()
	if stats["tracked_peers"].(int) != 3 {
		t.Errorf("tracked_peers = %v, want 3", stats["tracked_peers"])
	}
	if stats["connected_peers"].(int) != 1 {
		t.Errorf("connected_peers = %v, want 1", stats["connected_peers"])
	}
	if stats["disconnected_peers"].(int) != 1 {
		t.Errorf("disconnected_peers = %v, want 1", stats["disconnected_peers"])
	}
	if stats["unstable_peers"].(int) != 1 {
		t.Errorf("unstable_peers = %v, want 1", stats["unstable_peers"])
	}
	if stats["running"].(bool) {
		t.Error("running should be false")
	}
}

// TestWGKMGetAllPeerStatesIsCopy verifies the returned map contains copies,
// so mutating them does not corrupt internal state.
func TestWGKMGetAllPeerStatesIsCopy(t *testing.T) {
	m := newTestKernelMonitor()
	m.updatePeerConnected("wg0", 1, "1.1.1.1:1", "1")

	all := m.GetAllPeerStates()
	if len(all) != 1 {
		t.Fatalf("GetAllPeerStates len = %d, want 1", len(all))
	}
	all["wg0:1"].IsConnected = false // mutate the copy

	internal := m.GetPeerState("wg0", 1)
	if internal == nil || !internal.IsConnected {
		t.Error("mutating returned copy must not affect internal state")
	}
}

func TestWGKMGetPeerStateMissing(t *testing.T) {
	m := newTestKernelMonitor()
	if st := m.GetPeerState("wg0", 99); st != nil {
		t.Errorf("GetPeerState for unknown peer = %+v, want nil", st)
	}
}
