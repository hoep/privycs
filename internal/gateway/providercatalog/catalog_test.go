package providercatalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func relays() []Relay {
	return []Relay{
		{Hostname: "fr-bod-wg-001", PublicKey: "K-BOD1", IPv4: "134.49.82.3", Country: "fr", City: "bod", Active: true},
		{Hostname: "fr-bod-wg-002", PublicKey: "K-BOD2", IPv4: "134.49.82.4", Country: "fr", City: "bod", Active: true},
		{Hostname: "fr-bod-wg-003", PublicKey: "K-BOD3", IPv4: "134.49.82.5", Country: "fr", City: "bod", Active: true},
		{Hostname: "es-bcn-wg-001", PublicKey: "K-BCN1", IPv4: "1.1.1.1", Country: "es", City: "bcn", Active: false},
		{Hostname: "at-vie-wg-101", PublicKey: "K-VIE1", IPv4: "2.2.2.2", Country: "at", City: "vie", Active: true},
	}
}

func byName(fs []Finding) map[string]Finding {
	m := map[string]Finding{}
	for _, f := range fs {
		m[f.Exit.Name] = f
	}
	return m
}

func TestEvaluate(t *testing.T) {
	exits := []Exit{
		{ID: 1, Name: "AT-VIE-MV-101", PublicKey: "K-VIE1", Endpoint: "2.2.2.2:51820"},
		{ID: 2, Name: "FR-BOD-MV-001", PublicKey: "K-BOD1", Endpoint: "45.134.79.67:51820"},
		{ID: 3, Name: "ES-BCN-MV-001", PublicKey: "K-BCN1", Endpoint: "1.1.1.1:51820"},
		{ID: 4, Name: "FR-BOD-MV-009", PublicKey: "K-GONE", Endpoint: "9.9.9.9:51820"},
		{ID: 5, Name: "FR-BOD-MV-008", PublicKey: "K-GONE2", Endpoint: "9.9.9.8:51820"},
		{ID: 6, Name: "XX-NOWHERE-1", PublicKey: "K-GONE3", Endpoint: "9.9.9.7"},
	}
	got := byName(Evaluate(exits, relays()))

	if f := got["AT-VIE-MV-101"]; f.Status != StatusOK {
		t.Errorf("current exit: %+v", f)
	}
	if f := got["FR-BOD-MV-001"]; f.Status != StatusEndpointChanged || f.NewEndpoint != "134.49.82.3:51820" {
		t.Errorf("moved server: %+v", f)
	}
	if f := got["ES-BCN-MV-001"]; f.Status != StatusServerInactive || f.Replacement != "" {
		t.Errorf("inactive server without active city sibling: %+v", f)
	}
	// Two gone exits in Bordeaux get two DIFFERENT replacements, never the
	// server another exit already uses (fr-bod-wg-001).
	r1, r2 := got["FR-BOD-MV-009"].Replacement, got["FR-BOD-MV-008"].Replacement
	if got["FR-BOD-MV-009"].Status != StatusServerGone || r1 == "" || r2 == "" || r1 == r2 ||
		r1 == "fr-bod-wg-001" || r2 == "fr-bod-wg-001" {
		t.Errorf("replacements: %q %q", r1, r2)
	}
	if f := got["XX-NOWHERE-1"]; f.Status != StatusServerGone || f.Replacement != "" {
		t.Errorf("unknown city: %+v", f)
	}
}

func TestEndpointHelpers(t *testing.T) {
	if endpointHost("1.2.3.4:51820") != "1.2.3.4" || endpointHost("1.2.3.4") != "1.2.3.4" {
		t.Error("endpointHost")
	}
	if endpointPort("1.2.3.4:443") != "443" || endpointPort("1.2.3.4") != "51820" {
		t.Error("endpointPort")
	}
}

func TestRegistry(t *testing.T) {
	if Get("mullvad") == nil || Get(" Mullvad ") == nil {
		t.Fatal("mullvad catalog not registered")
	}
	if Get("") != nil || Get("unknown") != nil {
		t.Error("empty/unknown catalog must be nil")
	}
	if n := Names(); len(n) == 0 || n[0] != "mullvad" {
		t.Errorf("Names() = %v", n)
	}
	if Get("mullvad").DefaultMaxConnectionsPerKey() != 16 {
		t.Error("mullvad default limit")
	}
}

const sampleList = `[
 {"hostname":"al-tia-wg-001","country_code":"AL","city_code":"TIA","active":true,"ipv4_addr_in":"45.142.26.2","pubkey":"K1","type":"wireguard"},
 {"hostname":"x-openvpn","country_code":"al","city_code":"tia","active":true,"ipv4_addr_in":"1.1.1.1","pubkey":"K2","type":"openvpn"},
 {"hostname":"no-key","country_code":"al","city_code":"tia","active":true,"ipv4_addr_in":"1.1.1.2","pubkey":""}
]`

func TestParseMullvadRelays(t *testing.T) {
	got, err := parseMullvadRelays([]byte(sampleList))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Country != "al" || got[0].City != "tia" || got[0].PublicKey != "K1" || !got[0].Active {
		t.Errorf("got %+v", got)
	}
	if _, err := parseMullvadRelays([]byte(`[]`)); err == nil {
		t.Error("empty list must be refused")
	}
	if _, err := parseMullvadRelays([]byte(`{`)); err == nil {
		t.Error("broken JSON must fail")
	}
}

func TestMullvadFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleList))
	}))
	defer srv.Close()
	c := NewMullvadCatalog()
	c.URL = srv.URL
	got, err := c.Fetch(context.Background())
	if err != nil || len(got) != 1 {
		t.Fatalf("Fetch: %v %+v", err, got)
	}
}

func TestMullvadFetchErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/big") {
			_, _ = w.Write([]byte(strings.Repeat(" ", maxCatalogBytes+10)))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	c := NewMullvadCatalog()
	c.URL = srv.URL
	if _, err := c.Fetch(context.Background()); err == nil {
		t.Error("HTTP 503 must fail")
	}
	c.URL = srv.URL + "/big"
	if _, err := c.Fetch(context.Background()); err == nil {
		t.Error("oversized response must fail")
	}
	c.URL = "http://127.0.0.1:1"
	if _, err := c.Fetch(context.Background()); err == nil {
		t.Error("unreachable host must fail")
	}
}
