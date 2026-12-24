package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

const (
	testTVID  = "11111111-1111-1111-1111-111111111111"
	testKeyID = "22222222-2222-2222-2222-222222222222"
	goneTVID  = "33333333-3333-3333-3333-333333333333"
)

func expectOwnKeys(mock sqlmock.Sqlmock) {
	now := time.Now()
	mock.ExpectQuery("FROM api_keys").WithArgs("u1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "u", "n", "p", "s", "l", "c", "e", "r", "ca", "ua"}).
			AddRow(testTVID, "u1", "Apple TV - 2026-06-13", "pk", "{tv}", nil, 0, nil, nil, now, now).
			AddRow(testKeyID, "u1", "script", "pk", "{read}", nil, 0, nil, nil, now, now).
			AddRow(goneTVID, "u1", "old TV", "pk", "{tv}", nil, 0, nil, now, now, now))
}

func TestSelfTVsListsOnlyLinkedTVs(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	expectOwnKeys(mock)
	w := httptest.NewRecorder()
	g.HandleSelfTVs(w, authedReq(http.MethodGet, "/api/v1/self/tvs", nil, "u1"))
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(body, "Apple TV") || strings.Contains(body, "script") || strings.Contains(body, "old TV") {
		t.Errorf("%d %s", w.Code, body)
	}

	mock.ExpectQuery("FROM api_keys").WillReturnError(sql.ErrConnDone)
	w = httptest.NewRecorder()
	g.HandleSelfTVs(w, authedReq(http.MethodGet, "/api/v1/self/tvs", nil, "u1"))
	if w.Code != 500 {
		t.Errorf("a failed query answered %d", w.Code)
	}
	w = httptest.NewRecorder()
	g.HandleSelfTVs(w, httptest.NewRequest(http.MethodGet, "/api/v1/self/tvs", nil))
	if w.Code != 401 {
		t.Errorf("without a user: %d", w.Code)
	}
}

func TestSelfUnlinkTV(t *testing.T) {
	g, mock := newSelfServiceTestGateway(t)
	unlink := func(id string) int {
		w := httptest.NewRecorder()
		g.HandleSelfUnlinkTV(w, withVars(authedReq(http.MethodDelete, "/api/v1/self/tvs/x", nil, "u1"), map[string]string{"id": id}))
		return w.Code
	}
	expectOwnKeys(mock)
	mock.ExpectExec("UPDATE api_keys SET revoked_at").WithArgs(testTVID, "u1").WillReturnResult(sqlmock.NewResult(0, 1))
	if code := unlink(testTVID); code != 200 {
		t.Errorf("unlink: %d", code)
	}
	expectOwnKeys(mock)
	mock.ExpectExec("UPDATE api_keys SET revoked_at").WillReturnError(sql.ErrConnDone)
	if code := unlink(testTVID); code != 500 {
		t.Errorf("failed update: %d", code)
	}
	// Another key of the user is not a TV.
	expectOwnKeys(mock)
	if code := unlink(testKeyID); code != 404 {
		t.Errorf("other key: %d", code)
	}
	if code := unlink("x"); code != 400 {
		t.Errorf("invalid ID: %d", code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
