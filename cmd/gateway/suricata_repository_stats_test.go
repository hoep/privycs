package main

// Tests for suricata_repository_stats.go. All 5 funcs were 0%%.
// RecordAutoBan + GetAutoBans hit the suricata_auto_bans table.
// GetTopAttackerIPs + GetTopSignatures are GROUP BY aggregations.
// GetStatistics is a stub that returns hardcoded zero values (production
// TODO) so the test mainly validates the validation gating + zero-value
// initialisation.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// RecordAutoBan
// ============================================================================

func TestSuricataRepo_RecordAutoBan_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	now := time.Now()
	decisionID := 42
	mock.ExpectExec(`INSERT INTO suricata_auto_bans`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	ban := &SuricataAutoBan{
		AlertID: "alert-1", AgentID: "agent-1", IPAddress: "1.2.3.4",
		BanDuration: "1h", Severity: "high",
		Signature: "ET TROJAN", SignatureID: 2010001,
		Category:       "trojan-activity",
		AlertTimestamp: now,
		SrcPort:        12345, DestIP: "5.6.7.8", DestPort: 80,
		Protocol: "TCP", Payload: "<payload>",
		BanTimestamp: now, CrowdSecDecisionID: &decisionID,
	}
	if err := r.RecordAutoBan(context.Background(), ban); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_RecordAutoBan_MissingAlertID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if err := r.RecordAutoBan(context.Background(), &SuricataAutoBan{AgentID: "a", IPAddress: "1.1.1.1"}); err == nil {
		t.Fatal("expected 'alert_id is required' error")
	}
}

func TestSuricataRepo_RecordAutoBan_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if err := r.RecordAutoBan(context.Background(), &SuricataAutoBan{AlertID: "a", IPAddress: "1.1.1.1"}); err == nil {
		t.Fatal("expected 'agent_id is required' error")
	}
}

func TestSuricataRepo_RecordAutoBan_MissingIPAddress(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if err := r.RecordAutoBan(context.Background(), &SuricataAutoBan{AlertID: "a", AgentID: "g"}); err == nil {
		t.Fatal("expected 'ip_address is required' error")
	}
}

func TestSuricataRepo_RecordAutoBan_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectExec(`INSERT INTO suricata_auto_bans`).
		WillReturnError(errors.New("constraint violation"))
	ban := &SuricataAutoBan{AlertID: "a", AgentID: "g", IPAddress: "1.1.1.1"}
	if err := r.RecordAutoBan(context.Background(), ban); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetAutoBans
// ============================================================================

var suricataAutoBanCols = []string{
	"id", "alert_id", "agent_id", "ip_address", "ban_duration", "severity",
	"signature", "signature_id", "category", "alert_timestamp",
	"src_port", "dest_ip", "dest_port", "protocol", "payload",
	"ban_timestamp", "crowdsec_decision_id",
}

func TestSuricataRepo_GetAutoBans_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	decisionID := 42
	mock.ExpectQuery(`FROM suricata_auto_bans\s+WHERE agent_id = \$1\s+ORDER BY ban_timestamp DESC\s+LIMIT \$2`).
		WithArgs("agent-1", 50).
		WillReturnRows(sqlmock.NewRows(suricataAutoBanCols).AddRow(
			1, "alert-1", "agent-1", "1.2.3.4", "1h", "high",
			"ET TROJAN", 2010001, "trojan-activity", now,
			12345, "5.6.7.8", 80, "TCP", "<payload>",
			now, &decisionID,
		))
	got, err := r.GetAutoBans(context.Background(), "agent-1", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].AlertID != "alert-1" {
		t.Errorf("got = %+v", got)
	}
}

