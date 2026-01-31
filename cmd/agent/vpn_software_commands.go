package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// VPN Software Management Commands
// Handles installation and management of WireGuard, OpenVPN, and strongSwan

// Common binary search paths (some systems don't have /usr/sbin in PATH)
var binarySearchPaths = []string{
	"/usr/bin",
	"/usr/sbin",
	"/bin",
	"/sbin",
	"/usr/local/bin",
	"/usr/local/sbin",
}

// findBinary searches for a binary in common paths
// Returns the full path if found, empty string otherwise
func findBinary(name string) string {
	// First try exec.LookPath (uses PATH)
	if path, err := exec.LookPath(name); err == nil {
		return path
	}

	// Then try common paths
	for _, dir := range binarySearchPaths {
		path := dir + "/" + name
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	return ""
}

// binaryExists checks if a binary exists in PATH or common locations
func binaryExists(name string) bool {
	return findBinary(name) != ""
}

// vpnSoftwareStatusCommand returns the installation status of all VPN software
func (w *WebSocketAgent) vpnSoftwareStatusCommand(args map[string]interface{}) *CommandResult {
	logger.Info("VPN Software: Checking status")

	status := map[string]interface{}{
		"wireguard":  getWireGuardStatus(),
		"openvpn":    getOpenVPNStatus(),
		"strongswan": getStrongSwanStatus(),
	}

	return &CommandResult{
		Success: true,
		Result:  status,
	}
}

// vpnSoftwareInstallCommand installs VPN software
func (w *WebSocketAgent) vpnSoftwareInstallCommand(args map[string]interface{}) *CommandResult {
	software, _ := args["software"].(string)
	options, _ := args["options"].(map[string]interface{})

	logger.Info("VPN Software: Installing %s", software)

	switch software {
	case "wireguard":
		return installWireGuard(options)
	case "openvpn":
		return installOpenVPN(options)
	case "strongswan":
		return installStrongSwan(options)
	default:
		return &CommandResult{
			Success: false,
			Error:   "Unknown software: " + software,
		}
	}
}

// vpnSoftwareEnableCommand enables a VPN software service
func (w *WebSocketAgent) vpnSoftwareEnableCommand(args map[string]interface{}) *CommandResult {
	software, _ := args["software"].(string)

	logger.Info("VPN Software: Enabling %s", software)

	var serviceName string
	switch software {
	case "wireguard":
		// WireGuard doesn't have a main service - it's per-interface
		return &CommandResult{
			Success: true,
			Result: map[string]interface{}{
				"message": "WireGuard services are per-interface. Use wg-quick@<interface> to enable specific interfaces.",
			},
		}
	case "openvpn":
		serviceName = "openvpn"
	case "strongswan":
		serviceName = "strongswan-starter"
	default:
		return &CommandResult{
			Success: false,
			Error:   "Unknown software: " + software,
		}
	}

	// Enable service
	output, err := runCommand("systemctl", "enable", "--now", serviceName)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to enable %s: %v", software, err),
			Result:  map[string]interface{}{"output": output},
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"message": fmt.Sprintf("%s service enabled", software),
			"output":  output,
		},
	}
}

// vpnSoftwareDisableCommand disables a VPN software service
func (w *WebSocketAgent) vpnSoftwareDisableCommand(args map[string]interface{}) *CommandResult {
	software, _ := args["software"].(string)

	logger.Info("VPN Software: Disabling %s", software)

	var serviceName string
	switch software {
	case "wireguard":
		return &CommandResult{
			Success: true,
			Result: map[string]interface{}{
				"message": "WireGuard services are per-interface. Use wg-quick@<interface> to disable specific interfaces.",
			},
		}
	case "openvpn":
		serviceName = "openvpn"
	case "strongswan":
		serviceName = "strongswan-starter"
	default:
		return &CommandResult{
			Success: false,
			Error:   "Unknown software: " + software,
		}
	}

	// Disable service
	output, err := runCommand("systemctl", "disable", "--now", serviceName)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to disable %s: %v", software, err),
			Result:  map[string]interface{}{"output": output},
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"message": fmt.Sprintf("%s service disabled", software),
			"output":  output,
		},
	}
}

// getWireGuardStatus returns the status of WireGuard installation
func getWireGuardStatus() map[string]interface{} {
	status := map[string]interface{}{
		"status":          "not_installed",
		"installed":       false,
		"kernel_module":   false,
		"tools":           false,
		"service_enabled": false,
		"service_running": false,
	}

	// Check if wg tool is installed (check /usr/bin and /usr/sbin)
	if wgPath := findBinary("wg"); wgPath != "" {
		status["tools"] = true
		status["installed"] = true
		status["status"] = "installed"

		// Get version using full path
		if output, err := runCommand(wgPath, "--version"); err == nil {
			status["version"] = strings.TrimSpace(output)
		}
	}

	// Check if wg-quick is available
	if findBinary("wg-quick") != "" {
		status["tools"] = true
	}

	// Check kernel module
	if output, err := runCommand("lsmod"); err == nil && strings.Contains(output, "wireguard") {
		status["kernel_module"] = true
	}

	return status
}

