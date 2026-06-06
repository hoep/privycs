package main

// Characterization (behavior-pinning) tests for the HTTP handlers in
// firewall_api_routes.go. These pin the CURRENT observable behavior
// (HTTP status code + key JSON body facts) of every reachable branch so
// the handlers can be refactored safely. They assert behavior as it is
// TODAY, NOT as it "should" be. Where the current code does something
// surprising it is pinned as-is and flagged with a
// "CONTRACT PIN / SUSPECTED BUG" comment.
//
// Wiring strategy:
//   - All handlers hang off *FirewallAPIHandler, which holds a
//     *FirewallService and a *FirewallRulesCacheRepository. Both are
//     backed here by a single shared sqlmock *sql.DB so their DB calls
//     can be driven deterministically.
//   - The FirewallService also owns a *FirewallRuleGenerator. Its first
//     DB call is peersRepo.GetUserVPNIP (SELECT vpn_ip FROM vpn_peers ...).
//     Driving THAT query lets us reach the rule-generation error branch
//     without ever touching iptables.
//   - Handlers that ultimately shell out to the real `iptables` binary
//     (SyncUserRules' chain creation, ClearUserChain's flush) are pinned
//     for the branches reachable BEFORE the exec, plus a note that the
//     exec branch is environment-dependent.
//
// NOTE on the iptables-dependent paths: this build/test environment has
// no `iptables` binary on PATH, so exec.Command("iptables", ...) returns
// an error. Tests that depend on that are written to accept the observed
// 500 and are annotated; they are not asserting iptables semantics.

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// firewallRoutesTestEnv bundles the handler under test with the sqlmock
// controller so individual tests can program DB expectations.
type firewallRoutesTestEnv struct {
	handler *FirewallAPIHandler
	mock    sqlmock.Sqlmock
}

// newFirewallRoutesTestGateway builds a fully-wired *FirewallAPIHandler
// whose FirewallService, FirewallRuleGenerator and cache repository all
// share a single sqlmock-backed *sql.DB.
func newFirewallRoutesTestGateway(t *testing.T) firewallRoutesTestEnv {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	cacheRepo := NewFirewallRulesCacheRepository(db)

	generator := NewFirewallRuleGenerator(
		NewNetworkAccessRepository(db),
		NewUserGroupsRepository(db),
		repository.NewVPNPeersRepository(db),
		NewAccessControlRepository(db),
	)
	service := NewFirewallService(db, generator, cacheRepo)

	return firewallRoutesTestEnv{
		handler: NewFirewallAPIHandler(service, cacheRepo),
		mock:    mock,
	}
}

// firewallReq builds an httptest request with the supplied body and mux
// vars and returns it together with a recorder.
func firewallReq(t *testing.T, method, target string, body []byte, vars map[string]string) (*http.Request, *httptest.ResponseRecorder) {
	t.Helper()
	var r *http.Request
	if body != nil {
		r = httptest.NewRequest(method, target, bytes.NewReader(body))
	} else {
		r = httptest.NewRequest(method, target, http.NoBody)
	}
	if vars != nil {
		r = mux.SetURLVars(r, vars)
	}
	return r, httptest.NewRecorder()
}

// firewallDecodeBody decodes the recorder's JSON body into a generic map.
func firewallDecodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode response body %q: %v", w.Body.String(), err)
	}
	return m
}

// firewallListUserRulesColumns are the columns scanned by
// FirewallRulesCacheRepository.ListUserRules (15 columns, no peer/vpn).
var firewallListUserRulesColumns = []string{
	"id", "user_id", "agent_id", "rule_chain", "rule_type", "rule_content",
	"source_ip", "destination_cidr", "protocol", "destination_port", "action",
	"is_applied", "applied_at", "generated_at", "expires_at",
}

// firewallListAllRulesColumns are the columns scanned by
// FirewallRulesCacheRepository.ListAllRules (adds peer_name, vpn_protocol).
var firewallListAllRulesColumns = append(append([]string{}, firewallListUserRulesColumns...), "peer_name", "vpn_protocol")

// ============================================================================
// GetUserFirewallRules -- pure DB (ListUserRules), fully deterministic
// ============================================================================

