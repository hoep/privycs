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

	mock.ExpectQuery(`SELECT COALESCE\(NULLIF\(public_ipv4, ''\), agent_public_ip, ''\) FROM agent_configurations WHERE agent_id = \$1`).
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

// TestSiteToSiteSQL_UpsertS2SPeer_AssignsSystemUser is a data-plane regression
// guard (Plan §3.1, failure class: an s2s WireGuard peer inserted with a NULL
// user_id is treated as unassigned by the network-access ACL generator ->
// PRIVYCS-ACCESS default-deny -> the remote site can reach NO internal network,
// only the auto-added overlay nets). It pins that UpsertS2SPeer stamps
// user_id='system' on BOTH the INSERT value list AND the ON CONFLICT DO UPDATE
// (the latter self-heals pre-existing NULL-owner rows on re-deploy). The system
// user holds the site's network grants, so this ownership is what makes s2s LAN
// access work. Removing either 'system' makes this regexp fail.
func TestSiteToSiteSQL_UpsertS2SPeer_AssignsSystemUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)INSERT INTO wireguard_peers\s*\([^)]*\buser_id\b[^)]*\).*VALUES\s*\([^)]*'routing',\s*'system'.*ON CONFLICT.*DO UPDATE SET\s*user_id = 'system'`).
		WithArgs(7, "pubkey1", "DC1-US", "1.2.3.4:51820", "10.100.255.1/32,10.105.113.0/24", 25).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewSiteToSiteSQL(db).UpsertS2SPeer(context.Background(),
		7, "pubkey1", "DC1-US", "1.2.3.4:51820", "10.100.255.1/32,10.105.113.0/24", 25)
	if err != nil {
		t.Fatalf("UpsertS2SPeer: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
