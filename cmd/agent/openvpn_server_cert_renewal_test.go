package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRenewOpenVPNServerCert(t *testing.T) {
	caPEM, caKeyPEM := Uc6OvpnPkiBuildCA(t)
	fs := uc6OvpnPkiNewMemFS()
	origExec, origR, origW, origDelay := execCommand, readFileWithSudo, writeFileWithSudo, openvpnRestartCheckDelay
	t.Cleanup(func() {
		execCommand, readFileWithSudo, writeFileWithSudo, openvpnRestartCheckDelay = origExec, origR, origW, origDelay
	})
	routeNoSudoThroughExecCommand(t)
	writeFileWithSudo, readFileWithSudo, openvpnRestartCheckDelay = fs.write, fs.read, 0

	paths := GetPKIPaths("ovT")
	parse := func(data []byte) *x509.Certificate {
		t.Helper()
		b, _ := pem.Decode(data)
		cert, err := x509.ParseCertificate(b.Bytes)
		if err != nil {
			t.Fatal(err)
		}
		return cert
	}
	ca := parse(caPEM)
	b, _ := pem.Decode(caKeyPEM)
	caKey, err := x509.ParsePKCS1PrivateKey(b.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	// reset installs a server certificate that ends after days.
	reset := func(days int) string {
		der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{SerialNumber: big.NewInt(7),
			Subject: pkix.Name{CommonName: "the server"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(0, 0, days)},
			ca, &key.PublicKey, caKey)
		if err != nil {
			t.Fatal(err)
		}
		fs.files[paths.CACertPath], fs.files[paths.CAKeyPath] = caPEM, caKeyPEM
		fs.files[paths.ServerCertPath] = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
		fs.files[paths.ServerKeyPath] = []byte("former key")
		delete(fs.files, openVPNServerConfigDir+"/ovT.conf")
		return string(fs.files[paths.ServerCertPath])
	}
	restarts, active, accepts := 0, "active", true
	execCommand = func(name string, args ...string) *exec.Cmd {
		line := strings.Join(append([]string{name}, args...), " ")
		switch {
		case strings.Contains(line, "is-active"):
			return exec.Command("echo", active) // #nosec G204
		case strings.Contains(line, "systemctl restart"):
			restarts++
			// A server that refuses the new certificate runs again with the former.
			if !accepts && string(fs.files[paths.ServerKeyPath]) != "former key" {
				return exec.Command("false")
			}
		}
		return exec.Command("true")
	}
	run := func() map[string]interface{} {
		t.Helper()
		restarts = 0
		r := (&WebSocketAgent{}).renewOpenVPNServerCertCommand(map[string]interface{}{"interface_name": "ovT", "renew_before_days": float64(30)})
		if !r.Success {
			t.Fatalf("failed: %s", r.Error)
		}
		return r.Result.(map[string]interface{})
	}

	former := reset(40)
	if r := run(); r["renewed"] != false || r["expires_at"] == "" || restarts != 0 || string(fs.files[paths.ServerCertPath]) != former {
		t.Errorf("not due: %v, %d restarts", r, restarts)
	}

	former = reset(20)
	r := run()
	cert := parse(fs.files[paths.ServerCertPath])
	if r["renewed"] != true || r["restarted"] != true || restarts != 1 || r["server_cert"] != string(fs.files[paths.ServerCertPath]) || r["server_key"] != string(fs.files[paths.ServerKeyPath]) {
		t.Errorf("due: renewed %v, restarted %v, %d restarts", r["renewed"], r["restarted"], restarts)
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	if _, err := cert.Verify(x509.VerifyOptions{Roots: pool, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}); err != nil {
		t.Error(err)
	}
	if cert.Subject.CommonName != "the server" || cert.NotAfter.After(ca.NotAfter) || cert.NotAfter.Before(time.Now().AddDate(0, 11, 0)) {
		t.Errorf("%s until %s", cert.Subject, cert.NotAfter)
	}
	if string(fs.files[paths.ServerCertPath]) == former {
		t.Error("nothing installed")
	}

	reset(20)
	active = "inactive"
	if r := run(); r["renewed"] != true || r["restarted"] != false || restarts != 0 {
		t.Errorf("stopped server: %v %v, %d restarts", r["renewed"], r["restarted"], restarts)
	}
	active = "active"

	refused := func(name, reason string) {
		t.Helper()
		r := run()
		msg, _ := r["renew_error"].(string)
		if r["renewed"] != false || !strings.Contains(msg, reason) || r["server_key"] != nil {
			t.Errorf("%s: %v %q", name, r["renewed"], msg)
		}
		if string(fs.files[paths.ServerCertPath]) != former || string(fs.files[paths.ServerKeyPath]) != "former key" {
			t.Errorf("%s: the former certificate is gone", name)
		}
	}
	former, accepts = reset(20), false
	refused("server does not start", "in use again")
	if restarts != 2 {
		t.Errorf("%d restarts, want one with each certificate", restarts)
	}
	accepts = true

	former = reset(20)
	fs.files[paths.CACertPath], fs.files[paths.CAKeyPath] = Uc6OvpnPkiBuildCA(t)
	refused("another CA", "not the one of the server")

	former = reset(20)
	fs.files[openVPNServerConfigDir+"/ovT.conf"] = []byte("cert " + paths.ServerCertPath + "\nkey /root/own.key\n")
	refused("own files", "does not manage")

	if r := (&WebSocketAgent{}).renewOpenVPNServerCertCommand(map[string]interface{}{"interface_name": "../x"}); r.Success {
		t.Error("a path was accepted as a name")
	}
}
