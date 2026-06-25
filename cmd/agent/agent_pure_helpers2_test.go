package main

import (
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

// This file adds unit tests for additional PURE functions in the agent
// package (package main). Every function exercised here is input -> output
// with no DB, HTTP, exec, file IO, goroutines, or global-state mutation that
// affects results. Helper and test-function names use the ph2 prefix to avoid
// collisions with the earlier agent_pure_helpers_test.go batch.

func ph2AssertString(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}

func ph2AssertBool(t *testing.T, name string, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func ph2AssertFloat(t *testing.T, name string, got, want float64) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestPh2IsVPNOrContainerInterface(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"wg0", true},
		{"awg1", true},
		{"tun0", true},
		{"tap5", true},
		{"xfrm1", true},
		{"ipsec0", true},
		{"veth-abc", true},
		{"ns-exit", true},
		{"v0-17483", true},
		{"docker0", true},
		{"br-1234", true},
		{"cni0", true},
		{"flannel.1", true},
		{"weave", true},
		{"cilium_host", true},
		{"calico", true},
		{"eth0", false},
		{"enp0s3", false},
		{"ens18", false},
		{"lo", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isVPNOrContainerInterface(c.name); got != c.want {
			t.Errorf("isVPNOrContainerInterface(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPh2ParseLatencyFromOutput(t *testing.T) {
	c := &WSMetricsCollector{}
	cases := []struct {
		name   string
		output string
		want   float64
	}{
		{"simple", "64 bytes from 10.0.0.1: icmp_seq=1 ttl=64 time=12.3 ms", 12.3},
		{"first match wins", "time=5.0 ms\ntime=99.0 ms", 5.0},
		{"integer", "time=7 ms", 7},
		{"no time field", "PING 10.0.0.1: 56 data bytes\nno response", 0},
		{"empty", "", 0},
		{"malformed value", "time=abc ms", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ph2AssertFloat(t, "parseLatencyFromOutput", c.parseLatencyFromOutput(tc.output), tc.want)
		})
	}
}

func TestPh2ParsePingLatency(t *testing.T) {
	cases := []struct {
		name     string
		output   string
		fallback float64
		want     float64
	}{
		{"decimal", "rtt 1 time=8.42 ms here", 0, 8.42},
		{"integer", "time=15 next", 0, 15},
		{"stops at space", "time=3.7 ms extra=9", 0, 3.7},
		{"no match returns fallback", "no timing info", -1, -1},
		{"empty returns fallback", "", 42, 42},
		{"first valid line", "time=1.0\ntime=2.0", 0, 1.0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ph2AssertFloat(t, "parsePingLatency", parsePingLatency(tc.output, tc.fallback), tc.want)
		})
	}
}

func TestPh2FormatNamespace(t *testing.T) {
	ph2AssertString(t, "formatNamespace empty", formatNamespace(""), "ns-")
	ph2AssertString(t, "formatNamespace name", formatNamespace("AT-VIE-001"), "ns-AT-VIE-001")
}

func TestPh2PublicIPDetectorValidation(t *testing.T) {
	d := NewPublicIPDetector()
	if d == nil {
		t.Fatal("NewPublicIPDetector returned nil")
	}
	if len(d.ipv4Services) == 0 || len(d.ipv6Services) == 0 {
		t.Fatal("NewPublicIPDetector should populate service lists")
	}

	v4 := []struct {
		ip   string
		want bool
	}{
		{"1.2.3.4", true},
		{"255.255.255.255", true},
		{"::1", false},
		{"2001:db8::1", false},
		{"not-an-ip", false},
		{"", false},
	}
	for _, c := range v4 {
		ph2AssertBool(t, "isValidIPv4("+c.ip+")", d.isValidIPv4(c.ip), c.want)
	}

	v6 := []struct {
		ip   string
		want bool
	}{
		{"::1", true},
		{"2001:db8::1", true},
		{"fe80::1", true},
		{"1.2.3.4", false},
		{"garbage", false},
		{"", false},
	}
	for _, c := range v6 {
		ph2AssertBool(t, "isValidIPv6("+c.ip+")", d.isValidIPv6(c.ip), c.want)
	}
}

func TestPh2IsIPAddress(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"10.0.0.1", true},
		{"192.168.1.255", true},
		{"1.2.3", false},       // too few octets
		{"1.2.3.4.5", false},   // too many octets
		{"a.b.c.d", false},     // non-numeric
		{"10..0.1", false},     // empty octet
		{"2001:db8::1", false}, // IPv6 not matched by this simple check
		{"", false},
	}
	for _, c := range cases {
		ph2AssertBool(t, "isIPAddress("+c.in+")", isIPAddress(c.in), c.want)
	}
}

