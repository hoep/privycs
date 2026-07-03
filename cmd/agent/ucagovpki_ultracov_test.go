package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// ============================================================================
// Coverage for cmd/agent/openvpn_pki.go
//
// Testable surface without root/network/live-system side effects:
//   - GetPKIPaths: a pure path-builder (fully deterministic).
//   - loadCA:      reads two files via readFileWithSudo (sudo cat / direct cat
//                  when root) and parses them; we drive it with real, in-test
//                  generated PEM material written to a t.TempDir().
//
// Intentionally SKIPPED (call execCommand()/writeFileWithSudo directly, i.e.
// un-injected global exec, needing openssl/openvpn/mkdir/chmod/mv against the
// real system as root): GeneratePKI, createPKIDirectory, generateCA,
// generateServerCert, generateDHParams, generateTLSAuthKey, generateCRL.
// These cannot be mocked (no CommandRunner injection) and would be brittle.
// ============================================================================

// UcAgOvPkiGenCA builds a real self-signed CA certificate and its RSA key,
// returning both plus their PEM encodings. RSA-2048 keeps the test fast.
func UcAgOvPkiGenCA(t *testing.T, commonName string) (*x509.Certificate, *rsa.PrivateKey, []byte, []byte) {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"Privycs OpenVPN"},
			Country:      []string{"DE"},
			CommonName:   commonName,
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(1, 0, 0),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}

	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}
	return cert, key, certPEM, keyPEM
}

// UcAgOvPkiPathsIn returns a PKIPaths pointing every field at files under dir.
func UcAgOvPkiPathsIn(dir string) PKIPaths {
	return PKIPaths{
		BaseDir:                 dir,
		CAKeyPath:               filepath.Join(dir, "ca.key"),
		CACertPath:              filepath.Join(dir, "ca.crt"),
		ServerKeyPath:           filepath.Join(dir, "server.key"),
		ServerCertPath:          filepath.Join(dir, "server.crt"),
		DHParamsPath:            filepath.Join(dir, "dh.pem"),
		TLSAuthKeyPath:          filepath.Join(dir, "ta.key"),
		TLSCryptV2ServerKeyPath: filepath.Join(dir, "tls-crypt-v2-server.key"),
		CRLPath:                 filepath.Join(dir, "crl.pem"),
	}
}

// TestUcAgOvPkiGetPKIPaths verifies the pure path-builder for a single name.
func TestUcAgOvPkiGetPKIPaths(t *testing.T) {
	const iface = "wg-ovpn0"
	p := GetPKIPaths(iface)

	base := "/etc/openvpn/pki/" + iface
	checks := map[string]struct{ got, want string }{
		"BaseDir":                 {p.BaseDir, base},
		"CAKeyPath":               {p.CAKeyPath, base + "/ca.key"},
		"CACertPath":              {p.CACertPath, base + "/ca.crt"},
		"ServerKeyPath":           {p.ServerKeyPath, base + "/server.key"},
		"ServerCertPath":          {p.ServerCertPath, base + "/server.crt"},
		"DHParamsPath":            {p.DHParamsPath, base + "/dh.pem"},
		"TLSAuthKeyPath":          {p.TLSAuthKeyPath, base + "/ta.key"},
		"TLSCryptV2ServerKeyPath": {p.TLSCryptV2ServerKeyPath, base + "/tls-crypt-v2-server.key"},
		"CRLPath":                 {p.CRLPath, base + "/crl.pem"},
	}
	for field, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", field, c.got, c.want)
		}
	}
}

// TestUcAgOvPkiGetPKIPathsVariedNames checks BaseDir composition and that every
// leaf path is nested under BaseDir for a range of interface names.
func TestUcAgOvPkiGetPKIPathsVariedNames(t *testing.T) {
	names := []string{"a", "server-01", "openvpn_main", "tun0"}
	for _, name := range names {
		p := GetPKIPaths(name)
		wantBase := filepath.Join("/etc/openvpn/pki", name)
		if p.BaseDir != wantBase {
			t.Errorf("name %q: BaseDir = %q, want %q", name, p.BaseDir, wantBase)
		}
		leaves := []string{
			p.CAKeyPath, p.CACertPath, p.ServerKeyPath, p.ServerCertPath,
			p.DHParamsPath, p.TLSAuthKeyPath, p.TLSCryptV2ServerKeyPath, p.CRLPath,
		}
		for _, leaf := range leaves {
			if filepath.Dir(leaf) != wantBase {
				t.Errorf("name %q: leaf %q not under BaseDir %q", name, leaf, wantBase)
			}
		}
	}
}

