package main

// Coverage tests for cmd/gateway/overlay_wireguard_config_generator.go.
//
// Scope is limited to functions safe under `go test -short` with no real DB,
// network, or privileged filesystem access:
//   - NewWireGuardConfigGenerator   (constructor / defaults)
//   - generateConfigContent         (pure text assembly adapter)
//   - writeConfigFile               (real file write into a temp dir)
//   - DeleteConfigForPeer           (missing-file no-op + real delete)
//   - ListConfigFiles               (missing dir + populated dir)
//   - GenerateConfigForPeer         (sqlmock SELECT happy path + error)
//   - ValidateConfig                (sqlmock SELECT + each empty-field branch)
//   - GenerateAllConfigs            (sqlmock list happy path + query error)
//
// All identifiers are prefixed owgCov to avoid clashing with existing helpers.

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

var errOwgCov = errors.New("owgcov synthetic db error")

// owgCovGetter returns a getDB closure that always yields the supplied *sql.DB.
func owgCovGetter(db *sql.DB) func() *sql.DB {
	return func() *sql.DB { return db }
}

func TestOwgCovNewGeneratorDefaults(t *testing.T) {
	g := NewWireGuardConfigGenerator(nil)
	if g.configDir != "/etc/wireguard" {
		t.Fatalf("default configDir = %q, want /etc/wireguard", g.configDir)
	}
}

func TestOwgCovGenerateConfigContent(t *testing.T) {
	g := NewWireGuardConfigGenerator(nil)
	cfg := &PeerConfig{
		PeerID:         7,
		CountryCode:    "DE",
		Namespace:      "ns-overlay-peer7",
		PrivateKey:     "PRIVKEY",
		PeerVPNAddress: "10.2.0.7/32",
		DNS:            "1.1.1.1",
		MTU:            1420,
		PeerPublicKey:  "PUBKEY",
		PeerEndpoint:   "vpn.example:51820",
		PeerAllowedIPs: "0.0.0.0/0,::/0",
		PeerKeepalive:  25,
	}
	out := g.generateConfigContent(cfg)
	for _, want := range []string{
		"[Interface]",
		"# Overlay Peer 7 (DE)",
		"PrivateKey = PRIVKEY",
		"Address = 10.2.0.7/32",
		"DNS = 1.1.1.1",
		"MTU = 1420",
		"Table = off",
		"[Peer]",
		"PublicKey = PUBKEY",
		"Endpoint = vpn.example:51820",
		"AllowedIPs = 0.0.0.0/0,::/0",
		"PersistentKeepalive = 25",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("config content missing %q\n---\n%s", want, out)
		}
	}
}

func TestOwgCovWriteConfigFile(t *testing.T) {
	g := NewWireGuardConfigGenerator(nil)
	g.configDir = t.TempDir()
	cfg := &PeerConfig{PeerID: 42}
	path, err := g.writeConfigFile(cfg, "content-42")
	if err != nil {
		t.Fatalf("writeConfigFile: %v", err)
	}
	if filepath.Base(path) != "ovpeer42.conf" {
		t.Fatalf("filename = %q, want ovpeer42.conf", filepath.Base(path))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(data) != "content-42" {
		t.Fatalf("file content = %q, want content-42", string(data))
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("file perm = %v, want 0600", info.Mode().Perm())
	}
}

func TestOwgCovDeleteConfigForPeerMissingIsNoop(t *testing.T) {
	g := NewWireGuardConfigGenerator(nil)
	g.configDir = t.TempDir()
	if err := g.DeleteConfigForPeer(999); err != nil {
		t.Fatalf("DeleteConfigForPeer on missing file should be nil, got %v", err)
	}
}

func TestOwgCovDeleteConfigForPeerRemovesFile(t *testing.T) {
	g := NewWireGuardConfigGenerator(nil)
	g.configDir = t.TempDir()
	path := filepath.Join(g.configDir, "ovpeer5.conf")
	if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
		t.Fatalf("seed file: %v", err)
	}
	if err := g.DeleteConfigForPeer(5); err != nil {
		t.Fatalf("DeleteConfigForPeer: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected file removed, stat err = %v", err)
	}
}

func TestOwgCovListConfigFilesMissingDir(t *testing.T) {
	g := NewWireGuardConfigGenerator(nil)
	g.configDir = filepath.Join(t.TempDir(), "does-not-exist")
	files, err := g.ListConfigFiles()
	if err != nil {
		t.Fatalf("ListConfigFiles missing dir: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("expected empty list, got %v", files)
	}
}

func TestOwgCovListConfigFilesPopulated(t *testing.T) {
	g := NewWireGuardConfigGenerator(nil)
	g.configDir = t.TempDir()
	for _, name := range []string{"ovpeer1.conf", "ovpeer2.conf", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(g.configDir, name), []byte("x"), 0600); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
	}
	if err := os.Mkdir(filepath.Join(g.configDir, "sub"), 0700); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}
	files, err := g.ListConfigFiles()
	if err != nil {
		t.Fatalf("ListConfigFiles: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 .conf files, got %d: %v", len(files), files)
	}
	for _, f := range files {
		if !strings.HasSuffix(f, ".conf") {
			t.Errorf("non-conf file returned: %s", f)
		}
	}
}

