package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// This suite complements ucagdnssync_ultracov_test.go by exercising the
// PRIVILEGED, side-effecting code paths of cmd/agent/service_dns_sync.go that
// were previously un-testable because they shell out (execCommand) or write to
// fixed absolute paths (writeFileWithSudo / mkdirWithSudo). Those primitives are
// now swappable package-level vars, so each test replaces the relevant var with
// a canned stub, restores it via t.Cleanup, and asserts on the branch taken
// and/or the content that would have been written.
//
// NOTE: none of these tests may call t.Parallel() -- they mutate process-global
// vars (execCommand, writeFileWithSudo, mkdirWithSudo) and would data-race.

// uc2DnsSyncCmdOK returns an *exec.Cmd that exits 0 and emits `out` on stdout.
// Both .Output() and .CombinedOutput() succeed.
func uc2DnsSyncCmdOK(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// uc2DnsSyncCmdFail returns an *exec.Cmd that exits non-zero (error branch).
func uc2DnsSyncCmdFail() *exec.Cmd {
	return exec.Command("false")
}

// uc2DnsSyncWriteCapture records the arguments of the most recent
// writeFileWithSudo invocation installed via uc2DnsSyncStubWrite.
type uc2DnsSyncWriteCapture struct {
	Path    string
	Content string
	Calls   int
}

// uc2DnsSyncStubWrite swaps writeFileWithSudo for a stub returning `ret`,
// capturing the last path/content, and restores the original on cleanup.
func uc2DnsSyncStubWrite(t *testing.T, ret error) *uc2DnsSyncWriteCapture {
	t.Helper()
	cap := &uc2DnsSyncWriteCapture{}
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		cap.Path = path
		cap.Content = string(data)
		cap.Calls++
		return ret
	}
	return cap
}

// uc2DnsSyncStubMkdirOK swaps mkdirWithSudo for a no-op success stub.
func uc2DnsSyncStubMkdirOK(t *testing.T) {
	t.Helper()
	orig := mkdirWithSudo
	t.Cleanup(func() { mkdirWithSudo = orig })
	mkdirWithSudo = func(path string, perm os.FileMode) error { return nil }
}

// uc2DnsSyncStubExec swaps execCommand for a dispatcher keyed on the command's
// first argument (name+args joined by spaces has the name at args[0]).
func uc2DnsSyncStubExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// ---------------------------------------------------------------------------
// writeServiceDNSConfigDnsmasq
// ---------------------------------------------------------------------------

func TestUc2DnsSyncWriteDnsmasqConfigSuccess(t *testing.T) {
	uc2DnsSyncStubMkdirOK(t)
	cap := uc2DnsSyncStubWrite(t, nil)

	entries := []ServiceDNSEntry{
		{ServiceID: 1, DNSName: "app.privycs.internal", InternalIP: "10.0.0.5"},
		{ServiceID: 2, DNSName: "", InternalIP: "10.0.0.6"}, // skipped (empty name)
		{ServiceID: 3, DNSName: "db.privycs.internal", InternalIP: "10.0.0.7"},
	}

	if _, err := writeServiceDNSConfigDnsmasq(entries, "privycs.internal", "192.168.1.1", nil, nil); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if cap.Path != dnsmasqServiceConfPath {
		t.Errorf("wrote to %q, want %q", cap.Path, dnsmasqServiceConfPath)
	}
	// nginxIP wins over InternalIP for the non-empty entries.
	if !strings.Contains(cap.Content, "address=/app.privycs.internal/192.168.1.1") {
		t.Errorf("missing app address= line using nginx IP:\n%s", cap.Content)
	}
	if !strings.Contains(cap.Content, "address=/db.privycs.internal/192.168.1.1") {
		t.Errorf("missing db address= line:\n%s", cap.Content)
	}
	if strings.Contains(cap.Content, "10.0.0.6") {
		t.Errorf("empty-name entry should have been skipped:\n%s", cap.Content)
	}
	if !strings.Contains(cap.Content, "# Domain suffix: privycs.internal") {
		t.Errorf("missing domain suffix header:\n%s", cap.Content)
	}
}

