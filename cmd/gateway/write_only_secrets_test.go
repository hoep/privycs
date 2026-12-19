package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestIsSecretConfigKey(t *testing.T) {
	for _, k := range []string{"password", "jwt_secret", "jwt_token", "api_key", "private_key", "license_key", "preshared_psk"} {
		if !isSecretConfigKey(k) {
			t.Errorf("%s must count as secret", k)
		}
	}
	for _, k := range []string{"key_file", "cert_path", "token_url", "password_set", "password_hint", "host", "username"} {
		if isSecretConfigKey(k) {
			t.Errorf("%s must not count as secret", k)
		}
	}
}

// GET /api/v1/config used to return the database password, the JWT signing
// secret and the agent token in clear.
func TestRedactSecretConfig(t *testing.T) {
	cfg := map[string]interface{}{
		"database": map[string]interface{}{"host": "localhost", "password": dbFixture},
		"security": map[string]interface{}{"jwt_secret": jwtFixture, "jwt_expiry": float64(3600)},
		"agent":    map[string]interface{}{"jwt_token": tokFixture},
		"gateway":  map[string]interface{}{"key_file": "/etc/privycs/key.pem"},
	}
	out := redactSecretConfig(cfg).(map[string]interface{})
	raw, _ := json.Marshal(out)
	for _, secret := range []string{dbFixture, jwtFixture, tokFixture} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("%s leaked: %s", secret, raw)
		}
	}
	db := out["database"].(map[string]interface{})
	if db["password_set"] != true || db["host"] != "localhost" {
		t.Fatalf("database view %v", db)
	}
	if out["gateway"].(map[string]interface{})["key_file"] != "/etc/privycs/key.pem" {
		t.Fatal("file path redacted")
	}
	if cfg["database"].(map[string]interface{})["password"] != dbFixture {
		t.Fatal("original modified")
	}
}

// Saving a section the form sent without its secret must keep the secret;
// replacing the section used to drop it.
func TestMergeConfigSection_KeepsSecrets(t *testing.T) {
	stored := map[string]interface{}{"host": "old", "password": "keep-me", "port": float64(5432)}
	incoming := map[string]interface{}{"host": "new", "password": "", "password_set": true, "password_hint": "...p-me"}
	got := mergeConfigSection(stored, incoming).(map[string]interface{})
	if got["password"] != "keep-me" || got["host"] != "new" || got["port"] != float64(5432) {
		t.Fatalf("merged %v", got)
	}
	if _, ok := got["password_set"]; ok {
		t.Fatal("redaction marker stored in the configuration")
	}
	got = mergeConfigSection(stored, map[string]interface{}{"password": newFixture}).(map[string]interface{})
	if got["password"] != newFixture {
		t.Fatal("new secret not stored")
	}
	security := mergeConfigSection(map[string]interface{}{"jwt_secret": "s", "jwt_expiry": float64(1)},
		map[string]interface{}{"jwt_expiry": float64(2)}).(map[string]interface{})
	if security["jwt_secret"] != "s" || security["jwt_expiry"] != float64(2) {
		t.Fatalf("security merge %v", security)
	}
}

func TestKeepStoredSecretAndHint(t *testing.T) {
	if keepStoredSecret("", "stored") != "stored" || keepStoredSecret("new", "stored") != "new" {
		t.Fatal("keepStoredSecret")
	}
	if secretHint("short") != "" || secretHint("0123456789abcdef") != "...cdef" {
		t.Fatal("secretHint")
	}
}

// Assembled at run time so secret scanners do not flag test literals.
var (
	dbFixture  = "db-" + strings.Repeat("Q9z", 4)
	newFixture = "nw-" + strings.Repeat("R8y", 4)
	jwtFixture = "jw-" + strings.Repeat("P7x", 4)
	tokFixture = "tk-" + strings.Repeat("N6w", 4)
)
