// cmd/agent/suricata_install.go
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// suricataInstall installs Suricata IDS/IPS natively without external scripts
func (w *WebSocketAgent) suricataInstall(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)
	homeNet, _ := args["home_net"].(string)
	mode, _ := args["mode"].(string)

	// Validate required arguments
	if interfaceName == "" {
		return &CommandResult{Success: false, Error: "interface is required"}
	}
	if homeNet == "" {
		return &CommandResult{Success: false, Error: "home_net is required"}
	}
	if mode == "" {
		mode = "ids"
	}
	if mode != "ids" && mode != "ips" {
		return &CommandResult{Success: false, Error: "mode must be 'ids' or 'ips'"}
	}

	logger.Info("Suricata: Starting installation (interface=%s, home_net=%s, mode=%s)", interfaceName, homeNet, mode)

	// Step 1: Validate input
	w.sendProgress("check", 5, "Validating input arguments", "in_progress")

	if err := w.validateInterface(interfaceName); err != nil {
		w.sendProgress("check", 5, fmt.Sprintf("Interface validation failed: %v", err), "error")
		return &CommandResult{Success: false, Error: err.Error()}
	}

	if err := w.validateHomenetCIDRs(homeNet); err != nil {
		w.sendProgress("check", 5, fmt.Sprintf("HOME_NET validation failed: %v", err), "error")
		return &CommandResult{Success: false, Error: err.Error()}
	}

	w.sendProgress("check", 10, "Input validation passed", "in_progress")

	// Step 2: Detect distribution
	w.sendProgress("check", 15, "Detecting Linux distribution", "in_progress")
	distro, err := w.detectDistribution()
	if err != nil {
		w.sendProgress("check", 15, fmt.Sprintf("Distribution detection failed: %v", err), "error")
		return &CommandResult{Success: false, Error: err.Error()}
	}
	w.sendProgress("check", 20, fmt.Sprintf("Detected distribution: %s", distro), "in_progress")

	// Step 3: Install packages
	w.sendProgress("packages", 25, "Installing Suricata packages", "in_progress")
	if err := w.installSuricataPackages(distro); err != nil {
		w.sendProgress("packages", 25, fmt.Sprintf("Package installation failed: %v", err), "error")
		return &CommandResult{Success: false, Error: err.Error()}
	}
	w.sendProgress("packages", 40, "Suricata packages installed successfully", "in_progress")

	// Step 4: Configure Suricata
	w.sendProgress("config", 50, "Configuring Suricata", "in_progress")
	if err := w.configureSuricata(interfaceName, homeNet, mode); err != nil {
		w.sendProgress("config", 50, fmt.Sprintf("Configuration failed: %v", err), "error")
		return &CommandResult{Success: false, Error: err.Error()}
	}
	w.sendProgress("config", 60, "Suricata configured successfully", "in_progress")

	// Step 5: Update rules
	w.sendProgress("rules", 65, "Updating Suricata rules", "in_progress")
	if err := w.updateSuricataRules(); err != nil {
		w.sendProgress("rules", 65, fmt.Sprintf("Rules update failed: %v", err), "error")
		return &CommandResult{Success: false, Error: err.Error()}
	}
	w.sendProgress("rules", 75, "Suricata rules updated successfully", "in_progress")

	// Step 6: Enable and start service
	w.sendProgress("service", 80, "Configuring systemd service", "in_progress")
	if err := w.configureSuricataService(interfaceName); err != nil {
		w.sendProgress("service", 80, fmt.Sprintf("Service configuration failed: %v", err), "error")
		return &CommandResult{Success: false, Error: err.Error()}
	}

	w.sendProgress("service", 90, "Starting Suricata service", "in_progress")
	if err := w.startSuricataService(); err != nil {
		w.sendProgress("service", 90, fmt.Sprintf("Service start failed: %v", err), "error")
		return &CommandResult{Success: false, Error: err.Error()}
	}
	w.sendProgress("service", 95, "Suricata service started successfully", "in_progress")

	// Step 7: Verify installation
	w.sendProgress("verify", 98, "Verifying installation", "in_progress")
	if err := w.verifySuricataInstallation(); err != nil {
		w.sendProgress("verify", 98, fmt.Sprintf("Verification failed: %v", err), "error")
		return &CommandResult{Success: false, Error: err.Error()}
	}

	w.sendProgress("verify", 100, "Installation completed successfully", "success")
	logger.Info("Suricata installation completed")

	return &CommandResult{
		Success: true,
		Error:   "Suricata installed successfully",
	}
}

