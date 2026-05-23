package main

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"github.com/lib/pq"
)

func newOpenVPNInterfacesRepoForTest(t *testing.T) (*OpenVPNInterfacesRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewOpenVPNInterfacesRepository(db), mock
}

// ===== applyInterface*Defaults (pure helpers) =====

func TestApplyInterfaceDefaults_AllFields(t *testing.T) {
	t.Parallel()
	req := &CreateOpenVPNInterfaceRequest{}
	applyInterfaceDefaults(req)
	if req.InterfaceType != "server" || req.InterfaceRole != "server" || req.InterfaceMode != "server" {
		t.Errorf("type defaults: %+v", req)
	}
	if req.ListenAddress != "0.0.0.0" || req.ListenPort != 1194 || req.Protocol != "udp" {
		t.Errorf("network defaults: %+v", req)
	}
	if req.DeviceType != "tun" || req.Topology != "subnet" {
		t.Errorf("device/topology defaults: %+v", req)
	}
	if req.AuthType != "certificate" || req.Cipher != "AES-256-GCM" {
		t.Errorf("security defaults: %+v", req)
	}
	if req.AuthDigest != "SHA256" || req.TLSVersionMin != "1.2" {
		t.Errorf("auth/tls defaults: %+v", req)
	}
	if req.KeepaliveInterval != 10 || req.KeepaliveTimeout != 120 {
		t.Errorf("keepalive defaults: %+v", req)
	}
	if req.MaxClients != 100 || req.LogVerbosity != 3 || req.StatusInterval != 30 {
		t.Errorf("connection defaults: %+v", req)
	}
}

func TestApplyInterfaceDefaults_OverlayRole(t *testing.T) {
	t.Parallel()
	req := &CreateOpenVPNInterfaceRequest{InterfaceRole: "overlay_clients"}
	applyInterfaceDefaults(req)
	if req.OverlayRoutingPolicy != "manual" {
		t.Errorf("overlay routing default not applied: %+v", req)
	}
	// Already-set value preserved.
	req2 := &CreateOpenVPNInterfaceRequest{InterfaceRole: "overlay_clients"}
	req2.OverlayRoutingPolicy = "auto"
	applyInterfaceDefaults(req2)
	if req2.OverlayRoutingPolicy != "auto" {
		t.Error("existing OverlayRoutingPolicy overwritten")
	}
}

func TestApplyInterfaceDefaults_PreservesExisting(t *testing.T) {
	t.Parallel()
	req := &CreateOpenVPNInterfaceRequest{
		InterfaceType: "client",
	}
	// MaxClients/ListenPort/Protocol/Cipher live in embedded structs;
	// set them via the embedded fields.
	req.ListenPort = 9999
	req.Protocol = "tcp"
	req.Cipher = "AES-128-CBC"
	req.MaxClients = 500
	applyInterfaceDefaults(req)
	if req.InterfaceType != "client" || req.ListenPort != 9999 || req.Protocol != "tcp" ||
		req.Cipher != "AES-128-CBC" || req.MaxClients != 500 {
		t.Errorf("existing values overwritten: %+v", req)
	}
}

// ===== Delete =====

func TestOpenVPNInterfacesRepo_Delete_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`DELETE FROM openvpn_interfaces WHERE id`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.Delete(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNInterfacesRepo_Delete_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`DELETE FROM openvpn_interfaces`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.Delete(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNInterfacesRepo_Delete_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`DELETE FROM openvpn_interfaces`).WillReturnError(errors.New("boom"))
	if err := r.Delete(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateStatus =====

func TestOpenVPNInterfacesRepo_UpdateStatus_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	pid := 1234
	mock.ExpectExec(`UPDATE openvpn_interfaces SET status`).
		WithArgs("active", &pid, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateStatus(context.Background(), 5, "active", &pid); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNInterfacesRepo_UpdateStatus_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET status`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateStatus(context.Background(), 99, "inactive", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNInterfacesRepo_UpdateStatus_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET status`).WillReturnError(errors.New("boom"))
	if err := r.UpdateStatus(context.Background(), 5, "x", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateConfigFilePath =====

func TestOpenVPNInterfacesRepo_UpdateConfigFilePath_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET config_file_path`).
		WithArgs("/etc/openvpn/wg0.conf", 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateConfigFilePath(context.Background(), 5, "/etc/openvpn/wg0.conf"); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNInterfacesRepo_UpdateConfigFilePath_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET config_file_path`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateConfigFilePath(context.Background(), 99, ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNInterfacesRepo_UpdateConfigFilePath_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET config_file_path`).WillReturnError(errors.New("boom"))
	if err := r.UpdateConfigFilePath(context.Background(), 5, ""); err == nil {
		t.Fatal("expected error")
	}
}

// ===== SetAutostart =====

func TestOpenVPNInterfacesRepo_SetAutostart_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET autostart`).
		WithArgs(true, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.SetAutostart(context.Background(), 5, true); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNInterfacesRepo_SetAutostart_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET autostart`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.SetAutostart(context.Background(), 99, false); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNInterfacesRepo_SetAutostart_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET autostart`).WillReturnError(errors.New("boom"))
	if err := r.SetAutostart(context.Background(), 5, true); err == nil {
		t.Fatal("expected error")
	}
}

// ===== SetSystemdEnabled =====

func TestOpenVPNInterfacesRepo_SetSystemdEnabled_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET systemd_enabled`).
		WithArgs(true, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.SetSystemdEnabled(context.Background(), 5, true); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNInterfacesRepo_SetSystemdEnabled_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET systemd_enabled`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.SetSystemdEnabled(context.Background(), 99, false); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNInterfacesRepo_SetSystemdEnabled_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET systemd_enabled`).WillReturnError(errors.New("boom"))
	if err := r.SetSystemdEnabled(context.Background(), 5, true); err == nil {
		t.Fatal("expected error")
	}
}

// ===== handleInterfaceError =====

func TestHandleInterfaceError_DuplicateName(t *testing.T) {
	t.Parallel()
	err := handleInterfaceError(&pq.Error{Code: "23505", Constraint: "openvpn_interfaces_agent_name_unique"}, "wg0", "agent-1")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestHandleInterfaceError_FKViolation(t *testing.T) {
	t.Parallel()
	err := handleInterfaceError(&pq.Error{Code: "23503"}, "wg0", "agent-1")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestHandleInterfaceError_CheckConstraint(t *testing.T) {
	t.Parallel()
	err := handleInterfaceError(&pq.Error{Code: "23514", Constraint: "valid_proto"}, "wg0", "agent-1")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestHandleInterfaceError_OtherPgError(t *testing.T) {
	t.Parallel()
	err := handleInterfaceError(&pq.Error{Code: "12345"}, "wg0", "agent-1")
	if err == nil {
		t.Fatal("expected wrapped error")
	}
}

func TestHandleInterfaceError_PlainError(t *testing.T) {
	t.Parallel()
	err := handleInterfaceError(errors.New("plain error"), "wg0", "agent-1")
	if err == nil {
		t.Fatal("expected wrapped error")
	}
}
