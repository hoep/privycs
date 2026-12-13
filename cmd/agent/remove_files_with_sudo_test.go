package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestRemoveFilesWithSudo_RunsRmForAllPaths(t *testing.T) {
	var got []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		got = append(got, name+" "+strings.Join(args, " "))
		return uc3WgHandlersTrue()
	})
	if err := removeFilesWithSudo("/etc/openvpn/overlays/x.conf", "/etc/openvpn/overlays/x-auth.txt"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "rm -f -- /etc/openvpn/overlays/x.conf /etc/openvpn/overlays/x-auth.txt"
	if len(got) != 1 || got[0] != want {
		t.Fatalf("calls = %v, want [%s]", got, want)
	}
}

func TestRemoveFilesWithSudo_NoPathsRunsNothing(t *testing.T) {
	called := false
	uc3WgHandlersSwapExec(t, func(string, ...string) *exec.Cmd { called = true; return uc3WgHandlersTrue() })
	if err := removeFilesWithSudo(); err != nil || called {
		t.Fatalf("err=%v called=%v, want nil and no command", err, called)
	}
}

func TestRemoveFilesWithSudo_ReportsFailure(t *testing.T) {
	uc3WgHandlersSwapExec(t, func(string, ...string) *exec.Cmd {
		return uc3WgHandlersStderr("rm: cannot remove: Operation not permitted")
	})
	err := removeFilesWithSudo("/etc/wireguard/a.conf")
	if err == nil || !strings.Contains(err.Error(), "Operation not permitted") {
		t.Fatalf("err = %v, want it to carry rm's message", err)
	}
}
