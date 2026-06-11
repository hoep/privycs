package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSiteToSiteSQL_InsertLink verifies the tracking-row insert returns
// the generated id from RETURNING.
func TestSiteToSiteSQL_InsertLink(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO site_to_site_links`).
		WithArgs("link1", "agentA", "10.0.1.0/24", "", "agentB", "10.0.2.0/24", "", "a").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("42"))

	id, err := NewSiteToSiteSQL(db).InsertLink(context.Background(),
		"link1", "agentA", "10.0.1.0/24", "", "agentB", "10.0.2.0/24", "", "a")
	if err != nil {
		t.Fatalf("InsertLink: %v", err)
	}
	if id != "42" {
		t.Errorf("got id %q, want 42", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSiteToSiteSQL_UpdateLinkStatus verifies the status/error write.
func TestSiteToSiteSQL_UpdateLinkStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE site_to_site_links SET status = \$1, error_message = \$2, updated_at = NOW\(\) WHERE id = \$3`).
		WithArgs("error", "boom", "42").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewSiteToSiteSQL(db).UpdateLinkStatus(context.Background(), "error", "boom", "42"); err != nil {
		t.Fatalf("UpdateLinkStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSiteToSiteSQL_MarkLinkDeleted verifies the soft-delete write.
func TestSiteToSiteSQL_MarkLinkDeleted(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE site_to_site_links SET status = 'deleted', updated_at = NOW\(\) WHERE id = \$1`).
		WithArgs("42").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewSiteToSiteSQL(db).MarkLinkDeleted(context.Background(), "42"); err != nil {
		t.Fatalf("MarkLinkDeleted: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSiteToSiteSQL_GetAgentEndpointIP verifies the COALESCE endpoint
// projection returns the scanned value.
func TestSiteToSiteSQL_GetAgentEndpointIP(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COALESCE\(public_ipv4, agent_public_ip, ''\) FROM agent_configurations WHERE agent_id = \$1`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"ip"}).AddRow("203.0.113.5"))

	ip, err := NewSiteToSiteSQL(db).GetAgentEndpointIP(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("GetAgentEndpointIP: %v", err)
	}
	if ip != "203.0.113.5" {
		t.Errorf("got %q, want 203.0.113.5", ip)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
