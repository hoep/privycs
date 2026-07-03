package main

import (
	"testing"
)

// D1SslEven tests cover the DB-backed helper functions in ssl_events.go
// via Strategy 1 (DB-error path): a sqlmock-backed SSLAPIHandler with no
// expectations registered means every query fails, so we assert the
// documented degrade-gracefully behaviour (zero values, no panic).

func d1SslEvenNewHandler(t *testing.T) *SSLAPIHandler {
	t.Helper()
	return NewSSLAPIHandler(&Gateway{dbManager: newSQLMockDBManager(t)})
}

func TestD1SslEvenGetConfigID(t *testing.T) {
	h := d1SslEvenNewHandler(t)
	id := h.getConfigID("example.com")
	if id != 0 {
		t.Errorf("expected 0 when the lookup query fails, got %d", id)
	}
}

func TestD1SslEvenLogEventKnownDomain(t *testing.T) {
	h := d1SslEvenNewHandler(t)
	// getConfigID fails -> configID stays 0; since domain != "" the
	// function returns before attempting the insert. Assert no panic.
	h.logEvent("example.com", "cert_renewed", "info", "renewed ok", map[string]string{"k": "v"})
}

func TestD1SslEvenLogEventEmptyDomain(t *testing.T) {
	h := d1SslEvenNewHandler(t)
	// With domain == "", the early-return guard (configID == 0 && domain
	// != "") is false, so the function proceeds to the INSERT, which also
	// fails against the mock DB and is silently ignored. Assert no panic.
	h.logEvent("", "cert_renewed", "info", "renewed ok", nil)
}

func TestD1SslEvenLogDeployment(t *testing.T) {
	h := d1SslEvenNewHandler(t)
	// getConfigID fails -> configID stays 0 -> function returns early
	// regardless of domain. Assert no panic.
	h.logDeployment("example.com", "renew", "success", "info", "done", 100)
}
