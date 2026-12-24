package main

import (
	"testing"
)

// These tests cover the PURE parse/format helpers and the package-level log
// regex patterns in openvpn_log_monitor.go. They take a log/status line as
// input and assert the exact parsed result. No file I/O, exec, or network is
// involved.
//
// SKIPPED (tail -f / exec / file-IO / goroutine side effects, not unit-testable
// without mocking the OS or WebSocket):
//   - Start, periodicStatusSync, sendFullStatusUpdate, monitorLogFile,
//     monitorJournal, Stop, syncExistingConnections, parseStatusFile
//     (spawn goroutines / read files / run `cat`/`tail`/`journalctl`).
//   - getConnectedClientsFromStatus / getConnectedClientsWithDetailsFromStatus /
//     isClientStillConnected (run `cat` via execCommand on a real file).
//   - detectClientConnect / detectClientDisconnect / detectAuthFailure /
//     detectTLSError / parseClientListEntry / scheduleDisconnect /
//     confirmDisconnect / detectClientChanges (call agent.SendMessage, spawn
//     goroutines, or fan out to file I/O). Their CORE matching logic is the
//     package regexes, which ARE exercised directly below.
//   - NewOpenVPNLogMonitor, glob, fileExists (filesystem probing).

// helper monitor with no agent/network dependency for pure string methods.
func newPureMonitor() *OpenVPNLogMonitor {
	return &OpenVPNLogMonitor{}
}

// ---------------------------------------------------------------------------
// extractInterfaceFromPath
// ---------------------------------------------------------------------------

