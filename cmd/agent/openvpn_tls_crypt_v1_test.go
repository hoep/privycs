package main

import (
	"strings"
	"testing"
)

// TLS-Crypt v1 without its own key path uses the interface's ta.key; before,
// the server ran without any control-channel protection.
func TestTLSCryptV1UsesTAKey(t *testing.T) {
	data := ParseServerConfigFromArgs(map[string]interface{}{
		"interface_name": "ovnT", "listen_port": float64(1194), "protocol": "udp",
		"server_network": "10.8.0.1/24", "interface_role": "server", "interface_mode": "server",
		"tls_mode": "tls-crypt", "tls_auth_key_path": "/etc/openvpn/pki/ovnT/ta.key",
	})
	out, err := GenerateServerConfig(data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "tls-crypt /etc/openvpn/pki/ovnT/ta.key") {
		t.Fatalf("tls-crypt directive with ta.key missing:\n%s", out)
	}
	if strings.Contains(out, "tls-auth ") {
		t.Fatalf("tls-auth must not be emitted in tls-crypt mode")
	}
}
