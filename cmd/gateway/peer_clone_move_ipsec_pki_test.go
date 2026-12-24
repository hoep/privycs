package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestDeriveTwinLocalID locks in the twin IKE-identity derivation, in
// particular that the clone identity is re-homed onto the clone endpoint's
// OWN domain (its public_fqdn) instead of inheriting the source domain — the
// root cause of the iOS/macOS IKE_AUTH identity mismatch on cloned IPSec
// interfaces (e.g. ipsShield2 on a notrust endpoint kept ipsShield1's
// zerotrust domain).
func TestDeriveTwinLocalID(t *testing.T) {
	tests := []struct {
		name          string
		srcLocalID    string
		srcIfaceName  string
		cloneIface    string
		clonePublicFQ string
		want          string
	}{
		{
			name:          "re-homes domain onto clone public_fqdn (the bug fix)",
			srcLocalID:    "ipsShield1.vpn1.example.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "vpn2.example.com",
			want:          "ipsShield2.vpn2.example.com",
		},
		{
			// Regression: re-running the derivation on an already-repointed
			// local_id must NOT drift back to the source domain. The fqdn
			// path ignores the source domain entirely, so it stays stable.
			name:          "idempotent: already-repointed stays on notrust",
			srcLocalID:    "ipsShield2.vpn2.example.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "vpn2.example.com",
			want:          "ipsShield2.vpn2.example.com",
		},
		{
			name:          "public_fqdn already carries iface prefix -> no doubling",
			srcLocalID:    "ipsShield1.vpn1.example.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "ipsShield2.vpn2.example.com",
			want:          "ipsShield2.vpn2.example.com",
		},
		{
			// IP endpoint: "<iface>.<ip>" would be malformed, so fall back to
			// the interface-name prefix swap (keeps source domain).
			name:          "IP endpoint falls back to prefix swap",
			srcLocalID:    "ipsShield1.vpn1.example.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "203.0.113.5",
			want:          "ipsShield2.vpn1.example.com",
		},
		{
			name:          "no public_fqdn falls back to prefix swap",
			srcLocalID:    "ipsShield1.vpn1.example.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "",
			want:          "ipsShield2.vpn1.example.com",
		},
		{
			name:          "no public_fqdn, non-prefixed source -> prepend clone name",
			srcLocalID:    "vpn.privycs.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "",
			want:          "ipsShield2.vpn.privycs.com",
		},
		{
			name:          "empty source local_id returns empty",
			srcLocalID:    "",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "vpn2.example.com",
			want:          "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := deriveTwinLocalID(tc.srcLocalID, tc.srcIfaceName, tc.cloneIface, tc.clonePublicFQ)
			if got != tc.want {
				t.Errorf("deriveTwinLocalID(%q,%q,%q,%q) = %q, want %q",
					tc.srcLocalID, tc.srcIfaceName, tc.cloneIface, tc.clonePublicFQ, got, tc.want)
			}
		})
	}
}

// TestDeriveTwinLocalID_DistinctFromClientIDs is a sanity guard for the
// ipsec_validation.go rule that local_id must differ from any connection
// remote_id (client identity). The re-homed server identity is a host FQDN;
// client identities are user@domain — they never collide.
func TestDeriveTwinLocalID_DistinctFromClientIDs(t *testing.T) {
	localID := deriveTwinLocalID("ipsShield1.vpn1.example.com",
		"ipsShield1", "ipsShield2", "vpn2.example.com")
	for _, clientID := range []string{
		"test-android-shielded@example.com",
		"workstation-shielded@privycs.com",
	} {
		if localID == clientID {
			t.Errorf("twin local_id %q collides with client remote_id %q", localID, clientID)
		}
	}
}