// getOpenVPNStatus returns the status of OpenVPN installation
func getOpenVPNStatus() map[string]interface{} {
	status := map[string]interface{}{
		"status":          "not_installed",
		"installed":       false,
		"server":          false,
		"easyrsa":         false,
		"service_enabled": false,
		"service_running": false,
	}

	// Check if openvpn is installed (check /usr/bin and /usr/sbin)
	if openvpnPath := findBinary("openvpn"); openvpnPath != "" {
		status["server"] = true
		status["installed"] = true
		status["status"] = "installed"

		// Get version using full path
		if output, err := runCommand(openvpnPath, "--version"); err == nil {
			lines := strings.Split(output, "\n")
			if len(lines) > 0 {
				status["version"] = strings.TrimSpace(lines[0])
			}
		}
	}

	// Check if easy-rsa is installed
	if findBinary("easyrsa") != "" {
		status["easyrsa"] = true
	} else if fileExists("/usr/share/easy-rsa/easyrsa") {
		status["easyrsa"] = true
	}

	// Check service status
	if output, err := runCommand("systemctl", "is-enabled", "openvpn"); err == nil {
		status["service_enabled"] = strings.TrimSpace(output) == "enabled"
	}
	if output, err := runCommand("systemctl", "is-active", "openvpn"); err == nil {
		status["service_running"] = strings.TrimSpace(output) == "active"
	}

	return status
}

// getStrongSwanStatus returns the status of strongSwan installation
func getStrongSwanStatus() map[string]interface{} {
	status := map[string]interface{}{
		"status":          "not_installed",
		"installed":       false,
		"core":            false,
		"swanctl":         false,
		"charon":          false,
		"service_enabled": false,
		"service_running": false,
	}

	// Check if ipsec command is available (strongSwan core) - check /usr/sbin
	if ipsecPath := findBinary("ipsec"); ipsecPath != "" {
		status["core"] = true
		status["installed"] = true
		status["status"] = "installed"

		// Get version using full path
		if output, err := runCommand(ipsecPath, "--version"); err == nil {
			status["version"] = strings.TrimSpace(output)
		}
	}

	// Check if swanctl is available
	if findBinary("swanctl") != "" {
		status["swanctl"] = true
		status["installed"] = true
		status["status"] = "installed"
	}

	// Check if charon is available
	if findBinary("charon-systemd") != "" {
		status["charon"] = true
	} else if fileExists("/usr/lib/ipsec/charon") {
		status["charon"] = true
	} else if fileExists("/usr/libexec/ipsec/charon") {
		status["charon"] = true
	}

	// Check service status (try both strongswan and strongswan-starter)
	for _, serviceName := range []string{"strongswan-starter", "strongswan"} {
		if output, err := runCommand("systemctl", "is-enabled", serviceName); err == nil {
			if strings.TrimSpace(output) == "enabled" {
				status["service_enabled"] = true
			}
		}
		if output, err := runCommand("systemctl", "is-active", serviceName); err == nil {
			if strings.TrimSpace(output) == "active" {
				status["service_running"] = true
			}
		}
	}

	return status
}

// installWireGuard installs WireGuard
func installWireGuard(options map[string]interface{}) *CommandResult {
	// Detect package manager
	pm := detectPackageManager()

	var packages []string
	var output strings.Builder

	kernelModule := true
	tools := true
	if opt, ok := options["kernelModule"].(bool); ok {
		kernelModule = opt
	}
	if opt, ok := options["tools"].(bool); ok {
		tools = opt
	}

	switch pm {
	case PackageManagerAPT:
		// Update package list first
		out, err := runCommand("apt-get", "update")
		output.WriteString(out)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   "Failed to update package list",
				Result:  map[string]interface{}{"output": output.String()},
			}
		}

		if kernelModule {
			packages = append(packages, "wireguard")
		}
		if tools {
			packages = append(packages, "wireguard-tools")
		}

		if len(packages) > 0 {
			args := append([]string{"install", "-y"}, packages...)
			out, err = runCommand("apt-get", args...)
			output.WriteString(out)
			if err != nil {
				return &CommandResult{
					Success: false,
					Error:   "Failed to install WireGuard packages",
					Result:  map[string]interface{}{"output": output.String()},
				}
			}
		}

	case PackageManagerDNF, PackageManagerYUM:
		if kernelModule {
			packages = append(packages, "wireguard-tools")
		}
		if tools {
			packages = append(packages, "wireguard-tools")
		}

		args := append([]string{"install", "-y"}, packages...)
		out, err := runCommand(string(pm), args...)
		output.WriteString(out)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   "Failed to install WireGuard packages",
				Result:  map[string]interface{}{"output": output.String()},
			}
		}

	default:
		return &CommandResult{
			Success: false,
			Error:   "Unsupported package manager: " + string(pm),
		}
	}

	// Load kernel module
	if kernelModule {
		out, _ := runCommand("modprobe", "wireguard")
		output.WriteString(out)
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"message": "WireGuard installed successfully",
			"output":  output.String(),
		},
	}
}