// sendProgress sends installation progress to gateway
func (w *WebSocketAgent) sendProgress(step string, progress int, message string, status string) {
	progressMsg := GatewayMessage{
		Type:      "suricata_install_progress",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"step":     step,
			"progress": progress,
			"log":      message,
			"status":   status,
		},
	}

	if err := w.SendMessage(progressMsg); err != nil {
		logger.Error("Failed to send progress: %v", err)
	}

	logger.Debug("Step: %s, Progress: %d%%, Status: %s, Message: %s", step, progress, status, message)
}

// validateInterface validates network interface exists
func (w *WebSocketAgent) validateInterface(ifname string) error {
	cmd := execCommand("ip", "link", "show", ifname)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("network interface %s does not exist", ifname)
	}
	return nil
}

// validateHomenetCIDRs validates HOME_NET CIDR format(s)
func (w *WebSocketAgent) validateHomenetCIDRs(homeNet string) error {
	cidrs := strings.Split(homeNet, ",")
	for _, cidr := range cidrs {
		cidr = strings.TrimSpace(cidr)
		// Basic CIDR validation
		if !strings.Contains(cidr, "/") {
			return fmt.Errorf("invalid CIDR format: %s", cidr)
		}
		parts := strings.Split(cidr, "/")
		if len(parts) != 2 {
			return fmt.Errorf("invalid CIDR format: %s", cidr)
		}
		// Validate IP octets
		octets := strings.Split(parts[0], ".")
		if len(octets) != 4 {
			return fmt.Errorf("invalid IP address in CIDR: %s", cidr)
		}
	}
	return nil
}

// detectDistribution detects Linux distribution
func (w *WebSocketAgent) detectDistribution() (string, error) {
	// Try /etc/os-release first
	data, err := os.ReadFile("/etc/os-release")
	if err == nil {
		content := string(data)
		if strings.Contains(strings.ToLower(content), "ubuntu") {
			return "ubuntu", nil
		}
		if strings.Contains(strings.ToLower(content), "debian") {
			return "debian", nil
		}
		if strings.Contains(strings.ToLower(content), "centos") {
			return "centos", nil
		}
		if strings.Contains(strings.ToLower(content), "rhel") || strings.Contains(strings.ToLower(content), "red hat") {
			return "rhel", nil
		}
		if strings.Contains(strings.ToLower(content), "fedora") {
			return "fedora", nil
		}
		if strings.Contains(strings.ToLower(content), "rocky") {
			return "rocky", nil
		}
		if strings.Contains(strings.ToLower(content), "almalinux") {
			return "almalinux", nil
		}
	}

	return "", fmt.Errorf("unsupported distribution")
}

// aptCommand creates an apt-get command with DEBIAN_FRONTEND=noninteractive set
func aptCommand(args ...string) *exec.Cmd {
	cmd := execCommand("apt-get", args...)
	cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	return cmd
}

