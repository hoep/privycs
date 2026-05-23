package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"github.com/lib/pq"
)

func newOpenVPNClientsRepoForTest(t *testing.T) (*OpenVPNClientsRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewOpenVPNClientsRepository(db), mock
}

// ===== Delete =====

func TestOpenVPNClientsRepo_Delete_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`DELETE FROM openvpn_clients WHERE id`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.Delete(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_Delete_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`DELETE FROM openvpn_clients`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.Delete(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_Delete_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`DELETE FROM openvpn_clients`).WillReturnError(errors.New("boom"))
	if err := r.Delete(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

// ===== SetPendingDeletion =====

func TestOpenVPNClientsRepo_SetPendingDeletion_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET pending_deletion`).
		WithArgs(true, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.SetPendingDeletion(context.Background(), 5, true); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_SetPendingDeletion_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET pending_deletion`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.SetPendingDeletion(context.Background(), 99, false); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_SetPendingDeletion_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET pending_deletion`).
		WillReturnError(errors.New("boom"))
	if err := r.SetPendingDeletion(context.Background(), 5, true); err == nil {
		t.Fatal("expected error")
	}
}

// ===== RevokeClient =====

func TestOpenVPNClientsRepo_RevokeClient_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET\s+certificate_revoked = TRUE`).
		WithArgs("compromised", 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.RevokeClient(context.Background(), 5, "compromised"); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_RevokeClient_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.RevokeClient(context.Background(), 99, "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_RevokeClient_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients`).WillReturnError(errors.New("boom"))
	if err := r.RevokeClient(context.Background(), 5, "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UnrevokeClient =====

func TestOpenVPNClientsRepo_UnrevokeClient_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET\s+certificate_revoked = FALSE`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UnrevokeClient(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_UnrevokeClient_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UnrevokeClient(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_UnrevokeClient_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients`).WillReturnError(errors.New("boom"))
	if err := r.UnrevokeClient(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateCertificate =====

func TestOpenVPNClientsRepo_UpdateCertificate_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	now := time.Now()
	mock.ExpectExec(`UPDATE openvpn_clients SET\s+certificate_pem`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	req := &UpdateCertificateRequest{
		CertificatePEM:      "CERT",
		PrivateKeyEncrypted: "KEY",
		CertificateCN:       "cn",
		CertificateSerial:   "1",
		Fingerprint:         "fp",
		IssuedAt:            now,
		ExpiresAt:           now.Add(365 * 24 * time.Hour),
	}
	if err := r.UpdateCertificate(context.Background(), 5, req); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_UpdateCertificate_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET\s+certificate_pem`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateCertificate(context.Background(), 99, &UpdateCertificateRequest{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_UpdateCertificate_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET\s+certificate_pem`).
		WillReturnError(errors.New("boom"))
	if err := r.UpdateCertificate(context.Background(), 5, &UpdateCertificateRequest{}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateConnectionStatus =====

func TestOpenVPNClientsRepo_UpdateConnectionStatus_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	now := time.Now()
	mock.ExpectExec(`UPDATE openvpn_clients SET\s+is_connected = \$1`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	status := &ConnectionStatusUpdate{
		IsConnected:    true,
		RealAddress:    "1.2.3.4",
		VirtualAddress: "10.0.0.5",
		BytesReceived:  1000,
		BytesSent:      500,
		ConnectedSince: &now,
	}
	if err := r.UpdateConnectionStatus(context.Background(), 5, status); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_UpdateConnectionStatus_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET\s+is_connected`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateConnectionStatus(context.Background(), 99, &ConnectionStatusUpdate{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_UpdateConnectionStatus_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET\s+is_connected`).WillReturnError(errors.New("boom"))
	if err := r.UpdateConnectionStatus(context.Background(), 5, &ConnectionStatusUpdate{}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateConnectionStatusByCommonName =====

func TestOpenVPNClientsRepo_UpdateConnectionStatusByCN_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`WHERE interface_id = \$7 AND certificate_cn = \$8`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateConnectionStatusByCommonName(context.Background(), 1, "alice", &ConnectionStatusUpdate{}); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_UpdateConnectionStatusByCN_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`WHERE interface_id`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateConnectionStatusByCommonName(context.Background(), 1, "x", &ConnectionStatusUpdate{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_UpdateConnectionStatusByCN_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`WHERE interface_id`).WillReturnError(errors.New("boom"))
	if err := r.UpdateConnectionStatusByCommonName(context.Background(), 1, "x", &ConnectionStatusUpdate{}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateConnectionStatusByCommonNameAllInterfaces =====

func TestOpenVPNClientsRepo_UpdateConnectionStatusByCN_AllInterfaces_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`FROM openvpn_interfaces i`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateConnectionStatusByCommonNameAllInterfaces(context.Background(), "agent-1", "alice", &ConnectionStatusUpdate{}); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_UpdateConnectionStatusByCN_AllInterfaces_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`FROM openvpn_interfaces`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateConnectionStatusByCommonNameAllInterfaces(context.Background(), "a", "x", &ConnectionStatusUpdate{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_UpdateConnectionStatusByCN_AllInterfaces_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`FROM openvpn_interfaces`).WillReturnError(errors.New("boom"))
	if err := r.UpdateConnectionStatusByCommonNameAllInterfaces(context.Background(), "a", "x", &ConnectionStatusUpdate{}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== DisconnectAllClients =====

func TestOpenVPNClientsRepo_DisconnectAllClients_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET is_connected = FALSE`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 5))
	if err := r.DisconnectAllClients(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_DisconnectAllClients_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET is_connected = FALSE`).WillReturnError(errors.New("boom"))
	if err := r.DisconnectAllClients(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateLastRef =====

func TestOpenVPNClientsRepo_UpdateLastRef_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET last_ref = NOW\(\)`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateLastRef(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_UpdateLastRef_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET last_ref`).WillReturnError(errors.New("boom"))
	if err := r.UpdateLastRef(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

// ===== ReconcileConnectionStatus =====

func TestOpenVPNClientsRepo_Reconcile_EmptyDelegatesToDisconnectAll(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET is_connected = FALSE`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 3))
	if err := r.ReconcileConnectionStatus(context.Background(), 1, map[string]bool{}); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_Reconcile_WithConnectedCNs(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`certificate_cn != ALL\(\$2\)`).
		WithArgs(1, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 2))
	if err := r.ReconcileConnectionStatus(context.Background(), 1, map[string]bool{
		"alice": true,
		"bob":   true,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_Reconcile_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`certificate_cn != ALL`).
		WillReturnError(errors.New("boom"))
	if err := r.ReconcileConnectionStatus(context.Background(), 1, map[string]bool{"x": true}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetClientCount =====

func TestOpenVPNClientsRepo_GetClientCount_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`SELECT.*FROM openvpn_clients WHERE interface_id`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"total", "connected"}).AddRow(10, 7))
	total, connected, err := r.GetClientCount(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if total != 10 || connected != 7 {
		t.Errorf("got total=%d connected=%d", total, connected)
	}
}

func TestOpenVPNClientsRepo_GetClientCount_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_clients`).WillReturnError(errors.New("boom"))
	if _, _, err := r.GetClientCount(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ===== handleClientError =====

func TestHandleClientError_DuplicateName(t *testing.T) {
	t.Parallel()
	err := handleClientError(&pq.Error{Code: "23505", Constraint: "openvpn_clients_interface_name_unique"}, "alice")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestHandleClientError_FKViolation(t *testing.T) {
	t.Parallel()
	err := handleClientError(&pq.Error{Code: "23503"}, "alice")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestHandleClientError_CheckConstraint(t *testing.T) {
	t.Parallel()
	err := handleClientError(&pq.Error{Code: "23514", Constraint: "valid_type"}, "alice")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestHandleClientError_OtherPgError(t *testing.T) {
	t.Parallel()
	err := handleClientError(&pq.Error{Code: "12345"}, "alice")
	if err == nil {
		t.Fatal("expected wrapped error")
	}
}

func TestHandleClientError_PlainError(t *testing.T) {
	t.Parallel()
	err := handleClientError(errors.New("plain error"), "alice")
	if err == nil {
		t.Fatal("expected wrapped error")
	}
}
