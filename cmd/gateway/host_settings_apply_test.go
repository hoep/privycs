package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// fakeHost records every privileged command and answers from a script, so the
// appliers can be driven without touching the machine the tests run on.
type fakeHost struct {
	calls   []string
	replies map[string]string
	fails   map[string]bool
	inputs  map[string]string
}

func newFakeHost(t *testing.T) *fakeHost {
	t.Helper()
	f := &fakeHost{
		replies: map[string]string{},
		fails:   map[string]bool{},
		inputs:  map[string]string{},
	}

	origRunner, origInput := hostCommandRunner, hostCommandWithInput
	t.Cleanup(func() {
		hostCommandRunner, hostCommandWithInput = origRunner, origInput
	})

	hostCommandRunner = func(_ context.Context, name string, args ...string) ([]byte, error) {
		key := strings.TrimSpace(name + " " + strings.Join(args, " "))
		f.calls = append(f.calls, key)
		if f.fails[key] {
			return []byte("simulated failure"), errors.New("exit status 1")
		}
		return []byte(f.replies[key]), nil
	}
	hostCommandWithInput = func(_ context.Context, input, name string, args ...string) ([]byte, error) {
		key := strings.TrimSpace(name + " " + strings.Join(args, " "))
		f.calls = append(f.calls, key)
		f.inputs[key] = input
		if f.fails[key] {
			return []byte("simulated failure"), errors.New("exit status 1")
		}
		return nil, nil
	}
	return f
}

func (f *fakeHost) ran(substr string) bool {
	for _, c := range f.calls {
		if strings.Contains(c, substr) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Timezone
// ---------------------------------------------------------------------------

func TestTimezoneIsValidatedAgainstTheHostsOwnList(t *testing.T) {
	f := newFakeHost(t)
	f.replies["timedatectl show -p Timezone --value"] = "Europe/Vienna"
	f.replies["timedatectl list-timezones"] = "Europe/Berlin\nEurope/Vienna\nUTC"

	if _, err := applyTimezone(context.Background(), "Mars/Olympus"); err == nil {
		t.Fatal("an unknown zone was accepted")
	}
	if f.ran("set-timezone") {
		t.Error("an unknown zone reached set-timezone")
	}
}

func TestTimezoneIsAppliedAndVerified(t *testing.T) {
	f := newFakeHost(t)
	f.replies["timedatectl show -p Timezone --value"] = "Europe/Vienna"
	f.replies["timedatectl list-timezones"] = "Europe/Berlin\nEurope/Vienna"

	// The read-back must return the new value, so the reply flips once set.
	orig := hostCommandRunner
	hostCommandRunner = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		out, err := orig(ctx, name, args...)
		if name == "timedatectl" && len(args) > 1 && args[0] == "set-timezone" {
			f.replies["timedatectl show -p Timezone --value"] = args[1]
		}
		return out, err
	}

	undo, err := applyTimezone(context.Background(), "Europe/Berlin")
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !f.ran("timedatectl set-timezone Europe/Berlin") {
		t.Error("set-timezone was not called")
	}
	if undo == nil {
		t.Fatal("a real change must return an undo")
	}
	if err := undo(context.Background()); err != nil {
		t.Errorf("undo: %v", err)
	}
	if !f.ran("timedatectl set-timezone Europe/Vienna") {
		t.Error("the undo did not restore the previous zone")
	}
}

func TestUnchangedTimezoneTouchesNothing(t *testing.T) {
	f := newFakeHost(t)
	f.replies["timedatectl show -p Timezone --value"] = "Europe/Vienna"

	undo, err := applyTimezone(context.Background(), "Europe/Vienna")
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if undo != nil {
		t.Error("a no-op must report no undo; reverting it would be a change of its own")
	}
	if f.ran("set-timezone") || f.ran("list-timezones") {
		t.Error("an unchanged value reached the host")
	}
}

func TestTimezoneThatDoesNotTakeIsReportedAsFailure(t *testing.T) {
	f := newFakeHost(t)
	f.replies["timedatectl show -p Timezone --value"] = "Europe/Vienna"
	f.replies["timedatectl list-timezones"] = "Europe/Berlin\nEurope/Vienna"
	// set-timezone "succeeds" but the read-back never changes.

	_, err := applyTimezone(context.Background(), "Europe/Berlin")
	if err == nil {
		t.Fatal("exit 0 was taken as proof the host changed")
	}
	if !strings.Contains(err.Error(), "did not take") {
		t.Errorf("error = %v, want a did-not-take message", err)
	}
}

// ---------------------------------------------------------------------------
// Hostname
// ---------------------------------------------------------------------------

func TestHostnameValidation(t *testing.T) {
	for _, bad := range []string{
		"", "-leading", "trailing-", "has space", "has_underscore",
		"semi;colon", "pipe|d", "$(whoami)", strings.Repeat("a", 254),
	} {
		if err := validateHostname(bad); err == nil {
			t.Errorf("validateHostname(%q) accepted it", bad)
		}
	}
	for _, good := range []string{"privycs-dev", "gw01", "a", "host.example.com"} {
		if err := validateHostname(good); err != nil {
			t.Errorf("validateHostname(%q) = %v", good, err)
		}
	}
}

func TestHostnameChangeKeepsHostsFileInStep(t *testing.T) {
	f := newFakeHost(t)
	f.replies["hostnamectl hostname"] = "old-host"
	f.replies["grep -c ^127.0.1.1 /etc/hosts"] = "1"

	orig := hostCommandRunner
	hostCommandRunner = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		out, err := orig(ctx, name, args...)
		if name == "hostnamectl" && len(args) > 1 && args[0] == "set-hostname" {
			f.replies["hostnamectl hostname"] = args[1]
		}
		return out, err
	}

	undo, err := applyHostname(context.Background(), "new-host")
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !f.ran("hostnamectl set-hostname new-host") {
		t.Error("set-hostname was not called")
	}
	if !f.ran("sed -i") {
		t.Error("/etc/hosts was not updated; a hostname that does not resolve " +
			"locally makes every sudo call wait for a DNS timeout")
	}
	if undo == nil {
		t.Fatal("a real change must return an undo")
	}
}

