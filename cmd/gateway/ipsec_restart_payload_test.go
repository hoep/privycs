package main

import (
	"database/sql/driver"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ipsecControlPayload runs the start or restart endpoint of an interface whose
// clients have PPKs and returns the configuration its site received.
func ipsecControlPayload(t *testing.T, action string, required bool) map[string]interface{} {
	t.Helper()
	g, mock := newHandlerCovGateway(t)
	g.agentKeyManager = &AgentKeyManager{masterKey: []byte("0123456789abcdef0123456789abcdef"), getDB: g.dbManager.GetDB}
	mock.MatchExpectationsInOrder(false)

	row := ipifCovInterfaceRow(7, "agent-a", "ipsMobile1")
	row[49] = true // pq_safe
	values := make([]driver.Value, len(row))
	for i, v := range row {
		values[i] = v
	}
	mock.ExpectQuery(`FROM ipsec_interfaces i`).WillReturnRows(sqlmock.NewRows(ipifCovInterfaceColumns).AddRow(values...))
	enc, err := g.agentKeyManager.EncryptKey(ppkTestHex)
	if err != nil {
		t.Fatal(err)
	}
	expectPolicy(mock, 7, true, required, true)
	mock.ExpectQuery(ppkCloneQuery).WithArgs("ipsec", 7).WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(ppkMissingQuery).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery(ppkListQuery).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"id", "p", "s"}).
		AddRow(41, "ppk-aaaaaaaaaaaaaaaaaaaaaaaa", enc))
	expectNoIPSecTSOverrides(mock)

	_, received := autostartCreateAgent(t, g, "agent-a", map[string]interface{}{"success": true})
	req := mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/7/"+action, nil), map[string]string{"id": "7"})
	rec := httptest.NewRecorder()
	if action == "start" {
		g.HandleStartIPSecInterface(rec, req)
	} else {
		g.HandleRestartIPSecInterface(rec, req)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d: %s", action, rec.Code, rec.Body.String())
	}
	select {
	case msg := <-received:
		if want := "ipsec_" + action + "_interface"; msg["type"] != want {
			t.Fatalf("site got %v, want %s", msg["type"], want)
		}
		data, _ := msg["data"].(map[string]interface{})
		return data
	case <-time.After(5 * time.Second):
		t.Fatal("site received no command")
		return nil
	}
}

// GUARANTEE: a restart rewrites the configuration with the same content as a
// start, including the clients' PPKs and the required/optional mode.
func TestIPSecRestart_SendsSameConfigurationAsStart(t *testing.T) {
	for name, required := range map[string]bool{"optional": false, "required": true} {
		t.Run(name, func(t *testing.T) {
			start := ipsecControlPayload(t, "start", required)
			restart := ipsecControlPayload(t, "restart", required)
			if ppks, _ := restart["ppks"].([]interface{}); len(ppks) != 1 {
				t.Errorf("restart sent %d PPKs, want 1", len(ppks))
			}
			if got, _ := restart["ppk_required"].(bool); got != required {
				t.Errorf("restart: ppk_required = %v, want %v", got, required)
			}
			if !reflect.DeepEqual(start, restart) {
				t.Errorf("restart differs from start:\nstart   %v\nrestart %v", start, restart)
			}
		})
	}
}
