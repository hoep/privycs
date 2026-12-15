package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

var ifNameCols = []string{"protocol", "id", "agent_id", "interface_name"}

func TestInterfaceNameOwnerOf_FindsOtherProtocolAndSite(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("UNION ALL").WithArgs("wg0").
		WillReturnRows(sqlmock.NewRows(ifNameCols).AddRow("openvpn", 4, "site-b", "WG0"))
	owner, err := interfaceNameOwnerOf(context.Background(), db, "wg0", "", 0)
	if err != nil || owner == nil || owner.Protocol != "openvpn" || owner.AgentID != "site-b" {
		t.Fatalf("owner = %+v, err = %v", owner, err)
	}
}

// Renaming an interface to its own name (or keeping it) is no conflict.
func TestInterfaceNameOwnerOf_IgnoresItself(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("UNION ALL").WithArgs("wg0").
		WillReturnRows(sqlmock.NewRows(ifNameCols).AddRow("wireguard", 16, "site-a", "wg0"))
	owner, err := interfaceNameOwnerOf(context.Background(), db, "wg0", "wireguard", 16)
	if err != nil || owner != nil {
		t.Fatalf("owner = %+v, err = %v, want none", owner, err)
	}
}

func TestRejectTakenInterfaceName_Answers409WithOwner(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("UNION ALL").WithArgs("wg0").
		WillReturnRows(sqlmock.NewRows(ifNameCols).AddRow("wireguard", 16, "site-a", "wg0"))
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/x", nil)
	if !rejectTakenInterfaceName(w, r, db, "wg0", "", 0) {
		t.Fatal("taken name must be rejected")
	}
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "site-a") {
		t.Fatalf("code %d body %s", w.Code, w.Body.String())
	}
}

// A clone never reuses the source's name; a move keeps it.
func TestGenerateUniqueInterfaceName_CloneGetsVariantMoveKeepsName(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	ms := &MigrationService{}

	mock.ExpectQuery("SELECT interface_name FROM wireguard_interfaces").WithArgs(16).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wg0"))
	if got := ms.generateUniqueInterfaceName(context.Background(), db, MigrationRequest{InterfaceID: 16, Mode: "move"}); got != "wg0" {
		t.Errorf("move: got %q, want wg0", got)
	}

	mock.ExpectQuery("SELECT interface_name FROM wireguard_interfaces").WithArgs(16).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wg0"))
	mock.ExpectQuery("UNION ALL").WithArgs("wg0").
		WillReturnRows(sqlmock.NewRows(ifNameCols).AddRow("wireguard", 16, "site-a", "wg0"))
	mock.ExpectQuery("UNION ALL").WithArgs("wg2").
		WillReturnRows(sqlmock.NewRows(ifNameCols))
	if got := ms.generateUniqueInterfaceName(context.Background(), db, MigrationRequest{InterfaceID: 16, Mode: "clone"}); got != "wg2" {
		t.Errorf("clone: got %q, want wg2", got)
	}
}
