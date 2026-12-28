package main

import (
	"context"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/hoep/privycs/pkg/testutil"
)

func TestCheckAutostartServers(t *testing.T) {
	resetAutostartDownState()
	g, ch := newAutostartNotifyGateway()
	g.agents = map[string]*AgentConnection{"site-1": {}}
	db, mock := testutil.NewSQLMock(t)

	var down map[string]bool
	check := func(openvpn, ipsec, offline string) []string {
		t.Helper()
		mock.ExpectQuery(`FROM wireguard_interfaces\s+WHERE autostart .*FROM openvpn_interfaces\s+WHERE autostart .*FROM ipsec_interfaces\s+WHERE autostart`).
			WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "status", "unit"}).
				AddRow("site-1", "ovnOffice", openvpn, "openvpn-server@ovnOffice").
				AddRow("site-1", "ipsOffice", ipsec, "strongswan").
				AddRow("site-2", "ovnBranch", offline, "openvpn-server@ovnBranch"))
		var err error
		if down, err = g.checkAutostartServers(context.Background(), db, down); err != nil {
			t.Fatal(err)
		}
		var got []string
		for len(ch) > 0 {
			ev := <-ch
			got = append(got, ev.Title)
			if ev.Type == EventVPNInterfaceDown && ev.Severity != SeverityCritical {
				t.Errorf("%s: severity %s", ev.Title, ev.Severity)
			}
			if ev.Type == EventVPNInterfaceDown && ev.SourceID == "ovnOffice" &&
				!strings.Contains(ev.Message, "journalctl -u openvpn-server@ovnOffice -b") {
				t.Errorf("message does not name the service: %s", ev.Message)
			}
		}
		return got
	}

	for i, step := range []struct {
		openvpn, ipsec, offline string
		want                    string
	}{
		{"active", "active", "inactive", ""},
		{"inactive", "active", "inactive", ""}, // may be a restart
		{"inactive", "active", "inactive", "ovnOffice is down but set to start automatically"},
		{"inactive", "inactive", "inactive", ""}, // reported once
		{"active", "error", "inactive", "ovnOffice is up again|ipsOffice is down but set to start automatically"},
		{"active", "starting", "inactive", ""},
		{"active", "active", "inactive", "ipsOffice is up again"},
		{"inactive", "active", "inactive", ""},
		{"active", "active", "inactive", ""}, // a restart: nothing to report
	} {
		if got := strings.Join(check(step.openvpn, step.ipsec, step.offline), "|"); got != step.want {
			t.Errorf("step %d: %q, want %q", i, got, step.want)
		}
	}
}
