package main

import (
	"os/exec"
	"testing"
	"time"
)

// uc7OvpnMetricsSwapExec swaps the package-level execCommand var for the
// duration of a test, restoring it via t.Cleanup. Never call t.Parallel with
// this active (process-global var).
func uc7OvpnMetricsSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc7OvpnMetricsNewCollector builds a collector wired to a zero-value
// WebSocketAgent. SendMessage on such an agent returns an error early
// (authenticated == false) without panicking, so event/metric senders are
// safe to exercise directly.
func uc7OvpnMetricsNewCollector() *OpenVPNMetricsCollector {
	return NewOpenVPNMetricsCollector(&WebSocketAgent{})
}

func TestUc7OvpnMetricsExtractIPFromRealAddress(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"ipv4_port", "1.2.3.4:1194", "1.2.3.4"},
		{"udp_ipv4_port", "udp:1.2.3.4:1194", "1.2.3.4"},
		{"tcp_ipv4_port", "tcp:203.0.113.7:443", "203.0.113.7"},
		{"udp6_bracket", "udp6:[2001:db8::1]:1194", "2001:db8::1"},
		{"tcp6_bracket", "tcp6:[fe80::1]:500", "fe80::1"},
		{"plain_bracket", "[::1]:53", "::1"},
		{"bare_ipv4_no_port", "10.0.0.9", "10.0.0.9"},
		{"bracket_unterminated", "[2001:db8::1", "[2001:db8:"},
		{"hostname_port", "vpn.example.com:1194", "vpn.example.com"},
	}
	for _, tc := range cases {
		if got := extractIPFromRealAddress(tc.in); got != tc.want {
			t.Errorf("%s: extractIPFromRealAddress(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

func TestUc7OvpnMetricsNewAndInterval(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()
	if c == nil {
		t.Fatal("NewOpenVPNMetricsCollector returned nil")
	}
	if c.interfaces == nil {
		t.Fatal("interfaces map not initialized")
	}
	if got := c.getInterval(); got != 30*time.Second {
		t.Errorf("default interval = %v, want 30s", got)
	}

	// Changing the interval should push a restart signal onto the buffered channel.
	c.UpdateInterval(10 * time.Second)
	if got := c.getInterval(); got != 10*time.Second {
		t.Errorf("interval after update = %v, want 10s", got)
	}
	select {
	case <-c.restartCh:
		// expected: restart signalled
	default:
		t.Error("expected restart signal after interval change")
	}

	// Setting the same interval again must be a no-op (no restart signal).
	c.UpdateInterval(10 * time.Second)
	select {
	case <-c.restartCh:
		t.Error("unexpected restart signal for unchanged interval")
	default:
	}
}

func TestUc7OvpnMetricsAddRemoveInterface(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()

	c.AddInterface("tun0", 7505)
	c.mutex.RLock()
	st, ok := c.interfaces["tun0"]
	c.mutex.RUnlock()
	if !ok {
		t.Fatal("AddInterface did not register tun0")
	}
	if st.ManagementPort != 7505 || st.Name != "tun0" {
		t.Errorf("interface state = %+v, want Name=tun0 Port=7505", st)
	}
	if st.PreviousClients == nil {
		t.Error("PreviousClients not initialized")
	}

	c.RemoveInterface("tun0")
	c.mutex.RLock()
	_, ok = c.interfaces["tun0"]
	c.mutex.RUnlock()
	if ok {
		t.Error("RemoveInterface did not delete tun0")
	}
}

func TestUc7OvpnMetricsParseManagementPort(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()

	// Config with an explicit management directive -> parsed port.
	uc7OvpnMetricsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "port 1194\nmanagement 127.0.0.1 9999\nverb 3\n")
	})
	if got := c.parseManagementPort("/etc/openvpn/server/tun0.conf"); got != 9999 {
		t.Errorf("parseManagementPort = %d, want 9999", got)
	}

	// Config without a management line -> default 7505.
	uc7OvpnMetricsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "port 1194\nverb 3\n")
	})
	if got := c.parseManagementPort("/etc/openvpn/server/tun0.conf"); got != 7505 {
		t.Errorf("parseManagementPort (no directive) = %d, want 7505", got)
	}

	// Read failure (non-zero exit) -> default 7505.
	uc7OvpnMetricsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	})
	if got := c.parseManagementPort("/nonexistent.conf"); got != 7505 {
		t.Errorf("parseManagementPort (read error) = %d, want 7505", got)
	}
}

