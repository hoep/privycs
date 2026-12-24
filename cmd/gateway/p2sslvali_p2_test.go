package main

import (
	"context"
	"encoding/json"
	"testing"
)

func TestP2SslValiTestCloudflareConfigInvalidJSON(t *testing.T) {
	h := &SSLAPIHandler{}
	ok, msg := h.testCloudflareConfig(context.Background(), "example.com", json.RawMessage(`{not-json`))
	if ok {
		t.Error("expected ok=false for invalid JSON")
	}
	if msg != "Invalid credentials format" {
		t.Errorf("unexpected message: %q", msg)
	}
}

func TestP2SslValiTestCloudflareConfigMissingAPIToken(t *testing.T) {
	h := &SSLAPIHandler{}
	ok, msg := h.testCloudflareConfig(context.Background(), "example.com", json.RawMessage(`{"apiToken":"","accountId":"abc"}`))
	if ok {
		t.Error("expected ok=false for missing API token")
	}
	if msg != "API Token is required" {
		t.Errorf("unexpected message: %q", msg)
	}
}
