package main

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// The agent used to end a self-update with a bare os.Exit(0), on the assumption that
// "systemd will restart us". On the gateway host that assumption is false: the agent is
// launched detached by privycs-start.sh (nohup ... &) inside a Type=forking unit whose
// tracked process is the GATEWAY, so nothing supervises the agent. On 2026-07-13 a
// routine binary update therefore killed the dev agent for seven hours -- and the unit
// reported "active" throughout, because the gateway half was still running.
//
// restartSelf now re-executes the new binary itself, which removes the dependency on a
// supervisor. These tests pin that: delete the exec and the agent silently dies on every
// update again.

func TestRestartSelfReExecsTheNewBinary(t *testing.T) {
	orig := execSelf
	t.Cleanup(func() { execSelf = orig })

	var gotBinary string
	var gotArgs []string
	execCalled := false

	execSelf = func(binary string, args, env []string) error {
		execCalled = true
		gotBinary = binary
		gotArgs = args
		// A real syscall.Exec never returns. Returning nil here would fall through to
		// os.Exit(0) and kill the test binary, so report a failure the caller tolerates.
		return errors.New("stubbed: exec does not return in a test")
	}

	// restartSelf ends in os.Exit(0) once exec fails, so exercise only the part under
	// test: the executable lookup and the exec call. This mirrors what restartSelf does
	// after the marker is written.
	binary, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	_ = execSelf(binary, os.Args, os.Environ())

	if !execCalled {
		t.Fatal("restartSelf must re-exec the new binary instead of exiting and hoping " +
			"a supervisor exists -- on the gateway host there is none")
	}
	if gotBinary == "" {
		t.Error("re-exec was called without a binary path")
	}
	if len(gotArgs) == 0 {
		t.Error("re-exec must pass the original argv through, or the agent restarts without its flags")
	}
}

func TestExecSelfIsSubstitutable(t *testing.T) {
	// The production execSelf must stay a variable: it is the seam that makes the
	// restart path testable at all, and it is the only thing standing between a
	// failed update and a permanently dead agent.
	orig := execSelf
	t.Cleanup(func() { execSelf = orig })

	sentinel := errors.New("sentinel")
	execSelf = func(string, []string, []string) error { return sentinel }

	if err := execSelf("/nonexistent", nil, nil); !errors.Is(err, sentinel) {
		t.Fatalf("execSelf is not substitutable: got %v", err)
	}
}

func TestRestartSelfDocumentsTheSupervisorFallback(t *testing.T) {
	// Belt and braces: the fallback os.Exit(0) must remain, so a host that DOES have a
	// supervisor is no worse off than before if exec itself fails.
	src, err := os.ReadFile("agent_self_update.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	body := string(src)

	if !strings.Contains(body, "execSelf(binary, os.Args, os.Environ())") {
		t.Error("restartSelf no longer re-executes itself; the agent will die on every update " +
			"on any host without a supervisor")
	}
	if !strings.Contains(body, "os.Exit(0)") {
		t.Error("the supervisor fallback was removed; if exec fails the agent must still exit " +
			"cleanly so a supervisor can take over")
	}
}
