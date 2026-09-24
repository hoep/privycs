package main

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Host settings that actually reach the host.
//
// The settings page offers a hostname, a timezone and three security switches.
// None of them did anything: the values went into server_settings columns that
// only the settings API itself read. The evidence was visible on this host -- the
// stored timezone said Europe/Berlin while the machine ran Europe/Vienna.
//
// These are host mutations, not database writes, so three rules govern them:
//
//  1. Validate before acting. A hostname or timezone is passed to a privileged
//     command; only values that match a strict pattern, or appear in the system's
//     own list, are accepted.
//  2. Verify after acting. A command that exits 0 is not proof the host changed;
//     each apply reads the value back and fails if it did not take.
//  3. Undo on a later failure. The settings endpoints change several things at
//     once. If the second change fails, the first is reverted, so the host is
//     never left half-configured with nothing recorded.
//
// The host is only written when the value actually differs, and the database is
// written only after the host accepted the change -- a stored value that claims
// something untrue is the defect being fixed here.
//
// NOT INCLUDED: security_firewall_enabled. There is no host firewall on this
// platform to switch. ufw, firewalld and nftables-as-a-host-firewall are absent;
// what the posture probe reports as "firewall enabled" is a count of iptables
// rules, and on this host 4979 of those 5066 rules sit in the PRIVYCS-ACCESS
// chain, with more in PRIVYCS_DNS_ENFORCE. Those rules ARE the product's data
// path and access control. A switch that flushed them would not open a host
// firewall, it would disable the VPN service and every CrowdSec ban. The field is
// left alone rather than wired to something destructive.

// hostCommandTimeout bounds one privileged host command.
const hostCommandTimeout = 20 * time.Second

// errHostCommandInTest is returned instead of running a privileged command from a
// test binary.
//
// This guard is not defensive tidiness; it is the fix for something that happened.
// The settings handlers call these appliers, and a handler test that exercised the
// settings endpoint with a payload of its own -- hostname "new-host", timezone
// "UTC" -- ran the real commands and renamed THIS machine and changed its
// timezone. The suite passed while doing it.
//
// A test that means to exercise an applier installs a fake runner (see
// newFakeHost). Any other test now gets this error rather than the host.
var errHostCommandInTest = fmt.Errorf(
	"refusing to run a privileged host command from a test binary; " +
		"install a fake runner if the test means to exercise this")

// hostCommandRunner runs a privileged host command and returns its combined
// output. It is a variable so tests can drive the appliers without touching the
// machine they run on.
var hostCommandRunner = func(ctx context.Context, name string, args ...string) ([]byte, error) {
	if testing.Testing() {
		return nil, errHostCommandInTest
	}

	runCtx, cancel := context.WithTimeout(ctx, hostCommandTimeout)
	defer cancel()

	// sudo -n: never prompt. The gateway runs as an unprivileged user with
	// passwordless sudo for exactly this kind of operation; a prompt would hang
	// the request instead of failing it.
	// #nosec G204 -- command names are constants and every argument is validated
	// against a strict pattern or the system's own list before reaching here.
	out, err := exec.CommandContext(runCtx, "sudo",
		append([]string{"-n", name}, args...)...).CombinedOutput()
	return out, err
}

// hostCommandWithInput runs a privileged host command with the given text on its
// standard input. Needed wherever the payload is file content rather than an
// argument: a shell redirect under sudo would be performed by the unprivileged
// shell, not by the privileged command.
var hostCommandWithInput = func(ctx context.Context, input, name string, args ...string) ([]byte, error) {
	if testing.Testing() {
		return nil, errHostCommandInTest
	}

	runCtx, cancel := context.WithTimeout(ctx, hostCommandTimeout)
	defer cancel()

	// #nosec G204 -- command names are constants and arguments are validated.
	cmd := exec.CommandContext(runCtx, "sudo", append([]string{"-n", name}, args...)...)
	cmd.Stdin = strings.NewReader(input)
	return cmd.CombinedOutput()
}

// hostUndo reverts one applied host change. A nil hostUndo means the change was
// a no-op and there is nothing to revert.
type hostUndo func(context.Context) error

// runHostCommand is hostCommandRunner with the output trimmed and the error
// wrapped so a failure names what was attempted.
func runHostCommand(ctx context.Context, name string, args ...string) (string, error) {
	out, err := hostCommandRunner(ctx, name, args...)
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, fmt.Errorf("%s %s: %w (%s)", name, strings.Join(args, " "), err, text)
	}
	return text, nil
}

// ---------------------------------------------------------------------------
// Timezone
// ---------------------------------------------------------------------------

// currentTimezone reads the timezone the host is actually running.
func currentTimezone(ctx context.Context) (string, error) {
	return runHostCommand(ctx, "timedatectl", "show", "-p", "Timezone", "--value")
}

// validateTimezone accepts only a zone the host itself lists.
//
// Checking against timedatectl's own list is both the correct validation and the
// reason no pattern check is needed: an arbitrary string cannot reach the command.
func validateTimezone(ctx context.Context, tz string) error {
	tz = strings.TrimSpace(tz)
	if tz == "" {
		return fmt.Errorf("timezone is empty")
	}

	out, err := runHostCommand(ctx, "timedatectl", "list-timezones")
	if err != nil {
		return fmt.Errorf("cannot read the list of timezones: %w", err)
	}
	for _, candidate := range strings.Fields(out) {
		if candidate == tz {
			return nil
		}
	}
	return fmt.Errorf("%q is not a timezone this host knows", tz)
}

