package main

import (
	"encoding/json"
	"testing"
)

func TestP2SslValiTestCloudflareConfigInvalidJSON(t *testing.T) {
	h := &SSLAPIHandler{}
	ok, msg := h.testCloudflareConfig(json.RawMessage(`{not-json`))
	if ok {
		t.Error("expected ok=false for invalid JSON")
	}
	if msg != "Invalid credentials format" {
		t.Errorf("unexpected message: %q", msg)
	}
}

func TestP2SslValiTestCloudflareConfigMissingAPIToken(t *testing.T) {
	h := &SSLAPIHandler{}
	ok, msg := h.testCloudflareConfig(json.RawMessage(`{"apiToken":"","accountId":"abc"}`))
	if ok {
		t.Error("expected ok=false for missing API token")
	}
	if msg != "API Token is required" {
		t.Errorf("unexpected message: %q", msg)
	}
}

func TestP2SslValiTestRoute53Config(t *testing.T) {
	h := &SSLAPIHandler{}
	ok, msg := h.testRoute53Config(json.RawMessage(`{}`))
	if !ok {
		t.Error("expected ok=true (stub implementation)")
	}
	if msg == "" {
		t.Error("expected a non-empty message")
	}
}

func TestP2SslValiTestDigitalOceanConfig(t *testing.T) {
	h := &SSLAPIHandler{}
	ok, msg := h.testDigitalOceanConfig(json.RawMessage(`{}`))
	if !ok {
		t.Error("expected ok=true (stub implementation)")
	}
	if msg == "" {
		t.Error("expected a non-empty message")
	}
}
