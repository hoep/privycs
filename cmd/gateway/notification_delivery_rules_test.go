package main

import (
	"testing"
	"time"
)

func TestFlapHolder(t *testing.T) {
	start := time.Now()
	window := 5 * time.Minute
	down, up := CreateAgentDisconnectedEvent("a", "a"), NotificationEvent{Type: EventAgentConnected, SourceID: "a"}

	// Down and up reported, then down for good while flapping.
	f := &flapHolder{}
	f.note("a", down, false, start)
	f.note("a", up, false, start)
	f.note("a", down, true, start)
	if got := f.settled(window, start.Add(time.Minute)); got != nil {
		t.Errorf("still flapping, sent %v", got)
	}
	if got := f.settled(window, start.Add(window)); len(got) != 1 || got[0].Type != EventAgentDisconnected {
		t.Errorf("the final outage was not sent: %v", got)
	}
	if got := f.settled(window, start.Add(2*window)); got != nil {
		t.Errorf("sent twice: %v", got)
	}

	// Back in the reported state: nothing to say.
	f.note("a", up, true, start)
	f.note("a", down, true, start)
	if got := f.settled(window, start.Add(window)); got != nil {
		t.Errorf("unchanged state sent: %v", got)
	}
	// The all-clear of a reported outage is due.
	f.note("a", up, true, start)
	if got := f.settled(window, start.Add(window)); len(got) != 1 || got[0].Type != EventAgentConnected {
		t.Errorf("all-clear missing: %v", got)
	}
	// Nothing was ever reported: no all-clear without an alarm.
	f.note("b", up, true, start)
	if got := f.settled(window, start.Add(window)); got != nil {
		t.Errorf("all-clear without alarm: %v", got)
	}
	f.note("c", down, true, start)
	f.forget("c")
	if got := f.settled(window, start.Add(window)); got != nil {
		t.Errorf("forgotten source sent: %v", got)
	}
}

func TestIsWorseThanSent(t *testing.T) {
	d := &NotificationDispatcher{}
	warning := NotificationEvent{Severity: SeverityWarning}
	critical := NotificationEvent{Severity: SeverityCritical}
	if d.isWorseThanSent("disk", critical) {
		t.Error("nothing was sent yet")
	}
	d.noteSentSeverity("disk", warning)
	if !d.isWorseThanSent("disk", critical) || d.isWorseThanSent("disk", warning) {
		t.Error("only the critical alert is worse than the warning")
	}
	if d.isWorseThanSent("disk", NotificationEvent{Severity: SeverityCritical, Escalated: true}) {
		t.Error("a repetition must not end its own cooldown")
	}
}

func TestDigestPeriod(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	// 2026-12-24 is a Thursday.
	for _, c := range []struct{ frequency, now, from, to string }{
		{"hourly", "2026-12-24 09:30", "2026-12-24 08:00", "2026-12-24 09:00"},
		{"daily", "2026-12-24 09:30", "2026-12-23 08:00", "2026-12-24 08:00"},
		{"daily", "2026-12-24 07:59", "2026-12-22 08:00", "2026-12-23 08:00"},
		{"weekly", "2026-12-24 09:30", "2026-12-14 08:00", "2026-12-21 08:00"},
		{"weekly", "2026-12-21 07:00", "2026-12-07 08:00", "2026-12-14 08:00"},
	} {
		from, to := digestPeriod(c.frequency, at(c.now))
		if !from.Equal(at(c.from)) || !to.Equal(at(c.to)) {
			t.Errorf("%s at %s: %s - %s", c.frequency, c.now, from, to)
		}
	}
	if _, to := digestPeriod("immediate", time.Now()); !to.IsZero() {
		t.Error("immediate has no digest")
	}
}

