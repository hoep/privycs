package main

import (
	"strings"
	"testing"
)

// The gateway's own host is listed as a site but has no connection.
func TestSendHealthChecksSkipsTheGatewayHost(t *testing.T) {
	g := &Gateway{agents: map[string]*AgentConnection{
		"privycs-system": {ID: "privycs-system", IsSystemAgent: true, DeploymentMode: "local"},
	}}
	logged := captureGatewayLog(t, func() {
		if n := g.sendHealthChecks([]ServiceHealthCheckEntry{{}}); n != 0 {
			t.Errorf("sent to %d sites", n)
		}
	})
	if strings.Contains(logged, "privycs-system") {
		t.Errorf("logged: %s", logged)
	}
}
