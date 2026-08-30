package main

// Tests for handlePeerBandwidth (agent_metrics_agent_specific.go).
//
// The load-bearing guarantee is the display name: a tile that renders seven
// 44-character public keys instead of "Site Alpha" is useless, so every entry
// must carry a non-empty peer_name -- including the peer that has no name in
// the database, where the query substitutes allowed_ips / endpoint / a key
// prefix and flags it with peer_name_resolved=false.

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// peerBandwidthColumns mirrors the 11-column projection of
// GetPeerBandwidthRows, in order.
func peerBandwidthColumns() []string {
	return []string{
		"peer_public_key", "peer_name", "peer_name_resolved", "interface_name",
		"time", "rx_rate_bytes_per_sec", "tx_rate_bytes_per_sec",
		"rx_bytes", "tx_bytes", "last_handshake_seconds_ago", "latency_ms",
	}
}

// decodePeerBandwidthData decodes the response and returns the data array.
func decodePeerBandwidthData(t *testing.T, raw []byte) []PeerBandwidthPoint {
	t.Helper()
	var body struct {
		Success bool                 `json:"success"`
		Data    []PeerBandwidthPoint `json:"data"`
		Count   int                  `json:"count"`
		AgentID string               `json:"agentId"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode body: %v -- raw=%q", err, string(raw))
	}
	if !body.Success {
		t.Fatalf("want success=true, got body=%q", string(raw))
	}
	if body.Count != len(body.Data) {
		t.Errorf("count=%d disagrees with len(data)=%d", body.Count, len(body.Data))
	}
	return body.Data
}

func TestPeerBandwidth_NilDBManager_Returns503(t *testing.T) {
	h := &AgentMetricsAPIHandler{gateway: &Gateway{}}
	w := agentMetricsSpecificRequest(t, "agent-x", h.handlePeerBandwidth)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", w.Code)
	}
}

func TestPeerBandwidth_EmptyAgentId_Returns400(t *testing.T) {
	h, _ := newAgentMetricsSpecificTestGateway(t)
	w := agentMetricsSpecificRequest(t, "", h.handlePeerBandwidth)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d -- body=%q", w.Code, w.Body.String())
	}
}

func TestPeerBandwidth_DBError_Returns500(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	mock.ExpectQuery(`(?s)FROM wireguard_metrics_timeseries`).
		WithArgs("agent-x").
		WillReturnError(errors.New("boom"))

	w := agentMetricsSpecificRequest(t, "agent-x", h.handlePeerBandwidth)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// An agent with no peer rows must return 200 and an EMPTY ARRAY, not null --
// a consumer iterating over data would otherwise have to special-case nil.
func TestPeerBandwidth_NoPeers_Returns200EmptyArray(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	mock.ExpectQuery(`(?s)FROM wireguard_metrics_timeseries`).
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows(peerBandwidthColumns()))

	w := agentMetricsSpecificRequest(t, "agent-x", h.handlePeerBandwidth)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%q", w.Code, w.Body.String())
	}
	data := decodePeerBandwidthData(t, w.Body.Bytes())
	if len(data) != 0 {
		t.Fatalf("want 0 entries, got %d", len(data))
	}
	// The JSON must contain an empty array, never null.
	var probe struct {
		Data *[]PeerBandwidthPoint `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &probe); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if probe.Data == nil {
		t.Error("data must be [] not null")
	}
}

