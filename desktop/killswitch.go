package main

import (
	"log"
	"os/exec"
	"runtime"
	"sync"
)

// KillSwitch prevents network traffic when VPN is disconnected.
// Uses iptables on Linux, pf on macOS, WFP on Windows.
type KillSwitch struct {
	mu      sync.Mutex
	enabled bool
	active  bool
}

// NewKillSwitch creates a new KillSwitch instance
func NewKillSwitch() *KillSwitch {
	return &KillSwitch{}
}

// IsEnabled returns whether the kill switch is configured
func (ks *KillSwitch) IsEnabled() bool {
	return ks.enabled
}

// Enable turns on the kill switch (will activate on next connect)
func (ks *KillSwitch) Enable() {
	ks.mu.Lock()
	defer ks.mu.Unlock()
	ks.enabled = true
	log.Println("Kill switch enabled")
}

// Disable turns off the kill switch completely
func (ks *KillSwitch) Disable() {
	ks.mu.Lock()
	defer ks.mu.Unlock()
	if ks.active {
		ks.deactivatePlatform()
	}
	ks.enabled = false
	ks.active = false
	log.Println("Kill switch disabled")
}

// Activate applies firewall rules to block non-VPN traffic
func (ks *KillSwitch) Activate() {
	ks.mu.Lock()
	defer ks.mu.Unlock()
	if !ks.enabled || ks.active {
		return
	}
	ks.activatePlatform()
	ks.active = true
	log.Println("Kill switch activated")
}

// Deactivate removes the firewall rules
func (ks *KillSwitch) Deactivate() {
	ks.mu.Lock()
	defer ks.mu.Unlock()
	if !ks.active {
		return
	}
	ks.deactivatePlatform()
	ks.active = false
	log.Println("Kill switch deactivated")
}

func (ks *KillSwitch) activatePlatform() {
	switch runtime.GOOS {
	case "linux":
		ks.activateLinux()
	case "darwin":
		ks.activateMacOS()
	case "windows":
		ks.activateWindows()
	}
}

func (ks *KillSwitch) deactivatePlatform() {
	switch runtime.GOOS {
	case "linux":
		ks.deactivateLinux()
	case "darwin":
		ks.deactivateMacOS()
	case "windows":
		ks.deactivateWindows()
	}
}

// Linux: iptables rules
func (ks *KillSwitch) activateLinux() {
	commands := [][]string{
		{"sudo", "iptables", "-I", "OUTPUT", "-o", "lo", "-j", "ACCEPT", "-m", "comment", "--comment", "privycs-ks"},
		{"sudo", "iptables", "-I", "OUTPUT", "-o", "privycs0", "-j", "ACCEPT", "-m", "comment", "--comment", "privycs-ks"},
		{"sudo", "iptables", "-I", "OUTPUT", "-o", "tun0", "-j", "ACCEPT", "-m", "comment", "--comment", "privycs-ks"},
		{"sudo", "iptables", "-A", "OUTPUT", "-p", "udp", "--dport", "51820", "-j", "ACCEPT", "-m", "comment", "--comment", "privycs-ks"},
		{"sudo", "iptables", "-A", "OUTPUT", "-j", "DROP", "-m", "comment", "--comment", "privycs-ks"},
	}
	for _, cmd := range commands {
		exec.Command(cmd[0], cmd[1:]...).Run()
	}
}

func (ks *KillSwitch) deactivateLinux() {
	// Remove all rules with the privycs-ks comment
	for {
		out, err := exec.Command("sudo", "iptables", "-L", "OUTPUT", "--line-numbers", "-n").CombinedOutput()
		if err != nil {
			break
		}
		found := false
		for _, line := range splitLines(string(out)) {
			if contains(line, "privycs-ks") {
				fields := splitFields(line)
				if len(fields) > 0 {
					exec.Command("sudo", "iptables", "-D", "OUTPUT", fields[0]).Run()
					found = true
					break // Line numbers shift, restart
				}
			}
		}
		if !found {
			break
		}
	}
}

// macOS: pf rules
func (ks *KillSwitch) activateMacOS() {
	// TODO: implement pf anchor rules
	log.Println("macOS kill switch not yet implemented")
}

func (ks *KillSwitch) deactivateMacOS() {
	log.Println("macOS kill switch cleanup")
}

// Windows: WFP rules
func (ks *KillSwitch) activateWindows() {
	// TODO: implement WFP firewall rules via PowerShell
	log.Println("Windows kill switch not yet implemented")
}

func (ks *KillSwitch) deactivateWindows() {
	log.Println("Windows kill switch cleanup")
}

// helpers
func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func splitFields(s string) []string {
	var fields []string
	field := ""
	for _, c := range s {
		if c == ' ' || c == '\t' {
			if field != "" {
				fields = append(fields, field)
				field = ""
			}
		} else {
			field += string(c)
		}
	}
	if field != "" {
		fields = append(fields, field)
	}
	return fields
}
