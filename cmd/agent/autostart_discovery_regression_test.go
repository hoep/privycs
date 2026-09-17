package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Autostart discovery returned an EMPTY LIST ON EVERY HOST for as long as it
// existed, and said nothing about it.
//
// GetAutostartInterfaces ran `systemctl list-unit-files 'wg-quick@*.service'
// --state=enabled`. That command lists unit FILES. An enabled template INSTANCE is
// not a file: the only file is the template `wg-quick@.service`, whose state is
// "indirect", so `--state=enabled` filtered it out and nothing else matched.
// Verified on systemd 257 with seven enabled instances present -- the command
// printed nothing and exited 0.
//
// StartAutostartInterfaces iterates that list, so the boot-autostart recovery could
// never start anything. On 2026-09-16 the site2site host booted without wg0. The
// recovery logged "checking interfaces systemd should have started" at boot+60s,
// produced no further line, and seven site tunnels stayed down for 12 minutes until
// the interface was started by hand. The gateway's own inventory said
// `systemd_enabled = true` throughout -- IsSystemdEnabled probes ONE instance and
// therefore always worked. Discovery was the only broken half, and the two halves
// disagreed silently.
//
// The old tests passed. They mocked execCommand and fed the parser lines real
// systemctl never emits, which tested the parser and not the premise.

// wantsTree builds a fake systemd root containing the given unit symlink names
// under multi-user.target.wants and points discovery at it.
func wantsTree(t *testing.T, units ...string) {
	t.Helper()
	root := t.TempDir()
	wants := filepath.Join(root, "multi-user.target.wants")
	if err := os.MkdirAll(wants, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for _, u := range units {
		if err := os.WriteFile(filepath.Join(wants, u), []byte("[Unit]\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", u, err)
		}
	}
	prev := systemdWantsRoot
	systemdWantsRoot = root
	t.Cleanup(func() { systemdWantsRoot = prev })
}

// TestAutostartDiscoveryFindsEnabledInstances reproduces the production layout that
// the old implementation could not see: the template unit file alongside its enabled
// instances. Discovery must return the INSTANCES and ignore the template.
func TestAutostartDiscoveryFindsEnabledInstances(t *testing.T) {
	wantsTree(t,
		"wg-quick@.service", // the template itself -- state "indirect", not an interface
		"wg-quick@wg0.service",
		"wg-quick@wgRouter1.service",
		"wg-quick@wg_DC1_US.service",
		"awg-quick@awgShield1.service",
	)

	w := &WebSocketAgent{}
	got, err := w.GetAutostartInterfaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got) == 0 {
		t.Fatal("discovery returned an empty list although four instances are enabled;" +
			" this is the 2026-09-16 failure -- the boot recovery iterates this list and" +
			" so could not start anything, while reporting nothing")
	}

	want := []string{"awgShield1", "wg0", "wgRouter1", "wg_DC1_US"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("interfaces[%d] = %q, want %q (full: %v -- sorted order is part of the contract)",
				i, got[i], want[i], got)
		}
	}
}

// TestAutostartDiscoveryIgnoresBareTemplate pins that the template symlink alone
// yields nothing. It must not be mistaken for an interface named "" -- a start
// attempt on `wg-quick@` would be a systemd error on every boot.
func TestAutostartDiscoveryIgnoresBareTemplate(t *testing.T) {
	wantsTree(t, "wg-quick@.service", "awg-quick@.service")

	w := &WebSocketAgent{}
	got, err := w.GetAutostartInterfaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("template-only tree yielded %v, want nothing", got)
	}
}

// TestAutostartDiscoveryHandlesHyphenatedNames pins a name with a hyphen. systemd
// writes such an instance symlink literally (wg-quick@wg-test.service, observed in
// production), so trimming the prefix must not stop at the first hyphen.
func TestAutostartDiscoveryHandlesHyphenatedNames(t *testing.T) {
	wantsTree(t, "wg-quick@wg-test.service")

	w := &WebSocketAgent{}
	got, err := w.GetAutostartInterfaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "wg-test" {
		t.Errorf("got %v, want [wg-test]", got)
	}
}

// TestAutostartDiscoveryEmptyTreeIsNotAnError pins that a host with nothing enabled
// is a legitimate state, not a failure -- but see the Info log in the
// implementation: an empty result is now stated out loud, because silence is what
// hid this for two weeks.
func TestAutostartDiscoveryEmptyTreeIsNotAnError(t *testing.T) {
	wantsTree(t)

	w := &WebSocketAgent{}
	got, err := w.GetAutostartInterfaces()
	if err != nil {
		t.Fatalf("an empty tree must not be an error, got %v", err)
	}
	if got == nil {
		t.Error("returned a nil slice; callers range over it, so an empty slice is the contract")
	}
	if len(got) != 0 {
		t.Errorf("got %v, want nothing", got)
	}
}

