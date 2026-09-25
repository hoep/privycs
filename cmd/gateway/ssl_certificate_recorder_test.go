package main

import (
	"os"
	"strings"
	"testing"
)

// The SSL subsystem read seven database objects and only ssl_configurations existed.
// Certificate facts -- validity, issuer, expiry -- lived on disk and were parsed per
// request, so nothing else could use them. The worst consequence was not the three
// endpoints returning 500: expiry monitoring selected ssl_configurations.updated_at and
// scanned it as the expiry date. Measured on this installation, updated_at was
// 2026-08-04 while the certificate expired 2026-11-02 -- a live certificate read as
// having lapsed 52 days earlier, and the one lapsing in 38 was invisible.
//
// These tests pin the pieces that keep that from returning.

// TestExpiryQueryReadsTheCertificateNotTheConfigRow is the important one.
func TestExpiryQueryReadsTheCertificateNotTheConfigRow(t *testing.T) {
	src, err := os.ReadFile("../../internal/gateway/repository/ssl_health_sqlimpl.go")
	if err != nil {
		t.Skipf("repository source not reachable: %v", err)
	}
	text := string(src)

	idx := strings.Index(text, "func (r *SSLHealthSQL) ListActiveCertsRows(")
	if idx < 0 {
		t.Fatal("ListActiveCertsRows not found")
	}
	body := text[idx:]
	if end := strings.Index(body, "\n}"); end > 0 {
		body = body[:end]
	}

	if strings.Contains(body, "SELECT domain, updated_at") {
		t.Error("the expiry query selects ssl_configurations.updated_at again; that is " +
			"the row's last-modified timestamp, not when the certificate expires")
	}
	if !strings.Contains(body, "cert.expires_at") {
		t.Error("the expiry query does not read expires_at from ssl_certificates")
	}
	if !strings.Contains(body, "ssl_certificates") {
		t.Error("the expiry query does not join ssl_certificates, the only place " +
			"holding a real expiry date")
	}
}

// TestCertificateCheckRefreshesInventoryFirst: reading ssl_certificates is only
// meaningful if something has written it. The hourly monitor is where that happens.
func TestCertificateCheckRefreshesInventoryFirst(t *testing.T) {
	src, err := os.ReadFile("notification_health_monitor.go")
	if err != nil {
		t.Fatalf("read notification_health_monitor.go: %v", err)
	}
	text := string(src)

	idx := strings.Index(text, "func (h *HealthMonitor) checkCertificates()")
	if idx < 0 {
		t.Fatal("checkCertificates not found")
	}
	body := text[idx:]
	if end := strings.Index(body, "\nfunc "); end > 0 {
		body = body[:end]
	}

	record := strings.Index(body, "recordCertificateInventory(")
	query := strings.Index(body, "ListActiveCertsRows(")
	if record < 0 {
		t.Fatal("checkCertificates does not refresh the inventory; it would read " +
			"whatever was last recorded, or nothing at all")
	}
	if query < 0 {
		t.Fatal("checkCertificates no longer queries the certificates")
	}
	if record > query {
		t.Error("the inventory is refreshed after it is read; the check would use " +
			"stale data on every run and empty data on the first")
	}
}

// TestSSLWriteFailuresAreLogged covers why the missing tables went unnoticed for so
// long. Thirty-five call sites wrote into them through two helpers that discarded the
// error with `_, _ =`, so "relation does not exist" was thrown away every time.
func TestSSLWriteFailuresAreLogged(t *testing.T) {
	src, err := os.ReadFile("ssl_events.go")
	if err != nil {
		t.Fatalf("read ssl_events.go: %v", err)
	}
	text := string(src)

	if strings.Contains(text, "_, _ = h.getDB().ExecContext") {
		t.Error("an SSL write still discards its error; a missing table or a failed " +
			"insert leaves no trace, which is how the whole subsystem stayed invisible")
	}
	for _, fn := range []string{"logEvent", "logDeployment"} {
		idx := strings.Index(text, "func (h *SSLAPIHandler) "+fn+"(")
		if idx < 0 {
			t.Errorf("%s not found", fn)
			continue
		}
		body := text[idx:]
		if end := strings.Index(body, "\n}"); end > 0 {
			body = body[:end]
		}
		if !strings.Contains(body, "logger.Warning") {
			t.Errorf("%s does not log a failed write", fn)
		}
	}
}

// TestLineageFromPath covers the certbot naming quirk the recorder has to preserve: the
// lineage directory is not always the domain, which is the whole reason
// parseCertificateForDomain walks up parent domains.
func TestLineageFromPath(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{"/etc/letsencrypt/live/example.com/cert.pem", "example.com"},
		{"/etc/letsencrypt/live/example.com-0001/fullchain.pem", "example.com-0001"},
		{"", ""},
		{"cert.pem", ""},
	} {
		if got := lineageFromPath(tc.path); got != tc.want {
			t.Errorf("lineageFromPath(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

// TestCertificateCoversWildcard: a wildcard certificate is recognised by its DNS names,
// from the same source the status endpoint uses.
func TestCertificateCoversWildcard(t *testing.T) {
	if !certificateCoversWildcard([]string{"example.com", "*.example.com"}) {
		t.Error("a certificate naming *.example.com is a wildcard")
	}
	if certificateCoversWildcard([]string{"example.com", "www.example.com"}) {
		t.Error("named subdomains are not a wildcard")
	}
	if certificateCoversWildcard(nil) {
		t.Error("no names is not a wildcard")
	}
}

// TestSSLPaginationUsesSprintf pins a one-character class of bug that made two
// endpoints fail unconditionally.
//
// Both /ssl/events/{domain} and /ssl/logs/{domain} built their pagination clause as a
// bare string containing "$%d", so the SQL carried that text literally instead of a
// placeholder number and was a syntax error every time. The AND clauses a few lines
// above in the same functions use fmt.Sprintf correctly, which is exactly why the
// omission survived review.
func TestSSLPaginationUsesSprintf(t *testing.T) {
	for _, file := range []string{"ssl_events.go", "ssl_logs.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		text := string(src)

		for _, line := range strings.Split(text, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") {
				continue // the comment describing the bug quotes it
			}
			if !strings.Contains(trimmed, "$%d") {
				continue
			}
			if !strings.Contains(trimmed, "fmt.Sprintf") {
				t.Errorf("%s builds SQL with a literal $%%d and no fmt.Sprintf; the "+
					"placeholder number never gets substituted and the query is a "+
					"syntax error:\n    %s", file, trimmed)
			}
		}
	}
}