// TestTwinCAName_DerivesDistinctLabel locks in deriveTwinCAName: the
// operator-facing CA *label* must be re-homed onto the clone interface name so
// it is visibly distinct from the source's CA label (e.g. "ipsShield1-CA" ->
// "ipsShield2-CA"). A label collision is cosmetic, but a label that still reads
// "ipsShield1-CA" on the twin agent is the exact operator-confusion the
// derivation exists to prevent. The X.509 Subject CN inside the PEM is NOT this
// value (verified separately by the clone path keeping the cert verbatim).
func TestTwinCAName_DerivesDistinctLabel(t *testing.T) {
	tests := []struct {
		name       string
		srcCAName  string
		srcIface   string
		cloneIface string
		want       string
	}{
		{
			name:       "prefix substitution re-homes the label",
			srcCAName:  "ipsShield1-CA",
			srcIface:   "ipsShield1",
			cloneIface: "ipsShield2",
			want:       "ipsShield2-CA",
		},
		{
			name:       "no prefix match -> prepend clone iface (still distinct)",
			srcCAName:  "shared-CA",
			srcIface:   "ipsShield1",
			cloneIface: "ipsShield2",
			want:       "ipsShield2-shared-CA",
		},
		{
			name:       "same source/clone iface name -> unchanged",
			srcCAName:  "ipsShield1-CA",
			srcIface:   "ipsShield1",
			cloneIface: "ipsShield1",
			want:       "ipsShield1-CA",
		},
		{
			name:       "empty source iface -> unchanged",
			srcCAName:  "ipsShield1-CA",
			srcIface:   "",
			cloneIface: "ipsShield2",
			want:       "ipsShield1-CA",
		},
		{
			name:       "empty source CA name -> empty",
			srcCAName:  "",
			srcIface:   "ipsShield1",
			cloneIface: "ipsShield2",
			want:       "",
		},
		{
			name:       "empty clone iface -> unchanged source name",
			srcCAName:  "ipsShield1-CA",
			srcIface:   "ipsShield1",
			cloneIface: "",
			want:       "ipsShield1-CA",
		},
		{
			name:       "whitespace is trimmed before derivation",
			srcCAName:  "  ipsShield1-CA ",
			srcIface:   " ipsShield1 ",
			cloneIface: " ipsShield2 ",
			want:       "ipsShield2-CA",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := deriveTwinCAName(tc.srcCAName, tc.srcIface, tc.cloneIface)
			if got != tc.want {
				t.Errorf("deriveTwinCAName(%q,%q,%q) = %q, want %q",
					tc.srcCAName, tc.srcIface, tc.cloneIface, got, tc.want)
			}
			// Security/UX property: when both inputs are present and differ,
			// the derived label must never remain byte-identical to a source
			// label that carried the source iface prefix.
			if tc.srcIface != "" && tc.cloneIface != "" && tc.srcIface != tc.cloneIface &&
				stringsHasPrefixTrim(tc.srcCAName, tc.srcIface) && got == trimSpace(tc.srcCAName) {
				t.Errorf("derived label %q is still the source label for distinct ifaces", got)
			}
		})
	}
}

// stringsHasPrefixTrim / trimSpace are tiny local helpers so the test does not
// re-import strings just for two calls (keeps the import list minimal).
func stringsHasPrefixTrim(s, prefix string) bool {
	s, prefix = trimSpace(s), trimSpace(prefix)
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}

// TestSqlNullIfEmpty verifies the optional-column writer: an empty string must
// become a SQL NULL (not a literal empty string), otherwise a twin with no
// derivable local_id would write an empty string and break strongSwan's
// identity match.
func TestSqlNullIfEmpty(t *testing.T) {
	if ns := sqlNullIfEmpty(""); ns.Valid {
		t.Errorf("sqlNullIfEmpty(\"\") = %+v, want NULL (Valid=false)", ns)
	}
	ns := sqlNullIfEmpty("ipsShield2.vpn2.example.com")
	if !ns.Valid || ns.String != "ipsShield2.vpn2.example.com" {
		t.Errorf("sqlNullIfEmpty(non-empty) = %+v, want Valid string", ns)
	}
}

// TestDecryptIPSecKey_PEMPassthrough verifies the tolerant key accessor: a
// not-yet-migrated plaintext PEM (or an empty value) is returned unchanged
// WITHOUT touching the agentKeyManager. This is the path exercised by the twin
// clone for un-enveloped source rows, so it must be safe on a Gateway with no
// key manager wired.
func TestDecryptIPSecKey_PEMPassthrough(t *testing.T) {
	g := &Gateway{} // no agentKeyManager: must not be dereferenced on these paths
	pem := "-----BEGIN PRIVATE KEY-----\nMIIBVwIBADAN\n-----END PRIVATE KEY-----\n"
	got, err := g.decryptIPSecKey("agent-1", pem)
	if err != nil {
		t.Fatalf("decryptIPSecKey(PEM) error: %v", err)
	}
	if got != pem {
		t.Errorf("decryptIPSecKey passthrough = %q, want verbatim PEM", got)
	}
	if got, err := g.decryptIPSecKey("agent-1", ""); err != nil || got != "" {
		t.Errorf("decryptIPSecKey(\"\") = (%q,%v), want (\"\",nil)", got, err)
	}
	// agentID empty + non-PEM blob: returned as-is (no manager call).
	if got, _ := g.decryptIPSecKey("", "not-a-pem-blob"); got != "not-a-pem-blob" {
		t.Errorf("decryptIPSecKey(empty-agent) = %q, want raw blob", got)
	}
}

