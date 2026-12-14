package main

// The console renames a vpn_exit peer through /rename and then sends the rest
// of the form without peer_name. The update must keep the stored name (the
// exit's namespace is keyed on it) and, when no type is sent, the stored type.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func TestHandleUpdatePeerOmittedNameAndTypeKeepStoredValues(t *testing.T) {
	g, mock := ctdGateway(t)

	// enforceNotManagedTwinClone's interface lookup; an error means "not a clone".
	mock.ExpectQuery(`.`).WillReturnError(sqlmock.ErrCancelled)
	mock.ExpectQuery(`SELECT peer_type, peer_name, wg_interface_ip FROM wireguard_peers`).
		WillReturnRows(sqlmock.NewRows([]string{"peer_type", "peer_name", "wg_interface_ip"}).
			AddRow("vpn_exit", "exit-renamed", "10.64.0.2/32"))
	mock.ExpectExec(`UPDATE wireguard_peers`).
		WithArgs("exit-renamed", "vpn_exit", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	body := `{"allowed_ips":["10.64.0.2/32"],"endpoint":"192.0.2.10:51820","persistent_keepalive":25}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/peers/42", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	g.HandleUpdatePeer(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("the update did not keep the stored name and type: %v", err)
	}
}
