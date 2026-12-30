package main

import (
	"os/exec"
	"testing"
	"time"
)

// uc2CrowdsecFakeCmd returns a *exec.Cmd whose CombinedOutput()/Output() yields
// the given stdout and exits 0 (success). Using printf keeps output byte-exact.
func uc2CrowdsecFakeCmd(stdout string) *exec.Cmd {
	return exec.Command("printf", "%s", stdout)
}

// uc2CrowdsecFailCmd returns a *exec.Cmd that exits non-zero so callers hit
// their error branch (both Run() and CombinedOutput() report an error).
func uc2CrowdsecFailCmd() *exec.Cmd {
	return exec.Command("false")
}

// uc2CrowdsecSwapExec swaps the package-level execCommand var for the duration
// of the test and restores it via t.Cleanup. Callers pass a dispatcher that
// decides what to emit per command name/args.
func uc2CrowdsecSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// TestUc2CrowdsecCountDecision covers every counting branch.
func TestUc2CrowdsecCountDecision(t *testing.T) {
	counts := newDecisionCounts()
	for _, d := range [][3]string{
		{"crowdsec", "crowdsecurity/ssh-bf", "ban"},
		{"CAPI", "crowdsecurity/http-probing scan", "captcha"},
		{"lists", "crowdsecurity/http-cve exploit", "ban"},
		{"cscli", "manual", "ban"},
		{"cscli", "suricata ET SCAN", "ban"},
		{"crowdsec", "crowdsecurity/generic-throttle", "throttle"},
		{"weirdsource", "crowdsecurity/other-thing", "ban"},
	} {
		countDecision(counts, d[0], d[1], d[2])
	}

	// active_bans: crowdsec ssh ban (1), list exploit ban (3). cscli manual ban (4)
	// and weirdsource ban (7) are NOT crowdsec-only so excluded; suricata (5) excluded.
	if got := counts["active_bans"].(int); got != 2 {
		t.Errorf("active_bans = %d, want 2", got)
	}
	if got := counts["active_captchas"].(int); got != 1 {
		t.Errorf("active_captchas = %d, want 1", got)
	}
	if got := counts["active_throttles"].(int); got != 1 {
		t.Errorf("active_throttles = %d, want 1", got)
	}
	if got := counts["ssh_bruteforce"].(int); got != 1 {
		t.Errorf("ssh_bruteforce = %d, want 1", got)
	}
	if got := counts["http_scan"].(int); got != 1 {
		t.Errorf("http_scan = %d, want 1", got)
	}
	if got := counts["http_exploit"].(int); got != 1 {
		t.Errorf("http_exploit = %d, want 1", got)
	}
	// crowdsec_decisions: crowdsec ssh (1), crowdsec throttle (6), weirdsource default (7).
	if got := counts["crowdsec_decisions"].(int); got != 3 {
		t.Errorf("crowdsec_decisions = %d, want 3", got)
	}
	if got := counts["manual_decisions"].(int); got != 1 {
		t.Errorf("manual_decisions = %d, want 1", got)
	}
	if got := counts["capi_decisions"].(int); got != 1 {
		t.Errorf("capi_decisions = %d, want 1", got)
	}
	if got := counts["list_decisions"].(int); got != 1 {
		t.Errorf("list_decisions = %d, want 1", got)
	}
	// total_decisions = crowdsecOnlyCount: crowdsec(1,6), capi(2), list(3), default(7) = 5.
	if got := counts["total_decisions"].(int); got != 5 {
		t.Errorf("total_decisions = %d, want 5", got)
	}
}

// TestUc2CrowdsecGetIPsFromIPSetParses drives getIPsFromIPSet through the ipset
// Members parser for both the v4 and v6 ipset reads.
func TestUc2CrowdsecGetIPsFromIPSetParses(t *testing.T) {
	call := 0
	v4 := "Name: crowdsec-blacklists\nType: hash:ip\nMembers:\n1.2.3.4 timeout 100\n5.6.7.8 timeout 200\nbroken-line\n"
	v6 := "Name: crowdsec6-blacklists\nType: hash:ip\nMembers:\n2001:db8::1 timeout 300\n"

	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		call++
		if call == 1 {
			return uc2CrowdsecFakeCmd(v4)
		}
		return uc2CrowdsecFakeCmd(v6)
	})

	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-uc2", time.Minute)
	ips := r.getIPsFromIPSet()

	if len(ips) != 3 {
		t.Fatalf("parsed %d IPs, want 3 (%v)", len(ips), ips)
	}
	if ips["1.2.3.4"] != 100 {
		t.Errorf("timeout for 1.2.3.4 = %d, want 100", ips["1.2.3.4"])
	}
	if ips["5.6.7.8"] != 200 {
		t.Errorf("timeout for 5.6.7.8 = %d, want 200", ips["5.6.7.8"])
	}
	if ips["2001:db8::1"] != 300 {
		t.Errorf("timeout for 2001:db8::1 = %d, want 300", ips["2001:db8::1"])
	}
}

// TestUc2CrowdsecGetIPsFromIPSetError verifies the command-failure branch yields
// an empty map (both ipset reads fail).
func TestUc2CrowdsecGetIPsFromIPSetError(t *testing.T) {
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2CrowdsecFailCmd()
	})

	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-uc2", time.Minute)
	ips := r.getIPsFromIPSet()

	if len(ips) != 0 {
		t.Errorf("expected empty map on error, got %d entries", len(ips))
	}
}

