package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// ============================================================================
// Coverage tests for cmd/agent/openvpn_pki.go
//
// All identifiers are prefixed "Uc6OvpnPki" to avoid collisions with the many
// other *_ultracov_test.go files in this package. Process-global var swaps are
// always restored via t.Cleanup and these tests never call t.Parallel().
// ============================================================================

// uc6OvpnPkiOKCmd returns an *exec.Cmd that exits 0.
func uc6OvpnPkiOKCmd() *exec.Cmd { return exec.Command("true") }

// uc6OvpnPkiFailCmd returns an *exec.Cmd that exits non-zero.
func uc6OvpnPkiFailCmd() *exec.Cmd { return exec.Command("false") }

// Uc6OvpnPkiBuildCA generates a small self-signed CA and returns its PEM cert
// and PEM key. Uses RSA-2048 to keep tests fast.
func Uc6OvpnPkiBuildCA(t *testing.T) (certPEM, keyPEM []byte) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	tmpl := x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Uc6OvpnPki Test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(1, 0, 0),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	return certPEM, keyPEM
}

// uc6OvpnPkiMemFS is an in-memory filesystem used to make write/read primitives
// round-trip so that flows like GeneratePKI (write CA -> read CA back) work.
type uc6OvpnPkiMemFS struct {
	mu    sync.Mutex
	files map[string][]byte
}

func uc6OvpnPkiNewMemFS() *uc6OvpnPkiMemFS {
	return &uc6OvpnPkiMemFS{files: make(map[string][]byte)}
}

func (m *uc6OvpnPkiMemFS) write(path string, data []byte, _ os.FileMode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]byte, len(data))
	copy(cp, data)
	m.files[path] = cp
	return nil
}

func (m *uc6OvpnPkiMemFS) read(path string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return data, nil
}

// ---------------------------------------------------------------------------
// GetPKIPaths (pure)
// ---------------------------------------------------------------------------

func TestUc6OvpnPkiGetPKIPaths(t *testing.T) {
	p := GetPKIPaths("tun7")
	if p.BaseDir != "/etc/openvpn/pki/tun7" {
		t.Fatalf("BaseDir=%q", p.BaseDir)
	}
	checks := map[string]string{
		"ca.key":                  p.CAKeyPath,
		"ca.crt":                  p.CACertPath,
		"server.key":              p.ServerKeyPath,
		"server.crt":              p.ServerCertPath,
		"dh.pem":                  p.DHParamsPath,
		"ta.key":                  p.TLSAuthKeyPath,
		"tls-crypt-v2-server.key": p.TLSCryptV2ServerKeyPath,
		"crl.pem":                 p.CRLPath,
	}
	for suffix, got := range checks {
		want := "/etc/openvpn/pki/tun7/" + suffix
		if got != want {
			t.Errorf("path for %s = %q, want %q", suffix, got, want)
		}
	}
}

// ---------------------------------------------------------------------------
// createPKIDirectory
// ---------------------------------------------------------------------------

func TestUc6OvpnPkiCreatePKIDirectorySuccess(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd { return uc6OvpnPkiOKCmd() }

	if err := createPKIDirectory("/etc/openvpn/pki/x"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestUc6OvpnPkiCreatePKIDirectoryMkdirError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd { return uc6OvpnPkiFailCmd() }

	if err := createPKIDirectory("/etc/openvpn/pki/x"); err == nil {
		t.Fatal("expected error when mkdir fails")
	}
}

func TestUc6OvpnPkiCreatePKIDirectoryChmodError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	var call int
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd {
		call++
		if call == 1 { // mkdir succeeds
			return uc6OvpnPkiOKCmd()
		}
		return uc6OvpnPkiFailCmd() // chmod fails
	}

	if err := createPKIDirectory("/etc/openvpn/pki/x"); err == nil {
		t.Fatal("expected error when chmod fails")
	}
}

// ---------------------------------------------------------------------------
// loadCA (parsing branches)
// ---------------------------------------------------------------------------

func TestUc6OvpnPkiLoadCASuccess(t *testing.T) {
	certPEM, keyPEM := Uc6OvpnPkiBuildCA(t)
	paths := GetPKIPaths("loadok")

	origR := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR })
	readFileWithSudo = func(path string) ([]byte, error) {
		switch path {
		case paths.CACertPath:
			return certPEM, nil
		case paths.CAKeyPath:
			return keyPEM, nil
		}
		return nil, os.ErrNotExist
	}

	cert, key, err := loadCA(paths)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if cert == nil || key == nil {
		t.Fatal("nil cert/key")
	}
}

