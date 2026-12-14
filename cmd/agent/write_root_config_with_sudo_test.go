package main

import (
	"os/exec"
	"strings"
	"testing"
)

// The config lands via sudo mv + chmod 600 + chown root:root. Without the
// chown the moved temp file would belong to the agent user.
func TestWriteRootConfigWithSudo_MovesChmodsAndChowns(t *testing.T) {
	var got []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		got = append(got, name+" "+strings.Join(args, " "))
		return uc3WgHandlersTrue()
	})
	if err := writeRootConfigWithSudo("/etc/wireguard/ovl-x.conf", []byte("[Interface]\n")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 3 ||
		!strings.HasPrefix(got[0], "mv ") || !strings.HasSuffix(got[0], " /etc/wireguard/ovl-x.conf") ||
		got[1] != "chmod 600 /etc/wireguard/ovl-x.conf" ||
		got[2] != "chown root:root /etc/wireguard/ovl-x.conf" {
		t.Fatalf("calls = %v", got)
	}
}

func TestWriteRootConfigWithSudo_ChownFailureIsReported(t *testing.T) {
	uc3WgHandlersSwapExec(t, func(name string, _ ...string) *exec.Cmd {
		if name == "chown" {
			return uc3WgHandlersStderr("chown: Operation not permitted")
		}
		return uc3WgHandlersTrue()
	})
	err := writeRootConfigWithSudo("/etc/wireguard/ovl-x.conf", []byte("x"))
	if err == nil || !strings.Contains(err.Error(), "Operation not permitted") {
		t.Fatalf("err = %v, want the chown failure", err)
	}
}

// A name like "../x" would let the gateway steer a root write outside
// /etc/wireguard now that the write goes through sudo.
func TestOverlayConfigNames_RejectPathTraversal(t *testing.T) {
	w := &WebSocketAgent{}
	if _, _, _, err := w.parseSwitchEndpointArgs(map[string]interface{}{
		"interface_name": "../../etc/cron.d/x",
		"provider_id":    "p1",
		"provider":       map[string]interface{}{},
	}); err == nil || !strings.Contains(err.Error(), "invalid interface_name") {
		t.Fatalf("parseSwitchEndpointArgs err = %v, want invalid interface_name", err)
	}
	r := w.overlayNamespaceStartWireguardCommand(map[string]interface{}{"peer_name": "../x"})
	if r.Success || r.Error != "invalid peer_name" {
		t.Fatalf("start result = %+v, want invalid peer_name", r)
	}
}
