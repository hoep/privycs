package main

import (
	"os/exec"
)

// execCommand wraps exec.Command to automatically prepend sudo for all system commands
// This function should be used instead of exec.Command directly throughout the agent
//
// Usage:
//   cmd := execCommand("ip", "addr", "show")  // becomes: sudo ip addr show
//   cmd := execCommand("wg", "show")          // becomes: sudo wg show
func execCommand(name string, args ...string) *exec.Cmd {
	// Prepend "sudo" to the command
	sudoArgs := append([]string{name}, args...)
	return exec.Command("sudo", sudoArgs...)
}

// execCommandWithoutSudo is for rare cases where sudo should NOT be used
// Use this ONLY when you explicitly need to run without sudo
func execCommandWithoutSudo(name string, args ...string) *exec.Cmd {
	return exec.Command(name, args...)
}

// Note: writeFileWithSudo is defined in openvpn_pki.go and uses a temp file + sudo mv approach
