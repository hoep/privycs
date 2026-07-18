package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestTaxonomyLegacySQL_ListTopCategoriesCombinedRows verifies the union
// aggregation binds (agentID, limit).
func TestTaxonomyLegacySQL_ListTopCategoriesCombinedRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WITH combined_categories AS`).
		WithArgs("agent-1", 168, 10).
		WillReturnRows(sqlmock.NewRows([]string{"threat_category_id", "threat_category_name", "threat_domain", "threat_severity", "total_count"}).
			AddRow("c1", "Malware", "network", "high", 5))

	rows, err := NewTaxonomyLegacySQL(db).ListTopCategoriesCombinedRows(context.Background(), "agent-1", 10, 168)
	if err != nil {
		t.Fatalf("ListTopCategoriesCombinedRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestTaxonomyLegacySQL_ListTopCategoriesCrowdSecRows verifies the CrowdSec
// variant filters on is_active.
func TestTaxonomyLegacySQL_ListTopCategoriesCrowdSecRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM crowdsec_decisions\s+WHERE agent_id = \$1\s+AND is_active = true`).
		WithArgs("agent-1", 168, 10).
		WillReturnRows(sqlmock.NewRows([]string{"threat_category_id", "threat_category_name", "threat_domain", "threat_severity", "count"}).
			AddRow("c1", "Malware", "network", "high", 3))

	rows, err := NewTaxonomyLegacySQL(db).ListTopCategoriesCrowdSecRows(context.Background(), "agent-1", 10, 168)
	if err != nil {
		t.Fatalf("ListTopCategoriesCrowdSecRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestTaxonomyLegacySQL_ListTopCategoriesSuricataRows verifies the Suricata
// variant filters on the parameterised lookback window.
func TestTaxonomyLegacySQL_ListTopCategoriesSuricataRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM suricata_alerts\s+WHERE agent_id = \$1\s+AND threat_category_id IS NOT NULL\s+AND timestamp >= NOW\(\) - make_interval\(hours => \$2\)`).
		WithArgs("agent-1", 168, 10).
		WillReturnRows(sqlmock.NewRows([]string{"threat_category_id", "threat_category_name", "threat_domain", "threat_severity", "count"}).
			AddRow("c1", "Recon", "network", "low", 2))

	rows, err := NewTaxonomyLegacySQL(db).ListTopCategoriesSuricataRows(context.Background(), "agent-1", 10, 168)
	if err != nil {
		t.Fatalf("ListTopCategoriesSuricataRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