// TestCloneIPSecCertUnderCA_VerbatimCopy drives the full DB round-trip of
// cloneIPSecCertUnderCA against a mocked DB. Per the doc comment on
// cloneIPSecPKIForInterface, per-connection remote/client certs ARE cloned
// VERBATIM (one .sswan must validate against either server). This test pins
// that documented behavior:
//
//   - the plaintext key returned for agent deploy equals the source key
//     (verbatim copy is intentional for client certs), AND
//   - the INSERT...SELECT re-parents under newCAID and re-stores the key.
//
// The target agent for the new CA is mocked empty, so encryptIPSecKey is a
// no-op passthrough and no real agentKeyManager is required.
func TestCloneIPSecCertUnderCA_VerbatimCopy(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{}

	const (
		srcCertID = 41
		newCAID   = 7
		newCertID = 99
	)
	srcCertPEM := "-----BEGIN CERTIFICATE-----\nCLIENTCERT\n-----END CERTIFICATE-----\n"
	srcKeyPEM := "-----BEGIN PRIVATE KEY-----\nCLIENTKEY\n-----END PRIVATE KEY-----\n"
	fp := "" // force the PEM-based idempotency probe

	// GetSourceIPSecCertForCloneRow runs first in cloneIPSecCertUnderCA.
	mock.ExpectQuery(`SELECT c.certificate_pem.*FROM ipsec_certificates c`).
		WithArgs(srcCertID).
		WillReturnRows(sqlmock.NewRows([]string{
			"certificate_pem", "private_key_encrypted", "certificate_type",
			"common_name", "fingerprint_sha256", "agent_id",
		}).AddRow(srcCertPEM, srcKeyPEM, "client", "test-android-shielded@example.com", fp, "src-agent"))

	// ipsecAgentIDForCA: resolve owning agent of newCAID -> empty (passthrough).
	mock.ExpectQuery(`SELECT agent_id FROM ipsec_certificate_authorities WHERE id = \$1`).
		WithArgs(newCAID).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow(""))

	// Idempotency: no fingerprint -> PEM probe returns no rows.
	mock.ExpectQuery(`SELECT id FROM ipsec_certificates\s+WHERE ca_id = \$1 AND certificate_pem = \$2`).
		WithArgs(newCAID, srcCertPEM).
		WillReturnError(sql.ErrNoRows)

	// InsertCloneIPSecCertRow: re-parent under newCAID, re-store key, RETURNING id.
	mock.ExpectQuery(`INSERT INTO ipsec_certificates`).
		WithArgs(newCAID, srcKeyPEM, srcCertID).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(newCertID))

	id, certPEM, keyPEM, certType, cn, err := g.cloneIPSecCertUnderCA(context.Background(), db, srcCertID, newCAID)
	if err != nil {
		t.Fatalf("cloneIPSecCertUnderCA error: %v", err)
	}
	if id != newCertID {
		t.Errorf("new cert id = %d, want %d", id, newCertID)
	}
	if certPEM != srcCertPEM {
		t.Errorf("cert PEM not verbatim: got %q", certPEM)
	}
	// SECURITY-relevant property: client cert key is intentionally copied
	// verbatim for deploy (documented). Assert the contract explicitly so a
	// future change that silently regenerates the key trips this test.
	if keyPEM != srcKeyPEM {
		t.Errorf("deploy key not the source key: got %q want %q (verbatim client-cert clone is the documented contract)", keyPEM, srcKeyPEM)
	}
	if certType != "client" || cn != "test-android-shielded@example.com" {
		t.Errorf("type/cn = %q/%q, want client/test-android-shielded@example.com", certType, cn)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet DB expectations: %v", err)
	}
}

// TestCloneIPSecCertUnderCA_IdempotentByFingerprint verifies that an
// already-cloned cert (same fingerprint under newCAID) is reused, NOT
// duplicated -- the autosync engine calls this repeatedly.
func TestCloneIPSecCertUnderCA_IdempotentByFingerprint(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{}

	const (
		srcCertID = 41
		newCAID   = 7
		existing  = 88
	)
	srcCertPEM := "-----BEGIN CERTIFICATE-----\nCLIENTCERT\n-----END CERTIFICATE-----\n"
	srcKeyPEM := "-----BEGIN PRIVATE KEY-----\nCLIENTKEY\n-----END PRIVATE KEY-----\n"
	fp := "sha256:deadbeef"

	mock.ExpectQuery(`SELECT c.certificate_pem.*FROM ipsec_certificates c`).
		WithArgs(srcCertID).
		WillReturnRows(sqlmock.NewRows([]string{
			"certificate_pem", "private_key_encrypted", "certificate_type",
			"common_name", "fingerprint_sha256", "agent_id",
		}).AddRow(srcCertPEM, srcKeyPEM, "client", "cn@privycs.com", fp, "src-agent"))

	mock.ExpectQuery(`SELECT agent_id FROM ipsec_certificate_authorities WHERE id = \$1`).
		WithArgs(newCAID).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow(""))

	// Fingerprint probe HITS -> reuse, no INSERT expected.
	mock.ExpectQuery(`SELECT id FROM ipsec_certificates\s+WHERE ca_id = \$1 AND fingerprint_sha256 = \$2`).
		WithArgs(newCAID, fp).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(existing))
	// Revoked there when the client left: valid again, as the source is.
	mock.ExpectExec(`UPDATE ipsec_certificates SET revoked = false.*s\.revoked = false`).
		WithArgs(existing, srcCertID).WillReturnResult(sqlmock.NewResult(0, 1))

	id, _, keyPEM, _, _, err := g.cloneIPSecCertUnderCA(context.Background(), db, srcCertID, newCAID)
	if err != nil {
		t.Fatalf("cloneIPSecCertUnderCA error: %v", err)
	}
	if id != existing {
		t.Errorf("idempotent reuse id = %d, want existing %d", id, existing)
	}
	if keyPEM != srcKeyPEM {
		t.Errorf("reused-path deploy key = %q, want source key", keyPEM)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet DB expectations (an unexpected INSERT means non-idempotent): %v", err)
	}
}
