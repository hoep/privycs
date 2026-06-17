package main

import (
	"os/exec"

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

	// Check if bouncer is in ipset mode
	if !isCrowdSecIPSetMode() {
		logger.Debug("CrowdSec bouncer not in ipset mode, skipping infrastructure check")
		return
	}

	logger.Info("CrowdSec in ipset mode detected - ensuring infrastructure exists")

	// Ensure IPv4 ipset exists
	ensureIPSet("crowdsec-blacklists", "inet")

	// Ensure IPv6 ipset exists
	ensureIPSet("crowdsec6-blacklists", "inet6")

	// Ensure IPv4 iptables rule exists
	ensureIPTablesRule("iptables", "crowdsec-blacklists")

	// Ensure IPv6 ip6tables rule exists
	ensureIPTablesRule("ip6tables", "crowdsec6-blacklists")

	logger.Info("CrowdSec ipset infrastructure verified/created")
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

// ensureIPSet ensures an ipset exists, creates it if missing
func ensureIPSet(name string, family string) {
	// Check if ipset exists
	cmd := execCommand("ipset", "list", name)
	err := cmd.Run()

	if err == nil {
		logger.Debug("ipset '%s' already exists", name)
		return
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
		return
	}

	logger.Info("Created ipset '%s'", name)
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
