package main

import (
	"testing"
)

// floatEq compares two float64 with a small epsilon tolerance.
func floatEq(a, b, eps float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= eps
}

// TestLMExtractServerInfoFromURL covers extractServerInfoFromURL: hostname/port
// extraction and the unknown fallback path on malformed URLs.
func TestLMExtractServerInfoFromURL(t *testing.T) {
	tests := []struct {
		name         string
		url          string
		wantID       string
		wantHostname string
		wantEndpoint string
	}{
		{
			name:         "wss with port",
			url:          "wss://gw.example.com:8090/ws",
			wantID:       "gw.example.com",
			wantHostname: "gw.example.com",
			wantEndpoint: "gw.example.com:8090",
		},
		{
			name:         "https without explicit port",
			url:          "https://gw.example.com/ws",
			wantID:       "gw.example.com",
			wantHostname: "gw.example.com",
			wantEndpoint: "gw.example.com",
		},
		{
			name:         "ip host with port",
			url:          "ws://10.0.0.1:443/path",
			wantID:       "10.0.0.1",
			wantHostname: "10.0.0.1",
			wantEndpoint: "10.0.0.1:443",
		},
		{
			// url.Parse tolerates an empty string: no error, empty hostname.
			name:         "empty string yields empty host (no parse error)",
			url:          "",
			wantID:       "",
			wantHostname: "",
			wantEndpoint: "",
		},
		{
			// Control byte forces url.Parse to error -> unknown fallback.
			name:         "control char triggers parse error -> unknown",
			url:          "ht\x00tp://bad",
			wantID:       "unknown",
			wantHostname: "unknown",
			wantEndpoint: "unknown",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotID, gotHost, gotEndpoint := extractServerInfoFromURL(tc.url)
			if gotID != tc.wantID {
				t.Errorf("id: got %q want %q", gotID, tc.wantID)
			}
			if gotHost != tc.wantHostname {
				t.Errorf("hostname: got %q want %q", gotHost, tc.wantHostname)
			}
			if gotEndpoint != tc.wantEndpoint {
				t.Errorf("endpoint: got %q want %q", gotEndpoint, tc.wantEndpoint)
			}
		})
	}
}

