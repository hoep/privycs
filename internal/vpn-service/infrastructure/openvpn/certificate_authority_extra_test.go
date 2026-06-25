package openvpn

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newInitializedCA returns a CA backed by a temp dir with an initialized PKI.
func newInitializedCA(t *testing.T) *CertificateAuthority {
	t.Helper()
	ca, err := NewCertificateAuthority(filepath.Join(t.TempDir(), "ca"))
	if err != nil {
		t.Fatalf("failed to create CA: %v", err)
	}
	if err := ca.InitializeCA("Test CA", "US", "CA", "San Francisco", "Test Org"); err != nil {
		t.Fatalf("failed to initialize CA: %v", err)
	}
	return ca
}

func TestNewCertificateAuthorityEmptyDir(t *testing.T) {
	_, err := NewCertificateAuthority("")
	if err == nil {
		t.Fatal("expected error for empty CA directory")
	}
	if !strings.Contains(err.Error(), "cannot be empty") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestNewCertificateAuthorityDetectsInitialized(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ca")
	ca := newInitializedCA(t)
	_ = ca

	// A second CA pointed at an already-initialized dir should detect it.
	first, err := NewCertificateAuthority(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if first.initialized {
		t.Error("fresh dir should not be initialized")
	}
	if err := first.InitializeCA("Test CA", "US", "CA", "City", "Org"); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	second, err := NewCertificateAuthority(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !second.initialized {
		t.Error("expected second CA to detect existing initialization")
	}
}

func TestInitializeCATwiceErrors(t *testing.T) {
	ca := newInitializedCA(t)
	err := ca.InitializeCA("Test CA", "US", "CA", "City", "Org")
	if err == nil {
		t.Fatal("expected error re-initializing an initialized CA")
	}
	if !strings.Contains(err.Error(), "already initialized") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGenerateClientCertificate(t *testing.T) {
	t.Run("uninitialized CA", func(t *testing.T) {
		ca, err := NewCertificateAuthority(filepath.Join(t.TempDir(), "ca"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		_, err = ca.GenerateClientCertificate(&ClientCertificateRequest{CommonName: "c"})
		if err == nil || !strings.Contains(err.Error(), "not initialized") {
			t.Fatalf("expected not-initialized error, got %v", err)
		}
	})

	t.Run("empty common name", func(t *testing.T) {
		ca := newInitializedCA(t)
		_, err := ca.GenerateClientCertificate(&ClientCertificateRequest{CommonName: ""})
		if err == nil || !strings.Contains(err.Error(), "common name cannot be empty") {
			t.Fatalf("expected empty common name error, got %v", err)
		}
	})

	t.Run("happy path applies defaults", func(t *testing.T) {
		ca := newInitializedCA(t)
		info, err := ca.GenerateClientCertificate(&ClientCertificateRequest{
			CommonName:   "client-a",
			Country:      "US",
			Organization: "Org",
			Email:        "a@example.com",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if info.CommonName != "client-a" {
			t.Errorf("expected common name client-a, got %s", info.CommonName)
		}
		if info.IsRevoked {
			t.Error("new cert should not be revoked")
		}
		// Cert and key files should exist on disk.
		if _, err := os.Stat(info.CertPath); err != nil {
			t.Errorf("expected cert file to exist: %v", err)
		}
		if _, err := os.Stat(info.KeyPath); err != nil {
			t.Errorf("expected key file to exist: %v", err)
		}
		if !info.NotAfter.After(info.NotBefore) {
			t.Error("NotAfter should be after NotBefore")
		}
	})
}

func TestGenerateServerCertificateUninitialized(t *testing.T) {
	ca, err := NewCertificateAuthority(filepath.Join(t.TempDir(), "ca"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = ca.GenerateServerCertificate("srv")
	if err == nil || !strings.Contains(err.Error(), "not initialized") {
		t.Fatalf("expected not-initialized error, got %v", err)
	}
}

func TestRevokeCertificate(t *testing.T) {
	t.Run("uninitialized", func(t *testing.T) {
		ca, err := NewCertificateAuthority(filepath.Join(t.TempDir(), "ca"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := ca.RevokeCertificate("1000"); err == nil {
			t.Fatal("expected error revoking on uninitialized CA")
		}
	})

	t.Run("revoke succeeds for a >=6-field index entry", func(t *testing.T) {
		ca := newInitializedCA(t)
		// updateIndexFile only rewrites an entry that splits into >= 6 tab
		// fields. Generated entries have 5 fields, so to exercise the update
		// branch we seed a full 6-field openssl-style index line.
		serial := "0A1B2C"
		line := "V\t290625170643Z\t\t" + serial + "\tunknown\t/CN=full-entry"
		if err := os.WriteFile(ca.indexPath, []byte(line+"\n"), 0600); err != nil {
			t.Fatal(err)
		}

		before, err := ca.GetCAStatus()
		if err != nil {
			t.Fatalf("failed to get status: %v", err)
		}
		if before.IssuedCerts != 1 || before.RevokedCerts != 0 {
			t.Fatalf("expected 1 issued / 0 revoked, got %d/%d", before.IssuedCerts, before.RevokedCerts)
		}

		if err := ca.RevokeCertificate(serial); err != nil {
			t.Fatalf("failed to revoke: %v", err)
		}

		after, err := ca.GetCAStatus()
		if err != nil {
			t.Fatalf("failed to get status: %v", err)
		}
		if after.RevokedCerts != 1 {
			t.Errorf("expected 1 revoked cert, got %d", after.RevokedCerts)
		}
	})

	t.Run("revoke is a no-op for generated 5-field entry", func(t *testing.T) {
		ca := newInitializedCA(t)
		info, err := ca.GenerateClientCertificate(&ClientCertificateRequest{CommonName: "stay-valid"})
		if err != nil {
			t.Fatalf("failed to generate cert: %v", err)
		}
		// Generated index entries have only 5 tab fields, so neither the serial
		// nor the common name triggers the >= 6-field rewrite branch.
		if err := ca.RevokeCertificate(info.SerialNumber); err != nil {
			t.Fatalf("revoke returned error: %v", err)
		}
		if err := ca.RevokeCertificate("/CN=" + info.CommonName); err != nil {
			t.Fatalf("revoke returned error: %v", err)
		}
		status, err := ca.GetCAStatus()
		if err != nil {
			t.Fatalf("failed to get status: %v", err)
		}
		if status.RevokedCerts != 0 {
			t.Errorf("expected 0 revoked (entry has <6 fields), got %d", status.RevokedCerts)
		}
	})
}

func TestGetCAStatus(t *testing.T) {
	t.Run("uninitialized", func(t *testing.T) {
		ca, err := NewCertificateAuthority(filepath.Join(t.TempDir(), "ca"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		status, err := ca.GetCAStatus()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if status.Initialized {
			t.Error("expected uninitialized status")
		}
		if status.CACertExists {
			t.Error("expected CA cert to not exist")
		}
		if status.IssuedCerts != 0 {
			t.Errorf("expected 0 issued certs, got %d", status.IssuedCerts)
		}
	})

	t.Run("initialized", func(t *testing.T) {
		ca := newInitializedCA(t)
		status, err := ca.GetCAStatus()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !status.Initialized {
			t.Error("expected initialized status")
		}
		if !status.CACertExists || !status.CAKeyExists {
			t.Error("expected CA cert and key to exist")
		}
		if !status.DHExists || !status.TLSAuthExists {
			t.Error("expected DH and TLS-auth files to exist")
		}
		if status.CAPath != ca.caDir {
			t.Errorf("expected CAPath %s, got %s", ca.caDir, status.CAPath)
		}
		if status.SerialNumber == "" {
			t.Error("expected non-empty serial number")
		}
		if status.ExpiresAt.Before(status.CreatedAt) {
			t.Error("ExpiresAt should be after CreatedAt")
		}
	})
}

func TestCountCertificates(t *testing.T) {
	ca := newInitializedCA(t)

	issued, revoked := ca.countCertificates()
	if issued != 0 || revoked != 0 {
		t.Fatalf("expected 0/0 before issuing, got %d/%d", issued, revoked)
	}

	if _, err := ca.GenerateClientCertificate(&ClientCertificateRequest{CommonName: "a"}); err != nil {
		t.Fatalf("failed to generate cert a: %v", err)
	}
	if _, err := ca.GenerateClientCertificate(&ClientCertificateRequest{CommonName: "b"}); err != nil {
		t.Fatalf("failed to generate cert b: %v", err)
	}

	issued, revoked = ca.countCertificates()
	if issued != 2 {
		t.Errorf("expected 2 issued, got %d", issued)
	}
	if revoked != 0 {
		t.Errorf("expected 0 revoked, got %d", revoked)
	}
}

func TestCountCertificatesMissingIndex(t *testing.T) {
	// When the index file cannot be read, counts default to zero.
	ca, err := NewCertificateAuthority(filepath.Join(t.TempDir(), "ca"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	issued, revoked := ca.countCertificates()
	if issued != 0 || revoked != 0 {
		t.Errorf("expected 0/0 with no index file, got %d/%d", issued, revoked)
	}
}

func TestLoadCACertificate(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		ca, err := NewCertificateAuthority(filepath.Join(t.TempDir(), "ca"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if _, err := ca.loadCACertificate(); err == nil {
			t.Fatal("expected error loading missing CA certificate")
		}
	})

	t.Run("malformed PEM", func(t *testing.T) {
		ca, err := NewCertificateAuthority(filepath.Join(t.TempDir(), "ca"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := os.WriteFile(ca.caCertPath, []byte("not-a-pem"), 0600); err != nil {
			t.Fatal(err)
		}
		_, err = ca.loadCACertificate()
		if err == nil || !strings.Contains(err.Error(), "failed to decode CA certificate PEM") {
			t.Fatalf("expected decode error, got %v", err)
		}
	})

	t.Run("valid cert", func(t *testing.T) {
		ca := newInitializedCA(t)
		cert, err := ca.loadCACertificate()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !cert.IsCA {
			t.Error("expected loaded cert to be a CA")
		}
	})
}

func TestLoadCACertAndKeyMissingKey(t *testing.T) {
	ca := newInitializedCA(t)
	// Remove the key so cert loads but key read fails.
	if err := os.Remove(ca.caKeyPath); err != nil {
		t.Fatalf("failed to remove key: %v", err)
	}
	_, _, err := ca.loadCACertAndKey()
	if err == nil || !strings.Contains(err.Error(), "failed to read CA private key") {
		t.Fatalf("expected read key error, got %v", err)
	}
}

func TestGetNextSerialNumber(t *testing.T) {
	ca := newInitializedCA(t)

	first, err := ca.getNextSerialNumber()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Initial serial seeded as "1000" hex.
	if first.Text(16) != "1000" {
		t.Errorf("expected first serial 1000, got %s", first.Text(16))
	}

	second, err := ca.getNextSerialNumber()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if second.Text(16) != "1001" {
		t.Errorf("expected second serial 1001, got %s", second.Text(16))
	}
}

func TestGetNextSerialNumberInvalid(t *testing.T) {
	ca := newInitializedCA(t)
	if err := os.WriteFile(ca.serialPath, []byte("zzzz\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ca.getNextSerialNumber(); err == nil {
		t.Fatal("expected error for invalid serial format")
	}
}

func TestFileExistsAndIsInitialized(t *testing.T) {
	ca, err := NewCertificateAuthority(filepath.Join(t.TempDir(), "ca"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ca.fileExists(ca.caCertPath) {
		t.Error("expected CA cert to not exist yet")
	}
	if ca.isInitialized() {
		t.Error("expected CA to not be initialized")
	}
	if err := ca.InitializeCA("CA", "US", "P", "C", "Org"); err != nil {
		t.Fatalf("init failed: %v", err)
	}
	if !ca.fileExists(ca.caCertPath) {
		t.Error("expected CA cert to exist after init")
	}
	if !ca.isInitialized() {
		t.Error("expected CA to be initialized")
	}
}

func TestGetServerLogs(t *testing.T) {
	sm, err := NewServerManager(
		filepath.Join(t.TempDir(), "config"),
		filepath.Join(t.TempDir(), "log"),
		filepath.Join(t.TempDir(), "pid"),
	)
	if err != nil {
		t.Fatalf("failed to create server manager: %v", err)
	}
	ctx := context.Background()

	t.Run("unknown server", func(t *testing.T) {
		_, err := sm.GetServerLogs(ctx, "nope", 10)
		if err == nil || !strings.Contains(err.Error(), "not found") {
			t.Fatalf("expected not-found error, got %v", err)
		}
	})

	logPath := filepath.Join(t.TempDir(), "server.log")
	if err := os.WriteFile(logPath, []byte("l1\nl2\nl3\nl4\nl5\n"), 0600); err != nil {
		t.Fatal(err)
	}
	sm.servers["srv"] = &ServerInstance{Name: "srv", LogPath: logPath}

	t.Run("all lines", func(t *testing.T) {
		lines, err := sm.GetServerLogs(ctx, "srv", 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(lines) != 5 {
			t.Errorf("expected 5 lines, got %d", len(lines))
		}
	})

	t.Run("last N lines", func(t *testing.T) {
		lines, err := sm.GetServerLogs(ctx, "srv", 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(lines) != 2 {
			t.Fatalf("expected 2 lines, got %d", len(lines))
		}
		if lines[0] != "l4" || lines[1] != "l5" {
			t.Errorf("expected last two lines [l4 l5], got %v", lines)
		}
	})

	t.Run("missing log file", func(t *testing.T) {
		sm.servers["broken"] = &ServerInstance{Name: "broken", LogPath: filepath.Join(t.TempDir(), "absent.log")}
		_, err := sm.GetServerLogs(ctx, "broken", 0)
		if err == nil || !strings.Contains(err.Error(), "failed to open log file") {
			t.Fatalf("expected open error, got %v", err)
		}
	})
}

func TestGetCertificateAuthority(t *testing.T) {
	sm, err := NewServerManager(
		filepath.Join(t.TempDir(), "config"),
		filepath.Join(t.TempDir(), "log"),
		filepath.Join(t.TempDir(), "pid"),
	)
	if err != nil {
		t.Fatalf("failed to create server manager: %v", err)
	}
	if sm.GetCertificateAuthority() == nil {
		t.Error("expected non-nil certificate authority")
	}
	if sm.GetCertificateAuthority() != sm.caManager {
		t.Error("expected GetCertificateAuthority to return the manager's CA")
	}
}
