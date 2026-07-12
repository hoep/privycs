package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// vpnSoftwareStatusCommand returns the installation status of all VPN software
func (w *WebSocketAgent) vpnSoftwareStatusCommand(args map[string]interface{}) *CommandResult {
	logger.Info("VPN Software: Checking status")

	status := map[string]interface{}{
		"wireguard":  getWireGuardStatus(),
		"amneziawg":  getAmneziaWGStatus(),
		"openvpn":    getOpenVPNStatus(),
		"strongswan": getStrongSwanStatus(),
		// Containers (LXC/docker) share the host kernel and cannot load
		// modules. The frontend uses this to disable the WireGuard /
		// AmneziaWG "install kernel module" option on containers.
		"is_container": detectIsContainer(),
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
	case "amneziawg":
		return installAmneziaWG(options)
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
	case "amneziawg":
		// AmneziaWG is also per-interface — awg-quick@<iface>.service
		return &CommandResult{
			Success: true,
			Result: map[string]interface{}{
				"message": "AmneziaWG services are per-interface. Use awg-quick@<interface> to enable specific interfaces.",
			},
		}
	case "openvpn":
		// Debian ships a top-level openvpn.service; RHEL/Fedora ship only the
		// openvpn-server@ template, so there is nothing global to enable there.
		if !unitExists("openvpn") {
			return &CommandResult{Success: true, Result: map[string]interface{}{
				"message": "OpenVPN uses per-interface services here (openvpn-server@<name>); no global service to enable.",
			}}
		}
		serviceName = "openvpn"
	case "strongswan":
		// strongswan-starter (legacy Debian) vs strongswan (RHEL / modern) -- use
		// whichever unit this host actually ships.
		serviceName = firstAvailableUnit("strongswan", "strongswan-starter")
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
	case "amneziawg":
		return &CommandResult{
			Success: true,
			Result: map[string]interface{}{
				"message": "AmneziaWG services are per-interface. Use awg-quick@<interface> to disable specific interfaces.",
			},
		}
	case "openvpn":
		if !unitExists("openvpn") {
			return &CommandResult{Success: true, Result: map[string]interface{}{
				"message": "OpenVPN uses per-interface services here (openvpn-server@<name>); nothing global to disable.",
			}}
		}
		serviceName = "openvpn"
	case "strongswan":
		serviceName = firstAvailableUnit("strongswan", "strongswan-starter")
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

	// Service enablement. Debian ships a top-level openvpn.service meta-unit;
	// RHEL/Fedora ship ONLY the openvpn-server@.service / openvpn-client@.service
	// templates (there is no plain openvpn.service), so `is-enabled openvpn` errors
	// there and the UI wrongly reports OpenVPN "installed but not enabled",
	// blocking deploys. On such template-only systems there is no global service to
	// enable -- an installed openvpn is ready to use (each interface enables its
	// own openvpn-server@<name> instance at deploy time), so treat installed as
	// enabled rather than surfacing a false "not enabled".
	if output, err := runCommand("systemctl", "is-enabled", "openvpn"); err == nil {
		status["service_enabled"] = strings.TrimSpace(output) == "enabled"
	} else if status["installed"] == true {
		status["service_enabled"] = true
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
	if swanctlPath := findBinary("swanctl"); swanctlPath != "" {
		status["swanctl"] = true
		status["installed"] = true
		status["status"] = "installed"

		// On RHEL the legacy `ipsec` starter binary is often absent (swanctl +
		// charon-systemd only), so the version stayed blank. Fall back to
		// `swanctl --version` when the ipsec probe above did not set one.
		if _, ok := status["version"]; !ok {
			if output, err := runCommand(swanctlPath, "--version"); err == nil {
				status["version"] = strings.TrimSpace(output)
			}
		}
	}

	// Check if charon is available
	switch {
	case findBinary("charon-systemd") != "":
		status["charon"] = true
	case fileExists("/usr/lib/ipsec/charon"):
		status["charon"] = true
	case fileExists("/usr/libexec/ipsec/charon"):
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

	// Container guard (mirrors installAmneziaWG): containers (LXC/docker)
	// share the host kernel and cannot load modules. Skip the kernel
	// module there and install only userspace tools.
	if kernelModule && detectIsContainer() {
		output.WriteString("[note] running in a container — skipping kernel module install (the host already owns the kernel)\n")
		logger.Info("VPN Software: WireGuard install detected container, will only install userspace tools")
		kernelModule = false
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

	// Enable and start the service (strongswan-starter on legacy Debian,
	// strongswan on RHEL / modern installs -- pick whichever this host ships).
	ssUnit := firstAvailableUnit("strongswan", "strongswan-starter")
	out, _ := runCommand("systemctl", "enable", ssUnit)
	output.WriteString(out)
	out, _ = runCommand("systemctl", "start", ssUnit)
	output.WriteString(out)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"message": "strongSwan installed successfully",
			"output":  output.String(),
		},
	}
}

// getAmneziaWGStatus returns the status of AmneziaWG installation.
// Mirrors getWireGuardStatus shape: kernel module + userspace tools (awg, awg-quick).
// AmneziaWG service management is per-interface (awg-quick@<iface>.service),
// so service_enabled / service_running stay false at this level (the same
// applies to WireGuard).
func getAmneziaWGStatus() map[string]interface{} {
	status := map[string]interface{}{
		"status":          "not_installed",
		"installed":       false,
		"kernel_module":   false,
		"tools":           false,
		"service_enabled": false,
		"service_running": false,
	}

	if awgPath := findBinary("awg"); awgPath != "" {
		status["tools"] = true
		status["installed"] = true
		status["status"] = "installed"

		if output, err := runCommand(awgPath, "--version"); err == nil {
			status["version"] = strings.TrimSpace(output)
		}
	}

	if findBinary("awg-quick") != "" {
		status["tools"] = true
	}

	// Kernel module name as exposed by the DKMS package
	if output, err := runCommand("lsmod"); err == nil && strings.Contains(output, "amneziawg") {
		status["kernel_module"] = true
	}

	return status
}

// installAmneziaWG installs AmneziaWG (kernel module via DKMS + userspace
// tools). Self-contained: configures the Amnezia PPA via
// keyserver.ubuntu.com keyring, detects whether the agent is running in
// an LXC/container (in which case the kernel module is the HOST's job
// and we silently skip it), and reports a verbose `output` string on
// failure for the UI to show.
//
// No dependency on a bundled scripts/install_amneziawg.sh: the agent
// package may not ship the script (host-side installs are out of scope
// for the agent binary), so we replicate the essential steps inline.
//
// Behavior:
//
//   - Container (LXC): only installs amneziawg-tools. The agent has no
//     way to load a kernel module from inside the container; the
//     operator must run the host-side install separately.
//   - Host (bare metal / VM): installs amneziawg-dkms + amneziawg-tools,
//     installs kernel headers, modprobes the module, writes
//     /etc/modules-load.d/amneziawg.conf for auto-load on boot.
func installAmneziaWG(options map[string]interface{}) *CommandResult {
	pm := detectPackageManager()
	var output strings.Builder

	tools := true
	if opt, ok := options["tools"].(bool); ok {
		tools = opt
	}
	wantKernelModule := true
	if opt, ok := options["kernelModule"].(bool); ok {
		wantKernelModule = opt
	}

	// Container detection. systemd-detect-virt --container returns "none"
	// on bare metal and the container type otherwise. If it errors we
	// assume host (safer default — fewer false-positives).
	inContainer := false
	if out, err := runCommand("systemd-detect-virt", "--container"); err == nil {
		v := strings.TrimSpace(out)
		if v != "" && v != "none" {
			inContainer = true
		}
	}
	if inContainer && wantKernelModule {
		output.WriteString("[note] running in a container — skipping kernel module install (the host already owns the kernel)\n")
		logger.Info("VPN Software: AmneziaWG install detected container, will only install userspace tools")
		wantKernelModule = false
	}

	switch pm {
	case PackageManagerAPT:
		result := installAmneziaWGDebian(&output, wantKernelModule, tools, inContainer)
		if result != nil {
			return result
		}

	case PackageManagerDNF, PackageManagerYUM:
		// Set up the Amnezia COPR ourselves (mirrors scripts/install_amneziawg.sh)
		// so a fresh RHEL/Fedora host installs AWG without manual prep.
		_, _ = runCommand(string(pm), "install", "-y", "dnf-plugins-core", "epel-release")
		// The COPR has no epel-10/rhel-10 chroot; on EL10+ 'copr enable' auto-
		// detects epel-10 and fails (no repo file written). Enable the native
		// CentOS Stream chroot explicitly there -- binary-compatible with
		// AlmaLinux/RHEL 10. EL8/9 auto-detect works.
		coprArgs := []string{"copr", "enable", "-y", "amneziavpn/amneziawg"}
		elMajor := 0
		if out, err := runCommand("rpm", "-E", "%rhel"); err == nil {
			_, _ = fmt.Sscanf(strings.TrimSpace(out), "%d", &elMajor)
		}
		if elMajor >= 10 {
			arch := "x86_64"
			if out, err := runCommand("uname", "-m"); err == nil {
				arch = strings.TrimSpace(out)
			}
			coprArgs = append(coprArgs, fmt.Sprintf("centos-stream-%d-%s", elMajor, arch))
		}
		if out, err := runCommand(string(pm), coprArgs...); err != nil {
			output.WriteString(out)
			output.WriteString("[warn] copr enable amneziavpn/amneziawg failed: " + err.Error() + "\n")
		}

		// DKMS build prerequisites. dkms lives in EPEL (enabled above); without
		// them amneziawg-dkms cannot build ('dkms: command not found') and no
		// kernel module is produced. kernel-devel must match the running kernel;
		// fall back to the generic package when the exact version is absent.
		if wantKernelModule && !inContainer {
			_, _ = runCommand(string(pm), "install", "-y", "gcc", "make", "dkms")
			kernel := strings.TrimSpace(runtimeUname())
			if _, err := runCommand(string(pm), "install", "-y", "kernel-devel-"+kernel); err != nil {
				output.WriteString("[warn] kernel-devel-" + kernel + " unavailable; installing generic kernel-devel\n")
				_, _ = runCommand(string(pm), "install", "-y", "kernel-devel")
			}
		}

		var packages []string
		if wantKernelModule {
			packages = append(packages, "amneziawg-dkms")
		}
		if tools {
			packages = append(packages, "amneziawg-tools")
		}
		// The amneziawg-dkms pre_build downloads the kernel source via dnf, which
		// may prompt to import repo GPG keys -- interactive in a non-TTY build =>
		// hang. Pre-import all repo keys so the source download runs unattended.
		if keys, _ := filepath.Glob("/etc/pki/rpm-gpg/*"); len(keys) > 0 {
			_, _ = runCommand("rpm", append([]string{"--import"}, keys...)...)
		}

		args := append([]string{"install", "-y"}, packages...)
		out, err := runCommand(string(pm), args...)
		output.WriteString(out)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   "Failed to install AmneziaWG packages on RHEL/Fedora. Run 'dnf copr enable amneziavpn/amneziawg' on the host first, then retry.",
				Result:  map[string]interface{}{"output": output.String()},
			}
		}

	default:
		return &CommandResult{
			Success: false,
			Error:   "Unsupported package manager: " + string(pm),
		}
	}

	// Load kernel module on host. Skipped in container (already filtered
	// above). Failures here are non-fatal — the tools install still
	// succeeded, the operator can troubleshoot via `modprobe -v amneziawg`.
	if wantKernelModule && !inContainer {
		if out, err := runCommand("modprobe", "amneziawg"); err == nil {
			output.WriteString(out)
			output.WriteString("[ok] amneziawg kernel module loaded\n")
			// Persist auto-load on boot.
			_ = writeFileWithSudo("/etc/modules-load.d/amneziawg.conf", []byte("amneziawg\n"), 0o644)
		} else {
			output.WriteString("[warn] modprobe amneziawg failed: " + err.Error() + "\n")
		}
	}

	msg := "AmneziaWG installed successfully"
	if inContainer {
		msg = "AmneziaWG userspace tools installed (container — host kernel module already required)"
	}
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"message": msg,
			"output":  output.String(),
		},
	}
}

