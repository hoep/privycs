package main

import (
	"os"
	"regexp"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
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

// systemdRunning reports whether systemd manages this host.
var systemdRunning = func() bool {
	_, err := os.Stat("/run/systemd/system")
	return err == nil
}

// startOpenVPNDaemon runs the command that starts the OpenVPN daemon of an exit
// and returns its output.
//
// The daemon gets a systemd scope of its own. As a child of the agent it belongs
// to the service of the agent, and systemd ends every process of a service that
// stops: each restart or update of the agent cut all OpenVPN exits.
func startOpenVPNDaemon(command []string) (string, error) {
	if systemdRunning() {
		scope := append([]string{"--scope", "--quiet", "--collect"}, command...)
		output, err := execCommand("systemd-run", scope...).CombinedOutput()
		if err == nil {
			return string(output), nil
		}
		logger.Warning("OpenVPN exit did not start in a scope of its own, starting it directly: %v (%s)", err, strings.TrimSpace(string(output)))
	}
	output, err := execCommand(command[0], command[1:]...).CombinedOutput()
	return string(output), err
}