// TestLMParsePingOutputLinux covers parsePingOutput for Linux-format output:
// normal multi-packet, single sample, 100% loss, malformed, and empty.
func TestLMParsePingOutputLinux(t *testing.T) {
	const normal = `PING gw.example.com (10.0.0.1) 56(84) bytes of data.
64 bytes from 10.0.0.1: icmp_seq=1 ttl=64 time=1.234 ms
64 bytes from 10.0.0.1: icmp_seq=2 ttl=64 time=2.345 ms
64 bytes from 10.0.0.1: icmp_seq=3 ttl=64 time=3.456 ms
64 bytes from 10.0.0.1: icmp_seq=4 ttl=64 time=4.000 ms

--- gw.example.com ping statistics ---
4 packets transmitted, 4 received, 0% packet loss, time 3005ms
rtt min/avg/max/mdev = 1.234/2.345/3.456/0.123 ms`

	const allLoss = `PING gw.example.com (10.0.0.1) 56(84) bytes of data.

--- gw.example.com ping statistics ---
4 packets transmitted, 0 received, 100% packet loss, time 3070ms`

	const single = `PING h (10.0.0.1) 56(84) bytes of data.
64 bytes from 10.0.0.1: icmp_seq=1 ttl=64 time=5.500 ms

--- h ping statistics ---
1 packets transmitted, 1 received, 0% packet loss, time 0ms
rtt min/avg/max/mdev = 5.500/5.500/5.500/0.000 ms`

	const partialLoss = `--- h ping statistics ---
4 packets transmitted, 2 received, 50% packet loss, time 3005ms
rtt min/avg/max/mdev = 10.000/15.000/20.000/4.082 ms`

	tests := []struct {
		name        string
		output      string
		wantSuccess bool
		wantMin     float64
		wantAvg     float64
		wantMax     float64
		wantRecv    int
		wantLoss    float64
	}{
		{
			name:        "normal 4 packets no loss",
			output:      normal,
			wantSuccess: true,
			wantMin:     1.234,
			wantAvg:     2.345,
			wantMax:     3.456,
			wantRecv:    4,
			wantLoss:    0,
		},
		{
			name:        "single sample",
			output:      single,
			wantSuccess: true,
			wantMin:     5.5,
			wantAvg:     5.5,
			wantMax:     5.5,
			wantRecv:    1,
			wantLoss:    0,
		},
		{
			name:        "partial loss",
			output:      partialLoss,
			wantSuccess: true,
			wantMin:     10.0,
			wantAvg:     15.0,
			wantMax:     20.0,
			wantRecv:    2,
			wantLoss:    50,
		},
		{
			// No rtt line -> Success stays false. Received/loss still parsed.
			name:        "100% loss no rtt line",
			output:      allLoss,
			wantSuccess: false,
			wantRecv:    0,
			wantLoss:    100,
		},
		{
			name:        "empty output",
			output:      "",
			wantSuccess: false,
		},
		{
			name:        "garbage output",
			output:      "this is not ping output at all\nnothing here",
			wantSuccess: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parsePingOutput(tc.output)
			if got.Success != tc.wantSuccess {
				t.Fatalf("Success: got %v want %v (err=%q)", got.Success, tc.wantSuccess, got.ErrorMessage)
			}
			if !got.Success {
				if got.ErrorMessage == "" {
					t.Errorf("expected non-empty ErrorMessage on failure")
				}
				// On failure we still validate Received/Loss when asserted.
			}
			if tc.wantSuccess {
				if !floatEq(got.Min, tc.wantMin, 1e-6) {
					t.Errorf("Min: got %v want %v", got.Min, tc.wantMin)
				}
				if !floatEq(got.Avg, tc.wantAvg, 1e-6) {
					t.Errorf("Avg: got %v want %v", got.Avg, tc.wantAvg)
				}
				if !floatEq(got.Max, tc.wantMax, 1e-6) {
					t.Errorf("Max: got %v want %v", got.Max, tc.wantMax)
				}
			}
			if got.Received != tc.wantRecv {
				t.Errorf("Received: got %v want %v", got.Received, tc.wantRecv)
			}
			if !floatEq(got.PacketLoss, tc.wantLoss, 1e-6) {
				t.Errorf("PacketLoss: got %v want %v", got.PacketLoss, tc.wantLoss)
			}
		})
	}
}

// TestLMParsePingOutputWindowsNeverSucceedsBug documents -- and asserts -- a
// real defect in parsePingOutput's Windows RTT handling.
//
// The RTT block dispatches like this:
//
//	if strings.Contains(line, "=") {        // intended for Linux "rtt ... = a/b/c"
//	    ... split on "/" (needs >=3 parts) ...
//	} else if strings.Contains(line, "Minimum") {   // intended for Windows
//	    ... extractLatencyValue on lines j, j+1, j+2 ...
//	}
//
// EVERY real Windows "Minimum = ..." line CONTAINS '='. So it always takes the
// FIRST (Linux) branch, where the value splits on "/" into a single part
// (len < 3) and Success is never set. Result: the Windows `else if` branch and
// extractLatencyValue's use within it are UNREACHABLE for genuine Windows
// output, and parsePingOutput returns Success=false for ANY Windows ping.
//
// SEVERITY: LOW, DEAD path. The Windows ping branch in measureICMPPing only
// runs when os.Getenv("OS") contains "windows"; the Privycs agent is Linux-only
// (systemd, user `privycs`), so this code never executes in production. We
// assert the real (broken) outcome to lock in current behavior WITHOUT
// masking the defect -- the doc comment makes it explicit.
func TestLMParsePingOutputWindowsNeverSucceedsBug(t *testing.T) {
	cases := []string{
		// Real single-line Windows RTT summary.
		`Ping statistics for 10.0.0.1:
    Packets: Sent = 4, Received = 4, Lost = 0 (0% loss),
Approximate round trip times in milli-seconds:
    Minimum = 1ms, Maximum = 4ms, Average = 2ms`,
		// Even a hypothetical one-value-per-line variant fails: each line still
		// contains '=' and so hits the Linux split-on-"/" path.
		`Ping statistics for 10.0.0.1:
    Packets: Sent = 4, Received = 4, Lost = 0 (0% loss),
    Minimum = 1ms
    Maximum = 4ms
    Average = 2ms`,
	}

	for i, out := range cases {
		got := parsePingOutput(out)
		if got.Success {
			t.Errorf("case %d: expected Success=false (Windows parse is broken), got true", i)
		}
		// Windows packet-stats parsing is ALSO broken: the loop reads
		// fields[i+3] after "Sent", which lands on the word "Received" (not a
		// number), so Atoi fails and Received stays 0. Likewise the loss token
		// "(0%" fails ParseFloat and PacketLoss stays 0. Asserted as-is to
		// document the broken Windows path, not to mask it.
		if got.Received != 0 {
			t.Errorf("case %d: documented-bug Received got %v want 0", i, got.Received)
		}
		if !floatEq(got.PacketLoss, 0, 1e-6) {
			t.Errorf("case %d: documented-bug PacketLoss got %v want 0", i, got.PacketLoss)
		}
	}
}

