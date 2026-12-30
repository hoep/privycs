package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// connectedTestAgent returns an agent that accepts messages and a function
// that drains them.
func connectedTestAgent() (*WebSocketAgent, func() []GatewayMessage) {
	w := &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "agent-inc"},
		conn:           &websocket.Conn{},
		authenticated:  true,
		prioritySendCh: make(chan []byte, 5000),
		bulkSendCh:     make(chan []byte, 5000),
	}
	return w, func() []GatewayMessage {
		var out []GatewayMessage
		for {
			select {
			case data := <-w.prioritySendCh:
				var m GatewayMessage
				if err := json.Unmarshal(data, &m); err != nil {
					panic(err)
				}
				out = append(out, m)
			default:
				return out
			}
		}
	}
}

func testAlert(id int, origin, ip string) string {
	return fmt.Sprintf(`{"id":%d,"scenario":"crowdsecurity/ssh-bf","decisions":[{"id":%d,"value":"%s","type":"ban","origin":"%s","scenario":"crowdsecurity/ssh-bf","scope":"Ip","duration":"4h"}]}`,
		id, id+1000, ip, origin)
}

func countTypes(msgs []GatewayMessage) map[string]int {
	n := map[string]int{}
	for _, m := range msgs {
		n[m.Type]++
	}
	return n
}

func TestCrowdSecReporterReadsTheFullListOnlyWhenDue(t *testing.T) {
	alerts := []string{testAlert(1, "crowdsec", "192.0.2.1")}
	fullLists := 0
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "cscli" && args[0] == "alerts" {
			return uc2CrowdsecFakeCmd("[" + strings.Join(alerts, ",") + "]")
		}
		if name == "cscli" && args[0] == "decisions" {
			fullLists++
			return uc2CrowdsecFakeCmd("[" + strings.Join(alerts, ",") + "]")
		}
		return uc2CrowdsecFakeCmd("")
	})
	agent, drain := connectedTestAgent()
	r := NewCrowdSecReporter(agent, "agent-inc", time.Minute)

	r.report(time.Minute)
	if n := countTypes(drain()); n["crowdsec_decisions_full_sync"] != 1 || n["crowdsec_alert"] != 1 || n["crowdsec_decision"] != 0 || n["crowdsec_metrics"] != 1 {
		t.Fatalf("first report sent %v", n)
	}

	// Nothing new: only the metrics.
	r.report(time.Minute)
	if n := countTypes(drain()); len(n) != 1 || n["crowdsec_metrics"] != 1 {
		t.Fatalf("report without news sent %v", n)
	}

	// Two new alerts; only the ban CrowdSec made itself is sent on its own.
	alerts = append(alerts, testAlert(2, "crowdsec", "192.0.2.2"), testAlert(3, "cscli", "192.0.2.3"),
		strings.Replace(testAlert(4, "crowdsec", "FR"), `"Ip"`, `"Country"`, 1))
	r.report(time.Minute)
	msgs := drain()
	n := countTypes(msgs)
	if n["crowdsec_alert"] != 3 || n["crowdsec_decision"] != 1 || n["crowdsec_decisions_full_sync"] != 0 {
		t.Fatalf("report with news sent %v", n)
	}
	for _, m := range msgs {
		switch m.Type {
		case "crowdsec_decision":
			if m.Data["ip_address"] != "192.0.2.2" || m.Data["expires_at"] == nil {
				t.Errorf("decision = %v", m.Data)
			}
		case "crowdsec_metrics":
			if m.Data["active_bans"] != float64(3) {
				t.Errorf("active_bans = %v, want 3", m.Data["active_bans"])
			}
		}
	}
	if got, ok := r.ActiveDecisions(); !ok || got != 4 {
		t.Errorf("ActiveDecisions = %d, %v, want 4", got, ok)
	}
	if fullLists != 1 {
		t.Errorf("full list read %d times, want 1", fullLists)
	}

	// Due again: the full list, and the known alerts once more.
	r.lastDecisionSync = time.Now().Add(-decisionFullSyncInterval)
	r.report(time.Minute)
	if n := countTypes(drain()); n["crowdsec_decisions_full_sync"] != 1 || n["crowdsec_alert"] != 4 || n["crowdsec_decision"] != 0 {
		t.Fatalf("due report sent %v", n)
	}
}