func TestUc2DnsSyncWriteDnsmasqConfigFallbackInternalIP(t *testing.T) {
	uc2DnsSyncStubMkdirOK(t)
	cap := uc2DnsSyncStubWrite(t, nil)

	entries := []ServiceDNSEntry{
		{ServiceID: 1, DNSName: "svc.privycs.internal", InternalIP: "10.9.9.9"},
	}
	// Empty nginxIP -> falls back to the entry's InternalIP.
	if _, err := writeServiceDNSConfigDnsmasq(entries, "privycs.internal", "", nil, nil); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if !strings.Contains(cap.Content, "address=/svc.privycs.internal/10.9.9.9") {
		t.Errorf("expected fallback to InternalIP:\n%s", cap.Content)
	}
}

func TestUc2DnsSyncWriteDnsmasqConfigWriteError(t *testing.T) {
	uc2DnsSyncStubMkdirOK(t)
	uc2DnsSyncStubWrite(t, fmt.Errorf("disk full"))

	_, err := writeServiceDNSConfigDnsmasq(
		[]ServiceDNSEntry{{DNSName: "x.privycs.internal", InternalIP: "10.0.0.1"}},
		"privycs.internal", "", nil, nil)
	if err == nil {
		t.Fatal("expected error from writeFileWithSudo, got nil")
	}
	if !strings.Contains(err.Error(), "disk full") {
		t.Errorf("error should wrap underlying failure, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// reloadDnsmasq
// ---------------------------------------------------------------------------

func TestUc2DnsSyncReloadDnsmasqSystemctlSuccess(t *testing.T) {
	// First execCommand call (systemctl reload) succeeds -> early return nil.
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsSyncCmdOK("")
	})
	if err := reloadDnsmasq(); err != nil {
		t.Fatalf("expected nil on systemctl success, got %v", err)
	}
}

func TestUc2DnsSyncReloadDnsmasqSighupFallbackSuccess(t *testing.T) {
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "systemctl":
			return uc2DnsSyncCmdFail() // force fallback
		case "pidof":
			return uc2DnsSyncCmdOK("4321")
		case "kill":
			return uc2DnsSyncCmdOK("")
		}
		return uc2DnsSyncCmdFail()
	})
	if err := reloadDnsmasq(); err != nil {
		t.Fatalf("expected nil on SIGHUP fallback success, got %v", err)
	}
}

func TestUc2DnsSyncReloadDnsmasqPidofFails(t *testing.T) {
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "systemctl":
			return uc2DnsSyncCmdFail()
		case "pidof":
			return uc2DnsSyncCmdFail() // dnsmasq not running
		}
		return uc2DnsSyncCmdFail()
	})
	err := reloadDnsmasq()
	if err == nil {
		t.Fatal("expected error when pidof fails, got nil")
	}
	if !strings.Contains(err.Error(), "cannot send SIGHUP") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestUc2DnsSyncReloadDnsmasqKillFails(t *testing.T) {
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "systemctl":
			return uc2DnsSyncCmdFail()
		case "pidof":
			return uc2DnsSyncCmdOK("777")
		case "kill":
			return uc2DnsSyncCmdFail() // SIGHUP delivery fails
		}
		return uc2DnsSyncCmdFail()
	})
	err := reloadDnsmasq()
	if err == nil {
		t.Fatal("expected error when kill fails, got nil")
	}
	if !strings.Contains(err.Error(), "failed to reload dnsmasq") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// restartDnsmasq
// ---------------------------------------------------------------------------

func TestUc2DnsSyncRestartDnsmasqSuccess(t *testing.T) {
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsSyncCmdOK("")
	})
	if err := restartDnsmasq(); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestUc2DnsSyncRestartDnsmasqFailure(t *testing.T) {
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsSyncCmdFail()
	})
	err := restartDnsmasq()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to restart dnsmasq") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// writeDnsmasqCoreDNSForwarding
// ---------------------------------------------------------------------------

