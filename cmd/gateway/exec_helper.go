package main

import "os/exec"

// execCommand and execCommandContext wrap the stdlib constructors so tests can swap
// them to mock subprocess execution (iptables, mount, ip route, package managers,
// etc.) without running real system commands. They default to the stdlib functions,
// so production behavior is byte-for-byte identical to a direct exec.Command call.
var (
	execCommand        = exec.Command
	execCommandContext = exec.CommandContext
)
