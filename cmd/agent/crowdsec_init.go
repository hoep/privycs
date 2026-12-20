package main

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

// ensureCrowdSecInfrastructure ensures CrowdSec ipset infrastructure exists
// This runs at agent startup to automatically create missing ipsets and iptables rules
// Fixes the design flaw where CrowdSec bouncer in ipset mode doesn't create iptables rules
func (w *WebSocketAgent) ensureCrowdSecInfrastructure() {
	logger.Info("Checking CrowdSec ipset infrastructure...")

	// Check if CrowdSec is installed
	if !isCrowdSecInstalled() {
		logger.Debug("CrowdSec not installed, skipping infrastructure check")
		return
	}

	// Keep CrowdSec a pure BOUNCER for Suricata: disable any native eve.json acquis
	// so CrowdSec does not independently detect+ban on Suricata alerts.
	disableCrowdSecSuricataAcquis()

	// Every host runs the bouncer in ipset mode (see ensureBouncerIPSetMode).
	modeChanged := ensureBouncerIPSetMode()

	// Check if bouncer is in ipset mode
	if !isCrowdSecIPSetMode() {
		logger.Debug("CrowdSec bouncer not in ipset mode, skipping infrastructure check")
		return
	}

	logger.Info("CrowdSec in ipset mode detected - ensuring infrastructure exists")

	created4 := ensureIPSet("crowdsec-blacklists", "inet")
	created6 := ensureIPSet("crowdsec6-blacklists", "inet6")

	// Ensure IPv4 iptables rule exists
	ensureIPTablesRule("iptables", "crowdsec-blacklists")

	// Ensure IPv6 ip6tables rule exists
	ensureIPTablesRule("ip6tables", "crowdsec6-blacklists")

	// A bouncer that started before its sets existed (after a reboot on a
	// host without the start drop-in) or in another mode fills them only
	// after a restart, which re-reads all decisions.
	if modeChanged || created4 || created6 {
		if out, err := execCommand("systemctl", "restart", "crowdsec-firewall-bouncer").CombinedOutput(); err != nil {
			logger.Warning("Could not restart crowdsec-firewall-bouncer: %v (%s)", err, strings.TrimSpace(string(out)))
		} else {
			logger.Info("Restarted crowdsec-firewall-bouncer to fill the CrowdSec ipsets")
		}
	}

	logger.Info("CrowdSec ipset infrastructure verified/created")
}

// crowdsecBouncerSetupEnabled keeps tests from changing the host's bouncer.
var crowdsecBouncerSetupEnabled = !testing.Testing()

const (
	crowdsecBouncerConfig = "/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml"
	// privycsBouncerDropIn creates the sets and DROP rules before the
	// bouncer starts. scripts/setup-crowdsec.sh (run by hand on some hosts)
	// installs the same as ipset-init.conf; then this one is not written.
	privycsBouncerDropIn = "/etc/systemd/system/crowdsec-firewall-bouncer.service.d/privycs-ipset-init.conf"
	legacyBouncerDropIn  = "/etc/systemd/system/crowdsec-firewall-bouncer.service.d/ipset-init.conf"
)

const privycsBouncerDropInContent = `# Managed by the Privycs agent: create the CrowdSec ipsets and their DROP
# rules before the bouncer starts (ipsets do not survive a reboot).
[Service]
ExecStartPre=-/bin/sh -c 'ipset create crowdsec-blacklists hash:ip timeout 0 -exist; ipset create crowdsec6-blacklists hash:ip family inet6 timeout 0 -exist; iptables -C INPUT -m set --match-set crowdsec-blacklists src -j DROP 2>/dev/null || iptables -I INPUT 1 -m set --match-set crowdsec-blacklists src -j DROP; ip6tables -C INPUT -m set --match-set crowdsec6-blacklists src -j DROP 2>/dev/null || ip6tables -I INPUT 1 -m set --match-set crowdsec6-blacklists src -j DROP'
`

// ensureBouncerIPSetMode puts the firewall bouncer in ipset mode and adds the
// start drop-in. The agent's CrowdSec install already set ipset mode, but
// install.sh kept the package default (iptables). In iptables mode the bouncer
// uses its own sets (crowdsec-blacklists-N), so the agent's port-forward
// blocklist DROP and its CrowdSec statistics, which use crowdsec-blacklists,
// matched an empty or missing set. Reports whether the mode was changed.
func ensureBouncerIPSetMode() bool {
	if !crowdsecBouncerSetupEnabled {
		return false
	}
	if execCommand("test", "-f", crowdsecBouncerConfig).Run() != nil {
		return false // no firewall bouncer on this host
	}
	changed := false
	if execCommand("grep", "-q", "^mode: ipset", crowdsecBouncerConfig).Run() != nil {
		if err := configureCrowdSecIPSetMode(); err != nil {
			logger.Warning("Could not switch the CrowdSec bouncer to ipset mode: %v", err)
		} else {
			logger.Info("Switched the CrowdSec firewall bouncer to ipset mode")
			changed = true
		}
	}
	if execCommand("test", "-f", legacyBouncerDropIn).Run() != nil &&
		execCommand("test", "-f", privycsBouncerDropIn).Run() != nil {
		_ = execCommand("mkdir", "-p", "/etc/systemd/system/crowdsec-firewall-bouncer.service.d").Run()
		if err := writeFileAsRoot(privycsBouncerDropIn, privycsBouncerDropInContent); err != nil {
			logger.Warning("Could not write %s: %v", privycsBouncerDropIn, err)
		} else {
			_ = execCommand("systemctl", "daemon-reload").Run()
			logger.Info("Added %s (CrowdSec ipsets before the bouncer starts)", privycsBouncerDropIn)
		}
	}
	return changed
}

