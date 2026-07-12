package main

// Tests for ipsec_public_cert_provisioner.go.
//
// SECURITY-CRITICAL focus: the per-interface public-cert hostname (SAN) scheme.
// The provisioner sets public_cert_domain == local_id == "<lowercase-iface>.
// <lowercase-agent-fqdn>". This exact value becomes the cert SAN, the IKE
// remote.addr and the remote.id; any divergence breaks Apple / strongSwan trust
// (the client rejects the server cert). These tests assert the ACTUAL computed
// hostname and the (re)provision DECISION for representative inputs and edge
// cases (empty FQDN, IP-literal FQDN, uppercase, already-aligned).
//
// Pure/decision logic covered without live deps:
//   - reconcileIPSecPublicCerts: SAN construction + skip-if-empty/IP + write-only-
//     when-differing decision, driven through a sqlmock DB. The downstream
//     ensureIPSecPublicCert fails fast (agent not connected) and is logged/
//     skipped, so the SELECT/UPDATE expectations capture the decision cleanly.
//   - loadISRGRootX1: fixed system-trust-store path lookup.
//
// SKIPPED (need live ACME / Cloudflare / sudo / connected agent — not unit-
// testable here): runIKECertbot (sudo certbot), loadCloudflareTokenForIKE
// (needs real ssl_configurations JSONB), ensureIPSecPublicCert end-to-end (sudo
// reads + agent WS), deployIKEPublicCertToAgent (live AgentConnection WS),
// sudoReadFile (sudo cat). The hostname-decision branch of reconcile is still
// fully exercised above.

import (
	"context"
	"os"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/hoep/privycs/pkg/testutil"
)

// reconcileSelectRe matches the interface/agent join SELECT (regexp matcher).
const reconcileSelectRe = `SELECT i\.id, i\.agent_id, i\.interface_name`

// newGatewayWithMockDB builds a Gateway whose dbManager is backed by sqlmock and
// whose agent map is EMPTY — so ensureIPSecPublicCert returns early ("agent not
// connected") after the reconcile UPDATE decision has already executed.
func newGatewayWithMockDB(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}
	return g, mock
}

// reconcileRows builds the reconcile result set.
//
// The production query also projects is_running -- the flag that decides whether a
// hostname change additionally has to re-deploy the interface (so swanctl.conf is
// re-rendered with the new identity). These cases assert only the hostname
// computation and the UPDATE decision, which are independent of it, so the flag is
// pinned to false: a stopped interface takes the UPDATE but no re-deploy, keeping
// the expectation set to exactly the Exec under test. The projection must still
// match column-for-column -- a short row makes rows.Scan fail, and the loop skips
// unscannable rows silently, which would make the whole reconcile look like a no-op.
func reconcileRows(records ...[5]interface{}) *sqlmock.Rows {
	r := sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "public_cert_domain", "public_fqdn", "is_running"})
	for _, rec := range records {
		r.AddRow(rec[0], rec[1], rec[2], rec[3], rec[4], false)
	}
	return r
}

// TestReconcileIPSecPublicCerts_HostnameSchemeAndDecision asserts, per input row,
// the EXACT computed hostname written to BOTH public_cert_domain and local_id,
// and whether an UPDATE is issued at all.
func TestReconcileIPSecPublicCerts_HostnameSchemeAndDecision(t *testing.T) {
	tests := []struct {
		name        string
		iface       string
		current     string // existing public_cert_domain
		fqdn        string // agent public_fqdn
		wantUpdate  bool
		wantDesired string // exact value expected for BOTH $1 columns
	}{
		{
			name:        "fresh assignment lowercases iface and dots into fqdn",
			iface:       "ipsec0",
			current:     "",
			fqdn:        "vpn.example.com",
			wantUpdate:  true,
			wantDesired: "ipsec0.vpn.example.com",
		},
		{
			name:        "uppercase interface and fqdn are both lowercased",
			iface:       "IPSec1",
			current:     "",
			fqdn:        "VPN.Example.COM",
			wantUpdate:  true,
			wantDesired: "ipsec1.vpn.example.com",
		},
		{
			name:        "already aligned -> no UPDATE (idempotent)",
			iface:       "ipsec0",
			current:     "ipsec0.vpn.example.com",
			fqdn:        "vpn.example.com",
			wantUpdate:  false,
			wantDesired: "ipsec0.vpn.example.com",
		},
		{
			name:        "stale current value -> realign with UPDATE",
			iface:       "ipsec0",
			current:     "old.stale.example.com",
			fqdn:        "vpn.example.com",
			wantUpdate:  true,
			wantDesired: "ipsec0.vpn.example.com",
		},
		{
			name:       "empty fqdn -> skipped entirely, no UPDATE",
			iface:      "ipsec0",
			current:    "",
			fqdn:       "",
			wantUpdate: false,
		},
		{
			name:       "IPv4-literal fqdn -> skipped (self-signed cert kept)",
			iface:      "ipsec0",
			current:    "",
			fqdn:       "203.0.113.10",
			wantUpdate: false,
		},
		{
			name:       "IPv6-literal fqdn -> skipped (self-signed cert kept)",
			iface:      "ipsec0",
			current:    "",
			fqdn:       "2001:db8::1",
			wantUpdate: false,
		},
		{
			name:        "fqdn with surrounding whitespace is trimmed before build",
			iface:       "  ipsec2  ",
			current:     "",
			fqdn:        "  vpn.example.com  ",
			wantUpdate:  true,
			wantDesired: "ipsec2.vpn.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, mock := newGatewayWithMockDB(t)

			mock.ExpectQuery(reconcileSelectRe).
				WillReturnRows(reconcileRows([5]interface{}{1, "agent-A", tt.iface, tt.current, tt.fqdn}))

			if tt.wantUpdate {
				// Assert the EXACT desired hostname is written to BOTH columns
				// ($1 used twice: public_cert_domain = $1, local_id = $1) and the
				// row id ($2). This is the core SAN-scheme assertion.
				mock.ExpectExec(`UPDATE ipsec_interfaces SET public_cert_domain = \$1, local_id = \$1 WHERE id = \$2`).
					WithArgs(tt.wantDesired, 1).
					WillReturnResult(sqlmock.NewResult(0, 1))
			}
			// No agent is connected -> ensureIPSecPublicCert returns early; no
			// further DB calls expected. If wantUpdate is false, expecting no
			// ExpectExec means an unexpected UPDATE would fail ExpectationsWereMet.

			g.reconcileIPSecPublicCerts(context.Background())

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("sqlmock expectations: %v", err)
			}
		})
	}
}

