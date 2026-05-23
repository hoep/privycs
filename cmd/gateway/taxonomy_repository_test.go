package main

// Tests for taxonomy_repository.go: threat-taxonomy lookup + 3 classifier
// methods (Suricata / CrowdSec / Blocklist). Each classifier follows the
// same pattern: SELECT ... JOIN ... WHERE x = $1 -> map row or fall back to
// a hardcoded default classification on sql.ErrNoRows.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newTaxonomyRepoForTest(t *testing.T) (*TaxonomyRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewTaxonomyRepository(func() *sql.DB { return db }), mock
}

// ============================================================================
// GetAllDomains
// ============================================================================

func TestTaxonomyRepo_GetAllDomains_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`SELECT DISTINCT\s+t.threat_domain.*FROM unified_threat_taxonomy t\s+WHERE t.is_active = TRUE\s+GROUP BY`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"threat_domain", "description", "icon",
			"category_count", "alert_count", "decision_count", "highest_severity",
		}).
			AddRow("RECON", "reconnaissance attacks", "search", 3, 100, 50, "critical").
			AddRow("POLICY & REPUTATION", "policy violations", "shield", 5, 200, 150, "medium"))
	got, err := r.GetAllDomains(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].Domain != "RECON" || got[0].HighestSeverity != "critical" {
		t.Errorf("row0 = %+v", got[0])
	}
	if got[1].CategoryCount != 5 {
		t.Errorf("row1 CategoryCount = %d", got[1].CategoryCount)
	}
}

func TestTaxonomyRepo_GetAllDomains_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAllDomains(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestTaxonomyRepo_GetAllDomains_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).
		WillReturnRows(sqlmock.NewRows([]string{"threat_domain"}).AddRow("RECON"))
	if _, err := r.GetAllDomains(context.Background(), "a"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetDomainStatistics
// ============================================================================

func TestTaxonomyRepo_GetDomainStatistics_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy\s+WHERE is_active = TRUE AND threat_domain = \$2`).
		WithArgs("agent-1", "RECON").
		WillReturnRows(sqlmock.NewRows([]string{
			"threat_domain", "description", "icon",
			"category_count", "alert_count", "decision_count", "highest_severity",
		}).AddRow("RECON", "desc", "search", 3, 50, 20, "high"))
	got, err := r.GetDomainStatistics(context.Background(), "agent-1", "RECON")
	if err != nil {
		t.Fatal(err)
	}
	if got.Domain != "RECON" || got.AlertCount != 50 {
		t.Errorf("got = %+v", got)
	}
}

func TestTaxonomyRepo_GetDomainStatistics_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).WillReturnError(sql.ErrNoRows)
	_, err := r.GetDomainStatistics(context.Background(), "a", "MISSING")
	if err == nil {
		t.Fatal("expected not-found")
	}
}

func TestTaxonomyRepo_GetDomainStatistics_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).WillReturnError(errors.New("boom"))
	if _, err := r.GetDomainStatistics(context.Background(), "a", "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetCategoriesByDomain
// ============================================================================

func TestTaxonomyRepo_GetCategoriesByDomain_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM unified_threat_taxonomy\s+WHERE threat_domain = \$1 AND is_active = TRUE`).
		WithArgs("RECON").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "threat_domain", "category_id", "category_name", "category_description",
			"severity", "priority", "mitre_tactic_id", "mitre_tactic_name", "mitre_technique_id",
			"is_active", "created_at",
		}).
			AddRow(1, "RECON", "RECON-001", "Port Scan", "Active port scanning",
				"medium", 3, "TA0043", "Reconnaissance", "T1595",
										true, now).
			AddRow(2, "RECON", "RECON-002", "Service Enum", nil, // NULL description
				"low", 4, nil, nil, nil, // NULL MITRE fields
				true, now))
	got, err := r.GetCategoriesByDomain(context.Background(), "RECON")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	// Row 0: all NullString fields populated.
	if got[0].Description != "Active port scanning" {
		t.Errorf("row0 Description = %q", got[0].Description)
	}
	if got[0].MitreTacticID != "TA0043" {
		t.Errorf("row0 MitreTacticID = %q", got[0].MitreTacticID)
	}
	// Row 1: NULL fields scanned cleanly into empty strings.
	if got[1].Description != "" || got[1].MitreTacticID != "" {
		t.Errorf("row1 should have empty NULL fields, got: %+v", got[1])
	}
}