// TestAutostartDiscoveryScansAllWantsTargets pins that discovery is not hard-wired to
// multi-user.target: an instance enabled into a different target is still enabled.
func TestAutostartDiscoveryScansAllWantsTargets(t *testing.T) {
	root := t.TempDir()
	for target, unit := range map[string]string{
		"multi-user.target.wants":     "wg-quick@wg0.service",
		"network-online.target.wants": "wg-quick@wg1.service",
	} {
		dir := filepath.Join(root, target)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
		if err := os.WriteFile(filepath.Join(dir, unit), []byte("[Unit]\n"), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	prev := systemdWantsRoot
	systemdWantsRoot = root
	t.Cleanup(func() { systemdWantsRoot = prev })

	w := &WebSocketAgent{}
	got, err := w.GetAutostartInterfaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 || got[0] != "wg0" || got[1] != "wg1" {
		t.Errorf("got %v, want [wg0 wg1] -- an instance enabled into another target was missed", got)
	}
}

// ---------------------------------------------------------------------------
// Deferring to a systemd job that is still queued
// ---------------------------------------------------------------------------
//
// Fixing discovery introduced a new hazard: the recovery now actually starts
// interfaces, 60 seconds after boot. On 2026-09-03 wg-quick@ started 121 seconds
// into the boot because systemd-networkd-wait-online sat out its full timeout. Had
// the recovery worked then, it would have won that race, and systemd's later attempt
// would have failed with `wg-quick: "wg0" already exists` -- a working tunnel
// reported as a failed service, which is precisely the misleading state that sent
// that investigation after the wrong end.

func TestSystemdJobPendingReadsTheJobProperty(t *testing.T) {
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if Uc9AutostartHasArg("Job", args) {
			return Uc9AutostartEcho("4711")
		}
		return Uc9AutostartTrue()
	})

	if !systemdJobPending("wg-quick@wg0.service") {
		t.Error("a non-empty Job property means systemd still has work queued for the unit")
	}
}

func TestSystemdJobPendingEmptyMeansNoJob(t *testing.T) {
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc9AutostartEcho("")
	})

	if systemdJobPending("wg-quick@wg0.service") {
		t.Error("an empty Job property means systemd is done with the unit")
	}
}

// TestSystemdJobPendingUnreadableCountsAsNoJob pins the safe direction of the
// unknown: if systemctl cannot be queried, assuming a job IS pending would defer the
// recovery for the full timeout on every such host -- the opposite of its purpose.
func TestSystemdJobPendingUnreadableCountsAsNoJob(t *testing.T) {
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc9AutostartFalse()
	})

	if systemdJobPending("wg-quick@wg0.service") {
		t.Error("an unreadable answer must not be treated as a pending job")
	}
}

func TestWaitForPendingSystemdJobReturnsImmediatelyWithoutJob(t *testing.T) {
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc9AutostartEcho("")
	})

	start := time.Now()
	if waitForPendingSystemdJob("wg-quick@wg0.service", time.Minute) {
		t.Error("reported a pending job where none exists")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("waited %s although no job was pending; the common case must cost one probe", elapsed)
	}
}

// TestWaitForPendingSystemdJobWaitsThenProceeds pins that a job which clears is
// waited out and reported, so the caller can re-check whether systemd did the work.
func TestWaitForPendingSystemdJobWaitsThenProceeds(t *testing.T) {
	prev := systemdJobPollInterval
	systemdJobPollInterval = time.Millisecond
	t.Cleanup(func() { systemdJobPollInterval = prev })

	calls := 0
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if Uc9AutostartHasArg("Job", args) {
			calls++
			if calls < 3 {
				return Uc9AutostartEcho("4711") // still queued
			}
			return Uc9AutostartEcho("") // systemd finished
		}
		return Uc9AutostartTrue()
	})

	if !waitForPendingSystemdJob("wg-quick@wg0.service", 5*time.Second) {
		t.Error("a job that was pending must be reported, so the caller re-checks the interface")
	}
	if calls < 3 {
		t.Errorf("gave up after %d probes; it must keep polling until the job clears", calls)
	}
}

// TestWaitForPendingSystemdJobGivesUpAtTheDeadline pins that a job which never
// clears does not block the recovery forever -- the interface still gets started.
func TestWaitForPendingSystemdJobGivesUpAtTheDeadline(t *testing.T) {
	prev := systemdJobPollInterval
	systemdJobPollInterval = time.Millisecond
	t.Cleanup(func() { systemdJobPollInterval = prev })

	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if Uc9AutostartHasArg("Job", args) {
			return Uc9AutostartEcho("4711") // never clears
		}
		return Uc9AutostartTrue()
	})

	start := time.Now()
	if !waitForPendingSystemdJob("wg-quick@wg0.service", 50*time.Millisecond) {
		t.Error("a pending job must still be reported when the wait times out")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("waited %s past a 50ms deadline", elapsed)
	}
}

// TestSystemdJobWaitTimeoutCoversObservedBootDelay pins the constant against the
// measurement it was chosen from: wg-quick@wg0 started 121 seconds into the boot on
// 2026-09-03. A timeout below that would make the recovery win the race it is
// supposed to lose.
func TestSystemdJobWaitTimeoutCoversObservedBootDelay(t *testing.T) {
	const observedBootDelay = 121 * time.Second
	if systemdJobWaitTimeout <= observedBootDelay {
		t.Errorf("systemdJobWaitTimeout = %s, must exceed the observed %s boot delay",
			systemdJobWaitTimeout, observedBootDelay)
	}
}