func TestUc6OvpnPkiLoadCACertReadError(t *testing.T) {
	paths := GetPKIPaths("badread")
	origR := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR })
	readFileWithSudo = func(path string) ([]byte, error) { return nil, os.ErrNotExist }

	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected error")
	}
}

func TestUc6OvpnPkiLoadCACertBadPEM(t *testing.T) {
	paths := GetPKIPaths("badpem")
	origR := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR })
	readFileWithSudo = func(path string) ([]byte, error) { return []byte("not a pem"), nil }

	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestUc6OvpnPkiLoadCACertBadDER(t *testing.T) {
	paths := GetPKIPaths("badder")
	// Valid PEM envelope but garbage DER bytes -> ParseCertificate fails.
	badCert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte{0x30, 0x01, 0x02}})
	origR := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR })
	readFileWithSudo = func(path string) ([]byte, error) { return badCert, nil }

	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestUc6OvpnPkiLoadCAKeyReadError(t *testing.T) {
	certPEM, _ := Uc6OvpnPkiBuildCA(t)
	paths := GetPKIPaths("keyreaderr")
	origR := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR })
	readFileWithSudo = func(path string) ([]byte, error) {
		if path == paths.CACertPath {
			return certPEM, nil
		}
		return nil, os.ErrNotExist // key read fails
	}

	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected key read error")
	}
}

func TestUc6OvpnPkiLoadCAKeyBadPEM(t *testing.T) {
	certPEM, _ := Uc6OvpnPkiBuildCA(t)
	paths := GetPKIPaths("keybadpem")
	origR := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR })
	readFileWithSudo = func(path string) ([]byte, error) {
		if path == paths.CACertPath {
			return certPEM, nil
		}
		return []byte("garbage key"), nil
	}

	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected key decode error")
	}
}

func TestUc6OvpnPkiLoadCAKeyBadDER(t *testing.T) {
	certPEM, _ := Uc6OvpnPkiBuildCA(t)
	paths := GetPKIPaths("keybadder")
	badKey := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: []byte{0x30, 0x01, 0x02}})
	origR := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR })
	readFileWithSudo = func(path string) ([]byte, error) {
		if path == paths.CACertPath {
			return certPEM, nil
		}
		return badKey, nil
	}

	if _, _, err := loadCA(paths); err == nil {
		t.Fatal("expected key parse error")
	}
}

// ---------------------------------------------------------------------------
// generateDHParams
// ---------------------------------------------------------------------------

func TestUc6OvpnPkiGenerateDHParamsSuccess(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd { return uc6OvpnPkiOKCmd() }

	if err := generateDHParams(GetPKIPaths("dhok")); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestUc6OvpnPkiGenerateDHParamsGenError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd { return uc6OvpnPkiFailCmd() }

	if err := generateDHParams(GetPKIPaths("dhfail")); err == nil {
		t.Fatal("expected error")
	}
}

func TestUc6OvpnPkiGenerateDHParamsMoveError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	var call int
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd {
		call++
		if call == 1 { // openssl dhparam succeeds
			return uc6OvpnPkiOKCmd()
		}
		return uc6OvpnPkiFailCmd() // mv fails
	}

	if err := generateDHParams(GetPKIPaths("dhmove")); err == nil {
		t.Fatal("expected move error")
	}
}

func TestUc6OvpnPkiGenerateDHParamsChmodError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	var call int
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd {
		call++
		if call <= 2 { // gen + mv succeed
			return uc6OvpnPkiOKCmd()
		}
		return uc6OvpnPkiFailCmd() // chmod fails
	}

	if err := generateDHParams(GetPKIPaths("dhchmod")); err == nil {
		t.Fatal("expected chmod error")
	}
}

// ---------------------------------------------------------------------------
// generateTLSAuthKey
// ---------------------------------------------------------------------------

func TestUc6OvpnPkiGenerateTLSAuthKeySuccess(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd { return uc6OvpnPkiOKCmd() }

	if err := generateTLSAuthKey(GetPKIPaths("taok")); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestUc6OvpnPkiGenerateTLSAuthKeyGenError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd { return uc6OvpnPkiFailCmd() }

	if err := generateTLSAuthKey(GetPKIPaths("tafail")); err == nil {
		t.Fatal("expected error")
	}
}

