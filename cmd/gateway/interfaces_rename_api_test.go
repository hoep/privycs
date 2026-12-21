package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func TestHandleRenameInterface_RejectsInvalidName(t *testing.T) {
	g := &Gateway{}
	for _, body := range []string{`{"new_name":"bad name"}`, `{"new_name":""}`, `{"new_name":"waytoolongname123"}`, `not json`} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/1/rename", bytes.NewBufferString(body))
		req = mux.SetURLVars(req, map[string]string{"id": "1"})
		w := httptest.NewRecorder()
		g.HandleRenameInterface(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("body %s: want 400, got %d", body, w.Code)
		}
	}
}

// All live references are rewritten in one transaction.
func TestRenameWireGuardReferences_OneTransaction(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE wireguard_interfaces SET interface_name`).WithArgs(7, "wgNew").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE agent_port_forwards SET wg_interface`).WithArgs("agent-1", "wg0", "wgNew").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE overlay_shield_provider_links SET shield_interface_name`).WithArgs(7, "wgNew").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE overlay_interface_exit_assignments SET interface_name`).WithArgs(7, "wgNew").WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectExec(`UPDATE overlay_provider_peers SET interface_name`).WithArgs(7, "wgNew").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE tcp_tunnels SET interface_name`).WithArgs("agent-1", "wg0", "wgNew").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	if err := renameWireGuardReferences(context.Background(), db, 7, "agent-1", "wg0", "wgNew"); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// A failing statement rolls the whole rename back.
func TestRenameWireGuardReferences_RollsBackOnError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE wireguard_interfaces SET interface_name`).WillReturnError(sqlmock.ErrCancelled)
	mock.ExpectRollback()
	if err := renameWireGuardReferences(context.Background(), db, 7, "agent-1", "wg0", "wgNew"); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
