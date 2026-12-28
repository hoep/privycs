package main

import (
	"regexp"
	"strings"
)

// openvpnProcessPattern matches the command line of the OpenVPN process of one
// configuration, and nothing else: commands of the agent run through sudo, and
// "sudo pgrep -f <path>" contains the path as well. Counting that one made every
// running exit look like it had two processes.
func openvpnProcessPattern(configPath string) string {
	return `^([^ ]*/)?openvpn .*` + regexp.QuoteMeta(configPath) + `( |$)`
}

// openvpnPIDs returns the OpenVPN processes that run with this configuration.
func openvpnPIDs(configPath string) []string {
	// #nosec G204 -- configPath is derived from a validated exit name
	output, err := execCommand("pgrep", "-f", openvpnProcessPattern(configPath)).Output()
	if err != nil {
		return nil
	}
	return strings.Fields(string(output))
}