func TestSuricataRepo_GetAutoBans_DefaultLimit(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	// limit <= 0 -> defaults to 100.
	mock.ExpectQuery(`LIMIT \$2`).
		WithArgs("agent-1", 100).
		WillReturnRows(sqlmock.NewRows(suricataAutoBanCols))
	if _, err := r.GetAutoBans(context.Background(), "agent-1", 0); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_GetAutoBans_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if _, err := r.GetAutoBans(context.Background(), "", 10); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestSuricataRepo_GetAutoBans_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_auto_bans`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAutoBans(context.Background(), "agent-1", 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataRepo_GetAutoBans_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_auto_bans`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.GetAutoBans(context.Background(), "agent-1", 10); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetStatistics -- production is a TODO stub that returns zero values
// without ever firing a DB query. Tests validate the validation gating +
// the zero-value initialisation contract.
// ============================================================================

func TestSuricataRepo_GetStatistics_StubReturnsZero(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	// No mock expectation -- production doesn't fire any query (TODO stub).
	stats, err := r.GetStatistics(context.Background(), "agent-1", "24h")
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalAlerts != 0 {
		t.Errorf("stub should return 0 alerts, got %d", stats.TotalAlerts)
	}
	if stats.AlertsBySeverity == nil {
		t.Error("AlertsBySeverity must be initialised to empty map")
	}
	if stats.AlertsByCategory == nil {
		t.Error("AlertsByCategory must be initialised to empty map")
	}
	if stats.TopAttackerIPs == nil {
		t.Error("TopAttackerIPs must be initialised to empty slice")
	}
	if stats.TopSignatures == nil {
		t.Error("TopSignatures must be initialised to empty slice")
	}
}

func TestSuricataRepo_GetStatistics_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if _, err := r.GetStatistics(context.Background(), "", "24h"); err == nil {
		t.Fatal("expected 'agent_id is required' error")
	}
}

func TestSuricataRepo_GetStatistics_EmptyTimeRangeDefaults(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	// Empty timeRange -> defaults to "24h" internally. No DB query fires
	// (TODO stub) so just verify no error.
	if _, err := r.GetStatistics(context.Background(), "agent-1", ""); err != nil {
		t.Fatal(err)
	}
}

// ============================================================================
// GetTopAttackerIPs
// ============================================================================

func TestSuricataRepo_GetTopAttackerIPs_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`src_ip::text as ip_address.*FROM suricata_alerts\s+WHERE agent_id = \$1`).
		WithArgs("agent-1", "1h", 5).
		WillReturnRows(sqlmock.NewRows([]string{"ip_address", "count"}).
			AddRow("1.2.3.4", 100).
			AddRow("5.6.7.8", 50))
	got, err := r.GetTopAttackerIPs(context.Background(), "agent-1", "1h", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].IP != "1.2.3.4" || got[0].Count != 100 {
		t.Errorf("got = %+v", got)
	}
}

func TestSuricataRepo_GetTopAttackerIPs_DefaultsAppliedOnZero(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	// Empty timeRange -> "24h"; limit <= 0 -> 10.
	mock.ExpectQuery(`FROM suricata_alerts`).
		WithArgs("agent-1", "24h", 10).
		WillReturnRows(sqlmock.NewRows([]string{"ip_address", "count"}))
	if _, err := r.GetTopAttackerIPs(context.Background(), "agent-1", "", 0); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_GetTopAttackerIPs_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if _, err := r.GetTopAttackerIPs(context.Background(), "", "24h", 10); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestSuricataRepo_GetTopAttackerIPs_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_alerts`).WillReturnError(errors.New("boom"))
	if _, err := r.GetTopAttackerIPs(context.Background(), "a", "24h", 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataRepo_GetTopAttackerIPs_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_alerts`).
		WillReturnRows(sqlmock.NewRows([]string{"ip_address"}).AddRow("x"))
	if _, err := r.GetTopAttackerIPs(context.Background(), "a", "24h", 10); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetTopSignatures
// ============================================================================

func TestSuricataRepo_GetTopSignatures_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`signature_id,\s+signature,\s+COUNT\(\*\).*GROUP BY signature_id, signature`).
		WithArgs("agent-1", "7d", 3).
		WillReturnRows(sqlmock.NewRows([]string{"signature_id", "signature", "count"}).
			AddRow(2010001, "ET TROJAN", 75).
			AddRow(2010002, "ET SCAN", 25))
	got, err := r.GetTopSignatures(context.Background(), "agent-1", "7d", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].SignatureID != 2010001 {
		t.Errorf("got = %+v", got)
	}
}

func TestSuricataRepo_GetTopSignatures_DefaultsAppliedOnZero(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_alerts`).
		WithArgs("agent-1", "24h", 10).
		WillReturnRows(sqlmock.NewRows([]string{"signature_id", "signature", "count"}))
	if _, err := r.GetTopSignatures(context.Background(), "agent-1", "", 0); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_GetTopSignatures_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if _, err := r.GetTopSignatures(context.Background(), "", "24h", 10); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestSuricataRepo_GetTopSignatures_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_alerts`).WillReturnError(errors.New("boom"))
	if _, err := r.GetTopSignatures(context.Background(), "a", "24h", 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataRepo_GetTopSignatures_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_alerts`).
		WillReturnRows(sqlmock.NewRows([]string{"signature_id"}).AddRow(1))
	if _, err := r.GetTopSignatures(context.Background(), "a", "24h", 10); err == nil {
		t.Fatal("expected scan error")
	}
}