// installAmneziaWGDebian is the apt-based install path for Debian / Ubuntu
// / Proxmox. Sets up the Amnezia PPA keyring inline (modern signed-by
// approach, no apt-key — Debian 12+ removed it), pins the suite to jammy
// for forward-compat with Trixie / Proxmox 9, then runs apt-get install.
//
// Returns nil on success, a CommandResult with Success=false on failure.
func installAmneziaWGDebian(output *strings.Builder, wantKernelModule, tools, inContainer bool) *CommandResult {
	const (
		gpgKeyID = "57290828"
		keyring  = "/etc/apt/keyrings/amnezia.gpg"
		listFile = "/etc/apt/sources.list.d/amnezia.list"
		ppaURL   = "https://ppa.launchpadcontent.net/amnezia/ppa/ubuntu"
		ppaSuite = "jammy"
	)

	// 1. apt-get update + base tools needed for keyring + curl
	if out, err := runCommand("apt-get", "update"); err != nil {
		output.WriteString(out)
		return &CommandResult{
			Success: false,
			Error:   "Failed initial apt-get update: " + err.Error(),
			Result:  map[string]interface{}{"output": output.String()},
		}
	}
	if out, err := runCommand("apt-get", "install", "-y", "--no-install-recommends",
		"gnupg2", "ca-certificates", "curl"); err != nil {
		output.WriteString(out)
		return &CommandResult{
			Success: false,
			Error:   "Failed to install keyring prerequisites (gnupg/curl): " + err.Error(),
			Result:  map[string]interface{}{"output": output.String()},
		}
	}

	// 2. Install kernel headers for DKMS (host only)
	if wantKernelModule && !inContainer {
		kernel := strings.TrimSpace(runtimeUname())
		var headersPkg string
		if strings.HasSuffix(kernel, "-pve") {
			headersPkg = "proxmox-headers-" + kernel
		} else {
			headersPkg = "linux-headers-" + kernel
		}
		buildPkgs := []string{"build-essential", "dkms", "dwarves", headersPkg}
		out, err := runCommand("apt-get", append([]string{"install", "-y", "--no-install-recommends"}, buildPkgs...)...)
		if err != nil {
			// Headers for the RUNNING kernel can be missing from the configured
			// repos (common on cloud images where the booted kernel is older than
			// the current mirror). Refresh the index once and retry the EXACT
			// package. We deliberately never SUBSTITUTE a meta headers package
			// (linux-headers-amd64 / -cloud-amd64) FOR the running-kernel headers
			// as a fallback here: DKMS must build against headers matching the
			// running kernel, not the latest one — using a meta package in place
			// of the pinned headers would only move the failure into the module
			// build. (The additive meta install below is a separate concern: it
			// tracks FUTURE kernels for DKMS auto-rebuild and never replaces the
			// pinned running-kernel headers.)
			output.WriteString(out)
			_, _ = runCommand("apt-get", "update")
			out2, err2 := runCommand("apt-get", append([]string{"install", "-y", "--no-install-recommends"}, buildPkgs...)...)
			output.WriteString(out2)
			if err2 != nil {
				return &CommandResult{
					Success: false,
					Error:   kernelHeadersErrorHint(kernel, headersPkg, err2),
					Result:  map[string]interface{}{"output": output.String()},
				}
			}
		} else {
			output.WriteString(out)
		}
		output.WriteString("[ok] build prerequisites installed (" + headersPkg + ")\n")

		// Best-effort: also pull the headers METAPACKAGE so a future kernel
		// upgrade drags in matching headers and DKMS auto-rebuilds AWG on the new
		// kernel. Never fatal — minimal/offline mirrors may lack it, and the
		// pinned headers above already cover the running kernel for the immediate
		// build; a hard failure here would regress "install completes without AWG".
		// Ubuntu ships linux-headers-generic; plain Debian uses the per-arch
		// metapackage; Proxmox uses proxmox-default-headers.
		var headersMeta string
		switch {
		case strings.HasSuffix(kernel, "-pve"):
			headersMeta = "proxmox-default-headers"
		case osReleaseID() == "ubuntu":
			headersMeta = "linux-headers-generic"
		default:
			arch := "amd64"
			if aout, aerr := runCommand("dpkg", "--print-architecture"); aerr == nil {
				if a := strings.TrimSpace(aout); a != "" {
					arch = a
				}
			}
			headersMeta = "linux-headers-" + arch
		}
		if mout, merr := runCommand("apt-get", "install", "-y", "--no-install-recommends", headersMeta); merr != nil {
			output.WriteString("[warn] headers metapackage " + headersMeta + " unavailable — DKMS auto-rebuild on future kernels may lag: " + merr.Error() + "\n")
		} else {
			output.WriteString(mout)
			output.WriteString("[ok] headers metapackage installed (" + headersMeta + ")\n")
		}
	}

	// 3. Set up the Amnezia PPA keyring via keyserver.ubuntu.com.
	//    Idempotent — overwrites the keyring file each run.
	// Ensure dir exists; the empty file is harmless and won't conflict.
	_ = writeFileWithSudo("/etc/apt/keyrings/.gitkeep", []byte{}, 0o644)
	keyURL := "https://keyserver.ubuntu.com/pks/lookup?op=get&search=0x" + gpgKeyID
	keyOut, err := runCommand("bash", "-c",
		"curl -fsSL '"+keyURL+"' | gpg --dearmor --yes -o "+keyring+
			" && chmod 0644 "+keyring)
	output.WriteString(keyOut)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   "Failed to fetch/install Amnezia PPA signing key: " + err.Error(),
			Result:  map[string]interface{}{"output": output.String()},
		}
	}
	output.WriteString("[ok] Amnezia PPA keyring installed at " + keyring + "\n")

	// 4. Write the apt source list. Idempotent.
	listContent := "deb [signed-by=" + keyring + "] " + ppaURL + " " + ppaSuite + " main\n"
	if err := writeFileWithSudo(listFile, []byte(listContent), 0o644); err != nil {
		return &CommandResult{
			Success: false,
			Error:   "Failed to write " + listFile + ": " + err.Error(),
			Result:  map[string]interface{}{"output": output.String()},
		}
	}
	output.WriteString("[ok] Amnezia apt source list installed at " + listFile + "\n")

	// 5. apt-get update against the new PPA + install AWG packages.
	if out, err := runCommand("apt-get", "update"); err != nil {
		output.WriteString(out)
		return &CommandResult{
			Success: false,
			Error:   "apt-get update with Amnezia PPA failed: " + err.Error(),
			Result:  map[string]interface{}{"output": output.String()},
		}
	}

	var packages []string
	if wantKernelModule {
		packages = append(packages, "amneziawg-dkms")
	}
	if tools {
		packages = append(packages, "amneziawg-tools")
	}
	if len(packages) == 0 {
		return &CommandResult{
			Success: false,
			Error:   "Neither kernel module nor tools selected — nothing to install.",
		}
	}
	args := append([]string{"install", "-y", "--no-install-recommends"}, packages...)
	if out, err := runCommand("apt-get", args...); err != nil {
		output.WriteString(out)
		hint := ""
		if wantKernelModule {
			hint = " — DKMS may have failed (check /var/lib/dkms/amneziawg/*/build/make.log)"
		}
		return &CommandResult{
			Success: false,
			Error:   "apt-get install of " + strings.Join(packages, ",") + " failed: " + err.Error() + hint,
			Result:  map[string]interface{}{"output": output.String()},
		}
	}
	output.WriteString("[ok] installed: " + strings.Join(packages, " ") + "\n")
	return nil
}

