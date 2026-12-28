package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DEPLOYABLE DNS STACK
// ============================================================================
//
// This file implements the agent side of the "deployable DNS stack" feature.
// The gateway pushes a `deploy_dns_stack` command; the agent ensures dnsmasq
// (always) and optionally CoreDNS are installed, then reports its DNS routing
// capability back in the auth/heartbeat payload.
//
// Design notes:
//   - The agent has NO DB access; everything arrives via WebSocket commands.
//   - All privileged commands go through the sudo-aware exec helpers
//     (execCommand / writeFileWithSudo / mkdirWithSudo) — never hardcode sudo.
//   - dnsmasq install is multi-distro: the package manager is detected at
//     runtime via command -v rather than hardcoding a distro. Distro packages
//     are multi-arch so architecture is irrelevant for dnsmasq.
//   - CoreDNS is an OPTIONAL static-binary install from the official GitHub
//     releases, arch-aware via runtime.GOARCH (amd64 / arm64).
//   - The Corefile itself is generated elsewhere (coredns_corefile_generator.go);
//     this code only installs the binary + a systemd unit pointing at it.

// coreDNSVersion pins a known-good stable CoreDNS release. The official static
// binary is downloaded from the CoreDNS GitHub releases for this exact version.
//
// 1.14.7 (from 1.11.3): the bind plugin binds IPv6 link-local addresses of a
// named interface (since 1.11.4), which the overlay veths need for IPv6 DNS.
// Installed agents older than this are upgraded by ensureCoreDNSUpToDate.
const coreDNSVersion = "1.14.7"

// coreDNSBinaryPath is where the CoreDNS static binary is installed.
const coreDNSBinaryPath = "/usr/local/bin/coredns"

// coreDNSCorefilePath is the Corefile the systemd unit runs CoreDNS against.
// The file itself is produced by coredns_corefile_generator.go — not here.
const coreDNSCorefilePath = "/etc/coredns/Corefile"

// coreDNSServiceUnitPath is the systemd unit file for the CoreDNS service.
const coreDNSServiceUnitPath = "/etc/systemd/system/coredns.service"

// ============================================================================
// CAPABILITY DETECTION
// ============================================================================

// isDnsmasqPresent reports whether the dnsmasq binary is installed on this host.
// This is the source of truth for the `dns_routing_capable` capability flag:
// the agent can only intercept/route VPN DNS through dnsmasq if dnsmasq exists.
func isDnsmasqPresent() bool {
	return binaryOnPath("dnsmasq")
}

// isCoreDNSPresent reports whether CoreDNS is installed (binary present AND the
// systemd service is active). Both conditions are required because an installed
// binary without a running service does not provide DNS resolution. This is the
// source of truth for the `coredns_installed` capability flag.
func isCoreDNSPresent() bool {
	if _, err := os.Stat(coreDNSBinaryPath); err != nil {
		// Fall back to a PATH lookup in case CoreDNS was installed elsewhere.
		if !binaryOnPath("coredns") {
			return false
		}
	}
	return isSystemServiceActive("coredns")
}

// binaryOnPath reports whether a binary is resolvable via `command -v` (which).
// We shell out to `which` rather than relying on exec.LookPath so detection
// matches the same PATH the agent's privileged commands run under.
func binaryOnPath(name string) bool {
	cmd := execCommand("which", name)
	return cmd.Run() == nil
}

// isSystemServiceActive reports whether a systemd unit is currently active.
func isSystemServiceActive(service string) bool {
	cmd := execCommand("systemctl", "is-active", service)
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(output)) == "active"
}

// ============================================================================
// DNSMASQ MULTI-DISTRO INSTALL
// ============================================================================

// ensureDnsmasqInstalled installs the dnsmasq package using whichever package
// manager is available on the host. It is idempotent: if dnsmasq is already
// present it returns immediately without touching the package manager.
//
// Supported package managers (detected via command -v, NOT by distro name):
//   - apt-get  (Debian/Ubuntu)
//   - dnf, yum (RHEL/Fedora/Rocky/Alma/CentOS)
//   - zypper   (openSUSE/SLES)
//   - pacman   (Arch)
//   - apk      (Alpine)
//
// Architecture is irrelevant for dnsmasq — distro packages are multi-arch — so
// no GOARCH handling is needed here.
func ensureDnsmasqInstalled() error {
	if isDnsmasqPresent() {
		logger.Debug("dnsmasq already installed")
		return nil
	}

	mgr, installArgs := detectDnsmasqInstallCommand()
	if mgr == "" {
		return fmt.Errorf("no supported package manager found to install dnsmasq (tried apt-get, dnf, yum, zypper, pacman, apk)")
	}

	logger.Info("Installing dnsmasq via %s...", mgr)
	installCmd := execCommand(mgr, installArgs...)
	if output, err := installCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s install dnsmasq failed: %v (%s)", mgr, err, strings.TrimSpace(string(output)))
	}

	if !isDnsmasqPresent() {
		return fmt.Errorf("dnsmasq install via %s reported success but binary still not found", mgr)
	}

	logger.Info("dnsmasq installed successfully via %s", mgr)
	return nil
}

