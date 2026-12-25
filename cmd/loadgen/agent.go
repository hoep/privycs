package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// perAgentMsgCap is the hard per-connection ceiling the gateway enforces
// (websocket_connection_handler.go throttles above 500 msg/s/agent). We stay
// well below it and clamp any burst rate to this value.
const perAgentMsgCap = 500

// fakeAgent drives one WebSocket connection that speaks the real
// agent<->gateway protocol.
type fakeAgent struct {
	id       string
	location string
	secret   string
	version  string
	build    string

	gatewayURL string
	tlsConfig  *tls.Config

	metricsInterval   time.Duration
	heartbeatInterval time.Duration
	peersPerAgent     int

	stats *runStats

	conn *websocket.Conn
	// writes are serialized through a single writer goroutine via sendCh so we
	// never call WriteMessage concurrently (gorilla forbids it).
	sendCh chan LoadGenMessage
}

// runStats holds atomically-updated counters for the periodic summary line.
type runStats struct {
	activeAgents int64
	msgsSent     int64
	errors       int64
	authFailures int64
}

func (s *runStats) incSent()   { atomic.AddInt64(&s.msgsSent, 1) }
func (s *runStats) incErr()    { atomic.AddInt64(&s.errors, 1) }
func (s *runStats) incActive() { atomic.AddInt64(&s.activeAgents, 1) }
func (s *runStats) decActive() { atomic.AddInt64(&s.activeAgents, -1) }
func (s *runStats) incAuthFail() {
	atomic.AddInt64(&s.authFailures, 1)
	atomic.AddInt64(&s.errors, 1)
}

// connectAndAuth dials the gateway, performs the auth handshake, and blocks
// until authenticated==true is received or the 10s deadline elapses.
func (a *fakeAgent) connectAndAuth() error {
	token, err := mintAgentJWT(a.id, a.location, a.secret)
	if err != nil {
		return err
	}

	dialer := websocket.Dialer{
		TLSClientConfig:  a.tlsConfig,
		HandshakeTimeout: 15 * time.Second,
	}
	conn, _, err := dialer.Dial(a.gatewayURL, nil)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	a.conn = conn

	// Send auth as the first frame.
	authBytes, err := json.Marshal(buildAuthMessage(a.id, token, a.location, a.version, a.build))
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("marshal auth: %w", err)
	}
	if err := conn.WriteMessage(websocket.TextMessage, authBytes); err != nil {
		_ = conn.Close()
		return fmt.Errorf("write auth: %w", err)
	}
	a.stats.incSent()

	// Read the auth reply with a 10s deadline.
	_ = conn.SetReadDeadline(time.Now().Add(45 * time.Second)) // as the real agent
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			_ = conn.Close()
			return fmt.Errorf("read auth reply: %w", err)
		}
		var reply LoadGenMessage
		if err := json.Unmarshal(raw, &reply); err != nil {
			continue // ignore anything we can't parse; keep waiting for auth
		}
		if reply.Type != "auth" {
			continue // config/sync frames may arrive; wait for the auth verdict
		}
		authed, _ := reply.Data["authenticated"].(bool)
		if !authed {
			_ = conn.Close()
			msg, _ := reply.Data["message"].(string)
			return fmt.Errorf("authentication rejected: %s", msg)
		}
		break
	}
	_ = conn.SetReadDeadline(time.Time{}) // clear deadline
	return nil
}

// run manages the full lifecycle of one fake agent until stop is closed.
func (a *fakeAgent) run(stop <-chan struct{}, burst *burstConfig) {
	if err := a.connectAndAuth(); err != nil {
		a.stats.incAuthFail()
		logf("agent %s auth failed: %v", a.id, err)
		return
	}
	a.stats.incActive()
	defer a.stats.decActive()

	a.sendCh = make(chan LoadGenMessage, 256)
	writerDone := make(chan struct{})
	go a.writer(writerDone)

	// Drain inbound frames (config/sync/commands) so the read buffer never
	// stalls; we don't act on them, we just keep the connection healthy.
	go a.reader(stop)

	defer func() {
		close(a.sendCh)
		<-writerDone
		_ = a.conn.Close()
	}()

	metricsTicker := time.NewTicker(a.metricsInterval)
	defer metricsTicker.Stop()
	heartbeatTicker := time.NewTicker(a.heartbeatInterval)
	defer heartbeatTicker.Stop()

	// Burst ticker only active when a burst config with a positive rate exists.
	var burstTicker *time.Ticker
	var burstC <-chan time.Time
	if burst != nil && burst.suricataPerSec > 0 {
		burstTicker = time.NewTicker(time.Second)
		burstC = burstTicker.C
		defer burstTicker.Stop()
	}

	peerKeys := make([]string, a.peersPerAgent)
	for i := range peerKeys {
		peerKeys[i] = fmt.Sprintf("%s-peer-%04d", a.id, i)
	}

	for {
		select {
		case <-stop:
			return
		case <-metricsTicker.C:
			// Mirror a real agent: ONE consolidated agent_metrics message per cycle
			// carrying system + network + vpn, where the vpn object embeds all peers
			// (driving wireguard_metrics_timeseries). Real agents do NOT send separate
			// peer_traffic messages, so neither do we — one message per agent per cycle.
			a.enqueue(buildMetricsMessage(a.id, a.location, "wg0", peerKeys))
		case <-heartbeatTicker.C:
			a.enqueue(buildHeartbeatMessage(a.id))
		case <-burstC:
			// Clamp so metrics + peers + burst never exceed the per-agent cap.
			n := burst.suricataPerSec
			if n > perAgentMsgCap/2 {
				n = perAgentMsgCap / 2
			}
			for i := 0; i < n; i++ {
				a.enqueue(buildSuricataAlertMessage(a.id))
			}
		}
	}
}

// enqueue hands a message to the writer goroutine without ever blocking the
// scheduling loop; if the buffer is full we drop and count an error rather than
// stall the whole agent (mirrors the gateway's own drop-on-full behaviour).
func (a *fakeAgent) enqueue(msg LoadGenMessage) {
	select {
	case a.sendCh <- msg:
	default:
		a.stats.incErr()
	}
}

// writer is the single goroutine allowed to write to the connection.
func (a *fakeAgent) writer(done chan<- struct{}) {
	defer close(done)
	for msg := range a.sendCh {
		b, err := json.Marshal(msg)
		if err != nil {
			a.stats.incErr()
			continue
		}
		_ = a.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := a.conn.WriteMessage(websocket.TextMessage, b); err != nil {
			a.stats.incErr()
			return // connection is broken; stop writing
		}
		a.stats.incSent()
	}
}

// reader drains inbound frames so the gateway's writes (config sync, commands,
// pings) don't back up. It exits when the connection closes or stop fires.
func (a *fakeAgent) reader(stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			return
		default:
		}
		_ = a.conn.SetReadDeadline(time.Now().Add(2 * time.Minute))
		if _, _, err := a.conn.ReadMessage(); err != nil {
			return
		}
	}
}
