package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"testing"
	"time"
)

// ============================================================================
// uc7wsconn_ultracov_test.go
// ----------------------------------------------------------------------------
// Coverage for cmd/agent/websocket_agent_connection.go.
//
// The connection lifecycle methods (connect/messageHandler/writerLoop/ping
// Sender/connectionManager) all require a live WebSocket + background goroutines
// and are intentionally NOT exercised here (they would leak goroutines and read
// the shared package vars, breaking `go test -race`).
//
// Instead this file drives the pure / channel-backed methods DIRECTLY:
//   - sendMessage / sendMessageBulk       (JSON + gzip serialization to chans)
//   - sendMessageDirect / writeRawToConn  (nil-conn guard branches)
//   - sendConfigUpdateResponse            (config-update reply builder)
//   - sendHomeNetUpdateResponse           (home-net reply builder)
//   - sendOpenvpnResponse                 (openvpn reply builder)
//   - handleSuricataConfigUpdate          (invalid-config early-return branch)
//   - handleSuricataUpdateHomeNet         (invalid-home_net early-return branch)
//   - dispatchInboundMessage              (unknown-type default branch)
//
// All identifiers are prefixed "Uc7WsConn" to avoid collisions with the many
// other *_ultracov_test.go files in this package. No package-level var swaps are
// required, so these tests are safe under -race; none call t.Parallel().
// ============================================================================

// uc7WsConnDecodeText reads one queued priority (TextMessage) payload from the
// channel and unmarshals it into a GatewayMessage.
func uc7WsConnDecodeText(t *testing.T, ch chan []byte) GatewayMessage {
	t.Helper()
	select {
	case data := <-ch:
		var msg GatewayMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("failed to unmarshal queued message: %v", err)
		}
		return msg
	case <-time.After(time.Second):
		t.Fatal("expected a message on the channel, got none")
		return GatewayMessage{}
	}
}

// ----------------------------------------------------------------------------
// sendMessage
// ----------------------------------------------------------------------------

func TestUc7WsConnSendMessageSuccess(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	msg := GatewayMessage{Type: "heartbeat", RequestID: "r1", Data: map[string]interface{}{"k": "v"}}

	if err := w.sendMessage(msg); err != nil {
		t.Fatalf("sendMessage returned unexpected error: %v", err)
	}

	got := uc7WsConnDecodeText(t, w.prioritySendCh)
	if got.Type != "heartbeat" || got.RequestID != "r1" {
		t.Fatalf("queued message mismatch: %+v", got)
	}
	if got.Data["k"] != "v" {
		t.Fatalf("queued message data mismatch: %+v", got.Data)
	}
}

func TestUc7WsConnSendMessageChannelFull(t *testing.T) {
	// cap 1, pre-filled -> the next send must hit the `default` (full) branch.
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	w.prioritySendCh <- []byte("occupied")

	err := w.sendMessage(GatewayMessage{Type: "command"})
	if err == nil {
		t.Fatal("expected error when priority channel is full, got nil")
	}
}

// ----------------------------------------------------------------------------
// sendMessageBulk  (gzip round-trip + full branch)
// ----------------------------------------------------------------------------

