package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"github.com/lib/pq"
)

func newOpenVPNCARepoForTest(t *testing.T) (*OpenVPNCARepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewOpenVPNCARepository(db), mock
}

// caRowColumns matches the RETURNING clause from caInsertQuery/caUpdateQuery.
var caRowColumns = []string{
	"id", "name", "agent_id", "ca_cert", "ca_key_encrypted", "ca_serial",
	"key_size", "digest", "days_valid",
	"country", "state", "locality", "organization", "organizational_unit", "common_name", "email",
	"crl", "crl_updated_at", "crl_next_update", "created_at", "updated_at",
}

func caRow() *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(caRowColumns).AddRow(
		1, "ca-1", "agent-1", "CERT", "ENCKEY", 1,
		4096, "sha256", 3650,
		"US", "CA", "SF", "Privycs", "VPN", "ca.privycs.local", "ca@privycs.local",
		nil, nil, nil, now, now,
	)
}

// ===== applyCADefaults =====

func TestApplyCADefaults(t *testing.T) {
	t.Parallel()
	req := &CreateOpenVPNCARequest{}
	applyCADefaults(req)
	if req.KeySize != 4096 || req.Digest != "sha256" || req.DaysValid != 3650 || req.CASerial != 1 {
		t.Errorf("defaults wrong: %+v", req)
	}
	// Already-set values are NOT overwritten.
	req2 := &CreateOpenVPNCARequest{
		OVPNCAConfig: OVPNCAConfig{KeySize: 2048, Digest: "sha512", DaysValid: 730},
		CASerial:     42,
	}
	applyCADefaults(req2)
	if req2.KeySize != 2048 || req2.Digest != "sha512" || req2.DaysValid != 730 || req2.CASerial != 42 {
		t.Errorf("existing values overwritten: %+v", req2)
	}
}

// ===== Create =====

func TestOpenVPNCARepo_Create_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`INSERT INTO openvpn_certificate_authorities`).
		WillReturnRows(caRow())
	req := &CreateOpenVPNCARequest{Name: "ca-1", AgentID: "agent-1", CACert: "CERT", CAKeyEncrypted: "KEY"}
	got, err := r.Create(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "ca-1" {
		t.Errorf("name mismatch: %+v", got)
	}
	if req.KeySize != 4096 {
		t.Error("defaults should be applied")
	}
}