// installOpenVPN installs OpenVPN
func installOpenVPN(options map[string]interface{}) *CommandResult {
	pm := detectPackageManager()
	var output strings.Builder

	server := true
	easyrsa := true
	if opt, ok := options["server"].(bool); ok {
		server = opt
	}
	if opt, ok := options["easyrsa"].(bool); ok {
		easyrsa = opt
	}

	var packages []string

	switch pm {
	case PackageManagerAPT:
		out, err := runCommand("apt-get", "update")
		output.WriteString(out)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   "Failed to update package list",
				Result:  map[string]interface{}{"output": output.String()},
			}
		}

		if server {
			packages = append(packages, "openvpn")
		}
		if easyrsa {
			packages = append(packages, "easy-rsa")
		}

		if len(packages) > 0 {
			args := append([]string{"install", "-y"}, packages...)
			out, err = runCommand("apt-get", args...)
			output.WriteString(out)
			if err != nil {
				return &CommandResult{
					Success: false,
					Error:   "Failed to install OpenVPN packages",
					Result:  map[string]interface{}{"output": output.String()},
				}
			}
		}

	case PackageManagerDNF, PackageManagerYUM:
		if server {
			packages = append(packages, "openvpn")
		}
		if easyrsa {
			packages = append(packages, "easy-rsa")
		}

		args := append([]string{"install", "-y"}, packages...)
		out, err := runCommand(string(pm), args...)
		output.WriteString(out)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   "Failed to install OpenVPN packages",
				Result:  map[string]interface{}{"output": output.String()},
			}
		}

	default:
		return &CommandResult{
			Success: false,
			Error:   "Unsupported package manager: " + string(pm),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"message": "OpenVPN installed successfully",
			"output":  output.String(),
		},
	}
}

// installStrongSwan installs strongSwan
func installStrongSwan(options map[string]interface{}) *CommandResult {
	pm := detectPackageManager()
	var output strings.Builder

	core := true
	swanctl := true
	charon := true
	if opt, ok := options["core"].(bool); ok {
		core = opt
	}
	if opt, ok := options["swanctl"].(bool); ok {
		swanctl = opt
	}
	if opt, ok := options["charon"].(bool); ok {
		charon = opt
	}

	var packages []string

	switch pm {
	case PackageManagerAPT:
		out, err := runCommand("apt-get", "update")
		output.WriteString(out)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   "Failed to update package list",
				Result:  map[string]interface{}{"output": output.String()},
			}
		}

		if core {
			packages = append(packages, "strongswan")
		}
		if swanctl {
			packages = append(packages, "strongswan-swanctl")
		}
		if charon {
			packages = append(packages, "charon-systemd")
		}
		// Add common plugins
		packages = append(packages, "libstrongswan-extra-plugins", "libcharon-extra-plugins")

		if len(packages) > 0 {
			args := append([]string{"install", "-y"}, packages...)
			out, err = runCommand("apt-get", args...)
			output.WriteString(out)
			if err != nil {
				return &CommandResult{
					Success: false,
					Error:   "Failed to install strongSwan packages",
					Result:  map[string]interface{}{"output": output.String()},
				}
			}
		}

	case PackageManagerDNF, PackageManagerYUM:
		if core {
			packages = append(packages, "strongswan")
		}
		// dnf/yum packages are named differently
		packages = append(packages, "strongswan-charon-nm")

		args := append([]string{"install", "-y"}, packages...)
		out, err := runCommand(string(pm), args...)
		output.WriteString(out)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   "Failed to install strongSwan packages",
				Result:  map[string]interface{}{"output": output.String()},
			}
		}

	default:
		return &CommandResult{
			Success: false,
			Error:   "Unsupported package manager: " + string(pm),
		}
	}

	// Enable and start the service
	out, _ := runCommand("systemctl", "enable", "strongswan-starter")
	output.WriteString(out)
	out, _ = runCommand("systemctl", "start", "strongswan-starter")
	output.WriteString(out)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"message": "strongSwan installed successfully",
			"output":  output.String(),
		},
	}
}