func TestUc2DnsSyncWriteCoreDNSForwardingSuccess(t *testing.T) {
	uc2DnsSyncStubMkdirOK(t)
	cap := uc2DnsSyncStubWrite(t, nil)
	// restartDnsmasq (called at end) shells out; make it succeed. Failure only
	// logs a warning and does not change the return value regardless.
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsSyncCmdOK("")
	})

	suffixes := []string{"privycs.internal", "vpn.example.com."} // trailing dot trimmed
	if err := writeDnsmasqCoreDNSForwarding(suffixes, 5353); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if !strings.Contains(cap.Content, "server=/privycs.internal/127.0.0.1#5353") {
		t.Errorf("missing forwarding rule for privycs.internal:\n%s", cap.Content)
	}
	// Trailing dot must be trimmed from the suffix.
	if !strings.Contains(cap.Content, "server=/vpn.example.com/127.0.0.1#5353") {
		t.Errorf("trailing dot not trimmed / rule missing:\n%s", cap.Content)
	}
	if strings.Contains(cap.Content, "vpn.example.com.//") {
		t.Errorf("dot should have been trimmed:\n%s", cap.Content)
	}
}

func TestUc2DnsSyncWriteCoreDNSForwardingWriteError(t *testing.T) {
	uc2DnsSyncStubMkdirOK(t)
	uc2DnsSyncStubWrite(t, fmt.Errorf("readonly fs"))
	// exec should never be reached (write fails first), but stub it anyway.
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsSyncCmdOK("")
	})

	err := writeDnsmasqCoreDNSForwarding([]string{"privycs.internal"}, 5353)
	if err == nil {
		t.Fatal("expected error from writeFileWithSudo, got nil")
	}
	if !strings.Contains(err.Error(), "readonly fs") {
		t.Errorf("error should wrap underlying failure, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// writeStrongSwanDNSDomainAttr
// ---------------------------------------------------------------------------

func TestUc2DnsSyncStrongSwanAttrEmptyGuard(t *testing.T) {
	// Empty slice returns nil before any write/exec -- no swaps required.
	if err := writeStrongSwanDNSDomainAttr(nil); err != nil {
		t.Fatalf("expected nil for empty suffixes, got %v", err)
	}
	if err := writeStrongSwanDNSDomainAttr([]string{}); err != nil {
		t.Fatalf("expected nil for empty suffixes, got %v", err)
	}
}

func TestUc2DnsSyncStrongSwanAttrSuccess(t *testing.T) {
	cap := uc2DnsSyncStubWrite(t, nil)
	// swanctl --reload-settings succeeds -> return nil.
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsSyncCmdOK("")
	})

	suffixes := []string{"privycs.internal", "corp.example.com"}
	if err := writeStrongSwanDNSDomainAttr(suffixes); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	// Attribute 25 must carry the comma-joined domain list; UNITY attrs too.
	if !strings.Contains(cap.Content, "25 = privycs.internal,corp.example.com") {
		t.Errorf("missing/incorrect attr 25 line:\n%s", cap.Content)
	}
	if !strings.Contains(cap.Content, "28674 = privycs.internal") {
		t.Errorf("missing UNITY default domain (primary):\n%s", cap.Content)
	}
	if !strings.Contains(cap.Content, "28675 = privycs.internal,corp.example.com") {
		t.Errorf("missing UNITY split-dns list:\n%s", cap.Content)
	}
}

func TestUc2DnsSyncStrongSwanAttrWriteError(t *testing.T) {
	uc2DnsSyncStubWrite(t, fmt.Errorf("permission denied"))
	// exec must not matter; failure happens at the write.
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsSyncCmdOK("")
	})
	err := writeStrongSwanDNSDomainAttr([]string{"privycs.internal"})
	if err == nil {
		t.Fatal("expected write error, got nil")
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("error should wrap underlying failure, got %v", err)
	}
}

func TestUc2DnsSyncStrongSwanAttrSwanctlFailSystemctlFallback(t *testing.T) {
	uc2DnsSyncStubWrite(t, nil)
	// swanctl fails, systemctl reload strongswan-swanctl succeeds -> nil.
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "swanctl":
			return uc2DnsSyncCmdFail()
		case "systemctl":
			return uc2DnsSyncCmdOK("")
		}
		return uc2DnsSyncCmdFail()
	})
	if err := writeStrongSwanDNSDomainAttr([]string{"privycs.internal"}); err != nil {
		t.Fatalf("expected nil after systemctl fallback, got %v", err)
	}
}

