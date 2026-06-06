package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestHandleGetRoleModeCombinations tests the GET /api/v1/interfaces/role-mode-combinations endpoint
func TestHandleGetRoleModeCombinations(t *testing.T) {
	// Setup
	gateway := &Gateway{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/role-mode-combinations", nil)
	w := httptest.NewRecorder()

	// Execute
	gateway.HandleGetRoleModeCombinations(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, float64(9), response["count"].(float64)) // All 9 Role×Mode combinations

	combinations, ok := response["combinations"].([]interface{})
	require.True(t, ok)
	assert.Len(t, combinations, 9)

	// Verify first combination has required fields
	firstCombo := combinations[0].(map[string]interface{})
	assert.Contains(t, firstCombo, "role")
	assert.Contains(t, firstCombo, "mode")
	assert.Contains(t, firstCombo, "display_name")
	assert.Contains(t, firstCombo, "description")
	assert.Contains(t, firstCombo, "requires_nat")
	assert.Contains(t, firstCombo, "requires_listen_port")
	assert.Contains(t, firstCombo, "requires_endpoints")
	assert.Contains(t, firstCombo, "use_case")
}

// TestHandleGetRoleModeCombinations_VerifyAll9Combinations verifies all 9 specific combinations
func TestHandleGetRoleModeCombinations_VerifyAll9Combinations(t *testing.T) {
	gateway := &Gateway{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/role-mode-combinations", nil)
	w := httptest.NewRecorder()

	gateway.HandleGetRoleModeCombinations(w, req)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	combinations, ok := response["combinations"].([]interface{})
	require.True(t, ok)

	// Expected combinations
	expectedCombinations := []struct {
		role        string
		mode        string
		requiresNAT bool
	}{
		{"server", "server", true},   // VPN Server with NAT
		{"server", "client", true},   // VPN Client with NAT
		{"server", "hybrid", true},   // Cascaded VPN with NAT
		{"routing", "server", false}, // Site Hub without NAT
		{"routing", "client", false}, // Site Spoke without NAT
		{"routing", "hybrid", false}, // Site Mesh (Router1) without NAT
		{"overlay", "server", false}, // Chain Entry without NAT
		{"overlay", "client", true},  // Chain Exit with NAT
		{"overlay", "hybrid", false}, // Chain Bridge without NAT
	}

	// Verify all expected combinations exist
	for _, expected := range expectedCombinations {
		found := false
		for _, combo := range combinations {
			c := combo.(map[string]interface{})
			if c["role"].(string) == expected.role && c["mode"].(string) == expected.mode {
				found = true
				assert.Equal(t, expected.requiresNAT, c["requires_nat"].(bool),
					"NAT requirement mismatch for %s+%s", expected.role, expected.mode)
				break
			}
		}
		assert.True(t, found, "Expected combination %s+%s not found", expected.role, expected.mode)
	}
}

// TestHandleDetectInterfaceMode tests the POST /api/v1/interfaces/detect-mode endpoint
func TestHandleDetectInterfaceMode(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	tests := []struct {
		name         string
		listenPort   int
		hasEndpoints bool
		expectedMode string
	}{
		{
			name:         "server mode - has listen port, no endpoints",
			listenPort:   51820,
			hasEndpoints: false,
			expectedMode: "server",
		},
		{
			name:         "client mode - no listen port, has endpoints",
			listenPort:   0,
			hasEndpoints: true,
			expectedMode: "client",
		},
		{
			name:         "hybrid mode - has listen port and endpoints",
			listenPort:   51820,
			hasEndpoints: true,
			expectedMode: "hybrid",
		},
		{
			// No listen port means the interface is not listening, so it is
			// classified as a client regardless of endpoints (see
			// entities.DetectInterfaceMode).
			name:         "client mode default - no port, no endpoints",
			listenPort:   0,
			hasEndpoints: false,
			expectedMode: "client",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gateway := &Gateway{}

			requestBody := map[string]interface{}{
				"listen_port":   tt.listenPort,
				"has_endpoints": tt.hasEndpoints,
			}
			body, err := json.Marshal(requestBody)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/detect-mode", bytes.NewReader(body))
			w := httptest.NewRecorder()

			gateway.HandleDetectInterfaceMode(w, req)

			assert.Equal(t, http.StatusOK, w.Code)

			var response DetectModeResponse
			err = json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			assert.True(t, response.Success)
			assert.Equal(t, tt.expectedMode, response.DetectedMode)
		})
	}
}

// TestHandleDetectInterfaceMode_InvalidJSON tests error handling for invalid JSON
func TestHandleDetectInterfaceMode_InvalidJSON(t *testing.T) {
	gateway := &Gateway{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/detect-mode", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	gateway.HandleDetectInterfaceMode(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// createTestGatewayWithMockDB creates a test gateway with mocked database
func createTestGatewayWithMockDB(t *testing.T) (*Gateway, *sql.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	// Create connection pool with mock DB
	connectionPool := &ConnectionPoolManager{
		currentDB: db,
	}

	dbManager := &DatabaseManager{
		connectionPool: connectionPool,
	}

	gateway := &Gateway{
		dbManager: dbManager,
	}

	return gateway, db, mock
}

// TestHandleDetectInterfaceModeByID tests the POST /api/v1/interfaces/{id}/detect-mode endpoint
func TestHandleDetectInterfaceModeByID(t *testing.T) {
	gateway, db, mock := createTestGatewayWithMockDB(t)
	defer db.Close()

	tests := []struct {
		name           string
		interfaceID    string
		listenPort     sql.NullInt64
		peerCount      int
		expectedMode   string
		expectNotFound bool
	}{
		{
			name:         "server mode - has listen port, no peers with endpoints",
			interfaceID:  "1",
			listenPort:   sql.NullInt64{Int64: 51820, Valid: true},
			peerCount:    0,
			expectedMode: "server",
		},
		{
			name:         "client mode - no listen port, has peers with endpoints",
			interfaceID:  "2",
			listenPort:   sql.NullInt64{Valid: false},
			peerCount:    2,
			expectedMode: "client",
		},
		{
			name:         "hybrid mode - has listen port and peers with endpoints",
			interfaceID:  "3",
			listenPort:   sql.NullInt64{Int64: 51821, Valid: true},
			peerCount:    1,
			expectedMode: "hybrid",
		},
		{
			name:           "interface not found",
			interfaceID:    "999",
			expectNotFound: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expectNotFound {
				// Expect interface query to return no rows
				mock.ExpectQuery("SELECT agent_id, interface_name, listen_port FROM wireguard_interfaces WHERE id =").
					WithArgs(tt.interfaceID).
					WillReturnError(sql.ErrNoRows)
			} else {
				// Mock interface query
				rows := sqlmock.NewRows([]string{"agent_id", "interface_name", "listen_port"}).
					AddRow("agent-1", "wg0", tt.listenPort)
				mock.ExpectQuery("SELECT agent_id, interface_name, listen_port FROM wireguard_interfaces WHERE id =").
					WithArgs(tt.interfaceID).
					WillReturnRows(rows)

				// Mock peer count query
				peerRows := sqlmock.NewRows([]string{"count"}).AddRow(tt.peerCount)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM wireguard_peers WHERE interface_id =").
					WithArgs(tt.interfaceID).
					WillReturnRows(peerRows)
			}

			// Create request
			req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/"+tt.interfaceID+"/detect-mode", nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.interfaceID})
			w := httptest.NewRecorder()

			// Execute
			gateway.HandleDetectInterfaceModeByID(w, req)

			// Assert
			if tt.expectNotFound {
				assert.Equal(t, http.StatusNotFound, w.Code)
			} else {
				assert.Equal(t, http.StatusOK, w.Code)

				var response DetectModeResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)

				assert.True(t, response.Success)
				assert.Equal(t, tt.expectedMode, response.DetectedMode)
			}

			// Verify all expectations were met
			err := mock.ExpectationsWereMet()
			assert.NoError(t, err)
		})
	}
}

// TestHandleBackfillRoleMode tests the POST /api/v1/interfaces/backfill-role-mode endpoint
func TestHandleBackfillRoleMode(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	gateway, db, mock := createTestGatewayWithMockDB(t)
	defer db.Close()

	// Mock query for interfaces without Role+Mode
	interfaceRows := sqlmock.NewRows([]string{"id", "interface_type", "listen_port"}).
		AddRow(1, "server", sql.NullInt64{Int64: 51820, Valid: true}).
		AddRow(2, "routing", sql.NullInt64{Valid: false}).
		AddRow(3, "client", sql.NullInt64{Int64: 51821, Valid: true})

	mock.ExpectQuery("SELECT id, interface_type, listen_port FROM wireguard_interfaces WHERE interface_role IS NULL OR interface_mode IS NULL").
		WillReturnRows(interfaceRows)

	// The handler processes each interface in a single pass:
	//   read existing role (skip if already an overlay role) -> count peers -> update.
	// Mocks must follow that interleaved order (ordered sqlmock). A NULL existing
	// role means "not yet set", so the backfill proceeds.

	// interface 1: type=server, port=51820, 0 peers -> role=server, mode=server
	mock.ExpectQuery("SELECT interface_role FROM wireguard_interfaces WHERE id =").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"interface_role"}).AddRow(nil))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM wireguard_peers WHERE interface_id =").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec("UPDATE wireguard_interfaces SET interface_role =").
		WithArgs("server", "server", 1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// interface 2: type=routing, no port, 2 peers -> role=routing, mode=client
	mock.ExpectQuery("SELECT interface_role FROM wireguard_interfaces WHERE id =").
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"interface_role"}).AddRow(nil))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM wireguard_peers WHERE interface_id =").
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	mock.ExpectExec("UPDATE wireguard_interfaces SET interface_role =").
		WithArgs("routing", "client", 2).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// interface 3: type=client, port=51821, 1 peer -> role=server, mode=hybrid
	mock.ExpectQuery("SELECT interface_role FROM wireguard_interfaces WHERE id =").
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"interface_role"}).AddRow(nil))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM wireguard_peers WHERE interface_id =").
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectExec("UPDATE wireguard_interfaces SET interface_role =").
		WithArgs("server", "hybrid", 3).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Create request
	req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/backfill-role-mode", nil)
	w := httptest.NewRecorder()

	// Execute
	gateway.HandleBackfillRoleMode(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, float64(3), response["updated_count"].(float64))
	assert.Equal(t, float64(0), response["error_count"].(float64))

	// Verify all expectations were met
	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestValidateRoleModeCombination tests the validation function
