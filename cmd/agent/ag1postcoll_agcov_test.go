package main

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Helpers (prefixed AG1PostColl to avoid collisions with other *_agcov_test.go
// files in package main).
// ---------------------------------------------------------------------------

// ag1PostCollCmdOut returns a *exec.Cmd that prints s verbatim (exit 0).
func ag1PostCollCmdOut(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// ag1PostCollSwapCtxExec swaps execCommandContext to always return the given
// cmd and restores it on cleanup. Process-global swap => caller must NOT run
// in parallel.
func ag1PostCollSwapCtxExec(t *testing.T, factory func() *exec.Cmd) {
	t.Helper()
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, _ string, _ ...string) *exec.Cmd {
		return factory()
	}
}

// ---------------------------------------------------------------------------
// collectAndSend -- synchronous (collectPosture fans out internally but joins
// via sync.WaitGroup before returning), so it is safe to call directly. We
// deliberately do NOT call TriggerCollection: it wraps collectAndSend in a
// bare `go` statement (fire-and-forget), which is explicitly excluded by the
// harness rules (functions that spawn a goroutine we don't join).
// ---------------------------------------------------------------------------

func TestAG1PostCollCollectAndSend(t *testing.T) {
	ag1PostCollSwapCtxExec(t, func() *exec.Cmd { return ag1PostCollCmdOut("inactive") })

	c := NewPostureCollector("ag1-agent", &WebSocketAgent{})
	// Not authenticated -> SendMessage returns an error internally, but
	// collectAndSend only logs it; the call itself must not panic.
	c.collectAndSend()
}

// ---------------------------------------------------------------------------
// handlePostureSync -- only the nil-postureCollector branch is exercised
// directly. The non-nil branch calls PostureCollector.TriggerCollection(),
// which spawns an unjoined goroutine (excluded by the harness rules), so we
// do not construct that branch here.
// ---------------------------------------------------------------------------

func TestAG1PostCollHandlePostureSyncNilCollector(t *testing.T) {
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "ag1-agent"}}
	// postureCollector left nil -> the TriggerCollection call is skipped.
	w.handlePostureSync(GatewayMessage{})
}

// ---------------------------------------------------------------------------
// probeSecurityUpdatesPending -- dispatches per distro family. Exercise
// whatever family this host actually reports, plus the expired-context
// timeout path where a real dispatch requires exec.
// ---------------------------------------------------------------------------

func TestAG1PostCollProbeSecurityUpdatesPending(t *testing.T) {
	c := NewPostureCollector("ag1-agent", nil)

	r := c.probeSecurityUpdatesPending(context.Background())
	if r.Value == "" && r.Error == "" {
		t.Errorf("probeSecurityUpdatesPending: indeterminate result with no error: %+v", r)
	}

	// Expired context: on a family that dispatches exec, this must yield a
	// timeout; "other"/unsupported families short-circuit before the exec
	// call and return not_supported regardless of ctx -- either is a valid,
	// well-formed result.
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Hour))
	defer cancel()
	r2 := c.probeSecurityUpdatesPending(ctx)
	if r2.Value == "" && r2.Error == "" {
		t.Errorf("probeSecurityUpdatesPending(expired): indeterminate result: %+v", r2)
	}
}

// ---------------------------------------------------------------------------
// probeRebootRequired -- same dispatch-per-family shape.
// ---------------------------------------------------------------------------

func TestAG1PostCollProbeRebootRequired(t *testing.T) {
	c := NewPostureCollector("ag1-agent", nil)

	r := c.probeRebootRequired(context.Background())
	if r.Value == "" && r.Error == "" {
		t.Errorf("probeRebootRequired: indeterminate result with no error: %+v", r)
	}
}

// ---------------------------------------------------------------------------
// probeIPForwarding -- reads /proc/sys/net/ipv4/ip_forward directly (no
// exec required on any Linux host with procfs), falling back to sysctl.
// ---------------------------------------------------------------------------

func TestAG1PostCollProbeIPForwarding(t *testing.T) {
	c := NewPostureCollector("ag1-agent", nil)

	r := c.probeIPForwarding(context.Background())
	if r.Value != "true" && r.Value != "false" {
		t.Errorf("probeIPForwarding: got %+v, want Value true/false", r)
	}
	if r.Error != "" {
		t.Errorf("probeIPForwarding: unexpected error %+v", r)
	}
}
