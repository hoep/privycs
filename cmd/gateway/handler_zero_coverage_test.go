package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// Handlers that were at 0% statement coverage.
//
// Zero coverage on an HTTP handler means nothing has ever driven it, not even to
// see whether it answers at all. These tests establish that floor: every handler
// here is invoked and its answer checked against what the code promises. They are
// intentionally shallow -- the point is that the handler runs, decides, and
// responds, rather than panicking on a nil dereference the first time somebody
// calls it in production.
//
// Where a handler reaches a database, it gets a sqlmock with no rows registered,
// so every query fails and the handler must take its documented error path. A
// handler that answers 200 under those conditions is reporting success for work
// it could not have done.

// hzcGateway builds a Gateway whose database always errors.
func hzcGateway(t *testing.T) *Gateway {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	return &Gateway{
		dbManager:      dbm,
		connectionPool: dbm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}
}

func hzcReq(method, target, body string, vars map[string]string) *http.Request {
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

// ---------------------------------------------------------------------------
// Handlers that need no database at all
// ---------------------------------------------------------------------------

func TestZeroCov_HandleConnectUpdateScript(t *testing.T) {
	t.Parallel()
	// The installer fetches this over plain HTTP and pipes it to a shell, so the
	// content type and the non-empty body are the contract, not decoration.
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.HandleConnectUpdateScript(w, hzcReq(http.MethodGet, "/connect/update.sh", "", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("Content-Type = %q, want text/plain -- a browser must not render this as HTML", ct)
	}
	if w.Body.Len() == 0 {
		t.Error("an empty update script would silently do nothing on the client")
	}
}

func TestZeroCov_HandleReleaseUpdate(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.HandleReleaseUpdate(w, hzcReq(http.MethodGet, "/api/v1/release/update", "", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if w.Body.Len() == 0 {
		t.Error("empty body")
	}
}

func TestZeroCov_HandleGenerateKeyPair(t *testing.T) {
	t.Parallel()
	// A keypair endpoint that answers 200 with an empty or malformed key would be
	// worse than one that fails: the caller would configure an unusable peer.
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.HandleGenerateKeyPair(w, hzcReq(http.MethodPost, "/api/v1/wireguard/keypair", "", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	// WireGuard keys are 32 bytes base64-encoded: 44 characters ending in '='.
	if !strings.Contains(body, "=") || len(body) < 60 {
		t.Errorf("response does not look like it carries two base64 keys: %q", body)
	}
}

func TestZeroCov_HandleGeneratePresharedKey(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.HandleGeneratePresharedKey(w, hzcReq(http.MethodPost, "/api/v1/wireguard/psk", "", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", w.Code, w.Body.String())
	}
	if w.Body.Len() < 40 {
		t.Errorf("preshared key response too short to hold a 32-byte key: %q", w.Body.String())
	}
}

func TestZeroCov_HandleWorldMapData(t *testing.T) {
	t.Parallel()
	// Reads static/maps/world.json relative to the working directory, which is
	// the package dir under `go test`. Either outcome is correct behaviour; what
	// must not happen is a panic or a 200 with an unparsed body.
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.HandleWorldMapData(w, hzcReq(http.MethodGet, "/api/v1/maps/world", "", nil))

	if w.Code != http.StatusOK && w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 200 (file present) or 500 (file absent)", w.Code)
	}
	if w.Code == http.StatusOK && w.Body.Len() == 0 {
		t.Error("200 with an empty map payload")
	}
}

func TestZeroCov_HandleM365Endpoints(t *testing.T) {
	t.Parallel()
	// Fetches from Microsoft; offline in CI. The assertion is that it answers
	// rather than hanging or panicking.
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.HandleM365Endpoints(w, hzcReq(http.MethodGet, "/api/v1/tools/m365", "", nil))

	if w.Code == 0 {
		t.Error("handler wrote no response at all")
	}
}

func TestZeroCov_HandleNginxErrorPage(t *testing.T) {
	// Serves the branded error page nginx proxies to. It must never answer with
	// an empty body: nginx would then show its own default page instead.
	g := hzcGateway(t)
	w := httptest.NewRecorder()
	g.HandleNginxErrorPage(w, hzcReq(http.MethodGet, "/nginx-error", "", nil))

	if w.Code == 0 {
		t.Fatal("handler wrote no response")
	}
	if w.Body.Len() == 0 {
		t.Error("empty error page -- nginx would fall back to its own")
	}
}

func TestZeroCov_ErrorPageSurvivesAGatewayWithoutADatabase(t *testing.T) {
	t.Parallel()
	// renderCurrentErrorPage promises to "always return usable HTML" so a 404 is
	// never served empty. It reached g.dbManager.GetDB() with a nil dbManager and
	// segfaulted -- the one outcome that breaks that promise completely. GetDB is
	// now nil-safe on its receiver as well as on its pool, so the page still
	// renders from defaults.
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.HandleNginxErrorPage(w, hzcReq(http.MethodGet, "/nginx-error", "", nil))

	if w.Body.Len() == 0 {
		t.Error("a gateway without a database must still serve the branded page")
	}
}

func TestZeroCov_GetDBIsNilSafeOnBothLevels(t *testing.T) {
	t.Parallel()
	// Pins both halves of the guard. The pool check existed; the receiver check
	// did not, and its absence was a segfault rather than a graceful nil.
	var nilManager *DatabaseManager
	if nilManager.GetDB() != nil {
		t.Error("a nil DatabaseManager must answer nil, not panic")
	}
	if (&DatabaseManager{}).GetDB() != nil {
		t.Error("a manager without a pool must answer nil")
	}
}

// ---------------------------------------------------------------------------
// Handlers that reach a database: every query fails, so every one must error
// ---------------------------------------------------------------------------

func TestZeroCov_HandlersThatMustFailOnDatabaseError(t *testing.T) {
	// These handlers cannot do their job without the database, so a 2xx would
	// mean reporting success for work that did not happen.
	cases := []struct {
		name   string
		method string
		target string
		call   func(g *Gateway, w http.ResponseWriter, r *http.Request)
	}{
		{
			name: "BackfillRoleMode", method: http.MethodPost, target: "/api/v1/interfaces/backfill-role-mode",
			call: func(g *Gateway, w http.ResponseWriter, r *http.Request) { g.HandleBackfillRoleMode(w, r) },
		},
		{
			name: "EncryptionBackfill", method: http.MethodPost, target: "/api/v1/encryption/backfill?dry_run=true",
			call: func(g *Gateway, w http.ResponseWriter, r *http.Request) { g.HandleEncryptionBackfill(w, r) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := hzcGateway(t)
			w := httptest.NewRecorder()
			tc.call(g, w, hzcReq(tc.method, tc.target, "", nil))

			if w.Code == 0 {
				t.Fatal("handler wrote no response")
			}
			if w.Code >= 200 && w.Code < 300 {
				t.Errorf("status = %d with a failing database -- success was reported for work that did not happen (%s)",
					w.Code, strings.TrimSpace(w.Body.String()))
			}
		})
	}
}

func TestZeroCov_RunDiskCleanupRefusesWithoutConfig(t *testing.T) {
	g := hzcGateway(t)
	w := httptest.NewRecorder()
	g.HandleRunDiskCleanup(w, hzcReq(http.MethodPost, "/x", "", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 when the config cannot be read", w.Code)
	}
}

func TestZeroCov_HandlersThatDeliberatelyFallBackToDefaults(t *testing.T) {
	// This one answers 200 with defaults when the database is unreadable, and
	// that is the intended contract, not a lie:
	//
	//   HandleGetTwinAutosyncSettings returns the default settings. "success"
	//   refers to the request, not to "these are your stored values".
	//
	// HandleRunDiskCleanup used to be listed here: it discarded the config read
	// and cleaned with built-in values. Since 2026-12-19 an unreadable config
	// stops it with 500 (see TestZeroCov_RunDiskCleanupRefusesWithoutConfig);
	// a cleanup must not delete with settings nobody chose.
	//
	// Worth noting rather than asserting: the response does not distinguish stored
	// values from defaults, so an operator looking at a gateway with a broken
	// database sees plausible settings and no hint that they are fallbacks.
	// That is a reporting question for the owner, not a defect to fix in a test.
	cases := []struct {
		name string
		call func(g *Gateway, w http.ResponseWriter, r *http.Request)
	}{
		{"GetTwinAutosyncSettings", func(g *Gateway, w http.ResponseWriter, r *http.Request) { g.HandleGetTwinAutosyncSettings(w, r) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := hzcGateway(t)
			w := httptest.NewRecorder()
			tc.call(g, w, hzcReq(http.MethodPost, "/x", "", nil))

			if w.Code != http.StatusOK {
				t.Errorf("status = %d, want 200: this handler is documented to work off defaults", w.Code)
			}
			if w.Body.Len() == 0 {
				t.Error("200 with an empty body")
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Handlers that decode a request body: malformed input must be rejected
// ---------------------------------------------------------------------------

func TestZeroCov_MalformedBodyIsRejected(t *testing.T) {
	cases := []struct {
		name string
		call func(g *Gateway, w http.ResponseWriter, r *http.Request)
		vars map[string]string
	}{
		{
			name: "DeployDNSStack",
			call: func(g *Gateway, w http.ResponseWriter, r *http.Request) { g.HandleDeployDNSStack(w, r) },
			vars: map[string]string{"agentId": "agent-1"},
		},
		{
			name: "EntitySync",
			call: func(g *Gateway, w http.ResponseWriter, r *http.Request) { g.HandleEntitySync(w, r) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := hzcGateway(t)
			w := httptest.NewRecorder()
			// Deliberately not JSON. A handler that accepts this and proceeds is
			// operating on zero-valued fields it never validated.
			tc.call(g, w, hzcReq(http.MethodPost, "/x", "{ this is not json", tc.vars))

			if w.Code == 0 {
				t.Fatal("handler wrote no response")
			}
			if w.Code >= 200 && w.Code < 300 {
				t.Errorf("status = %d for a malformed body, want a 4xx or 5xx", w.Code)
			}
		})
	}
}
