package main

// Coverage tests for enrollment_install_script.go (Phase F-119).
//
// Covers:
//   generateInstallScript -- pure string-template builder for the
//                            bash installer that ships down to a new
//                            agent host during enrollment.
//
// Why pin so much: the output is a shell script that runs as root on
// a customer host. Any silent regression in the template (wrong
// shebang, missing set -euo pipefail, dropped enrollment token,
// permissions other than 0600 on the config) is a production-grade
// security or boot-loop bug. These assertions are the closest thing
// we have to "the template's contract".

import (
	"strings"
	"testing"
)

func TestGenerateInstallScript_TokenAndURLsInterpolated(t *testing.T) {
	t.Parallel()
	got := generateInstallScript(
		"tok-12345",
		"https://gw.example.com",
		"wss://gw.example.com/ws",
	)
	mustContain := []string{
		`ENROLLMENT_TOKEN="tok-12345"`,
		`GATEWAY_URL="https://gw.example.com"`,
		`WS_URL="wss://gw.example.com/ws"`,
	}
	for _, s := range mustContain {
		if !strings.Contains(got, s) {
			t.Errorf("script missing %q", s)
		}
	}
}

// CONTRACT PIN: the script MUST start with a portable shebang and
// `set -euo pipefail` so a failed download or write doesn't proceed
// silently. Without these, partial installs become silent prod bugs.
func TestGenerateInstallScript_SafeShellPreamble(t *testing.T) {
	t.Parallel()
	got := generateInstallScript("x", "y", "z")
	if !strings.HasPrefix(got, "#!/usr/bin/env bash\n") {
		t.Error("script must start with portable bash shebang")
	}
	if !strings.Contains(got, "\nset -euo pipefail\n") {
		t.Error("script must enforce set -euo pipefail")
	}
}

// CONTRACT PIN: enrollment token lives in /etc/privycs/privycs.json
// and MUST be written with mode 0600. A wider mode would leak the
// token to any local user. Pin the chmod call so a future refactor
// can't loosen it accidentally.
func TestGenerateInstallScript_ConfigPermissions(t *testing.T) {
	t.Parallel()
	got := generateInstallScript("x", "y", "z")
	if !strings.Contains(got, `chmod 600 "${CONFIG_FILE}"`) {
		t.Error("config file must be chmod 600 to protect enrollment token")
	}
}

// CONTRACT PIN: a privycs-agent.service unit is emitted and enabled
// via systemd. If the unit name drifts, every install script in the
// wild becomes a no-op for that release. The unit name is part of
// the public contract with field-deployed agents.
func TestGenerateInstallScript_SystemdUnitName(t *testing.T) {
	t.Parallel()
	got := generateInstallScript("x", "y", "z")
	if !strings.Contains(got, "/etc/systemd/system/privycs-agent.service") {
		t.Error("systemd unit name 'privycs-agent.service' is part of the contract")
	}
	if !strings.Contains(got, "systemctl enable privycs-agent") {
		t.Error("script must enable the agent service for auto-start at boot")
	}
	// restart also starts a stopped agent, and puts a reinstall into effect.
	if !strings.Contains(got, "systemctl restart privycs-agent") {
		t.Error("script must (re)start the agent service immediately")
	}
}

// CONTRACT PIN: x86_64/amd64 and aarch64/arm64 are the two supported
// architectures. The case statement MUST contain both, plus an
// explicit error path for unsupported arches so installer failures
// are loud and immediate (not a silent 404 download later).
func TestGenerateInstallScript_ArchSupport(t *testing.T) {
	t.Parallel()
	got := generateInstallScript("x", "y", "z")
	for _, want := range []string{
		"x86_64|amd64) ARCH=\"amd64\"",
		"aarch64|arm64) ARCH=\"arm64\"",
		"armv7l|armv6l|armhf|arm) ARCH=\"arm\"",
		"Unsupported architecture:",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("arch case missing %q", want)
		}
	}
}

// An enrolled site needs the firewall tools the agent drives directly; without
// them every access-rule and NAT sync failed ("iptables: executable file not
// found"). They are installed in their own package call.
func TestGenerateInstallScript_InstallsFirewallTools(t *testing.T) {
	script := generateInstallScript("tok", "https://console.example.org", "wss://console.example.org/ws/agent")
	for _, want := range []string{
		"apt-get install -y iptables ipset conntrack",
		"dnf install -y iptables ipset conntrack-tools",
		"yum install -y iptables ipset conntrack-tools",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("install script lacks %q", want)
		}
	}
}
