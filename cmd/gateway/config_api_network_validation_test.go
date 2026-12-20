package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestValidateSystemAndNetworkConfigUpdate(t *testing.T) {
	ok := []map[string]interface{}{
		{"system_config": map[string]interface{}{"domain": "example.com"}},
		{"system_config": map[string]interface{}{"domain": ""}},
		{"gateway": map[string]interface{}{"host": "127.0.0.1", "port": float64(8090)}},
		{"gateway": map[string]interface{}{"host": "localhost"}},
		{"frontend": map[string]interface{}{"api_base_url": "https://app.example.com"}},
	}
	for _, u := range ok {
		if msg := validateSystemConfigUpdate(u) + validateNetworkConfigUpdate(u); msg != "" {
			t.Errorf("%v rejected: %s", u, msg)
		}
	}
	bad := []map[string]interface{}{
		{"system_config": map[string]interface{}{"domain": "Example.com"}},
		{"system_config": map[string]interface{}{"domain": "x;y"}},
		{"system_config": map[string]interface{}{"domain": 5}},
		{"gateway": map[string]interface{}{"host": "not a host"}},
		{"gateway": map[string]interface{}{"port": float64(0)}},
		{"gateway": map[string]interface{}{"port": float64(70000)}},
		{"gateway": map[string]interface{}{"port": 8090.5}},
		{"gateway": map[string]interface{}{"port": "8090"}},
		{"frontend": map[string]interface{}{"api_base_url": "javascript:alert(1)"}},
		{"frontend": map[string]interface{}{"api_base_url": "app.example.com"}},
	}
	for _, u := range bad {
		if msg := validateSystemConfigUpdate(u) + validateNetworkConfigUpdate(u); msg == "" {
			t.Errorf("%v accepted", u)
		}
	}
}

// A network save sends only the editable keys; everything else in both
// sections (cors_origins, tls_enabled, latency_api_url) must survive.
func TestNetworkSave_KeepsUnsentKeys(t *testing.T) {
	h := configAPIHandlerWithTempFile(t, `{"gateway":{"host":"127.0.0.1","port":8090,"cors_origins":["https://app.example.com"],"tls_enabled":false},"frontend":{"api_base_url":"https://app.example.com","latency_api_url":"https://gw.example.com/l"}}`)
	body, _ := json.Marshal(map[string]interface{}{
		"gateway":  map[string]interface{}{"host": "127.0.0.1", "port": 8091},
		"frontend": map[string]interface{}{"api_base_url": "https://console.example.com"},
	})
	w := httptest.NewRecorder()
	h.handleConfigPrivycsNetwork(w, httptest.NewRequest(http.MethodPost, "/api/v1/config/privycs/network", bytes.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	raw, _ := os.ReadFile(h.configPath)
	var cfg map[string]map[string]interface{}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg["gateway"]["port"] != float64(8091) || cfg["frontend"]["api_base_url"] != "https://console.example.com" {
		t.Errorf("edits not saved: %v", cfg)
	}
	if cfg["gateway"]["cors_origins"] == nil || cfg["gateway"]["tls_enabled"] != false || cfg["frontend"]["latency_api_url"] == nil {
		t.Errorf("unsent keys lost: %v", cfg)
	}
}

func TestNetworkSave_InvalidIs400AndUnchanged(t *testing.T) {
	const orig = `{"gateway":{"host":"127.0.0.1","port":8090}}`
	h := configAPIHandlerWithTempFile(t, orig)
	body := []byte(`{"gateway":{"port":0}}`)
	w := httptest.NewRecorder()
	h.handleConfigPrivycsNetwork(w, httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status %d", w.Code)
	}
	if raw, _ := os.ReadFile(h.configPath); string(raw) != orig {
		t.Errorf("file changed: %s", raw)
	}
}
