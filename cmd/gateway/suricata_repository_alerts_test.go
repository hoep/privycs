package main

// Addendum to suricata_repository_sqlmock_test.go covering the 3 alert
// methods that were skipped: RecordAlert, GetAlerts, GetAlertStatistics.
//
// RecordAlert is the trickiest because it conditionally calls
// TaxonomyRepository.ClassifySuricataAlert when alert.Category != "".
// Tests with Category="" skip that path entirely (no taxonomy mock
// needed); tests with non-empty Category queue an extra taxonomy
// SELECT expectation.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// RecordAlert
// ============================================================================

func TestSuricataRepo_RecordAlert_Happy_NoCategoryNoTaxonomy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	// Category empty -> taxonomy branch skipped entirely. Just the INSERT.
	mock.ExpectExec(`INSERT INTO suricata_alerts.*ON CONFLICT \(alert_id\) DO NOTHING`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	alert := &SuricataAlert{
		AlertID: "alert-1", AgentID: "agent-1",
		Timestamp: time.Now(),
		EventType: "alert", Severity: "high",
		Category: "", // -> skip taxonomy
	}
	if err := r.RecordAlert(context.Background(), alert); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_RecordAlert_Happy_WithTaxonomy(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	// Category set -> taxonomy lookup fires first.
	// Return a happy mapping row so all the threatDomain/threatCategoryID/
	// etc. NullString fields get populated and threaded into the INSERT.
	mock.ExpectQuery(`FROM suricata_taxonomy_mapping m\s+JOIN unified_threat_taxonomy.*WHERE m.suricata_classtype = \$1`).
		WithArgs("trojan-activity").
		WillReturnRows(sqlmock.NewRows([]string{
			"threat_domain", "category_id", "category_name",
			"subcategory_id", "subcategory_name", "severity", "priority",
			"mitre_tactic_id", "confidence_score",
		}).AddRow("MALWARE", "MAL-001", "Trojan",
			"MAL-001-1", "Backdoor", "critical", 1,
			"TA0011", 0.95))
	// INSERT follows
	mock.ExpectExec(`INSERT INTO suricata_alerts`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	alert := &SuricataAlert{
		AlertID: "alert-2", AgentID: "agent-1",
		Timestamp: time.Now(), Category: "trojan-activity",
	}
	if err := r.RecordAlert(context.Background(), alert); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_RecordAlert_TaxonomyFailsButInsertStillRuns(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	// Production code: taxonomy errors are silently swallowed; the alert is
	// still inserted (just without the unified-threat fields populated).
	// Verifies that path stays correct -- a classifier outage must not
	// drop security telemetry.
	mock.ExpectQuery(`FROM suricata_taxonomy_mapping`).
		WillReturnError(errors.New("taxonomy down"))
	mock.ExpectExec(`INSERT INTO suricata_alerts`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	alert := &SuricataAlert{
		AlertID: "alert-3", AgentID: "agent-1",
		Timestamp: time.Now(), Category: "some-category",
	}
	if err := r.RecordAlert(context.Background(), alert); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_RecordAlert_Happy_WithJSONMetadata(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectExec(`INSERT INTO suricata_alerts`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	alert := &SuricataAlert{
		AlertID: "a", AgentID: "g",
		Timestamp: time.Now(),
		Metadata:  `{"flow":"tcp","tag":"prod"}`,
	}
	if err := r.RecordAlert(context.Background(), alert); err != nil {
		t.Fatal(err)
	}
}

func TestSuricataRepo_RecordAlert_InvalidJSONMetadata(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	// Bad JSON -> validated before INSERT, error returned BEFORE any DB call.
	alert := &SuricataAlert{
		AlertID: "a", AgentID: "g",
		Metadata: `{"unclosed":`,
	}
	if err := r.RecordAlert(context.Background(), alert); err == nil {
		t.Fatal("expected JSON validation error before INSERT")
	}
}

func TestSuricataRepo_RecordAlert_MissingAlertID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if err := r.RecordAlert(context.Background(), &SuricataAlert{AgentID: "g"}); err == nil {
		t.Fatal("expected 'alert_id is required' error")
	}
}

func TestSuricataRepo_RecordAlert_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if err := r.RecordAlert(context.Background(), &SuricataAlert{AlertID: "a"}); err == nil {
		t.Fatal("expected 'agent_id is required' error")
	}
}

func TestSuricataRepo_RecordAlert_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectExec(`INSERT INTO suricata_alerts`).
		WillReturnError(errors.New("constraint violation"))
	alert := &SuricataAlert{AlertID: "a", AgentID: "g", Timestamp: time.Now()}
	if err := r.RecordAlert(context.Background(), alert); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetAlerts
// ============================================================================

// 39-column SELECT used by GetAlerts -> rows.Scan().
var suricataAlertCols = []string{
	"id", "alert_id", "agent_id", "timestamp", "flow_id", "in_iface", "event_type",
	"src_ip", "src_port", "dest_ip", "dest_port", "proto",
	"signature", "signature_id", "gid", "rev", "category", "severity", "action",
	"http_hostname", "http_url", "http_method", "http_user_agent", "http_status",
	"payload_printable", "auto_ban_triggered", "crowdsec_decision_id",
	"metadata", "created_at",
	"threat_domain", "threat_category_id", "threat_category_name",
	"threat_subcategory_id", "threat_subcategory_name",
	"threat_severity", "threat_priority", "mitre_tactic_id",
	"classification_confidence", "classified_at",
}

func suricataAlertRow() *sqlmock.Rows {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	decisionID := 42
	threatDomain := "MALWARE"
	threatCategoryID := "MAL-001"
	threatCategoryName := "Trojan"
	threatSubID := "MAL-001-1"
	threatSubName := "Backdoor"
	threatSev := "critical"
	threatPrio := 1
	mitreID := "TA0011"
	confidence := 0.95
	return sqlmock.NewRows(suricataAlertCols).AddRow(
		1, "alert-1", "agent-1", now, int64(123456), "eth0", "alert",
		"1.2.3.4", 12345, "5.6.7.8", 80, "TCP",
		"ET TROJAN Bot", 2010001, 1, 1, "trojan-activity", "high", "alert",
		"example.com", "/path", "GET", "Mozilla/5.0", 200,
		"<payload>", true, &decisionID,
		`{"flow":"tcp"}`, now,
		&threatDomain, &threatCategoryID, &threatCategoryName,
		&threatSubID, &threatSubName,
		&threatSev, &threatPrio, &mitreID,
		&confidence, &now,
	)
}

func TestSuricataRepo_GetAlerts_NoFilters(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_alerts\s+WHERE agent_id = \$1\s+ORDER BY timestamp DESC$`).
		WithArgs("agent-1").
		WillReturnRows(suricataAlertRow())
	got, err := r.GetAlerts(context.Background(), "agent-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].AlertID != "alert-1" {
		t.Errorf("got = %+v", got)
	}
	// Verify nullable taxonomy fields are populated when supplied non-nil.
	if got[0].ThreatDomain == nil || *got[0].ThreatDomain != "MALWARE" {
		t.Errorf("ThreatDomain = %v", got[0].ThreatDomain)
	}
}

func TestSuricataRepo_GetAlerts_AllFilters(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	// TimeRange interpolated into INTERVAL (no $-param), Severity + Category
	// take $2/$3, Limit $4, Offset $5.
	mock.ExpectQuery(`AND timestamp >= NOW\(\) - INTERVAL '24h'.*AND severity = \$2.*AND category = \$3.*ORDER BY timestamp DESC LIMIT \$4 OFFSET \$5`).
		WithArgs("agent-1", "high", "trojan-activity", 100, 50).
		WillReturnRows(sqlmock.NewRows(suricataAlertCols))
	filters := &AlertFilters{
		TimeRange: "24h", Severity: "high", Category: "trojan-activity",
		Limit: 100, Offset: 50,
	}
	got, err := r.GetAlerts(context.Background(), "agent-1", filters)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Error("expected non-nil empty slice")
	}
}

func TestSuricataRepo_GetAlerts_LimitOnlyNoOffset(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	// Limit > 0 + Offset == 0 -> LIMIT clause appears but no OFFSET clause.
	mock.ExpectQuery(`ORDER BY timestamp DESC LIMIT \$2$`).
		WithArgs("agent-1", 50).
		WillReturnRows(sqlmock.NewRows(suricataAlertCols))
	got, err := r.GetAlerts(context.Background(), "agent-1", &AlertFilters{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Error("expected non-nil empty slice")
	}
}

func TestSuricataRepo_GetAlerts_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if _, err := r.GetAlerts(context.Background(), "", nil); err == nil {
		t.Fatal("expected 'agent_id is required' error")
	}
}

func TestSuricataRepo_GetAlerts_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_alerts`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAlerts(context.Background(), "agent-1", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestSuricataRepo_GetAlerts_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_alerts`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.GetAlerts(context.Background(), "agent-1", nil); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetAlertStatistics
// ============================================================================

func TestSuricataRepo_GetAlertStatistics_NoFilters(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`COUNT\(\*\) as total_count,\s+COUNT\(\*\) FILTER \(WHERE severity = 'critical'\).*FROM suricata_alerts\s+WHERE agent_id = \$1$`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"total", "critical", "high", "medium", "low"}).
			AddRow(100, 5, 20, 50, 25))
	stats, err := r.GetAlertStatistics(context.Background(), "agent-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalCount != 100 || stats.CriticalCount != 5 || stats.LowCount != 25 {
		t.Errorf("stats = %+v", stats)
	}
	if stats.AgentID != "agent-1" {
		t.Errorf("AgentID = %q", stats.AgentID)
	}
}

func TestSuricataRepo_GetAlertStatistics_WithTimeRange(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_alerts.*INTERVAL '7d'`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"total", "critical", "high", "medium", "low"}).
			AddRow(10, 0, 2, 5, 3))
	stats, err := r.GetAlertStatistics(context.Background(), "agent-1", &AlertFilters{TimeRange: "7d"})
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalCount != 10 {
		t.Errorf("TotalCount = %d", stats.TotalCount)
	}
}

func TestSuricataRepo_GetAlertStatistics_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSuricataRepoForTest(t)
	if _, err := r.GetAlertStatistics(context.Background(), "", nil); err == nil {
		t.Fatal("expected 'agent_id is required' error")
	}
}

func TestSuricataRepo_GetAlertStatistics_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSuricataRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_alerts`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAlertStatistics(context.Background(), "agent-1", nil); err == nil {
		t.Fatal("expected error")
	}
}
