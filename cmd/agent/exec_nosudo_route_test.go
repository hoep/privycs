package main

import (
	"os/exec"
	"testing"
)

// routeNoSudoThroughExecCommand makes execCommandWithoutSudo call whatever
// execCommand is at call time, so tests that mock execCommand also cover the
// commands that deliberately run without sudo (and keep their call order).
func routeNoSudoThroughExecCommand(t *testing.T) {
	t.Helper()
	orig := execCommandWithoutSudo
	t.Cleanup(func() { execCommandWithoutSudo = orig })
	execCommandWithoutSudo = func(name string, args ...string) *exec.Cmd { return execCommand(name, args...) }
}

// openssl dhparam and openvpn --genkey write into the agent user's temp file.
// Run through sudo, root may not open that file (fs.protected_regular), so
// both must run without sudo; only mv and chmod need it.
func TestPKIKeyGenerationRunsWithoutSudo(t *testing.T) {
	origSudo, origNoSudo := execCommand, execCommandWithoutSudo
	t.Cleanup(func() { execCommand, execCommandWithoutSudo = origSudo, origNoSudo })

	var sudoCalls, plainCalls []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		sudoCalls = append(sudoCalls, name)
		return exec.Command("true")
	}
	execCommandWithoutSudo = func(name string, args ...string) *exec.Cmd {
		plainCalls = append(plainCalls, name)
		return exec.Command("true")
	}

	if err := generateDHParams(GetPKIPaths("nosudo-dh")); err != nil {
		t.Fatalf("generateDHParams: %v", err)
	}
	if err := generateTLSAuthKey(GetPKIPaths("nosudo-ta")); err != nil {
		t.Fatalf("generateTLSAuthKey: %v", err)
	}
	for _, name := range sudoCalls {
		if name == "openssl" || name == "openvpn" {
			t.Fatalf("%s ran through sudo; sudo calls: %v", name, sudoCalls)
		}
	}
	if len(plainCalls) != 2 || plainCalls[0] != "openssl" || plainCalls[1] != "openvpn" {
		t.Fatalf("plain calls = %v, want [openssl openvpn]", plainCalls)
	}
}