func TestCrowdSecReporterFullListAfterLostConnection(t *testing.T) {
	uc2CrowdsecSwapExec(t, func(string, ...string) *exec.Cmd {
		t.Error("nothing may be read while the gateway cannot be reached")
		return uc2CrowdsecFailCmd()
	})
	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-inc", time.Minute)
	r.lastDecisionSync = time.Now()
	r.report(time.Minute)
	if !r.lastDecisionSync.IsZero() {
		t.Error("the full list must be due after a lost connection")
	}
}

func TestCrowdSecReporterFetchesMoreWhenAllAreNew(t *testing.T) {
	list := func(from, to int) string {
		var a []string
		for i := to; i >= from; i-- {
			a = append(a, testAlert(i, "cscli", "192.0.2.9"))
		}
		return "[" + strings.Join(a, ",") + "]"
	}
	// Through files: the lists are too long for a command line.
	dir := t.TempDir()
	short, long := filepath.Join(dir, "short"), filepath.Join(dir, "long")
	if err := os.WriteFile(short, []byte(list(151, 250)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(long, []byte(list(1, 250)), 0o600); err != nil {
		t.Fatal(err)
	}
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if args[len(args)-1] == manyAlertsLimit {
			return exec.Command("cat", long)
		}
		return exec.Command("cat", short)
	})
	agent, drain := connectedTestAgent()
	r := NewCrowdSecReporter(agent, "agent-inc", time.Minute)
	r.lastAlertID = 50
	r.reportRecentAlerts(false)
	if n := countTypes(drain()); n["crowdsec_alert"] != 200 {
		t.Errorf("sent %v, want the 200 alerts after 50", n)
	}
	if r.lastAlertID != 250 {
		t.Errorf("lastAlertID = %d", r.lastAlertID)
	}

	// A new CrowdSec database starts counting at 1 again.
	if err := os.WriteFile(short, []byte(list(1, 3)), 0o600); err != nil {
		t.Fatal(err)
	}
	r.reportRecentAlerts(false)
	if n := countTypes(drain()); n["crowdsec_alert"] != 3 || r.lastAlertID != 3 {
		t.Errorf("after a reset sent %v, lastAlertID %d", n, r.lastAlertID)
	}
}

func TestSecurityMetricsUseTheReportersCount(t *testing.T) {
	agent := &WebSocketAgent{}
	agent.crowdsecReporter = NewCrowdSecReporter(agent, "agent-inc", time.Minute)
	agent.crowdsecReporter.activeDecisions.Store(13641)
	m := map[string]interface{}{}
	NewSecurityMetricsCollector("agent-inc", agent).addCrowdSecDecisionsCount(m)
	if m["cs_active_decisions_total"] != 13641 {
		t.Errorf("cs_active_decisions_total = %v", m["cs_active_decisions_total"])
	}
}

func TestCoreDNSListenAddressFollowsTheCorefile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Corefile")
	m := &CoreDNSManager{configPath: path}
	if got := m.listenAddress("prometheus", 9153); got != "127.0.0.1:9153" {
		t.Errorf("without a Corefile: %s", got)
	}
	if err := os.WriteFile(path, []byte(".:5353 {\n    bind 10.1.2.3\n    prometheus 10.1.2.3:9153\n    health :8180\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := m.listenAddress("prometheus", 9999); got != "10.1.2.3:9153" {
		t.Errorf("prometheus: %s", got)
	}
	if got := m.listenAddress("health", 8080); got != "127.0.0.1:8180" {
		t.Errorf("health: %s", got)
	}
}

// Run with -race: the interval changes while the first report is running.
func TestCrowdSecReporterIntervalChangeDuringReport(t *testing.T) {
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "cscli" && args[0] == "alerts" {
			return exec.Command("sh", "-c", "sleep 0.1; printf '[]'")
		}
		return uc2CrowdsecFakeCmd("[]")
	})
	agent, drain := connectedTestAgent()
	r := NewCrowdSecReporter(agent, "agent-inc", time.Hour)
	done := make(chan struct{})
	go func() { r.Start(); close(done) }()
	r.UpdateInterval(30 * time.Minute)
	deadline := time.Now().Add(10 * time.Second)
	for countTypes(drain())["crowdsec_metrics"] == 0 {
		if time.Now().After(deadline) {
			t.Fatal("no report sent")
		}
		time.Sleep(20 * time.Millisecond)
	}
	r.Stop()
	<-done
	r.cycleMu.Lock() // the report has ended
	defer r.cycleMu.Unlock()
}
