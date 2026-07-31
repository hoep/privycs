package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// Second batch of handlers that were at 0% statement coverage.
//
// Same floor as the first batch: drive each handler once and check it answers
// rather than panicking. The custom error-page group gets extra attention -- the
// first batch found a segfault in exactly that area, in the one handler whose
// job is to still work when everything else has failed.

func hzc2Req(method, target, body string, vars map[string]string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}
	if vars != nil {
		r = mux.SetURLVars(r, vars)
	}
	return r
}

// hzc2Drive runs a handler and reports only that it produced a response. Used
// where the correct status depends on host state the test does not control
// (files on disk, outbound network, a live agent) and pinning one would make the
// test lie about what it verified.
func hzc2Drive(t *testing.T, name string, call func(w http.ResponseWriter, r *http.Request), r *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	call(w, r)
	if w.Code == 0 {
		t.Errorf("%s: handler wrote no response at all", name)
	}
	return w
}

// ---------------------------------------------------------------------------
// Custom error page: the group that must survive a broken gateway
// ---------------------------------------------------------------------------

func TestZeroCov2_ErrorPageConfigHandlers(t *testing.T) {
	cases := []struct {
		name   string
		method string
		body   string
		call   func(g *Gateway) func(http.ResponseWriter, *http.Request)
	}{
		{"get", http.MethodGet, "", func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.handleGetErrorPageConfig }},
		{"public", http.MethodGet, "", func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.handlePublicErrorPageConfig }},
		{"update-malformed", http.MethodPut, "{ not json", func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.handleUpdateErrorPageConfig }},
		{"preview-malformed", http.MethodPost, "{ not json", func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.handlePreviewErrorPage }},
		{"upload-image", http.MethodPost, "", func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.handleUploadErrorPageImage }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := hzcGateway(t)
			w := hzc2Drive(t, tc.name, tc.call(g), hzc2Req(tc.method, "/api/v1/settings/error-page", tc.body, nil))

			if strings.HasSuffix(tc.name, "malformed") && w.Code >= 200 && w.Code < 300 {
				t.Errorf("status = %d for a malformed body -- the handler proceeded on fields it never parsed", w.Code)
			}
		})
	}
}

func TestZeroCov2_PublicErrorPageConfigNeedsNoDatabase(t *testing.T) {
	t.Parallel()
	// The public variant feeds the branded error page. It has to answer even on a
	// gateway with no database at all -- the same reasoning that made GetDB and
	// loadErrorPageConfig nil-safe.
	g := &Gateway{}
	w := hzc2Drive(t, "public-no-db", g.handlePublicErrorPageConfig,
		hzc2Req(http.MethodGet, "/api/v1/public/error-page", "", nil))
	if w.Body.Len() == 0 {
		t.Error("empty body: the page would have nothing to render from")
	}
}

// ---------------------------------------------------------------------------
// Handlers taking a path variable: a missing or bad one must not reach the DB
// ---------------------------------------------------------------------------

func TestZeroCov2_PathVariableHandlers(t *testing.T) {
	cases := []struct {
		name string
		vars map[string]string
		call func(g *Gateway) func(http.ResponseWriter, *http.Request)
	}{
		{"whitelist-sync", map[string]string{"agentId": "agent-1"},
			func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.handleTriggerWhitelistSync }},
		{"whitelist-sync-missing-var", nil,
			func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.handleTriggerWhitelistSync }},
		{"delete-peer-keys", map[string]string{"id": "1"},
			func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.handleDeletePeerKeys }},
		{"delete-peer-keys-bad-id", map[string]string{"id": "not-a-number"},
			func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.handleDeletePeerKeys }},
		{"sync-learned-domain-routing", map[string]string{"agentId": "agent-1"},
			func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.HandleSyncLearnedDomainRouting }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := hzcGateway(t)
			w := hzc2Drive(t, tc.name, tc.call(g), hzc2Req(http.MethodPost, "/x", "", tc.vars))

			// No agent is connected and every query fails, so none of these can
			// have done their work. A 2xx would be a claim, not a result.
			if w.Code >= 200 && w.Code < 300 {
				t.Errorf("status = %d with no agent and no database (%s)", w.Code, strings.TrimSpace(w.Body.String()))
			}
		})
	}
}

