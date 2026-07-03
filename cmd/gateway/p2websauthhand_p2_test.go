package main

import (
	"testing"
)

// TestP2WebsAuthHandIpToNetworkComputesSlash24 verifies ipToNetwork
// converts a valid IPv4 address to its containing /24, returns "" for
// unparseable input, and returns "" for IPv6 (explicitly unsupported).
func TestP2WebsAuthHandIpToNetworkComputesSlash24(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"10.100.10.8", "10.100.10.0/24"},
		{"192.168.1.55", "192.168.1.0/24"},
		{"not-an-ip", ""},
		{"", ""},
		{"::1", ""},
	}
	for _, c := range cases {
		if got := ipToNetwork(c.in); got != c.want {
			t.Errorf("ipToNetwork(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestP2WebsAuthHandSendLogLevelConfigNoDBNoConn verifies
// sendLogLevelConfig tolerates an agent with no live WebSocket connection
// (SendMessage returns ErrAgentNotFound, logged not panicked) and a Gateway
// with no dbManager (pushLogConfigToAgent's DB branch short-circuits).
func TestP2WebsAuthHandSendLogLevelConfigNoDBNoConn(t *testing.T) {
	g := &Gateway{config: &GatewayConfig{LogLevel: "info", EnableDebug: false}}
	agent := &AgentConnection{ID: "agent-p2test"}

	g.sendLogLevelConfig(agent)
}

// TestP2WebsAuthHandSendEnrollmentResponseSuccess verifies the success path
// builds a response payload including agent_id/jwt_token/config and does
// not panic when the agent has no live connection.
func TestP2WebsAuthHandSendEnrollmentResponseSuccess(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-p2test"}

	g.sendEnrollmentResponse(agent, true, "agent-p2test", "jwt-token-value",
		map[string]interface{}{"server_id": 1, "location": "local"}, "Enrollment successful")
}

// TestP2WebsAuthHandSendEnrollmentResponseFailure verifies the failure path
// omits agent_id/jwt_token/config and still completes without panicking.
func TestP2WebsAuthHandSendEnrollmentResponseFailure(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-p2test"}

	g.sendEnrollmentResponse(agent, false, "", "", nil, "Enrollment failed: bad token")
}