// TestLMExtractLatencyValue covers extractLatencyValue parsing of a single
// "Keyword = Nms" fragment, including missing keyword and malformed value.
//
// NOTE: extractLatencyValue ignores WHERE the keyword sits; it only checks the
// keyword is present, then reads the value after the FIRST '=' and before the
// first 'ms'. So on a line containing multiple "k = Vms" pairs it always
// returns the first value regardless of the requested keyword (see the
// "multi-keyword line returns first value" case). In production it is always
// called on single-keyword lines, so this quirk is harmless there.
func TestLMExtractLatencyValue(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		keyword string
		want    float64
	}{
		{"single keyword minimum", "    Minimum = 12ms", "Minimum", 12},
		{"single keyword maximum", "    Maximum = 30ms", "Maximum", 30},
		{"decimal value", "Average = 2.50ms", "Average", 2.5},
		{"keyword absent returns 0", "Foo = 9ms", "Minimum", 0},
		{"no equals returns 0", "Minimum 5ms", "Minimum", 0},
		{"non-numeric value parses to 0", "Minimum = abcms", "Minimum", 0},
		// Quirk: keyword present but value taken after FIRST '=' -> 12 not 30.
		{"multi-keyword line returns first value", "Minimum = 12ms, Maximum = 30ms", "Maximum", 12},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractLatencyValue(tc.line, tc.keyword); !floatEq(got, tc.want, 1e-9) {
				t.Errorf("got %v want %v", got, tc.want)
			}
		})
	}
}

// TestLMAverageFloat64 covers averageFloat64 including the empty -> 0 guard.
func TestLMAverageFloat64(t *testing.T) {
	tests := []struct {
		name string
		in   []float64
		want float64
	}{
		{"empty returns 0", nil, 0},
		{"single", []float64{7}, 7},
		{"multiple", []float64{10, 20, 30}, 20},
		{"with negatives", []float64{-10, 10}, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := averageFloat64(tc.in); !floatEq(got, tc.want, 1e-9) {
				t.Errorf("got %v want %v", got, tc.want)
			}
		})
	}
}

// TestLMMinMaxFloat64 covers minFloat64 and maxFloat64 incl. empty guards
// and negative values.
func TestLMMinMaxFloat64(t *testing.T) {
	tests := []struct {
		name    string
		in      []float64
		wantMin float64
		wantMax float64
	}{
		{"empty returns 0/0", nil, 0, 0},
		{"single", []float64{5}, 5, 5},
		{"ascending", []float64{1, 2, 3}, 1, 3},
		{"unordered with negatives", []float64{3, -7, 2, 0}, -7, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := minFloat64(tc.in); !floatEq(got, tc.wantMin, 1e-9) {
				t.Errorf("min: got %v want %v", got, tc.wantMin)
			}
			if got := maxFloat64(tc.in); !floatEq(got, tc.wantMax, 1e-9) {
				t.Errorf("max: got %v want %v", got, tc.wantMax)
			}
		})
	}
}
