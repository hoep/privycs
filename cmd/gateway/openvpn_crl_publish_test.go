package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"
)

// testOpenVPNCA is a throwaway CA for the CRL tests (generated per test,
// nothing is written or printed).
func testOpenVPNCA(t *testing.T) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	return cert, key
}

func parseTestCRL(t *testing.T, crlPEM string) *x509.RevocationList {
	t.Helper()
	block, _ := pem.Decode([]byte(crlPEM))
	if block == nil || block.Type != "X509 CRL" {
		t.Fatalf("not a PEM CRL (%d bytes)", len(crlPEM))
	}
	list, err := x509.ParseRevocationList(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func crlSerials(list *x509.RevocationList) map[string]bool {
	out := map[string]bool{}
	for _, e := range list.RevokedCertificateEntries {
		out[e.SerialNumber.String()] = true
	}
	return out
}

// The CRL is signed by the CA, so OpenVPN (crl-verify) accepts it.
func TestBuildOpenVPNCRL_SignedByTheCA(t *testing.T) {
	ca, key := testOpenVPNCA(t)
	crlPEM, next, n, err := buildOpenVPNCRL(ca, key, "", []x509.RevocationListEntry{{SerialNumber: big.NewInt(42), RevocationTime: time.Now()}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	list := parseTestCRL(t, crlPEM)
	if err := list.CheckSignatureFrom(ca); err != nil {
		t.Fatalf("CRL not signed by the CA: %v", err)
	}
	if n != 1 || !crlSerials(list)["42"] {
		t.Fatalf("want serial 42 revoked, got %v (count %d)", crlSerials(list), n)
	}
	if time.Until(next) < 300*24*time.Hour {
		t.Fatalf("next update too soon: %v", next)
	}
}

// A new CRL keeps every certificate the previous one revoked (deleted
// clients have no row any more) and lists each serial once.
func TestBuildOpenVPNCRL_KeepsPreviousRevocations(t *testing.T) {
	ca, key := testOpenVPNCA(t)
	first, _, _, err := buildOpenVPNCRL(ca, key, "", []x509.RevocationListEntry{{SerialNumber: big.NewInt(7), RevocationTime: time.Now()}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	second, _, n, err := buildOpenVPNCRL(ca, key, first, []x509.RevocationListEntry{
		{SerialNumber: big.NewInt(9), RevocationTime: time.Now()},
		{SerialNumber: big.NewInt(7), RevocationTime: time.Now()},
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got := crlSerials(parseTestCRL(t, second))
	if n != 2 || !got["7"] || !got["9"] {
		t.Fatalf("want serials 7 and 9 once each, got %v (count %d)", got, n)
	}
}

func TestOpenVPNClientSerial(t *testing.T) {
	ca, key := testOpenVPNCA(t)
	leafKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: big.NewInt(4711), Subject: pkix.Name{CommonName: "laptop"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}, ca, &leafKey.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	c := &OpenVPNClient{}
	c.CertificatePEM = &certPEM
	if s := openvpnClientSerial(c); s == nil || s.Int64() != 4711 {
		t.Fatalf("want serial 4711, got %v", s)
	}
	empty := ""
	c.CertificatePEM = &empty
	if openvpnClientSerial(c) != nil {
		t.Fatal("no certificate must give no serial")
	}
}

// Operators see which servers a CRL did not reach, never internal errors.
func TestOpenVPNCRLUserMessage(t *testing.T) {
	if got := openvpnCRLUserMessage(&openvpnCRLNotInstalledError{"revocation list not installed on ovpn0 (the site is offline)"}); got != "revocation list not installed on ovpn0 (the site is offline)" {
		t.Fatalf("install error must be shown as is, got %q", got)
	}
	if got := openvpnCRLUserMessage(errStub("pq: relation does not exist")); strings.Contains(got, "pq:") {
		t.Fatalf("internal error leaked: %q", got)
	}
}

// A CA whose key usage lacks cRLSign cannot sign CRLs (ovnMobile1-CA on the
// owner's fleet); one without the extension, or with cRLSign, can.
func TestOpenVPNCACanSignCRL(t *testing.T) {
	if !openvpnCACanSignCRL(&x509.Certificate{}) {
		t.Error("a CA without a key usage extension can sign CRLs")
	}
	if !openvpnCACanSignCRL(&x509.Certificate{KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}) {
		t.Error("a CA with cRLSign can sign CRLs")
	}
	if openvpnCACanSignCRL(&x509.Certificate{KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}) {
		t.Error("a CA without cRLSign cannot sign CRLs")
	}
	if got := openvpnCRLUserMessage(fmt.Errorf("publish: %w", errOpenVPNCANoCRLSign)); !strings.Contains(got, "cannot sign revocation lists") {
		t.Errorf("operators must be told why, got %q", got)
	}
}

// A CA without a key usage extension (ovnMobile1-CA) is unrestricted:
// its CRL is built and verifies against the original certificate.
func TestBuildOpenVPNCRL_CAWithoutKeyUsage(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "old CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, // no KeyUsage
	}
	der, _ := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	ca, _ := x509.ParseCertificate(der)
	if ca.KeyUsage != 0 {
		t.Fatalf("test CA must have no key usage, has %v", ca.KeyUsage)
	}
	crlPEM, _, _, err := buildOpenVPNCRL(ca, key, "", []x509.RevocationListEntry{{SerialNumber: big.NewInt(5), RevocationTime: time.Now()}}, time.Now())
	if err != nil {
		t.Fatalf("CRL for a CA without key usage: %v", err)
	}
	if err := parseTestCRL(t, crlPEM).CheckSignatureFrom(ca); err != nil {
		t.Fatalf("CRL must verify against the original CA: %v", err)
	}
	if ca.KeyUsage != 0 {
		t.Fatal("the stored CA certificate must not be changed")
	}
}
