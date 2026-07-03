package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ============================================================================
// NewPublicIPReporter
// ============================================================================

func TestAG1PublIpRepoNewPublicIPReporter(t *testing.T) {
	r := NewPublicIPReporter("https://gateway.example.com", "agent-1")
	if r == nil {
		t.Fatal("expected non-nil reporter")
	}
	if r.gatewayURL != "https://gateway.example.com" {
		t.Errorf("unexpected gatewayURL: %q", r.gatewayURL)
	}
	if r.agentID != "agent-1" {
		t.Errorf("unexpected agentID: %q", r.agentID)
	}
	if r.detector == nil {
		t.Error("expected detector to be initialized")
	}
}

// ============================================================================
// reportToGateway
// ============================================================================

func TestAG1PublIpRepoReportToGatewayManagedByGateway(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if strings.Contains(req.URL.Path, "/config/endpoint") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"managed_by_gateway": true}`))
			return
		}
		t.Error("POST /endpoints should not be called when managed_by_gateway is true")
	}))
	defer srv.Close()

	r := NewPublicIPReporter(srv.URL, "agent-1")
	err := r.reportToGateway("203.0.113.1", "", "myhost")
	if err != nil {
		t.Errorf("expected nil error when gateway manages the endpoint, got %v", err)
	}
}

func TestAG1PublIpRepoReportToGatewayAutoReportSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if strings.Contains(req.URL.Path, "/config/endpoint") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if strings.Contains(req.URL.Path, "/endpoints") {
			w.WriteHeader(http.StatusOK)
			return
		}
	}))
	defer srv.Close()

	r := NewPublicIPReporter(srv.URL, "agent-1")
	err := r.reportToGateway("203.0.113.1", "2001:db8::1", "myhost")
	if err != nil {
		t.Errorf("expected nil error on successful report, got %v", err)
	}
}

func TestAG1PublIpRepoReportToGatewayPostFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if strings.Contains(req.URL.Path, "/config/endpoint") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	r := NewPublicIPReporter(srv.URL, "agent-1")
	err := r.reportToGateway("203.0.113.1", "", "")
	if err == nil {
		t.Error("expected error when gateway POST returns 500")
	}
}

// ============================================================================
// DetectAndReport
// ============================================================================

func TestAG1PublIpRepoDetectAndReportSuccess(t *testing.T) {
	ipv4Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_, _ = w.Write([]byte("203.0.113.55"))
	}))
	defer ipv4Srv.Close()
	ipv6Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_, _ = w.Write([]byte("2001:db8::55"))
	}))
	defer ipv6Srv.Close()

	gatewaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if strings.Contains(req.URL.Path, "/config/endpoint") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer gatewaySrv.Close()

	r := NewPublicIPReporter(gatewaySrv.URL, "agent-1")
	r.detector.ipv4Services = []string{ipv4Srv.URL}
	r.detector.ipv6Services = []string{ipv6Srv.URL}

	if err := r.DetectAndReport(); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}

func TestAG1PublIpRepoDetectAndReportDetectionFails(t *testing.T) {
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failSrv.Close()

	r := NewPublicIPReporter("https://unused.invalid", "agent-1")
	r.detector.ipv4Services = []string{failSrv.URL}
	r.detector.ipv6Services = []string{failSrv.URL}

	if err := r.DetectAndReport(); err == nil {
		t.Error("expected error when both ipv4 and ipv6 detection fail")
	}
}