func TestOLMExtractInterfaceFromPath(t *testing.T) {
	m := newPureMonitor()
	tests := []struct {
		name string
		path string
		want string
	}{
		{"systemd runtime status", "/run/openvpn-server/status-ovnShield1.log", "ovnShield1"},
		{"systemd runtime hyphenated iface", "/run/openvpn-server/status-ovn-mobile-2.log", "ovn-mobile-2"},
		{"status next to the log", "/var/log/openvpn/status-ovpn-office.log", "ovpn-office"},
		{"traditional subdir", "/var/log/openvpn/ovnMobile1/status.log", "ovnMobile1"},
		{"flat default status", "/var/log/openvpn/status.log", "unknown"},
		{"unrelated path", "/tmp/random.log", "unknown"},
		{"systemd prefix but empty iface", "/run/openvpn-server/status-.log", "unknown"},
		{"empty string", "", "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := m.extractInterfaceFromPath(tt.path); got != tt.want {
				t.Errorf("extractInterfaceFromPath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// extractInterfaceName (journalctl "openvpn-server@<iface>" token)
// ---------------------------------------------------------------------------

func TestOLMExtractInterfaceName(t *testing.T) {
	m := newPureMonitor()
	tests := []struct {
		name string
		line string
		want string
	}{
		{"journal unit with bracket", "Jun 18 openvpn-server@ovnMobile1[1234]: TLS handshake", "ovnMobile1"},
		{"journal unit with space", "openvpn-server@server tls error", "server"},
		{"journal unit with tab", "openvpn-server@wg0\trest", "wg0"},
		{"no unit token", "[client] Peer Connection Initiated", "unknown"},
		{"empty line", "", "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := m.extractInterfaceName(tt.line); got != tt.want {
				t.Errorf("extractInterfaceName(%q) = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

// FLAG (LOW severity, LIVE caller chain): when the unit token is the very last
// thing on the line with no trailing delimiter (no '[', ']', space, or tab),
// strings.IndexAny returns -1 and the function falls through to "unknown"
// instead of returning the trailing interface name. extractInterfaceName has a
// LIVE caller chain (detectClientConnect/Disconnect/AuthFailure/TLSError ->
// extractInterfaceName), so a journal line ending exactly at the unit name
// would lose the interface. This documents the ACTUAL behavior, not asserting
// it as correct.
func TestOLMExtractInterfaceName_TrailingTokenFallsThrough(t *testing.T) {
	m := newPureMonitor()
	// "openvpn-server@ovnMobile1" with nothing after it. Intuitively the iface
	// is "ovnMobile1", but IndexAny finds no delimiter -> returns "unknown".
	got := m.extractInterfaceName("openvpn-server@ovnMobile1")
	if got != "unknown" {
		t.Errorf("documented behavior changed: got %q (was 'unknown' due to missing trailing delimiter)", got)
	}
}

// ---------------------------------------------------------------------------
// extractCommonName (legacy "common_name=<cn>" token)
// ---------------------------------------------------------------------------

func TestOLMExtractCommonName(t *testing.T) {
	m := newPureMonitor()
	tests := []struct {
		name string
		line string
		want string
	}{
		{"comma terminated", "peer_id=1, common_name=client1, real_address=1.2.3.4:1194", "client1"},
		{"space terminated", "common_name=alice extra", "alice"},
		{"tab terminated", "common_name=bob\trest", "bob"},
		{"end of line (no delimiter)", "x common_name=charlie", "charlie"},
		{"absent", "peer_id=1 real_address=1.2.3.4", ""},
		{"empty line", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := m.extractCommonName(tt.line); got != tt.want {
				t.Errorf("extractCommonName(%q) = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// extractRealAddress (TLS init regex OR legacy real_address= token)
// ---------------------------------------------------------------------------

func TestOLMExtractRealAddress(t *testing.T) {
	m := newPureMonitor()
	tests := []struct {
		name string
		line string
		want string
	}{
		{"tls init ipv4", "TLS: Initial packet from [192.168.1.100:12345], sid=...", "192.168.1.100:12345"},
		{"legacy real_address comma", "peer_id=1, real_address=10.0.0.5:1194, common_name=x", "10.0.0.5:1194"},
		{"legacy real_address space", "real_address=10.0.0.6:1194 done", "10.0.0.6:1194"},
		{"none present", "some unrelated log line", ""},
		{"empty line", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := m.extractRealAddress(tt.line); got != tt.want {
				t.Errorf("extractRealAddress(%q) = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

// FLAG (LOW severity, LIVE caller chain): extractRealAddress drops a legacy
// "real_address=ip:port" token when it is the LAST thing on the line (no
// trailing space/comma/tab). strings.IndexAny returns -1, end>0 is false, and
// the function returns "" instead of the address. This is INCONSISTENT with the
// sibling extractCommonName, which explicitly returns `rest` in the no-delimiter
// case. extractRealAddress is LIVE (detectAuthFailure/detectTLSError ->
// extractRealAddress), so an error log line that ends at the real_address would
// report an empty real_address to the gateway. This test asserts the ACTUAL
// (buggy) behavior -- the intuitively-correct value is "10.0.0.7:1194".
func TestOLMExtractRealAddress_EOLTokenDropped(t *testing.T) {
	m := newPureMonitor()
	got := m.extractRealAddress("foo real_address=10.0.0.7:1194")
	if got != "" {
		t.Errorf("documented behavior changed: got %q (bug previously returned \"\"); intended value is 10.0.0.7:1194", got)
	}
}

// ---------------------------------------------------------------------------
// connectPattern (OpenVPN 2.6+ "[CN] Peer Connection Initiated with [AF_INET]ip:port")
// ---------------------------------------------------------------------------

func TestOLMConnectPattern(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		wantMatch bool
		wantCN    string
		wantIP    string
		wantPort  string
	}{
		{
			name:      "ipv4 connect",
			line:      "[client-device] Peer Connection Initiated with [AF_INET]192.168.1.100:12345",
			wantMatch: true, wantCN: "client-device", wantIP: "192.168.1.100", wantPort: "12345",
		},
		{
			name:      "cn with spaces",
			line:      "[My Laptop] Peer Connection Initiated with [AF_INET]10.0.0.2:1194",
			wantMatch: true, wantCN: "My Laptop", wantIP: "10.0.0.2", wantPort: "1194",
		},
		{
			name:      "no match - different text",
			line:      "[client] TLS handshake completed",
			wantMatch: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := connectPattern.FindStringSubmatch(tt.line)
			if tt.wantMatch {
				if len(matches) < 4 {
					t.Fatalf("expected match with >=4 groups, got %v", matches)
				}
				if matches[1] != tt.wantCN || matches[2] != tt.wantIP || matches[3] != tt.wantPort {
					t.Errorf("got cn=%q ip=%q port=%q; want cn=%q ip=%q port=%q",
						matches[1], matches[2], matches[3], tt.wantCN, tt.wantIP, tt.wantPort)
				}
			} else if len(matches) >= 4 {
				t.Errorf("expected no match, got %v", matches)
			}
		})
	}
}

// FLAG (MEDIUM severity, LIVE): connectPattern allows [AF_INET6] via "AF_INET[46]?"
// but captures the address with [^:]+, which STOPS at the first ':' of an IPv6
// address. For a real IPv6 connect line the host part is captured wrong (just
// the first hextet) and the regex usually fails to match the ":port" tail at
// all -> IPv6 client connects are silently NOT detected by the real-time log
// path. connectPattern is used by detectClientConnect (LIVE: parseLine ->
// detectClientConnect). This test documents that IPv6 is mis-handled; it does
// NOT bake in a "correct" IPv6 parse because the code cannot produce one.
func TestOLMConnectPattern_IPv6NotMatched(t *testing.T) {
	line := "[client-device] Peer Connection Initiated with [AF_INET6]2001:db8::1:12345"
	matches := connectPattern.FindStringSubmatch(line)
	if len(matches) >= 4 {
		// If this ever fully matches the IPv6 host, the bug is fixed -> update FLAG.
		if matches[2] == "2001:db8::1" {
			t.Errorf("BUG FIXED? connectPattern now captures full IPv6 host %q -- update FLAG", matches[2])
		}
		// Otherwise it captured only a partial/wrong host, confirming the bug.
		t.Logf("IPv6 mis-captured host = %q (by-design [^:]+ stops at first colon)", matches[2])
	}
	// Either no match or a wrong (partial) capture -- both confirm IPv6 is broken.
}

// ---------------------------------------------------------------------------
// connectPatternLegacy ("peer_id=N ... real_address=ip:port ... common_name=cn")
// ---------------------------------------------------------------------------

func TestOLMConnectPatternLegacy(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		wantMatch bool
		peerID    string
		realAddr  string
		cn        string
	}{
		{
			name:      "full legacy line",
			line:      "peer_id=7, real_address=192.168.1.50:1194, common_name=client9",
			wantMatch: true, peerID: "7", realAddr: "192.168.1.50:1194", cn: "client9",
		},
		{
			name:      "missing common_name",
			line:      "peer_id=7, real_address=192.168.1.50:1194",
			wantMatch: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := connectPatternLegacy.FindStringSubmatch(tt.line)
			if tt.wantMatch {
				if len(matches) < 4 {
					t.Fatalf("expected match with >=4 groups, got %v", matches)
				}
				if matches[1] != tt.peerID || matches[2] != tt.realAddr || matches[3] != tt.cn {
					t.Errorf("got peer=%q addr=%q cn=%q; want peer=%q addr=%q cn=%q",
						matches[1], matches[2], matches[3], tt.peerID, tt.realAddr, tt.cn)
				}
			} else if len(matches) >= 4 {
				t.Errorf("expected no match, got %v", matches)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// disconnectPattern + disconnectPatternCCEEN (client name at line start)
// ---------------------------------------------------------------------------

func TestOLMDisconnectPatterns(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		pattern   string // "sigterm" | "cceen"
		wantMatch bool
		wantCN    string
	}{
		{
			name:    "sigterm udp4",
			line:    "client-device/udp4:203.0.113.5:51820 SIGTERM[soft,delayed-exit] received, client-instance exiting",
			pattern: "sigterm", wantMatch: true, wantCN: "client-device",
		},
		{
			name:    "sigterm tcp6",
			line:    "alice/tcp6:198.51.100.9:1194 SIGTERM[soft,remote-exit] received, client-instance exiting",
			pattern: "sigterm", wantMatch: true, wantCN: "alice",
		},
		{
			name:    "cceen udp4",
			line:    "client-device/udp4:203.0.113.5:51820 CC-EEN exit message received by peer",
			pattern: "cceen", wantMatch: true, wantCN: "client-device",
		},
		{
			name:    "sigterm hard (not soft) does not match",
			line:    "bob/udp4:203.0.113.5:51820 SIGTERM[hard,] received, client-instance exiting",
			pattern: "sigterm", wantMatch: false,
		},
		{
			name:    "unrelated line",
			line:    "TLS: Initial packet from [203.0.113.5:51820]",
			pattern: "sigterm", wantMatch: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var matches []string
			if tt.pattern == "sigterm" {
				matches = disconnectPattern.FindStringSubmatch(tt.line)
			} else {
				matches = disconnectPatternCCEEN.FindStringSubmatch(tt.line)
			}
			if tt.wantMatch {
				if len(matches) < 2 {
					t.Fatalf("expected match with capture group, got %v", matches)
				}
				if matches[1] != tt.wantCN {
					t.Errorf("got cn=%q, want %q", matches[1], tt.wantCN)
				}
			} else if len(matches) >= 2 {
				t.Errorf("expected no match, got %v", matches)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// authFailurePattern + tlsErrorPattern (simple substring-class matchers)
// ---------------------------------------------------------------------------

func TestOLMAuthFailureAndTLSErrorPatterns(t *testing.T) {
	authCases := map[string]bool{
		"TLS: ... AUTH-FAILURE for client":                 true,
		"VERIFY ERROR: depth=0, error=certificate expired": true,
		"client successfully authenticated":                false,
		"":                                                 false,
	}
	for line, want := range authCases {
		if got := authFailurePattern.MatchString(line); got != want {
			t.Errorf("authFailurePattern.MatchString(%q) = %v, want %v", line, got, want)
		}
	}

	tlsCases := map[string]bool{
		"TLS Error: TLS handshake failed":            true,
		"Certificate verification failed at depth 1": true,
		"TLS handshake completed successfully":       false,
		"":                                           false,
	}
	for line, want := range tlsCases {
		if got := tlsErrorPattern.MatchString(line); got != want {
			t.Errorf("tlsErrorPattern.MatchString(%q) = %v, want %v", line, got, want)
		}
	}
}

// ---------------------------------------------------------------------------
// tlsInitPattern (used by extractRealAddress; verify the raw capture directly)
// ---------------------------------------------------------------------------

func TestOLMTLSInitPattern(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		wantMatch bool
		want      string
	}{
		{"ipv4 with port", "TLS: Initial packet from [192.0.2.10:1194]", true, "192.0.2.10:1194"},
		{"no brackets", "TLS: Initial packet from 192.0.2.10:1194", false, ""},
		{"unrelated", "nothing to see here", false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := tlsInitPattern.FindStringSubmatch(tt.line)
			if tt.wantMatch {
				if len(matches) < 2 {
					t.Fatalf("expected match, got %v", matches)
				}
				if matches[1] != tt.want {
					t.Errorf("got %q, want %q", matches[1], tt.want)
				}
			} else if len(matches) >= 2 {
				t.Errorf("expected no match, got %v", matches)
			}
		})
	}
}
