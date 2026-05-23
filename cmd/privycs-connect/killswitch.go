package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync"
)

// ============================================================================
// KILL SWITCH
// ============================================================================
// Blocks all network traffic when the VPN disconnects unexpectedly.
// Platform-specific implementations:
//   Linux:   iptables rules
//   macOS:   pf anchor rules
//   Windows: WFP (Windows Filtering Platform) via PowerShell

// KillSwitch manages the network kill switch state
type KillSwitch struct {
	mu       sync.Mutex
	enabled  bool // User wants kill switch
	active   bool // Kill switch rules are currently applied
	log      *Logger
	vpnIface string // VPN interface name to allow
}

// NewKillSwitch creates a new kill switch instance
func NewKillSwitch(log *Logger) *KillSwitch {
	return &KillSwitch{log: log, vpnIface: "privycs0"}
}

// Enable turns on kill switch (rules applied on next Activate)
func (k *KillSwitch) Enable() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.enabled = true
	saveKillSwitchConfig(true)
	k.log.Info("Kill switch enabled")
}

// Disable turns off kill switch and removes any active rules
func (k *KillSwitch) Disable() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.enabled = false
	if k.active {
		k.removeRules()
		k.active = false
	}
	saveKillSwitchConfig(false)
	k.log.Info("Kill switch disabled")
}

// IsEnabled returns whether kill switch is enabled
func (k *KillSwitch) IsEnabled() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.enabled
}

// Activate applies the kill switch rules (blocks non-VPN traffic)
func (k *KillSwitch) Activate() {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.enabled || k.active {
		return
	}
	k.applyRules()
	k.active = true
	k.log.Info("Kill switch activated")
}

// Deactivate removes kill switch rules (allows normal traffic)
func (k *KillSwitch) Deactivate() {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.active {
		return
	}
	k.removeRules()
	k.active = false
	k.log.Info("Kill switch deactivated")
}

func (k *KillSwitch) applyRules() {
	switch runtime.GOOS {
	case "linux":
		k.applyLinux()
	case "darwin":
		k.applyMacOS()
	case "windows":
		k.applyWindows()
	}
}

func (k *KillSwitch) removeRules() {
	switch runtime.GOOS {
	case "linux":
		k.removeLinux()
	case "darwin":
		k.removeMacOS()
	case "windows":
		k.removeWindows()
	}
}

// ============================================================================
// Linux: iptables
// ============================================================================

func (k *KillSwitch) applyLinux() {
	rules := [][]string{
		// Create custom chain
		{"-N", "PRIVYCS_KS"},
		// Allow loopback
		{"-A", "PRIVYCS_KS", "-o", "lo", "-j", "ACCEPT"},
		// Allow VPN interface
		{"-A", "PRIVYCS_KS", "-o", k.vpnIface, "-j", "ACCEPT"},
		// Allow DHCP
		{"-A", "PRIVYCS_KS", "-p", "udp", "--dport", "67:68", "-j", "ACCEPT"},
		// Allow DNS to localhost only
		{"-A", "PRIVYCS_KS", "-d", "127.0.0.0/8", "-p", "udp", "--dport", "53", "-j", "ACCEPT"},
		// Allow established connections (for VPN handshake)
		{"-A", "PRIVYCS_KS", "-m", "state", "--state", "ESTABLISHED,RELATED", "-j", "ACCEPT"},
		// Allow WireGuard/OpenVPN/IPSec ports to VPN server
		{"-A", "PRIVYCS_KS", "-p", "udp", "--dport", "51820", "-j", "ACCEPT"},
		{"-A", "PRIVYCS_KS", "-p", "udp", "--dport", "1194", "-j", "ACCEPT"},
		{"-A", "PRIVYCS_KS", "-p", "udp", "--dport", "500", "-j", "ACCEPT"},
		{"-A", "PRIVYCS_KS", "-p", "udp", "--dport", "4500", "-j", "ACCEPT"},
		// Block everything else
		{"-A", "PRIVYCS_KS", "-j", "DROP"},
		// Insert jump to our chain at top of OUTPUT
		{"-I", "OUTPUT", "1", "-j", "PRIVYCS_KS"},
	}

	for _, rule := range rules {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		_ = exec.Command("iptables", rule...).Run()
	}
}

