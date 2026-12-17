package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The CRL update refuses input it would otherwise write somewhere: an
// interface name that is not a plain name (it becomes a path) and data that
// is not a PEM CRL. Both are checked before any command runs.
func TestUpdateOpenVPNCRL_RefusesBadInput(t *testing.T) {
	w := &WebSocketAgent{}
	crl := "-----BEGIN X509 CRL-----\nMIIB\n-----END X509 CRL-----\n"
	cases := []struct {
		name string
		args map[string]interface{}
		want string
	}{
		{"path in the name", map[string]interface{}{"interface_name": "../etc", "crl_pem": crl}, "invalid interface_name"},
		{"slash in the name", map[string]interface{}{"interface_name": "a/b", "crl_pem": crl}, "invalid interface_name"},
		{"not a CRL", map[string]interface{}{"interface_name": "ovpn0", "crl_pem": "hello"}, "not a PEM CRL"},
		{"missing fields", map[string]interface{}{"interface_name": "ovpn0"}, "required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := w.updateOpenVPNCRLCommand(tc.args)
			if res.Success || !strings.Contains(res.Error, tc.want) {
				t.Fatalf("want failure containing %q, got %+v", tc.want, res)
			}
		})
	}
}

// The CRL goes where the server's crl-verify points (GetPKIPaths), not to
// /etc/openvpn/server/<iface>/crl.pem, which no server reads.
func TestOpenVPNCRLPathIsTheOneTheServerChecks(t *testing.T) {
	if got := GetPKIPaths("ovpn0").CRLPath; !strings.HasSuffix(got, "/ovpn0/crl.pem") || strings.Contains(got, "/etc/openvpn/server/") {
		t.Fatalf("unexpected CRL path %q", got)
	}
}

// The CA a server trusts comes from its config: an inline <ca> block (written
// to a temporary file) or a "ca" path; without a config, the PKI CA.
func TestOpenVPNServerCAFile(t *testing.T) {
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })

	readFileWithSudo = func(string) ([]byte, error) {
		return []byte("port 1194\n<ca>\n-----BEGIN CERTIFICATE-----\nINLINE\n-----END CERTIFICATE-----\n</ca>\n"), nil
	}
	path, cleanup, err := openvpnServerCAFile("ovnMobile1")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	cleanup()
	if !strings.Contains(string(data), "INLINE") {
		t.Fatalf("inline CA not extracted: %q", data)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("the temporary CA file must be removed")
	}

	readFileWithSudo = func(string) ([]byte, error) { return []byte("ca /etc/openvpn/pki/ovnShield1/ca.crt\n"), nil }
	if path, _, _ := openvpnServerCAFile("ovnShield1"); path != "/etc/openvpn/pki/ovnShield1/ca.crt" {
		t.Fatalf("want the config's ca path, got %q", path)
	}

	readFileWithSudo = func(string) ([]byte, error) { return nil, os.ErrNotExist }
	if path, _, _ := openvpnServerCAFile("ovpn0"); path != GetPKIPaths("ovpn0").CACertPath {
		t.Fatalf("want the PKI CA without a config, got %q", path)
	}
}

// testCRL is a CRL signed by a throwaway CA, valid until next.
func testCRL(t *testing.T, next time.Time) []byte {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(1000 * 24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, _ := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	ca, _ := x509.ParseCertificate(der)
	crl, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{
		Number: big.NewInt(1), ThisUpdate: time.Now(), NextUpdate: next,
	}, ca, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "X509 CRL", Bytes: crl})
}

// Older servers gain crl-verify on regeneration only for a CRL that is
// signed by the server's CA and valid for at least another day.
func TestPreservePKIEnablesOnlyAUsableCRL(t *testing.T) {
	origRead, origExec := readFileWithSudo, execCommand
	t.Cleanup(func() { readFileWithSudo, execCommand = origRead, origExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "openssl" {
			return exec.Command("printf", "verify OK")
		}
		return exec.Command("true") // test -f: the files exist
	}
	run := func(crl []byte) interface{} {
		readFileWithSudo = func(path string) ([]byte, error) {
			if strings.HasSuffix(path, "crl.pem") {
				return crl, nil
			}
			return nil, os.ErrNotExist // no server config: fall back to the PKI
		}
		args := map[string]interface{}{"interface_name": "ovnShield1"}
		preservePKIFromExistingConfig("/etc/openvpn/server/ovnShield1.conf", args)
		return args["crl_path"]
	}
	if got := run(testCRL(t, time.Now().Add(300*24*time.Hour))); got != "/etc/openvpn/pki/ovnShield1/crl.pem" {
		t.Errorf("a valid CRL must enable crl-verify, got %v", got)
	}
	if got := run(testCRL(t, time.Now().Add(2*time.Hour))); got != nil {
		t.Errorf("a CRL that runs out within a day must not enable crl-verify, got %v", got)
	}
}
