package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os/exec"
	"testing"
	"time"
)

// A server made with a CA from the gateway gets its certificate from that CA
// and takes over its revocation list; the CA key may be PKCS#8.
func TestGeneratePKIWithAGivenCA(t *testing.T) {
	caPEM, pkcs1 := Uc6OvpnPkiBuildCA(t)
	block, _ := pem.Decode(pkcs1)
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8 := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))

	fs := uc6OvpnPkiNewMemFS()
	origExec, origR, origW := execCommand, readFileWithSudo, writeFileWithSudo
	t.Cleanup(func() { execCommand, readFileWithSudo, writeFileWithSudo = origExec, origR, origW })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(string, ...string) *exec.Cmd { return uc6OvpnPkiOKCmd() }
	writeFileWithSudo, readFileWithSudo = fs.write, fs.read

	serverCert := func(name, crl string) (*x509.Certificate, *PKIPaths) {
		paths, err := generatePKI(name, &openvpnCAMaterial{cert: string(caPEM), key: pkcs8, crl: crl})
		if err != nil {
			t.Fatal(err)
		}
		if string(fs.files[paths.CACertPath]) != string(caPEM) || string(fs.files[paths.CAKeyPath]) != pkcs8 {
			t.Fatal("the given CA was not installed")
		}
		b, _ := pem.Decode(fs.files[paths.ServerCertPath])
		cert, err := x509.ParseCertificate(b.Bytes)
		if err != nil {
			t.Fatal(err)
		}
		return cert, paths
	}

	first, paths := serverCert("shared1", "the CA's list")
	if got := string(fs.files[paths.CRLPath]); got != "the CA's list" {
		t.Fatalf("revocation list not taken over: %q", got)
	}
	second, paths := serverCert("shared2", "")
	if b, _ := pem.Decode(fs.files[paths.CRLPath]); b == nil || b.Type != "X509 CRL" {
		t.Fatal("a CA without a list needs an empty one")
	}
	if first.SerialNumber.Cmp(second.SerialNumber) == 0 {
		t.Fatal("two servers of one CA have the same serial number")
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(caPEM)
	for _, c := range []*x509.Certificate{first, second} {
		if _, err := c.Verify(x509.VerifyOptions{Roots: pool, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}); err != nil {
			t.Fatal(err)
		}
	}
}

// "Create CA" makes certificates without a key usage extension. Such a CA may
// sign revocation lists too.
func TestGenerateCRLWithACAWithoutKeyUsage(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"}, NotBefore: time.Now().Add(-time.Hour),
		NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	fs := uc6OvpnPkiNewMemFS()
	origR, origW := readFileWithSudo, writeFileWithSudo
	t.Cleanup(func() { readFileWithSudo, writeFileWithSudo = origR, origW })
	writeFileWithSudo, readFileWithSudo = fs.write, fs.read
	paths := GetPKIPaths("nousage")
	fs.files[paths.CACertPath] = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	fs.files[paths.CAKeyPath] = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	if err := generateCRL(paths); err != nil {
		t.Fatal(err)
	}
	b, _ := pem.Decode(fs.files[paths.CRLPath])
	list, err := x509.ParseRevocationList(b.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := list.CheckSignatureFrom(ca); err != nil {
		t.Fatal(err)
	}
}
