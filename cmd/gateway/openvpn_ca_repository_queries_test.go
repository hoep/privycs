package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// caRowFullColumns matches the openvpnCASelectQuery SELECT list (25 columns
// including interface_count/client_count/certificates_issued/revoked).
var caRowFullColumns = []string{
	"id", "name", "agent_id", "ca_cert", "ca_key_encrypted", "ca_serial",
	"key_size", "digest", "days_valid",
	"country", "state", "locality", "organization", "organizational_unit", "common_name", "email",
	"crl", "crl_updated_at", "crl_next_update", "created_at", "updated_at",
	"interface_count", "client_count", "certificates_issued", "certificates_revoked",
}

func caRowFull() *sqlmock.Rows { return caRowFullWith("CERT", "ENCKEY", nil) }

func caRowFullWith(cert, key string, crl interface{}) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(caRowFullColumns).AddRow(
		1, "ca-1", "agent-1", cert, key, 1,
		4096, "sha256", 3650,
		"US", "CA", "SF", "Privycs", "VPN", "ca.privycs.local", "ca@privycs.local",
		crl, nil, nil, now, now,
		2, 10, 10, 1,
	)
}

func newOpenVPNCAQueriesRepoForTest(t *testing.T) (*OpenVPNCARepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewOpenVPNCARepository(db), mock
}

// ===== GetByID =====

func TestOpenVPNCAQueries_GetByID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca.*WHERE ca\.id`).
		WithArgs(1).
		WillReturnRows(caRowFull())
	got, err := r.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "ca-1" {
		t.Errorf("got %+v", got)
	}
}

func TestOpenVPNCAQueries_GetByID_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities`).
		WithArgs(99).
		WillReturnError(sql.ErrNoRows)
	if _, err := r.GetByID(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetByIDPublic =====

func TestOpenVPNCAQueries_GetByIDPublic_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities`).
		WithArgs(1).
		WillReturnRows(caRowFull())
	got, err := r.GetByIDPublic(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "ca-1" {
		t.Errorf("got %+v", got)
	}
}

func TestOpenVPNCAQueries_GetByIDPublic_Error(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities`).
		WillReturnError(errors.New("boom"))
	if _, err := r.GetByIDPublic(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetByAgentID =====

func TestOpenVPNCAQueries_GetByAgentID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca.*WHERE ca\.agent_id = \$1\s+ORDER BY ca\.name`).
		WithArgs("agent-1").
		WillReturnRows(caRowFull())
	got, err := r.GetByAgentID(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("got %d", len(got))
	}
}

func TestOpenVPNCAQueries_GetByAgentID_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities`).
		WillReturnError(errors.New("boom"))
	if _, err := r.GetByAgentID(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCAQueries_GetByAgentIDPublic_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities`).
		WithArgs("a").
		WillReturnRows(caRowFull())
	got, err := r.GetByAgentIDPublic(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("got %d", len(got))
	}
}

func TestOpenVPNCAQueries_GetByAgentIDPublic_Error(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities`).WillReturnError(errors.New("boom"))
	if _, err := r.GetByAgentIDPublic(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== normalizeCAFilters =====

func TestNormalizeCAFilters(t *testing.T) {
	t.Parallel()
	out := normalizeCAFilters(nil)
	if out.Limit != 100 || out.Offset != 0 {
		t.Errorf("nil filter defaults wrong: %+v", out)
	}
	out = normalizeCAFilters(&OpenVPNCAListFilters{Limit: -1, Offset: -5})
	if out.Limit != 100 || out.Offset != 0 {
		t.Errorf("negative -> defaults: %+v", out)
	}
	out = normalizeCAFilters(&OpenVPNCAListFilters{Limit: 2000})
	if out.Limit != 100 {
		t.Errorf("> 1000 -> 100, got %d", out.Limit)
	}
	out = normalizeCAFilters(&OpenVPNCAListFilters{Limit: 50, Offset: 10})
	if out.Limit != 50 || out.Offset != 10 {
		t.Errorf("valid filters mutated: %+v", out)
	}
}

// ===== buildCAQueryParams =====

func TestBuildCAQueryParams(t *testing.T) {
	t.Parallel()
	// Without AgentID
	qp := buildCAQueryParams(&OpenVPNCAListFilters{})
	if qp.whereClause != "" || len(qp.args) != 0 {
		t.Errorf("empty filter -> empty where, got %+v", qp)
	}
	// With AgentID
	agent := "agent-1"
	qp = buildCAQueryParams(&OpenVPNCAListFilters{AgentID: &agent})
	if qp.whereClause == "" || len(qp.args) != 1 || qp.args[0] != "agent-1" {
		t.Errorf("filter not applied: %+v", qp)
	}
	// Empty-string AgentID skipped
	empty := ""
	qp = buildCAQueryParams(&OpenVPNCAListFilters{AgentID: &empty})
	if qp.whereClause != "" {
		t.Errorf("empty agent string should be ignored: %+v", qp)
	}
}

// ===== GetAll =====

func TestOpenVPNCAQueries_GetAll_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_certificate_authorities ca`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca.*WHERE 1=1\s+ORDER BY ca\.created_at DESC LIMIT \$1 OFFSET \$2`).
		WithArgs(100, 0).
		WillReturnRows(caRowFull())
	cas, total, err := r.GetAll(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(cas) != 1 {
		t.Errorf("got total=%d count=%d", total, len(cas))
	}
}

func TestOpenVPNCAQueries_GetAll_CountError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).WillReturnError(errors.New("boom"))
	if _, _, err := r.GetAll(context.Background(), nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCAQueries_GetAll_FetchError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM openvpn_certificate_authorities`).
		WillReturnError(errors.New("fetch boom"))
	if _, _, err := r.GetAll(context.Background(), nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCAQueries_GetAllPublic_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM openvpn_certificate_authorities`).
		WillReturnRows(caRowFull())
	cas, total, err := r.GetAllPublic(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(cas) != 1 {
		t.Errorf("got total=%d, count=%d", total, len(cas))
	}
}

// ===== GetByName =====

func TestOpenVPNCAQueries_GetByName_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`WHERE ca\.agent_id = \$1 AND ca\.name = \$2`).
		WithArgs("a", "ca-1").
		WillReturnRows(caRowFull())
	got, err := r.GetByName(context.Background(), "a", "ca-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "ca-1" {
		t.Errorf("got %+v", got)
	}
}

// ===== GetCAsWithExpiredCRL =====

func TestOpenVPNCAQueries_GetCAsWithExpiredCRL_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`WHERE ca\.crl_next_update IS NOT NULL`).
		WillReturnRows(caRowFull())
	got, err := r.GetCAsWithExpiredCRL(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("got %d", len(got))
	}
}

func TestOpenVPNCAQueries_GetCAsWithExpiredCRL_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCAQueriesRepoForTest(t)
	mock.ExpectQuery(`crl_next_update IS NOT NULL`).WillReturnError(errors.New("boom"))
	if _, err := r.GetCAsWithExpiredCRL(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}
