package main

// Coverage tests for suricata_autoban_service.go (batch P2).
//
// isSuricataEngineEvent and ShouldTriggerAutoBan are pure decision functions
// tested directly. ProcessAlert and TriggerCrowdSecBan are exercised only on
// the branches that return BEFORE any CrowdSec ban command is dispatched to
// an agent (invalid input / DB error paths), using a sqlmock DB with no
// expectations registered so the first repository call fails deterministically.

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func p2suriautoservAlert(sig string, sid int, severity, category string) *SuricataAlertEvent {
	return &SuricataAlertEvent{
		AlertID:     "11111111-1111-1111-1111-111111111111",
		AgentID:     "22222222-2222-2222-2222-222222222222",
		SrcIP:       "203.0.113.5",
		DestIP:      "198.51.100.9",
		Proto:       "TCP",
		Signature:   sig,
		SignatureID: sid,
		Category:    category,
		Severity:    severity,
		Action:      "alert",
	}
}

func p2suriautoservConfig(enabled bool) *SuricataConfig {
	return &SuricataConfig{
		AutoBanEnabled:    enabled,
		AutoBanCritical:   true,
		AutoBanHigh:       true,
		AutoBanMedium:     true,
		AutoBanLow:        true,
		AutoBanCategories: `[]`,
	}
}

func TestP2SuriAutoServIsSuricataEngineEvent(t *testing.T) {
	cases := []struct {
		name string
		sid  int
		sig  string
		want bool
	}{
		{"in reserved SID range", 2210008, "some anomaly", true},
		{"lower bound", 2200000, "x", true},
		{"upper bound", 2299999, "x", true},
		{"SURICATA prefix fallback", 1000001, "SURICATA STREAM excessive retransmissions", true},
		{"real ET signature", 2403320, "ET CINS Active Threat Intelligence Poor Reputation IP", false},
		{"just below range", 2199999, "x", false},
		{"just above range", 2300000, "x", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			alert := p2suriautoservAlert(c.sig, c.sid, "high", "Policy Violation")
			got := isSuricataEngineEvent(alert)
			if got != c.want {
				t.Errorf("isSuricataEngineEvent(sid=%d, sig=%q) = %v, want %v", c.sid, c.sig, got, c.want)
			}
		})
	}
}

func TestP2SuriAutoServShouldTriggerAutoBan_DisabledGlobally(t *testing.T) {
	svc := &SuricataAutoBanService{}
	alert := p2suriautoservAlert("ET Test", 2403320, "high", "Exploit")
	config := p2suriautoservConfig(false)

	shouldBan, reason := svc.ShouldTriggerAutoBan(alert, config)
	if shouldBan {
		t.Errorf("expected shouldBan=false when auto_ban_enabled is false, reason=%q", reason)
	}
}

func TestP2SuriAutoServShouldTriggerAutoBan_EngineEventSuppressed(t *testing.T) {
	svc := &SuricataAutoBanService{}
	alert := p2suriautoservAlert("engine anomaly", 2210044, "high", "Policy Violation")
	config := p2suriautoservConfig(true)

	shouldBan, reason := svc.ShouldTriggerAutoBan(alert, config)
	if shouldBan {
		t.Errorf("expected shouldBan=false for Suricata engine event, reason=%q", reason)
	}
}

func TestP2SuriAutoServShouldTriggerAutoBan_UnknownSeverity(t *testing.T) {
	svc := &SuricataAutoBanService{}
	alert := p2suriautoservAlert("ET Test", 2403320, "bogus", "Exploit")
	config := p2suriautoservConfig(true)

	shouldBan, _ := svc.ShouldTriggerAutoBan(alert, config)
	if shouldBan {
		t.Error("expected shouldBan=false for unknown severity level")
	}
}

func TestP2SuriAutoServShouldTriggerAutoBan_SeverityDisabled(t *testing.T) {
	svc := &SuricataAutoBanService{}
	alert := p2suriautoservAlert("ET Test", 2403320, "high", "Exploit")
	config := p2suriautoservConfig(true)
	config.AutoBanHigh = false

	shouldBan, _ := svc.ShouldTriggerAutoBan(alert, config)
	if shouldBan {
		t.Error("expected shouldBan=false when severity-specific flag is disabled")
	}
}

