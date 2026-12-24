//go:build integration

package main

// Who gets to a web service whose network has no access rule.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestServiceOpenWithoutRules_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.agents = map[string]*AgentConnection{}
	const network = "11111111-2222-3333-4444-555555555555"
	if _, err := db.Exec(`INSERT INTO networks (id, network_name, network_cidr, network_type) VALUES ('` + network + `','Branch','192.0.2.0/24','other')`); err != nil {
		t.Fatal(err)
	}
	call := func(h http.HandlerFunc, id, body string, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		h(w, mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)), map[string]string{"id": id}))
		if w.Code != want {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	block := func() string {
		t.Helper()
		all, err := ResolveAllServiceAccessIPs(context.Background(), db)
		if err != nil || len(all) != 1 {
			t.Fatalf("%v %v", all, err)
		}
		for _, access := range all {
			return GenerateNginxAccessBlock(access)
		}
		return ""
	}
	// The name is under the default suffix, so it is accepted without a domain.
	service := `"service_name":"Wiki","protocol":"http","port":80,"internal_ip":"192.0.2.7"`
	call(g.handleCreateService, "", `{"network_id":"`+network+`",`+service+`}`, http.StatusCreated)
	var id string
	if err := db.QueryRow(`SELECT id::text FROM services`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if got := block(); !strings.Contains(got, "deny all;") {
		t.Fatalf("a new service without a rule is open: %q", got)
	}

	call(g.handleUpdateService, id, `{`+service+`,"open_without_rules":true}`, http.StatusOK)
	if got := block(); got != "" {
		t.Fatalf("not open: %q", got)
	}
	// Whoever does not know the switch does not turn it off.
	call(g.handleUpdateService, id, `{`+service+`}`, http.StatusOK)
	if got := block(); got != "" {
		t.Fatalf("switched off by an update that does not mention it: %q", got)
	}

	// A rule counts, also with the switch on.
	if _, err := db.Exec(`INSERT INTO access_control_matrix (applies_to_all_users, network_id, access_type) VALUES (true, '` + network + `', 'full')`); err != nil {
		t.Fatal(err)
	}
	if got := block(); !strings.Contains(got, "deny all;") {
		t.Fatalf("the rule does not count: %q", got)
	}
	// Its removal closes the service if the switch is off.
	call(g.handleUpdateService, id, `{`+service+`,"open_without_rules":false}`, http.StatusOK)
	if _, err := db.Exec(`DELETE FROM access_control_matrix`); err != nil {
		t.Fatal(err)
	}
	if got := block(); !strings.Contains(got, "deny all;") {
		t.Fatalf("open after the last rule was removed: %q", got)
	}
}
