package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// TEST HELPER STRUCTURES
// ============================================================================

// testAgentConnection wraps AgentConnection with test spy functionality
type testAgentConnection struct {
	*AgentConnection
	sentMessages []GatewayMessage
	writeError   error
	mu           sync.Mutex
}

// WriteJSON intercepts and stores messages for verification
func (t *testAgentConnection) interceptWriteJSON(msg GatewayMessage) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.writeError != nil {
		return t.writeError
	}

	t.sentMessages = append(t.sentMessages, msg)
	return nil
}

func (t *testAgentConnection) getMessages() []GatewayMessage {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]GatewayMessage{}, t.sentMessages...)
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// createCrowdSecTestGateway creates a Gateway instance for testing
func createCrowdSecTestGateway() *Gateway {
	return &Gateway{
		agents:      make(map[string]*AgentConnection),
		agentsMutex: sync.RWMutex{},
	}
}

// addTestAgent adds a test agent with intercepted connection
func addTestAgent(g *Gateway, agentID string, testAgent *testAgentConnection) {
	g.agentsMutex.Lock()
	defer g.agentsMutex.Unlock()

	testAgent.AgentConnection = &AgentConnection{
		ID:            agentID,
		Location:      "test-location",
		Conn:          nil, // Will be intercepted in the actual code
		Authenticated: true,
		LastHeartbeat: time.Now(),
		ConnectedAt:   time.Now(),
	}

	g.agents[agentID] = testAgent.AgentConnection
}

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

// ============================================================================
// INTEGRATION HELPER: Wrap sendCrowdSecServiceCommand for testing
// ============================================================================

var (
	testAgentRegistry = make(map[string]*testAgentConnection)
	testRegistryMutex sync.RWMutex
)

func registerTestAgent(agentID string, agent *testAgentConnection) {
	testRegistryMutex.Lock()
	defer testRegistryMutex.Unlock()
	testAgentRegistry[agentID] = agent
}

func getTestAgent(agentID string) *testAgentConnection {
	testRegistryMutex.RLock()
	defer testRegistryMutex.RUnlock()
	return testAgentRegistry[agentID]
}

func clearTestAgentRegistry() {
	testRegistryMutex.Lock()
	defer testRegistryMutex.Unlock()
	testAgentRegistry = make(map[string]*testAgentConnection)
}

// ============================================================================
// TEST: handleCrowdSecServiceStart
// ============================================================================

func TestHandleCrowdSecServiceStart_AgentNotFound(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, err := createHTTPRequest("POST", "/api/v1/agents/nonexistent/crowdsec/service/start", "nonexistent", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	gateway.handleCrowdSecServiceStart(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var response map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if success, ok := response["success"].(bool); !ok || success {
		t.Error("Expected success to be false for non-existent agent")
	}

	if msg, ok := response["message"].(string); !ok || msg != "Agent not connected" {
		t.Errorf("Expected message 'Agent not connected', got '%s'", msg)
	}
}

func TestHandleCrowdSecServiceStart_ResponseFormat(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, err := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/service/start", "test", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	gateway.handleCrowdSecServiceStart(rr, req)

	// Check Content-Type header
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", ct)
	}

	// Check response is valid JSON
	var response map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Fatalf("Response is not valid JSON: %v", err)
	}

	// Check response has required fields
	if _, hasSuccess := response["success"]; !hasSuccess {
		t.Error("Response missing 'success' field")
	}

	if _, hasMessage := response["message"]; !hasMessage {
		t.Error("Response missing 'message' field")
	}
}

// ============================================================================
// TEST: handleCrowdSecServiceStop
// ============================================================================

func TestHandleCrowdSecServiceStop_AgentNotFound(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, err := createHTTPRequest("POST", "/api/v1/agents/nonexistent/crowdsec/service/stop", "nonexistent", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	gateway.handleCrowdSecServiceStop(rr, req)

	var response map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&response)

	if success, ok := response["success"].(bool); !ok || success {
		t.Error("Expected success to be false")
	}
}

func TestHandleCrowdSecServiceStop_ResponseFormat(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, _ := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/service/stop", "test", nil)
	rr := httptest.NewRecorder()

	gateway.handleCrowdSecServiceStop(rr, req)

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", ct)
	}
}

// ============================================================================
// TEST: handleCrowdSecServiceRestart
// ============================================================================

func TestHandleCrowdSecServiceRestart_AgentNotFound(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, err := createHTTPRequest("POST", "/api/v1/agents/missing/crowdsec/service/restart", "missing", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	gateway.handleCrowdSecServiceRestart(rr, req)

	var response map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&response)

	if success, ok := response["success"].(bool); !ok || success {
		t.Error("Expected success to be false for missing agent")
	}

	if msg, ok := response["message"].(string); !ok || len(msg) == 0 {
		t.Error("Expected non-empty message")
	}
}

func TestHandleCrowdSecServiceRestart_ResponseFormat(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, _ := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/service/restart", "test", nil)
	rr := httptest.NewRecorder()

	gateway.handleCrowdSecServiceRestart(rr, req)

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", ct)
	}

	var response map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Fatalf("Invalid JSON response: %v", err)
	}
}