func TestUc6OvpnPkiGenerateTLSAuthKeyMoveError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	var call int
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd {
		call++
		if call == 1 {
			return uc6OvpnPkiOKCmd()
		}
		return uc6OvpnPkiFailCmd()
	}

	if err := generateTLSAuthKey(GetPKIPaths("tamove")); err == nil {
		t.Fatal("expected move error")
	}
}

func TestUc6OvpnPkiGenerateTLSAuthKeyChmodError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	var call int
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd {
		call++
		if call <= 2 {
			return uc6OvpnPkiOKCmd()
		}
		return uc6OvpnPkiFailCmd()
	}

	if err := generateTLSAuthKey(GetPKIPaths("tachmod")); err == nil {
		t.Fatal("expected chmod error")
	}
}

// ---------------------------------------------------------------------------
// generateCRL
// ---------------------------------------------------------------------------

func TestUc6OvpnPkiGenerateCRLSuccess(t *testing.T) {
	certPEM, keyPEM := Uc6OvpnPkiBuildCA(t)
	paths := GetPKIPaths("crlok")

	origR := readFileWithSudo
	origW := writeFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR; writeFileWithSudo = origW })

	readFileWithSudo = func(path string) ([]byte, error) {
		if path == paths.CACertPath {
			return certPEM, nil
		}
		return keyPEM, nil
	}
	var wrote bool
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		if path == paths.CRLPath && strings.Contains(string(data), "X509 CRL") {
			wrote = true
		}
		return nil
	}

	if err := generateCRL(paths); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !wrote {
		t.Fatal("CRL PEM was not written")
	}
}

func TestUc6OvpnPkiGenerateCRLLoadCAError(t *testing.T) {
	paths := GetPKIPaths("crlbad")
	origR := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR })
	readFileWithSudo = func(path string) ([]byte, error) { return nil, os.ErrNotExist }

	if err := generateCRL(paths); err == nil {
		t.Fatal("expected loadCA error")
	}
}

func TestUc6OvpnPkiGenerateCRLWriteError(t *testing.T) {
	certPEM, keyPEM := Uc6OvpnPkiBuildCA(t)
	paths := GetPKIPaths("crlwrite")

	origR := readFileWithSudo
	origW := writeFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR; writeFileWithSudo = origW })
	readFileWithSudo = func(path string) ([]byte, error) {
		if path == paths.CACertPath {
			return certPEM, nil
		}
		return keyPEM, nil
	}
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return os.ErrPermission }

	if err := generateCRL(paths); err == nil {
		t.Fatal("expected write error")
	}
}

// ---------------------------------------------------------------------------
// generateCA
// ---------------------------------------------------------------------------

func TestUc6OvpnPkiGenerateCASuccess(t *testing.T) {
	paths := GetPKIPaths("caok")
	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	var keyWritten, certWritten bool
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		switch path {
		case paths.CAKeyPath:
			keyWritten = true
		case paths.CACertPath:
			certWritten = true
		}
		return nil
	}

	if err := generateCA(paths, "caok"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !keyWritten || !certWritten {
		t.Fatalf("key=%v cert=%v", keyWritten, certWritten)
	}
}

func TestUc6OvpnPkiGenerateCAKeyWriteError(t *testing.T) {
	paths := GetPKIPaths("cakeyerr")
	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		if path == paths.CAKeyPath {
			return os.ErrPermission
		}
		return nil
	}

	if err := generateCA(paths, "cakeyerr"); err == nil {
		t.Fatal("expected key write error")
	}
}

func TestUc6OvpnPkiGenerateCACertWriteError(t *testing.T) {
	paths := GetPKIPaths("cacerterr")
	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		if path == paths.CACertPath {
			return os.ErrPermission
		}
		return nil
	}

	if err := generateCA(paths, "cacerterr"); err == nil {
		t.Fatal("expected cert write error")
	}
}

// ---------------------------------------------------------------------------
// generateServerCert (round-trips CA through an in-memory FS)
// ---------------------------------------------------------------------------