// installSuricataPackages installs Suricata via package manager
func (w *WebSocketAgent) installSuricataPackages(distro string) error {
	if err := security.ValidateCommand("sudo"); err != nil {
		return fmt.Errorf("sudo validation failed: %v", err)
	}

	var cmd *exec.Cmd

	switch distro {
	case "debian":
		// Debian: Use standard repositories (no PPA needed)
		// Fix any broken dpkg state from previous partial installations
		w.sendProgress("packages", 24, "Fixing package state", "in_progress")
		fixCmd := aptCommand("--fix-broken", "install", "-y") // #nosec G204
		fixCmd.Env = append(fixCmd.Env, "DEBIAN_FRONTEND=noninteractive")
		_, _ = fixCmd.CombinedOutput()

		dpkgFix := execCommand("dpkg", "--configure", "-a") // #nosec G204
		dpkgFix.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
		_, _ = dpkgFix.CombinedOutput()

		w.sendProgress("packages", 26, "Updating package lists", "in_progress")
		cmd = aptCommand("update", "-qq") // #nosec G204
		output, err := cmd.CombinedOutput()
		if err != nil {
			logger.Error("apt-get update failed: %v, output: %s", err, string(output))
			return fmt.Errorf("apt-get update failed: %v", err)
		}

		// Install Suricata from standard Debian repositories
		w.sendProgress("packages", 30, "Installing Suricata from Debian repositories", "in_progress")
		cmd = aptCommand("install", "-y", "-qq", "-o", "Dpkg::Options::=--force-confdef", "-o", "Dpkg::Options::=--force-confold", "suricata", "jq") // #nosec G204
		output, err = cmd.CombinedOutput()
		if err != nil {
			logger.Error("Failed to install Suricata: %v, output: %s", err, string(output))
			return fmt.Errorf("failed to install Suricata: %v", err)
		}

	case "ubuntu":
		// Ubuntu: Try PPA for latest version, fallback to standard repos
		// Fix any broken dpkg state from previous partial installations
		w.sendProgress("packages", 24, "Fixing package state", "in_progress")
		fixCmd := aptCommand("--fix-broken", "install", "-y") // #nosec G204
		_, _ = fixCmd.CombinedOutput()
		dpkgFix := execCommand("dpkg", "--configure", "-a") // #nosec G204
		dpkgFix.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
		_, _ = dpkgFix.CombinedOutput()

		w.sendProgress("packages", 26, "Updating package lists", "in_progress")
		cmd = aptCommand("update", "-qq") // #nosec G204
		output, err := cmd.CombinedOutput()
		if err != nil {
			logger.Error("apt-get update failed: %v, output: %s", err, string(output))
			return fmt.Errorf("apt-get update failed: %v", err)
		}

		// Install software-properties-common for PPA support
		w.sendProgress("packages", 28, "Installing prerequisites", "in_progress")
		cmd = aptCommand("install", "-y", "-qq", "software-properties-common") // #nosec G204
		output, err = cmd.CombinedOutput()
		if err != nil {
			logger.Warning("Failed to install prerequisites: %v, output: %s", err, string(output))
		}

		// Try to add Suricata PPA (Ubuntu only)
		w.sendProgress("packages", 30, "Adding Suricata repository", "in_progress")
		cmd = execCommand("add-apt-repository", "-y", "ppa:oisf/suricata-stable") // #nosec G204
		output, err = cmd.CombinedOutput()
		if err != nil {
			logger.Warning("Failed to add Suricata PPA: %v, output: %s - will use standard repos", err, string(output))
			w.sendProgress("packages", 30, "PPA unavailable, using standard repositories", "in_progress")
		} else {
			// Update after PPA
			cmd = aptCommand("update", "-qq") // #nosec G204
			_, _ = cmd.CombinedOutput()
		}

		// Install Suricata (from PPA or standard repos)
		w.sendProgress("packages", 35, "Installing Suricata", "in_progress")
		cmd = aptCommand("install", "-y", "-qq", "suricata", "jq") // #nosec G204
		output, err = cmd.CombinedOutput()
		if err != nil {
			logger.Error("Failed to install Suricata: %v, output: %s", err, string(output))
			return fmt.Errorf("failed to install Suricata: %v", err)
		}

	case "centos", "rhel", "rocky", "almalinux":
		// Install EPEL
		w.sendProgress("packages", 28, "Installing EPEL repository", "in_progress")
		cmd = execCommand("yum", "install", "-y", "-q", "epel-release") // #nosec G204
		var output []byte
		_, err := cmd.CombinedOutput()
		if err != nil {
			// Try dnf
			cmd = execCommand("dnf", "install", "-y", "-q", "epel-release") // #nosec G204
			output, err = cmd.CombinedOutput()
			if err != nil {
				logger.Error("Failed to install EPEL: %v, output: %s", err, string(output))
				return fmt.Errorf("failed to install EPEL: %v", err)
			}
		}

		// Install Suricata
		w.sendProgress("packages", 35, "Installing Suricata", "in_progress")
		cmd = execCommand("yum", "install", "-y", "-q", "suricata", "jq") // #nosec G204
		_, err = cmd.CombinedOutput()
		if err != nil {
			// Try dnf
			cmd = execCommand("dnf", "install", "-y", "-q", "suricata", "jq") // #nosec G204
			output, err = cmd.CombinedOutput()
			if err != nil {
				logger.Error("Failed to install Suricata: %v, output: %s", err, string(output))
				return fmt.Errorf("failed to install Suricata: %v", err)
			}
		}

	case "fedora":
		w.sendProgress("packages", 30, "Installing Suricata", "in_progress")
		cmd = execCommand("dnf", "install", "-y", "-q", "suricata", "jq") // #nosec G204
		output, err := cmd.CombinedOutput()
		if err != nil {
			logger.Error("Failed to install Suricata: %v, output: %s", err, string(output))
			return fmt.Errorf("failed to install Suricata: %v", err)
		}

	default:
		return fmt.Errorf("unsupported distribution: %s", distro)
	}

	// Verify installation
	cmd = execCommand("which", "suricata")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Suricata installation verification failed")
	}

	return nil
}

