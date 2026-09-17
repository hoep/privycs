package wireguard

import (
	"os"
	"path/filepath"
	"testing"
)

// The snapshot's completeness flag rested on a premise that is systematically wrong
// on a container: "the amneziawg module is loaded, therefore AWG tooling is present
// here, therefore an `awg show` error is a real enumeration failure".
//
// /proc/modules inside an LXC container lists the HOST's modules. A Proxmox host
// with amneziawg loaded for one container makes every container on it report the
// module as present. On the site2site container -- no awg installed, amneziawg
// visible from the host -- that logged
//
//	agent: 'awg show interfaces' failed with module loaded:
//	exec: "awg": executable file not found in $PATH (snapshot marked incomplete)
//
// once a second: 86374 lines in 24 hours, 22.8% of that agent's whole log volume.
//
// The noise was the smaller half. Every one of those set complete = false, and the
// gateway skips the "interface is set to autostart and is not active" notification
// for an incomplete snapshot (websocket_interface_handlers.go) and never down-flips
// an absent interface to inactive. So that alert could never fire on the one host
// that keeps failing to bring its tunnel up at boot.
//
// An AWG interface cannot exist without `awg` -- that is what creates it. So the
// tool's absence is authoritatively "no AWG interfaces here", not a failure.

// withPATH points PATH at dir for the duration of the test.
func withPATH(t *testing.T, dir string) {
	t.Helper()
	prev := os.Getenv("PATH")
	if err := os.Setenv("PATH", dir); err != nil {
		t.Fatalf("setenv PATH: %v", err)
	}
	t.Cleanup(func() { _ = os.Setenv("PATH", prev) })
}

func TestAwgToolInstalledFalseWhenAbsent(t *testing.T) {
	withPATH(t, t.TempDir())

	if awgToolInstalled() {
		t.Error("reported awg as installed with an empty PATH;" +
			" this is the site2site container, where the module is visible from the" +
			" Proxmox host but no awg tooling exists")
	}
}

func TestAwgToolInstalledTrueWhenPresent(t *testing.T) {
	dir := t.TempDir()
	// An executable file named awg is all LookPath requires.
	if err := os.WriteFile(filepath.Join(dir, "awg"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write fake awg: %v", err)
	}
	withPATH(t, dir)

	if !awgToolInstalled() {
		t.Error("did not find an executable awg on PATH")
	}
}

// TestAwgToolInstalledIgnoresNonExecutable pins that a non-executable file named awg
// does not count. It cannot create an interface, so it cannot mean AWG is in use.
func TestAwgToolInstalledIgnoresNonExecutable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "awg"), []byte("not a program"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	withPATH(t, dir)

	if awgToolInstalled() {
		t.Error("counted a non-executable file named awg as the installed tool")
	}
}

// TestAwgToolProbeIsIndependentOfTheModule pins the reason this probe exists at all:
// it must not consult /proc/modules, because that file answers a question about the
// host and not about this container. The two probes are allowed to disagree, and on
// the site2site container they must.
func TestAwgToolProbeIsIndependentOfTheModule(t *testing.T) {
	withPATH(t, t.TempDir())

	toolPresent := awgToolInstalled()
	if toolPresent {
		t.Fatal("empty PATH must yield no tool")
	}

	// Whatever the module probe says on the machine running this test, the tool
	// probe's answer above stands. Asserting they CAN differ is the point; the
	// module value itself is environment-dependent and deliberately not asserted.
	modulePresent := amneziaModuleLoaded()
	if modulePresent == toolPresent {
		t.Skip("this host has no amneziawg module loaded either, so the two probes" +
			" happen to agree; the independence they encode is still what matters")
	}
}
