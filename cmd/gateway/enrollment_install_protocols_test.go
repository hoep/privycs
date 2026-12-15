package main

import (
	"os/exec"
	"strings"
	"testing"
)

// The site installer must offer OpenVPN and strongSwan: without them the
// OpenVPN and IPsec wizards list the site but creating an interface fails.
func TestGenerateInstallScript_OffersOpenVPNAndStrongSwan(t *testing.T) {
	t.Parallel()
	got := generateInstallScript("x", "https://gw.example.com", "wss://gw.example.com/ws")
	for _, s := range []string{
		`ask_yes_no "Install OpenVPN on this site?"`,
		`ask_yes_no "Install strongSwan (IPsec/IKEv2) on this site?"`,
		`apt-get install -y openvpn`,
		`apt-get install -y strongswan strongswan-swanctl libcharon-extra-plugins`,
		`read -r answer < /dev/tty`,
		`printf '%s [Y/n]: '`,
	} {
		if !strings.Contains(got, s) {
			t.Errorf("script missing %q", s)
		}
	}
	main := got[strings.LastIndex(got, "# Main"):]
	order := []string{"detect_os", "select_protocols", "install_dependencies", "install_vpn_protocols", "download_agent"}
	last := -1
	for _, step := range order {
		i := strings.Index(main, "\n"+step+"\n")
		if i < 0 {
			t.Fatalf("main sequence missing %s", step)
		}
		if i < last {
			t.Errorf("%s runs out of order", step)
		}
		last = i
	}
}

func TestGenerateInstallScript_IsValidBash(t *testing.T) {
	t.Parallel()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not available")
	}
	cmd := exec.Command(bash, "-n")
	cmd.Stdin = strings.NewReader(generateInstallScript("x", "y", "z"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("bash -n rejected the script: %v\n%s", err, out)
	}
}

func TestProtocolChoiceFromQuery_OnlyFixedLiterals(t *testing.T) {
	t.Parallel()
	cases := map[string]string{"1": "true", "0": "false", "": "", "true": "", `1"; rm -rf /`: ""}
	for in, want := range cases {
		if got := protocolChoiceFromQuery(in); got != want {
			t.Errorf("protocolChoiceFromQuery(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGenerateInstallScriptWithProtocols_PresetsChoice(t *testing.T) {
	t.Parallel()
	got := generateInstallScriptWithProtocols("x", "y", "z", "true", "false")
	for _, s := range []string{`PRESET_OPENVPN="true"`, `PRESET_STRONGSWAN="false"`} {
		if !strings.Contains(got, s) {
			t.Errorf("script missing %q", s)
		}
	}
	if !strings.Contains(generateInstallScript("x", "y", "z"), `PRESET_OPENVPN=""`) {
		t.Error("script without a console choice must leave the preset empty so it asks")
	}
}

// Runs only the protocol selection of the generated script (no package
// manager, no host change) and checks what it decides.
func TestGenerateInstallScript_SelectProtocolsBehaviour(t *testing.T) {
	t.Parallel()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not available")
	}
	run := func(script, env string) string {
		start := strings.Index(script, "ask_yes_no() {")
		end := strings.Index(script, "# Install the optional protocol packages")
		head := script[:strings.Index(script, "echo \"============")]
		prog := head + script[start:end] + env + "\nselect_protocols\n"
		cmd := exec.Command(bash, "-c", prog)
		cmd.Stdin = strings.NewReader("")
		cmd.Env = []string{"PATH=/usr/bin:/bin"}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("select_protocols failed: %v\n%s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	preset := generateInstallScriptWithProtocols("x", "y", "z", "true", "false")
	if got := run(preset, ""); got != "OpenVPN: true  strongSwan: false" {
		t.Errorf("preset choice: got %q", got)
	}
	if got := run(preset, "INSTALL_STRONGSWAN=true"); got != "OpenVPN: true  strongSwan: true" {
		t.Errorf("env override: got %q", got)
	}
}
