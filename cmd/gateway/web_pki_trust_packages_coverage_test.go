package main

import (
	"bytes"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"
)

// wptpTestCA builds a WebCA with a real ECDSA P-384 CA certificate for use in
// trust-package generation tests. Distinct prefix (wptp) to avoid colliding
// with helpers in web_pki_crypto_coverage_test.go (wpcov).
func wptpTestCA(t *testing.T) *WebCA {
	t.Helper()
	certPEM, keyPEM, expiresAt, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("failed to build test CA: %v", err)
	}
	return &WebCA{
		ID:                7,
		CommonName:        "Privycs Web CA Test",
		CACertPEM:         certPEM,
		CAKeyPEM:          keyPEM,
		KeyType:           "ecdsa",
		ExpiresAt:         expiresAt,
		FingerprintSHA256: "AA:BB:CC:DD",
	}
}

func TestWptpBuildTrustPackageData(t *testing.T) {
	ca := wptpTestCA(t)
	suffixes := []string{"branchsite.vpn", "homesite.vpn"}

	data := buildTrustPackageData(ca, suffixes)

	if data.CACertPEM != ca.CACertPEM {
		t.Errorf("CACertPEM not passed through")
	}
	if data.CACommonName != "Privycs Web CA Test" {
		t.Errorf("CACommonName = %q, want %q", data.CACommonName, "Privycs Web CA Test")
	}
	if data.Fingerprint != "AA:BB:CC:DD" {
		t.Errorf("Fingerprint = %q", data.Fingerprint)
	}
	if data.SuffixesJoined != "branchsite.vpn homesite.vpn" {
		t.Errorf("SuffixesJoined = %q", data.SuffixesJoined)
	}
	if data.SuffixesQuoted != `"branchsite.vpn", "homesite.vpn"` {
		t.Errorf("SuffixesQuoted = %q", data.SuffixesQuoted)
	}
	if data.SuffixesSingleQuoted != `'branchsite.vpn', 'homesite.vpn'` {
		t.Errorf("SuffixesSingleQuoted = %q", data.SuffixesSingleQuoted)
	}
	if len(data.DomainSuffixes) != 2 {
		t.Errorf("DomainSuffixes len = %d, want 2", len(data.DomainSuffixes))
	}
	// ProfileUUID and CAUUID are deterministic SHA1-based UUIDs (non-empty).
	if data.ProfileUUID == "" || data.CAUUID == "" {
		t.Errorf("UUIDs must be populated: profile=%q ca=%q", data.ProfileUUID, data.CAUUID)
	}
	if data.ProfileUUID == data.CAUUID {
		t.Errorf("ProfileUUID and CAUUID must differ")
	}

	// The DER base64 should decode back into a parseable certificate matching
	// the CA cert PEM block.
	derBytes, derErr := base64.StdEncoding.DecodeString(data.CACertBase64)
	if derErr != nil {
		t.Fatalf("CACertBase64 is not valid base64: %v", derErr)
	}
	if _, err := x509.ParseCertificate(derBytes); err != nil {
		t.Errorf("CACertBase64 did not decode to a valid certificate: %v", err)
	}
}

func TestWptpBuildTrustPackageDataDeterministicUUIDs(t *testing.T) {
	ca := wptpTestCA(t)
	a := buildTrustPackageData(ca, []string{"a.vpn"})
	b := buildTrustPackageData(ca, []string{"b.vpn"})
	// UUIDs are derived from fixed seed strings, independent of suffixes/CA.
	if a.ProfileUUID != b.ProfileUUID {
		t.Errorf("ProfileUUID must be stable: %q vs %q", a.ProfileUUID, b.ProfileUUID)
	}
	if a.CAUUID != b.CAUUID {
		t.Errorf("CAUUID must be stable: %q vs %q", a.CAUUID, b.CAUUID)
	}
}

func TestWptpBuildTrustPackageDataInvalidPEM(t *testing.T) {
	ca := &WebCA{CommonName: "broken", CACertPEM: "not-a-pem-block"}
	data := buildTrustPackageData(ca, []string{"x.vpn"})
	// pem.Decode returns nil for garbage, so CACertBase64 stays empty.
	if data.CACertBase64 != "" {
		t.Errorf("CACertBase64 should be empty for invalid PEM, got %q", data.CACertBase64)
	}
	if data.CACertPEM != "not-a-pem-block" {
		t.Errorf("CACertPEM should be passed through unchanged")
	}
}

func TestWptpBuildTrustPackageDataEmptySuffixes(t *testing.T) {
	ca := wptpTestCA(t)
	data := buildTrustPackageData(ca, nil)
	if data.SuffixesJoined != "" {
		t.Errorf("SuffixesJoined should be empty, got %q", data.SuffixesJoined)
	}
	if data.SuffixesQuoted != "" {
		t.Errorf("SuffixesQuoted should be empty, got %q", data.SuffixesQuoted)
	}
	if len(data.DomainSuffixes) != 0 {
		t.Errorf("DomainSuffixes should be empty")
	}
}

