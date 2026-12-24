package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type threatIntelServers map[string]struct {
	status int
	body   string
}

func (t threatIntelServers) RoundTrip(req *http.Request) (*http.Response, error) {
	answer := t[req.URL.Host]
	return &http.Response{StatusCode: answer.status, Body: io.NopCloser(strings.NewReader(answer.body)), Header: http.Header{}, Request: req}, nil
}

// A service that refuses the key or is down must neither pass the test nor
// make an address look harmless.
func TestThreatIntel_FailuresAreNotAnswers(t *testing.T) {
	servers := threatIntelServers{
		"api.abuseipdb.com":  {http.StatusUnauthorized, ""},
		"api.greynoise.io":   {http.StatusNotFound, `{"message":"IP not observed"}`},
		"otx.alienvault.com": {http.StatusBadGateway, ""},
	}
	s := tiCovService(nil)
	s.httpClient = &http.Client{Transport: servers}
	s.settings = &ThreatIntelSettings{
		AbuseIPDBEnabled: true, AbuseIPDBApiKey: "wrong",
		OTXEnabled: true, OTXApiKey: "key",
	}
	g := &Gateway{threatIntelService: s}
	test := func() (int, map[string]interface{}) {
		rec := httptest.NewRecorder()
		g.handleTestThreatIntelConnection(rec, httptest.NewRequest(http.MethodPost, "/", nil))
		out := map[string]interface{}{}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}

	if _, err := s.Lookup(context.Background(), "8.8.4.4"); err == nil || !strings.Contains(err.Error(), "key was refused") || !strings.Contains(err.Error(), "status 502") {
		t.Errorf("no service answered, got %v", err)
	}
	if len(s.cache) != 0 {
		t.Error("a failed lookup was cached")
	}
	if bulk := s.BulkLookup(context.Background(), []string{"8.8.4.4"}); len(bulk.Results) != 0 || bulk.Skipped != 1 {
		t.Errorf("bulk lookup reports %+v", bulk)
	}
	rec := httptest.NewRecorder()
	g.handleThreatIntelLookup(rec, httptest.NewRequest(http.MethodGet, "/?ip=8.8.4.4", nil))
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "refused") {
		t.Errorf("lookup answered %d %s", rec.Code, rec.Body)
	}

	// One service answers: usable, but only for a short time.
	s.settings.GreyNoiseEnabled, s.settings.GreyNoiseApiKey = true, "key"
	result, err := s.Lookup(context.Background(), "8.8.4.4")
	if err != nil || !result.GreyNoiseQueried || result.ServiceErrors["abuseipdb"] == "" {
		t.Fatalf("partial answer: %+v %v", result, err)
	}
	if time.Until(result.ExpiresAt) > incompleteThreatIntelTTL {
		t.Errorf("partial answer kept until %v", result.ExpiresAt)
	}
	if _, body := test(); body["success"] != false || !strings.Contains(body["error"].(string), "AbuseIPDB: the API key was refused") {
		t.Errorf("test with a wrong key: %v", body)
	}

	// The test asks again although the address is cached.
	servers["api.abuseipdb.com"] = struct {
		status int
		body   string
	}{http.StatusOK, `{"data":{"ipAddress":"8.8.8.8","abuseConfidenceScore":90}}`}
	s.settings.OTXEnabled = false
	if _, body := test(); body["success"] != true || body["error"] != nil {
		t.Errorf("test with working services: %v", body)
	}
	if s.settings.services() == (&ThreatIntelSettings{}).services() {
		t.Error("services() does not see the settings")
	}

	*s.settings = ThreatIntelSettings{}
	rec = httptest.NewRecorder()
	g.handleThreatIntelLookup(rec, httptest.NewRequest(http.MethodGet, "/?ip=9.9.9.9", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"is_configured":false`) {
		t.Errorf("without services: %d %s", rec.Code, rec.Body)
	}
}
