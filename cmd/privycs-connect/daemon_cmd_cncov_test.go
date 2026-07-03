package main

import (
	"os/exec"
	"testing"
)

// ----------------------------------------------------------------------------
// daemon_cmd.go
// ----------------------------------------------------------------------------
//
// cmdDaemonStart and cmdIPC call os.Exit(1) on essentially every reachable
// branch in a test environment (no root privileges / no daemon listening on
// unixSocketPath), and cmdDaemonStart's root branch runs the blocking daemon
// loop (RunDaemon). Both are explicitly excluded by the test-writing rules
// (must not call os.Exit-triggering paths or blocking loops from a test, as
// that would kill/hang the whole test binary), so only the one safe,
// non-exiting branch of cmdDaemonService ("status") is exercised here.

func cn1DaemCmdFakeExecOK(name string, args ...string) *exec.Cmd {
	return exec.Command("true")
}

func TestCN1DaemCmdCmdDaemonServiceStatus(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1DaemCmdFakeExecOK

	// The "status" action only calls daemonServiceStatus (which we've made
	// safe via the execCommand swap above) and prints a message; it is the
	// only cmdDaemonService branch that does not call os.Exit.
	cmdDaemonService([]string{"status"})
}
