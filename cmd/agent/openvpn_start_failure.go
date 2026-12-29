package main

import (
	"strconv"
	"strings"
)

// Why an OpenVPN server did not start is only in OpenVPN's log ("Cannot open
// TUN/TAP dev", "Address already in use"); systemd just reports exit code 1.

const openVPNServerLog = "/var/log/openvpn/openvpn.log"

// openVPNLogSize is the size of the log in bytes, 0 when there is none.
func openVPNLogSize() int64 {
	output, err := execCommand("stat", "-c", "%s", openVPNServerLog).Output()
	if err != nil {
		return 0
	}
	size, _ := strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
	return size
}

// openVPNStartFailure returns the last error OpenVPN logged after the log had
// the given size, "" when there is none.
func openVPNStartFailure(since int64) string {
	output, err := execCommand("tail", "-c", "+"+strconv.FormatInt(since+1, 10), openVPNServerLog).Output() // #nosec G204 -- number and fixed path
	if err != nil {
		return ""
	}
	reason := ""
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		for _, marker := range []string{"ERROR:", "Options error:", "bind failed", "Cannot "} {
			if strings.Contains(line, marker) {
				reason = line
				break
			}
		}
	}
	return reason
}
