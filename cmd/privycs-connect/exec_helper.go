package main

import (
	"os"
	"os/exec"
)

// osExit is a seam over os.Exit so tests can exercise the CLI command handlers
// (cmdUp/cmdDown/cmdEnroll/cmdStatus/cmdUnenroll/cmdService/cmdProxy/cmdUpdate),
// which os.Exit their error paths. Default is os.Exit, so production behavior is
// identical. A test swaps it for a func that panics with a sentinel and recovers,
// which stops execution at the exit point the same way os.Exit would.
var osExit = os.Exit

// execCommand and execCommandContext wrap the stdlib constructors as
// package-level vars so unit tests can swap them to exercise the ~65 shell-out
// call sites (WireGuard/OpenVPN/IPSec control, routing, killswitch, service
// management) without running real system commands. The default values ARE the
// stdlib functions, so runtime behavior is byte-for-byte identical. Tests must
// restore the original via t.Cleanup and never t.Parallel() while swapped (the
// vars are process-global).
//
// Declared with no build constraint so the vars exist on every platform; the
// windows- and unix-tagged files reference them just like the untagged ones.
var (
	execCommand        = exec.Command
	execCommandContext = exec.CommandContext
)
