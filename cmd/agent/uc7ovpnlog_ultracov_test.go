package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// ============================================================================
// UC7 OpenVPN Log Monitor coverage tests.
// Target: cmd/agent/openvpn_log_monitor.go
//
// All identifiers are prefixed "Uc7OvpnLog" to avoid clashing with the many
// other *_ultracov_test.go files in this package.
//
// Process-global var swaps (execCommand) => NEVER t.Parallel(); ALWAYS restore
// via t.Cleanup. Background goroutines (Start / scheduleDisconnect's timer) are
// never triggered so `go test -race` stays clean.
// ============================================================================

// uc7OvpnLogNewMonitor builds a monitor with a zero-value WebSocketAgent. Its
// SendMessage returns "not authenticated" immediately (no conn deref), so any
// event-emitting method exercises its full body and handles the send error.
func uc7OvpnLogNewMonitor() *OpenVPNLogMonitor {
	return &OpenVPNLogMonitor{
		agent:              &WebSocketAgent{},
		stopCh:             make(chan struct{}),
		pendingDisconnects: make(map[string]time.Time),
		knownClients:       make(map[string]OpenVPNClientInfo),
	}
}

func TestUc7OvpnLogFileExists(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "uc7-*.log")
	if err != nil {
		t.Fatalf("temp: %v", err)
	}
	name := f.Name()
	_ = f.Close()

	if !fileExists(name) {
		t.Errorf("expected existing file to report true")
	}
	if fileExists(filepath.Join(t.TempDir(), "does-not-exist-uc7.log")) {
		t.Errorf("expected missing file to report false")
	}
}

func TestUc7OvpnLogGlob(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.log", "b.log"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
	}

	matches, err := glob(filepath.Join(dir, "*.log"))
	if err != nil {
		t.Fatalf("unexpected glob error: %v", err)
	}
	if len(matches) != 2 {
		t.Errorf("expected 2 matches, got %d", len(matches))
	}

	// No matches must be reported as an error.
	if _, err := glob(filepath.Join(dir, "nomatch-*.log")); err == nil {
		t.Errorf("expected error for zero matches")
	}

	// Malformed pattern surfaces filepath.Glob's error.
	if _, err := glob("[invalid"); err == nil {
		t.Errorf("expected error for malformed pattern")
	}
}

