// Package testutil houses cross-package test infrastructure: fakes, builders,
// and seam types that production code accepts so unit tests can replace them
// without spawning subprocesses or touching real databases. It is deliberately
// kept out of the `internal/` tree so cmd/agent, cmd/gateway and pkg/* can all
// import it.
//
// Phase C of docs/test_coverage_plan.md: the goal is to make Phase D-F (which
// will write the bulk of the new tests) cheap and uniform; if every package
// rolls its own fake exec runner the tests become un-maintainable.
package testutil

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// CommandRunner is the seam production code accepts so unit tests can replace
// real shell-outs (wg, ip, swanctl, systemctl, iptables...) with pre-canned
// responses. Production wires up OSCommandRunner; tests wire up FakeCommandRunner.
//
// Methods return raw stdout to match the most common caller shape:
//
//	out, err := runner.Run(ctx, "wg", "show", "wg0")
//	if err != nil { ... }
//	parsePeers(out)
//
// Where the caller needs combined stdout+stderr (typical when the command
// writes diagnostics to stderr on success), use RunCombined.
//
// The interface intentionally omits live-streaming I/O variants -- those are
// rare in this codebase and easy to add later without a breaking change.
type CommandRunner interface {
	// Run executes name+args and returns stdout. On non-zero exit, err
	// wraps the *exec.ExitError so callers can type-assert if needed.
	Run(ctx context.Context, name string, args ...string) ([]byte, error)

	// RunCombined returns stdout+stderr interleaved -- the moral
	// equivalent of cmd.CombinedOutput().
	RunCombined(ctx context.Context, name string, args ...string) ([]byte, error)
}

// FakeCommandRunner is the test double for CommandRunner. Tests pre-register
// command -> response pairs and the fake replays them in order on each call.
//
//	fake := testutil.NewFakeCommandRunner()
//	fake.Stub("wg show wg0 dump", []byte("peerkey1\t...\n"), nil)
//	out, err := fake.Run(ctx, "wg", "show", "wg0", "dump")
//
// On lookup miss, Run returns an error that names the missing key so test
// failures point at the missing stub immediately.
//
// The fake is safe for concurrent use because production code shells out
// from many goroutines (interface monitor, peer collector, route refresher).
type FakeCommandRunner struct {
	mu       sync.Mutex
	stubs    map[string][]stubResponse
	history  []FakeCall
	failOpen bool // when true, unstubbed calls return ("", nil) instead of error
}

type stubResponse struct {
	out []byte
	err error
}

// FakeCall is the observable side of every Run/RunCombined invocation so tests
// can assert "was systemctl restart wg-quick@wg0 ever called?".
type FakeCall struct {
	Name     string
	Args     []string
	Combined bool // true if invoked via RunCombined
}

// NewFakeCommandRunner returns an empty fake. By default unstubbed calls fail.
func NewFakeCommandRunner() *FakeCommandRunner {
	return &FakeCommandRunner{stubs: make(map[string][]stubResponse)}
}

// SetFailOpen flips the unstubbed-call behaviour: when true, missing stubs
// return ("", nil) -- useful when a unit test only cares about one specific
// command but the code under test fires many.
func (f *FakeCommandRunner) SetFailOpen(b bool) { f.failOpen = b }

// Stub registers a single response for the next matching call. Multiple calls
// to Stub for the same key queue up responses returned in FIFO order, so tests
// can simulate "first call fails, retry succeeds" patterns.
//
// Key is "name arg1 arg2 ..." separated by single spaces. This matches how
// debug logs and CLI examples spell commands, making tests human-readable.
func (f *FakeCommandRunner) Stub(commandLine string, out []byte, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stubs[commandLine] = append(f.stubs[commandLine], stubResponse{out: out, err: err})
}

// Calls returns a snapshot of every call made so far in invocation order.
// The returned slice is independent of the fake's internal state.
func (f *FakeCommandRunner) Calls() []FakeCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]FakeCall, len(f.history))
	copy(out, f.history)
	return out
}

// Reset clears stubs and history. Useful in table-driven tests where each
// subtest wants a clean slate.
func (f *FakeCommandRunner) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stubs = make(map[string][]stubResponse)
	f.history = nil
}

func (f *FakeCommandRunner) consume(name string, args []string, combined bool) ([]byte, error) {
	key := name
	if len(args) > 0 {
		key = name + " " + strings.Join(args, " ")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.history = append(f.history, FakeCall{Name: name, Args: args, Combined: combined})
	queue, ok := f.stubs[key]
	if !ok || len(queue) == 0 {
		if f.failOpen {
			return nil, nil
		}
		return nil, fmt.Errorf("testutil.FakeCommandRunner: no stub for %q", key)
	}
	resp := queue[0]
	f.stubs[key] = queue[1:]
	return resp.out, resp.err
}

// Run implements CommandRunner.
func (f *FakeCommandRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return f.consume(name, args, false)
}

// RunCombined implements CommandRunner.
func (f *FakeCommandRunner) RunCombined(ctx context.Context, name string, args ...string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return f.consume(name, args, true)
}

// ErrUnstubbed is the sentinel error returned for missing stubs when the fake
// is not in fail-open mode. Tests can errors.Is on it to assert "this code
// path didn't hit the runner at all".
var ErrUnstubbed = errors.New("testutil: command not stubbed")
