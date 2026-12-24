package main

import (
	"crypto/tls"
	"os/exec"
	"testing"
)

// The agent runs as an ordinary user. openssl under sudo leaves a key only root
// can read, so creating a CA or a server certificate failed on every real site.
// This runs the real openssl and fails when a step asks for root.
func TestOpenVPNPKIWorksWithoutRoot(t *testing.T) {
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("openssl is not installed")
	}
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, _ ...string) *exec.Cmd {
		t.Errorf("%s was started with sudo", name)
		return exec.Command("false")
	}

	agent := &WebSocketAgent{}
	ca := agent.createOpenVPNCACommand(map[string]interface{}{"name": "test-ca", "key_size": float64(2048)})
	if !ca.Success {
		t.Fatalf("create CA: %s", ca.Error)
	}
	caResult := ca.Result.(map[string]interface{})
	if _, err := tls.X509KeyPair([]byte(caResult["ca_cert"].(string)), []byte(caResult["ca_key"].(string))); err != nil {
		t.Fatalf("CA certificate and key do not belong together: %v", err)
	}

	server := agent.generateOpenVPNServerCertCommand(map[string]interface{}{
		"server_name": "server", "ca_cert": caResult["ca_cert"], "ca_key": caResult["ca_key"],
	})
	if !server.Success {
		t.Fatalf("server certificate: %s", server.Error)
	}
	serverResult := server.Result.(map[string]interface{})
	if _, err := tls.X509KeyPair([]byte(serverResult["server_cert"].(string)), []byte(serverResult["server_key"].(string))); err != nil {
		t.Fatalf("server certificate and key do not belong together: %v", err)
	}
}