// applyTimezone sets the host timezone, returning an undo for the previous value.
func applyTimezone(ctx context.Context, tz string) (hostUndo, error) {
	tz = strings.TrimSpace(tz)
	previous, err := currentTimezone(ctx)
	if err != nil {
		return nil, err
	}
	if previous == tz {
		return nil, nil
	}
	if err := validateTimezone(ctx, tz); err != nil {
		return nil, err
	}

	if _, err := runHostCommand(ctx, "timedatectl", "set-timezone", tz); err != nil {
		return nil, err
	}

	// Exit 0 is not proof. Read it back.
	applied, err := currentTimezone(ctx)
	if err != nil {
		return nil, fmt.Errorf("timezone set but unverifiable: %w", err)
	}
	if applied != tz {
		return nil, fmt.Errorf("timezone did not take: asked for %q, host reports %q", tz, applied)
	}

	logger.Info("host: timezone %s -> %s", previous, tz)
	return func(undoCtx context.Context) error {
		_, err := runHostCommand(undoCtx, "timedatectl", "set-timezone", previous)
		return err
	}, nil
}

// ---------------------------------------------------------------------------
// Hostname
// ---------------------------------------------------------------------------

// hostnamePattern is RFC 1123: labels of letters, digits and hyphens, no leading
// or trailing hyphen, each label at most 63 characters.
var hostnamePattern = regexp.MustCompile(
	`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)

// validateHostname rejects anything that is not a hostname.
func validateHostname(name string) error {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return fmt.Errorf("hostname is empty")
	case len(name) > 253:
		return fmt.Errorf("hostname is longer than 253 characters")
	case !hostnamePattern.MatchString(name):
		return fmt.Errorf("%q is not a valid hostname (letters, digits and hyphens; "+
			"no leading or trailing hyphen)", name)
	}
	return nil
}

// currentHostname reads the hostname the host is actually running.
func currentHostname(ctx context.Context) (string, error) {
	return runHostCommand(ctx, "hostnamectl", "hostname")
}

// applyHostname sets the host's static hostname and keeps /etc/hosts in step.
//
// The /etc/hosts entry is not cosmetic: a hostname that does not resolve locally
// makes sudo wait for a DNS timeout on every invocation, which on this platform
// would slow every privileged operation the gateway and agent perform.
//
// Callers should be aware that agent identifiers, certificate subjects and the
// nginx server name were all derived from the hostname at the time they were
// created. Renaming the host does not rewrite them.
func applyHostname(ctx context.Context, name string) (hostUndo, error) {
	name = strings.TrimSpace(name)
	previous, err := currentHostname(ctx)
	if err != nil {
		return nil, err
	}
	if previous == name {
		return nil, nil
	}
	if err := validateHostname(name); err != nil {
		return nil, err
	}

	if _, err := runHostCommand(ctx, "hostnamectl", "set-hostname", name); err != nil {
		return nil, err
	}
	if err := rewriteLocalHostsEntry(ctx, name); err != nil {
		// The hostname is already changed; put it back rather than leaving the
		// host with a name that does not resolve locally.
		if _, undoErr := runHostCommand(ctx, "hostnamectl", "set-hostname", previous); undoErr != nil {
			logger.Error("host: hostname changed to %s but /etc/hosts failed and the "+
				"rename could not be undone: %v", name, undoErr)
		}
		return nil, err
	}

	applied, err := currentHostname(ctx)
	if err != nil {
		return nil, fmt.Errorf("hostname set but unverifiable: %w", err)
	}
	if applied != name {
		return nil, fmt.Errorf("hostname did not take: asked for %q, host reports %q", name, applied)
	}

	logger.Warning("host: hostname %s -> %s. Agent identifiers, certificate subjects "+
		"and the web server name were derived from the previous name and are NOT rewritten",
		previous, name)

	return func(undoCtx context.Context) error {
		if _, err := runHostCommand(undoCtx, "hostnamectl", "set-hostname", previous); err != nil {
			return err
		}
		return rewriteLocalHostsEntry(undoCtx, previous)
	}, nil
}

// rewriteLocalHostsEntry points the 127.0.1.1 line at the given name, adding the
// line when the file has none. The name has already been validated, and no shell
// is involved, so it cannot be anything but a hostname.
func rewriteLocalHostsEntry(ctx context.Context, name string) error {
	const hostsFile = "/etc/hosts"

	existing, err := runHostCommand(ctx, "grep", "-c", "^127.0.1.1", hostsFile)
	hasEntry := err == nil && existing != "" && existing != "0"

	if hasEntry {
		_, err := runHostCommand(ctx, "sed", "-i",
			fmt.Sprintf("s/^127\\.0\\.1\\.1.*/127.0.1.1\\t%s/", name), hostsFile)
		return err
	}

	// No 127.0.1.1 line: append one. The line goes in on stdin because a shell
	// redirect under sudo would be performed by the unprivileged shell.
	line := fmt.Sprintf("127.0.1.1\t%s\n", name)
	if out, runErr := hostCommandWithInput(ctx, line, "tee", "-a", hostsFile); runErr != nil {
		return fmt.Errorf("cannot add a 127.0.1.1 entry to %s: %w (%s)",
			hostsFile, runErr, strings.TrimSpace(string(out)))
	}
	return nil
}