func TestP2SuriAutoServShouldTriggerAutoBan_EmptyCategoriesAllowsAll(t *testing.T) {
	svc := &SuricataAutoBanService{}
	alert := p2suriautoservAlert("ET Test", 2403320, "high", "Exploit")
	config := p2suriautoservConfig(true)
	config.AutoBanCategories = `[]`

	shouldBan, reason := svc.ShouldTriggerAutoBan(alert, config)
	if !shouldBan {
		t.Errorf("expected shouldBan=true when auto_ban_categories is empty, reason=%q", reason)
	}
}

func TestP2SuriAutoServShouldTriggerAutoBan_CategoryFilterMatch(t *testing.T) {
	svc := &SuricataAutoBanService{}
	alert := p2suriautoservAlert("ET Test", 2403320, "high", "Exploit")
	config := p2suriautoservConfig(true)
	config.AutoBanCategories = `["Exploit","Malware"]`

	shouldBan, reason := svc.ShouldTriggerAutoBan(alert, config)
	if !shouldBan {
		t.Errorf("expected shouldBan=true when category matches filter, reason=%q", reason)
	}
}

func TestP2SuriAutoServShouldTriggerAutoBan_CategoryFilterNoMatch(t *testing.T) {
	svc := &SuricataAutoBanService{}
	alert := p2suriautoservAlert("ET Test", 2403320, "high", "Policy Violation")
	config := p2suriautoservConfig(true)
	config.AutoBanCategories = `["Exploit","Malware"]`

	shouldBan, _ := svc.ShouldTriggerAutoBan(alert, config)
	if shouldBan {
		t.Error("expected shouldBan=false when category does not match filter")
	}
}

func TestP2SuriAutoServShouldTriggerAutoBan_InvalidCategoriesJSON(t *testing.T) {
	svc := &SuricataAutoBanService{}
	alert := p2suriautoservAlert("ET Test", 2403320, "high", "Exploit")
	config := p2suriautoservConfig(true)
	config.AutoBanCategories = `not-json`

	shouldBan, reason := svc.ShouldTriggerAutoBan(alert, config)
	if shouldBan {
		t.Errorf("expected shouldBan=false for invalid JSON categories, reason=%q", reason)
	}
}

func TestP2SuriAutoServTriggerCrowdSecBan_InvalidIP(t *testing.T) {
	svc := &SuricataAutoBanService{}
	alert := p2suriautoservAlert("ET Test", 2403320, "high", "Exploit")
	alert.SrcIP = "not-an-ip"

	_, err := svc.TriggerCrowdSecBan(context.Background(), alert, "24h")
	if err == nil {
		t.Fatal("expected error for invalid source IP")
	}
}

func TestP2SuriAutoServTriggerCrowdSecBan_InvalidDuration(t *testing.T) {
	svc := &SuricataAutoBanService{}
	alert := p2suriautoservAlert("ET Test", 2403320, "high", "Exploit")

	_, err := svc.TriggerCrowdSecBan(context.Background(), alert, "not-a-duration")
	if err == nil {
		t.Fatal("expected error for invalid ban duration")
	}
}

func TestP2SuriAutoServTriggerCrowdSecBan_DBErrorPropagates(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	crowdsecRepo := NewCrowdSecRepository(func() *sql.DB { return db })
	svc := NewSuricataAutoBanService(func() *sql.DB { return db }, crowdsecRepo, nil, nil)

	alert := p2suriautoservAlert("ET Test", 2403320, "high", "Exploit")

	// No expectations registered on the mock -> CreateDecision's INSERT
	// fails, so TriggerCrowdSecBan must surface that error before it ever
	// reaches gateway.SendCommandToAgent.
	_, err = svc.TriggerCrowdSecBan(context.Background(), alert, "24h")
	if err == nil {
		t.Fatal("expected error when crowdsec decision insert fails")
	}
}

func TestP2SuriAutoServProcessAlert_ConfigLoadErrorPropagates(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	svc := NewSuricataAutoBanService(func() *sql.DB { return db }, nil, nil, nil)
	alert := p2suriautoservAlert("ET Test", 2403320, "high", "Exploit")

	// No expectations registered -> GetSuricataConfig's query fails, so
	// ProcessAlert must return an error before any ban-decision logic runs.
	err = svc.ProcessAlert(context.Background(), alert)
	if err == nil {
		t.Fatal("expected error when suricata config load fails")
	}
}
