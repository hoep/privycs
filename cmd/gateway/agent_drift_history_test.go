package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// A drift row with NULL in the nullable text columns must still be listed on
// the History page; it used to fail to scan and was silently dropped.
func TestHandleGetAgentDrift_NullColumnsAreListed(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)
	cols := []string{"id", "agent_id", "module_name", "drift_type", "resource_type", "resource_path",
		"expected_value", "actual_value", "detected_at", "resolved_at", "resolution", "status"}
	now := time.Now()
	mock.ExpectQuery(`FROM agent_config_drift`).WithArgs("a1").WillReturnRows(sqlmock.NewRows(cols).
		AddRow(1, "a1", "firewall_config", "added", "iptables_rule", "p", []byte(`{}`), []byte(`{}`), now, nil, nil, "active").
		AddRow(2, "a1", "firewall_config", nil, nil, nil, nil, nil, now, now, "ignored", "resolved"))

	req := httptest.NewRequest(http.MethodGet, "/x?include_resolved=true", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()
	g.handleGetAgentDrift(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var body struct {
		DriftItems []AgentConfigDrift `json:"drift_items"`
		Unreadable int                `json:"unreadable"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.DriftItems) != 2 || body.Unreadable != 0 {
		t.Fatalf("got %d items, %d unreadable; want 2 and 0", len(body.DriftItems), body.Unreadable)
	}
}
