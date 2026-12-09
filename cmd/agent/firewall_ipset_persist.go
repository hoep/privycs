package main

// Reboot persistence of ipsets next to the saved iptables rules.
//
// The agent saves the live rules with iptables-save to /etc/iptables/rules.v4
// and rules.v6. Those rules match on ipsets (dr-<group>, crowdsec-blacklists,
// PRIVYCS_PUBLIC_DOH_IPS, ...), and ipsets live only in kernel memory. At boot
// the sets are gone, iptables-restore rejects the whole file ("Set dr-1
// doesn't exist") and NO saved rule is loaded. Diagnosed on privycs-dev on
// 2026-12-09: the restore unit had failed with exit 2 since the last boot.
//
// The fix saves the sets with `ipset save` to /etc/iptables/ipsets (the path
// Debian's ipset-persistent plugin uses as well) and, where the host has the
// plain iptables-restore unit, adds a drop-in that restores the sets before
// the rules.

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

var (
	ipsetSaveFile         = "/etc/iptables/ipsets"
	iptablesRestoreUnit   = "/etc/systemd/system/iptables-restore.service"
	ipsetRestoreDropInDir = "/etc/systemd/system/iptables-restore.service.d"
	// ipsetPersistEnabled keeps tests from writing to /etc: a test that
	// forgets to fake execCommand must not save into the host's files.
	ipsetPersistEnabled = !testing.Testing()
)

const ipsetRestoreDropInName = "privycs-ipsets.conf"

// ipsetBinary returns the absolute ipset path for the systemd unit.
func ipsetBinary() string {
	for _, p := range []string{"/usr/sbin/ipset", "/sbin/ipset"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "/usr/sbin/ipset"
}

// ipsetRestoreDropIn is the drop-in content. The leading "-" keeps a missing
// or broken sets file from blocking the rules restore.
func ipsetRestoreDropIn() string {
	return "# Managed by the Privycs agent.\n" +
		"# The saved iptables rules match on ipsets, which do not survive a reboot;\n" +
		"# without them iptables-restore rejects the whole file. Restore the sets first.\n" +
		"[Service]\n" +
		"ExecStartPre=-" + ipsetBinary() + " restore -exist -file " + ipsetSaveFile + "\n"
}

// persistIPSets saves all ipsets for the next boot and makes sure the boot
// restore loads them before the rules. Best effort: failures are logged.
func persistIPSets() {
	if !ipsetPersistEnabled {
		return
	}
	sets, err := execCommand("ipset", "save").Output()
	if err != nil {
		logger.Warning("Failed to run ipset save: %v", err)
		return
	}
	// Write to a temporary file and rename, so a crash mid-write never
	// leaves a truncated sets file for the next boot.
	tmp := ipsetSaveFile + ".tmp"
	if err := writeFileAsRoot(tmp, string(sets)); err != nil {
		logger.Warning("Failed to save ipsets: %v", err)
		return
	}
	if out, err := execCommand("mv", "-f", tmp, ipsetSaveFile).CombinedOutput(); err != nil {
		logger.Warning("Failed to save ipsets: %v (%s)", err, strings.TrimSpace(string(out)))
		return
	}
	logger.Debug("Persisted ipsets to %s", ipsetSaveFile)
	ensureIPSetRestoreDropIn()
}

// ensureIPSetRestoreDropIn adds the drop-in to the plain iptables-restore
// unit when the host has one. Hosts using netfilter-persistent restore the
// same file through the ipset-persistent plugin instead.
func ensureIPSetRestoreDropIn() {
	if _, err := os.Stat(iptablesRestoreUnit); err != nil {
		return
	}
	path := ipsetRestoreDropInDir + "/" + ipsetRestoreDropInName
	want := ipsetRestoreDropIn()
	if have, err := os.ReadFile(path); err == nil && string(have) == want { // #nosec G304 -- fixed path
		return
	}
	if out, err := execCommand("mkdir", "-p", ipsetRestoreDropInDir).CombinedOutput(); err != nil {
		logger.Warning("Failed to create %s: %v (%s)", ipsetRestoreDropInDir, err, strings.TrimSpace(string(out)))
		return
	}
	if err := writeFileAsRoot(path, want); err != nil {
		logger.Warning("Failed to write %s: %v", path, err)
		return
	}
	if out, err := execCommand("systemctl", "daemon-reload").CombinedOutput(); err != nil {
		logger.Warning("systemctl daemon-reload failed: %v (%s)", err, strings.TrimSpace(string(out)))
		return
	}
	logger.Info("Boot restore of iptables now loads the saved ipsets first (%s)", path)
}

// writeFileAsRoot writes content through tee, so it works when the agent
// runs as a sudo user.
func writeFileAsRoot(path, content string) error {
	cmd := execCommand("tee", path)
	cmd.Stdin = strings.NewReader(content)
	var stderr strings.Builder
	cmd.Stderr = &stderr // stdout (the echoed content) is discarded
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