func TestHostnameRevertsWhenHostsFileFails(t *testing.T) {
	f := newFakeHost(t)
	f.replies["hostnamectl hostname"] = "old-host"
	f.replies["grep -c ^127.0.1.1 /etc/hosts"] = "1"
	f.fails["sed -i s/^127\\.0\\.1\\.1.*/127.0.1.1\\tnew-host/ /etc/hosts"] = true

	if _, err := applyHostname(context.Background(), "new-host"); err == nil {
		t.Fatal("a failed /etc/hosts update was reported as success")
	}
	if !f.ran("hostnamectl set-hostname old-host") {
		t.Error("the hostname was not put back after /etc/hosts failed")
	}
}

// TestRealHostCommandsAreRefusedFromTests pins the guard that exists because this
// suite once renamed the development host.
//
// A handler test exercised the settings endpoint with its own payload -- hostname
// "new-host", timezone "UTC" -- and the appliers ran the real commands against the
// machine the tests were running on. The suite passed. The guard turns that into a
// failed test instead of a renamed host.
func TestRealHostCommandsAreRefusedFromTests(t *testing.T) {
	// Deliberately NOT installing a fake: this exercises the real runners.
	//
	// The commands below are read-only on purpose. An earlier version of this test
	// asked for "hostnamectl set-hostname wrong", which is a loaded gun: verifying
	// the guard by removing it then renames the machine, which is exactly what
	// happened. A test for a safety net must not be the thing that needs the net.
	if _, err := hostCommandRunner(context.Background(), "hostnamectl", "hostname"); err == nil {
		t.Fatal("a real privileged command ran from a test binary")
	} else if !errors.Is(err, errHostCommandInTest) {
		t.Errorf("error = %v, want errHostCommandInTest", err)
	}

	if _, err := hostCommandWithInput(context.Background(), "x", "tee", "/dev/null"); err == nil {
		t.Fatal("a real privileged write ran from a test binary")
	} else if !errors.Is(err, errHostCommandInTest) {
		t.Errorf("error = %v, want errHostCommandInTest", err)
	}
}

// TestAppliersFailClosedWithoutAFake: an applier reached without a fake must fail,
// never silently report success.
func TestAppliersFailClosedWithoutAFake(t *testing.T) {
	// Values chosen so that even a broken guard cannot apply anything: the
	// timezone is not a real zone, and the hostname read comes first and fails.
	if err := applySystemHostSettings(context.Background(),
		&SystemSettings{Hostname: "privycs-dev", Timezone: "Mars/Olympus"}); err == nil {
		t.Error("applySystemHostSettings reported success with no fake installed")
	}
	if err := applySecurityHostSettings(context.Background(),
		&SecuritySettings{SSHKeyAuthentication: true}); err == nil {
		t.Error("applySecurityHostSettings reported success with no fake installed")
	}
}