func TestOpenVPNCARepo_Create_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`INSERT INTO openvpn_certificate_authorities`).
		WillReturnError(errors.New("boom"))
	if _, err := r.Create(context.Background(), &CreateOpenVPNCARequest{Name: "x", AgentID: "a"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_Create_DuplicateName(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	pqErr := &pq.Error{Code: "23505", Constraint: "openvpn_ca_agent_name_unique"}
	mock.ExpectQuery(`INSERT INTO openvpn_certificate_authorities`).
		WillReturnError(pqErr)
	_, err := r.Create(context.Background(), &CreateOpenVPNCARequest{Name: "ca-1", AgentID: "a"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("err should describe duplicate: %v", err)
	}
}

// ===== Update =====

func TestOpenVPNCARepo_Update_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`UPDATE openvpn_certificate_authorities`).
		WillReturnRows(caRow())
	req := &CreateOpenVPNCARequest{Name: "ca-1"}
	got, err := r.Update(context.Background(), 1, req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "ca-1" {
		t.Errorf("name mismatch: %+v", got)
	}
}

func TestOpenVPNCARepo_Update_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`UPDATE openvpn_certificate_authorities`).
		WillReturnError(sql.ErrNoRows)
	if _, err := r.Update(context.Background(), 99, &CreateOpenVPNCARequest{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_Update_DuplicateName(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`UPDATE openvpn_certificate_authorities`).
		WillReturnError(&pq.Error{Code: "23505"})
	_, err := r.Update(context.Background(), 1, &CreateOpenVPNCARequest{Name: "dup"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("err should describe duplicate: %v", err)
	}
}

func TestOpenVPNCARepo_Update_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`UPDATE openvpn_certificate_authorities`).
		WillReturnError(errors.New("boom"))
	if _, err := r.Update(context.Background(), 1, &CreateOpenVPNCARequest{}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== Delete =====

func TestOpenVPNCARepo_Delete_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces WHERE ca_id`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`DELETE FROM openvpn_certificate_authorities WHERE id`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.Delete(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNCARepo_Delete_InUse(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces WHERE ca_id`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	err := r.Delete(context.Background(), 1)
	if err == nil || !strings.Contains(err.Error(), "in use") {
		t.Errorf("err = %v, want 'in use'", err)
	}
}

func TestOpenVPNCARepo_Delete_CheckUsageError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).WillReturnError(errors.New("boom"))
	if err := r.Delete(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_Delete_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`DELETE FROM openvpn_certificate_authorities`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.Delete(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_Delete_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`DELETE FROM openvpn_certificate_authorities`).
		WillReturnError(errors.New("boom"))
	if err := r.Delete(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ===== Rename =====

func TestOpenVPNCARepo_Rename_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_certificate_authorities\s+SET name`).
		WithArgs("new-name", 1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.Rename(context.Background(), 1, "new-name"); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNCARepo_Rename_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_certificate_authorities`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.Rename(context.Background(), 1, "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_Rename_Duplicate(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_certificate_authorities`).
		WillReturnError(&pq.Error{Code: "23505"})
	err := r.Rename(context.Background(), 1, "dup")
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("err = %v", err)
	}
}

func TestOpenVPNCARepo_Rename_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_certificate_authorities`).
		WillReturnError(errors.New("boom"))
	if err := r.Rename(context.Background(), 1, "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateCRL / GetCRL =====

func TestOpenVPNCARepo_UpdateCRL_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	next := time.Now().Add(7 * 24 * time.Hour)
	mock.ExpectExec(`UPDATE openvpn_certificate_authorities\s+SET crl`).
		WithArgs("CRL-DATA", next, 1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateCRL(context.Background(), 1, "CRL-DATA", next); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNCARepo_UpdateCRL_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_certificate_authorities`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateCRL(context.Background(), 1, "CRL", time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_UpdateCRL_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_certificate_authorities`).
		WillReturnError(errors.New("boom"))
	if err := r.UpdateCRL(context.Background(), 1, "CRL", time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_GetCRL_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`SELECT crl, crl_updated_at, crl_next_update`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"crl", "crl_updated_at", "crl_next_update"}).
			AddRow("CRL-DATA", now, now.Add(time.Hour)))
	crl, _, _, err := r.GetCRL(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if crl != "CRL-DATA" {
		t.Errorf("crl = %q", crl)
	}
}

func TestOpenVPNCARepo_GetCRL_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`SELECT crl`).WillReturnError(sql.ErrNoRows)
	if _, _, _, err := r.GetCRL(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_GetCRL_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`SELECT crl`).WillReturnError(errors.New("boom"))
	if _, _, _, err := r.GetCRL(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ===== IncrementSerial / GetSerial =====

func TestOpenVPNCARepo_IncrementSerial_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`UPDATE openvpn_certificate_authorities\s+SET ca_serial = ca_serial \+ 1`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"ca_serial"}).AddRow(42))
	n, err := r.IncrementSerial(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 42 {
		t.Errorf("got %d", n)
	}
}

func TestOpenVPNCARepo_IncrementSerial_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`UPDATE openvpn_certificate_authorities\s+SET ca_serial`).
		WillReturnError(sql.ErrNoRows)
	if _, err := r.IncrementSerial(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_IncrementSerial_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`UPDATE openvpn_certificate_authorities`).
		WillReturnError(errors.New("boom"))
	if _, err := r.IncrementSerial(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_GetSerial_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`SELECT ca_serial FROM openvpn_certificate_authorities`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"ca_serial"}).AddRow(7))
	n, err := r.GetSerial(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 7 {
		t.Errorf("got %d", n)
	}
}

func TestOpenVPNCARepo_GetSerial_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`SELECT ca_serial`).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetSerial(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNCARepo_GetSerial_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNCARepoForTest(t)
	mock.ExpectQuery(`SELECT ca_serial`).WillReturnError(errors.New("boom"))
	if _, err := r.GetSerial(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}
