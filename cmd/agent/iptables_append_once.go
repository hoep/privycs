package main

import "os/exec"

// execAppendOnce returns the command for an `iptables|ip6tables ... -A CHAIN
// rule` call (also inside `ip netns exec NS ...`), or a no-op when the same
// rule already exists (checked with -C).
//
// `-A` never fails on an existing rule, it appends a second copy. Call sites
// that ran `-A` on every setup, recovery and agent start (with "ignore if
// already exists") therefore stacked copies, and a host whose boot restore
// loads rules.v4 got one more per reboot. A later -D removed only one copy,
// so a deleted exit or namespace kept its NAT and FORWARD rules.
func execAppendOnce(name string, args ...string) *exec.Cmd {
	for i, a := range args {
		if a != "-A" {
			continue
		}
		check := append([]string(nil), args...)
		check[i] = "-C"
		// #nosec G204 -- same argv as the caller's own append, verb swapped
		if execCommand(name, check...).Run() == nil {
			return execCommand("true")
		}
		break
	}
	return execCommand(name, args...) // #nosec G204 -- caller-built argv
}
