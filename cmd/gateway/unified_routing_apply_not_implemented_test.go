package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ============================================================================
// HandleApplyUnifiedRouting -- honest 501 (lying-handler regression pins)
// ============================================================================
//
// The old handler selected an exit, sent GatewayMessage{Type:
// "apply_unified_routing"} and reported HTTP 200 "applied": true. No agent has
// ever handled that message type -- it is absent from message_protocol.go and
// from dispatchInboundMessage's switch, so the message was discarded at Debug
// level while the gateway claimed the routing had been applied.
//
// These tests pin the honest behavior. Against the old handler they FAIL:
// it returned 400/500/404/503/200 depending on request and DB state, never 501,
// and on the success path emitted "applied": true.

// unifiedApplyNIRequest builds an apply request for the given peer_id var.
func unifiedApplyNIRequest(peerID string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/peers/"+peerID+"/apply", nil)
	return mux.SetURLVars(req, map[string]string{"peer_id": peerID})
}

// TestApplyUnifiedRoutingMessageTypeIsNotSent pins the root cause: the gateway
// must not send a GatewayMessage whose Type no agent handles. "apply_unified_routing"
// is absent from message_protocol.go's constants and from the agent's inbound
// switch, so any send site is by definition a message dropped into the void
// while the caller is told otherwise.
//
// This fails against the old code, which sent exactly that type at
// unified_routing_api.go's apply handler.
func TestApplyUnifiedRoutingMessageTypeIsNotSent(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}

	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		// A send site is a Type: "apply_unified_routing" struct field. Plain
		// prose mentions of the name in comments are fine and expected.
		if strings.Contains(string(src), `Type: "apply_unified_routing"`) {
			t.Errorf("%s sends GatewayMessage Type \"apply_unified_routing\", which no agent handles: "+
				"the message is discarded while the caller is told it was applied", f)
		}
	}
}

// TestApplyUnifiedRoutingIsRegisteredNowhere enforces RULE C: a command type is
// registered on the tracked path ONLY if it is actually dispatched there.
// apply_unified_routing is deliberately NOT dispatched, so it must have no
// CommandType registration, no tracked entry and no DLQ entry. Registering it
// alone would make a non-existent handler admin-reachable via
// POST /api/v1/commands.
func TestApplyUnifiedRoutingIsRegisteredNowhere(t *testing.T) {
	t.Parallel()

	const ct = CommandType("apply_unified_routing")

	if trackedCommandTypes[ct] {
		t.Error("apply_unified_routing must not be in trackedCommandTypes: it is not dispatched on the tracked path")
	}
	for _, got := range TrackedCommandTypes() {
		if got == ct {
			t.Error("apply_unified_routing must not appear in TrackedCommandTypes()")
		}
	}
	if dlqRetryableCommandTypes[ct] {
		t.Error("apply_unified_routing must not be in dlqRetryableCommandTypes: it is not dispatched at all")
	}
	if dlqNeverRetryCommandTypes[ct] {
		t.Error("apply_unified_routing must not be in dlqNeverRetryCommandTypes: register nothing for an undispatched type")
	}
}