// configureSuricata configures Suricata YAML file
func (w *WebSocketAgent) configureSuricata(interfaceName, homeNet, mode string) error {
	configPath := "/etc/suricata/suricata.yaml"

	// Validate interfaceName to prevent sed pattern injection
	if err := security.ValidateInterface(interfaceName); err != nil {
		return fmt.Errorf("invalid interface name for suricata config: %w", err)
	}

	// Backup original config
	backupPath := fmt.Sprintf("%s.backup.%s", configPath, time.Now().Format("20060102_150405"))
	cmd := execCommand("cp", configPath, backupPath) // #nosec G204
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to backup config: %v", err)
	}

	// Configure interface (interfaceName validated above)
	w.sendProgress("config", 52, fmt.Sprintf("Setting interface to %s", interfaceName), "in_progress")
	cmd = execCommand("sed", "-i", fmt.Sprintf("s/interface: .*/interface: %s/", interfaceName), configPath) // #nosec G204
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to configure interface: %v", err)
	}

	// Configure HOME_NET - properly escape for sed
	w.sendProgress("config", 55, fmt.Sprintf("Setting HOME_NET to %s", homeNet), "in_progress")
	homeNetEscaped := strings.ReplaceAll(homeNet, "/", "\\/")
	sedCmd := fmt.Sprintf("s|HOME_NET:.*|HOME_NET: \"[%s]\"|", homeNetEscaped)
	cmd = execCommand("sed", "-i", sedCmd, configPath) // #nosec G204
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to configure HOME_NET: %v", err)
	}
	rememberSuricataHomeNet(homeNet)

	// Create log directory
	cmd = execCommand("mkdir", "-p", "/var/log/suricata") // #nosec G204
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to create log directory: %v", err)
	}

	cmd = execCommand("chmod", "755", "/var/log/suricata") // #nosec G204
	_ = cmd.Run()

	return nil
}

// updateSuricataRules updates Suricata rules
func (w *WebSocketAgent) updateSuricataRules() error {
	// Some distro Suricata packages omit suricata-update (the ruleset
	// downloader), which leaves the agent with 0 rules and surfaces as
	// "ruleset cannot be downloaded". If it's missing, install it first
	// instead of silently skipping the rule update.
	if err := execCommand("which", "suricata-update").Run(); err != nil {
		w.sendProgress("rules", 68, "Installing suricata-update", "in_progress")
		w.installSuricataUpdate()
	}

	// Check if suricata-update exists
	cmd := execCommand("which", "suricata-update")
	if err := cmd.Run(); err == nil {
		// Use suricata-update
		w.sendProgress("rules", 70, "Running suricata-update", "in_progress")
		cmd = execCommand("suricata-update") // #nosec G204
		output, err := cmd.CombinedOutput()
		if err != nil {
			logger.Error("suricata-update failed: %v, output: %s", err, string(output))
			return fmt.Errorf("suricata-update failed: %v", err)
		}
		logger.Info("suricata-update completed successfully")

		// Update suricata.yaml to use suricata-update generated rules
		w.sendProgress("rules", 72, "Configuring rule paths", "in_progress")
		configPath := "/etc/suricata/suricata.yaml"

		// Replace rule-files section to use only suricata-update rules
		sedCmd := execCommand("sed", "-i",
			"s|  - suricata.rules|  - /var/lib/suricata/rules/suricata.rules|g",
			configPath) // #nosec G204
		if err := sedCmd.Run(); err != nil {
			logger.Warning("Failed to update rule path in config: %v", err)
		}

		// Disable default-rule-path to avoid duplicate rules with suricata-update
		sedCmd = execCommand("sed", "-i",
			"s|^default-rule-path: /etc/suricata/rules|#default-rule-path: /etc/suricata/rules  # Disabled to avoid duplicates|g",
			configPath) // #nosec G204
		if err := sedCmd.Run(); err != nil {
			logger.Warning("Failed to disable default-rule-path in config: %v", err)
		}
	} else {
		w.sendProgress("rules", 70, "suricata-update not found, skipping rule update", "in_progress")
	}

	// Test configuration
	w.sendProgress("rules", 73, "Testing Suricata configuration", "in_progress")
	cmd = execCommand("suricata", "-T", "-c", "/etc/suricata/suricata.yaml") // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("Configuration test failed: %v, output: %s", err, string(output))
		return fmt.Errorf("configuration test failed: %v", err)
	}
	logger.Info("Suricata configuration test passed")

	return nil
}

