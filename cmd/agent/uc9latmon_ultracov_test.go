package main

import (
	"net"
	"os/exec"
	"strings"
	"testing"
)

// Uc9LatMonSetExecCommand swaps the package-level execCommand var and restores it.
func Uc9LatMonSetExecCommand(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// ---- Pure: extractServerInfoFromURL ----

func TestUc9LatMonExtractServerInfoFromURL(t *testing.T) {
	cases := []struct {
		name         string
		url          string
		wantID       string
		wantHost     string
		wantEndpoint string
	}{
		{"with_port", "wss://gw.example.com:8090/ws", "gw.example.com", "gw.example.com", "gw.example.com:8090"},
		{"without_port", "https://gw.example.com/ws", "gw.example.com", "gw.example.com", "gw.example.com"},
		{"ip_with_port", "wss://10.100.10.150:443", "10.100.10.150", "10.100.10.150", "10.100.10.150:443"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id, host, endpoint := extractServerInfoFromURL(tc.url)
			if id != tc.wantID {
				t.Errorf("id: got %q want %q", id, tc.wantID)
			}
			if host != tc.wantHost {
				t.Errorf("host: got %q want %q", host, tc.wantHost)
			}
			if endpoint != tc.wantEndpoint {
				t.Errorf("endpoint: got %q want %q", endpoint, tc.wantEndpoint)
			}
		})
	}
}

func TestUc9LatMonExtractServerInfoFromURLInvalid(t *testing.T) {
	// A control character in the URL forces url.Parse to error.
	id, host, endpoint := extractServerInfoFromURL("http://exa\x7fmple.com\n:bad")
	if id != "unknown" || host != "unknown" || endpoint != "unknown" {
		t.Fatalf("expected all unknown, got %q %q %q", id, host, endpoint)
	}
}

// ---- Pure: parsePingOutput ----

func TestUc9LatMonParsePingOutputLinuxSuccess(t *testing.T) {
	out := strings.Join([]string{
		"PING gw.example.com (10.0.0.1) 56(84) bytes of data.",
		"64 bytes from 10.0.0.1: icmp_seq=1 ttl=64 time=1.10 ms",
		"",
		"--- gw.example.com ping statistics ---",
		"4 packets transmitted, 4 received, 0% packet loss, time 3005ms",
		"rtt min/avg/max/mdev = 1.100/2.200/3.300/0.500 ms",
	}, "\n")

	r := parsePingOutput(out)
	if !r.Success {
		t.Fatalf("expected success, err=%q", r.ErrorMessage)
	}
	if r.Received != 4 {
		t.Errorf("received: got %d want 4", r.Received)
	}
	if r.PacketLoss != 0 {
		t.Errorf("loss: got %v want 0", r.PacketLoss)
	}
	if r.Min != 1.1 || r.Avg != 2.2 || r.Max != 3.3 {
		t.Errorf("rtt: got min=%v avg=%v max=%v", r.Min, r.Avg, r.Max)
	}
}

func TestUc9LatMonParsePingOutputLinuxPacketLoss(t *testing.T) {
	out := strings.Join([]string{
		"--- gw ping statistics ---",
		"4 packets transmitted, 1 received, 75% packet loss, time 3010ms",
		"rtt min/avg/max/mdev = 5.000/6.000/7.000/0.100 ms",
	}, "\n")

	r := parsePingOutput(out)
	if !r.Success {
		t.Fatalf("expected success, err=%q", r.ErrorMessage)
	}
	if r.Received != 1 {
		t.Errorf("received: got %d want 1", r.Received)
	}
	if r.PacketLoss != 75 {
		t.Errorf("loss: got %v want 75", r.PacketLoss)
	}
}

func TestUc9LatMonParsePingOutputWindows(t *testing.T) {
	// The Windows multi-line branch is only reached when the "Minimum" line
	// itself has no '=' (otherwise the '=' branch handles it as Linux-style).
	// Max/Avg are pulled from the following two lines via extractLatencyValue.
	out := strings.Join([]string{
		"Pinging gw [10.0.0.1] with 32 bytes of data:",
		"Packets: Sent = 4, Received = 4, Lost = 0 (0% loss),",
		"Approximate round trip times in milli-seconds Minimum Maximum Average",
		"    Maximum = 3ms",
		"    Average = 2ms",
	}, "\n")

	r := parsePingOutput(out)
	if !r.Success {
		t.Fatalf("expected success, err=%q", r.ErrorMessage)
	}
	if r.Max != 3 || r.Avg != 2 {
		t.Errorf("rtt: got max=%v avg=%v", r.Max, r.Avg)
	}
}

func TestUc9LatMonParsePingOutputFailure(t *testing.T) {
	r := parsePingOutput("total garbage with no statistics at all")
	if r.Success {
		t.Fatal("expected failure")
	}
	if r.ErrorMessage != "failed to parse ping output" {
		t.Errorf("unexpected error message: %q", r.ErrorMessage)
	}
}

// ---- Pure: extractLatencyValue ----

func TestUc9LatMonExtractLatencyValue(t *testing.T) {
	if v := extractLatencyValue("    Minimum = 12ms", "Minimum"); v != 12 {
		t.Errorf("got %v want 12", v)
	}
	if v := extractLatencyValue("    Average = 7.5ms", "Average"); v != 7.5 {
		t.Errorf("got %v want 7.5", v)
	}
	// Keyword absent -> 0
	if v := extractLatencyValue("nothing here", "Minimum"); v != 0 {
		t.Errorf("got %v want 0", v)
	}
	// Keyword present but no '=' -> 0
	if v := extractLatencyValue("Minimum without equals", "Minimum"); v != 0 {
		t.Errorf("got %v want 0", v)
	}
}

