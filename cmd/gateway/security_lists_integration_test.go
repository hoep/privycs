//go:build integration

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// The security pages show pages and counts of all sites, computed by the
// database instead of from a shortened copy in the browser.
func TestSecurityLists(t *testing.T) {
	g, db := newIntegrationGateway(t)
	exec := func(query string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	get := func(handler http.HandlerFunc, query string, want int, out interface{}) {
		t.Helper()
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(http.MethodGet, "/?"+query, nil))
		if rec.Code != want {
			t.Fatalf("%s: %d %s", query, rec.Code, rec.Body)
		}
		if out != nil {
			if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
				t.Fatal(err)
			}
		}
	}

	exec(`INSERT INTO agent_configurations (agent_id, agent_hostname, status) VALUES ('sl-a','sl-a','offline'), ('sl-b','sl-b','offline')`)
	ban := `INSERT INTO crowdsec_decisions (agent_id, ip_address, decision_type, origin, scenario, reason, threat_domain, created_at, expires_at, is_active)
		VALUES ($1, $2::inet, 'ban', $3, $4, $5, $6, NOW() - $7::interval, NOW() + $8::interval, $9)`
	exec(ban, "sl-a", "192.0.2.9", "crowdsec", "ssh-bf", nil, "RECONNAISSANCE", "1 minute", "4 hours", true)
	exec(ban, "sl-b", "192.0.2.10", "suricata", "scan_100%", nil, "", "2 days", "2 hours", true)
	exec(ban, "sl-b", "2001:db8::1", "crowdsec", "http-probing", nil, nil, "3 minutes", nil, true)
	exec(ban, "sl-a", "192.0.2.50", "manual", nil, "Known scanner", nil, "4 minutes", nil, true)
	exec(ban, "sl-a", "192.0.2.60", "crowdsec", "expired", nil, nil, "5 hours", "-1 hours", true)
	exec(ban, "sl-a", "192.0.2.61", "crowdsec", "deleted", nil, nil, "5 minutes", "4 hours", false)

	for query, want := range map[string]string{
		"":                               "192.0.2.9 2001:db8::1 192.0.2.50 192.0.2.10 /4",
		"kind=automatic&sort=ip_address": "192.0.2.9 192.0.2.10 2001:db8::1 /3",
		"kind=automatic&sort=expires_at": "192.0.2.10 192.0.2.9 2001:db8::1 /3",
		"kind=automatic&sort=expires_at&order=desc":       "2001:db8::1 192.0.2.9 192.0.2.10 /3",
		"kind=automatic&sort=ip_address&limit=1&offset=1": "192.0.2.10 /3",
		"kind=manual":                    "192.0.2.50 /1",
		"agent_id=sl-b":                  "2001:db8::1 192.0.2.10 /2",
		"search=known":                   "192.0.2.50 /1",
		"search=0%25":                    "192.0.2.10 /1",
		"search=n_":                      "192.0.2.10 /1",
		"ips=192.0.2.9,2001:db8:0::1":    "192.0.2.9 2001:db8::1 /2",
		"engine=suricata":                "192.0.2.10 /1",
		"range=1d&engine=crowdsec":       "192.0.2.9 2001:db8::1 /2",
		"kind=automatic&offset=50":       "/3",
		"sort=scenario&search=192.0.2.5": "192.0.2.50 /1",
	} {
		var got struct {
			Total int
			Bans  []CrowdSecDecision
		}
		get(g.handleListBans, query, http.StatusOK, &got)
		text := ""
		for _, b := range got.Bans {
			text += b.IPAddress.String() + " "
		}
		if text += fmt.Sprintf("/%d", got.Total); text != want {
			t.Errorf("bans %q: got %q, want %q", query, text, want)
		}
	}
	for _, query := range []string{"limit=0", "limit=201", "offset=-1", "sort=password", "kind=x", "engine=x", "ips=abc", "range=5x"} {
		get(g.handleListBans, query, http.StatusBadRequest, nil)
		get(g.handleBanSummary, query, http.StatusBadRequest, nil)
	}

	var summary struct{ Summary banSummary }
	get(g.handleBanSummary, "", http.StatusOK, &summary)
	if s := summary.Summary; s.Total != 4 || s.IPv4 != 3 || s.IPv6 != 1 || s.ByOrigin["crowdsec"] != 2 || s.ByDomain["RECONNAISSANCE"] != 1 || s.ByDomain["POLICY & REPUTATION"] != 3 {
		t.Errorf("summary %+v", s)
	}

	alert := `INSERT INTO suricata_alerts (alert_id, agent_id, timestamp, src_ip, signature, severity, whitelisted_source,
			flow_id, in_iface, event_type, src_port, dest_ip, dest_port, proto, signature_id, gid, rev, category, action,
			http_hostname, http_url, http_method, http_user_agent, http_status, payload_printable)
		VALUES ($1, $2, NOW() - $3::interval, $4::inet, 'sig', $5, $6,
			1, 'eth0', 'alert', 1, '192.0.2.1', 1, 'TCP', 1, 1, 1, 'c', 'allowed', '', '', '', '', 0, '')`
	exec(alert, "sl-1", "sl-a", "1 minute", "192.0.2.9", "critical", false)
	exec(alert, "sl-2", "sl-b", "2 minutes", "192.0.2.10", "high", false)
	exec(alert, "sl-3", "sl-b", "3 minutes", "192.0.2.200", "high", false)
	exec(alert, "sl-4", "sl-b", "4 minutes", "192.0.2.201", "medium", true)
	exec(alert, "sl-5", "sl-a", "3 days", "192.0.2.60", "low", false)

	for query, want := range map[string]string{
		"":                               "sl-1 sl-2 sl-3 sl-4 map[critical:1 high:2 low:0 medium:1]",
		"severity=critical,high":         "sl-1 sl-2 sl-3 map[critical:1 high:2 low:0 medium:1]",
		"severity=high&limit=1&offset=1": "sl-3 map[critical:1 high:2 low:0 medium:1]",
		"agent_id=sl-a&time_range=7d":    "sl-1 sl-5 map[critical:1 high:0 low:1 medium:0]",
	} {
		var got struct {
			Alerts []SuricataAlertData
			Counts map[string]int
		}
		get(g.HandleListAlertPage, query, http.StatusOK, &got)
		text := ""
		for _, a := range got.Alerts {
			text += a.ID + " "
		}
		if text += fmt.Sprint(got.Counts); text != want {
			t.Errorf("alerts %q: got %q, want %q", query, text, want)
		}
	}
	exec(`INSERT INTO crowdsec_alerts (agent_id, scenario, message, created_at) VALUES
		('sl-a', 's', 'm', NOW()), ('sl-a', 's', 'm', NOW() - INTERVAL '2 hours'),
		('sl-a', 'Suricata IDS Alert (Severity: high): copy of an alert above', 'm', NOW())`)
	var recent struct{ Count int }
	get(g.handleRecentAlertCount, "", http.StatusOK, &recent)
	if recent.Count != 5 {
		t.Errorf("%d alerts in the last hour, want 4 of Suricata and 1 of CrowdSec", recent.Count)
	}

	// The feed of the Alerts page: both engines, every attack once. An alert of
	// an address that was already banned at that time is low: sl-2 came after
	// the ban of its address, sl-1 before.
	exec(`UPDATE crowdsec_decisions SET created_at = NOW() WHERE ip_address = '192.0.2.9'`)
	for query, want := range map[string]string{
		"":                            "s sl-1 sl-2 sl-3 sl-4 s map[critical:1 high:1 low:1 medium:3]",
		"severity=critical,high":      "sl-1 sl-3 map[critical:1 high:1 low:1 medium:3]",
		"severity=low":                "sl-2 map[critical:1 high:1 low:1 medium:3]",
		"limit=2&offset=1":            "sl-1 sl-2 map[critical:1 high:1 low:1 medium:3]",
		"agent_id=sl-b&time_range=1h": "sl-2 sl-3 sl-4 map[critical:0 high:1 low:1 medium:1]",
		"severity=low&time_range=7d":  "sl-2 sl-5 map[critical:1 high:1 low:2 medium:3]",
	} {
		var page struct{ Alerts []feedAlert }
		var numbers struct{ Counts map[string]int }
		get(g.handleAlertFeed, query, http.StatusOK, &page)
		get(g.handleAlertFeed, query+"&view=counts", http.StatusOK, &numbers)
		text := ""
		for _, a := range page.Alerts {
			if a.Source == "crowdsec" {
				a.ID = a.Title
			}
			text += a.ID + " "
			if a.Banned != (a.IPAddress == "192.0.2.10") {
				t.Errorf("%s: banned %v", a.ID, a.Banned)
			}
		}
		if text += fmt.Sprint(numbers.Counts); text != want {
			t.Errorf("feed %q: got %q, want %q", query, text, want)
		}
	}
	get(g.handleAlertFeed, "severity=bad", http.StatusBadRequest, nil)

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	for kind, want := range map[string]int{"bans": 3, "alerts": 4} {
		sources, err := repo.AttackSources(context.Background(), kind, banListFilter{Since: time.Now().Add(-time.Hour)})
		if err != nil || len(sources) != want {
			t.Errorf("attack sources %s: %+v %v", kind, sources, err)
		}
	}
	for _, query := range []string{"time_range=2h", "severity=bad", "limit=5000", "offset=x"} {
		get(g.HandleListAlertPage, query, http.StatusBadRequest, nil)
	}
	for query, want := range map[string][2]int{"": {4, 3}, "range=1h": {3, 2}, "agent_id=sl-b": {2, 1}} {
		var got struct{ Attackers, Banned int }
		get(g.handleAttackerCoverage, query, http.StatusOK, &got)
		if got.Attackers != want[0] || got.Banned != want[1] {
			t.Errorf("coverage %q: %+v, want %v", query, got, want)
		}
	}
}