// detectDnsmasqInstallCommand returns the package-manager binary plus the
// non-interactive install arguments for dnsmasq, or ("", nil) if none of the
// supported managers are available. Detection is by binary presence only, so
// we never assume a particular distro or architecture.
func detectDnsmasqInstallCommand() (string, []string) {
	switch {
	case binaryOnPath("apt-get"):
		// -qq keeps output quiet; preserves existing apt behavior.
		return "apt-get", []string{"install", "-y", "-qq", "dnsmasq"}
	case binaryOnPath("dnf"):
		return "dnf", []string{"install", "-y", "dnsmasq"}
	case binaryOnPath("yum"):
		return "yum", []string{"install", "-y", "dnsmasq"}
	case binaryOnPath("zypper"):
		return "zypper", []string{"--non-interactive", "install", "dnsmasq"}
	case binaryOnPath("pacman"):
		return "pacman", []string{"-S", "--noconfirm", "dnsmasq"}
	case binaryOnPath("apk"):
		return "apk", []string{"add", "--no-cache", "dnsmasq"}
	default:
		return "", nil
	}
}

// ============================================================================
// COREDNS OPTIONAL STATIC-BINARY INSTALL
// ============================================================================

// coreDNSArch maps runtime.GOARCH to the architecture token used in the
// official CoreDNS release asset name (coredns_X.Y.Z_linux_<arch>.tgz).
func coreDNSArch() (string, error) {
	switch runtime.GOARCH {
	case "amd64":
		return "amd64", nil
	case "arm64":
		return "arm64", nil
	default:
		return "", fmt.Errorf("unsupported architecture for CoreDNS install: %s", runtime.GOARCH)
	}
}

// ensureCoreDNSInstalled installs CoreDNS as a static binary from the official
// GitHub release (pinned to coreDNSVersion), arch-aware via runtime.GOARCH.
//
// It is idempotent: if the binary already exists at coreDNSBinaryPath AND the
// coredns systemd service is active, it returns nil without re-downloading.
//
// Steps:
//  1. Download coredns_<ver>_linux_<arch>.tgz from the CoreDNS releases.
//  2. Extract and verify it yields a `coredns` binary.
//  3. Install it to /usr/local/bin/coredns (0755).
//  4. Write a systemd unit (/etc/systemd/system/coredns.service) running it
//     against /etc/coredns/Corefile (generated elsewhere).
//  5. systemctl daemon-reload + enable + start.
//
// The Corefile is NOT generated here (coredns_corefile_generator.go owns that).
func ensureCoreDNSInstalled() error {
	if isCoreDNSPresent() {
		logger.Debug("CoreDNS already installed and service active")
		return nil
	}

	arch, err := coreDNSArch()
	if err != nil {
		return err
	}

	// If the binary is already present but the service isn't active yet, skip
	// the download and just (re)install the unit + start it below.
	if _, statErr := os.Stat(coreDNSBinaryPath); statErr != nil {
		if err := downloadAndInstallCoreDNSBinary(arch); err != nil {
			return err
		}
	} else {
		logger.Info("CoreDNS binary present at %s but service not active; (re)installing service unit", coreDNSBinaryPath)
	}

	// Ensure the Corefile directory exists so the service has a config dir.
	// The Corefile content itself is written by coredns_corefile_generator.go.
	if err := mkdirWithSudo(filepath.Dir(coreDNSCorefilePath), 0755); err != nil {
		return fmt.Errorf("failed to create CoreDNS config directory: %w", err)
	}

	if err := installCoreDNSServiceUnit(); err != nil {
		return err
	}

	// CoreDNS (`coredns -conf /etc/coredns/Corefile`) exits 1 immediately if the
	// Corefile is missing, which makes systemd crash-loop forever -- while
	// `systemctl start` still returns 0, so the install looked "successful" but the
	// service never stayed active (badge "not installed"). The REAL Corefile is
	// written later by the dns_config_sync path (ApplyConfig). To let the service
	// come up now so detection is correct, write a minimal localhost-only bootstrap
	// Corefile when none exists yet; the next config sync overwrites it.
	if _, statErr := os.Stat(coreDNSCorefilePath); statErr != nil {
		if err := writeBootstrapCorefile(); err != nil {
			return fmt.Errorf("failed to write bootstrap Corefile: %w", err)
		}
	}

	if err := startCoreDNSService(); err != nil {
		return err
	}

	logger.Info("CoreDNS %s installed and service started", coreDNSVersion)
	return nil
}

