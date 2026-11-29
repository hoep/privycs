package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func twinMTUPost(g *Gateway, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/twin/mtu", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleSetInterfaceTwinMTU(w, req)
	return w
}

func TestTwinMTU_RejectsOutOfRange(t *testing.T) {
	g, _ := gw2IfGateway(t)
	for _, body := range []string{`{"clone_interface_id":5,"mtu":1200}`, `{"clone_interface_id":5,"mtu":9000}`, `{"mtu":1280}`} {
		if w := twinMTUPost(g, body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: want 400, got %d", body, w.Code)
		}
	}
}

func TestTwinMTU_NotAClone404(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`FROM interface_twins t`).WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "mtu"}))
	if w := twinMTUPost(g, `{"clone_interface_id":5,"mtu":1280}`); w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}

// GUARANTEE: a failed redeploy writes the previous MTU back, so the DB never
// claims a value the agent is not running.
func TestTwinMTU_DeployFailureRestoresOldMTU(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`FROM interface_twins t`).WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "mtu"}).AddRow("agent-x", 1420))
	mock.ExpectExec(`UPDATE wireguard_interfaces SET mtu`).WithArgs(1280, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// No agent connected -> DeployWireguardToAgent fails before touching the DB.
	mock.ExpectExec(`UPDATE wireguard_interfaces SET mtu`).WithArgs(1420, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	w := twinMTUPost(g, `{"clone_interface_id":5,"mtu":1280}`)
	if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "MTU left at 1420") {
		t.Fatalf("want 500 with rollback message, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("MTU not rolled back: %v", err)
	}
}
