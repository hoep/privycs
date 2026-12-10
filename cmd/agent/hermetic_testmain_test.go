package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestMain installs a hermetic default for the agent's network-namespace
// enumeration so unit tests never depend on -- or leak goroutines against --
// the host's live VPN namespaces.
//
// Why this is needed: the WebSocket metrics collector's latency path
// (collectNamespaceLatenciesSync) runs `ip netns list` and, for every ns-*
// namespace it finds, spawns ns-checker / exec-based health-check goroutines.
// Those goroutines read the package-level exec primitive vars (execCommand,
// execCommandContext). The DI-based unit tests swap those same vars (restoring
// via t.Cleanup). On a machine that actually has ns-* namespaces -- a live VPN
// server or a developer box running the product -- a collector started by
// metrics_collection_test.go leaks latency goroutines that read the vars while
// a later test writes them, which the race detector flags. A clean CI runner
// has no ns-* namespaces, so `ip netns list` is empty there and the path
// returns early; this stub makes every machine behave like the clean runner.
//
// Only the namespace-enumeration command is intercepted; every other runCommand
// call passes through to the real implementation, so no test behavior changes.
//
// Separately, the ns-checker health-check subprocess is neutralized: in a test
// binary, `execCommand(selfPath, "--ns-checker")` would re-exec the *test*
// binary (which does not honor that flag and would instead re-run the whole
// suite as a child process) and then block on a PING/PONG handshake Scan that
// never returns PONG. That keeps the collector's latency goroutines alive far
// beyond any join bound, which is the other half of the cross-test race. We
// make that one re-exec fail fast so start() returns immediately and the
// latency goroutines are promptly joinable. Real system commands are untouched.
func TestMain(m *testing.M) {
	// A full WebSocketAgent constructed in a unit test must not spawn its
	// long-lived overlay-startup / health-recovery goroutines: they block on a
	// 60s config-sync wait and a 2-min sleep, then read the shared exec vars,
	// leaking readers that race the DI-based var-swap tests.
	startAgentBackgroundLoops = false

	// The TOFU signing-key pin must never read or write the host's real file
	// next to /opt/privycs/config/privycs.json. Point it at a temp dir for the
	// whole run (tests that pin set their own path per test).
	pinDir, err := os.MkdirTemp("", "privycs-agent-pin-")
	if err != nil {
		panic(err)
	}
	pinnedSigningKeyPathOverride = pinDir + "/" + pinnedSigningKeyFileName

	realRun := runCommand
	runCommand = func(name string, args ...string) (string, error) {
		if strings.Contains(name+" "+strings.Join(args, " "), "netns list") {
			return "", nil
		}
		return realRun(name, args...)
	}

	realExec := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == "--ns-checker" {
				// #nosec G204 -- constant, no external input; fast-fail stub
				return exec.Command("false")
			}
		}
		// Empty namespace enumeration for BOTH callers: the metrics collector
		// enumerates ns-* namespaces via execCommand("ip","netns","list") (in
		// collectNamespaceWireGuardDump) as well as via runCommand (stubbed
		// above). On a live VPN host that yields real interfaces -> latency
		// jobs -> leaked exec goroutines that race the DI tests. Return empty.
		if name == "ip" && len(args) >= 2 && args[0] == "netns" && args[1] == "list" {
			// #nosec G204 -- constant, no external input; empty-output stub
			return exec.Command("true")
		}
		// Keep the WireGuard cache empty in tests: `wg show` on a live VPN host
		// returns real interfaces/peers, which the metrics collector then feeds
		// into its latency path (collectAllLatenciesBatch), spawning per-peer
		// exec goroutines that read the swappable primitives and leak past the
		// collector. An empty cache means zero latency jobs, so the collector's
		// collect cycle finishes promptly and Stop() drains it cleanly. Tests
		// that exercise wg parsing swap execCommand themselves and are unaffected.
		if name == "wg" || name == "awg" {
			// #nosec G204 -- constant, no external input; empty-output stub
			return exec.Command("true")
		}
		return realExec(name, args...)
	}

	code := m.Run()
	_ = os.RemoveAll(pinDir)
	os.Exit(code)
}