func TestUc2DnsSyncStrongSwanAttrBothReloadsFail(t *testing.T) {
	uc2DnsSyncStubWrite(t, nil)
	// Both swanctl AND systemctl reload fail -> error returned.
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsSyncCmdFail()
	})
	err := writeStrongSwanDNSDomainAttr([]string{"privycs.internal"})
	if err == nil {
		t.Fatal("expected error when both reloads fail, got nil")
	}
	if !strings.Contains(err.Error(), "failed to reload strongSwan") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// handleServiceDNSSync -- dnsmasq fallback path (coreDNSManager == nil)
// ---------------------------------------------------------------------------

// uc2DnsSyncNewAgent builds a WebSocketAgent whose prioritySendCh is buffered,
// so sendServiceDNSSyncAck enqueues successfully without a live connection.
func uc2DnsSyncNewAgent(buffer int) *WebSocketAgent {
	return &WebSocketAgent{prioritySendCh: make(chan []byte, buffer)}
}

func uc2DnsSyncDrainAck(t *testing.T, w *WebSocketAgent) GatewayMessage {
	t.Helper()
	select {
	case data := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("failed to decode enqueued ack: %v", err)
		}
		return msg
	default:
		t.Fatalf("expected an ack on prioritySendCh, found none")
		return GatewayMessage{}
	}
}

func TestUc2DnsSyncHandleDnsmasqFallbackSuccess(t *testing.T) {
	// coreDNSManager is nil -> the handler takes the dnsmasq fallback branch,
	// which calls writeServiceDNSConfigDnsmasq + reloadDnsmasq and then acks.
	uc2DnsSyncStubMkdirOK(t)
	cap := uc2DnsSyncStubWrite(t, nil)
	uc2DnsSyncStubExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2DnsSyncCmdOK("") // systemctl reload dnsmasq succeeds
	})

	w := uc2DnsSyncNewAgent(4)
	w.handleServiceDNSSync(GatewayMessage{
		Type: "service_dns_sync",
		Data: map[string]interface{}{
			"dns_entries": []map[string]interface{}{
				{"service_id": 1, "dns_name": "app.privycs.internal", "internal_ip": "10.0.0.5"},
			},
			"domain_suffix": "privycs.internal",
			"nginx_ip":      "192.168.50.1",
		},
	})

	ack := uc2DnsSyncDrainAck(t, w)
	if ack.Type != "service_dns_sync_ack" {
		t.Fatalf("unexpected ack type %q", ack.Type)
	}
	if ok, _ := ack.Data["success"].(bool); !ok {
		t.Errorf("expected success ack, got %+v", ack.Data)
	}
	if !strings.Contains(cap.Content, "address=/app.privycs.internal/192.168.50.1") {
		t.Errorf("dnsmasq config missing expected entry:\n%s", cap.Content)
	}
}

func TestUc2DnsSyncHandleDnsmasqFallbackWriteError(t *testing.T) {
	// writeServiceDNSConfigDnsmasq fails -> negative ack, no reload attempted.
	uc2DnsSyncStubMkdirOK(t)
	uc2DnsSyncStubWrite(t, fmt.Errorf("boom"))

	w := uc2DnsSyncNewAgent(4)
	w.handleServiceDNSSync(GatewayMessage{
		Type: "service_dns_sync",
		Data: map[string]interface{}{
			"dns_entries": []map[string]interface{}{
				{"service_id": 1, "dns_name": "x.privycs.internal", "internal_ip": "10.0.0.9"},
			},
		},
	})

	ack := uc2DnsSyncDrainAck(t, w)
	if ok, _ := ack.Data["success"].(bool); ok {
		t.Errorf("expected failure ack, got %+v", ack.Data)
	}
	if msg, _ := ack.Data["message"].(string); !strings.Contains(msg, "write error") {
		t.Errorf("expected write-error message, got %q", msg)
	}
}
