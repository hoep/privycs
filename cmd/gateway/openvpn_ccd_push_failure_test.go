package main

// The CCD is the client's ENTIRE routing contract: ifconfig-push, push routes,
// iroutes, push_dns, redirect-gateway, the net_gateway exceptions for excluded
// networks and the IPv6 leak policy. The agent rewrites the file wholesale and
// emits push-reset as soon as push_routes is present -- so a CCD that never
// lands does not leave the previous routing in place, it erases it, and the
// client silently connects with server-default routing.
//
// This was dispatched fire-and-forget: a successful socket write was recorded as
// a successful CCD update, and the API told the operator the routing was
// configured while nothing existed on the agent.
//
// applyOpenVPNClientCCDSync is the single seam both client handlers (create and
// update) push through. These tests pin that a failure ESCAPES it as a Go error
// the handler can turn into a 500 -- and, just as importantly, that a success
// does not.

import (
	"strings"
	"testing"
)

// ovccdGateway builds a hub with no database: applyOpenVPNClientCCDSync must not
// need one to tell the truth about a push.
func ovccdGateway() *Gateway {
	return &Gateway{agents: map[string]*AgentConnection{}}
}

func ovccdPayload() map[string]interface{} {
	return map[string]interface{}{
		"command":        "openvpn_update_client_ccd",
		"interface_name": "ovpn-shield",
		"client_name":    "client-macbook",
		"assigned_ip":    "10.9.0.14",
		"push_routes":    "0.0.0.0/0",
	}
}

// TestOpenVPNCCD_AgentRejection_EscapesAsError is the guarantee: the agent could
// not write the CCD, and that fact must come back OUT of the call as an error.
// If this returns nil, the create/update handler answers 201/200 and the
// operator is told a routing configuration exists that does not.
func TestOpenVPNCCD_AgentRejection_EscapesAsError(t *testing.T) {
	gw := ovccdGateway()
	ovrsConnectAgent(t, gw, map[string]interface{}{
		"success": false,
		"error":   "failed to write ccd file: permission denied",
	})

	err := gw.applyOpenVPNClientCCDSync(ovrsAgentID, ovccdPayload())
	if err == nil {
		t.Fatal("a CCD the agent refused must be reported as a failure, not logged and swallowed")
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("the agent's own reason must reach the caller, got: %v", err)
	}
}

// TestOpenVPNCCD_UnreachableAgent_EscapesAsError: no agent is connected, so the
// CCD cannot have been applied. A write that never happened must not read as a
// push that succeeded.
func TestOpenVPNCCD_UnreachableAgent_EscapesAsError(t *testing.T) {
	gw := ovccdGateway()

	err := gw.applyOpenVPNClientCCDSync("agent-not-connected", ovccdPayload())
	if err == nil {
		t.Fatal("a CCD push to an agent that is not connected must be reported as a failure")
	}
}

// TestOpenVPNCCD_AgentConfirms_ReturnsNil is the counterweight. The repair must
// not be paid for with false alarms: when the agent confirms the file is on
// disk, the push succeeded and the handler must be free to answer 201. An
// operator who is warned about successful pushes learns to ignore the warnings,
// and then misses the real one.
func TestOpenVPNCCD_AgentConfirms_ReturnsNil(t *testing.T) {
	gw := ovccdGateway()
	// ovrsConnectAgent answers {"success": true} by default.
	ovrsConnectAgent(t, gw)

	if err := gw.applyOpenVPNClientCCDSync(ovrsAgentID, ovccdPayload()); err != nil {
		t.Fatalf("a CCD the agent confirmed must be a success, got: %v", err)
	}
}