func TestTaxonomyRepo_GetCategoriesByDomain_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).WillReturnError(errors.New("boom"))
	if _, err := r.GetCategoriesByDomain(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestTaxonomyRepo_GetCategoriesByDomain_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.GetCategoriesByDomain(context.Background(), "x"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ClassifySuricataAlert
// ============================================================================

func TestTaxonomyRepo_ClassifySuricataAlert_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_taxonomy_mapping m\s+JOIN unified_threat_taxonomy.*WHERE m.suricata_classtype = \$1`).
		WithArgs("trojan-activity").
		WillReturnRows(sqlmock.NewRows([]string{
			"threat_domain", "category_id", "category_name",
			"subcategory_id", "subcategory_name", "severity", "priority",
			"mitre_tactic_id", "confidence_score",
		}).AddRow("MALWARE", "MAL-001", "Trojan",
			"MAL-001-1", "Backdoor", "critical", 1,
			"TA0011", 0.95))
	got, err := r.ClassifySuricataAlert(context.Background(), "trojan-activity")
	if err != nil {
		t.Fatal(err)
	}
	if got.ThreatDomain != "MALWARE" || got.CategoryID != "MAL-001" {
		t.Errorf("got = %+v", got)
	}
	if got.Confidence != 0.95 {
		t.Errorf("Confidence = %f", got.Confidence)
	}
	if got.MappingSource != "suricata" {
		t.Errorf("MappingSource = %q", got.MappingSource)
	}
}

func TestTaxonomyRepo_ClassifySuricataAlert_DefaultOnNoRows(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_taxonomy_mapping`).WillReturnError(sql.ErrNoRows)
	got, err := r.ClassifySuricataAlert(context.Background(), "unknown-classtype")
	if err != nil {
		t.Fatal(err)
	}
	// Default fallback: POLICY & REPUTATION / POLICY-003 / "Suspicious Traffic" / medium / 3 / 0.5
	if got.ThreatDomain != "POLICY & REPUTATION" || got.CategoryID != "POLICY-003" {
		t.Errorf("default not applied: %+v", got)
	}
	if got.MappingSource != "suricata_default" {
		t.Errorf("MappingSource = %q (default tag)", got.MappingSource)
	}
}

func TestTaxonomyRepo_ClassifySuricataAlert_EmptyClasstype(t *testing.T) {
	t.Parallel()
	r, _ := newTaxonomyRepoForTest(t)
	_, err := r.ClassifySuricataAlert(context.Background(), "")
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestTaxonomyRepo_ClassifySuricataAlert_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM suricata_taxonomy_mapping`).WillReturnError(errors.New("boom"))
	if _, err := r.ClassifySuricataAlert(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// ClassifyCrowdSecDecision -- bumping 75%% -> 100%% by hitting the empty-scenario
// validation branch and the non-ErrNoRows DB error branch
// ============================================================================

func TestTaxonomyRepo_ClassifyCrowdSecDecision_EmptyScenario(t *testing.T) {
	t.Parallel()
	r, _ := newTaxonomyRepoForTest(t)
	_, err := r.ClassifyCrowdSecDecision(context.Background(), "")
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestTaxonomyRepo_ClassifyCrowdSecDecision_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_taxonomy_mapping`).WillReturnError(errors.New("boom"))
	if _, err := r.ClassifyCrowdSecDecision(context.Background(), "ssh-bf"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// ClassifyBlocklistIP -- both with-blocklist and without-blocklist branches
// ============================================================================

func TestTaxonomyRepo_ClassifyBlocklistIP_HappyWithBlocklist(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM blocklist_taxonomy_mapping.*WHERE m.provider_name = \$1.*AND m.blocklist_name = \$2`).
		WithArgs("spamhaus", "drop").
		WillReturnRows(sqlmock.NewRows([]string{
			"threat_domain", "category_id", "category_name",
			"severity", "priority", "mitre_tactic_id", "confidence_score",
		}).AddRow("POLICY & REPUTATION", "POLICY-001", "Known Malicious IP",
			"high", 2, "TA0001", 0.99))
	got, err := r.ClassifyBlocklistIP(context.Background(), "spamhaus", "drop")
	if err != nil {
		t.Fatal(err)
	}
	if got.ThreatDomain != "POLICY & REPUTATION" || got.Confidence != 0.99 {
		t.Errorf("got = %+v", got)
	}
}

func TestTaxonomyRepo_ClassifyBlocklistIP_HappyWithoutBlocklist(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	// No blocklist arg -> only $1 bind, no AND m.blocklist_name = $2
	// (?s) makes . match newlines; without "AND m.blocklist_name" clause.
	mock.ExpectQuery(`(?s)FROM blocklist_taxonomy_mapping.*WHERE m.provider_name = \$1.*LIMIT 1`).
		WithArgs("spamhaus").
		WillReturnRows(sqlmock.NewRows([]string{
			"threat_domain", "category_id", "category_name",
			"severity", "priority", "mitre_tactic_id", "confidence_score",
		}).AddRow("POLICY & REPUTATION", "POLICY-001", "Known Malicious IP",
			"high", 2, "", 0.80))
	got, err := r.ClassifyBlocklistIP(context.Background(), "spamhaus", "")
	if err != nil {
		t.Fatal(err)
	}
	if got.ThreatDomain != "POLICY & REPUTATION" {
		t.Errorf("got = %+v", got)
	}
}

func TestTaxonomyRepo_ClassifyBlocklistIP_DefaultOnNoRows(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM blocklist_taxonomy_mapping`).WillReturnError(sql.ErrNoRows)
	got, err := r.ClassifyBlocklistIP(context.Background(), "unknown-provider", "")
	if err != nil {
		t.Fatal(err)
	}
	if got.MappingSource != "blocklist_default" || got.Confidence != 0.8 {
		t.Errorf("default not applied: %+v", got)
	}
}

func TestTaxonomyRepo_ClassifyBlocklistIP_EmptyProvider(t *testing.T) {
	t.Parallel()
	r, _ := newTaxonomyRepoForTest(t)
	_, err := r.ClassifyBlocklistIP(context.Background(), "", "")
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestTaxonomyRepo_ClassifyBlocklistIP_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newTaxonomyRepoForTest(t)
	mock.ExpectQuery(`FROM blocklist_taxonomy_mapping`).WillReturnError(errors.New("boom"))
	if _, err := r.ClassifyBlocklistIP(context.Background(), "p", ""); err == nil {
		t.Fatal("expected error")
	}
}