// ============================================================================
// TEST: handleCrowdSecServiceEnable
// ============================================================================

func TestHandleCrowdSecServiceEnable_AgentNotFound(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, _ := createHTTPRequest("POST", "/api/v1/agents/none/crowdsec/service/enable", "none", nil)
	rr := httptest.NewRecorder()

	gateway.handleCrowdSecServiceEnable(rr, req)

	var response map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&response)

	if success, ok := response["success"].(bool); !ok || success {
		t.Error("Expected success to be false")
	}
}

func TestHandleCrowdSecServiceEnable_ResponseFormat(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, _ := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/service/enable", "test", nil)
	rr := httptest.NewRecorder()

	gateway.handleCrowdSecServiceEnable(rr, req)

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", ct)
	}
}

// ============================================================================
// TEST: handleCrowdSecServiceDisable
// ============================================================================

func TestHandleCrowdSecServiceDisable_AgentNotFound(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, _ := createHTTPRequest("POST", "/api/v1/agents/none/crowdsec/service/disable", "none", nil)
	rr := httptest.NewRecorder()

	gateway.handleCrowdSecServiceDisable(rr, req)

	var response map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&response)

	if success, ok := response["success"].(bool); !ok || success {
		t.Error("Expected success to be false")
	}
}

func TestHandleCrowdSecServiceDisable_ResponseFormat(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, _ := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/service/disable", "test", nil)
	rr := httptest.NewRecorder()

	gateway.handleCrowdSecServiceDisable(rr, req)

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", ct)
	}
}

// ============================================================================
// TEST: handleCrowdSecDeploy
// ============================================================================

func TestHandleCrowdSecDeploy_ValidRequest(t *testing.T) {
	gateway := createCrowdSecTestGateway()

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
	gateway := createCrowdSecTestGateway()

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
	gateway := createCrowdSecTestGateway()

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
	gateway := createCrowdSecTestGateway()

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
	gateway := createCrowdSecTestGateway()

	body, _ := json.Marshal(map[string]interface{}{})
	req, _ := createHTTPRequest("POST", "/api/v1/agents/test/crowdsec/deploy", "test", body)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	gateway.handleCrowdSecDeploy(rr, req)

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", ct)
	}
}

// ============================================================================
// TEST: sendCrowdSecServiceCommand
// ============================================================================

func TestSendCrowdSecServiceCommand_AgentNotFound(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	success, message := gateway.sendCrowdSecServiceCommand("nonexistent-agent", "start")

	if success {
		t.Error("Expected failure for non-existent agent")
	}

	if message != "Agent not connected" {
		t.Errorf("Expected message 'Agent not connected', got '%s'", message)
	}
}

func TestSendCrowdSecServiceCommand_AllActions(t *testing.T) {
	actions := []string{"start", "stop", "restart", "enable", "disable"}

	for _, action := range actions {
		t.Run("action_"+action, func(t *testing.T) {
			gateway := createCrowdSecTestGateway()

			success, message := gateway.sendCrowdSecServiceCommand("test-agent", action)

			// Should fail because agent doesn't exist
			if success {
				t.Error("Expected failure for non-existent agent")
			}

			if len(message) == 0 {
				t.Error("Expected non-empty message")
			}

			if message != "Agent not connected" {
				t.Errorf("Expected 'Agent not connected', got '%s'", message)
			}
		})
	}
}

func TestSendCrowdSecServiceCommand_EmptyAction(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	success, message := gateway.sendCrowdSecServiceCommand("test-agent", "")

	if success {
		t.Error("Expected failure for empty action")
	}

	if len(message) == 0 {
		t.Error("Expected non-empty error message")
	}
}

// ============================================================================
// TEST: HTTP Handler Integration
// ============================================================================

func TestAllHandlers_MuxVariables(t *testing.T) {
	tests := []struct {
		name    string
		handler func(g *Gateway) http.HandlerFunc
	}{
		{"start", func(g *Gateway) http.HandlerFunc { return g.handleCrowdSecServiceStart }},
		{"stop", func(g *Gateway) http.HandlerFunc { return g.handleCrowdSecServiceStop }},
		{"restart", func(g *Gateway) http.HandlerFunc { return g.handleCrowdSecServiceRestart }},
		{"enable", func(g *Gateway) http.HandlerFunc { return g.handleCrowdSecServiceEnable }},
		{"disable", func(g *Gateway) http.HandlerFunc { return g.handleCrowdSecServiceDisable }},
	}

	for _, tt := range tests {
		t.Run(tt.name+"_handler", func(t *testing.T) {
			gateway := createCrowdSecTestGateway()

			req, _ := createHTTPRequest("POST", "/test", "test-agent-123", nil)
			rr := httptest.NewRecorder()

			handler := tt.handler(gateway)
			handler(rr, req)

			if rr.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %d", rr.Code)
			}

			var response map[string]interface{}
			if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
				t.Fatalf("Failed to decode response: %v", err)
			}

			if _, hasSuccess := response["success"]; !hasSuccess {
				t.Error("Response missing 'success' field")
			}

			if _, hasMessage := response["message"]; !hasMessage {
				t.Error("Response missing 'message' field")
			}
		})
	}
}