func TestUc7OvpnLogExtractInterfaceFromPath(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	cases := []struct {
		path string
		want string
	}{
		{"/run/openvpn-server/status-ovnShield1.log", "ovnShield1"},
		{"/var/log/openvpn/ovnMobile1/status.log", "ovnMobile1"},
		{"/var/log/openvpn/status.log", "unknown"},
		{"/run/openvpn-server/status-.log", "unknown"},
		{"/some/other/path.log", "unknown"},
	}
	for _, c := range cases {
		if got := m.extractInterfaceFromPath(c.path); got != c.want {
			t.Errorf("extractInterfaceFromPath(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}

func TestUc7OvpnLogExtractInterfaceName(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	if got := m.extractInterfaceName("Jul 01 openvpn-server@ovnMobile1[12345]: some log"); got != "ovnMobile1" {
		t.Errorf("journalctl interface = %q, want ovnMobile1", got)
	}
	if got := m.extractInterfaceName("plain log line with no service"); got != "unknown" {
		t.Errorf("missing interface = %q, want unknown", got)
	}
}

func TestUc7OvpnLogExtractCommonName(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	if got := m.extractCommonName("foo common_name=client1, bar"); got != "client1" {
		t.Errorf("comma-terminated = %q, want client1", got)
	}
	if got := m.extractCommonName("common_name=lastone"); got != "lastone" {
		t.Errorf("trailing = %q, want lastone", got)
	}
	if got := m.extractCommonName("no cn here"); got != "" {
		t.Errorf("absent = %q, want empty", got)
	}
}

func TestUc7OvpnLogExtractRealAddress(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	if got := m.extractRealAddress("TLS: Initial packet from [1.2.3.4:1194] xx"); got != "1.2.3.4:1194" {
		t.Errorf("tls init = %q, want 1.2.3.4:1194", got)
	}
	if got := m.extractRealAddress("blah real_address=5.6.7.8:9 more"); got != "5.6.7.8:9" {
		t.Errorf("real_address= = %q, want 5.6.7.8:9", got)
	}
	if got := m.extractRealAddress("nothing useful here"); got != "" {
		t.Errorf("absent = %q, want empty", got)
	}
}

func TestUc7OvpnLogDetectClientConnect(t *testing.T) {
	m := uc7OvpnLogNewMonitor()

	// New OpenVPN 2.6+ format.
	if !m.detectClientConnect("[client-device] Peer Connection Initiated with [AF_INET]192.168.1.100:12345") {
		t.Errorf("expected new-format connect to match")
	}
	// Legacy format.
	if !m.detectClientConnect("peer_id=1, real_address=192.168.1.100:12345, common_name=client1") {
		t.Errorf("expected legacy-format connect to match")
	}
	// Non-matching.
	if m.detectClientConnect("totally unrelated log line") {
		t.Errorf("expected no match for unrelated line")
	}
}

func TestUc7OvpnLogDetectClientDisconnectNoMatch(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	// Deliberately avoid the matching branch (it spawns a debounce goroutine).
	if m.detectClientDisconnect("just a normal log line without disconnect markers") {
		t.Errorf("expected no disconnect match")
	}
}

func TestUc7OvpnLogDetectAuthFailure(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	if !m.detectAuthFailure("TLS_AUTH: AUTH-FAILURE from client") {
		t.Errorf("expected AUTH-FAILURE to match")
	}
	if !m.detectAuthFailure("VERIFY ERROR: depth=0") {
		t.Errorf("expected VERIFY ERROR to match")
	}
	if m.detectAuthFailure("everything is fine here") {
		t.Errorf("expected no auth-failure match")
	}
}

func TestUc7OvpnLogDetectTLSError(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	if !m.detectTLSError("TLS Error: TLS handshake failed") {
		t.Errorf("expected TLS Error to match")
	}
	if !m.detectTLSError("Certificate verification failed for peer") {
		t.Errorf("expected certificate failure to match")
	}
	if m.detectTLSError("no tls trouble here") {
		t.Errorf("expected no tls-error match")
	}
}

func TestUc7OvpnLogParseLine(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	// Empty line -> early return, no panic.
	m.parseLine("   ")
	// Connect line.
	m.parseLine("[client-device] Peer Connection Initiated with [AF_INET]192.168.1.100:12345")
	// Auth failure.
	m.parseLine("AUTH-FAILURE: bad password")
	// TLS error.
	m.parseLine("TLS Error: handshake failed")
	// Unrecognized line falls through all detectors without error.
	m.parseLine("some benign informational line")
}

func TestUc7OvpnLogGetConnectedClientsWithDetails(t *testing.T) {
	m := uc7OvpnLogNewMonitor()

	status := "TITLE,OpenVPN 2.6\n" +
		"HEADER,CLIENT_LIST,Common Name,Real Address,Virtual Address,Virtual IPv6,Bytes Received,Bytes Sent,Connected Since\n" +
		"CLIENT_LIST,client1,1.2.3.4:1194,10.8.0.2,fd00::2,1000,2000,2024-01-01 00:00:00,extra\n" +
		"CLIENT_LIST,UNDEF,5.6.7.8:1194,10.8.0.3,,10,20,2024-01-01 00:00:00,x\n" +
		"CLIENT_LIST,shortentry,too,few\n" +
		"HEADER,ROUTING_TABLE,Virtual Address,Common Name\n" +
		"CLIENT_LIST,ignored-after-header,9.9.9.9:1,10.8.0.9,,1,2,now,z\n"

	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- test stub feeding canned status output.
		return exec.Command("printf", "%s", status)
	}

	clients := m.getConnectedClientsWithDetailsFromStatus("/var/log/openvpn/status.log")
	if len(clients) != 1 {
		t.Fatalf("expected 1 parsed client, got %d: %+v", len(clients), clients)
	}
	c := clients[0]
	if c.CommonName != "client1" || c.RealAddress != "1.2.3.4:1194" ||
		c.VirtualAddress != "10.8.0.2" || c.VirtualAddressIPv6 != "fd00::2" ||
		c.BytesReceived != "1000" || c.BytesSent != "2000" {
		t.Errorf("unexpected client fields: %+v", c)
	}

	// Wrapper returns names only.
	names := m.getConnectedClientsFromStatus("/var/log/openvpn/status.log")
	if len(names) != 1 || names[0] != "client1" {
		t.Errorf("wrapper names = %v, want [client1]", names)
	}
}

func TestUc7OvpnLogGetConnectedClientsError(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- deterministic non-zero exit for the error branch.
		return exec.Command("false")
	}
	if got := m.getConnectedClientsWithDetailsFromStatus("/nope"); got != nil {
		t.Errorf("expected nil on read error, got %+v", got)
	}
}

func TestUc7OvpnLogParseClientListEntry(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	// Too few fields -> no-op (would panic on index if not guarded).
	m.parseClientListEntry("CLIENT_LIST,only,three", "iface")
	// UNDEF -> skipped.
	m.parseClientListEntry("CLIENT_LIST,UNDEF,1.2.3.4,10.8.0.2", "iface")
	// Valid with a udp4: prefix that must be stripped; SendMessage error handled.
	m.parseClientListEntry("CLIENT_LIST,client1,udp4:1.2.3.4:1194,10.8.0.2", "iface")
}

func TestUc7OvpnLogParseStatusFile(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	status := "HEADER,CLIENT_LIST,cn,ra,va\n" +
		"CLIENT_LIST,client1,tcp6:1.2.3.4:1194,10.8.0.2,fd00::2,1,2,now\n" +
		"HEADER,ROUTING_TABLE,va,cn\n"

	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- canned status output.
		return exec.Command("printf", "%s", status)
	}
	// Exercises path-based interface extraction + entry parsing + send.
	m.parseStatusFile("/run/openvpn-server/status-ovnShield1.log")

	// Error branch.
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- deterministic non-zero exit.
		return exec.Command("false")
	}
	m.parseStatusFile("/var/log/openvpn/status.log")
}