// writeBootstrapCorefile writes a minimal, localhost-only Corefile so the coredns
// service can start (and be detected as active) before the real, Gateway-provided
// config arrives via dns_config_sync. Binding to 127.0.0.1 keeps it from being an
// open resolver during that short window. Idempotent-safe: callers only invoke it
// when no Corefile exists yet.
func writeBootstrapCorefile() error {
	const bootstrap = `.:5353 {
    bind 127.0.0.1
    forward . 127.0.0.1:53
    errors
}
`
	// #nosec G306 -- non-secret CoreDNS config; the coredns service must read it
	if err := os.WriteFile(coreDNSCorefilePath, []byte(bootstrap), 0644); err == nil {
		return nil
	}
	// Fall back to sudo tee for a root-owned /etc/coredns.
	cmd := execCommand("tee", coreDNSCorefilePath)
	cmd.Stdin = strings.NewReader(bootstrap)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("tee bootstrap Corefile failed: %v (%s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// downloadAndInstallCoreDNSBinary downloads the pinned CoreDNS static tarball
// for the given architecture, extracts it, verifies the coredns binary, and
// installs it to coreDNSBinaryPath.
func downloadAndInstallCoreDNSBinary(arch string) error {
	tarballName := fmt.Sprintf("coredns_%s_linux_%s.tgz", coreDNSVersion, arch)
	url := fmt.Sprintf("https://github.com/coredns/coredns/releases/download/v%s/%s", coreDNSVersion, tarballName)

	// Work in a private temp directory so downloads/extracts don't collide.
	tmpDir, err := os.MkdirTemp("", "privycs-coredns-*")
	if err != nil {
		return fmt.Errorf("failed to create temp dir for CoreDNS download: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	tarballPath := filepath.Join(tmpDir, tarballName)

	logger.Info("Downloading CoreDNS %s (%s) from %s", coreDNSVersion, arch, url)
	// curl is sudo-wrapped via execCommand; -fSL follows redirects and fails on HTTP errors.
	dlCmd := execCommand("curl", "-fSL", "-o", tarballPath, url)
	if output, err := dlCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to download CoreDNS from %s: %v (%s)", url, err, strings.TrimSpace(string(output)))
	}

	// Extract the tarball into tmpDir. The official archive contains a single
	// `coredns` binary at its root.
	// Refuse a tarball whose digest is not the published one.
	if want, ok := coreDNSTarballSHA256[arch]; !ok {
		return fmt.Errorf("no pinned sha256 for CoreDNS %s on %s", coreDNSVersion, arch)
	} else if err := verifyFileSHA256(tarballPath, want); err != nil {
		return fmt.Errorf("CoreDNS download %s rejected: %w", tarballName, err)
	}

	extractCmd := execCommand("tar", "-xzf", tarballPath, "-C", tmpDir)
	if output, err := extractCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to extract CoreDNS tarball: %v (%s)", err, strings.TrimSpace(string(output)))
	}

	extractedBinary := filepath.Join(tmpDir, "coredns")
	if _, err := os.Stat(extractedBinary); err != nil {
		return fmt.Errorf("CoreDNS tarball did not contain expected 'coredns' binary: %w", err)
	}

	// Install the binary to /usr/local/bin/coredns with executable permissions.
	if output, err := execCommand("install", "-m", "0755", extractedBinary, coreDNSBinaryPath).CombinedOutput(); err != nil {
		return fmt.Errorf("failed to install CoreDNS binary to %s: %v (%s)", coreDNSBinaryPath, err, strings.TrimSpace(string(output)))
	}

	logger.Info("CoreDNS binary installed to %s", coreDNSBinaryPath)
	return nil
}

// installCoreDNSServiceUnit writes the systemd unit for CoreDNS and runs a
// daemon-reload so systemd picks it up.
func installCoreDNSServiceUnit() error {
	// CoreDNS MUST NOT start before dnsmasq.
	//
	// dnsmasq owns :53 (bound to the loopback plus every VPN gateway address) and
	// CoreDNS is a pure front-end for it: the generated Corefile listens on :5353
	// / DoT :853 and forwards every query to 127.0.0.1:53, i.e. to dnsmasq. So
	// CoreDNS is useless without dnsmasq -- and worse than useless if it wins the
	// boot race: coming up first it can take :53 (a Corefile without an explicit
	// bind list listens on the wildcard), dnsmasq then cannot bind its addresses,
	// and DNS is dead for every VPN client until someone restarts the stack by
	// hand. The ordering was previously left to chance (After=network.target only),
	// which is exactly why a reboot sometimes came up broken.
	//
	// Requires= (not Wants=) is deliberate: if dnsmasq is not running, a running
	// CoreDNS has nothing to forward to and only squats the port, so it must go
	// down with it.
	//
	// CAP_DAC_READ_SEARCH is required, not optional. CoreDNS runs as root (no User=)
	// but CapabilityBoundingSet strips root's implicit CAP_DAC_OVERRIDE. When DoT is
	// enabled the Corefile references /etc/coredns/tls/privkey.pem, which
	// copyDoTCerts writes as mode 640 owned coredns:coredns -- unreadable to "other".
	// Without a DAC read capability the bounded-root process gets "permission denied"
	// on the key and CoreDNS crash-loops (44ms, service failed), taking DoT and the
	// :5353 split-DNS down while the plain :53 dnsmasq path keeps working, so it looks
	// like a puzzling partial outage. CAP_DAC_READ_SEARCH restores read-only override
	// (not full DAC_OVERRIDE) so the key is readable regardless of which user owns it;
	// running as root, not User=coredns, keeps this working even where the coredns
	// user does not exist (in which case the key stays root-owned anyway).
	//
	// StartLimitIntervalSec=0: at boot CoreDNS fails until the overlay interfaces
	// named in the Corefile exist. systemd must not give up before that.
	unit := fmt.Sprintf(`[Unit]
Description=CoreDNS DNS server (Privycs)
Documentation=https://coredns.io
After=network.target dnsmasq.service
Requires=dnsmasq.service
StartLimitIntervalSec=0

[Service]
Type=simple
ExecStart=%s -conf %s
Restart=on-failure
RestartSec=2
LimitNOFILE=1048576
AmbientCapabilities=CAP_NET_BIND_SERVICE CAP_DAC_READ_SEARCH
CapabilityBoundingSet=CAP_NET_BIND_SERVICE CAP_DAC_READ_SEARCH
NoNewPrivileges=true

[Install]
WantedBy=multi-user.target
`, coreDNSBinaryPath, coreDNSCorefilePath)

	if err := writeFileWithSudo(coreDNSServiceUnitPath, []byte(unit), 0644); err != nil {
		return fmt.Errorf("failed to write CoreDNS systemd unit: %w", err)
	}

	if output, err := execCommand("systemctl", "daemon-reload").CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl daemon-reload failed: %v (%s)", err, strings.TrimSpace(string(output)))
	}

	logger.Info("CoreDNS systemd unit written to %s", coreDNSServiceUnitPath)
	return nil
}

// ensureCoreDNSUnitOrdering repairs an already-installed CoreDNS unit that still
// lacks the dnsmasq ordering/dependency or still has a start limit.
//
// installCoreDNSServiceUnit only ever runs on a deploy_dns_stack command, so an
// agent whose CoreDNS was installed before the ordering fix would keep its old
// unit forever and stay exposed to the boot race (CoreDNS up first -> takes :53
// -> dnsmasq cannot bind -> DNS dead for every VPN client). Called on agent
// start: it is a file read in the common case, and it lets every existing agent
// self-heal on its next restart instead of needing a hand-edit per host.
func ensureCoreDNSUnitOrdering() {
	data, err := os.ReadFile(coreDNSServiceUnitPath) // #nosec G304 -- fixed unit path constant
	if err != nil {
		return // CoreDNS not installed here -- nothing to repair
	}
	if strings.Contains(string(data), "Requires=dnsmasq.service") && strings.Contains(string(data), "StartLimitIntervalSec=0") {
		return // already current
	}
	if err := installCoreDNSServiceUnit(); err != nil {
		logger.Warning("CoreDNS unit ordering repair failed: %v", err)
		return
	}
	logger.Info("CoreDNS systemd unit repaired: starts after dnsmasq and without a start limit")
}

// startCoreDNSService enables and starts the CoreDNS systemd service.
func startCoreDNSService() error {
	if output, err := execCommand("systemctl", "enable", "coredns").CombinedOutput(); err != nil {
		logger.Warning("systemctl enable coredns failed: %v (%s)", err, strings.TrimSpace(string(output)))
	}
	if output, err := execCommand("systemctl", "start", "coredns").CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl start coredns failed: %v (%s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// ============================================================================
// DEPLOY DNS STACK COMMAND HANDLER
// ============================================================================

// deployDNSStack is the handler for the `deploy_dns_stack` WebSocket command.
//
// Args:
//
//	install_coredns (bool) — when true, also install the optional CoreDNS stack.
//
// It always ensures dnsmasq is installed, optionally installs CoreDNS, and
// returns a CommandResult whose Result map matches the shared contract:
//
//	{
//	  "dnsmasq":             "installed" | "already_present" | "failed",
//	  "coredns":             "installed" | "already_present" | "skipped" | "failed",
//	  "dns_routing_capable": bool,   // dnsmasq binary present
//	  "coredns_installed":   bool,   // coredns binary + active service
//	}
//
// The command is idempotent: re-running it on an already-provisioned host
// reports "already_present" rather than re-installing.
func (w *WebSocketAgent) deployDNSStack(args map[string]interface{}) *CommandResult {
	installCoreDNS, _ := args["install_coredns"].(bool)

	result := map[string]interface{}{
		"dnsmasq": "failed",
		"coredns": "skipped",
	}
	success := true

	// --- dnsmasq (always) ---
	dnsmasqAlready := isDnsmasqPresent()
	if err := ensureDnsmasqInstalled(); err != nil {
		logger.Error("deploy_dns_stack: dnsmasq install failed: %v", err)
		result["dnsmasq"] = "failed"
		result["dnsmasq_error"] = err.Error()
		success = false
	} else if dnsmasqAlready {
		result["dnsmasq"] = "already_present"
	} else {
		result["dnsmasq"] = "installed"
	}

	// SECURITY (open-resolver prevention) -- MANDATORY: a freshly-installed dnsmasq binds
	// port 53 on ALL interfaces (bind-dynamic), so it must NEVER be reachable from the
	// public IP. Apply the DNS firewall (ACCEPT 127/8 + 10/8 + ::1 + fd00::/8, DROP all
	// else) right here as part of the deploy, instead of relying on a later domain-routing
	// sync -- otherwise a deploy without subsequent routing config would leave the agent an
	// open resolver. Idempotent.
	if isDnsmasqPresent() {
		w.ensureDNSFirewallProtection()
		result["dns_firewall"] = "applied"
	}

	// --- CoreDNS (optional) ---
	if installCoreDNS {
		coreDNSAlready := isCoreDNSPresent()
		if err := ensureCoreDNSInstalled(); err != nil {
			logger.Error("deploy_dns_stack: CoreDNS install failed: %v", err)
			result["coredns"] = "failed"
			result["coredns_error"] = err.Error()
			success = false
		} else if coreDNSAlready {
			result["coredns"] = "already_present"
		} else {
			result["coredns"] = "installed"
		}
	}

	// Re-read live capability after the install attempts so the gateway gets
	// the authoritative post-deploy state.
	result["dns_routing_capable"] = isDnsmasqPresent()
	coreDNSNow := isCoreDNSPresent()
	result["coredns_installed"] = coreDNSNow
	result["coredns_version"] = reportedCoreDNSVersion()

	// Honest reporting: if CoreDNS was requested but the service is not active after
	// the install, the deploy did NOT succeed for CoreDNS even though each step
	// exited 0 (e.g. the service failed to stay up). Report failure so the gateway
	// surfaces it -- instead of returning "success" alongside a "not installed"
	// badge, which is exactly the confusing state this fixes.
	if installCoreDNS && !coreDNSNow {
		success = false
		if _, ok := result["coredns_error"]; !ok {
			result["coredns"] = "installed_but_not_running"
			result["coredns_error"] = "CoreDNS service is not active after install (check journalctl -u coredns)"
		}
	}

	return &CommandResult{
		Success: success,
		Result:  result,
	}
}