func TestInDigest(t *testing.T) {
	d := &NotificationDispatcher{}
	daily := UserNotificationPrefs{UserID: "u", EmailFrequency: "daily"}
	warning := NotificationEvent{Type: EventHighCPUUsage, SourceID: "a", Severity: SeverityWarning, NotifyAll: true}
	allClear := NotificationEvent{Type: EventAgentConnected, SourceID: "a", Severity: SeveritySuccess, NotifyAll: true}
	if !d.inDigest(daily, warning) || d.inDigest(UserNotificationPrefs{EmailFrequency: "immediate"}, warning) {
		t.Error("only a digest user waits")
	}
	if d.inDigest(daily, CreateAgentDisconnectedEvent("a", "a")) {
		t.Error("a critical alert must not wait")
	}
	if d.inDigest(daily, NotificationEvent{UserID: "u", Severity: SeverityInfo}) {
		t.Error("a notice about the own account must not wait")
	}
	if !d.inDigest(daily, allClear) {
		t.Error("an all-clear without a sent alarm waits")
	}
	d.noteDelivery(daily, CreateAgentDisconnectedEvent("a", "a"), "email")
	if d.inDigest(daily, allClear) {
		t.Error("the all-clear of a sent alarm must not wait")
	}
}

func TestTestNotificationAnswer(t *testing.T) {
	a := testNotificationAnswer([]channelTestResult{{Channel: "Pushover"}, {Channel: "E-mail", Error: "connection refused"}})
	if a["success"] != false || a["channels_sent"] != 1 || a["error"] != "E-mail: connection refused" {
		t.Errorf("answer %+v", a)
	}
	if a := testNotificationAnswer([]channelTestResult{{Channel: "Pushover"}}); a["success"] != true || a["error"] != nil {
		t.Errorf("answer %+v", a)
	}
}

func TestFailedLogins(t *testing.T) {
	var f failedLogins
	start := time.Now()
	window := 15 * time.Minute
	for i := 0; i < 4; i++ {
		if f.reached("192.0.2.1", 5, window, start.Add(time.Duration(i)*time.Minute)) {
			t.Fatalf("reported after %d", i+1)
		}
	}
	if f.reached("192.0.2.2", 5, window, start.Add(4*time.Minute)) {
		t.Error("another address was counted in")
	}
	if !f.reached("192.0.2.1", 5, window, start.Add(5*time.Minute)) {
		t.Error("the fifth attempt was not reported")
	}
	if f.reached("192.0.2.1", 5, window, start.Add(6*time.Minute)) {
		t.Error("the count did not start over")
	}
	for i := 0; i < 10; i++ {
		if f.reached("192.0.2.3", 2, window, start.Add(time.Duration(i)*window)) {
			t.Error("attempts outside the window were counted")
		}
	}
	if len(f.at) != 1 {
		t.Errorf("%d addresses kept", len(f.at))
	}
}

func TestLoginHistory_Unusual(t *testing.T) {
	country := func(ip string) string {
		return map[string]string{"1.1.1.1": "AT", "1.1.1.2": "AT", "2.2.2.2": "BR"}[ip]
	}
	h := loginHistory{logins: 3, wanted: true, ips: map[string]bool{"1.1.1.1": true},
		devices: map[string]bool{deviceKey("Firefox/140.0 (X11; Linux)"): true}}
	known := "Firefox/152.3 (X11; Linux)"
	for _, c := range []struct {
		name, ip, agent, want string
	}{
		{"browser update", "1.1.1.1", known, ""},
		{"other address in the country", "1.1.1.2", known, ""},
		{"other country", "2.2.2.2", known, "country"},
		{"address without location", "10.0.0.1", known, ""},
		{"other device", "1.1.1.1", "curl/8", "device"},
		{"passkey login without user agent", "1.1.1.1", "", ""},
	} {
		if got := h.unusual(authEvent{ip: c.ip, userAgent: c.agent}, country); got != c.want {
			t.Errorf("%s: %q", c.name, got)
		}
	}
	if (loginHistory{wanted: true}).unusual(authEvent{ip: "2.2.2.2", userAgent: "x"}, country) != "" {
		t.Error("the first login has nothing to compare with")
	}
	h.wanted = false
	if h.unusual(authEvent{ip: "2.2.2.2", userAgent: "x"}, country) != "" {
		t.Error("the user does not want login notifications")
	}
}
