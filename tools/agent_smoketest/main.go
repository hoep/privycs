// Command agent_smoketest is a lightweight FAKE privycs agent used only as a
// test fixture for the high-risk WireGuard/overlay service-extraction
// verification (the L4 write-probe + L5 overlay-inventory scenario probe in
// scripts/smoke_gateway.sh).
//
// WHY a fake agent: a second REAL agent on this host is unsafe -- the real agent
// launches host-global workers (CrowdSec infra, wireguard kernel monitor,
// security reporters) that would collide with the production agent-privycs-dev
// and pollute the DB. This fixture instead speaks just enough of the agent<->
// gateway WebSocket protocol to (a) register as a connected agent, (b) RECORD
// every command the gateway sends it (so a probe can assert the gateway-side
// WG-apply orchestration emitted the right config), and (c) answer the
// read-only list_overlay_client_routing query with a canned inventory. It
// performs NO privileged kernel ops, so it cannot disturb the host.
//
// Auth uses the gateway's documented legacy fallback: validateJWTToken accepts
// any token with the "agent-token-" prefix, so no enrollment is required.
//
// Usage:
//
//	go run ./tools/agent_smoketest -gateway ws://localhost:8090/ws/agent \
//	    -id agent-smoketest -record /tmp/agent_smoketest_commands.jsonl
//
// It runs until SIGINT/SIGTERM (or -duration elapses), then disconnects cleanly.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// gatewayMessage mirrors cmd/gateway.GatewayMessage on the wire. We keep a local
// copy (rather than importing cmd/gateway, which is package main) so the fixture
// stays decoupled from the gateway binary.
type gatewayMessage struct {
	Type      string                 `json:"type"`
	AgentID   string                 `json:"agent_id"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	RequestID string                 `json:"request_id,omitempty"`
}

// safeConn serializes all writes; gorilla/websocket permits only one concurrent
// writer.
type safeConn struct {
	mu   sync.Mutex
	conn *websocket.Conn
}

func (s *safeConn) writeJSON(v interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn.WriteJSON(v)
}

func main() {
	// run() owns all deferred cleanup and returns an exit code; os.Exit lives only
	// here so deferred Close/Stop calls always run before the process exits.
	os.Exit(run())
}

func run() int {
	var (
		gatewayURL  = flag.String("gateway", "ws://localhost:8090/ws/agent", "gateway WebSocket URL")
		agentID     = flag.String("id", "agent-smoketest", "agent id to register as")
		recordPath  = flag.String("record", "", "optional path to append received commands as JSONL")
		durationStr = flag.String("duration", "0", "run duration (e.g. 30s); 0 = until signal")
	)
	flag.Parse()

	dur, err := time.ParseDuration(*durationStr)
	if err != nil {
		log.Printf("invalid -duration: %v", err)
		return 1
	}

	var recorder *os.File
	if *recordPath != "" {
		recorder, err = os.OpenFile(*recordPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600) // #nosec G304 -- test fixture, path is operator-supplied
		if err != nil {
			log.Printf("open record file: %v", err)
			return 1
		}
		defer func() { _ = recorder.Close() }()
	}

	conn, _, err := websocket.DefaultDialer.Dial(*gatewayURL, nil)
	if err != nil {
		log.Printf("dial %s: %v", *gatewayURL, err)
		return 1
	}
	sc := &safeConn{conn: conn}
	defer func() { _ = conn.Close() }()

	// Auth handshake -- token uses the documented agent-token- legacy fallback.
	auth := gatewayMessage{
		Type:      "auth",
		AgentID:   *agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"agent_id":      *agentID,
			"location":      "smoketest",
			"token":         "agent-token-" + *agentID,
			"version":       "0.0.0-smoketest",
			"build_number":  "0",
			"is_container":  true,
			"awg_capable":   false,
			"local_subnets": []string{},
		},
	}
	if err := sc.writeJSON(auth); err != nil {
		log.Printf("send auth: %v", err)
		return 1
	}
	log.Printf("agent_smoketest: auth sent as %s -> %s", *agentID, *gatewayURL)

	done := make(chan struct{})

	// Reader: handle auth ack, answer commands, ignore pushes.
	go func() {
		defer close(done)
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				log.Printf("agent_smoketest: read closed: %v", err)
				return
			}
			var msg gatewayMessage
			if err := json.Unmarshal(raw, &msg); err != nil {
				continue // ignore non-JSON / gzip frames we don't speak
			}
			switch msg.Type {
			case "auth":
				if ok, _ := msg.Data["authenticated"].(bool); ok {
					log.Printf("agent_smoketest: registered as %s (connected)", *agentID)
				} else {
					log.Printf("agent_smoketest: auth REJECTED: %v", msg.Data["message"])
				}
			case "command":
				handleCommand(sc, *agentID, msg, recorder)
			default:
				// Config pushes (system_config, routing_sync, ip_rules_sync,
				// wireguard_interface_sync, ...) are fire-and-forget. We record
				// them so a probe can assert what the gateway pushed.
				recordFrame(recorder, msg)
				// Some non-"command" messages are sent via sendCommandWithTimeout
				// and the gateway BLOCKS on a response correlated by request_id
				// (e.g. ipsec_update_interface). Ack any message that carries a
				// request_id so those calls don't time out. Harmless for true
				// fire-and-forget pushes: the gateway ignores responses whose
				// request_id is not in its pendingCommands map.
				if msg.RequestID != "" {
					_ = sc.writeJSON(gatewayMessage{
						Type:      "response",
						AgentID:   *agentID,
						Timestamp: time.Now(),
						RequestID: msg.RequestID,
						Data:      map[string]interface{}{"success": true},
					})
				}
			}
		}
	}()

	// Heartbeat keeps the connection marked live.
	hb := time.NewTicker(15 * time.Second)
	defer hb.Stop()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	var deadline <-chan time.Time
	if dur > 0 {
		deadline = time.After(dur)
	}

	for {
		select {
		case <-done:
			return 0
		case <-sig:
			log.Printf("agent_smoketest: signal received, disconnecting")
			return 0
		case <-deadline:
			log.Printf("agent_smoketest: duration elapsed, disconnecting")
			return 0
		case <-hb.C:
			_ = sc.writeJSON(gatewayMessage{
				Type:      "heartbeat",
				AgentID:   *agentID,
				Timestamp: time.Now(),
				Data:      map[string]interface{}{},
			})
		}
	}
}

// handleCommand records the inbound command and replies with a response
// correlated by request_id. Every command gets a success ack; the read-only
// list_overlay_client_routing query gets a canned, empty-but-well-formed
// inventory so the overlay-inventory admin endpoint returns 200.
func handleCommand(sc *safeConn, agentID string, msg gatewayMessage, recorder *os.File) {
	cmd, _ := msg.Data["command"].(string)
	recordFrame(recorder, msg)

	data := map[string]interface{}{"success": true}
	if cmd == "list_overlay_client_routing" {
		// A well-formed empty inventory: no rules/routes/namespaces applied.
		// A real WG-apply probe will assert against a populated shape later.
		data["rules"] = []interface{}{}
		data["routes"] = []interface{}{}
		data["namespaces"] = []interface{}{}
		data["interfaces"] = []interface{}{}
	}

	resp := gatewayMessage{
		Type:      "response",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: msg.RequestID,
		Data:      data,
	}
	if err := sc.writeJSON(resp); err != nil {
		log.Printf("agent_smoketest: failed to reply to command %q: %v", cmd, err)
	}
}

// recordFrame appends a compact JSON line {type, command, request_id, data} for
// any inbound frame, so a probe can assert what the gateway sent -- including the
// full payload (e.g. the merged effective config in an ipsec_update_interface
// command). The leading "type"/"command" keys are preserved so the gates'
// `grep '"type":"..."'` assertions keep matching.
func recordFrame(recorder *os.File, msg gatewayMessage) {
	if recorder == nil {
		return
	}
	cmd, _ := msg.Data["command"].(string)
	line, _ := json.Marshal(map[string]interface{}{
		"type":       msg.Type,
		"command":    cmd,
		"request_id": msg.RequestID,
		"data":       msg.Data,
	})
	_, _ = recorder.Write(append(line, '\n'))
}