func TestValidateRoleModeCombination(t *testing.T) {
	tests := []struct {
		name          string
		role          string
		mode          string
		interfaceType string
		listenPort    int
		peers         []PeerCreateRequest
		expectError   bool
		errorContains string
	}{
		{
			name:        "valid server+server combination",
			role:        "server",
			mode:        "server",
			listenPort:  51820,
			peers:       []PeerCreateRequest{},
			expectError: false,
		},
		{
			name:        "valid routing+hybrid combination (Router1)",
			role:        "routing",
			mode:        "hybrid",
			listenPort:  51820,
			peers:       []PeerCreateRequest{{Endpoint: "10.0.0.1:51820"}},
			expectError: false,
		},
		{
			name:        "valid overlay+client combination",
			role:        "overlay",
			mode:        "client",
			listenPort:  0,
			peers:       []PeerCreateRequest{{Endpoint: "10.0.0.1:51820"}},
			expectError: false,
		},
		{
			name:          "invalid role",
			role:          "invalid",
			mode:          "server",
			interfaceType: "server",
			expectError:   true,
			errorContains: "invalid interface_role",
		},
		{
			name:          "invalid mode",
			role:          "server",
			mode:          "invalid",
			interfaceType: "server",
			expectError:   true,
			errorContains: "invalid interface_mode",
		},
		{
			name:          "only role provided without mode",
			role:          "server",
			mode:          "",
			interfaceType: "server",
			expectError:   true,
			errorContains: "both interface_role and interface_mode must be provided together",
		},
		{
			name:          "only mode provided without role",
			role:          "",
			mode:          "server",
			interfaceType: "server",
			expectError:   true,
			errorContains: "both interface_role and interface_mode must be provided together",
		},
		{
			name:          "legacy interface_type valid",
			role:          "",
			mode:          "",
			interfaceType: "server",
			expectError:   false,
		},
		{
			name:          "legacy interface_type invalid",
			role:          "",
			mode:          "",
			interfaceType: "invalid",
			expectError:   true,
			errorContains: "invalid interface_type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := InterfaceCreateRequest{
				InterfaceRole: tt.role,
				InterfaceMode: tt.mode,
				InterfaceType: tt.interfaceType,
				ListenPort:    tt.listenPort,
				Peers:         tt.peers,
			}

			statusCode, errMsg := validateRoleModeCombination(req)

			if tt.expectError {
				assert.NotEqual(t, 0, statusCode, "Expected error but got none")
				assert.Contains(t, errMsg, tt.errorContains)
			} else {
				assert.Equal(t, 0, statusCode, "Expected no error but got: %s", errMsg)
				assert.Empty(t, errMsg)
			}
		})
	}
}