// ---- Pure: slice helpers ----

func TestUc9LatMonSliceHelpers(t *testing.T) {
	vals := []float64{2, 4, 6}
	if got := averageFloat64(vals); got != 4 {
		t.Errorf("average: got %v want 4", got)
	}
	if got := minFloat64(vals); got != 2 {
		t.Errorf("min: got %v want 2", got)
	}
	if got := maxFloat64(vals); got != 6 {
		t.Errorf("max: got %v want 6", got)
	}

	// Empty slices return 0 for all.
	if got := averageFloat64(nil); got != 0 {
		t.Errorf("average empty: got %v want 0", got)
	}
	if got := minFloat64(nil); got != 0 {
		t.Errorf("min empty: got %v want 0", got)
	}
	if got := maxFloat64(nil); got != 0 {
		t.Errorf("max empty: got %v want 0", got)
	}
}

// ---- Exec-backed: measureICMPPing via execCommand swap ----

func Uc9LatMonNewMonitor() *LatencyMonitor {
	return &LatencyMonitor{
		gatewayID:       "gw.example.com",
		serverHostname:  "gw.example.com",
		gatewayEndpoint: "gw.example.com:8090",
	}
}

func TestUc9LatMonMeasureICMPPingSuccess(t *testing.T) {
	pingOut := strings.Join([]string{
		"--- gw ping statistics ---",
		"4 packets transmitted, 4 received, 0% packet loss, time 3005ms",
		"rtt min/avg/max/mdev = 1.000/2.000/4.000/0.500 ms",
	}, "\n")

	Uc9LatMonSetExecCommand(t, func(name string, args ...string) *exec.Cmd {
		// printf %s emits our canned ping output on stdout with exit 0.
		return exec.Command("printf", "%s", pingOut)
	})

	lm := Uc9LatMonNewMonitor()
	m := lm.measureICMPPing()
	if !m.MeasurementSuccess {
		t.Fatalf("expected success, err=%q", m.ErrorMessage)
	}
	if m.MeasurementType != "icmp_ping" || m.Protocol != "icmp" {
		t.Errorf("type/proto: got %q/%q", m.MeasurementType, m.Protocol)
	}
	if m.AvgLatencyMS != 2.0 || m.MinLatencyMS != 1.0 || m.MaxLatencyMS != 4.0 {
		t.Errorf("latency: min=%v avg=%v max=%v", m.MinLatencyMS, m.AvgLatencyMS, m.MaxLatencyMS)
	}
	if m.JitterMS != 3.0 {
		t.Errorf("jitter: got %v want 3.0", m.JitterMS)
	}
	if m.PacketsReceived != 4 {
		t.Errorf("received: got %d want 4", m.PacketsReceived)
	}
}

func TestUc9LatMonMeasureICMPPingCommandError(t *testing.T) {
	Uc9LatMonSetExecCommand(t, func(name string, args ...string) *exec.Cmd {
		// Non-zero exit -> CombinedOutput returns an error.
		return exec.Command("false")
	})

	lm := Uc9LatMonNewMonitor()
	m := lm.measureICMPPing()
	if m.MeasurementSuccess {
		t.Fatal("expected failure on command error")
	}
	if !strings.Contains(m.ErrorMessage, "ping command failed") {
		t.Errorf("unexpected error message: %q", m.ErrorMessage)
	}
}

func TestUc9LatMonMeasureICMPPingParseFailure(t *testing.T) {
	Uc9LatMonSetExecCommand(t, func(name string, args ...string) *exec.Cmd {
		// Exit 0 but unparseable output.
		return exec.Command("printf", "%s", "no stats here")
	})

	lm := Uc9LatMonNewMonitor()
	m := lm.measureICMPPing()
	if m.MeasurementSuccess {
		t.Fatal("expected failure on parse error")
	}
	if m.ErrorMessage != "failed to parse ping output" {
		t.Errorf("unexpected error message: %q", m.ErrorMessage)
	}
}

// ---- measureTCPConnect against real local endpoints ----

func TestUc9LatMonMeasureTCPConnectSuccess(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("cannot listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	// Accept connections in the background so DialTimeout succeeds.
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	lm := Uc9LatMonNewMonitor()
	lm.gatewayEndpoint = ln.Addr().String()

	m := lm.measureTCPConnect()
	if !m.MeasurementSuccess {
		t.Fatalf("expected success, err=%q", m.ErrorMessage)
	}
	if m.MeasurementType != "tcp_connect" || m.Protocol != "tcp" {
		t.Errorf("type/proto: got %q/%q", m.MeasurementType, m.Protocol)
	}
	if m.PacketsReceived != 3 {
		t.Errorf("received: got %d want 3", m.PacketsReceived)
	}
	if m.PacketLossPercent != 0 {
		t.Errorf("loss: got %v want 0", m.PacketLossPercent)
	}
}

func TestUc9LatMonMeasureTCPConnectFailure(t *testing.T) {
	// Reserve a port then close it so connections are refused quickly.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("cannot listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	lm := Uc9LatMonNewMonitor()
	lm.gatewayEndpoint = addr

	m := lm.measureTCPConnect()
	if m.MeasurementSuccess {
		t.Fatal("expected failure against closed port")
	}
	if m.ErrorMessage != "all TCP connection attempts failed" {
		t.Errorf("unexpected error message: %q", m.ErrorMessage)
	}
	if m.PacketsReceived != 0 {
		t.Errorf("received: got %d want 0", m.PacketsReceived)
	}
}
