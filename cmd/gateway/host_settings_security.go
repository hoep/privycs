package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// Security switches that reach the host: automatic updates and key-only SSH.
//
// See host_settings_apply.go for the validate / verify / undo rules these follow,
// and for why security_firewall_enabled is deliberately not wired.
//
// Key-only SSH is the one setting on this page that can lock an operator out of
// their own machine, so it carries two guards that the others do not need: it
// refuses to turn on unless the host actually has an SSH key to log in with, and
// it never reloads sshd without sshd's own configuration test passing first.

// sshAuthDropIn is the file these changes write.
//
// A drop-in is used rather than editing /etc/ssh/sshd_config: the main file is
// the operator's, may carry their own directives, and a failed edit of it is a
// far worse outcome than a failed edit of a file that exists only for this
// setting. /etc/ssh/sshd_config.d is Included by the shipped configuration.
const sshAuthDropIn = "/etc/ssh/sshd_config.d/99-privycs-auth.conf"

// ---------------------------------------------------------------------------
// Automatic updates
// ---------------------------------------------------------------------------

// autoUpdateUnit returns the unit that represents automatic updates on this host.
//
// It mirrors the posture probe's order deliberately: the probe reports
// auto_updates_enabled from unattended-upgrades if that service is active and
// from apt-daily.timer otherwise, so the switch has to act on whichever of the
// two the probe would read. Acting on a different mechanism than the one measured
// would leave the page and the measurement disagreeing -- the class of defect
// being fixed.
func autoUpdateUnit(ctx context.Context) (string, error) {
	for _, unit := range []string{"unattended-upgrades.service", "apt-daily.timer"} {
		out, err := runHostCommand(ctx, "systemctl", "list-unit-files", unit, "--no-legend")
		if err == nil && strings.Contains(out, unit) {
			return unit, nil
		}
	}
	return "", fmt.Errorf("this host has neither unattended-upgrades.service nor " +
		"apt-daily.timer, so automatic updates cannot be switched from here")
}

// autoUpdatesEnabled reports whether the unit is enabled.
func autoUpdatesEnabled(ctx context.Context, unit string) bool {
	out, _ := runHostCommand(ctx, "systemctl", "is-enabled", unit)
	switch strings.TrimSpace(out) {
	case "enabled", "enabled-runtime", "static", "alias":
		return true
	default:
		return false
	}
}

// applyAutoUpdates enables or disables automatic updates on the host.
func applyAutoUpdates(ctx context.Context, enabled bool) (hostUndo, error) {
	unit, err := autoUpdateUnit(ctx)
	if err != nil {
		return nil, err
	}

	previous := autoUpdatesEnabled(ctx, unit)
	if previous == enabled {
		return nil, nil
	}

	action := "disable"
	if enabled {
		action = "enable"
	}
	if _, err := runHostCommand(ctx, "systemctl", action, "--now", unit); err != nil {
		return nil, err
	}

	if applied := autoUpdatesEnabled(ctx, unit); applied != enabled {
		return nil, fmt.Errorf("automatic updates did not take: asked for %v, %s reports %v",
			enabled, unit, applied)
	}

	logger.Info("host: automatic updates (%s) %v -> %v", unit, previous, enabled)
	return func(undoCtx context.Context) error {
		undoAction := "enable"
		if !previous {
			undoAction = "disable"
		}
		_, err := runHostCommand(undoCtx, "systemctl", undoAction, "--now", unit)
		return err
	}, nil
}

// ---------------------------------------------------------------------------
// Key-only SSH
// ---------------------------------------------------------------------------

// sshPasswordAuthEnabled reads the effective setting from sshd itself rather than
// from any one file, so the answer accounts for the main config, every drop-in and
// the compiled-in default.
func sshPasswordAuthEnabled(ctx context.Context) (bool, error) {
	out, err := runHostCommand(ctx, "sshd", "-T")
	if err != nil {
		return false, fmt.Errorf("cannot read the effective sshd configuration: %w", err)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "passwordauthentication ") {
			return strings.HasSuffix(strings.ToLower(strings.TrimSpace(line)), " yes"), nil
		}
	}
	return false, fmt.Errorf("sshd -T did not report passwordauthentication")
}