func TestUc6OvpnPkiGenerateServerCertSuccess(t *testing.T) {
	certPEM, keyPEM := Uc6OvpnPkiBuildCA(t)
	paths := GetPKIPaths("srvok")

	origR := readFileWithSudo
	origW := writeFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR; writeFileWithSudo = origW })
	readFileWithSudo = func(path string) ([]byte, error) {
		if path == paths.CACertPath {
			return certPEM, nil
		}
		return keyPEM, nil
	}
	var keyW, certW bool
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		switch path {
		case paths.ServerKeyPath:
			keyW = true
		case paths.ServerCertPath:
			certW = true
		}
		return nil
	}

	if err := generateServerCert(paths, "srvok"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !keyW || !certW {
		t.Fatalf("key=%v cert=%v", keyW, certW)
	}
}

func TestUc6OvpnPkiGenerateServerCertLoadCAError(t *testing.T) {
	paths := GetPKIPaths("srvloaderr")
	origR := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR })
	readFileWithSudo = func(path string) ([]byte, error) { return nil, os.ErrNotExist }

	if err := generateServerCert(paths, "srvloaderr"); err == nil {
		t.Fatal("expected loadCA error")
	}
}

func TestUc6OvpnPkiGenerateServerCertKeyWriteError(t *testing.T) {
	certPEM, keyPEM := Uc6OvpnPkiBuildCA(t)
	paths := GetPKIPaths("srvkeyerr")

	origR := readFileWithSudo
	origW := writeFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR; writeFileWithSudo = origW })
	readFileWithSudo = func(path string) ([]byte, error) {
		if path == paths.CACertPath {
			return certPEM, nil
		}
		return keyPEM, nil
	}
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		if path == paths.ServerKeyPath {
			return os.ErrPermission
		}
		return nil
	}

	if err := generateServerCert(paths, "srvkeyerr"); err == nil {
		t.Fatal("expected server key write error")
	}
}

func TestUc6OvpnPkiGenerateServerCertCertWriteError(t *testing.T) {
	certPEM, keyPEM := Uc6OvpnPkiBuildCA(t)
	paths := GetPKIPaths("srvcerterr")

	origR := readFileWithSudo
	origW := writeFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR; writeFileWithSudo = origW })
	readFileWithSudo = func(path string) ([]byte, error) {
		if path == paths.CACertPath {
			return certPEM, nil
		}
		return keyPEM, nil
	}
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		if path == paths.ServerCertPath {
			return os.ErrPermission
		}
		return nil
	}

	if err := generateServerCert(paths, "srvcerterr"); err == nil {
		t.Fatal("expected server cert write error")
	}
}

// ---------------------------------------------------------------------------
// GeneratePKI (full flow through an in-memory FS)
// ---------------------------------------------------------------------------

func TestUc6OvpnPkiGeneratePKISuccess(t *testing.T) {
	fs := uc6OvpnPkiNewMemFS()

	origExec := execCommand
	origR := readFileWithSudo
	origW := writeFileWithSudo
	t.Cleanup(func() {
		execCommand = origExec
		readFileWithSudo = origR
		writeFileWithSudo = origW
	})

	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd { return uc6OvpnPkiOKCmd() }
	writeFileWithSudo = fs.write
	readFileWithSudo = fs.read

	paths, err := GeneratePKI("fullflow")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if paths == nil {
		t.Fatal("nil paths")
	}
	// CA cert/key and server cert/key and CRL should all have been written.
	for _, p := range []string{paths.CAKeyPath, paths.CACertPath, paths.ServerKeyPath, paths.ServerCertPath, paths.CRLPath} {
		if _, ok := fs.files[p]; !ok {
			t.Errorf("expected %s to be written", p)
		}
	}
}

func TestUc6OvpnPkiGeneratePKIDirError(t *testing.T) {
	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd { return uc6OvpnPkiFailCmd() }

	if _, err := GeneratePKI("direrr"); err == nil {
		t.Fatal("expected directory creation error")
	}
}

func TestUc6OvpnPkiGeneratePKICAError(t *testing.T) {
	origExec := execCommand
	origW := writeFileWithSudo
	t.Cleanup(func() { execCommand = origExec; writeFileWithSudo = origW })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd { return uc6OvpnPkiOKCmd() }
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return os.ErrPermission }

	if _, err := GeneratePKI("caerr"); err == nil {
		t.Fatal("expected CA generation error")
	}
}
