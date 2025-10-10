package main

import (
	"log"
	"os/exec"
)

// ensureCrowdSecInfrastructure ensures CrowdSec ipset infrastructure exists
// This runs at agent startup to automatically create missing ipsets and iptables rules
// Fixes the design flaw where CrowdSec bouncer in ipset mode doesn't create iptables rules
func (w *WebSocketAgent) ensureCrowdSecInfrastructure() {
	log.Printf("[INFO] Checking CrowdSec ipset infrastructure...")

	// Check if CrowdSec is installed
	if !isCrowdSecInstalled() {
		log.Printf("[DEBUG] CrowdSec not installed, skipping infrastructure check")
		return
	}

	// Check if bouncer is in ipset mode
	if !isCrowdSecIPSetMode() {
		log.Printf("[DEBUG] CrowdSec bouncer not in ipset mode, skipping infrastructure check")
		return
	}

	log.Printf("[INFO] CrowdSec in ipset mode detected - ensuring infrastructure exists")

	// Ensure IPv4 ipset exists
	ensureIPSet("crowdsec-blacklists", "inet")

	// Ensure IPv6 ipset exists
	ensureIPSet("crowdsec6-blacklists", "inet6")

	// Ensure IPv4 iptables rule exists
	ensureIPTablesRule("iptables", "crowdsec-blacklists")

	// Ensure IPv6 ip6tables rule exists
	ensureIPTablesRule("ip6tables", "crowdsec6-blacklists")

	log.Printf("[SUCCESS] CrowdSec ipset infrastructure verified/created")
}

// isCrowdSecInstalled checks if CrowdSec is installed
func isCrowdSecInstalled() bool {
	cmd := exec.Command("which", "cscli")
	err := cmd.Run()
	return err == nil
}

// isCrowdSecIPSetMode checks if the bouncer is configured for ipset mode
// First tries to read the config file, then falls back to checking if ipsets exist
func isCrowdSecIPSetMode() bool {
	// Method 1: Try to read config file (requires sudo)
	cmd := exec.Command("sudo", "grep", "-q", "^mode: ipset", "/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml")
	err := cmd.Run()
	if err == nil {
		return true // Config file confirms ipset mode
	}

	// Method 2: Fallback - Check if CrowdSec ipsets exist (requires sudo)
	cmd = exec.Command("sudo", "ipset", "list", "crowdsec-blacklists")
	err = cmd.Run()
	if err == nil {
		return true // IPv4 ipset exists
	}

	cmd = exec.Command("sudo", "ipset", "list", "crowdsec6-blacklists")
	err = cmd.Run()
	return err == nil // IPv6 ipset exists
}

// ensureIPSet ensures an ipset exists, creates it if missing
func ensureIPSet(name string, family string) {
	// Check if ipset exists
	cmd := exec.Command("sudo", "ipset", "list", name)
	err := cmd.Run()

	if err == nil {
		log.Printf("[DEBUG] ipset '%s' already exists", name)
		return
	}

	// Create ipset
	log.Printf("[INFO] Creating ipset '%s' (family: %s)", name, family)

	var createCmd *exec.Cmd
	if family == "inet6" {
		createCmd = exec.Command("sudo", "ipset", "create", name, "hash:ip", "family", "inet6", "timeout", "0")
	} else {
		createCmd = exec.Command("sudo", "ipset", "create", name, "hash:ip", "timeout", "0")
	}

	output, err := createCmd.CombinedOutput()
	if err != nil {
		log.Printf("[ERROR] Failed to create ipset '%s': %v - %s", name, err, string(output))
		return
	}

	log.Printf("[SUCCESS] Created ipset '%s'", name)
}

// ensureIPTablesRule ensures an iptables rule referencing the ipset exists
func ensureIPTablesRule(command string, ipsetName string) {
	// Check if rule exists
	checkCmd := exec.Command("sudo", command, "-C", "INPUT", "-m", "set", "--match-set", ipsetName, "src", "-j", "DROP")
	err := checkCmd.Run()

	if err == nil {
		log.Printf("[DEBUG] %s rule for ipset '%s' already exists", command, ipsetName)
		return
	}

	// Create rule
	log.Printf("[INFO] Creating %s rule for ipset '%s'", command, ipsetName)

	createCmd := exec.Command("sudo", command, "-I", "INPUT", "1", "-m", "set", "--match-set", ipsetName, "src", "-j", "DROP")
	output, err := createCmd.CombinedOutput()
	if err != nil {
		log.Printf("[ERROR] Failed to create %s rule for ipset '%s': %v - %s", command, ipsetName, err, string(output))
		return
	}

	log.Printf("[SUCCESS] Created %s rule for ipset '%s'", command, ipsetName)
}
