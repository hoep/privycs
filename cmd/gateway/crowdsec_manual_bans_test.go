package main

import (
	"testing"
	"time"
)

func TestParseBanTarget(t *testing.T) {
	for in, want := range map[string]string{
		"192.0.2.1":         "192.0.2.1",
		" 192.0.2.1/32 ":    "192.0.2.1",
		"192.0.2.77/24":     "192.0.2.0/24",
		"2001:DB8:0:0::1":   "2001:db8::1",
		"2001:db8::1/64":    "2001:db8::/64",
		"::ffff:192.0.2.1":  "192.0.2.1",
		"":                  "",
		"AS64496":           "",
		"192.0.2.1/33":      "",
		"192.0.2.1:443":     "",
		"2001:db8::1%eth0":  "",
		"192.0.2.1; reboot": "",
	} {
		got := ""
		if n, err := parseBanTarget(in); err == nil {
			got = banTargetText(n)
		}
		if got != want {
			t.Errorf("parseBanTarget(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNetworkCoversAndOverlap(t *testing.T) {
	net8, net24, host := mustBanTarget(t, "10.0.0.0/8"), mustBanTarget(t, "10.0.0.0/24"), mustBanTarget(t, "10.0.0.9")
	v6 := mustBanTarget(t, "2001:db8::/32")
	if !networkCovers(net8, net24) || !networkCovers(net24, host) || !networkCovers(host, host) {
		t.Error("a larger network covers a smaller one")
	}
	if networkCovers(net24, net8) || networkCovers(v6, host) || networkCovers(host, net24) {
		t.Error("a smaller or foreign network does not")
	}
	if !networksOverlap(host, net8) || !networksOverlap(net8, host) || networksOverlap(v6, net8) {
		t.Error("overlap must work in both directions and not across families")
	}
}

func TestBanCoveredBy(t *testing.T) {
	now := time.Now()
	in := func(d time.Duration) *time.Time { at := now.Add(d); return &at }
	host := mustBanTarget(t, "192.0.2.0")
	existing := func(cidr string, until *time.Time) *CrowdSecDecision {
		d := &CrowdSecDecision{IPAddress: host.IP, ExpiresAt: until}
		if cidr != "" {
			d.CIDRRange = &cidr
		}
		return d
	}
	for _, tc := range []struct {
		name     string
		existing *CrowdSecDecision
		target   string
		until    *time.Time
		want     bool
	}{
		{"shorter ban", existing("", in(4*time.Hour)), "192.0.2.0", in(time.Hour), true},
		{"longer ban", existing("", in(4*time.Hour)), "192.0.2.0", in(24 * time.Hour), false},
		{"permanent over a short one", existing("", in(4*time.Hour)), "192.0.2.0", nil, false},
		{"permanent twice", existing("", nil), "192.0.2.0", nil, true},
		{"permanent as the site stores it", existing("", in(876000*time.Hour)), "192.0.2.0", nil, true},
		{"network over an address", existing("", nil), "192.0.2.0/24", nil, false},
		{"address in the banned network", existing("192.0.2.0/24", nil), "192.0.2.0", nil, true},
	} {
		if got := banCoveredBy(tc.existing, mustBanTarget(t, tc.target), tc.until); got != tc.want {
			t.Errorf("%s: covered = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestLatestManualBanEvents(t *testing.T) {
	base := time.Now().Add(-time.Hour)
	at := func(min int) time.Time { return base.Add(time.Duration(min) * time.Minute) }
	ptr := func(v time.Time) *time.Time { return &v }
	events := latestManualBanEvents([]ManualBanRow{
		{AgentID: "a", Target: "192.0.2.1", CreatedAt: at(0), DeletedAt: ptr(at(5))}, // removed on a
		{AgentID: "b", Target: "192.0.2.1", CreatedAt: at(0), Active: true},          // b was offline
		{AgentID: "a", Target: "192.0.2.2", CreatedAt: at(9), Active: true},          // banned again on a
		{AgentID: "b", Target: "192.0.2.2", CreatedAt: at(0), DeletedAt: ptr(at(5))}, // b still has the unban
		{AgentID: "a", Target: "192.0.2.3", CreatedAt: at(0)},                        // ran out
		{AgentID: "a", Target: "nonsense", CreatedAt: at(0), Active: true},
	})
	if e, ok := events["192.0.2.1/32"]; !ok || e.banned {
		t.Errorf("the unban is the newest decision: %+v", e)
	}
	if e, ok := events["192.0.2.2/32"]; !ok || !e.banned {
		t.Errorf("the second ban is the newest decision: %+v", e)
	}
	if len(events) != 2 {
		t.Errorf("a ban that ran out is not a decision, got %d events", len(events))
	}
}

func TestBanTracker(t *testing.T) {
	var tr banTracker
	now := time.Now()
	if tr.overdue("a|1", now, time.Minute) {
		t.Error("first sight is never overdue")
	}
	if tr.overdue("a|1", now.Add(30*time.Second), time.Minute) || !tr.overdue("a|1", now.Add(time.Minute), time.Minute) {
		t.Error("overdue after the pause, not before")
	}
	tr.overdue("b|1", now, time.Minute)
	tr.keepOnly("a|", nil)
	if tr.overdue("a|1", now.Add(time.Hour), time.Minute) {
		t.Error("an address that was seen again starts anew")
	}
	if !tr.overdue("b|1", now.Add(time.Hour), time.Minute) {
		t.Error("other sites are not touched")
	}
}

func TestRemainingBan(t *testing.T) {
	if d, cfg := remainingBan(nil); d != "0" || cfg.expiresAt != nil {
		t.Errorf("permanent: %s %+v", d, cfg)
	}
	until := time.Now().Add(90 * time.Minute)
	d, cfg := remainingBan(&until)
	if parsed, err := time.ParseDuration(d); err != nil || parsed < 89*time.Minute || parsed > 90*time.Minute || cfg.expiresAt != &until {
		t.Errorf("remaining = %s (%v)", d, err)
	}
}

func TestExtractDecision_Network(t *testing.T) {
	d := &CrowdSecDecision{}
	extractDecisionStringFields(d, map[string]interface{}{"ip_address": "198.51.100.0/24"})
	if d.IPAddress.String() != "198.51.100.0" || d.CIDRRange == nil || *d.CIDRRange != "198.51.100.0/24" {
		t.Errorf("network lost: %v %v", d.IPAddress, d.CIDRRange)
	}
}

func TestDedupeDecisions_KeepsTheLongest(t *testing.T) {
	long, short := time.Now().Add(24*time.Hour), time.Now().Add(time.Hour)
	a, b := makeBareDecision("a", "10.0.0.1"), makeBareDecision("a", "10.0.0.1")
	a.ExpiresAt, b.ExpiresAt = &long, &short
	if got := dedupeDecisionsByConflictKey([]*CrowdSecDecision{a, b}); len(got) != 1 || got[0] != a {
		t.Error("the ban that ends last counts")
	}
	b.ExpiresAt = nil
	if got := dedupeDecisionsByConflictKey([]*CrowdSecDecision{a, b}); len(got) != 1 || got[0] != b {
		t.Error("a ban without an end lasts longest")
	}
}
