package main

import (
	"testing"
)

// Tests for cmd/agent/security_metrics_collector.go
//
// wsClient is left nil in these tests: every scenario exercised here fails
// before reaching the SendMessage call (fetch/read error), so the nil
// wsClient is never dereferenced.

func TestAG1SecuMetrCollCollectAndSendMetricsNoToolsEnabled(t *testing.T) {
	t.Parallel()
	c := &SecurityMetricsCollector{
		agentID:         "agent-1",
		crowdsecEnabled: false,
		suricataEnabled: false,
	}
	// Neither tool enabled -> no-op, must not panic even with nil wsClient.
	c.collectAndSendMetrics()
}

func TestAG1SecuMetrCollCollectAndSendMetricsBothEnabledFetchFailures(t *testing.T) {
	t.Parallel()
	c := &SecurityMetricsCollector{
		agentID:            "agent-1",
		crowdsecEnabled:    true,
		suricataEnabled:    true,
		crowdsecMetricsURL: "http://127.0.0.1:1/metrics", // nothing listens on port 1
		suricataStatsPath:  "/nonexistent/path/stats.log",
	}
	// Both branches fail internally (connection refused / file not found)
	// before touching wsClient, so this must not panic despite wsClient==nil.
	c.collectAndSendMetrics()
}

func TestAG1SecuMetrCollCollectCrowdSecMetricsFetchFailure(t *testing.T) {
	t.Parallel()
	c := &SecurityMetricsCollector{
		agentID:            "agent-1",
		crowdsecMetricsURL: "http://127.0.0.1:1/metrics",
	}
	// fetchCrowdSecPrometheusMetrics fails (connection refused) -> early
	// return before c.wsClient.SendMessage is reached.
	c.collectCrowdSecMetrics()
}

func TestAG1SecuMetrCollCollectSuricataMetricsReadFailure(t *testing.T) {
	t.Parallel()
	c := &SecurityMetricsCollector{
		agentID:           "agent-1",
		suricataStatsPath: "/nonexistent/path/stats.log",
	}
	// parseSuricataStatsLog fails (file does not exist) -> early return
	// before c.wsClient.SendMessage is reached.
	c.collectSuricataMetrics()
}