func TestUc7OvpnLogDetectClientChanges(t *testing.T) {
	m := uc7OvpnLogNewMonitor()

	current := map[string]OpenVPNClientInfo{
		"client1": {CommonName: "client1", RealAddress: "1.2.3.4:1", VirtualAddress: "10.8.0.2"},
	}
	// First pass: client1 is new -> connect event; known becomes {client1}.
	m.detectClientChanges(current)
	if _, ok := m.knownClients["client1"]; !ok {
		t.Errorf("expected client1 to be tracked as known")
	}

	// Second pass: empty -> client1 disconnected; known cleared.
	m.detectClientChanges(map[string]OpenVPNClientInfo{})
	if len(m.knownClients) != 0 {
		t.Errorf("expected known clients cleared, got %d", len(m.knownClients))
	}
}

func TestUc7OvpnLogConfirmDisconnect(t *testing.T) {
	m := uc7OvpnLogNewMonitor()

	// Not pending -> early return, nothing sent, no state change.
	m.confirmDisconnect("ghost", "iface")

	// Pending -> deletes entry and emits disconnect (send error handled).
	m.pendingDisconnectMutex.Lock()
	m.pendingDisconnects["client1"] = time.Now()
	m.pendingDisconnectMutex.Unlock()

	m.confirmDisconnect("client1", "iface")

	m.pendingDisconnectMutex.Lock()
	_, still := m.pendingDisconnects["client1"]
	m.pendingDisconnectMutex.Unlock()
	if still {
		t.Errorf("expected pending disconnect to be cleared")
	}
}

func TestUc7OvpnLogCancelPendingDisconnect(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	m.pendingDisconnectMutex.Lock()
	m.pendingDisconnects["client1"] = time.Now()
	m.pendingDisconnectMutex.Unlock()

	m.cancelPendingDisconnect("client1")

	m.pendingDisconnectMutex.Lock()
	_, still := m.pendingDisconnects["client1"]
	m.pendingDisconnectMutex.Unlock()
	if still {
		t.Errorf("expected pending disconnect cancelled")
	}
	// Cancelling a non-existent entry is a no-op.
	m.cancelPendingDisconnect("nobody")
}

func TestUc7OvpnLogIsClientStillConnected(t *testing.T) {
	m := uc7OvpnLogNewMonitor()
	// None of the hardcoded status paths exist in the test env -> false.
	if m.isClientStillConnected("client1") {
		t.Errorf("expected false when no status files exist")
	}
}

func TestUc7OvpnLogNewOpenVPNLogMonitor(t *testing.T) {
	agent := &WebSocketAgent{}

	// An existing explicit log file is first in the candidate list, so it is
	// always selected regardless of what real /var/log paths exist on the host.
	lf := filepath.Join(t.TempDir(), "openvpn.log")
	if err := os.WriteFile(lf, []byte("x"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	m := NewOpenVPNLogMonitor(agent, lf)
	if m.useJournal || m.logFile != lf {
		t.Errorf("expected file source, got useJournal=%v logFile=%q", m.useJournal, m.logFile)
	}
	if m.pendingDisconnects == nil || m.knownClients == nil || m.stopCh == nil {
		t.Errorf("expected maps and channel initialized")
	}
	if m.agent != agent {
		t.Errorf("expected agent stored")
	}
}