// TestUc2CrowdsecReportMetricsNotInstalled sends the installed=false
// status (send
// itself no-ops on the unauthenticated agent, exercising the error log path).
func TestUc2CrowdsecReportMetricsNotInstalled(t *testing.T) {
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// which cscli -> fail => isCrowdSecInstalled() == false
		return uc2CrowdsecFailCmd()
	})

	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-uc2", time.Minute)
	r.sendNotInstalled() // must not panic
}

// TestUc2CrowdsecReportMetricsInstalled drives reportMetrics' installed branch
// end-to-end: isCrowdSecInstalled() true, then collectMetrics() fans out over
// many shell helpers, all served by the dispatcher below.
func TestUc2CrowdsecReportMetricsInstalled(t *testing.T) {
	decisionsCSV := "id,source,ip,reason,action,country,as,events_count,expiration,simulated,alert_id\n" +
		"1,crowdsec,1.1.1.1,crowdsecurity/ssh-bf,ban,US,AS1,3,1h,false,10\n"
	collectionsRaw := "name,status,version,description\ncrowdsecurity/linux,enabled,1.0,Linux collection\n"

	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "which":
			return uc2CrowdsecFakeCmd("") // cscli found -> installed
		case "systemctl":
			return uc2CrowdsecFakeCmd("active") // service running
		case "grep":
			return uc2CrowdsecFakeCmd("mode: ipset\n") // bouncer mode
		case "ipset":
			return uc2CrowdsecFakeCmd("Members:\n9.9.9.9 timeout 42\n")
		case "cscli":
			if len(args) > 0 && args[0] == "decisions" {
				return uc2CrowdsecFakeCmd(decisionsCSV)
			}
			// collections / scenarios list -o raw
			return uc2CrowdsecFakeCmd(collectionsRaw)
		default:
			return uc2CrowdsecFakeCmd("")
		}
	})

	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-uc2", time.Minute)
	// Exercise collectMetrics directly to assert its shape...
	metrics := r.collectMetrics()
	if metrics["bouncer_mode"] != "ipset" {
		t.Errorf("bouncer_mode = %v, want ipset", metrics["bouncer_mode"])
	}
	if metrics["ipset_size_v4"].(int) != 1 {
		t.Errorf("ipset_size_v4 = %v, want 1", metrics["ipset_size_v4"])
	}
	if metrics["collections_count"].(int) != 1 {
		t.Errorf("collections_count = %v, want 1", metrics["collections_count"])
	}
	// ...then the full reportMetrics path (send no-ops on unauthenticated agent).
	r.reportMetrics()
}

// TestUc2CrowdsecReportRecentAlertsInstalled drives reportRecentAlerts with a
// JSON alert list: `which cscli` succeeds, cscli alerts returns one alert which
// is reported (send no-ops on the unauthenticated agent).
func TestUc2CrowdsecReportRecentAlertsInstalled(t *testing.T) {
	alertsJSON := `[{"id":1,"scenario":"crowdsecurity/ssh-bf","message":"ssh brute force"}]`

	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "which" {
			return uc2CrowdsecFakeCmd("")
		}
		return uc2CrowdsecFakeCmd(alertsJSON)
	})

	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-uc2", time.Minute)
	r.reportRecentAlerts(true) // must not panic
}

// TestUc2CrowdsecSyncDecisions drives syncDecisions end-to-end: ipset supplies
// one community-only IP, cscli decisions supplies one API decision. The full
// sync message is built and sent (send no-ops on the unauthenticated agent).
func TestUc2CrowdsecSyncDecisions(t *testing.T) {
	ipsetOut := "Members:\n8.8.8.8 timeout 500\n" // 8.8.8.8 is ipset-only
	decisionsJSON := `[{"decisions":[{"id":42,"value":"1.2.3.4","type":"ban","origin":"crowdsec","scenario":"crowdsecurity/ssh-bf","scope":"Ip","duration":"1h"}]}]`

	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ipset" {
			return uc2CrowdsecFakeCmd(ipsetOut)
		}
		// cscli decisions list -o json
		return uc2CrowdsecFakeCmd(decisionsJSON)
	})

	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-uc2", time.Minute)
	r.syncDecisions() // must not panic; builds API + ipset-only decisions
}

// TestUc2CrowdsecSyncDecisionsCommandError verifies the decisions-command
// failure branch returns cleanly (ipset read still runs first).
func TestUc2CrowdsecSyncDecisionsCommandError(t *testing.T) {
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ipset" {
			return uc2CrowdsecFakeCmd("Members:\n") // empty ipset
		}
		return uc2CrowdsecFailCmd() // cscli decisions fails
	})

	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-uc2", time.Minute)
	r.syncDecisions()
}

// TestUc2CrowdsecReportAlertSend exercises reportAlert directly (send no-ops on
// the unauthenticated agent, hitting the send-failure log branch).
func TestUc2CrowdsecReportAlertSend(t *testing.T) {
	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-uc2", time.Minute)
	r.reportAlert(map[string]interface{}{"id": 1, "scenario": "test"})
}