// The site-to-site shape: one peer per remote site, each with both directions.
func TestPeerBandwidth_MultiplePeers_Returns200WithRatesAndNames(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	now := time.Now().UTC().Truncate(time.Second)
	mock.ExpectQuery(`(?s)FROM wireguard_metrics_timeseries`).
		WithArgs("agent-s2s").
		WillReturnRows(sqlmock.NewRows(peerBandwidthColumns()).
			AddRow("keyAAA", "Site Alpha", true, "wg0", now, 8030, 2069, 4877474208, 1403095144, 60, 109.0).
			AddRow("keyBBB", "Site Bravo", true, "wg_site_bravo", now, 120, 340, 900, 800, 12, 41.5).
			AddRow("keyCCC", "Site Charlie", true, "wg0", now, 0, 0, 10, 20, 3600, 0.0))

	w := agentMetricsSpecificRequest(t, "agent-s2s", h.handlePeerBandwidth)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%q", w.Code, w.Body.String())
	}
	data := decodePeerBandwidthData(t, w.Body.Bytes())
	if len(data) != 3 {
		t.Fatalf("want 3 peers, got %d", len(data))
	}
	// Both directions must survive the scan, distinctly.
	if data[0].RxRateBytesPerSec != 8030 || data[0].TxRateBytesPerSec != 2069 {
		t.Errorf("rx/tx rates wrong: rx=%d tx=%d", data[0].RxRateBytesPerSec, data[0].TxRateBytesPerSec)
	}
	if data[0].RxBytes != 4877474208 || data[0].TxBytes != 1403095144 {
		t.Errorf("counters wrong: rx=%d tx=%d", data[0].RxBytes, data[0].TxBytes)
	}
	if data[1].LatencyMs != 41.5 {
		t.Errorf("latency wrong: %v", data[1].LatencyMs)
	}
	if data[2].LastHandshakeSecondsAgo != 3600 {
		t.Errorf("handshake age wrong: %d", data[2].LastHandshakeSecondsAgo)
	}
	if data[1].InterfaceName != "wg_site_bravo" {
		t.Errorf("interface name wrong: %q", data[1].InterfaceName)
	}
}

// THE hard requirement: no entry may fall back to showing a bare public key.
// The nameless peer arrives with the query's substitute already applied and
// peer_name_resolved=false; the response must still be renderable.
func TestPeerBandwidth_EveryEntryHasNonEmptyPeerName_IncludingNameless(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	now := time.Now().UTC()
	mock.ExpectQuery(`(?s)FROM wireguard_metrics_timeseries`).
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows(peerBandwidthColumns()).
			AddRow("keyNamed", "Site Alpha", true, "wg0", now, 1, 2, 3, 4, 5, 6.0).
			// no peer_name in the DB -> allowed_ips stood in
			AddRow("keyNoName", "10.8.0.7/32", false, "wg0", now, 0, 0, 0, 0, 0, 0.0).
			// no name and no allowed_ips -> endpoint stood in
			AddRow("keyEndpoint", "203.0.113.9:51820", false, "wg0", now, 0, 0, 0, 0, 0, 0.0).
			// nothing at all -> key-prefix label
			AddRow("keyBare", "peer keyBare", false, "wg0", now, 0, 0, 0, 0, 0, 0.0))

	w := agentMetricsSpecificRequest(t, "agent-x", h.handlePeerBandwidth)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	data := decodePeerBandwidthData(t, w.Body.Bytes())
	if len(data) != 4 {
		t.Fatalf("want 4 peers, got %d", len(data))
	}
	for i, p := range data {
		if p.PeerName == "" {
			t.Errorf("entry %d (%s): peer_name is EMPTY -- a tile cannot render this", i, p.PeerPublicKey)
		}
		if p.PeerName == p.PeerPublicKey {
			t.Errorf("entry %d: peer_name is the bare public key %q", i, p.PeerName)
		}
	}
	if data[0].PeerNameResolved != true {
		t.Error("named peer must report peer_name_resolved=true")
	}
	for i := 1; i < 4; i++ {
		if data[i].PeerNameResolved != false {
			t.Errorf("entry %d is a substitute and must report peer_name_resolved=false", i)
		}
	}
}

// An unknown agentId is not an error: the query simply matches nothing.
func TestPeerBandwidth_UnknownAgentId_Returns200Empty(t *testing.T) {
	h, mock := newAgentMetricsSpecificTestGateway(t)
	mock.ExpectQuery(`(?s)FROM wireguard_metrics_timeseries`).
		WithArgs("agent-does-not-exist").
		WillReturnRows(sqlmock.NewRows(peerBandwidthColumns()))

	w := agentMetricsSpecificRequest(t, "agent-does-not-exist", h.handlePeerBandwidth)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if len(decodePeerBandwidthData(t, w.Body.Bytes())) != 0 {
		t.Error("want no entries for an unknown agent")
	}
}
