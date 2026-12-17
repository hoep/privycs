package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// The interface is a managed twin clone (the guard's one lookup answers 1).
func expectTwinClone(mock sqlmock.Sqlmock, protocol string, interfaceID int) {
	mock.ExpectQuery(`SELECT 1 FROM interface_twins WHERE protocol = \$1 AND clone_interface_id = \$2`).
		WithArgs(protocol, interfaceID).
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
}

func wantTwinClone409(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "read-only") {
		t.Fatalf("want 409 read-only clone, got %d %s", w.Code, w.Body.String())
	}
}

// Seen on the demo: a peer added to a managed clone could afterwards be
// neither edited nor deleted, both of which refuse on a clone.
func TestAddPeerToInterface_RefusedOnTwinClone(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	expectTwinClone(mock, "wireguard", 192)

	r := mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/api/interfaces/192/peers", strings.NewReader(`{}`)), map[string]string{"id": "192"})
	r = withClaims(r, &JWTClaims{UserID: "admin-1", Email: "admin@example.test"})
	w := httptest.NewRecorder()
	gw.HandleAddPeerToInterface(w, r)
	wantTwinClone409(t, w)
}

func TestCloneMove_RefusedIntoTwinClone(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	expectTwinClone(mock, "wireguard", 192)

	w := httptest.NewRecorder()
	ok := gw.enforceCloneMoveNotOnTwinClone(httptest.NewRequest(http.MethodPost, "/", nil).Context(), w,
		PeerCloneMoveAPIRequest{PeerIDs: []int{7}, TargetInterfaceID: 192, Mode: "clone"})
	if ok {
		t.Fatal("cloning into a managed clone must be refused")
	}
	wantTwinClone409(t, w)
}

// A move deletes the peers where they are: out of a clone is refused too.
func TestCloneMove_MoveOutOfTwinCloneRefused(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	// target 16 is not a clone
	mock.ExpectQuery(`SELECT 1 FROM interface_twins WHERE protocol = \$1 AND clone_interface_id = \$2`).
		WithArgs("wireguard", 16).WillReturnRows(sqlmock.NewRows([]string{"one"}))
	// the target is checked for being a twin source (to propagate) -- tolerate it
	mock.MatchExpectationsInOrder(false)
	// peer 7 lives on interface 192, a clone
	mock.ExpectQuery(`SELECT interface_id FROM wireguard_peers WHERE id = \$1`).
		WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(192))
	expectTwinClone(mock, "wireguard", 192)

	w := httptest.NewRecorder()
	ok := gw.enforceCloneMoveNotOnTwinClone(httptest.NewRequest(http.MethodPost, "/", nil).Context(), w,
		PeerCloneMoveAPIRequest{PeerIDs: []int{7}, TargetInterfaceID: 16, Mode: "move"})
	if ok {
		t.Fatal("moving peers out of a managed clone must be refused")
	}
	wantTwinClone409(t, w)
}