// ---------------------------------------------------------------------------
// File-serving endpoint: neither a database nor an agent is involved
// ---------------------------------------------------------------------------

func TestZeroCov2_AgentBinaryDownload(t *testing.T) {
	// Serves a file from disk: a 200 is correct when the binary is present, so
	// this is not a database handler. The path variable is "arch", not
	// "platform"; passing the wrong name silently produces the empty-arch case.
	//
	// The body is deliberately never printed on failure -- it is a multi-megabyte
	// ELF image, and dumping it into the test log buries every other result.
	g := hzcGateway(t)

	w := httptest.NewRecorder()
	g.handleAgentBinaryDownload(w, hzc2Req(http.MethodGet, "/downloads/privycs-agent-amd64", "",
		map[string]string{"arch": "amd64"}))
	if w.Code != http.StatusOK && w.Code != http.StatusNotFound {
		t.Errorf("amd64: status = %d, want 200 (binary present) or 404 (absent)", w.Code)
	}
	if w.Code == http.StatusOK && w.Body.Len() == 0 {
		t.Error("200 with an empty body: the client would install nothing")
	}

	// An unrecognised architecture falls back to the gateway's own, which the
	// handler documents: "falling back to the gateway's co-located agent when
	// only its own arch is available". Asserting a rejection here would pin the
	// opposite of the intended behaviour.
	w2 := httptest.NewRecorder()
	g.handleAgentBinaryDownload(w2, hzc2Req(http.MethodGet, "/downloads/privycs-agent-sparc64", "",
		map[string]string{"arch": "sparc64"}))
	if w2.Code == 0 {
		t.Error("unrecognised arch: handler wrote no response")
	}
	if w2.Code != http.StatusOK && w2.Code != http.StatusNotFound && w2.Code != http.StatusInternalServerError {
		t.Errorf("unrecognised arch: status = %d, want the fallback (200), 404 or 500", w2.Code)
	}

	// The empty-arch path is reachable through a route that does not carry the
	// variable at all, and must behave the same way rather than panicking.
	w3 := httptest.NewRecorder()
	g.handleAgentBinaryDownload(w3, hzc2Req(http.MethodGet, "/downloads/privycs-agent", "", nil))
	if w3.Code == 0 {
		t.Error("missing arch variable: handler wrote no response")
	}
}

// ---------------------------------------------------------------------------
// Trigger endpoints: no agent connected, so none can succeed
// ---------------------------------------------------------------------------

func TestZeroCov2_TriggerHandlersWithoutAgents(t *testing.T) {
	cases := []struct {
		name string
		call func(g *Gateway) func(http.ResponseWriter, *http.Request)
	}{
		{"auto-update-rollout", func(g *Gateway) func(http.ResponseWriter, *http.Request) { return g.handleTriggerAutoUpdateRollout }},
	}

	// handleDeployGeolocation and handleDownloadGeolocationUpdate are deliberately
	// NOT driven here. They perform a real GeoLite2 download -- the run took 70
	// seconds -- and leave behind state that makes lookupIP succeed, which breaks
	// three pre-existing tests that assert no geolocation database is installed
	// (p2geollookapi_p2_test.go:42,57 and ucbulkexit_ultracov_test.go:106).
	//
	// The production database at /opt/privycs/data/geolocation was verified
	// unchanged afterwards, so nothing was overwritten; the exact state that
	// leaks was not tracked down, because the conclusion does not depend on it:
	// a unit test must not reach the network or mutate shared state. Covering
	// these two needs an injectable download seam first, which is a change to the
	// handlers rather than to the tests.

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := hzcGateway(t)
			// Driving these is the point: they were never executed at all, so a
			// nil dereference in them would first surface in production.
			hzc2Drive(t, tc.name, tc.call(g), hzc2Req(http.MethodPost, "/x", "", nil))
		})
	}
}
