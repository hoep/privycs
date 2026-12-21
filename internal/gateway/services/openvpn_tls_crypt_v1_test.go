package services

import (
	"strings"
	"testing"
)

func TestClientConfigTLSCryptFallsBackToTAKey(t *testing.T) {
	p := OpenVPNClientConfigParams{TLSMode: "tls-crypt", TLSAuthKey: "-----BEGIN OpenVPN Static key V1-----\nabc\n-----END OpenVPN Static key V1-----\n"}
	out := BuildOpenVPNClientConfig(p)
	if !strings.Contains(out, "<tls-crypt>") || !strings.Contains(out, "Static key V1") {
		t.Fatalf("tls-crypt block with the interface key missing:\n%s", out)
	}
	if strings.Contains(out, "<tls-auth>") || strings.Contains(out, "key-direction") {
		t.Fatalf("tls-auth must not be emitted in tls-crypt mode")
	}
}
