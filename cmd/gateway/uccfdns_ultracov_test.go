package main

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// UcCfDnsNewMockDB returns a sqlmock-backed *sql.DB and its controller.
func UcCfDnsNewMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

// TestUcCfDnsNewCloudflareDNSManagerSuccess drives the happy path where the
// ssl_configurations lookup yields a Cloudflare API token.
func TestUcCfDnsNewCloudflareDNSManagerSuccess(t *testing.T) {
	db, mock := UcCfDnsNewMockDB(t)

	mock.ExpectQuery(`(?s)SELECT ` + sslCredExprRe + `, email FROM ssl_configurations.+cloudflare`).
		WithArgs("example.com").
		WillReturnRows(sqlmock.NewRows([]string{"credentials", "email"}).
			AddRow([]byte(`{"apiToken":"tok-abc-123"}`), "ops@example.com"))

	mgr, err := NewCloudflareDNSManager(db, "example.com")
	if err != nil {
		t.Fatalf("NewCloudflareDNSManager: %v", err)
	}
	if mgr == nil || mgr.apiToken != "tok-abc-123" {
		t.Fatalf("unexpected manager: %+v", mgr)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcCfDnsNewCloudflareDNSManagerNoCreds covers the error branch when no
// Cloudflare credentials exist for any candidate domain.
func TestUcCfDnsNewCloudflareDNSManagerNoCreds(t *testing.T) {
	db, mock := UcCfDnsNewMockDB(t)

	mock.ExpectQuery(`(?s)SELECT ` + sslCredExprRe + `, email FROM ssl_configurations.+cloudflare`).
		WithArgs("example.com").
		WillReturnError(sql.ErrNoRows)

	mgr, err := NewCloudflareDNSManager(db, "example.com")
	if err == nil {
		t.Fatalf("expected error, got manager %+v", mgr)
	}
	if mgr != nil {
		t.Errorf("expected nil manager on error, got %+v", mgr)
	}
	if !strings.Contains(err.Error(), "no Cloudflare credentials") {
		t.Errorf("unexpected error text: %v", err)
	}
}

// TestUcCfDnsDetectServerIPsFromDB verifies detectServerIPs returns the IPs
// read from agent_configurations when present.
func TestUcCfDnsDetectServerIPsFromDB(t *testing.T) {
	db, mock := UcCfDnsNewMockDB(t)

	mock.ExpectQuery(`(?s)SELECT COALESCE\(public_ipv4.+agent_configurations.+LIMIT 1`).
		WillReturnRows(sqlmock.NewRows([]string{"public_ipv4", "public_ipv6"}).
			AddRow("203.0.113.7", "2001:db8::42"))

	mgr := &CloudflareDNSManager{db: db}
	v4, v6, err := mgr.detectServerIPs()
	if err != nil {
		t.Fatalf("detectServerIPs: %v", err)
	}
	if v4 != "203.0.113.7" || v6 != "2001:db8::42" {
		t.Errorf("got v4=%q v6=%q", v4, v6)
	}
}

// TestUcCfDnsDetectServerIPsFallback exercises the fallback path where the DB
// returns no rows. The outcome depends on the host's interfaces, so we only
// assert the invariant: a nil error implies a non-empty IPv4.
func TestUcCfDnsDetectServerIPsFallback(t *testing.T) {
	db, mock := UcCfDnsNewMockDB(t)

	mock.ExpectQuery(`(?s)SELECT COALESCE\(public_ipv4.+agent_configurations.+LIMIT 1`).
		WillReturnError(sql.ErrNoRows)

	mgr := &CloudflareDNSManager{db: db}
	v4, _, err := mgr.detectServerIPs()
	if err == nil && v4 == "" {
		t.Errorf("nil error must imply non-empty IPv4, got empty")
	}
	if err != nil && !strings.Contains(err.Error(), "no public IPv4") {
		t.Errorf("unexpected error text: %v", err)
	}
}

// TestUcCfDnsGetZoneIDSingleLabel covers the loop-never-executes branch of
// getZoneID for a single-label domain (no network I/O).
func TestUcCfDnsGetZoneIDSingleLabel(t *testing.T) {
	mgr := &CloudflareDNSManager{apiToken: "tok"}
	id, err := mgr.getZoneID(context.Background(), "localhost")
	if err == nil {
		t.Fatalf("expected error, got id=%q", id)
	}
	if !strings.Contains(err.Error(), "no Cloudflare zone found") {
		t.Errorf("unexpected error text: %v", err)
	}
}

// TestUcCfDnsCfRequestSuccess drives cfRequest against a stub server returning
// 200 and verifies the auth header, body echo, and returned payload.
func TestUcCfDnsCfRequestSuccess(t *testing.T) {
	var gotAuth, gotType, gotBody, gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotType = r.Header.Get("Content-Type")
		gotMethod = r.Method
		buf := make([]byte, r.ContentLength)
		if r.ContentLength > 0 {
			_, _ = r.Body.Read(buf)
			gotBody = string(buf)
		}
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer srv.Close()

	mgr := &CloudflareDNSManager{apiToken: "secret-token"}
	out, err := mgr.cfRequest(context.Background(), "POST", srv.URL, []byte(`{"k":"v"}`))
	if err != nil {
		t.Fatalf("cfRequest: %v", err)
	}
	if string(out) != `{"success":true}` {
		t.Errorf("body = %q", out)
	}
	if gotAuth != "Bearer secret-token" {
		t.Errorf("auth header = %q", gotAuth)
	}
	if gotType != "application/json" {
		t.Errorf("content-type = %q", gotType)
	}
	if gotMethod != "POST" {
		t.Errorf("method = %q", gotMethod)
	}
	if gotBody != `{"k":"v"}` {
		t.Errorf("echoed body = %q", gotBody)
	}
}

// TestUcCfDnsCfRequestErrorStatus covers the >=400 status error branch.
func TestUcCfDnsCfRequestErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer srv.Close()

	mgr := &CloudflareDNSManager{apiToken: "tok"}
	_, err := mgr.cfRequest(context.Background(), "GET", srv.URL, nil)
	if err == nil {
		t.Fatalf("expected error for 500 status")
	}
	if !strings.Contains(err.Error(), "Cloudflare API 500") {
		t.Errorf("unexpected error text: %v", err)
	}
}

// TestUcCfDnsCfRequestInvalidMethod covers the http.NewRequestWithContext error
// branch (invalid method token).
func TestUcCfDnsCfRequestInvalidMethod(t *testing.T) {
	mgr := &CloudflareDNSManager{apiToken: "tok"}
	_, err := mgr.cfRequest(context.Background(), "BAD METHOD", "http://127.0.0.1/", nil)
	if err == nil {
		t.Fatalf("expected error for invalid method")
	}
}

// TestUcCfDnsCfRequestConnRefused covers the client.Do transport error branch
// via an immediately-refused local port.
func TestUcCfDnsCfRequestConnRefused(t *testing.T) {
	mgr := &CloudflareDNSManager{apiToken: "tok"}
	_, err := mgr.cfRequest(context.Background(), "GET", "http://127.0.0.1:1/", nil)
	if err == nil {
		t.Fatalf("expected transport error for refused connection")
	}
}
