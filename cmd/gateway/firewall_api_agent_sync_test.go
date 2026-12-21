package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// The legacy firewall sync and clear endpoints push the access rules to the
// agents (owner decision 2026-12-21) instead of building chains on the
// gateway host.
func TestFirewallAPI_SyncAndClearTriggerAgentSync(t *testing.T) {
	for name, call := range map[string]func(*FirewallAPIHandler, http.ResponseWriter, *http.Request){
		"sync user":  (*FirewallAPIHandler).SyncUserFirewallRules,
		"sync all":   (*FirewallAPIHandler).SyncAllFirewalls,
		"clear user": (*FirewallAPIHandler).ClearUserFirewallRules,
	} {
		t.Run(name, func(t *testing.T) {
			synced := make(chan struct{}, 1)
			h := &FirewallAPIHandler{syncAgents: func() { synced <- struct{}{} }}
			w := httptest.NewRecorder()
			call(h, w, httptest.NewRequest(http.MethodPost, "/x", strings.NewReader("{}")))
			if w.Code != http.StatusAccepted {
				t.Fatalf("status = %d, want 202: %s", w.Code, w.Body.String())
			}
			select {
			case <-synced:
			case <-time.After(2 * time.Second):
				t.Fatal("agent sync was not started")
			}
		})
	}
}

func TestFirewallAPI_WithoutAgentSyncIs503(t *testing.T) {
	w := httptest.NewRecorder()
	(&FirewallAPIHandler{}).SyncAllFirewalls(w, httptest.NewRequest(http.MethodPost, "/x", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", w.Code)
	}
}
