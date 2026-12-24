package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// testConnectDevice is a device in the middle of its enrollment.
func testConnectDevice(agentID, name string) *connectDevice {
	return &connectDevice{
		token: &ConnectEnrollmentToken{InterfaceID: 1, TunnelType: "full"}, agentID: agentID,
		name: name, peerID: 99, endpoint: "vpn.example.com",
	}
}

func TestValidateConnectTokenTunnel(t *testing.T) {
	for _, c := range []struct {
		name, tunnel, networks, dns string
		router                      bool
		want                        string
	}{
		{"full tunnel", "full", "", "", false, ""},
		{"split with networks", "split", "10.0.0.0/8, fd00::/8", "10.0.0.1, fd00::1", false, ""},
		{"split without networks", "split", "", "", false, "at least one network"},
		{"router needs none", "split", "", "", true, ""},
		{"unknown tunnel", "half", "", "", false, "full or split"},
		{"no network", "split", "10.0.0.0/8, office", "", false, `"office"`},
		{"line break in DNS", "full", "", "10.0.0.1\nPostUp = x", false, "Invalid DNS server"},
	} {
		got := validateConnectTokenTunnel(c.tunnel, c.networks, c.dns, c.router)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}

func TestConnectTunnelAddresses(t *testing.T) {
	if got := connectTunnelAddresses("10.8.0.5/32, fd00::5/128, 192.168.1.0/24, 192.168.2.9/32", "192.168.1.0/24, 192.168.2.9/32"); got != "10.8.0.5/32, fd00::5/128" {
		t.Errorf("got %q", got)
	}
}

func TestConnectDeviceSplitNetworks(t *testing.T) {
	d := testConnectDevice("a", "b")
	d.token.ServerNetworks = "10.0.0.0/8, 10.1.0.0/16"
	if d.splitNetworks() != nil {
		t.Error("a full tunnel has no networks")
	}
	d.token.TunnelType = "split"
	if got := d.splitNetworks(); len(got) != 2 {
		t.Errorf("got %v", got)
	}
}

// The command line client shows "error", the console "message".
func TestRespondConnectEnrollFailure(t *testing.T) {
	w := httptest.NewRecorder()
	respondConnectEnrollFailure(w, &connectEnrollError{http.StatusForbidden, "enrollment token has expired"})
	body := w.Body.String()
	if w.Code != http.StatusForbidden || !strings.Contains(body, `"error":"enrollment token has expired"`) ||
		!strings.Contains(body, `"message":"enrollment token has expired"`) {
		t.Errorf("%d %s", w.Code, body)
	}
}