func TestPh2ExtractEndpointIPFromConfig(t *testing.T) {
	cases := []struct {
		name   string
		config string
		want   string
	}{
		{
			name:   "ip endpoint",
			config: "[Peer]\nEndpoint = 203.0.113.5:51820\n",
			want:   "203.0.113.5",
		},
		{
			name:   "hostname endpoint not persisted",
			config: "[Peer]\nEndpoint = vpn.example.com:51820\n",
			want:   "",
		},
		{
			name:   "no endpoint",
			config: "[Interface]\nPrivateKey = abc\n",
			want:   "",
		},
		{
			name:   "endpoint with spaces around equals",
			config: "Endpoint =   198.51.100.7:1234\n",
			want:   "198.51.100.7",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ph2AssertString(t, "extractEndpointIPFromConfig", extractEndpointIPFromConfig(tc.config), tc.want)
		})
	}
}

func TestPh2ParseDNSBlocklistSources(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"single", "stevenblack", []string{"stevenblack"}},
		{"multiple", "a,b,c", []string{"a", "b", "c"}},
		{"trims whitespace", " a , b ", []string{"a", "b"}},
		{"dedupes", "a,a,b,b", []string{"a", "b"}},
		{"skips empty fields", "a,,b,", []string{"a", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseDNSBlocklistSources(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("parseDNSBlocklistSources(%q) = %v, want %v", tc.in, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("index %d: got %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestPh2ParseFloat(t *testing.T) {
	got, err := parseFloat("3.14")
	if err != nil {
		t.Fatalf("parseFloat(3.14) error: %v", err)
	}
	ph2AssertFloat(t, "parseFloat", got, 3.14)

	got2, err := parseFloat("42")
	if err != nil {
		t.Fatalf("parseFloat(42) error: %v", err)
	}
	ph2AssertFloat(t, "parseFloat int", got2, 42)

	if _, err := parseFloat("not-a-number"); err == nil {
		t.Error("parseFloat(not-a-number) expected error, got nil")
	}
}

func TestPh2CalculateConfigHash(t *testing.T) {
	// Deterministic: same input -> same hash, length 64 hex chars.
	h1 := CalculateConfigHash("hello world")
	h2 := CalculateConfigHash("hello world")
	if h1 != h2 {
		t.Errorf("CalculateConfigHash not deterministic: %q vs %q", h1, h2)
	}
	if len(h1) != 64 {
		t.Errorf("CalculateConfigHash length = %d, want 64", len(h1))
	}
	// Known SHA-256 of empty string.
	if got := CalculateConfigHash(""); got != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Errorf("CalculateConfigHash(\"\") = %q, unexpected", got)
	}
	// Different input -> different hash.
	if CalculateConfigHash("a") == CalculateConfigHash("b") {
		t.Error("CalculateConfigHash collision for distinct inputs")
	}
}

func ph2SampleLog(msg string) logger.StructuredLog {
	return logger.StructuredLog{Level: "info", Component: "test", Message: msg}
}

func TestPh2LogRingBufferBasic(t *testing.T) {
	rb := NewLogRingBuffer(3)
	if rb.Count() != 0 {
		t.Fatalf("new buffer Count = %d, want 0", rb.Count())
	}
	if rb.IsFull() {
		t.Fatal("new buffer should not be full")
	}
	if rb.DrainAll() != nil {
		t.Fatal("DrainAll on empty buffer should be nil")
	}

	rb.Add(ph2SampleLog("a"))
	rb.Add(ph2SampleLog("b"))
	if rb.Count() != 2 {
		t.Fatalf("Count = %d, want 2", rb.Count())
	}
	if rb.IsFull() {
		t.Fatal("buffer with 2/3 should not be full")
	}

	rb.Add(ph2SampleLog("c"))
	if !rb.IsFull() {
		t.Fatal("buffer with 3/3 should be full")
	}

	drained := rb.DrainAll()
	if len(drained) != 3 {
		t.Fatalf("drained %d logs, want 3", len(drained))
	}
	if drained[0].Message != "a" || drained[1].Message != "b" || drained[2].Message != "c" {
		t.Errorf("FIFO order wrong: %q %q %q", drained[0].Message, drained[1].Message, drained[2].Message)
	}
	// After drain the buffer is reset.
	if rb.Count() != 0 || rb.IsFull() {
		t.Errorf("after DrainAll: Count=%d IsFull=%v, want 0/false", rb.Count(), rb.IsFull())
	}
}

func TestPh2LogRingBufferWrapAround(t *testing.T) {
	rb := NewLogRingBuffer(2)
	rb.Add(ph2SampleLog("1"))
	rb.Add(ph2SampleLog("2"))
	// Overflow: oldest ("1") is evicted, FIFO advances read position.
	rb.Add(ph2SampleLog("3"))
	if rb.Count() != 2 {
		t.Fatalf("Count after overflow = %d, want 2", rb.Count())
	}
	drained := rb.DrainAll()
	if len(drained) != 2 {
		t.Fatalf("drained %d, want 2", len(drained))
	}
	if drained[0].Message != "2" || drained[1].Message != "3" {
		t.Errorf("wrap-around FIFO wrong: got %q,%q want 2,3", drained[0].Message, drained[1].Message)
	}
}

func TestPh2GetBufferedCount(t *testing.T) {
	// Build the batcher directly with a local buffer; no wsAgent so the
	// flush path is never reached for this pure read.
	b := &AgentLogBatcher{localBuffer: NewLogRingBuffer(5)}
	if b.GetBufferedCount() != 0 {
		t.Fatalf("GetBufferedCount = %d, want 0", b.GetBufferedCount())
	}
	b.localBuffer.Add(ph2SampleLog("x"))
	b.localBuffer.Add(ph2SampleLog("y"))
	if b.GetBufferedCount() != 2 {
		t.Errorf("GetBufferedCount = %d, want 2", b.GetBufferedCount())
	}
}

func TestPh2AddLogNoFlush(t *testing.T) {
	// Large batch size so flushLocked is never triggered: pure append path.
	b := &AgentLogBatcher{batchSize: 1000, localBuffer: NewLogRingBuffer(10)}
	b.AddLog(ph2SampleLog("one"))
	b.AddLog(ph2SampleLog("two"))
	if len(b.logs) != 2 {
		t.Errorf("AddLog buffered %d logs, want 2", len(b.logs))
	}
}

func ph2NewAgent() *WebSocketAgent { return &WebSocketAgent{} }

func TestPh2IsRelevantNetwork(t *testing.T) {
	w := ph2NewAgent()
	cases := []struct {
		cidr string
		want bool
	}{
		{"0.0.0.0/0", false},
		{"::/0", false},
		{"10.0.0.5/32", false},
		{"fd00::1/128", false},
		{"127.0.0.0/8", false},
		{"::1/128", false},
		{"169.254.0.0/16", false},
		{"fe80::/10", false},
		{"224.0.0.0/4", false},
		{"ff00::/8", false},
		{"10.0.0.0/8", true},
		{"192.168.1.0/24", true},
	}
	for _, c := range cases {
		ph2AssertBool(t, "isRelevantNetwork("+c.cidr+")", w.isRelevantNetwork(c.cidr), c.want)
	}
}

func TestPh2GenerateNetworkName(t *testing.T) {
	w := ph2NewAgent()
	cases := []struct {
		cidr  string
		iface string
		want  string
	}{
		{"10.0.0.0/8", "wg0", "WireGuard_wg0_10.0.0.0_8"},
		{"10.0.0.0/8", "tun0", "VPN_tun0_10.0.0.0_8"},
		{"172.17.0.0/16", "docker0", "Container_docker0_172.17.0.0_16"},
		{"192.168.1.0/24", "eth0", "LAN_eth0_192.168.1.0_24"},
		{"192.168.1.0/24", "mystery0", "Network_mystery0_192.168.1.0_24"},
		{"10.5.0.0/16", "", "Private_10_Network_10.5.0.0_16"},
		{"172.20.0.0/16", "", "Private_172_Network_172.20.0.0_16"},
		{"192.168.0.0/16", "", "Private_192_Network_192.168.0.0_16"},
		{"8.8.8.0/24", "", "Network_8.8.8.0_24"},
	}
	for _, c := range cases {
		ph2AssertString(t, "generateNetworkName", w.generateNetworkName(c.cidr, c.iface), c.want)
	}
}

func TestPh2DetectNetworkType(t *testing.T) {
	w := ph2NewAgent()
	cases := []struct {
		cidr  string
		iface string
		want  string
	}{
		{"10.0.0.0/8", "wg0", "vpn_subnet"},
		{"10.0.0.0/8", "tun0", "vpn_subnet"},
		{"10.0.0.0/8", "xfrm1", "vpn_subnet"},
		{"172.17.0.0/16", "docker0", "datacenter"},
		{"192.168.1.0/24", "eth0", "office"},
		{"192.168.1.0/24", "", "office"},
		{"10.0.0.0/8", "", "office"},
		{"fd00::/64", "", "office"},
		{"8.8.8.0/24", "", "other"},
	}
	for _, c := range cases {
		ph2AssertString(t, "detectNetworkType", w.detectNetworkType(c.cidr, c.iface), c.want)
	}
}

func TestPh2ExtractNetworksFromRoutes(t *testing.T) {
	w := ph2NewAgent()

	// Mixed input: a default route (filtered), a veth route (filtered), a
	// duplicate CIDR (deduped), and two real networks.
	routes := []RouteEntry{
		{DestinationCIDR: "0.0.0.0/0", Interface: "eth0", Gateway: "192.168.1.1"},
		{DestinationCIDR: "10.0.0.0/24", Interface: "v0-17483", Gateway: ""},
		{DestinationCIDR: "192.168.10.0/24", Interface: "eth0", Gateway: "192.168.10.1", Metric: 100},
		{DestinationCIDR: "192.168.10.0/24", Interface: "eth0", Gateway: "192.168.10.1"}, // dup
		{DestinationCIDR: "10.10.0.0/16", Interface: "wg0", Gateway: ""},
	}

	got := w.extractNetworksFromRoutes(routes)
	if len(got) != 2 {
		t.Fatalf("extractNetworksFromRoutes returned %d networks, want 2", len(got))
	}

	byCIDR := map[string]DiscoveredNetwork{}
	for _, n := range got {
		byCIDR[n.NetworkCIDR] = n
		if !n.IsActive {
			t.Errorf("network %s should be active", n.NetworkCIDR)
		}
		if n.DiscoveredAt == 0 {
			t.Errorf("network %s missing DiscoveredAt", n.NetworkCIDR)
		}
	}

	lan, ok := byCIDR["192.168.10.0/24"]
	if !ok {
		t.Fatal("expected 192.168.10.0/24 in results")
	}
	ph2AssertString(t, "LAN type", lan.NetworkType, "office")
	if lan.Metric != 100 {
		t.Errorf("LAN metric = %d, want 100", lan.Metric)
	}

	vpn, ok := byCIDR["10.10.0.0/16"]
	if !ok {
		t.Fatal("expected 10.10.0.0/16 in results")
	}
	ph2AssertString(t, "VPN type", vpn.NetworkType, "vpn_subnet")

	// Empty input yields an empty (non-nil) slice.
	empty := w.extractNetworksFromRoutes(nil)
	if len(empty) != 0 {
		t.Errorf("extractNetworksFromRoutes(nil) = %d, want 0", len(empty))
	}
}
