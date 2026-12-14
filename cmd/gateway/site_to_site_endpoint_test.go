package main

import (
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func s2sEndpointExpect(mock sqlmock.Sqlmock, v4, v6, fqdn, pref, agentIP any) {
	mock.ExpectQuery("SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference").
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d"}).AddRow(v4, v6, fqdn, pref))
	mock.ExpectQuery("SELECT COALESCE\\(public_ipv4, agent_public_ip").
		WillReturnRows(sqlmock.NewRows([]string{"ip"}).AddRow(agentIP))
}

// A site published by FQDN only: the endpoint is the FQDN, not the address
// the agent's WebSocket arrives from (behind nginx: 127.0.0.1).
func TestS2SDetectEndpoint_UsesConfiguredFQDN(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	h.gateway.agents["a"] = &AgentConnection{ID: "a", ClientIP: "127.0.0.1"}
	mock.ExpectQuery("SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference").
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d"}).
			AddRow(nil, "2001:db8::1", "vpn.example.org", "auto"))
	if got := h.detectEndpoint("a"); got != "vpn.example.org" {
		t.Fatalf("detectEndpoint = %q, want vpn.example.org", got)
	}
}

func TestS2SDetectEndpoint_FallsBackToClientIP(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	h.gateway.agents["b"] = &AgentConnection{ID: "b", ClientIP: "198.51.100.7"}
	s2sEndpointExpect(mock, nil, nil, nil, "auto", "")
	if got := h.detectEndpoint("b"); got != "198.51.100.7" {
		t.Fatalf("detectEndpoint = %q, want 198.51.100.7", got)
	}
}

// Never hand a loopback address to the other site: with no usable address
// the deploy must fail visibly instead of building a tunnel to itself.
func TestS2SDetectEndpoint_RejectsLoopback(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	h.gateway.agents["c"] = &AgentConnection{ID: "c", ClientIP: "127.0.0.1"}
	s2sEndpointExpect(mock, nil, nil, nil, "auto", "127.0.0.1")
	if got := h.detectEndpoint("c"); got != "" {
		t.Fatalf("detectEndpoint = %q, want empty", got)
	}
}

func TestUsableEndpointHost(t *testing.T) {
	for host, want := range map[string]bool{
		"": false, "  ": false, "127.0.0.1": false, "::1": false, "0.0.0.0": false,
		"fe80::1": false, "[::1]": false,
		"203.0.113.5": true, "2001:db8::1": true, "vpn.example.org": true, "10.0.0.1": true,
	} {
		if got := usableEndpointHost(host); got != want {
			t.Errorf("usableEndpointHost(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestS2SEndpoint_BracketsIPv6(t *testing.T) {
	for in, want := range map[string]string{
		"203.0.113.5":     "203.0.113.5:51830",
		"2001:db8::1":     "[2001:db8::1]:51830",
		"[2001:db8::1]":   "[2001:db8::1]:51830",
		"vpn.example.org": "vpn.example.org:51830",
	} {
		if got := s2sEndpoint(in, 51830); got != want {
			t.Errorf("s2sEndpoint(%q) = %q, want %q", in, got, want)
		}
	}
}