// TestReconcileIPSecPublicCerts_MultiInterfacePerAgent verifies distinct
// interfaces on the same agent get distinct subdomains (never colliding on the
// apex) — the property that lets multiple IPSec interfaces share one agent FQDN.
func TestReconcileIPSecPublicCerts_MultiInterfacePerAgent(t *testing.T) {
	g, mock := newGatewayWithMockDB(t)

	mock.ExpectQuery(reconcileSelectRe).WillReturnRows(reconcileRows(
		[5]interface{}{10, "agent-A", "ipsec0", "", "vpn.example.com"},
		[5]interface{}{11, "agent-A", "ipsec1", "", "vpn.example.com"},
	))
	mock.ExpectExec(`UPDATE ipsec_interfaces SET public_cert_domain = \$1, local_id = \$1 WHERE id = \$2`).
		WithArgs("ipsec0.vpn.example.com", 10).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE ipsec_interfaces SET public_cert_domain = \$1, local_id = \$1 WHERE id = \$2`).
		WithArgs("ipsec1.vpn.example.com", 11).
		WillReturnResult(sqlmock.NewResult(0, 1))

	g.reconcileIPSecPublicCerts(context.Background())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations: %v", err)
	}
}

// TestReconcileIPSecPublicCerts_NilDB is a guard: a nil DB must return cleanly,
// never panic.
func TestReconcileIPSecPublicCerts_NilDB(t *testing.T) {
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: nil}}}
	g.reconcileIPSecPublicCerts(context.Background()) // must not panic
}

// TestReconcileIPSecPublicCerts_QueryError exercises the error branch (query
// fails -> log + return, no panic).
func TestReconcileIPSecPublicCerts_QueryError(t *testing.T) {
	g, mock := newGatewayWithMockDB(t)
	mock.ExpectQuery(reconcileSelectRe).WillReturnError(os.ErrClosed)
	g.reconcileIPSecPublicCerts(context.Background())
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations: %v", err)
	}
}

// TestLoadISRGRootX1 asserts the fixed-path lookup behaves correctly on the host:
// either it finds a non-empty PEM at one of the known trust-store paths, or it
// returns the documented "not found" error. Either way it must be self-
// consistent and never return a non-empty string with a non-nil error.
func TestLoadISRGRootX1(t *testing.T) {
	pem, err := loadISRGRootX1()

	knownPaths := []string{
		"/etc/ssl/certs/ISRG_Root_X1.pem",
		"/usr/share/ca-certificates/mozilla/ISRG_Root_X1.crt",
		"/etc/pki/tls/certs/ISRG_Root_X1.pem",
	}
	anyPresent := false
	for _, p := range knownPaths {
		if b, rerr := os.ReadFile(p); rerr == nil && len(b) > 0 {
			anyPresent = true
			break
		}
	}

	if anyPresent {
		if err != nil {
			t.Fatalf("a known ISRG path exists but loadISRGRootX1 returned error: %v", err)
		}
		if pem == "" {
			t.Errorf("loadISRGRootX1 returned empty PEM despite a present trust-store file")
		}
	} else {
		if err == nil {
			t.Errorf("no known ISRG path present yet loadISRGRootX1 returned nil error (pem len=%d)", len(pem))
		}
		if pem != "" {
			t.Errorf("loadISRGRootX1 returned non-empty PEM (%d bytes) with error path", len(pem))
		}
	}
}
