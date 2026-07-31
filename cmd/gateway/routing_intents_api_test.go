package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// The operator view exists because a client with an undelivered intent looks
// healthy everywhere else. These tests cover the query surface behind it and the
// handler's behaviour when the database is unavailable or empty.

func riaGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		connectionPool: pool,
		dbManager:      &DatabaseManager{connectionPool: pool},
		agents:         map[string]*AgentConnection{},
	}, mock
}

func riaOutstandingRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "agent_id", "client_id", "client_protocol", "command", "args", "args_hash",
		"desired_at", "applied_at", "attempts", "last_attempt_at", "last_error",
	}).AddRow(int64(1), "agent-privycs-dev", 19, "openvpn",
		"update_overlay_client_bypass_networks", `{"client_id":19}`, "h1",
		nowForTest(), nil, 3, nil, "connection closed")
}

func TestOutstandingIntentsAPI_ReportsTheTotalAndTheAgentState(t *testing.T) {
	g, mock := riaGateway(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM client_routing_intents")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))
	mock.ExpectQuery(regexp.QuoteMeta("FROM client_routing_intents")).
		WillReturnRows(riaOutstandingRows())

	w := httptest.NewRecorder()
	g.HandleGetOutstandingRoutingIntents(w, httptest.NewRequest(http.MethodGet, "/api/v1/routing-intents/outstanding", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", w.Code, w.Body.String())
	}
	var body struct {
		Total   int                 `json:"total"`
		Shown   int                 `json:"shown"`
		Intents []RoutingIntentView `json:"intents"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	// The total is reported separately from the list so a truncated list still
	// tells the operator the real size of the problem.
	if body.Total != 7 || body.Shown != 1 {
		t.Errorf("total/shown = %d/%d, want 7/1", body.Total, body.Shown)
	}
	if len(body.Intents) != 1 {
		t.Fatalf("got %d intents, want 1", len(body.Intents))
	}
	// The agent is absent from the map, so it is offline and the debt settles on
	// its own at reconnect. This flag is what distinguishes "waiting" from
	// "stuck", so it must not default to true.
	if body.Intents[0].AgentOnline {
		t.Error("an agent that is not connected must not be reported as online")
	}
	if body.Intents[0].Protocol != "openvpn" || body.Intents[0].ClientID != 19 {
		t.Errorf("intent identity lost: %+v", body.Intents[0])
	}
	if body.Intents[0].LastError == "" {
		t.Error("the last error must reach the operator -- it is the whole diagnostic value")
	}
}

func TestOutstandingIntentsAPI_MarksConnectedAgentsOnline(t *testing.T) {
	g, mock := riaGateway(t)
	g.agents["agent-privycs-dev"] = &AgentConnection{ID: "agent-privycs-dev"}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM client_routing_intents")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("FROM client_routing_intents")).
		WillReturnRows(riaOutstandingRows())

	w := httptest.NewRecorder()
	g.HandleGetOutstandingRoutingIntents(w, httptest.NewRequest(http.MethodGet, "/", nil))

	var body struct {
		Intents []RoutingIntentView `json:"intents"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if len(body.Intents) != 1 || !body.Intents[0].AgentOnline {
		// An outstanding intent for a CONNECTED agent is the serious case:
		// delivery is stuck rather than merely waiting for a reconnect.
		t.Errorf("a connected agent must be reported online, got %+v", body.Intents)
	}
}

func TestOutstandingIntentsAPI_CountFailureIsAnError(t *testing.T) {
	g, mock := riaGateway(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM client_routing_intents")).
		WillReturnError(errors.New("connection refused"))

	w := httptest.NewRecorder()
	g.HandleGetOutstandingRoutingIntents(w, httptest.NewRequest(http.MethodGet, "/", nil))

	// Answering 200 with an empty list would tell the operator everything is
	// delivered, which is the opposite of what an unreadable database means.
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500 when the count cannot be read", w.Code)
	}
}

func TestOutstandingIntentsAPI_NoDatabaseAnswersEmptyRatherThanFailing(t *testing.T) {
	t.Parallel()
	// Without a pool there is no intent store at all, so there is nothing owed to
	// report. This keeps the dashboard rendering on a gateway that runs without
	// the table (before the migration is applied).
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.HandleGetOutstandingRoutingIntents(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

// ---------------------------------------------------------------------------
// Client existence guard
// ---------------------------------------------------------------------------

func TestClientStillExists_MapsEachProtocolToItsTable(t *testing.T) {
	for proto, table := range intentClientTables {
		repo, mock := criNewRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("FROM " + table)).
			WithArgs(19).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
		if !repo.ClientStillExists(context.Background(), 19, proto) {
			t.Errorf("%s: an existing client must be reported as present", proto)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("%s: %v", proto, err)
		}
	}
}

func TestClientStillExists_AbsentClientIsReportedGone(t *testing.T) {
	repo, mock := criNewRepo(t)
	mock.ExpectQuery(regexp.QuoteMeta("FROM openvpn_clients")).
		WithArgs(19).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	if repo.ClientStillExists(context.Background(), 19, "openvpn") {
		t.Error("a deleted client must be reported gone so its intent can be dropped")
	}
}

func TestClientStillExists_FailuresAndUnknownProtocolsAnswerTrue(t *testing.T) {
	// A check that cannot be performed must never be read as "the client is
	// gone": that would delete a live client's outstanding routing.
	repo, mock := criNewRepo(t)
	mock.ExpectQuery(regexp.QuoteMeta("FROM openvpn_clients")).
		WithArgs(19).WillReturnError(errors.New("connection refused"))
	if !repo.ClientStillExists(context.Background(), 19, "openvpn") {
		t.Error("a failed lookup must not be treated as a deleted client")
	}

	repo2, _ := criNewRepo(t)
	if !repo2.ClientStillExists(context.Background(), 19, "carrier-pigeon") {
		t.Error("an unknown protocol must not be treated as a deleted client")
	}
}

func TestDeleteIntent_RemovesExactlyOneRow(t *testing.T) {
	repo, mock := criNewRepo(t)
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM client_routing_intents WHERE id = $1")).
		WithArgs(int64(5)).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.DeleteIntent(context.Background(), 5); err != nil {
		t.Fatalf("DeleteIntent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestListOutstandingAll_ClampsAnAbsurdLimit(t *testing.T) {
	repo, mock := criNewRepo(t)
	// A caller-supplied limit must not let one broken agent make the dashboard
	// query unbounded.
	mock.ExpectQuery(regexp.QuoteMeta("FROM client_routing_intents")).
		WithArgs(50).WillReturnRows(riaOutstandingRows())
	if _, err := repo.ListOutstandingAll(context.Background(), 100000); err != nil {
		t.Fatalf("ListOutstandingAll: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