func TestWptpGenerateIOSTrustPackage(t *testing.T) {
	ca := wptpTestCA(t)
	out, err := GenerateIOSTrustPackage(ca, []string{"branchsite.vpn"})
	if err != nil {
		t.Fatalf("GenerateIOSTrustPackage returned error: %v", err)
	}
	s := string(out)
	// In the test environment the signing cert files do not exist, so
	// signMobileConfig returns the unsigned XML profile verbatim.
	if !strings.Contains(s, "<?xml version=\"1.0\"") {
		t.Errorf("expected XML plist output, got: %.80q", s)
	}
	if !strings.Contains(s, "com.apple.security.root") {
		t.Errorf("expected root cert payload type in output")
	}
	if !strings.Contains(s, "Privycs Web CA Test") {
		t.Errorf("expected CA common name in output")
	}
	if !strings.Contains(s, "*.branchsite.vpn") {
		t.Errorf("expected suffix reference in output")
	}
}

func TestWptpGenerateWindowsTrustPackageCRLF(t *testing.T) {
	ca := wptpTestCA(t)
	out, err := GenerateWindowsTrustPackage(ca, []string{"branchsite.vpn"})
	if err != nil {
		t.Fatalf("GenerateWindowsTrustPackage returned error: %v", err)
	}
	s := string(out)
	if !strings.HasPrefix(s, "@echo off") {
		t.Errorf("expected batch header, got: %.40q", s)
	}
	// Output must use CRLF line endings, never a bare LF.
	if !strings.Contains(s, "\r\n") {
		t.Errorf("expected CRLF line endings in Windows package")
	}
	if bytes.Contains(out, []byte("\n")) {
		// Every \n must be preceded by \r.
		for i, b := range out {
			if b == '\n' && (i == 0 || out[i-1] != '\r') {
				t.Errorf("found bare LF at offset %d (not preceded by CR)", i)
				break
			}
		}
	}
	if !strings.Contains(s, "'branchsite.vpn'") {
		t.Errorf("expected single-quoted suffix for DNS suffix list")
	}
}

func TestWptpGenerateLinuxTrustPackage(t *testing.T) {
	ca := wptpTestCA(t)
	out, err := GenerateLinuxTrustPackage(ca, []string{"branchsite.vpn", "homesite.vpn"})
	if err != nil {
		t.Fatalf("GenerateLinuxTrustPackage returned error: %v", err)
	}
	s := string(out)
	if !strings.HasPrefix(s, "#!/bin/bash") {
		t.Errorf("expected bash shebang, got: %.40q", s)
	}
	// The full CA PEM is embedded for system trust store install.
	if !strings.Contains(s, ca.CACertPEM) {
		t.Errorf("expected CA PEM embedded in Linux script")
	}
	// Space-joined suffixes feed the DNS search Domains= line.
	if !strings.Contains(s, "branchsite.vpn homesite.vpn") {
		t.Errorf("expected space-joined suffixes in Linux script")
	}
}

func TestWptpGenerateAndroidTrustPackage(t *testing.T) {
	ca := wptpTestCA(t)
	out, err := GenerateAndroidTrustPackage(ca)
	if err != nil {
		t.Fatalf("GenerateAndroidTrustPackage returned error: %v", err)
	}
	// Output is the raw DER bytes of the CA certificate.
	cert, parseErr := x509.ParseCertificate(out)
	if parseErr != nil {
		t.Fatalf("Android package is not a valid DER certificate: %v", parseErr)
	}
	if cert.Subject.CommonName == "" {
		t.Errorf("parsed certificate has empty subject CN")
	}
	// Confirm the DER matches the PEM block bytes.
	block, _ := pem.Decode([]byte(ca.CACertPEM))
	if block == nil {
		t.Fatal("test CA PEM did not decode")
	}
	if !bytes.Equal(out, block.Bytes) {
		t.Errorf("Android DER bytes do not match CA PEM DER bytes")
	}
}

func TestWptpGenerateAndroidTrustPackageInvalidPEM(t *testing.T) {
	ca := &WebCA{CACertPEM: "garbage, not pem"}
	out, err := GenerateAndroidTrustPackage(ca)
	if err == nil {
		t.Fatalf("expected error for invalid PEM, got nil")
	}
	if out != nil {
		t.Errorf("expected nil output on error, got %d bytes", len(out))
	}
	if !strings.Contains(err.Error(), "failed to decode CA PEM") {
		t.Errorf("unexpected error message: %v", err)
	}
}