// crowdsecSuricataAcquisPath is the cscli-setup-generated datasource that makes
// CrowdSec read Suricata's eve.json directly.
const crowdsecSuricataAcquisPath = "/etc/crowdsec/acquis.d/setup.suricata.yaml"

// disableCrowdSecSuricataAcquis keeps CrowdSec a pure BOUNCER for Suricata.
//
// CrowdSec must NOT read Suricata's eve.json itself. The crowdsec-native
// `crowdsecurity/suricata` collection (parser suricata-logs + scenario
// suricata-alerts) bans on EVERY Suricata alert -- including ENGINE events
// (decoder/stream/app-layer protocol anomalies, SID 2200000-2299999) that
// legitimate mobile / IPv6 / asymmetric traffic triggers constantly. That second,
// non-Privycs "brain" locks out real users (a single anomalous packet -> 48h ban)
// and bypasses the Privycs gateway auto-ban policy entirely. Detection + policy
// belong to the documented path: Suricata(sensor) -> Privycs gateway(policy) ->
// CrowdSec(bouncer).
//
// A `cscli setup` run (manual or via packaging) auto-detects Suricata and (re)writes
// the acquis, re-enabling that second brain. Disabling it here -- on every agent
// start, on every host -- makes the decommission systemic and self-healing.
// Idempotent: a no-op once the acquis is gone.
func disableCrowdSecSuricataAcquis() {
	// `test -f` via execCommand (auto-sudo) reliably detects the (root-owned) file.
	if execCommand("test", "-f", crowdsecSuricataAcquisPath).Run() != nil {
		return // acquis absent -> CrowdSec is already bouncer-only for Suricata
	}

	logger.Info("CrowdSec: disabling native Suricata acquis (%s) -- CrowdSec stays a bouncer; Suricata->gateway owns detection/policy", crowdsecSuricataAcquisPath)
	if out, err := execCommand("mv", "-f", crowdsecSuricataAcquisPath, crowdsecSuricataAcquisPath+".disabled").CombinedOutput(); err != nil {
		logger.Error("CrowdSec: failed to disable Suricata acquis: %v - %s", err, string(out))
		return
	}

	// Reload CrowdSec so it drops the eve.json datasource immediately.
	if out, err := execCommand("systemctl", "restart", "crowdsec").CombinedOutput(); err != nil {
		logger.Error("CrowdSec: disabled Suricata acquis but failed to restart crowdsec: %v - %s", err, string(out))
		return
	}
	logger.Info("CrowdSec: native Suricata acquis disabled and crowdsec restarted (bouncer-only)")
}

// isCrowdSecInstalled checks if CrowdSec is installed
func isCrowdSecInstalled() bool {
	cmd := execCommand("which", "cscli")
	err := cmd.Run()
	return err == nil
}

// isCrowdSecIPSetMode checks if the bouncer is configured for ipset mode
// First tries to read the config file, then falls back to checking if ipsets exist
func isCrowdSecIPSetMode() bool {
	// Method 1: Try to read config file (requires sudo)
	cmd := execCommand("grep", "-q", "^mode: ipset", "/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml")
	err := cmd.Run()
	if err == nil {
		return true // Config file confirms ipset mode
	}

	// Method 2: Fallback - Check if CrowdSec ipsets exist (requires sudo)
	cmd = execCommand("ipset", "list", "crowdsec-blacklists")
	err = cmd.Run()
	if err == nil {
		return true // IPv4 ipset exists
	}

	cmd = execCommand("ipset", "list", "crowdsec6-blacklists")
	err = cmd.Run()
	return err == nil // IPv6 ipset exists
}

// ensureIPSet ensures an ipset exists, creates it if missing; reports
// whether it was created.
func ensureIPSet(name string, family string) bool {
	// Check if ipset exists
	cmd := execCommand("ipset", "list", name)
	err := cmd.Run()

	if err == nil {
		logger.Debug("ipset '%s' already exists", name)
		return false
	}

	// Create ipset
	logger.Info("Creating ipset '%s' (family: %s)", name, family)

	var createCmd *exec.Cmd
	if family == "inet6" {
		createCmd = execCommand("ipset", "create", name, "hash:ip", "family", "inet6", "timeout", "0")
	} else {
		createCmd = execCommand("ipset", "create", name, "hash:ip", "timeout", "0")
	}

	output, err := createCmd.CombinedOutput()
	if err != nil {
		logger.Error("Failed to create ipset '%s': %v - %s", name, err, string(output))
		return false
	}

	logger.Info("Created ipset '%s'", name)
	return true
}

// ensureIPTablesRule ensures an iptables rule referencing the ipset exists
func ensureIPTablesRule(command string, ipsetName string) {
	// Check if rule exists
	checkCmd := execCommand(command, "-C", "INPUT", "-m", "set", "--match-set", ipsetName, "src", "-j", "DROP")
	err := checkCmd.Run()

	if err == nil {
		logger.Debug("%s rule for ipset '%s' already exists", command, ipsetName)
		return
	}

	// Create rule
	logger.Info("Creating %s rule for ipset '%s'", command, ipsetName)

	createCmd := execCommand(command, "-I", "INPUT", "1", "-m", "set", "--match-set", ipsetName, "src", "-j", "DROP")
	output, err := createCmd.CombinedOutput()
	if err != nil {
		logger.Error("Failed to create %s rule for ipset '%s': %v - %s", command, ipsetName, err, string(output))
		return
	}

	logger.Info("Created %s rule for ipset '%s'", command, ipsetName)
}
