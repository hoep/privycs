package main

import (
	"crypto/x509"
	"encoding/pem"
	"os/exec"
	"testing"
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