// installSuricataUpdate best-effort installs the suricata-update ruleset
// downloader, which not every distro bundles with the base suricata package.
// Tries the apt package first, then pip (with a PEP 668 fallback for
// externally-managed Python on newer Debian/Ubuntu). Non-fatal: the caller
// re-checks `which suricata-update` and skips rule updates if this failed.
func (w *WebSocketAgent) installSuricataUpdate() {
	_ = execCommand("apt-get", "update").Run()                                    // #nosec G204
	if execCommand("apt-get", "install", "-y", "suricata-update").Run() == nil && // #nosec G204
		execCommand("which", "suricata-update").Run() == nil {
		logger.Info("Installed suricata-update via apt")
		return
	}

	// pip fallback: ensure pip3, then install. Newer Debian/Ubuntu mark the
	// environment externally-managed (PEP 668), so retry with
	// --break-system-packages if the plain install is rejected.
	_ = execCommand("apt-get", "install", "-y", "python3-pip").Run()                  // #nosec G204
	if execCommand("pip3", "install", "--upgrade", "suricata-update").Run() == nil && // #nosec G204
		execCommand("which", "suricata-update").Run() == nil {
		logger.Info("Installed suricata-update via pip3")
		return
	}
	out, err := execCommand("pip3", "install", "--upgrade", "--break-system-packages", "suricata-update").CombinedOutput() // #nosec G204
	if err != nil {
		logger.Warning("suricata-update auto-install failed (apt + pip): %v, output: %s", err, string(out))
		return
	}
	logger.Info("Installed suricata-update via pip3 (--break-system-packages)")
}

// suricataBinaryPath returns the full path systemd needs: /usr/bin/suricata on
// Debian and Ubuntu, /usr/sbin/suricata on the RHEL family.
func suricataBinaryPath() string {
	if path := findBinary("suricata"); path != "" {
		return path
	}
	return "/usr/bin/suricata"
}

// configureSuricataService configures systemd service
func (w *WebSocketAgent) configureSuricataService(interfaceName string) error {
	// Enable service
	w.sendProgress("service", 82, "Enabling Suricata service", "in_progress")
	cmd := execCommand("systemctl", "enable", "suricata") // #nosec G204
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to enable service: %v", err)
	}

	// Create override directory
	overrideDir := "/etc/systemd/system/suricata.service.d"
	cmd = execCommand("mkdir", "-p", overrideDir) // #nosec G204
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create override directory: %v", err)
	}

	// Create override config
	// Use Type=simple to avoid systemd timeout issues with forking mode
	// TimeoutStartSec=180 gives Suricata enough time to load all rules
	overrideContent := fmt.Sprintf(`[Service]
Type=simple
ExecStart=
ExecStart=%s -c /etc/suricata/suricata.yaml -i %s --pidfile /var/run/suricata.pid
TimeoutStartSec=180
`, suricataBinaryPath(), interfaceName)

	// Write override file (using echo and sudo tee)
	cmd = execCommand("tee", fmt.Sprintf("%s/override.conf", overrideDir)) // #nosec G204
	cmd.Stdin = strings.NewReader(overrideContent)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to write override config: %v", err)
	}

	// Reload systemd
	w.sendProgress("service", 85, "Reloading systemd", "in_progress")
	cmd = execCommand("systemctl", "daemon-reload") // #nosec G204
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to reload systemd: %v", err)
	}

	return nil
}

// startSuricataService starts Suricata service
func (w *WebSocketAgent) startSuricataService() error {
	cmd := execCommand("systemctl", "start", "suricata") // #nosec G204
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to start service: %v", err)
	}

	// Wait for service to be active (increased timeout for rule loading)
	// With Type=simple and TimeoutStartSec=180, systemd handles the timeout
	w.sendProgress("service", 92, "Waiting for service to start (may take up to 3 minutes)", "in_progress")
	for i := 0; i < 60; i++ {
		cmd = execCommand("systemctl", "is-active", "suricata") // #nosec G204
		if err := cmd.Run(); err == nil {
			return nil
		}
		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf("service failed to start within 2 minutes")
}

// verifySuricataInstallation verifies installation
func (w *WebSocketAgent) verifySuricataInstallation() error {
	// Check service status
	cmd := execCommand("systemctl", "is-active", "suricata") // #nosec G204
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("service is not running")
	}

	// Check if EVE log exists
	time.Sleep(2 * time.Second)
	if _, err := os.Stat("/var/log/suricata/eve.json"); os.IsNotExist(err) {
		return fmt.Errorf("EVE log file not created")
	}

	return nil
}