// ============================================================================
// TEST: Concurrent Access (Thread Safety)
// ============================================================================

func TestConcurrentServiceCommands(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	var wg sync.WaitGroup
	concurrentRequests := 50

	for i := 0; i < concurrentRequests; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			agentID := "agent-" + string(rune('0'+idx%10))
			actions := []string{"start", "stop", "restart", "enable", "disable"}
			action := actions[idx%len(actions)]

			success, message := gateway.sendCrowdSecServiceCommand(agentID, action)

			// All should fail because agents don't exist
			if success {
				t.Errorf("Unexpected success for non-existent agent %s", agentID)
			}

			if len(message) == 0 {
				t.Error("Expected non-empty message")
			}
		}(i)
	}

	wg.Wait()
}

// ============================================================================
// TEST: Error Handling and Edge Cases
// ============================================================================

func TestEdgeCases_EmptyAgentID(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	req, _ := createHTTPRequest("POST", "/test", "", nil)
	rr := httptest.NewRecorder()

	gateway.handleCrowdSecServiceStart(rr, req)

	var response map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&response)

	if success, ok := response["success"].(bool); ok && success {
		t.Error("Expected failure for empty agent ID")
	}
}

func TestEdgeCases_SpecialCharactersInAgentID(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	specialIDs := []string{"agent@123", "agent#456", "agent$789", "agent%abc"}

	for _, agentID := range specialIDs {
		t.Run("agent_id_"+agentID, func(t *testing.T) {
			success, _ := gateway.sendCrowdSecServiceCommand(agentID, "start")

			// Should handle gracefully (agent not found)
			if success {
				t.Error("Expected failure for non-existent special character agent ID")
			}
		})
	}
}

func TestEdgeCases_VeryLongAgentID(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	longID := string(make([]byte, 1000))
	for i := range longID {
		longID = string(append([]byte(longID[:i]), 'a'))
	}

	success, message := gateway.sendCrowdSecServiceCommand(longID[:1000], "start")

	if success {
		t.Error("Expected failure for non-existent long agent ID")
	}

	if len(message) == 0 {
		t.Error("Expected non-empty message")
	}
}

// ============================================================================
// TEST: Response Message Validation
// ============================================================================

func TestResponseMessages_Consistency(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	actions := []string{"start", "stop", "restart", "enable", "disable"}

	for _, action := range actions {
		t.Run("message_"+action, func(t *testing.T) {
			success, message := gateway.sendCrowdSecServiceCommand("test", action)

			if success {
				t.Error("Expected failure")
			}

			// Message should be consistent
			expectedMsg := "Agent not connected"
			if message != expectedMsg {
				t.Errorf("Expected message '%s', got '%s'", expectedMsg, message)
			}
		})
	}
}

// ============================================================================
// TEST: Gateway Initialization
// ============================================================================

func TestGatewayInitialization(t *testing.T) {
	gateway := createCrowdSecTestGateway()

	if gateway.agents == nil {
		t.Error("Expected agents map to be initialized")
	}

	if len(gateway.agents) != 0 {
		t.Errorf("Expected empty agents map, got %d entries", len(gateway.agents))
	}
}

// ============================================================================
// BENCHMARK TESTS
// ============================================================================

func BenchmarkSendCrowdSecServiceCommand(b *testing.B) {
	gateway := createCrowdSecTestGateway()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gateway.sendCrowdSecServiceCommand("benchmark-agent", "start")
	}
}

func BenchmarkHandleCrowdSecServiceStart(b *testing.B) {
	gateway := createCrowdSecTestGateway()

	req, _ := createHTTPRequest("POST", "/test", "bench-agent", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rr := httptest.NewRecorder()
		gateway.handleCrowdSecServiceStart(rr, req)
	}
}

func BenchmarkConcurrentCommands(b *testing.B) {
	gateway := createCrowdSecTestGateway()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			gateway.sendCrowdSecServiceCommand("parallel-agent", "start")
		}
	})
}

// ============================================================================
// TEST: Utility Functions
// ============================================================================

// Additional helper for error scenarios
var errTestWriteJSON = errors.New("test write error")

func TestUtilityFunctions(t *testing.T) {
	t.Run("createHTTPRequest_with_body", func(t *testing.T) {
		body := []byte(`{"test":"value"}`)
		req, err := createHTTPRequest("POST", "/test", "agent-123", body)

		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if req == nil {
			t.Fatal("Expected non-nil request")
		}

		vars := mux.Vars(req)
		if vars["agent_id"] != "agent-123" {
			t.Errorf("Expected agent_id 'agent-123', got '%s'", vars["agent_id"])
		}
	})

	t.Run("createHTTPRequest_without_body", func(t *testing.T) {
		req, err := createHTTPRequest("GET", "/test", "agent-456", nil)

		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if req == nil {
			t.Fatal("Expected non-nil request")
		}
	})
}