func TestUc7OvpnMetricsDetectClientEvents(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()
	iface := &OpenVPNInterfaceState{
		Name:            "tun0",
		ManagementPort:  7505,
		PreviousClients: make(map[string]*OpenVPNClientSnapshot),
	}
	c.mutex.Lock()
	c.interfaces["tun0"] = iface
	c.mutex.Unlock()

	// First cycle: two new clients connect.
	status1 := &OpenVPNStatus{Clients: []OpenVPNClientStatus{
		{CommonName: "alice", RealAddress: "1.2.3.4:1000", VirtualAddress: "10.8.0.2", ConnectedSince: 100},
		{CommonName: "bob", RealAddress: "5.6.7.8:2000", VirtualAddress: "10.8.0.3", ConnectedSince: 200},
	}}
	c.detectClientEvents(iface, status1)
	if len(iface.PreviousClients) != 2 {
		t.Fatalf("after cycle 1, PreviousClients = %d, want 2", len(iface.PreviousClients))
	}

	// Second cycle: bob disconnects, alice changes public IP, carol connects.
	status2 := &OpenVPNStatus{Clients: []OpenVPNClientStatus{
		{CommonName: "alice", RealAddress: "9.9.9.9:1000", VirtualAddress: "10.8.0.2", ConnectedSince: 100},
		{CommonName: "carol", RealAddress: "7.7.7.7:3000", VirtualAddress: "10.8.0.4", ConnectedSince: 300},
	}}
	c.detectClientEvents(iface, status2)
	if len(iface.PreviousClients) != 2 {
		t.Fatalf("after cycle 2, PreviousClients = %d, want 2", len(iface.PreviousClients))
	}
	if _, ok := iface.PreviousClients["alice"]; !ok {
		t.Error("alice missing from PreviousClients after cycle 2")
	}
	if _, ok := iface.PreviousClients["bob"]; ok {
		t.Error("bob should have been removed from PreviousClients")
	}
}

func TestUc7OvpnMetricsDetectClientEventsNilPrevious(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()
	// PreviousClients intentionally nil to exercise the nil-guard branch.
	iface := &OpenVPNInterfaceState{Name: "tun1", ManagementPort: 7506}
	status := &OpenVPNStatus{Clients: []OpenVPNClientStatus{
		{CommonName: "dave", RealAddress: "2.2.2.2:100", VirtualAddress: "10.8.0.9"},
	}}
	c.detectClientEvents(iface, status)
	if len(iface.PreviousClients) != 1 {
		t.Errorf("PreviousClients = %d, want 1", len(iface.PreviousClients))
	}
}

func TestUc7OvpnMetricsSendEvents(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()
	snap := &OpenVPNClientSnapshot{
		CommonName:     "eve",
		RealAddress:    "3.3.3.3:1194",
		VirtualAddress: "10.8.0.5",
		ConnectedSince: 42,
	}
	// These call agent.SendMessage which returns an error on the zero-value
	// agent; we only assert they do not panic.
	c.sendClientConnectEvent("tun0", snap)
	c.sendClientDisconnectEvent("tun0", snap)
	c.sendClientIPChangedEvent("tun0", snap, "4.4.4.4")
}

func TestUc7OvpnMetricsSendMetrics(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()
	// execCommand backs calculatePacketLossForInterface; return an error so it
	// yields an empty packet-loss map without touching real /proc data.
	uc7OvpnMetricsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	})
	status := &OpenVPNStatus{Clients: []OpenVPNClientStatus{
		{CommonName: "frank", RealAddress: "8.8.8.8:1194", VirtualAddress: "10.8.0.6", BytesReceived: 111, BytesSent: 222, LatencyMs: 12.5},
	}}
	load := &LoadStats{NumClients: 1, BytesIn: 111, BytesOut: 222}
	// Must not panic.
	c.sendMetrics("tun0", status, load)
}

func TestUc7OvpnMetricsSendMetricsWithPacketLoss(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()
	// Provide a synthetic /proc/net/dev line so the packet-loss branch that
	// populates the map (and the sendMetrics loop consuming it) is exercised.
	line := "tun0: 1000 500 0 0 0 0 0 0 2000 400 5 0 0 0 0 0\n"
	uc7OvpnMetricsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", line)
	})
	status := &OpenVPNStatus{Clients: []OpenVPNClientStatus{}}
	load := &LoadStats{NumClients: 0}
	c.sendMetrics("tun0", status, load)
}

func TestUc7OvpnMetricsDiscoverInterfaces(t *testing.T) {
	c := uc7OvpnMetricsNewCollector()
	// The config dir is a compile-time const pointing at /etc/openvpn/server.
	// On the test host it is typically absent, so Glob returns no matches and
	// discoverInterfaces exercises its top-level path without side effects.
	// Guard execCommand anyway so any stray match reports "inactive".
	uc7OvpnMetricsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "inactive")
	})
	c.discoverInterfaces()
}