// osReleaseID reads the ID= field from /etc/os-release (e.g. "ubuntu",
// "debian"). Returns "" when the file is absent or unreadable. Used to pick
// the correct headers METAPACKAGE — Ubuntu ships linux-headers-generic, plain
// Debian uses the per-arch linux-headers-<arch> metapackage.
func osReleaseID() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ID=") {
			v := strings.TrimPrefix(line, "ID=")
			return strings.Trim(v, "\"'")
		}
	}
	return ""
}

// runtimeUname returns the running kernel string (uname -r). Cached at
// process start would be premature optimisation — Linux kernel doesn't
// change without reboot.
func runtimeUname() string {
	if out, err := runCommand("uname", "-r"); err == nil {
		return out
	}
	return ""
}

// kernelHeadersErrorHint builds an actionable error message when the kernel
// headers matching the RUNNING kernel cannot be installed (apt exit 100 =
// package not found). The correct fix is always to align the running kernel
// with what the configured repos provide and reboot — never to install a
// mismatched meta headers package, which would only defer the failure to the
// DKMS module build.
func kernelHeadersErrorHint(kernel, headersPkg string, cause error) string {
	// Derive the architecture (last segment, e.g. amd64 / arm64).
	parts := strings.Split(kernel, "-")
	arch := parts[len(parts)-1]
	switch {
	case strings.HasSuffix(kernel, "-pve"):
		return fmt.Sprintf("Proxmox kernel headers %q are not available for the running kernel %s. "+
			"On the Proxmox HOST install the matching headers (and make sure the host kernel matches), then retry: "+
			"apt-get install -y proxmox-headers-%s. [apt: %v]", headersPkg, kernel, kernel, cause)
	case strings.Contains(kernel, "-cloud-"):
		return fmt.Sprintf("Kernel headers %q are not available in the configured apt repositories. "+
			"This usually means the running kernel (%s) is older than the current repo kernel — common on cloud images. "+
			"Fix on the host, then retry the install: sudo apt-get install -y linux-image-cloud-%s linux-headers-cloud-%s && sudo reboot. "+
			"(Do not install meta headers alone — DKMS needs headers matching the running kernel.) [apt: %v]",
			headersPkg, kernel, arch, arch, cause)
	default:
		return fmt.Sprintf("Kernel headers %q are not available in the configured apt repositories for the running kernel %s. "+
			"Align the running kernel with the repo and reboot, then retry: sudo apt-get install -y linux-image-%s linux-headers-%s && sudo reboot. [apt: %v]",
			headersPkg, kernel, arch, arch, cause)
	}
}
