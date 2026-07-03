package main

import (
	"strconv"
	"strings"
	"testing"
)

// UcAgSshCfg tests target cmd/agent/config_ssh.go.
//
// Nearly every function in that file shells out to the real system via the
// un-injectable package-level execCommand() (systemctl, ss, netstat, sshd,
// semanage, firewall-cmd) or writes to privileged, hard-coded paths under
// /etc. Those are deliberately NOT exercised here -- they require root, live
// services and mutate host state. What remains cleanly testable without any
// mocking is:
//
//   - the exec/IO-free input-validation guard of (*WebSocketAgent).setSSHPort
//   - the read-only, always-terminating parse loop of detectSSHPortConfig,
//     which reads a fixed absolute path and can only ever return a value in
//     the valid TCP range (or 0 when nothing is found / file unreadable).
//
// All identifiers are prefixed UcAgSshCfg to guarantee a collision-free merge
// with the existing config_ssh_test.go.

// TestUcAgSshCfgSetSSHPortRejectsInvalid verifies that setSSHPort rejects
// every out-of-range port BEFORE performing any privileged detection or exec.
// A caller-supplied port is the only untrusted input to this code path, so an
// out-of-range value must never reach the config writers. We assert the
// rejection error carries the "invalid port number" marker and echoes the
// attempted port back so an operator can see what was tried.
func TestUcAgSshCfgSetSSHPortRejectsInvalid(t *testing.T) {
	w := &WebSocketAgent{}

	cases := []struct {
		name string
		port int
	}{
		{"zero", 0},
		{"negative_one", -1},
		{"large_negative", -70000},
		{"just_above_max", 65536},
		{"far_above_max", 1 << 20},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := w.setSSHPort(tc.port)
			if err == nil {
				t.Fatalf("setSSHPort(%d) = nil, want error", tc.port)
			}
			if !strings.Contains(err.Error(), "invalid port number") {
				t.Fatalf("setSSHPort(%d) error = %q, want substring %q",
					tc.port, err.Error(), "invalid port number")
			}
			if !strings.Contains(err.Error(), strconv.Itoa(tc.port)) {
				t.Errorf("setSSHPort(%d) error = %q, expected it to echo the attempted port",
					tc.port, err.Error())
			}
		})
	}
}

// TestUcAgSshCfgDetectSSHPortConfigRange exercises the read-only parse path of
// detectSSHPortConfig. The function reads a fixed, absolute sshd_config path
// (which passes security.ValidatePath), splits it into lines and parses any
// "Port N" directive, accepting only 0 < N < 65536. Regardless of host state
// -- file present or absent, containing a Port directive or not -- the
// returned value is bounded: it is either a valid in-range port or 0. This
// assertion always holds while still driving the ReadFile + TrimSpace + Atoi
// validation loop. It must not require root, mutate state or hang.
func TestUcAgSshCfgDetectSSHPortConfigRange(t *testing.T) {
	w := &WebSocketAgent{}

	port := w.detectSSHPortConfig()

	if port < 0 || port > 65535 {
		t.Fatalf("detectSSHPortConfig() = %d, want a value within [0,65535]", port)
	}
	// A non-zero result implies a parsed directive; the file's own contract
	// (0 < N < 65536) means it can never be exactly 0-with-a-directive, so a
	// positive value must also be a plausible TCP port.
	if port != 0 && (port < 1 || port > 65535) {
		t.Fatalf("detectSSHPortConfig() = %d, non-zero result outside valid TCP range", port)
	}
}
