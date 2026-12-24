package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// createHTTPRequest creates an HTTP request with mux variables
func createHTTPRequest(method, path, agentID string, body []byte) (*http.Request, error) {
	var req *http.Request
	var err error

	if body != nil {
		req, err = http.NewRequest(method, path, bytes.NewReader(body))
	} else {
		req, err = http.NewRequest(method, path, nil)
	}

	if err != nil {
		return nil, err
	}

	// Set mux variables
	req = mux.SetURLVars(req, map[string]string{
		"agent_id": agentID,
	})

	return req, nil
}

// answerServiceCommands connects a site that answers every command with reply
// and returns the commands it received.
func answerServiceCommands(t *testing.T, g *Gateway, agentID string, reply map[string]interface{}) <-chan map[string]interface{} {
	t.Helper()
	agent, site := gw3AgentWSPair(t)
	agent.ID = agentID
	g.agentsMutex.Lock()
	g.agents[agentID] = agent
	g.agentsMutex.Unlock()
	received := make(chan map[string]interface{}, 16)
	go func(conn *websocket.Conn) {
		for {
			var msg GatewayMessage
			if err := conn.ReadJSON(&msg); err != nil {
				return
			}
			received <- msg.Data
			g.pendingCommandsMutex.RLock()
			waiting := g.pendingCommands[msg.RequestID]
			g.pendingCommandsMutex.RUnlock()
			if waiting != nil {
				waiting <- &GatewayMessage{RequestID: msg.RequestID, Data: reply}
			}
		}
	}(site)
	return received
}

// The console may only say "started" when the site has confirmed it.
func TestCrowdSecServiceAction(t *testing.T) {
	g := &Gateway{agents: map[string]*AgentConnection{}}
	received := answerServiceCommands(t, g, "good", map[string]interface{}{"success": true})
	answerServiceCommands(t, g, "bad", map[string]interface{}{"success": false, "error": "CrowdSec is not installed on this agent"})

	for action, handler := range map[string]http.HandlerFunc{
		"start":   g.handleCrowdSecServiceStart,
		"stop":    g.handleCrowdSecServiceStop,
		"restart": g.handleCrowdSecServiceRestart,
		"enable":  g.handleCrowdSecServiceEnable,
		"disable": g.handleCrowdSecServiceDisable,
	} {
		call := func(agentID string) (int, map[string]interface{}) {
			req, err := createHTTPRequest(http.MethodPost, "/", agentID, nil)
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			handler(rec, req)
			out := map[string]interface{}{}
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatalf("%s: %v", action, err)
			}
			return rec.Code, out
		}

		code, body := call("good")
		if code != http.StatusOK || body["success"] != true || body["message"] == "" {
			t.Errorf("%s: %d %v", action, code, body)
		}
		command := <-received
		args, _ := command["args"].(map[string]interface{})
		if command["command"] != "crowdsec_service" || args["action"] != action {
			t.Errorf("%s sent %v", action, command)
		}
		if code, body = call("bad"); code != http.StatusBadGateway || body["message"] != "The site could not "+action+" CrowdSec: CrowdSec is not installed on this agent" {
			t.Errorf("%s refused by the site: %d %v", action, code, body)
		}
		if code, body = call("offline"); code != http.StatusConflict || body["success"] != false {
			t.Errorf("%s on an offline site: %d %v", action, code, body)
		}
	}
}

func TestHandleCrowdSecDeploy_ValidRequest(t *testing.T) {
	gateway := &Gateway{agents: map[string]*AgentConnection{}}

	requestBody := map[string]interface{}{
		"configure_ipset": true,
		"start_service":   true,
	}

	body, _ := json.Marshal(requestBody)
	req, _ := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/deploy", "test", body)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	gateway.handleCrowdSecDeploy(rr, req)

	// Should return 409 site_offline since agent doesn't exist
	if rr.Code != http.StatusConflict {
		t.Errorf("Expected status 409, got %d", rr.Code)
	}

	var response map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&response)

	if success, ok := response["success"].(bool); !ok || success {
		t.Error("Expected success to be false for non-existent agent")
	}
}

func TestHandleCrowdSecDeploy_InvalidJSON(t *testing.T) {
	gateway := &Gateway{agents: map[string]*AgentConnection{}}

	invalidJSON := []byte("invalid{json")
	req, _ := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/deploy", "test", invalidJSON)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	gateway.handleCrowdSecDeploy(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", rr.Code)
	}
}

func TestHandleCrowdSecDeploy_EmptyBody(t *testing.T) {
	gateway := &Gateway{agents: map[string]*AgentConnection{}}

	emptyBody := map[string]interface{}{}
	body, _ := json.Marshal(emptyBody)

	req, _ := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/deploy", "test", body)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	gateway.handleCrowdSecDeploy(rr, req)

	// Should handle gracefully
	if rr.Code != http.StatusConflict && rr.Code != http.StatusOK {
		t.Errorf("Expected status 409 or 200, got %d", rr.Code)
	}
}

func TestHandleCrowdSecDeploy_ConfigureIPSetFalse(t *testing.T) {
	gateway := &Gateway{agents: map[string]*AgentConnection{}}

	requestBody := map[string]interface{}{
		"configure_ipset": false,
		"start_service":   true,
	}

	body, _ := json.Marshal(requestBody)
	req, _ := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/deploy", "test", body)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	gateway.handleCrowdSecDeploy(rr, req)

	// Agent doesn't exist, should return 409 site_offline
	if rr.Code != http.StatusConflict {
		t.Errorf("Expected status 409, got %d", rr.Code)
	}
}

func TestHandleCrowdSecDeploy_ResponseContentType(t *testing.T) {
	gateway := &Gateway{agents: map[string]*AgentConnection{}}

	body, _ := json.Marshal(map[string]interface{}{})
	req, _ := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/deploy", "test", body)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	gateway.handleCrowdSecDeploy(rr, req)

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", ct)
	}
}
