package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// GET responses must never carry a DNS provider secret.
func TestRedactDNSCredentials(t *testing.T) {
	creds := dnsCredentialValues{"apiToken": "cf-token-0123456789abcd", "accountId": "acc-1", "secretAccessKey": ""}
	out := redactDNSCredentials(creds)
	raw, _ := json.Marshal(out)
	if strings.Contains(string(raw), "0123456789") {
		t.Fatalf("secret leaked: %s", raw)
	}
	if out["apiTokenSet"] != true || out["apiTokenHint"] != "...abcd" {
		t.Errorf("set/hint wrong: %v", out)
	}
	if out["accountId"] != "acc-1" {
		t.Error("non-secret field dropped")
	}
	if _, ok := out["secretAccessKeySet"]; ok {
		t.Error("empty secret reported as set")
	}
}

func TestSecretHint_ShortSecretsGetNone(t *testing.T) {
	if secretHint("short") != "" {
		t.Error("short secret must not be hinted")
	}
}

// A blank secret field keeps the stored value; a new one replaces it.
func TestKeepStoredSecrets(t *testing.T) {
	stored := dnsCredentialValues{"apiToken": "stored-token", "token": "do-token"}
	creds := dnsCredentialValues{"apiToken": "", "accountId": "a"}
	keepStoredSecrets(creds, stored)
	if creds["apiToken"] != "stored-token" || creds["token"] != "do-token" {
		t.Errorf("not filled: %v", creds)
	}
	creds = dnsCredentialValues{"apiToken": "new-token"}
	keepStoredSecrets(creds, stored)
	if creds["apiToken"] != "new-token" {
		t.Error("entered token overwritten")
	}

	filled, err := fillStoredSecretsJSON(json.RawMessage(`{"apiToken":"","accountId":"x"}`), stored)
	if err != nil || !strings.Contains(string(filled), "stored-token") {
		t.Fatalf("fillStoredSecretsJSON: %s %v", filled, err)
	}
	if _, err := fillStoredSecretsJSON(json.RawMessage(`not json`), stored); err == nil {
		t.Error("invalid JSON accepted")
	}
}