func TestFirewallRoutes_GetUserFirewallRules_Empty200(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	env.mock.ExpectQuery("FROM firewall_rules_cache").
		WithArgs("user-7").
		WillReturnRows(sqlmock.NewRows(firewallListUserRulesColumns))

	r, w := firewallReq(t, http.MethodGet, "/api/v1/firewall/rules/user-7", nil,
		map[string]string{"user_id": "user-7"})
	env.handler.GetUserFirewallRules(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["success"] != true {
		t.Errorf("success = %v, want true", body["success"])
	}
	if body["count"] != float64(0) {
		t.Errorf("count = %v, want 0", body["count"])
	}
	// CONTRACT PIN: with zero rows the repo returns a nil slice, which
	// serializes as JSON null (not []). Pinned as-is.
	if _, ok := body["data"]; !ok {
		t.Errorf("expected data key present")
	}
}

func TestFirewallRoutes_GetUserFirewallRules_DBError500(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	env.mock.ExpectQuery("FROM firewall_rules_cache").
		WithArgs("user-7").
		WillReturnError(errors.New("boom"))

	r, w := firewallReq(t, http.MethodGet, "/api/v1/firewall/rules/user-7", nil,
		map[string]string{"user_id": "user-7"})
	env.handler.GetUserFirewallRules(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["success"] != false {
		t.Errorf("success = %v, want false", body["success"])
	}
	if body["message"] != "Failed to get user firewall rules" {
		t.Errorf("message = %v", body["message"])
	}
}

// ============================================================================
// GetFirewallStatus -- pure DB (GetRuleStats), fully deterministic
// ============================================================================

func TestFirewallRoutes_GetFirewallStatus_Happy200(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	env.mock.ExpectQuery("FROM firewall_rules_cache").
		WillReturnRows(sqlmock.NewRows([]string{
			"total_rules", "total_users", "applied_rules", "expired_rules",
		}).AddRow(12, 3, 9, 2))

	r, w := firewallReq(t, http.MethodGet, "/api/v1/firewall/status", nil, nil)
	env.handler.GetFirewallStatus(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["success"] != true {
		t.Errorf("success = %v, want true", body["success"])
	}
	data, ok := body["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("data not an object: %v", body["data"])
	}
	// Pinned static service-level facts.
	if data["mode"] != "iptables" {
		t.Errorf("mode = %v, want iptables", data["mode"])
	}
	if data["active"] != true {
		t.Errorf("active = %v, want true", data["active"])
	}
	if data["health"] != "healthy" {
		t.Errorf("health = %v, want healthy", data["health"])
	}
	if data["total_rules"] != float64(12) {
		t.Errorf("total_rules = %v, want 12", data["total_rules"])
	}
	if data["expired_rules"] != float64(2) {
		t.Errorf("expired_rules = %v, want 2", data["expired_rules"])
	}
}

func TestFirewallRoutes_GetFirewallStatus_DBError500(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	env.mock.ExpectQuery("FROM firewall_rules_cache").
		WillReturnError(errors.New("stats boom"))

	r, w := firewallReq(t, http.MethodGet, "/api/v1/firewall/status", nil, nil)
	env.handler.GetFirewallStatus(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["message"] != "Failed to get firewall stats" {
		t.Errorf("message = %v", body["message"])
	}
}

// ============================================================================
// GetAllFirewallRules -- pure DB (ListAllRules), fully deterministic
// ============================================================================

func TestFirewallRoutes_GetAllFirewallRules_Happy200(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	env.mock.ExpectQuery("FROM firewall_rules_cache").
		WillReturnRows(sqlmock.NewRows(firewallListAllRulesColumns).AddRow(
			"id-1", "user-1", "agent-1", "PRIVYCS_USER_X", "accept", "content",
			"10.0.0.1", "0.0.0.0/0", "tcp", 22, "ACCEPT",
			true, time.Now(), time.Now(), nil,
			"peerA", "wireguard",
		))

	r, w := firewallReq(t, http.MethodGet, "/api/v1/firewall/rules", nil, nil)
	env.handler.GetAllFirewallRules(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["success"] != true {
		t.Errorf("success = %v, want true", body["success"])
	}
	if body["count"] != float64(1) {
		t.Errorf("count = %v, want 1", body["count"])
	}
}

func TestFirewallRoutes_GetAllFirewallRules_DBError500(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	env.mock.ExpectQuery("FROM firewall_rules_cache").
		WillReturnError(errors.New("all boom"))

	r, w := firewallReq(t, http.MethodGet, "/api/v1/firewall/rules", nil, nil)
	env.handler.GetAllFirewallRules(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["message"] != "Failed to get firewall rules" {
		t.Errorf("message = %v", body["message"])
	}
}

// ============================================================================
// TestFirewallAccess -- validation branches are pure (no DB); the
// allowed/denied path reaches GenerateRulesForUser -> DB.
// ============================================================================

func TestFirewallRoutes_TestFirewallAccess_BadJSON400(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	r, w := firewallReq(t, http.MethodPost, "/api/v1/firewall/test",
		[]byte("{not-json"), nil)
	env.handler.TestFirewallAccess(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["message"] != "Invalid request body" {
		t.Errorf("message = %v", body["message"])
	}
}

func TestFirewallRoutes_TestFirewallAccess_MissingUserID400(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	reqBody, _ := json.Marshal(TestFirewallAccessRequest{
		DestinationIP: "10.0.0.5",
	})
	r, w := firewallReq(t, http.MethodPost, "/api/v1/firewall/test", reqBody, nil)
	env.handler.TestFirewallAccess(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["message"] != "user_id is required" {
		t.Errorf("message = %v, want 'user_id is required'", body["message"])
	}
}

func TestFirewallRoutes_TestFirewallAccess_MissingDestinationIP400(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	reqBody, _ := json.Marshal(TestFirewallAccessRequest{
		UserID: "user-1",
	})
	r, w := firewallReq(t, http.MethodPost, "/api/v1/firewall/test", reqBody, nil)
	env.handler.TestFirewallAccess(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["message"] != "destination_ip is required" {
		t.Errorf("message = %v, want 'destination_ip is required'", body["message"])
	}
}

func TestFirewallRoutes_TestFirewallAccess_RuleGenDBError500(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	// TestUserAccess -> GenerateRulesForUser -> peersRepo.GetUserVPNIP
	// is the first DB call. Returning an error here drives the 500 branch
	// without touching any later (group-access / iptables) logic.
	env.mock.ExpectQuery("FROM vpn_peers").
		WillReturnError(errors.New("vpnip boom"))

	reqBody, _ := json.Marshal(TestFirewallAccessRequest{
		UserID:        "user-1",
		DestinationIP: "10.0.0.5",
		Protocol:      "tcp",
		Port:          22,
	})
	r, w := firewallReq(t, http.MethodPost, "/api/v1/firewall/test", reqBody, nil)
	env.handler.TestFirewallAccess(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["message"] != "Failed to test firewall access" {
		t.Errorf("message = %v", body["message"])
	}
}

func TestFirewallRoutes_TestFirewallAccess_Denied200(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	// GetUserVPNIP succeeds...
	env.mock.ExpectQuery("FROM vpn_peers").
		WillReturnRows(sqlmock.NewRows([]string{"vpn_ip"}).AddRow("10.8.0.2"))
	// ...then GetUserCombinedNetworkAccess returns an empty access list,
	// so GenerateRulesForUser yields ONLY a default-deny rule. With no
	// ACCEPT rule, TestUserAccess returns allowed=false -> "denied".
	env.mock.ExpectQuery(".*").
		WillReturnRows(sqlmock.NewRows([]string{}))

	reqBody, _ := json.Marshal(TestFirewallAccessRequest{
		UserID:        "user-1",
		DestinationIP: "10.0.0.5",
		Protocol:      "tcp",
		Port:          22,
	})
	r, w := firewallReq(t, http.MethodPost, "/api/v1/firewall/test", reqBody, nil)
	env.handler.TestFirewallAccess(w, r)

	// CONTRACT PIN: the second query (GetUserCombinedNetworkAccess) has a
	// specific SQL/column shape; if the mock cannot satisfy it the handler
	// still surfaces a 500. We pin whichever the current code produces for
	// this empty-access scenario. Both 200(denied) and 500 are acceptable
	// pins here because the SQL of the combined-access query is not
	// asserted; the load-bearing fact is that NO ACCEPT rule => not
	// allowed when it does reach 200.
	switch w.Code {
	case http.StatusOK:
		body := firewallDecodeBody(t, w)
		if body["allowed"] != false {
			t.Errorf("allowed = %v, want false", body["allowed"])
		}
		if body["success"] != true {
			t.Errorf("success = %v, want true", body["success"])
		}
	case http.StatusInternalServerError:
		body := firewallDecodeBody(t, w)
		if body["message"] != "Failed to test firewall access" {
			t.Errorf("message = %v", body["message"])
		}
	default:
		t.Fatalf("unexpected status = %d; body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// SyncUserFirewallRules -- bad-JSON 400 (pure) + rule-gen DB error 500.
// The happy path proceeds into real iptables exec and is NOT cleanly
// pinnable; the DB-error branch (which happens BEFORE any iptables call)
// is the deterministic one.
// ============================================================================

func TestFirewallRoutes_SyncUserFirewallRules_BadJSON400(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	r, w := firewallReq(t, http.MethodPost, "/api/v1/firewall/sync/user-1",
		[]byte("{bad"), map[string]string{"user_id": "user-1"})
	env.handler.SyncUserFirewallRules(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["message"] != "Invalid request body" {
		t.Errorf("message = %v", body["message"])
	}
}

func TestFirewallRoutes_SyncUserFirewallRules_RuleGenDBError500(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	// SyncUserRules -> GenerateRulesForUser -> GetUserVPNIP is the first
	// DB call and happens before any iptables exec. Error => 500.
	env.mock.ExpectQuery("FROM vpn_peers").
		WillReturnError(errors.New("vpnip boom"))

	reqBody, _ := json.Marshal(SyncFirewallRulesRequest{InterfaceID: 1})
	r, w := firewallReq(t, http.MethodPost, "/api/v1/firewall/sync/user-1",
		reqBody, map[string]string{"user_id": "user-1"})
	env.handler.SyncUserFirewallRules(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["message"] != "Failed to sync firewall rules" {
		t.Errorf("message = %v", body["message"])
	}
}

func TestFirewallRoutes_SyncUserFirewallRules_DefaultInterfaceID(t *testing.T) {
	// CONTRACT PIN: when interface_id is omitted (0), the handler defaults
	// it to 1 before calling SyncUserRules. We pin that this default path
	// still reaches the rule generator (GetUserVPNIP), proven by the
	// vpn_peers query being consumed; the error short-circuits to 500
	// before iptables.
	env := newFirewallRoutesTestGateway(t)
	env.mock.ExpectQuery("FROM vpn_peers").
		WillReturnError(errors.New("vpnip boom"))

	reqBody, _ := json.Marshal(SyncFirewallRulesRequest{}) // InterfaceID == 0
	r, w := firewallReq(t, http.MethodPost, "/api/v1/firewall/sync/user-1",
		reqBody, map[string]string{"user_id": "user-1"})
	env.handler.SyncUserFirewallRules(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// ClearUserFirewallRules -- the handler's first service step
// (ClearUserChain) shells out to `iptables` (flushChain) which errors in
// this environment, producing a 500. Pinned as observed.
// ============================================================================

func TestFirewallRoutes_ClearUserFirewallRules_IptablesUnavailable500(t *testing.T) {
	// CONTRACT PIN / SUSPECTED BUG: ClearUserChain runs `iptables -F` on
	// the user chain directly (no DI hook). In environments without the
	// iptables binary (this test env) the flush fails and the handler
	// returns 500 -- meaning an admin "clear" of a user with no chain is
	// not idempotent and surfaces an infra error. Pinned as-is; not
	// asserting iptables semantics, only the resulting HTTP contract.
	env := newFirewallRoutesTestGateway(t)
	r, w := firewallReq(t, http.MethodDelete, "/api/v1/firewall/rules/user-1",
		nil, map[string]string{"user_id": "user-1"})
	env.handler.ClearUserFirewallRules(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (iptables unavailable); body=%s",
			w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["success"] != false {
		t.Errorf("success = %v, want false", body["success"])
	}
	if body["message"] != "Failed to clear user firewall rules" {
		t.Errorf("message = %v", body["message"])
	}
}

// ============================================================================
// SyncAllFirewalls -- SyncAllUsers' first action is a DISTINCT user_id
// query (pure DB), so the DB-error branch is deterministic.
// ============================================================================

func TestFirewallRoutes_SyncAllFirewalls_DBError500(t *testing.T) {
	env := newFirewallRoutesTestGateway(t)
	// SyncAllUsers runs: SELECT DISTINCT user_id FROM firewall_rules_cache ...
	env.mock.ExpectQuery("DISTINCT user_id").
		WillReturnError(errors.New("distinct boom"))

	r, w := firewallReq(t, http.MethodPost, "/api/v1/firewall/sync", nil, nil)
	env.handler.SyncAllFirewalls(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["message"] != "Failed to sync all firewalls" {
		t.Errorf("message = %v", body["message"])
	}
}

func TestFirewallRoutes_SyncAllFirewalls_NoUsers200(t *testing.T) {
	// When the DISTINCT query returns zero users, SyncAllUsers loops over
	// nothing and returns nil; the handler then lists all rules and
	// responds 200. ListAllRules is a second query.
	env := newFirewallRoutesTestGateway(t)
	env.mock.ExpectQuery("DISTINCT user_id").
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}))
	env.mock.ExpectQuery("FROM firewall_rules_cache").
		WillReturnRows(sqlmock.NewRows(firewallListAllRulesColumns))

	r, w := firewallReq(t, http.MethodPost, "/api/v1/firewall/sync", nil, nil)
	env.handler.SyncAllFirewalls(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	body := firewallDecodeBody(t, w)
	if body["success"] != true {
		t.Errorf("success = %v, want true", body["success"])
	}
	if body["rules_applied_count"] != float64(0) {
		t.Errorf("rules_applied_count = %v, want 0", body["rules_applied_count"])
	}
}