func (k *KillSwitch) removeLinux() {
	// Remove jump rule
	_ = exec.Command("iptables", "-D", "OUTPUT", "-j", "PRIVYCS_KS").Run()
	// Flush and delete chain
	_ = exec.Command("iptables", "-F", "PRIVYCS_KS").Run()
	_ = exec.Command("iptables", "-X", "PRIVYCS_KS").Run()
}

// ============================================================================
// macOS: pf (Packet Filter)
// ============================================================================

func (k *KillSwitch) applyMacOS() {
	anchor := `
# Privycs Kill Switch
block drop all
pass on lo0
pass on ` + k.vpnIface + `
pass out proto udp to any port {51820 1194 500 4500}
pass out proto tcp to any port {443 1194}
pass out on en0 proto udp from any to any port 67:68
`
	// Write anchor file
	anchorPath := "/etc/pf.anchors/privycs-killswitch"
	if err := writeFileRoot(anchorPath, []byte(anchor)); err != nil {
		k.log.Warning("Failed to write pf anchor: %v", err)
		return
	}

	// Load anchor
	_ = exec.Command("pfctl", "-a", "privycs-killswitch", "-f", anchorPath).Run()
	_ = exec.Command("pfctl", "-e").Run()
}

func (k *KillSwitch) removeMacOS() {
	_ = exec.Command("pfctl", "-a", "privycs-killswitch", "-F", "all").Run()
}

// ============================================================================
// Windows: WFP via PowerShell
// ============================================================================

func (k *KillSwitch) applyWindows() {
	ps := fmt.Sprintf(`
$vpnIface = '%s'
# Block all outbound except VPN
New-NetFirewallRule -DisplayName "Privycs Kill Switch - Block All" -Direction Outbound -Action Block -Enabled True -Profile Any -Group "PrivycsKS"
New-NetFirewallRule -DisplayName "Privycs Kill Switch - Allow VPN" -Direction Outbound -Action Allow -InterfaceAlias $vpnIface -Enabled True -Profile Any -Group "PrivycsKS"
New-NetFirewallRule -DisplayName "Privycs Kill Switch - Allow Loopback" -Direction Outbound -Action Allow -RemoteAddress 127.0.0.0/8 -Enabled True -Profile Any -Group "PrivycsKS"
New-NetFirewallRule -DisplayName "Privycs Kill Switch - Allow VPN Ports" -Direction Outbound -Action Allow -Protocol UDP -RemotePort 51820,1194,500,4500 -Enabled True -Profile Any -Group "PrivycsKS"
New-NetFirewallRule -DisplayName "Privycs Kill Switch - Allow DHCP" -Direction Outbound -Action Allow -Protocol UDP -RemotePort 67,68 -Enabled True -Profile Any -Group "PrivycsKS"
`, k.vpnIface)

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	_ = exec.Command("powershell", "-Command", ps).Run()
}

func (k *KillSwitch) removeWindows() {
	_ = exec.Command("powershell", "-Command",
		`Remove-NetFirewallRule -Group "PrivycsKS" -ErrorAction SilentlyContinue`).Run()
}

// ============================================================================
// Persistence
// ============================================================================

func saveKillSwitchConfig(enabled bool) {
	val := "0"
	if enabled {
		val = "1"
	}
	_ = writeFile(statePath("killswitch"), []byte(val))
}

func loadKillSwitchConfig() bool {
	data, err := readFile(statePath("killswitch"))
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(data)) == "1"
}

// writeFileRoot writes a file requiring root permissions
func writeFileRoot(path string, data []byte) error {
	return writeFile(path, data)
}
