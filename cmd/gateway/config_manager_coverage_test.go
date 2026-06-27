package main

// Coverage tests for cmd/gateway/config_manager.go.
//
// Every function here is pure file/JSON manipulation with no DB, network, or
// privileged access; tests operate on files inside t.TempDir():
//   - NewConfigManager     (constructor)
//   - getStringValue       (present / wrong-type / missing)
//   - getIntValue          (float64 / int / wrong-type / missing)
//   - LoadDatabaseConfig   (happy, defaults, missing file, bad JSON,
//                           no database section, empty password)
//   - SaveDatabasePassword (happy + verify, missing file, bad JSON,
//                           no database section)
//
// All identifiers are prefixed cfgmCov to avoid clashing with existing helpers.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func cfgmCovWrite(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "privycs.json")
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return p
}

func TestCfgmCovNewConfigManager(t *testing.T) {
	cm := NewConfigManager("/some/path.json")
	if cm == nil || cm.configPath != "/some/path.json" {
		t.Fatalf("NewConfigManager configPath wrong: %+v", cm)
	}
}

func TestCfgmCovGetStringValue(t *testing.T) {
	data := map[string]interface{}{"host": "db.local", "port": 5432.0}
	if got := getStringValue(data, "host", "fallback"); got != "db.local" {
		t.Errorf("present: got %q, want db.local", got)
	}
	if got := getStringValue(data, "port", "fallback"); got != "fallback" {
		t.Errorf("wrong-type should fall back: got %q", got)
	}
	if got := getStringValue(data, "missing", "fallback"); got != "fallback" {
		t.Errorf("missing should fall back: got %q", got)
	}
}

func TestCfgmCovGetIntValue(t *testing.T) {
	data := map[string]interface{}{
		"flt": 5432.0,
		"int": 10,
		"str": "nope",
	}
	if got := getIntValue(data, "flt", -1); got != 5432 {
		t.Errorf("float64: got %d, want 5432", got)
	}
	if got := getIntValue(data, "int", -1); got != 10 {
		t.Errorf("int: got %d, want 10", got)
	}
	if got := getIntValue(data, "str", -1); got != -1 {
		t.Errorf("wrong-type should fall back: got %d", got)
	}
	if got := getIntValue(data, "missing", 99); got != 99 {
		t.Errorf("missing should fall back: got %d", got)
	}
}

func TestCfgmCovLoadDatabaseConfigHappy(t *testing.T) {
	p := cfgmCovWrite(t, `{
		"database": {
			"host": "db.example",
			"port": 6543,
			"name": "mydb",
			"username": "appuser",
			"password": "s3cret",
			"ssl_mode": "require",
			"max_connections": 50,
			"connection_timeout_seconds": 45,
			"max_idle_conns": 5,
			"max_open_conns": 40,
			"conn_max_lifetime_minutes": 15
		}
	}`)
	cm := NewConfigManager(p)
	cfg, err := cm.LoadDatabaseConfig()
	if err != nil {
		t.Fatalf("LoadDatabaseConfig: %v", err)
	}
	if cfg.Host != "db.example" || cfg.Port != 6543 || cfg.Name != "mydb" {
		t.Errorf("basic fields wrong: %+v", cfg)
	}
	if cfg.Username != "appuser" || cfg.Password != "s3cret" || cfg.SSLMode != "require" {
		t.Errorf("auth fields wrong: %+v", cfg)
	}
	if cfg.MaxConnections != 50 || cfg.MaxIdleConns != 5 || cfg.MaxOpenConns != 40 {
		t.Errorf("pool fields wrong: %+v", cfg)
	}
	if cfg.ConnectTimeout != 45*time.Second {
		t.Errorf("ConnectTimeout = %v, want 45s", cfg.ConnectTimeout)
	}
	if cfg.ConnMaxLifetime != 15*time.Minute {
		t.Errorf("ConnMaxLifetime = %v, want 15m", cfg.ConnMaxLifetime)
	}
}

