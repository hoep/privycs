package main

import (
	"context"
	"errors"
	"net"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// The author of a ban comes from the verified token. The client-supplied
// X-User-Email header is ignored: anyone could set it.
func TestExtractUsername_FromTokenNotHeader(t *testing.T) {
	r := httptest.NewRequest("POST", "/x", nil)
	r.Header.Set("X-User-Email", "someone-else@example.org")
	if got := extractUsername(r); got != "admin" {
		t.Fatalf("without claims got %q, want admin (header must not count)", got)
	}
	r = reqWithClaims(r, &JWTClaims{UserID: "u-1", Email: "ops@example.org"})
	if got := extractUsername(r); got != "ops@example.org" {
		t.Fatalf("with claims got %q, want ops@example.org", got)
	}
}

// A manual ban lands in auth_audit_log with the admin and their address.
func TestAuditManualBan_WritesAuditLog(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}
	r := httptest.NewRequest("POST", "/api/v1/admin/agent/a/crowdsec/block", nil)
	r.RemoteAddr = "198.51.100.20:5555"
	r.Header.Set("User-Agent", "test-agent")
	r = reqWithClaims(r, &JWTClaims{UserID: "u-1", Email: "ops@example.org"})
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WithArgs("u-1", "IP_BANNED", "Banned 203.0.113.66 on a for 24h. Reason: test", "198.51.100.20", "test-agent", "ops@example.org").
		WillReturnResult(sqlmock.NewResult(1, 1))
	g.auditManualBan(r, "IP_BANNED", "Banned 203.0.113.66 on a for 24h. Reason: test")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// Unblocking an address without an active row is not a failure once the
// agent has removed the rule.
func TestDeleteDecision_NoActiveRowIsSentinel(t *testing.T) {
	r, mock := newCrowdSecRepoForTest(t)
	mock.ExpectExec(`UPDATE crowdsec_decisions`).WillReturnResult(sqlmock.NewResult(0, 0))
	err := r.DeleteDecision(context.Background(), "agent-1", net.ParseIP("203.0.113.66"))
	if !errors.Is(err, errNoActiveDecision) {
		t.Fatalf("err = %v, want errNoActiveDecision", err)
	}
}
