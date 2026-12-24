package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

func TestValidateIPRule_Addresses(t *testing.T) {
	for _, tc := range []struct{ from, to, want string }{
		{"10.0.0.0/8", "192.168.1.5", ""},
		{"fd00::/64", "fd01::/64", ""},
		{"10.0.0.0/8", "fd01::/64", "same IP version"},
		{"10.0.0.7/24", "", "10.0.0.0/24"},
		{"nonsense", "", "from_cidr"},
	} {
		from, to := tc.from, tc.to
		err := validateIPRule(&AgentIPRule{RuleName: "r", Priority: 100, Action: "blackhole", FromCIDR: &from, ToCIDR: &to})
		if (tc.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s -> %s: %v, want %q", tc.from, tc.to, err, tc.want)
		}
	}
}

// What a site answered to its rules is shown with them.
func TestListAgentIPRules_ShowsLastSync(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM agent_ip_rules`).WillReturnRows(mock.NewRows([]string{"id"}))
	repo, err := NewAgentIPRulesRepository(&ConnectionPoolManager{currentDB: db})
	if err != nil {
		t.Fatal(err)
	}
	g := &Gateway{}
	g.ipRulesSync.set("site-a", ipRulesSyncState{Error: "table 300 is empty"})
	w := httptest.NewRecorder()
	handleListAgentIPRules(w, mux.SetURLVars(httptest.NewRequest("GET", "/", nil), map[string]string{"agentId": "site-a"}), repo, g)
	var out struct {
		Sync *ipRulesSyncState `json:"sync"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Sync == nil || out.Sync.Error != "table 300 is empty" {
		t.Errorf("%v: %s", err, w.Body)
	}
	if g.ipRulesSync.get("site-b") != nil {
		t.Error("state of a site that never answered")
	}
}