// TestUcAgOvPkiLoadCARoundTrip writes a real CA cert+key to a temp dir and
// verifies loadCA reconstructs the same certificate and private key.
func TestUcAgOvPkiLoadCARoundTrip(t *testing.T) {
	cert, key, certPEM, keyPEM := UcAgOvPkiGenCA(t, "Privycs OpenVPN CA - roundtrip")

	dir := t.TempDir()
	paths := UcAgOvPkiPathsIn(dir)
	if err := os.WriteFile(paths.CACertPath, certPEM, 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	if err := os.WriteFile(paths.CAKeyPath, keyPEM, 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}

	gotCert, gotKey, err := loadCA(paths)
	if err != nil {
		t.Fatalf("loadCA returned error: %v", err)
	}
	if gotCert == nil || gotKey == nil {
		t.Fatal("loadCA returned nil cert or key")
	}
	if gotCert.Subject.CommonName != cert.Subject.CommonName {
		t.Errorf("CommonName = %q, want %q", gotCert.Subject.CommonName, cert.Subject.CommonName)
	}
	if !gotCert.IsCA {
		t.Error("loaded certificate is not marked as CA")
	}
	if gotKey.N.Cmp(key.N) != 0 {
		t.Error("loaded key modulus does not match original")
	}
}

// TestUcAgOvPkiLoadCAMissingCert verifies the read-failure path for the cert.
func TestUcAgOvPkiLoadCAMissingCert(t *testing.T) {
	dir := t.TempDir()
	paths := UcAgOvPkiPathsIn(dir)
	// No files created at all.
	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected error for missing CA certificate, got nil")
	}
}

// TestUcAgOvPkiLoadCABadCertPEM verifies the PEM-decode failure path for cert.
func TestUcAgOvPkiLoadCABadCertPEM(t *testing.T) {
	dir := t.TempDir()
	paths := UcAgOvPkiPathsIn(dir)
	if err := os.WriteFile(paths.CACertPath, []byte("not a pem block"), 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected decode error for garbage CA certificate, got nil")
	}
}

// TestUcAgOvPkiLoadCABadCertBytes verifies x509 parse failure: a well-formed
// PEM block whose bytes are not a valid DER certificate.
func TestUcAgOvPkiLoadCABadCertBytes(t *testing.T) {
	dir := t.TempDir()
	paths := UcAgOvPkiPathsIn(dir)
	bogus := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("bogus-der")})
	if err := os.WriteFile(paths.CACertPath, bogus, 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected parse error for invalid DER certificate, got nil")
	}
}

// TestUcAgOvPkiLoadCAMissingKey verifies that a valid cert but absent key file
// still yields an error (the key read failure path).
func TestUcAgOvPkiLoadCAMissingKey(t *testing.T) {
	_, _, certPEM, _ := UcAgOvPkiGenCA(t, "Privycs OpenVPN CA - nokey")
	dir := t.TempDir()
	paths := UcAgOvPkiPathsIn(dir)
	if err := os.WriteFile(paths.CACertPath, certPEM, 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	// Key file intentionally not created.
	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected error for missing CA key, got nil")
	}
}

// TestUcAgOvPkiLoadCABadKeyPEM verifies the PEM-decode failure path for the key
// (valid cert present so we reach the key stage).
func TestUcAgOvPkiLoadCABadKeyPEM(t *testing.T) {
	_, _, certPEM, _ := UcAgOvPkiGenCA(t, "Privycs OpenVPN CA - badkeypem")
	dir := t.TempDir()
	paths := UcAgOvPkiPathsIn(dir)
	if err := os.WriteFile(paths.CACertPath, certPEM, 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	if err := os.WriteFile(paths.CAKeyPath, []byte("still not a pem"), 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}
	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected decode error for garbage CA key, got nil")
	}
}

// TestUcAgOvPkiLoadCABadKeyBytes verifies ParsePKCS1PrivateKey failure: a
// well-formed key PEM block whose bytes are not a PKCS1 key.
func TestUcAgOvPkiLoadCABadKeyBytes(t *testing.T) {
	_, _, certPEM, _ := UcAgOvPkiGenCA(t, "Privycs OpenVPN CA - badkeybytes")
	dir := t.TempDir()
	paths := UcAgOvPkiPathsIn(dir)
	if err := os.WriteFile(paths.CACertPath, certPEM, 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	bogus := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: []byte("not-pkcs1")})
	if err := os.WriteFile(paths.CAKeyPath, bogus, 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}
	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected parse error for invalid PKCS1 key, got nil")
	}
}
