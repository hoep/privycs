package main

import (
	"strings"
	"testing"
)

// renderedConnection returns the lines of one connection block as written to
// the swanctl file.
func renderedConnection(t *testing.T, req *IPSecCommandRequest, name string) string {
	t.Helper()
	content, err := NewIPSecConfigGenerator().GenerateConfig(buildSwanctlConfigFromRequest(req))
	if err != nil {
		t.Fatalf("generate config: %v", err)
	}
	lines := strings.Split(content, "\n")
	open, end, ok := findSwanctlBlockLines(lines, "connections", name)
	if !ok {
		t.Fatalf("connection %q not in the generated config", name)
	}
	return strings.Join(lines[open:end+1], "\n")
}

func sendCertRequest(sendCert, authMethod string) *IPSecCommandRequest {
	return &IPSecCommandRequest{
		InterfaceName: "ipsT",
		AuthMethod:    authMethod,
		SendCert:      sendCert,
		EAPEnabled:    authMethod != "eap-tls",
		EAPUsers:      []IPSecEAPUser{{Username: "u", Password: "p"}},
		ConnectionOverrides: []IPSecConnectionOverride{
			{RemoteID: "mac@example.com", LocalTS: []string{"0.0.0.0/1"}},
		},
	}
}

// A client on its bypass or EAP block must get the server certificate the same
// way as on the base connection: Apple's client does not always ask for it.
func TestSendCertReachesBypassAndEAPConnections(t *testing.T) {
	for _, auth := range []string{"pubkey", "eap-tls"} {
		for _, name := range []string{"ipsT", "ipsT-bypass-mac-example-com", "ipsT-eap"} {
			block := renderedConnection(t, sendCertRequest("always", auth), name)
			for _, want := range []string{"send_cert = always", "send_certreq = no"} {
				if strings.Count(block, want+"\n") != 1 {
					t.Errorf("auth %s, %s: want %q once in:\n%s", auth, name, want, block)
				}
			}
		}
	}
}

func TestWithoutSendCertCompanionConnectionsStayUnchanged(t *testing.T) {
	req := sendCertRequest("", "pubkey")
	if block := renderedConnection(t, req, "ipsT-bypass-mac-example-com"); strings.Contains(block, "send_cert") {
		t.Errorf("bypass block must carry neither option:\n%s", block)
	}
	block := renderedConnection(t, req, "ipsT-eap")
	if strings.Contains(block, "send_cert =") || !strings.Contains(block, "send_certreq = no") {
		t.Errorf("EAP block must keep only send_certreq = no:\n%s", block)
	}
}

// A certificate of another interface's CA must not pass on a bypass block when
// the base connection refuses it.
func TestBypassConnectionKeepsClientCA(t *testing.T) {
	req := sendCertRequest("always", "pubkey")
	if block := renderedConnection(t, req, "ipsT-bypass-mac-example-com"); strings.Contains(block, "cacerts") {
		t.Errorf("no client CA given, none expected:\n%s", block)
	}
	req.RemoteCACerts = []string{"client-ca.pem"}
	if block := renderedConnection(t, req, "ipsT-bypass-mac-example-com"); strings.Count(block, "cacerts = client-ca.pem") != 1 {
		t.Errorf("client CA missing in:\n%s", block)
	}
}