func owgCovConfigColumns() []string {
	return []string{
		"id", "interface_id", "interface_name", "private_key", "address",
		"dns", "mtu", "public_key", "endpoint", "allowed_ips",
		"keepalive", "country", "namespace",
	}
}

func TestOwgCovGenerateConfigForPeerHappy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	gen := &WireGuardConfigGenerator{getDB: owgCovGetter(db), configDir: t.TempDir()}

	rows := sqlmock.NewRows(owgCovConfigColumns()).AddRow(
		7, 3, "wg0", "PRIVKEY", "10.2.0.7/32",
		"1.1.1.1", 1420, "PUBKEY", "vpn.example:51820", "0.0.0.0/0,::/0",
		25, "DE", "ns-overlay-peer7",
	)
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(7).WillReturnRows(rows)

	path, err := gen.GenerateConfigForPeer(context.Background(), 7)
	if err != nil {
		t.Fatalf("GenerateConfigForPeer: %v", err)
	}
	if filepath.Base(path) != "ovpeer7.conf" {
		t.Fatalf("path = %q, want ovpeer7.conf", filepath.Base(path))
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "PrivateKey = PRIVKEY") {
		t.Fatalf("written config missing private key:\n%s", data)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestOwgCovGenerateConfigForPeerScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	gen := &WireGuardConfigGenerator{getDB: owgCovGetter(db), configDir: t.TempDir()}
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(99).WillReturnError(errOwgCov)
	if _, err := gen.GenerateConfigForPeer(context.Background(), 99); err == nil {
		t.Fatal("expected error when peer config query fails")
	}
}

func TestOwgCovValidateConfigHappy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	gen := &WireGuardConfigGenerator{getDB: owgCovGetter(db), configDir: t.TempDir()}
	rows := sqlmock.NewRows([]string{"private_key", "address", "public_key", "endpoint"}).
		AddRow("PRIV", "10.2.0.7/32", "PUB", "vpn:51820")
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(7).WillReturnRows(rows)
	if err := gen.ValidateConfig(context.Background(), 7); err != nil {
		t.Fatalf("ValidateConfig happy: %v", err)
	}
}

func TestOwgCovValidateConfigEmptyFields(t *testing.T) {
	cases := []struct {
		name                          string
		priv, addr, pub, ep, wantText string
	}{
		{"emptyPrivate", "", "a", "p", "e", "private key is empty"},
		{"emptyAddress", "k", "", "p", "e", "address is empty"},
		{"emptyPublic", "k", "a", "", "e", "public key is empty"},
		{"emptyEndpoint", "k", "a", "p", "", "endpoint is empty"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer func() { _ = db.Close() }()
			gen := &WireGuardConfigGenerator{getDB: owgCovGetter(db), configDir: t.TempDir()}
			rows := sqlmock.NewRows([]string{"private_key", "address", "public_key", "endpoint"}).
				AddRow(tc.priv, tc.addr, tc.pub, tc.ep)
			mock.ExpectQuery("FROM wireguard_peers").WithArgs(1).WillReturnRows(rows)
			err = gen.ValidateConfig(context.Background(), 1)
			if err == nil || !strings.Contains(err.Error(), tc.wantText) {
				t.Fatalf("want error containing %q, got %v", tc.wantText, err)
			}
		})
	}
}

func TestOwgCovValidateConfigQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	gen := &WireGuardConfigGenerator{getDB: owgCovGetter(db), configDir: t.TempDir()}
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(123).WillReturnError(errOwgCov)
	if err := gen.ValidateConfig(context.Background(), 123); err == nil {
		t.Fatal("expected peer-not-found error")
	}
}

func TestOwgCovGenerateAllConfigsHappy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	gen := &WireGuardConfigGenerator{getDB: owgCovGetter(db), configDir: t.TempDir()}

	// List query returns two peer ids.
	mock.ExpectQuery("SELECT p.id FROM wireguard_peers").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2))
	// Each id triggers a per-peer config query.
	for _, id := range []int{1, 2} {
		mock.ExpectQuery("FROM wireguard_peers").WithArgs(id).WillReturnRows(
			sqlmock.NewRows(owgCovConfigColumns()).AddRow(
				id, 3, "wg0", "PRIV", "10.2.0.0/32",
				"", 0, "PUB", "ep:51820", "0.0.0.0/0,::/0",
				0, "DE", "ns",
			),
		)
	}
	configs, err := gen.GenerateAllConfigs(context.Background())
	if err != nil {
		t.Fatalf("GenerateAllConfigs: %v", err)
	}
	if len(configs) != 2 {
		t.Fatalf("expected 2 configs, got %d: %v", len(configs), configs)
	}
}

func TestOwgCovGenerateAllConfigsQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	gen := &WireGuardConfigGenerator{getDB: owgCovGetter(db), configDir: t.TempDir()}
	mock.ExpectQuery("SELECT p.id FROM wireguard_peers").WillReturnError(errOwgCov)
	if _, err := gen.GenerateAllConfigs(context.Background()); err == nil {
		t.Fatal("expected error when list query fails")
	}
}
