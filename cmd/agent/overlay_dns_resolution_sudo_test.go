package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The resolved endpoint is written through sudo (/etc/wireguard is
// root-only), and the file holding the private key stays 0600.
func TestResolveAndUpdateEndpoint_WritesThroughSudo0600(t *testing.T) {
	var cmds []string
	uc9OvlRenameSwapExec(t, func(name string, args ...string) *exec.Cmd {
		cmds = append(cmds, name)
		return exec.Command(name, args...)
	})
	p := filepath.Join(t.TempDir(), "ZZ-EXIT.conf")
	conf := "[Interface]\nPrivateKey = k\n[Peer]\n# DNS-Endpoint: 127.0.0.1:51820\nEndpoint = 192.0.2.9:51820\n"
	if err := os.WriteFile(p, []byte(conf), 0600); err != nil {
		t.Fatal(err)
	}
	ips, _, err := resolveAndUpdateEndpoint(p)
	if err != nil || len(ips) != 1 || ips[0] != "127.0.0.1" {
		t.Fatalf("ips=%v err=%v", ips, err)
	}
	data, _ := os.ReadFile(p)
	if !strings.Contains(string(data), "Endpoint = 127.0.0.1:51820") {
		t.Fatalf("endpoint not rewritten: %s", data)
	}
	st, _ := os.Stat(p)
	if st.Mode().Perm() != 0600 {
		t.Fatalf("mode = %o, want 600", st.Mode().Perm())
	}
	if got := strings.Join(cmds, ","); got != "cat,tee,chmod,mv" {
		t.Fatalf("commands = %s, want cat,tee,chmod,mv", got)
	}
}
