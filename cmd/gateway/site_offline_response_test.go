package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func decodeSiteOfflineBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v (%s)", err, w.Body.String())
	}
	return body
}

func TestRespondSiteOffline_ConflictWithCode(t *testing.T) {
	w := httptest.NewRecorder()
	respondSiteOffline(w)
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d", w.Code)
	}
	body := decodeSiteOfflineBody(t, w)
	if body["code"] != siteOfflineCode || body["message"] != siteOfflineMessage || body["success"] != false {
		t.Fatalf("unexpected body: %v", body)
	}
}

func TestIsAgentOffline_RecognisesWrappedErrors(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{fmt.Errorf("agent x not connected: %w", ErrAgentNotFound), true},
		{fmt.Errorf("command failed: %w", ErrConnectionClosed), true},
		{fmt.Errorf("dispatch: %w: %w", ErrAgentNotFound, errPeerNeverDispatched), true},
		{errors.New("agent error: config content required"), false},
		{nil, false},
	}
	for _, c := range cases {
		if got := isAgentOffline(c.err); got != c.want {
			t.Errorf("isAgentOffline(%v) = %v, want %v", c.err, got, c.want)
		}
	}
}

func TestRespondAgentCommandError_OfflineVersusFailure(t *testing.T) {
	w := httptest.NewRecorder()
	respondAgentCommandError(w, fmt.Errorf("x: %w", ErrAgentNotFound))
	if w.Code != http.StatusConflict || decodeSiteOfflineBody(t, w)["code"] != siteOfflineCode {
		t.Fatalf("offline agent: want 409 site_offline, got %d %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	respondAgentCommandError(w, errors.New("agent error: boom"))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("agent failure: want 500, got %d", w.Code)
	}
	if _, has := decodeSiteOfflineBody(t, w)["code"]; has {
		t.Fatalf("agent failure must not carry site_offline: %s", w.Body.String())
	}
}

func TestSendUnifiedVPNCommand_OfflineIsRecognised(t *testing.T) {
	g := &Gateway{agents: map[string]*AgentConnection{}}
	err := g.sendUnifiedVPNCommand("site-gone", "start_wireguard_interface", nil)
	if !isAgentOffline(err) {
		t.Fatalf("want an offline error, got %v", err)
	}
}

func TestSendCommandAndWait_OfflineIsRecognised(t *testing.T) {
	g := &Gateway{agents: map[string]*AgentConnection{}}
	_, err := g.SendCommandAndWait("site-gone", "status", nil, 0)
	if !isAgentOffline(err) {
		t.Fatalf("want an offline error, got %v", err)
	}
}

func TestRespondAgentCommandError_TimeoutIs504(t *testing.T) {
	err := fmt.Errorf("command failed: %w", fmt.Errorf("%w after %v", ErrCommandTimeout, "45s"))
	if err.Error() != "command failed: command timeout after 45s" {
		t.Fatalf("the error text must stay as before, got %q", err.Error())
	}
	w := httptest.NewRecorder()
	respondAgentCommandError(w, err)
	if w.Code != http.StatusGatewayTimeout || decodeSiteOfflineBody(t, w)["code"] != siteTimeoutCode {
		t.Fatalf("want 504 site_timeout, got %d %s", w.Code, w.Body.String())
	}
}
