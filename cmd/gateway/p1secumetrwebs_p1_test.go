package main

import (
	"sync"
	"testing"
	"time"
)

func p1SecuMetrWebsmkGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager:           newSQLMockDBManager(t),
		browserClients:      map[*BrowserClient]bool{},
		browserClientsMutex: sync.RWMutex{},
	}
}

func TestP1SecuMetrWebsHandleSecurityMetricsMessageMissingSource(t *testing.T) {
	g := p1SecuMetrWebsmkGateway(t)
	err := g.HandleSecurityMetricsMessage("agent-1", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for missing source field")
	}
}

func TestP1SecuMetrWebsHandleSecurityMetricsMessageUnknownSource(t *testing.T) {
	g := p1SecuMetrWebsmkGateway(t)
	err := g.HandleSecurityMetricsMessage("agent-1", map[string]interface{}{"source": "unknown-tool"})
	if err == nil {
		t.Fatal("expected error for unknown source")
	}
}

func TestP1SecuMetrWebsHandleSecurityMetricsMessageCrowdSecDispatch(t *testing.T) {
	g := p1SecuMetrWebsmkGateway(t)
	data := map[string]interface{}{
		"source": "crowdsec",
		"metrics": map[string]interface{}{
			"cs_buckets": 3,
		},
	}
	// storeSecurityMetrics will fail against mock DB (no expectations set),
	// but the earlier parse/normalize steps should succeed and return the DB error.
	err := g.HandleSecurityMetricsMessage("agent-1", data)
	if err == nil {
		t.Fatal("expected DB storage error to propagate")
	}
}

func TestP1SecuMetrWebsHandleSecurityMetricsMessageSuricataDispatch(t *testing.T) {
	g := p1SecuMetrWebsmkGateway(t)
	data := map[string]interface{}{
		"source": "suricata",
		"metrics": map[string]interface{}{
			"capture_kernel_packets": 100,
		},
	}
	err := g.HandleSecurityMetricsMessage("agent-1", data)
	if err == nil {
		t.Fatal("expected DB storage error to propagate")
	}
}

func TestP1SecuMetrWebsProcessCrowdSecSecurityMetricsMissingMetrics(t *testing.T) {
	g := p1SecuMetrWebsmkGateway(t)
	err := g.processCrowdSecSecurityMetrics("agent-1", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for missing metrics field")
	}
}

func TestP1SecuMetrWebsProcessCrowdSecSecurityMetricsBadTimestamp(t *testing.T) {
	g := p1SecuMetrWebsmkGateway(t)
	message := map[string]interface{}{
		"timestamp": "not-a-valid-timestamp",
		"metrics":   map[string]interface{}{"cs_buckets": 1},
	}
	err := g.processCrowdSecSecurityMetrics("agent-1", message)
	if err == nil {
		t.Fatal("expected timestamp parse error")
	}
}

func TestP1SecuMetrWebsProcessSuricataSecurityMetricsMissingMetrics(t *testing.T) {
	g := p1SecuMetrWebsmkGateway(t)
	err := g.processSuricataSecurityMetrics("agent-1", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for missing metrics field")
	}
}

func TestP1SecuMetrWebsProcessSuricataSecurityMetricsBadTimestamp(t *testing.T) {
	g := p1SecuMetrWebsmkGateway(t)
	message := map[string]interface{}{
		"timestamp": "invalid",
		"metrics":   map[string]interface{}{"capture_kernel_packets": 1},
	}
	err := g.processSuricataSecurityMetrics("agent-1", message)
	if err == nil {
		t.Fatal("expected timestamp parse error")
	}
}

func TestP1SecuMetrWebsStoreSecurityMetricsDBFailure(t *testing.T) {
	g := p1SecuMetrWebsmkGateway(t)
	common := &SecurityMetricsCommon{
		Timestamp: time.Now(),
		AgentID:   "agent-1",
		Source:    "crowdsec",
	}
	err := g.storeSecurityMetrics(common, []byte(`{}`))
	if err == nil {
		t.Fatal("expected DB error since mock has no expectations")
	}
}

func TestP1SecuMetrWebsBroadcastSecurityMetricsUpdate(t *testing.T) {
	g := p1SecuMetrWebsmkGateway(t)
	common := &SecurityMetricsCommon{
		Timestamp: time.Now(),
		AgentID:   "agent-1",
		Source:    "crowdsec",
	}
	// No connected clients; should not panic or block.
	g.broadcastSecurityMetricsUpdate(common)
}

func TestP1SecuMetrWebsParseMetricsTimestampMissing(t *testing.T) {
	ts, err := parseMetricsTimestamp(map[string]interface{}{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.IsZero() {
		t.Error("expected current time to be used when timestamp missing")
	}
}

func TestP1SecuMetrWebsParseMetricsTimestampRFC3339(t *testing.T) {
	message := map[string]interface{}{"timestamp": "2026-01-01T12:00:00Z"}
	ts, err := parseMetricsTimestamp(message)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected, _ := time.Parse(time.RFC3339, "2026-01-01T12:00:00Z")
	if !ts.Equal(expected) {
		t.Errorf("expected %v, got %v", expected, ts)
	}
}

func TestP1SecuMetrWebsParseMetricsTimestampInvalidString(t *testing.T) {
	message := map[string]interface{}{"timestamp": "not-a-date"}
	_, err := parseMetricsTimestamp(message)
	if err == nil {
		t.Fatal("expected error for invalid timestamp string")
	}
}

func TestP1SecuMetrWebsParseMetricsTimestampUnixFloat(t *testing.T) {
	message := map[string]interface{}{"timestamp": float64(1735689600)}
	ts, err := parseMetricsTimestamp(message)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.Unix() != 1735689600 {
		t.Errorf("expected unix time 1735689600, got %d", ts.Unix())
	}
}

func TestP1SecuMetrWebsParseMetricsTimestampUnsupportedType(t *testing.T) {
	message := map[string]interface{}{"timestamp": true}
	_, err := parseMetricsTimestamp(message)
	if err == nil {
		t.Fatal("expected error for unsupported timestamp type")
	}
}
