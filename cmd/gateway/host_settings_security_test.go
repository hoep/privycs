package main

import (
	"context"
	"strings"
	"testing"
)

// sshHost scripts a host whose sshd reports the given password-auth state.
func sshHost(t *testing.T, passwordAuth bool, withKey bool) *fakeHost {
	t.Helper()
	f := newFakeHost(t)
	state := "no"
	if passwordAuth {
		state = "yes"
	}
	f.replies["sshd -T"] = "port 22\npasswordauthentication " + state + "\npermitrootlogin no"
	if withKey {
		f.replies["sh -c cat /root/.ssh/authorized_keys /home/*/.ssh/authorized_keys 2>/dev/null"] =
			"ssh-ed25519 AAAAC3Nz operator@workstation"
	}
	return f
}

// TestKeyOnlySSHRefusesWithoutAKey is the guard that matters. Turning off password
// authentication on a host where nobody has installed a key locks every operator
// out, and the request that did it would return 200.
func TestKeyOnlySSHRefusesWithoutAKey(t *testing.T) {
	f := sshHost(t, true, false) // password auth on, no key anywhere

	_, err := applySSHKeyOnlyAuth(context.Background(), true)
	if err == nil {
		t.Fatal("key-only SSH was enabled on a host with no authorized_keys")
	}
	if !strings.Contains(err.Error(), "lock every operator out") {
		t.Errorf("error = %v, want the lockout refusal", err)
	}
	if f.ran("tee") || f.ran("systemctl reload") {
		t.Error("the refusal still touched the host")
	}
}

// TestKeyOnlySSHTestsTheConfigBeforeReloading pins the order that prevents a
// malformed configuration from reaching the running daemon.
func TestKeyOnlySSHTestsTheConfigBeforeReloading(t *testing.T) {
	f := sshHost(t, true, true)
	f.fails["sshd -t"] = true

	_, err := applySSHKeyOnlyAuth(context.Background(), true)
	if err == nil {
		t.Fatal("a configuration sshd rejected was accepted")
	}
	if !strings.Contains(err.Error(), "nothing was reloaded") {
		t.Errorf("error = %v, want the nothing-was-reloaded message", err)
	}
	if f.ran("systemctl reload ssh") {
		t.Error("sshd was reloaded with a configuration it had rejected")
	}
	if !f.ran("rm -f " + sshAuthDropIn) {
		t.Error("the rejected drop-in was left on disk")
	}
	// The order itself: the test must come before any reload.
	testAt, reloadAt := -1, -1
	for i, c := range f.calls {
		if c == "sshd -t" && testAt < 0 {
			testAt = i
		}
		if strings.HasPrefix(c, "systemctl reload") && reloadAt < 0 {
			reloadAt = i
		}
	}
	if testAt < 0 {
		t.Error("sshd -t was never run")
	}
	if reloadAt >= 0 && reloadAt < testAt {
		t.Error("the reload happened before the configuration test")
	}
}

// TestKeyOnlySSHWritesADropInNotTheMainConfig: a failed edit of the operator's own
// sshd_config is a far worse outcome than a failed edit of a file that exists only
// for this setting.
func TestKeyOnlySSHWritesADropInNotTheMainConfig(t *testing.T) {
	f := sshHost(t, true, true)

	orig := hostCommandRunner
	hostCommandRunner = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		out, err := orig(ctx, name, args...)
		if name == "systemctl" && len(args) > 1 && args[0] == "reload" {
			f.replies["sshd -T"] = "port 22\npasswordauthentication no"
		}
		return out, err
	}

	undo, err := applySSHKeyOnlyAuth(context.Background(), true)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if f.ran("/etc/ssh/sshd_config ") || f.ran("sed -i /etc/ssh/sshd_config") {
		t.Error("the main sshd_config was edited")
	}
	written := f.inputs["tee "+sshAuthDropIn]
	if !strings.Contains(written, "PasswordAuthentication no") {
		t.Errorf("drop-in content = %q, want PasswordAuthentication no", written)
	}
	if undo == nil {
		t.Fatal("a real change must return an undo")
	}
}

// TestKeyOnlySSHIsANoopWhenAlreadyInShape
func TestKeyOnlySSHIsANoopWhenAlreadyInShape(t *testing.T) {
	f := sshHost(t, false, true) // password auth already off

	undo, err := applySSHKeyOnlyAuth(context.Background(), true)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if undo != nil {
		t.Error("a no-op must report no undo")
	}
	if f.ran("tee") || f.ran("reload") {
		t.Error("an unchanged value reached the host")
	}
}

// ---------------------------------------------------------------------------
// Automatic updates
// ---------------------------------------------------------------------------

