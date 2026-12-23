package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// TestValidateBatchBypassNetworks covers the guard that runs BEFORE anything is
// stored. Validating up front is the whole reason the batch path is safe: the
// single-network path validates inside the insert, which for a list would leave
// the entries before the bad one already written.
func TestValidateBatchBypassNetworks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   []string
		want    []string
		wantErr string
	}{
		{
			name:    "empty list is refused",
			input:   nil,
			wantErr: "networks is required",
		},
		{
			name:    "over the cap is refused",
			input:   make([]string, maxBatchBypassNetworks+1),
			wantErr: "too many networks",
		},
		{
			name:    "an empty entry is refused by index",
			input:   []string{"10.0.0.0/8", ""},
			wantErr: "networks[1] is empty",
		},
		{
			name:    "a bad CIDR is refused by index and value",
			input:   []string{"10.0.0.0/8", "192.168.1.1", "172.16.0.0/12"},
			wantErr: `networks[1] "192.168.1.1" is not valid CIDR notation`,
		},
		{
			name:  "duplicates collapse, order is preserved",
			input: []string{"10.0.0.0/8", "192.168.1.0/24", "10.0.0.0/8"},
			want:  []string{"10.0.0.0/8", "192.168.1.0/24"},
		},
		{
			name:  "a valid list passes through unchanged",
			input: []string{"10.0.0.0/8", "192.168.1.0/24", "fd00::/8"},
			want:  []string{"10.0.0.0/8", "192.168.1.0/24", "fd00::/8"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := validateBatchBypassNetworks(tt.input)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("want error containing %q, got nil (result %v)", tt.wantErr, got)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error = %q, want it to contain %q", err.Error(), tt.wantErr)
				}
				if got != nil {
					t.Errorf("a rejected list must yield no networks, got %v", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("networks[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

// batchRequest builds a request for the batch handler with a usable peer id.
func batchRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	return mux.SetURLVars(req, map[string]string{"peerId": "5418955"})
}

func TestHandleAddPeerBypassNetworksBatch_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"networks":["10.0.0.0/8"]}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "abc"})
	w := httptest.NewRecorder()

	g.HandleAddPeerBypassNetworksBatch(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// TestHandleAddPeerBypassNetworksBatch_RejectsBeforeStoring pins the atomicity of
// validation at the HTTP boundary: a request carrying one bad entry is refused
// whole. The Gateway has no database here, so reaching the storage phase at all
// would show up as a 500 rather than the 400 these cases expect -- which is
// exactly the distinction being asserted.
func TestHandleAddPeerBypassNetworksBatch_RejectsBeforeStoring(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{"networks":`},
		{"no networks field", `{}`},
		{"empty list", `{"networks":[]}`},
		{"one bad CIDR among good ones", `{"networks":["10.0.0.0/8","nonsense","172.16.0.0/12"]}`},
		{"unknown network type", `{"networks":["10.0.0.0/8"],"network_type":"sideways"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := &Gateway{}
			w := httptest.NewRecorder()

			g.HandleAddPeerBypassNetworksBatch(w, batchRequest(t, tt.body))

			if w.Code != http.StatusBadRequest {
				t.Errorf("want 400 (refused before storing), got %d: %s", w.Code, w.Body.String())
			}
		})
	}
}

// TestHandleAddPeerBypassNetworksBatch_StorageFailureIsNotReportedAsSuccess pins
// that the handler does not claim work it did not do. The sqlmock carries no
// expectations, so every insert fails, and the response must say so rather than
// return the cheerful 200 the single-network loop's swallowed errors amounted to.
func TestHandleAddPeerBypassNetworksBatch_StorageFailureIsNotReportedAsSuccess(t *testing.T) {
	t.Parallel()

	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	w := httptest.NewRecorder()

	g.HandleAddPeerBypassNetworksBatch(w, batchRequest(t, `{"networks":["10.0.0.0/8","192.168.1.0/24"]}`))

	if w.Code == http.StatusOK {
		t.Fatalf("a batch that stored nothing was reported as 200: %s", w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response is not JSON: %v (%s)", err, w.Body.String())
	}
	if success, _ := resp["success"].(bool); success {
		t.Error(`response carries success=true for a batch that stored nothing`)
	}
	if applied, _ := resp["applied"].(bool); applied {
		t.Error(`response carries applied=true although nothing was pushed to the agent`)
	}
}

// TestBatchTypeDefaultsToBypass pins that an omitted network_type means "bypass",
// matching the single-network endpoint, so the two cannot drift apart.
func TestBatchTypeDefaultsToBypass(t *testing.T) {
	t.Parallel()

	g, mock := gwWithMockDB(t)
	expectClientLookups(mock, 5418955, 1, 0, 0)
	w := httptest.NewRecorder()

	// No network_type given. It must be accepted (not a 400 for an unknown type)
	// and fail later, at storage, where the mock has no expectations.
	g.HandleAddPeerBypassNetworksBatch(w, batchRequest(t, `{"networks":["10.0.0.0/8"]}`))

	if w.Code == http.StatusBadRequest {
		t.Fatalf("an omitted network_type was rejected: %s", w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if got, _ := resp["network_type"].(string); got != "bypass" {
		t.Errorf("network_type = %q, want %q", got, "bypass")
	}
}

// ============================================================================
// Replace (PUT): the edit modals send a desired set, not a delta
// ============================================================================

// TestDiffBypassNetworks pins the diff the gateway now computes on behalf of the
// edit modals. It used to be computed in the browser, where acting on it cost one
// request -- and one full agent push -- per difference.
func TestDiffBypassNetworks(t *testing.T) {
	t.Parallel()

	entries := func(cidrs ...string) []PeerBypassNetworkEntry {
		out := make([]PeerBypassNetworkEntry, 0, len(cidrs))
		for _, c := range cidrs {
			out = append(out, PeerBypassNetworkEntry{Network: c})
		}
		return out
	}

	tests := []struct {
		name       string
		existing   []PeerBypassNetworkEntry
		desired    []string
		wantAdd    []string
		wantRemove []string
	}{
		{
			name:       "unchanged set produces no work",
			existing:   entries("10.0.0.0/8", "192.168.1.0/24"),
			desired:    []string{"10.0.0.0/8", "192.168.1.0/24"},
			wantAdd:    []string{},
			wantRemove: []string{},
		},
		{
			name:       "order of the desired set does not create work",
			existing:   entries("10.0.0.0/8", "192.168.1.0/24"),
			desired:    []string{"192.168.1.0/24", "10.0.0.0/8"},
			wantAdd:    []string{},
			wantRemove: []string{},
		},
		{
			name:       "additions only",
			existing:   entries("10.0.0.0/8"),
			desired:    []string{"10.0.0.0/8", "172.16.0.0/12"},
			wantAdd:    []string{"172.16.0.0/12"},
			wantRemove: []string{},
		},
		{
			name:       "removals only",
			existing:   entries("10.0.0.0/8", "172.16.0.0/12"),
			desired:    []string{"10.0.0.0/8"},
			wantAdd:    []string{},
			wantRemove: []string{"172.16.0.0/12"},
		},
		{
			name:       "an empty desired set clears everything",
			existing:   entries("10.0.0.0/8", "172.16.0.0/12"),
			desired:    []string{},
			wantAdd:    []string{},
			wantRemove: []string{"10.0.0.0/8", "172.16.0.0/12"},
		},
		{
			name:       "a wholesale swap adds and removes",
			existing:   entries("10.0.0.0/8"),
			desired:    []string{"172.16.0.0/12"},
			wantAdd:    []string{"172.16.0.0/12"},
			wantRemove: []string{"10.0.0.0/8"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotAdd, gotRemove := diffBypassNetworks(tt.existing, tt.desired)
			assertCIDRs(t, "toAdd", gotAdd, tt.wantAdd)
			assertCIDRs(t, "toRemove", gotRemove, tt.wantRemove)
		})
	}
}

func assertCIDRs(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%s[%d] = %q, want %q (full: %v)", label, i, got[i], want[i], got)
		}
	}
}

// TestValidateReplaceAllowsEmptyButNotInvalid pins the one difference from the
// batch-add validator: clearing a peer's networks is a legitimate edit, while a
// malformed CIDR is still refused before anything is written.
func TestValidateReplaceAllowsEmptyButNotInvalid(t *testing.T) {
	t.Parallel()

	got, err := validateReplaceBypassNetworks(nil)
	if err != nil {
		t.Errorf("an empty desired set must be allowed (it clears the networks), got: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("empty input yielded %v", got)
	}

	if _, err := validateReplaceBypassNetworks([]string{"10.0.0.0/8", "nonsense"}); err == nil {
		t.Error("a malformed CIDR was accepted by the replace validator")
	}
}

func TestHandleReplacePeerBypassNetworks_RejectsBeforeTouchingState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		vars map[string]string
	}{
		{"bad peer id", `{"networks":[]}`, map[string]string{"peerId": "abc"}},
		{"malformed JSON", `{"networks":`, map[string]string{"peerId": "5418955"}},
		{"unknown network type", `{"networks":[],"network_type":"sideways"}`, map[string]string{"peerId": "5418955"}},
		{"one bad CIDR", `{"networks":["10.0.0.0/8","nonsense"]}`, map[string]string{"peerId": "5418955"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := &Gateway{}
			req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(tt.body))
			req = mux.SetURLVars(req, tt.vars)
			w := httptest.NewRecorder()

			g.HandleReplacePeerBypassNetworks(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
			}
		})
	}
}

// TestHandleReplacePeerBypassNetworks_UnreadableCurrentSetIsNotSilentlyTreatedAsEmpty
// pins the one place a replace could quietly destroy state: if the current set
// cannot be read, an empty one would look like "the operator removed everything"
// and the diff would delete the lot. The handler must refuse instead.
func TestHandleReplacePeerBypassNetworks_UnreadableCurrentSetIsNotSilentlyTreatedAsEmpty(t *testing.T) {
	t.Parallel()

	// The sqlmock carries no expectations, so reading the current set fails.
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{"networks":["10.0.0.0/8"]}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "5418955"})
	w := httptest.NewRecorder()

	g.HandleReplacePeerBypassNetworks(w, req)

	if w.Code == http.StatusOK {
		t.Fatalf("an unreadable current set was reported as a successful replace: %s", w.Body.String())
	}
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 when the current set cannot be read, got %d: %s", w.Code, w.Body.String())
	}
}
