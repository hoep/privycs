package main

import (
	"os/exec"
	"strings"
	"testing"
)

// GUARANTEE: both ends of an exit veth pair get the shielded client MTU, the
// namespace end inside its namespace. A veth larger than the client MTU makes
// the host emit misrouted ICMP "fragmentation needed" (see overlayVethMTU).
func TestApplyOverlayVethMTU_SetsBothEnds(t *testing.T) {
	var calls []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return uc3WgHandlersTrue()
	})

	applyOverlayVethMTU("ns-AT-X", "v0-7", "v1-7")

	want := []string{
		"ip link set v0-7 mtu 1280",
		"ip netns exec ns-AT-X ip link set v1-7 mtu 1280",
	}
	if strings.Join(calls, "|") != strings.Join(want, "|") {
		t.Fatalf("calls = %q, want %q", calls, want)
	}
}

// GUARANTEE: a failing MTU command is not fatal; the second end is still set.
func TestApplyOverlayVethMTU_FailureContinues(t *testing.T) {
	n := 0
	uc3WgHandlersSwapExec(t, func(string, ...string) *exec.Cmd {
		n++
		return exec.Command("false")
	})
	applyOverlayVethMTU("ns-AT-X", "v0-7", "v1-7")
	if n != 2 {
		t.Fatalf("want 2 attempts, got %d", n)
	}
}
