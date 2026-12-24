package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuditActionName(t *testing.T) {
	for _, c := range []struct{ method, template, want string }{
		{"PUT", "/api/v1/users/{id}", "users_updated"},
		{"DELETE", "/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}", "vpn_interfaces_deleted"},
		{"POST", "/api/v1/interfaces/{id}/restart", "interfaces_restart"},
		{"POST", "/api/v1/openvpn/interfaces/{id}/regenerate-configs", "openvpn_interfaces_regenerate_configs"},
		{"POST", "/api/v1/user-groups/{group_id}/network-access", "user_groups_network_access_created"},
		{"POST", "/api/v1/admin/agent/{agent_id}/endpoints", "agent_endpoints_created"},
		{"POST", "/api/v1/email/config", "email_config_updated"},
		{"POST", "/api/v1/auth/api-keys", "auth_api_keys_created"},
		{"POST", "/api/v1/backup/restore", "backup_restore"},
		{"POST", "/{id}", "changed"},
	} {
		if got := auditActionName(c.method, c.template); got != c.want {
			t.Errorf("%s %s = %s, want %s", c.method, c.template, got, c.want)
		}
	}
}

func TestAuditedRoute(t *testing.T) {
	for _, c := range []struct {
		method, template string
		want             bool
	}{
		{"GET", "/api/v1/users", false},
		{"PUT", "/api/v1/users/{id}", true},
		{"POST", "/api/v1/ssl/config/test", false},
		{"POST", "/api/v1/auth/login", false},
		{"PATCH", "/api/v1/user/settings", false},
		{"PUT", "/api/v1/user/notifications/thresholds", true},
		{"POST", "", true},
	} {
		if got := auditedRoute(c.method, c.template); got != c.want {
			t.Errorf("%s %s = %v", c.method, c.template, got)
		}
	}
}

func TestRedactAuditRequest(t *testing.T) {
	got := redactAuditRequest(map[string]interface{}{
		"name": "wg1", "publicKey": "PUB", "encryptionKey": "E", "account_number": "123", "enabled": true,
		"config": "[Interface]\nPrivateKey = abc", "notes": strings.Repeat("x", 600),
		"peers": []interface{}{map[string]interface{}{"presharedKey": "P", "password": "p"}},
	})
	peer := got["peers"].([]interface{})[0].(map[string]interface{})
	for name, value := range map[string]interface{}{
		"encryptionKey": got["encryptionKey"], "account_number": got["account_number"], "config": got["config"],
		"presharedKey": peer["presharedKey"], "password": peer["password"],
	} {
		if value != auditRedactedValue {
			t.Errorf("%s = %v", name, value)
		}
	}
	if got["name"] != "wg1" || got["publicKey"] != "PUB" || got["enabled"] != true || len(got["notes"].(string)) > 510 {
		t.Errorf("state %v", got)
	}
	big := map[string]interface{}{"name": "n", "list": []interface{}{}}
	for i := 0; i < 200; i++ {
		big["list"] = append(big["list"].([]interface{}), strings.Repeat("y", 400))
	}
	if got := redactAuditRequest(big); got["name"] != "n" || got["list"] != nil {
		t.Error("an oversized state must keep only its plain values")
	}
	if redactAuditRequest(nil) != nil {
		t.Error("no state must stay no state")
	}
}

func TestAuditResponseOutcome(t *testing.T) {
	for _, c := range []struct {
		status int
		body   string
		ok     bool
		reason string
	}{
		{200, `{"success":true}`, true, ""},
		{200, `{"success": false, "error":"busy"}`, false, "busy"},
		{409, `{"error":"in use"}`, false, "in use"},
	} {
		w := &auditResponse{siteAuditWriter: siteAuditWriter{ResponseWriter: httptest.NewRecorder()}}
		w.WriteHeader(c.status)
		_, _ = w.Write([]byte(c.body))
		w.Flush()
		if status, ok, reason := w.outcome(); status != c.status || ok != c.ok || reason != c.reason {
			t.Errorf("%d %s = %d %v %q", c.status, c.body, status, ok, reason)
		}
	}
	w := &auditResponse{siteAuditWriter: siteAuditWriter{ResponseWriter: httptest.NewRecorder()}}
	_, _ = w.Write([]byte(strings.Repeat("a", 3000)))
	if w.head.Len() != siteAuditErrorLimit {
		t.Errorf("kept %d bytes", w.head.Len())
	}
}

// Reading the state never stops a change, not even with a panic.
func TestAuditStateBefore(t *testing.T) {
	r := httptest.NewRequest(http.MethodDelete, "/peers/5", nil)
	r.Header.Set("Authorization", "Bearer x")
	read := func(h http.HandlerFunc) map[string]interface{} { return auditStateBefore(h, r, "/peers/{id}") }
	got := read(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer x" {
			t.Errorf("read with %s %v", r.Method, r.Header)
		}
		_, _ = w.Write([]byte(`{"success":true,"peer":{"peer_name":"laptop","private_key":"k"}}`))
	})
	if auditResourceName(nil, got) != "laptop" || got["private_key"] != auditRedactedValue {
		t.Errorf("state %v", got)
	}
	if read(func(http.ResponseWriter, *http.Request) { panic("boom") }) != nil ||
		read(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) }) != nil {
		t.Error("an unreadable state must be unknown")
	}
	if auditStateBefore(http.NotFoundHandler(), r, "/peers") != nil {
		t.Error("a list is not an entry")
	}
}