// hostHasUsableSSHKey reports whether any account has a non-empty authorized_keys.
//
// This is the guard that prevents the obvious disaster: turning off password
// authentication on a host where nobody has installed a key locks every operator
// out, and the request that did it returns 200. A shell is used only for the
// glob, with a fixed command string and no interpolated values.
func hostHasUsableSSHKey(ctx context.Context) bool {
	out, err := runHostCommand(ctx, "sh", "-c",
		"cat /root/.ssh/authorized_keys /home/*/.ssh/authorized_keys 2>/dev/null")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// A key line names its type first; anything else is a comment or noise.
		if strings.HasPrefix(line, "ssh-") || strings.HasPrefix(line, "ecdsa-") ||
			strings.HasPrefix(line, "sk-") {
			return true
		}
	}
	return false
}

// readSSHDropIn returns the current drop-in content and whether it exists.
func readSSHDropIn(ctx context.Context) (string, bool) {
	out, err := runHostCommand(ctx, "cat", sshAuthDropIn)
	if err != nil {
		return "", false
	}
	return out, true
}

// writeSSHDropIn replaces the drop-in, or removes it when content is empty.
func writeSSHDropIn(ctx context.Context, content string) error {
	if content == "" {
		_, err := runHostCommand(ctx, "rm", "-f", sshAuthDropIn)
		return err
	}
	if out, err := hostCommandWithInput(ctx, content+"\n", "tee", sshAuthDropIn); err != nil {
		return fmt.Errorf("cannot write %s: %w (%s)", sshAuthDropIn, err,
			strings.TrimSpace(string(out)))
	}
	return nil
}

// applySSHKeyOnlyAuth turns password authentication off (keyOnly) or on.
//
// Order matters and is the whole safety story: write the drop-in, ask sshd to
// test the configuration, and only reload if that passes. A configuration sshd
// refuses is restored before anything reloads, so a malformed file can never take
// effect on the running daemon.
func applySSHKeyOnlyAuth(ctx context.Context, keyOnly bool) (hostUndo, error) {
	passwordEnabled, err := sshPasswordAuthEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if passwordEnabled != keyOnly {
		// Already in the requested shape: password auth off when keyOnly is on.
		return nil, nil
	}

	if keyOnly && !hostHasUsableSSHKey(ctx) {
		return nil, fmt.Errorf("refusing to require key-based SSH: no account on this " +
			"host has an authorized_keys entry, so this would lock every operator out")
	}

	previousContent, hadDropIn := readSSHDropIn(ctx)

	desired := "PasswordAuthentication yes"
	if keyOnly {
		desired = "# Written by Privycs: the settings page requires key-based SSH.\n" +
			"PasswordAuthentication no\n" +
			"PubkeyAuthentication yes"
	}
	if err := writeSSHDropIn(ctx, desired); err != nil {
		return nil, err
	}

	restore := func(restoreCtx context.Context) error {
		if !hadDropIn {
			return writeSSHDropIn(restoreCtx, "")
		}
		return writeSSHDropIn(restoreCtx, strings.TrimSpace(previousContent))
	}

	// sshd's own verdict, before the running daemon is touched.
	if _, err := runHostCommand(ctx, "sshd", "-t"); err != nil {
		if restoreErr := restore(ctx); restoreErr != nil {
			logger.Error("host: sshd rejected the new configuration AND it could not be "+
				"restored -- %s may need attention: %v", sshAuthDropIn, restoreErr)
		}
		return nil, fmt.Errorf("sshd rejected the configuration, nothing was reloaded: %w", err)
	}

	if _, err := runHostCommand(ctx, "systemctl", "reload", "ssh"); err != nil {
		if restoreErr := restore(ctx); restoreErr != nil {
			logger.Error("host: ssh reload failed and %s could not be restored: %v",
				sshAuthDropIn, restoreErr)
		}
		return nil, fmt.Errorf("ssh reload failed, configuration restored: %w", err)
	}

	applied, err := sshPasswordAuthEnabled(ctx)
	if err != nil {
		return nil, fmt.Errorf("ssh configuration reloaded but unverifiable: %w", err)
	}
	if applied == keyOnly {
		return nil, fmt.Errorf("key-only SSH did not take: asked for %v, sshd reports "+
			"password authentication %v", keyOnly, applied)
	}

	logger.Warning("host: SSH password authentication -> %v (key-only: %v)", !keyOnly, keyOnly)

	return func(undoCtx context.Context) error {
		if err := restore(undoCtx); err != nil {
			return err
		}
		if _, err := runHostCommand(undoCtx, "sshd", "-t"); err != nil {
			return fmt.Errorf("restored configuration does not pass sshd -t: %w", err)
		}
		_, err := runHostCommand(undoCtx, "systemctl", "reload", "ssh")
		return err
	}, nil
}
