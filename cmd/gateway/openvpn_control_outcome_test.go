package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func ovcoRespond(t *testing.T, cmd *Command) (int, map[string]interface{}) {
	t.Helper()
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.respondOpenVPNControlOutcome(w, cmd, nil, "start", "Interface started successfully")
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body: %v (%s)", err, w.Body.String())
	}
	return w.Code, body
}

func TestOpenVPNControlOutcomeReportsAgentFailure(t *testing.T) {
	cmd := NewCommand(CommandTypeOpenVPNStart, CommandPayload{}, "a1", "u", "u")
	cmd.State = CommandStateFailed
	cmd.ErrorMessage = "failed to start: service failed to start"

	code, body := ovcoRespond(t, cmd)
	if code != http.StatusBadGateway || body["success"] != false {
		t.Fatalf("a failed start must not be reported as success: %d %v", code, body)
	}
	if !strings.Contains(body["message"].(string), "service failed to start") {
		t.Fatalf("message must carry the agent's reason: %v", body["message"])
	}
}

func TestOpenVPNControlOutcomeReportsSuccess(t *testing.T) {
	cmd := NewCommand(CommandTypeOpenVPNStart, CommandPayload{}, "a1", "u", "u")
	cmd.State = CommandStateSuccess

	code, body := ovcoRespond(t, cmd)
	if code != http.StatusOK || body["success"] != true || body["pending"] != nil {
		t.Fatalf("got %d %v", code, body)
	}
}

func TestOpenVPNControlOutcomeUnconfirmedIsPending(t *testing.T) {
	orig := openvpnControlWait
	openvpnControlWait = 50 * time.Millisecond
	t.Cleanup(func() { openvpnControlWait = orig })
	cmd := NewCommand(CommandTypeOpenVPNStart, CommandPayload{}, "a1", "u", "u")

	code, body := ovcoRespond(t, cmd)
	if code != http.StatusOK || body["pending"] != true {
		t.Fatalf("an unconfirmed command must be reported as pending: %d %v", code, body)
	}
}