func TestCfgmCovLoadDatabaseConfigDefaults(t *testing.T) {
	// Only a password is set; everything else should use the documented defaults.
	p := cfgmCovWrite(t, `{"database": {"password": "pw"}}`)
	cm := NewConfigManager(p)
	cfg, err := cm.LoadDatabaseConfig()
	if err != nil {
		t.Fatalf("LoadDatabaseConfig defaults: %v", err)
	}
	if cfg.Host != "localhost" || cfg.Port != 5432 || cfg.Name != "privycs" {
		t.Errorf("defaults wrong: %+v", cfg)
	}
	if cfg.Username != "privycs" || cfg.SSLMode != "disable" {
		t.Errorf("default username/ssl wrong: %+v", cfg)
	}
	if cfg.MaxConnections != 25 || cfg.MaxIdleConns != 10 || cfg.MaxOpenConns != 25 {
		t.Errorf("default pool wrong: %+v", cfg)
	}
	if cfg.ConnectTimeout != 30*time.Second || cfg.ConnMaxLifetime != 30*time.Minute {
		t.Errorf("default durations wrong: %+v", cfg)
	}
}

func TestCfgmCovLoadDatabaseConfigMissingFile(t *testing.T) {
	cm := NewConfigManager(filepath.Join(t.TempDir(), "absent.json"))
	if _, err := cm.LoadDatabaseConfig(); err == nil {
		t.Fatal("expected error for missing config file")
	}
}

func TestCfgmCovLoadDatabaseConfigBadJSON(t *testing.T) {
	p := cfgmCovWrite(t, `{not valid json`)
	cm := NewConfigManager(p)
	if _, err := cm.LoadDatabaseConfig(); err == nil {
		t.Fatal("expected parse error for bad JSON")
	}
}

func TestCfgmCovLoadDatabaseConfigNoDatabaseSection(t *testing.T) {
	p := cfgmCovWrite(t, `{"server": {"port": 8080}}`)
	cm := NewConfigManager(p)
	if _, err := cm.LoadDatabaseConfig(); err == nil {
		t.Fatal("expected error when database section is missing")
	}
}

func TestCfgmCovLoadDatabaseConfigEmptyPassword(t *testing.T) {
	p := cfgmCovWrite(t, `{"database": {"host": "x"}}`)
	cm := NewConfigManager(p)
	if _, err := cm.LoadDatabaseConfig(); err == nil {
		t.Fatal("expected error when password not configured")
	}
}

func TestCfgmCovSaveDatabasePasswordHappy(t *testing.T) {
	p := cfgmCovWrite(t, `{
		"database": {"host": "db", "password": "old"},
		"server": {"port": 8080}
	}`)
	cm := NewConfigManager(p)
	if err := cm.SaveDatabasePassword("newpass"); err != nil {
		t.Fatalf("SaveDatabasePassword: %v", err)
	}

	// Re-read and confirm the password was persisted and other fields preserved.
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal saved config: %v", err)
	}
	db, ok := got["database"].(map[string]interface{})
	if !ok {
		t.Fatalf("database section lost: %v", got)
	}
	if db["password"] != "newpass" {
		t.Errorf("password = %v, want newpass", db["password"])
	}
	if db["host"] != "db" {
		t.Errorf("host field not preserved: %v", db["host"])
	}
	if _, ok := got["server"]; !ok {
		t.Error("unrelated server section was dropped")
	}

	// A timestamped backup file should have been created alongside the config.
	entries, err := os.ReadDir(filepath.Dir(p))
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	foundBackup := false
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".json" && len(e.Name()) > len("privycs.json") {
			foundBackup = true
		}
	}
	if !foundBackup {
		t.Error("expected a backup file to be created")
	}
}

func TestCfgmCovSaveDatabasePasswordMissingFile(t *testing.T) {
	cm := NewConfigManager(filepath.Join(t.TempDir(), "absent.json"))
	if err := cm.SaveDatabasePassword("x"); err == nil {
		t.Fatal("expected error for missing config file")
	}
}

func TestCfgmCovSaveDatabasePasswordBadJSON(t *testing.T) {
	p := cfgmCovWrite(t, `{broken`)
	cm := NewConfigManager(p)
	if err := cm.SaveDatabasePassword("x"); err == nil {
		t.Fatal("expected parse error for bad JSON")
	}
}

func TestCfgmCovSaveDatabasePasswordNoDatabaseSection(t *testing.T) {
	p := cfgmCovWrite(t, `{"server": {"port": 8080}}`)
	cm := NewConfigManager(p)
	if err := cm.SaveDatabasePassword("x"); err == nil {
		t.Fatal("expected error when database section is missing")
	}
}
