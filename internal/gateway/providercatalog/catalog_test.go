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
		{Hostname: "fr-bod-wg-001", PublicKey: "K-BOD1", IPv4: "203.0.113.82", Country: "fr", City: "bod", Active: true},
		{Hostname: "fr-bod-wg-002", PublicKey: "K-BOD2", IPv4: "203.0.113.84", Country: "fr", City: "bod", Active: true},
		{Hostname: "fr-bod-wg-003", PublicKey: "K-BOD3", IPv4: "203.0.113.85", Country: "fr", City: "bod", Active: true},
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
		{ID: 2, Name: "FR-BOD-MV-001", PublicKey: "K-BOD1", Endpoint: "203.0.113.67:51820"},
		{ID: 3, Name: "ES-BCN-MV-001", PublicKey: "K-BCN1", Endpoint: "1.1.1.1:51820"},
		{ID: 4, Name: "FR-BOD-MV-009", PublicKey: "K-GONE", Endpoint: "9.9.9.9:51820"},
		{ID: 5, Name: "FR-BOD-MV-008", PublicKey: "K-GONE2", Endpoint: "9.9.9.8:51820"},
		{ID: 6, Name: "XX-NOWHERE-1", PublicKey: "K-GONE3", Endpoint: "9.9.9.7"},
	}
	got := byName(Evaluate(exits, relays()))

	if f := got["AT-VIE-MV-101"]; f.Status != StatusOK {
		t.Errorf("current exit: %+v", f)
	}
	if f := got["FR-BOD-MV-001"]; f.Status != StatusEndpointChanged || f.NewEndpoint != "203.0.113.82:51820" {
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
	if Get("mullvad").DefaultMaxConnectionsPerKey() != 15 {
		t.Error("mullvad default limit")
	}
}

const sampleList = `{
 "locations": {
  "al-tia": {"country":"Albania","city":"Tirana","latitude":41.33,"longitude":19.82},
  "es-mad": {"country":"Spain","city":"Madrid","latitude":40.41,"longitude":-3.70}
 },
 "wireguard": {"relays": [
  {"hostname":"al-tia-wg-001","location":"al-tia","active":true,"ipv4_addr_in":"45.142.26.2","public_key":"K1","weight":100},
  {"hostname":"es-mad-wg-101","location":"es-mad","active":false,"ipv4_addr_in":"1.1.1.1","public_key":"K2","weight":0},
  {"hostname":"no-key","location":"al-tia","active":true,"ipv4_addr_in":"1.1.1.2","public_key":""},
  {"hostname":"xx-unk-wg-001","location":"xx-unk","active":true,"ipv4_addr_in":"1.1.1.3","public_key":"K3"}
 ]}
}`

const sampleNotices = `[
 {"hostname":"al-tia-wg-001","status_messages":["Planned  maintenance\n tonight", {"message":"Degraded"}, 42]},
 {"hostname":"es-mad-wg-101","status_messages":[]}
]`

func TestParseMullvadRelays(t *testing.T) {
	got, err := parseMullvadRelays([]byte(sampleList))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %+v", got)
	}
	tia := got[0]
	if tia.Country != "al" || tia.City != "tia" || tia.PublicKey != "K1" || !tia.Active || tia.Weight != 100 ||
		!tia.HasLocation || tia.CityName != "Tirana" || tia.Latitude != 41.33 {
		t.Errorf("tirana = %+v", tia)
	}
	if got[2].HasLocation {
		t.Error("server without published location must not get coordinates")
	}
	if _, err := parseMullvadRelays([]byte(`{"wireguard":{"relays":[]}}`)); err == nil {
		t.Error("empty list must be refused")
	}
	if _, err := parseMullvadRelays([]byte(`{`)); err == nil {
		t.Error("broken JSON must fail")
	}
}

func TestApplyMullvadNotices(t *testing.T) {
	rs, _ := parseMullvadRelays([]byte(sampleList))
	applyMullvadNotices(rs, []byte(sampleNotices))
	if n := rs[0].Notices; len(n) != 2 || n[0] != "Planned maintenance tonight" || n[1] != "Degraded" {
		t.Errorf("notices = %q", n)
	}
	if rs[1].Notices != nil {
		t.Errorf("no messages expected, got %q", rs[1].Notices)
	}
	applyMullvadNotices(rs, []byte(`{`)) // broken list: unchanged, no panic
	if len(rs[0].Notices) != 2 {
		t.Error("broken notice list must not clear notices")
	}
	long := strings.Repeat("ä", maxNoticeLen+10)
	if got := noticeText([]byte(`"` + long + `"`)); len([]rune(got)) != maxNoticeLen {
		t.Errorf("long notice not cut to %d runes", maxNoticeLen)
	}
}

func TestMullvadFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/notices") {
			_, _ = w.Write([]byte(sampleNotices))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/down") {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(sampleList))
	}))
	defer srv.Close()
	c := NewMullvadCatalog()
	c.URL, c.NoticeURL = srv.URL, srv.URL+"/notices"
	got, err := c.Fetch(context.Background())
	if err != nil || len(got) != 3 || len(got[0].Notices) != 2 {
		t.Fatalf("Fetch: %v %+v", err, got)
	}
	// The notice list is optional: a failing one still returns the servers.
	c.NoticeURL = srv.URL + "/down"
	if got, err := c.Fetch(context.Background()); err != nil || len(got) != 3 || got[0].Notices != nil {
		t.Fatalf("Fetch without notices: %v %+v", err, got)
	}
	c.NoticeURL = ""
	if _, err := c.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestMullvadFetchErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/big") {
			_, _ = w.Write([]byte(strings.Repeat(" ", maxCatalogBytes+10)))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/bad") {
			_, _ = w.Write([]byte(`{`))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	c := NewMullvadCatalog()
	c.NoticeURL = ""
	c.URL = srv.URL
	if _, err := c.Fetch(context.Background()); err == nil {
		t.Error("HTTP 503 must fail")
	}
	c.URL = srv.URL + "/big"
	if _, err := c.Fetch(context.Background()); err == nil {
		t.Error("oversized response must fail")
	}
	c.URL = srv.URL + "/bad"
	if _, err := c.Fetch(context.Background()); err == nil {
		t.Error("broken JSON must fail")
	}
	c.URL = "http://127.0.0.1:1"
	if _, err := c.Fetch(context.Background()); err == nil {
		t.Error("unreachable host must fail")
	}
	c.URL = "http://[::1]:namedport"
	if _, err := c.Fetch(context.Background()); err == nil {
		t.Error("invalid URL must fail")
	}
}

// located builds a relay with coordinates for the nearest-city tests.
func located(host, key, cc, city, name string, lat, lon float64, active bool, weight int) Relay {
	return Relay{Hostname: host, PublicKey: key, IPv4: "10.0.0.1", Country: cc, City: city, Active: active,
		HasLocation: true, Latitude: lat, Longitude: lon, CityName: name, Weight: weight}
}

func TestEvaluateNearestCityAndWeight(t *testing.T) {
	rs := []Relay{
		located("es-vlc-wg-001", "K-VLC", "es", "vlc", "Valencia", 39.47, -0.38, false, 100),
		located("es-mad-wg-101", "K-MAD1", "es", "mad", "Madrid", 40.41, -3.70, true, 100),
		located("es-mad-wg-102", "K-MAD2", "es", "mad", "Madrid", 40.41, -3.70, true, 300),
		located("fr-par-wg-001", "K-PAR", "fr", "par", "Paris", 48.85, 2.35, true, 100),
		located("de-ber-wg-001", "K-BER1", "de", "ber", "Berlin", 52.52, 13.40, true, 100),
		located("de-ber-wg-002", "K-BER2", "de", "ber", "Berlin", 52.52, 13.40, true, 200),
	}
	rs[0].Notices = []string{"Hardware failure"}
	exits := []Exit{
		{ID: 1, Name: "ES-VLC-MV-001", PublicKey: "K-VLC", Endpoint: "10.0.0.1:51820"},
		{ID: 2, Name: "ES-VLC-MV-002", PublicKey: "K-VLC", Endpoint: "10.0.0.1:51820"},
		{ID: 3, Name: "DE-BER-MV-009", PublicKey: "K-GONE", Endpoint: "9.9.9.9:51820"},
		{ID: 4, Name: "ZZ-NOP-MV-001", PublicKey: "K-GONE2", Endpoint: "9.9.9.8:51820"},
	}
	got := byName(Evaluate(exits, rs))
	a, b := got["ES-VLC-MV-001"], got["ES-VLC-MV-002"]
	// Valencia has no active server: the nearest city is Madrid, the higher
	// weight first, and the second exit gets the other Madrid server.
	if a.Replacement != "es-mad-wg-102" || a.ReplacementCity != "Madrid" || a.ReplacementDistanceKm < 250 || a.ReplacementDistanceKm > 320 {
		t.Errorf("first valencia exit: %+v", a)
	}
	if b.Replacement != "es-mad-wg-101" {
		t.Errorf("second valencia exit: %+v", b)
	}
	if !strings.Contains(a.Note(), "nearest: es-mad-wg-102 (Madrid,") || !strings.Contains(a.Note(), "provider notice: Hardware failure") {
		t.Errorf("note = %q", a.Note())
	}
	// Same city first, by provider weight.
	if f := got["DE-BER-MV-009"]; f.Replacement != "de-ber-wg-002" || f.ReplacementCity != "" || f.Note() != "suggested replacement: de-ber-wg-002" {
		t.Errorf("berlin: %+v note %q", f, f.Note())
	}
	// Unknown city without coordinates: no suggestion.
	if f := got["ZZ-NOP-MV-001"]; f.Replacement != "" || f.Note() != "no active server in the same city or nearby" {
		t.Errorf("unknown city: %+v", f)
	}
}

func TestFindingNoteOK(t *testing.T) {
	if n := (Finding{Status: StatusOK}).Note(); n != "" {
		t.Errorf("ok without notice: %q", n)
	}
	if n := (Finding{Status: StatusOK, Notices: []string{"a", "b"}}).Note(); n != "provider notice: a; b" {
		t.Errorf("ok with notices: %q", n)
	}
}

func TestCityLabel(t *testing.T) {
	if cityLabel(Relay{Country: "es", City: "mad"}) != "ES-MAD" || cityLabel(Relay{CityName: "Madrid"}) != "Madrid" {
		t.Error("cityLabel")
	}
}
