package main

import (
	"os/exec"
	"strings"
	"testing"
)

// The served installer is a fmt.Sprintf template; a stray % or an unbalanced
// if/fi only shows up when a user pipes it into a shell. Parse it with sh -n.
func TestConnectInstallScriptParses(t *testing.T) {
	script := generateConnectInstallScript("https://vpn.example.com")
	for _, sh := range []string{"sh", "bash"} {
		path, err := exec.LookPath(sh)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, "-n") // #nosec G204 -- fixed shell path, syntax check only
		cmd.Stdin = strings.NewReader(script)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s -n rejected the connect installer: %v\n%s", sh, err, out)
		}
	}
	if strings.Contains(script, "%!") {
		t.Fatalf("connect installer contains a fmt formatting error marker")
	}
}

func TestConnectInstallScriptRootAndEnrollHandling(t *testing.T) {
	script := generateConnectInstallScript("https://vpn.example.com")
	for _, want := range []string{
		// sudo must apply to the shell that runs the script, not to curl.
		"curl -fsSL https://vpn.example.com/install-connect.sh | sudo bash -s -- <enrollment-token>",
		// Homebrew refuses to run as root.
		`sudo -u "$SUDO_USER" brew install wireguard-tools`,
		// /usr/local/bin is missing on a fresh macOS.
		`mkdir -p "$INSTALL_DIR"`,
		// A failing enroll must be reported, not end the script silently.
		`if ! "${INSTALL_DIR}/${BINARY_NAME}" ${INSECURE:+--insecure} enroll "$GATEWAY_URL" "$TOKEN"; then`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("connect installer lacks %q", want)
		}
	}
	if strings.Contains(script, "sudo curl") {
		t.Errorf("connect installer still documents 'sudo curl ... | bash', which runs the script unprivileged")
	}
}
