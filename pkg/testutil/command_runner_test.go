package testutil

import (
	"context"
	"errors"
	"testing"
)

func TestFakeCommandRunner_BasicStub(t *testing.T) {
	t.Parallel()
	r := NewFakeCommandRunner()
	r.Stub("wg show wg0 dump", []byte("peer-data\n"), nil)

	got, err := r.Run(context.Background(), "wg", "show", "wg0", "dump")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if string(got) != "peer-data\n" {
		t.Errorf("got %q, want %q", got, "peer-data\n")
	}
}

func TestFakeCommandRunner_QueuedResponses(t *testing.T) {
	t.Parallel()
	r := NewFakeCommandRunner()
	r.Stub("systemctl is-active foo.service", []byte("inactive\n"), nil)
	r.Stub("systemctl is-active foo.service", []byte("active\n"), nil)

	first, _ := r.Run(context.Background(), "systemctl", "is-active", "foo.service")
	second, _ := r.Run(context.Background(), "systemctl", "is-active", "foo.service")
	if string(first) != "inactive\n" || string(second) != "active\n" {
		t.Fatalf("queue not consumed in FIFO order: %q then %q", first, second)
	}
}

func TestFakeCommandRunner_UnstubbedFails(t *testing.T) {
	t.Parallel()
	r := NewFakeCommandRunner()
	_, err := r.Run(context.Background(), "wg", "show")
	if err == nil {
		t.Fatal("expected error for unstubbed call, got nil")
	}
}

func TestFakeCommandRunner_FailOpen(t *testing.T) {
	t.Parallel()
	r := NewFakeCommandRunner()
	r.SetFailOpen(true)
	out, err := r.Run(context.Background(), "wg", "show")
	if err != nil {
		t.Fatalf("fail-open should swallow err, got %v", err)
	}
	if out != nil {
		t.Errorf("fail-open should return nil bytes, got %q", out)
	}
}

func TestFakeCommandRunner_Calls(t *testing.T) {
	t.Parallel()
	r := NewFakeCommandRunner()
	r.SetFailOpen(true)
	_, _ = r.Run(context.Background(), "ip", "rule", "add", "from", "10.0.0.1", "lookup", "100")
	_, _ = r.RunCombined(context.Background(), "iptables", "-L")

	calls := r.Calls()
	if len(calls) != 2 {
		t.Fatalf("want 2 calls, got %d", len(calls))
	}
	if calls[0].Name != "ip" || len(calls[0].Args) != 6 {
		t.Errorf("call[0] = %+v", calls[0])
	}
	if !calls[1].Combined {
		t.Errorf("call[1].Combined should be true for RunCombined")
	}
}

func TestFakeCommandRunner_ContextCancellation(t *testing.T) {
	t.Parallel()
	r := NewFakeCommandRunner()
	r.Stub("wg show", []byte("x"), nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := r.Run(ctx, "wg", "show")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	// History should NOT include the cancelled call -- ctx is checked first.
	if len(r.Calls()) != 0 {
		t.Errorf("cancelled call should not appear in history, got %d entries", len(r.Calls()))
	}
}

func TestFakeCommandRunner_ErrorPropagation(t *testing.T) {
	t.Parallel()
	r := NewFakeCommandRunner()
	sentinel := errors.New("simulated exit 1")
	r.Stub("iptables -t nat -A POSTROUTING -j MASQUERADE", nil, sentinel)

	_, err := r.Run(context.Background(), "iptables", "-t", "nat", "-A", "POSTROUTING", "-j", "MASQUERADE")
	if !errors.Is(err, sentinel) {
		t.Fatalf("want sentinel error, got %v", err)
	}
}

func TestFakeCommandRunner_Reset(t *testing.T) {
	t.Parallel()
	r := NewFakeCommandRunner()
	r.Stub("a b", []byte("x"), nil)
	_, _ = r.Run(context.Background(), "a", "b")
	r.Reset()
	if calls := r.Calls(); len(calls) != 0 {
		t.Errorf("Reset() should clear history, got %d calls", len(calls))
	}
	_, err := r.Run(context.Background(), "a", "b")
	if err == nil {
		t.Errorf("Reset() should clear stubs, got nil err on previously-stubbed call")
	}
}