// TestAutoUpdatesActsOnTheUnitThePostureProbeReads: acting on a different
// mechanism than the one measured would leave page and measurement disagreeing.
func TestAutoUpdatesActsOnTheUnitThePostureProbeReads(t *testing.T) {
	t.Run("prefers unattended-upgrades", func(t *testing.T) {
		f := newFakeHost(t)
		f.replies["systemctl list-unit-files unattended-upgrades.service --no-legend"] =
			"unattended-upgrades.service enabled enabled"
		f.replies["systemctl is-enabled unattended-upgrades.service"] = "disabled"

		orig := hostCommandRunner
		hostCommandRunner = func(ctx context.Context, name string, args ...string) ([]byte, error) {
			out, err := orig(ctx, name, args...)
			if name == "systemctl" && len(args) > 0 && args[0] == "enable" {
				f.replies["systemctl is-enabled unattended-upgrades.service"] = "enabled"
			}
			return out, err
		}

		if _, err := applyAutoUpdates(context.Background(), true); err != nil {
			t.Fatalf("apply: %v", err)
		}
		if !f.ran("systemctl enable --now unattended-upgrades.service") {
			t.Error("the service was not enabled")
		}
	})

	t.Run("falls back to apt-daily.timer", func(t *testing.T) {
		f := newFakeHost(t)
		// unattended-upgrades not installed: list-unit-files returns nothing.
		f.replies["systemctl list-unit-files apt-daily.timer --no-legend"] =
			"apt-daily.timer enabled enabled"
		f.replies["systemctl is-enabled apt-daily.timer"] = "enabled"

		orig := hostCommandRunner
		hostCommandRunner = func(ctx context.Context, name string, args ...string) ([]byte, error) {
			out, err := orig(ctx, name, args...)
			if name == "systemctl" && len(args) > 0 && args[0] == "disable" {
				f.replies["systemctl is-enabled apt-daily.timer"] = "disabled"
			}
			return out, err
		}

		if _, err := applyAutoUpdates(context.Background(), false); err != nil {
			t.Fatalf("apply: %v", err)
		}
		if !f.ran("systemctl disable --now apt-daily.timer") {
			t.Error("the timer was not disabled")
		}
	})
}

// TestAutoUpdatesWithNoMechanismIsAnHonestError
func TestAutoUpdatesWithNoMechanismIsAnHonestError(t *testing.T) {
	newFakeHost(t) // both list-unit-files calls return empty

	_, err := applyAutoUpdates(context.Background(), true)
	if err == nil {
		t.Fatal("a host with no update mechanism reported success")
	}
	if !strings.Contains(err.Error(), "neither unattended-upgrades") {
		t.Errorf("error = %v, want the no-mechanism message", err)
	}
}

// ---------------------------------------------------------------------------
// Sequencing and rollback
// ---------------------------------------------------------------------------

// TestLaterFailureRevertsTheEarlierChange is the promise made when this was
// approved: a half-configured host with nothing recorded is worse than a setting
// that did nothing.
func TestLaterFailureRevertsTheEarlierChange(t *testing.T) {
	f := newFakeHost(t)
	f.replies["timedatectl show -p Timezone --value"] = "Europe/Vienna"
	f.replies["timedatectl list-timezones"] = "Europe/Berlin\nEurope/Vienna"
	f.replies["hostnamectl hostname"] = "old-host"
	f.replies["grep -c ^127.0.1.1 /etc/hosts"] = "1"
	f.fails["hostnamectl set-hostname new-host"] = true

	orig := hostCommandRunner
	hostCommandRunner = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		out, err := orig(ctx, name, args...)
		if name == "timedatectl" && len(args) > 1 && args[0] == "set-timezone" {
			f.replies["timedatectl show -p Timezone --value"] = args[1]
		}
		return out, err
	}

	err := applySystemHostSettings(context.Background(), &SystemSettings{
		Hostname: "new-host", Timezone: "Europe/Berlin", LogLevel: "info",
	})
	if err == nil {
		t.Fatal("a failed hostname change was reported as success")
	}
	if !strings.Contains(err.Error(), "hostname") {
		t.Errorf("error = %v, want it to name the failing change", err)
	}
	// The timezone was applied first and must have been put back.
	if !f.ran("timedatectl set-timezone Europe/Vienna") {
		t.Error("the timezone change was not reverted after the hostname failed; " +
			"the host is left in a state nobody asked for")
	}
}

// TestNilSectionsAreAccepted: the handlers pass whatever the request carried.
func TestNilSectionsAreAccepted(t *testing.T) {
	newFakeHost(t)
	if err := applySystemHostSettings(context.Background(), nil); err != nil {
		t.Errorf("nil system section: %v", err)
	}
	if err := applySecurityHostSettings(context.Background(), nil); err != nil {
		t.Errorf("nil security section: %v", err)
	}
}

// TestFirewallFieldIsNotAppliedToTheHost documents the deliberate omission: the
// 4979 rules in PRIVYCS-ACCESS are the product's data path, not a host firewall.
func TestFirewallFieldIsNotAppliedToTheHost(t *testing.T) {
	f := newFakeHost(t)
	f.replies["sshd -T"] = "passwordauthentication yes"
	f.replies["systemctl list-unit-files apt-daily.timer --no-legend"] = "apt-daily.timer enabled"
	f.replies["systemctl is-enabled apt-daily.timer"] = "enabled"

	if err := applySecurityHostSettings(context.Background(), &SecuritySettings{
		FirewallEnabled:      false, // would be a catastrophe if wired
		AutoSecurityUpdates:  true,
		SSHKeyAuthentication: false,
	}); err != nil {
		t.Fatalf("apply: %v", err)
	}

	for _, forbidden := range []string{"iptables", "ufw", "firewalld", "nft", "-F"} {
		if f.ran(forbidden) {
			t.Errorf("the firewall field reached the host via %q; flushing "+
				"PRIVYCS-ACCESS would disable the VPN data path and every ban",
				forbidden)
		}
	}
}