func TestUc7WsConnSendMessageBulkGzipRoundTrip(t *testing.T) {
	w := &WebSocketAgent{bulkSendCh: make(chan []byte, 1)}
	orig := GatewayMessage{
		Type: "vpn_metrics",
		Data: map[string]interface{}{"iface": "wg0", "n": float64(169)},
	}

	if err := w.sendMessageBulk(orig); err != nil {
		t.Fatalf("sendMessageBulk returned unexpected error: %v", err)
	}

	select {
	case compressed := <-w.bulkSendCh:
		gz, err := gzip.NewReader(bytes.NewReader(compressed))
		if err != nil {
			t.Fatalf("payload is not valid gzip: %v", err)
		}
		raw, err := io.ReadAll(gz)
		if err != nil {
			t.Fatalf("failed to decompress payload: %v", err)
		}
		_ = gz.Close()

		var got GatewayMessage
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("decompressed payload is not valid JSON: %v", err)
		}
		if got.Type != "vpn_metrics" || got.Data["iface"] != "wg0" {
			t.Fatalf("round-trip mismatch: %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("expected a compressed message on the bulk channel, got none")
	}
}

func TestUc7WsConnSendMessageBulkChannelFull(t *testing.T) {
	w := &WebSocketAgent{bulkSendCh: make(chan []byte, 1)}
	w.bulkSendCh <- []byte("occupied")

	err := w.sendMessageBulk(GatewayMessage{Type: "vpn_metrics"})
	if err == nil {
		t.Fatal("expected error when bulk channel is full, got nil")
	}
}

// ----------------------------------------------------------------------------
// sendMessageDirect / writeRawToConn  (nil-conn guard branches)
// ----------------------------------------------------------------------------

func TestUc7WsConnSendMessageDirectNilConn(t *testing.T) {
	w := &WebSocketAgent{} // conn is nil
	err := w.sendMessageDirect(GatewayMessage{Type: "auth"})
	if err == nil {
		t.Fatal("expected error when connection is nil, got nil")
	}
}

func TestUc7WsConnWriteRawToConnNilConn(t *testing.T) {
	w := &WebSocketAgent{} // conn is nil -> must return without panic
	// Both message-type constants should hit the same nil-conn early return.
	w.writeRawToConn([]byte("payload"), 1)
	w.writeRawToConn(nil, 2)
}

// ----------------------------------------------------------------------------
// sendConfigUpdateResponse
// ----------------------------------------------------------------------------

func TestUc7WsConnSendConfigUpdateResponseSuccess(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	w.sendConfigUpdateResponse("req-42", true, "all good")

	got := uc7WsConnDecodeText(t, w.prioritySendCh)
	if got.Type != "suricata_config_update_result" || got.RequestID != "req-42" {
		t.Fatalf("unexpected response envelope: %+v", got)
	}
	if got.Data["success"] != true || got.Data["message"] != "all good" {
		t.Fatalf("unexpected response data: %+v", got.Data)
	}
}

func TestUc7WsConnSendConfigUpdateResponseChannelFull(t *testing.T) {
	// Full channel -> sendMessage errors; method must log and not panic.
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	w.prioritySendCh <- []byte("occupied")
	w.sendConfigUpdateResponse("req-x", false, "failure text")
}

// ----------------------------------------------------------------------------
// sendHomeNetUpdateResponse
// ----------------------------------------------------------------------------

func TestUc7WsConnSendHomeNetUpdateResponseSuccess(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	w.sendHomeNetUpdateResponse("hn-1", true, "home net updated")

	got := uc7WsConnDecodeText(t, w.prioritySendCh)
	if got.Type != "suricata_home_net_update_result" || got.RequestID != "hn-1" {
		t.Fatalf("unexpected response envelope: %+v", got)
	}
	if got.Data["success"] != true || got.Data["message"] != "home net updated" {
		t.Fatalf("unexpected response data: %+v", got.Data)
	}
}

func TestUc7WsConnSendHomeNetUpdateResponseChannelFull(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	w.prioritySendCh <- []byte("occupied")
	w.sendHomeNetUpdateResponse("hn-2", false, "nope")
}

// ----------------------------------------------------------------------------
// sendOpenvpnResponse
// ----------------------------------------------------------------------------

func TestUc7WsConnSendOpenvpnResponseSuccess(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	res := &CommandResult{Success: true, Result: "iface-up", Error: ""}
	w.sendOpenvpnResponse("ov-1", "start", res)

	got := uc7WsConnDecodeText(t, w.prioritySendCh)
	if got.Type != "response" || got.RequestID != "ov-1" {
		t.Fatalf("unexpected response envelope: %+v", got)
	}
	if got.Data["success"] != true || got.Data["result"] != "iface-up" {
		t.Fatalf("unexpected response data: %+v", got.Data)
	}
}

func TestUc7WsConnSendOpenvpnResponseFailureBranch(t *testing.T) {
	// result.Success=false exercises the error-logging branch in the builder.
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	res := &CommandResult{Success: false, Error: "boom"}
	w.sendOpenvpnResponse("ov-2", "restart", res)

	got := uc7WsConnDecodeText(t, w.prioritySendCh)
	if got.Data["success"] != false || got.Data["error"] != "boom" {
		t.Fatalf("unexpected response data: %+v", got.Data)
	}
}

// ----------------------------------------------------------------------------
// handleSuricataConfigUpdate  (invalid/missing config early return)
// ----------------------------------------------------------------------------

func TestUc7WsConnHandleSuricataConfigUpdateMissingConfig(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	// No "config" key -> handler must send a failure response and return early.
	w.handleSuricataConfigUpdate(GatewayMessage{
		Type:      "suricata_config_update",
		RequestID: "cfg-err",
		Data:      map[string]interface{}{},
	})

	got := uc7WsConnDecodeText(t, w.prioritySendCh)
	if got.Type != "suricata_config_update_result" || got.RequestID != "cfg-err" {
		t.Fatalf("unexpected response envelope: %+v", got)
	}
	if got.Data["success"] != false {
		t.Fatalf("expected success=false for missing config, got: %+v", got.Data)
	}
}

func TestUc7WsConnHandleSuricataConfigUpdateWrongType(t *testing.T) {
	// "config" present but not a map -> same early-return failure path.
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	w.handleSuricataConfigUpdate(GatewayMessage{
		Type:      "suricata_config_update",
		RequestID: "cfg-wrong",
		Data:      map[string]interface{}{"config": "not-a-map"},
	})

	got := uc7WsConnDecodeText(t, w.prioritySendCh)
	if got.Data["success"] != false {
		t.Fatalf("expected success=false for wrong-typed config, got: %+v", got.Data)
	}
}

// ----------------------------------------------------------------------------
// handleSuricataUpdateHomeNet  (missing/invalid home_net early return)
// ----------------------------------------------------------------------------

func TestUc7WsConnHandleSuricataUpdateHomeNetMissing(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	w.handleSuricataUpdateHomeNet(GatewayMessage{
		Type:      "suricata_update_home_net",
		RequestID: "hn-missing",
		Data:      map[string]interface{}{},
	})

	got := uc7WsConnDecodeText(t, w.prioritySendCh)
	if got.Type != "suricata_home_net_update_result" || got.RequestID != "hn-missing" {
		t.Fatalf("unexpected response envelope: %+v", got)
	}
	if got.Data["success"] != false {
		t.Fatalf("expected success=false for missing home_net, got: %+v", got.Data)
	}
}

func TestUc7WsConnHandleSuricataUpdateHomeNetEmpty(t *testing.T) {
	// Present but empty string -> also the invalid branch.
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}
	w.handleSuricataUpdateHomeNet(GatewayMessage{
		Type:      "suricata_update_home_net",
		RequestID: "hn-empty",
		Data:      map[string]interface{}{"home_net": ""},
	})

	got := uc7WsConnDecodeText(t, w.prioritySendCh)
	if got.Data["success"] != false {
		t.Fatalf("expected success=false for empty home_net, got: %+v", got.Data)
	}
}

// ----------------------------------------------------------------------------
// dispatchInboundMessage  (unknown-type default branch)
// ----------------------------------------------------------------------------

func TestUc7WsConnDispatchInboundMessageUnknownType(t *testing.T) {
	// The default branch only logs; it must not panic or block. No conn / chans
	// needed because no handler is invoked for an unrecognized type.
	w := &WebSocketAgent{}
	w.dispatchInboundMessage(GatewayMessage{Type: "this_type_does_not_exist"})
	w.dispatchInboundMessage(GatewayMessage{Type: ""})
}
