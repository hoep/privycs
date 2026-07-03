package main

// Coverage for cmd/gateway/threat_intel_service.go: queryAbuseIPDB,
// queryGreyNoise, queryOTX.
//
// These issue real HTTP GET requests to fixed external hosts
// (api.abuseipdb.com, api.greynoise.io, otx.alienvault.com) with no
// injection seam for the destination host. To avoid any real network I/O
// in this hermetic test, we pass an ALREADY-CANCELED context: http.Client.Do
// checks ctx.Err() and fails fast with "context canceled" before the
// transport ever dials out, deterministically exercising the request-error
// return branch of each function without touching the network.
//
// The service is constructed directly (not via NewThreatIntelService, which
// spawns a background cache-cleanup goroutine on a real ticker -- avoided
// here per the no-goroutines-in-tests constraint).

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// p2threinteservNewService builds a minimal ThreatIntelService sufficient
// for the three query* methods, which only need s.httpClient.
func p2threinteservNewService() *ThreatIntelService {
	return &ThreatIntelService{
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

// TestP2ThreInteServQueryAbuseIPDBCanceledContext verifies queryAbuseIPDB
// returns a non-nil error (and nil data) when the request context is
// already canceled, without making a real network call.
func TestP2ThreInteServQueryAbuseIPDBCanceledContext(t *testing.T) {
	s := p2threinteservNewService()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	data, err := s.queryAbuseIPDB(ctx, "1.2.3.4", "fake-key")

	if err == nil {
		t.Fatal("expected error for canceled context, got nil")
	}
	if data != nil {
		t.Errorf("expected nil data on error, got %+v", data)
	}
}

// TestP2ThreInteServQueryGreyNoiseCanceledContext verifies queryGreyNoise
// returns a non-nil error when the request context is already canceled.
func TestP2ThreInteServQueryGreyNoiseCanceledContext(t *testing.T) {
	s := p2threinteservNewService()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	data, err := s.queryGreyNoise(ctx, "1.2.3.4", "fake-key")

	if err == nil {
		t.Fatal("expected error for canceled context, got nil")
	}
	if data != nil {
		t.Errorf("expected nil data on error, got %+v", data)
	}
}

// TestP2ThreInteServQueryOTXCanceledContext verifies queryOTX returns a
// non-nil error when the request context is already canceled.
func TestP2ThreInteServQueryOTXCanceledContext(t *testing.T) {
	s := p2threinteservNewService()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	data, err := s.queryOTX(ctx, "1.2.3.4", "fake-key")

	if err == nil {
		t.Fatal("expected error for canceled context, got nil")
	}
	if data != nil {
		t.Errorf("expected nil data on error, got %+v", data)
	}
}
