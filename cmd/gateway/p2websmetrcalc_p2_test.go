package main

import (
	"strings"
	"testing"
)

func p2WebsMetrCalcNewGateway() *Gateway {
	return &Gateway{throughputHistory: make(map[string]*ThroughputData)}
}

func TestP2WebsMetrCalcGetMetricValue_RootLevel(t *testing.T) {
	vpnData := map[string]interface{}{"latency": "12.3 ms"}
	got := getMetricValue(vpnData, "latency", "fallback")
	if got != "12.3 ms" {
		t.Errorf("expected root-level value, got %v", got)
	}
}

func TestP2WebsMetrCalcGetMetricValue_DataLevel(t *testing.T) {
	vpnData := map[string]interface{}{
		"data": map[string]interface{}{"latency": "5 ms"},
	}
	got := getMetricValue(vpnData, "latency", "fallback")
	if got != "5 ms" {
		t.Errorf("expected data-level value, got %v", got)
	}
}

func TestP2WebsMetrCalcGetMetricValue_DataDataLevel(t *testing.T) {
	vpnData := map[string]interface{}{
		"data": map[string]interface{}{
			"data": map[string]interface{}{"latency": "7 ms"},
		},
	}
	got := getMetricValue(vpnData, "latency", "fallback")
	if got != "7 ms" {
		t.Errorf("expected data.data-level value, got %v", got)
	}
}

func TestP2WebsMetrCalcGetMetricValue_Fallback(t *testing.T) {
	vpnData := map[string]interface{}{}
	got := getMetricValue(vpnData, "latency", "fallback-value")
	if got != "fallback-value" {
		t.Errorf("expected fallback value, got %v", got)
	}
}

func TestP2WebsMetrCalcGetMetricValue_SkipsEmptyAndNilString(t *testing.T) {
	vpnData := map[string]interface{}{"latency": "", "packet_loss": "<nil>"}
	got := getMetricValue(vpnData, "latency", "fallback")
	if got != "fallback" {
		t.Errorf("expected fallback for empty string value, got %v", got)
	}
	got2 := getMetricValue(vpnData, "packet_loss", "fallback2")
	if got2 != "fallback2" {
		t.Errorf("expected fallback for <nil> string value, got %v", got2)
	}
}

func TestP2WebsMetrCalcCalculateFrontendMetrics_Defaults(t *testing.T) {
	g := p2WebsMetrCalcNewGateway()
	metrics := g.calculateFrontendMetrics(nil, nil, map[string]interface{}{})

	if metrics["throughput"] != "0 B/s" {
		t.Errorf("expected default throughput, got %v", metrics["throughput"])
	}
	if metrics["packet_loss"] != "0%" {
		t.Errorf("expected default packet_loss, got %v", metrics["packet_loss"])
	}
	if _, ok := metrics["latency"]; ok {
		t.Errorf("expected no default latency key, got %v", metrics["latency"])
	}
}

func TestP2WebsMetrCalcCalculateFrontendMetrics_PacketLossAndLatency(t *testing.T) {
	g := p2WebsMetrCalcNewGateway()
	performance := map[string]interface{}{
		"interface_packet_loss": map[string]interface{}{
			"interface_packet_loss": map[string]interface{}{
				"wg0": 1.0,
				"wg1": 3.0,
			},
		},
		"peer_latencies": map[string]interface{}{
			"peer_latencies": map[string]interface{}{
				"10.0.0.1": 20.0,
				"10.0.0.2": 40.0,
			},
		},
	}
	metrics := g.calculateFrontendMetrics(performance, nil, map[string]interface{}{})

	loss, ok := metrics["packet_loss"].(string)
	if !ok || !strings.HasSuffix(loss, "%") {
		t.Errorf("expected packet_loss percentage string, got %v", metrics["packet_loss"])
	}
	latency, ok := metrics["latency"].(string)
	if !ok || !strings.HasSuffix(latency, "ms") {
		t.Errorf("expected latency ms string, got %v", metrics["latency"])
	}
}

func TestP2WebsMetrCalcCalculateFrontendMetrics_AgentProvidedValuesSkipped(t *testing.T) {
	g := p2WebsMetrCalcNewGateway()
	vpnData := map[string]interface{}{
		"latency":     "9.9 ms",
		"packet_loss": "1.0%",
		"throughput":  "5 MB/s",
	}
	performance := map[string]interface{}{
		"interface_packet_loss": map[string]interface{}{
			"interface_packet_loss": map[string]interface{}{"wg0": 50.0},
		},
		"peer_latencies": map[string]interface{}{
			"peer_latencies": map[string]interface{}{"10.0.0.1": 20.0},
		},
	}
	metrics := g.calculateFrontendMetrics(performance, nil, vpnData)

	// Since the agent already supplied formatted values, gateway must not
	// override "packet_loss"/"latency" with its own computed values.
	if metrics["packet_loss"] == "50.0%" {
		t.Errorf("expected gateway to skip packet_loss calculation when agent provided it")
	}
	if metrics["latency"] != nil {
		t.Errorf("expected gateway to skip latency calculation when agent provided it, got %v", metrics["latency"])
	}
}

func TestP2WebsMetrCalcCalculateThroughputRate_FirstMeasurement(t *testing.T) {
	g := p2WebsMetrCalcNewGateway()
	rate := g.calculateThroughputRate(1000, 2000)
	if rate != "0 B/s" {
		t.Errorf("expected '0 B/s' on first measurement, got %q", rate)
	}
}

func TestP2WebsMetrCalcCalculateThroughputRate_TooShortInterval(t *testing.T) {
	g := p2WebsMetrCalcNewGateway()
	g.calculateThroughputRate(1000, 2000) // seed
	rate := g.calculateThroughputRate(2000, 3000)
	if rate != "0 B/s" {
		t.Errorf("expected '0 B/s' when interval is too short, got %q", rate)
	}
}
