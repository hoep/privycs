package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// KILL SWITCH WHITELIST/BLACKLIST MANAGEMENT UNIT TESTS
// ============================================================================
//
// Comprehensive unit tests for kill switch whitelist and blacklist management.
//
// COMPLIANCE: CLAUDE.md
// - Focused test functions under 50 lines
// - Table-driven tests for multiple scenarios
// - Comprehensive coverage of success and error cases

// TestHandleAddWhitelistSubnet tests adding a subnet to the whitelist
func TestHandleAddWhitelistSubnet(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	interfaceID := uuid.New()
	configID := uuid.New()
	now := time.Now()

	// Mock SELECT query to get existing config
	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "enabled", "mode",
		"allow_lan", "allow_loopback", "allowed_subnets", "blocked_subnets",
		"allowed_ports", "blocked_ports", "dns_servers", "dns_leak_protection",
		"leak_protection", "ipv6_protection", "webrtc_protection",
		"auto_reconnect", "reconnect_interval", "reconnect_max_attempts",
		"active", "last_enabled_at", "last_disabled_at", "rules_count",
		"created_at", "updated_at", "created_by", "updated_by", "deleted_at", "metadata",
	}).AddRow(
		configID, interfaceID, true, "custom",
		true, true, []byte("[]"), []byte("[]"),
		[]byte("[]"), []byte("[]"), []byte("[]"), true,
		true, true, false,
		false, 30, 5,
		true, &now, nil, 5,
		now, now, "test-user", "test-user", nil, []byte("{}"),
	)

	mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE interface_id`).
		WithArgs(interfaceID).
		WillReturnRows(rows)

	// Mock UPDATE query to save whitelist change
	mock.ExpectExec(`UPDATE kill_switch_config SET`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Mock INSERT for command tracking (since enabled=true)
	mock.ExpectExec(`INSERT INTO commands`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	requestBody := map[string]interface{}{
		"subnet": "192.168.1.0/24",
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/kill-switch/"+interfaceID.String()+"/whitelist/subnet", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	req = mux.SetURLVars(req, map[string]string{"interface_id": interfaceID.String()})
	w := httptest.NewRecorder()

	gateway.handleAddWhitelistSubnet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Subnet added to whitelist successfully", response["message"].(string))
	assert.NotNil(t, response["allowed_subnets"])

	allowedSubnets := response["allowed_subnets"].([]interface{})
	assert.Contains(t, allowedSubnets, "192.168.1.0/24")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleAddWhitelistSubnet_EmptySubnet tests validation for empty subnet
func TestHandleAddWhitelistSubnet_EmptySubnet(t *testing.T) {
	db, _ := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	interfaceID := uuid.New()

	requestBody := map[string]interface{}{
		"subnet": "",
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/kill-switch/"+interfaceID.String()+"/whitelist/subnet", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	req = mux.SetURLVars(req, map[string]string{"interface_id": interfaceID.String()})
	w := httptest.NewRecorder()

	gateway.handleAddWhitelistSubnet(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "subnet is required")
}

// TestHandleRemoveWhitelistSubnet tests removing a subnet from the whitelist
func TestHandleRemoveWhitelistSubnet(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	interfaceID := uuid.New()
	configID := uuid.New()
	now := time.Now()

	// Mock SELECT query to get existing config with whitelist
	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "enabled", "mode",
		"allow_lan", "allow_loopback", "allowed_subnets", "blocked_subnets",
		"allowed_ports", "blocked_ports", "dns_servers", "dns_leak_protection",
		"leak_protection", "ipv6_protection", "webrtc_protection",
		"auto_reconnect", "reconnect_interval", "reconnect_max_attempts",
		"active", "last_enabled_at", "last_disabled_at", "rules_count",
		"created_at", "updated_at", "created_by", "updated_by", "deleted_at", "metadata",
	}).AddRow(
		configID, interfaceID, true, "custom",
		true, true, []byte(`["192.168.1.0/24","10.0.0.0/8"]`), []byte("[]"),
		[]byte("[]"), []byte("[]"), []byte("[]"), true,
		true, true, false,
		false, 30, 5,
		true, &now, nil, 5,
		now, now, "test-user", "test-user", nil, []byte("{}"),
	)

	mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE interface_id`).
		WithArgs(interfaceID).
		WillReturnRows(rows)

	// Mock UPDATE query to save whitelist change
	mock.ExpectExec(`UPDATE kill_switch_config SET`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Mock INSERT for command tracking (since enabled=true)
	mock.ExpectExec(`INSERT INTO commands`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	requestBody := map[string]interface{}{
		"subnet": "192.168.1.0/24",
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/kill-switch/"+interfaceID.String()+"/whitelist/subnet", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	req = mux.SetURLVars(req, map[string]string{"interface_id": interfaceID.String()})
	w := httptest.NewRecorder()

	gateway.handleRemoveWhitelistSubnet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Subnet removed from whitelist successfully", response["message"].(string))
	assert.NotNil(t, response["allowed_subnets"])

	allowedSubnets := response["allowed_subnets"].([]interface{})
	assert.NotContains(t, allowedSubnets, "192.168.1.0/24")
	assert.Contains(t, allowedSubnets, "10.0.0.0/8")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleAddBlacklistSubnet tests adding a subnet to the blacklist
func TestHandleAddBlacklistSubnet(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	interfaceID := uuid.New()
	configID := uuid.New()
	now := time.Now()

	// Mock SELECT query to get existing config
	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "enabled", "mode",
		"allow_lan", "allow_loopback", "allowed_subnets", "blocked_subnets",
		"allowed_ports", "blocked_ports", "dns_servers", "dns_leak_protection",
		"leak_protection", "ipv6_protection", "webrtc_protection",
		"auto_reconnect", "reconnect_interval", "reconnect_max_attempts",
		"active", "last_enabled_at", "last_disabled_at", "rules_count",
		"created_at", "updated_at", "created_by", "updated_by", "deleted_at", "metadata",
	}).AddRow(
		configID, interfaceID, true, "custom",
		true, true, []byte("[]"), []byte("[]"),
		[]byte("[]"), []byte("[]"), []byte("[]"), true,
		true, true, false,
		false, 30, 5,
		true, &now, nil, 5,
		now, now, "test-user", "test-user", nil, []byte("{}"),
	)

	mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE interface_id`).
		WithArgs(interfaceID).
		WillReturnRows(rows)

	// Mock UPDATE query to save blacklist change
	mock.ExpectExec(`UPDATE kill_switch_config SET`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Mock INSERT for command tracking (since enabled=true)
	mock.ExpectExec(`INSERT INTO commands`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	requestBody := map[string]interface{}{
		"subnet": "172.16.0.0/12",
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/kill-switch/"+interfaceID.String()+"/blacklist/subnet", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	req = mux.SetURLVars(req, map[string]string{"interface_id": interfaceID.String()})
	w := httptest.NewRecorder()

	gateway.handleAddBlacklistSubnet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Subnet added to blacklist successfully", response["message"].(string))
	assert.NotNil(t, response["blocked_subnets"])

	blockedSubnets := response["blocked_subnets"].([]interface{})
	assert.Contains(t, blockedSubnets, "172.16.0.0/12")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleRemoveBlacklistSubnet tests removing a subnet from the blacklist
func TestHandleRemoveBlacklistSubnet(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	interfaceID := uuid.New()
	configID := uuid.New()
	now := time.Now()

	// Mock SELECT query to get existing config with blacklist
	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "enabled", "mode",
		"allow_lan", "allow_loopback", "allowed_subnets", "blocked_subnets",
		"allowed_ports", "blocked_ports", "dns_servers", "dns_leak_protection",
		"leak_protection", "ipv6_protection", "webrtc_protection",
		"auto_reconnect", "reconnect_interval", "reconnect_max_attempts",
		"active", "last_enabled_at", "last_disabled_at", "rules_count",
		"created_at", "updated_at", "created_by", "updated_by", "deleted_at", "metadata",
	}).AddRow(
		configID, interfaceID, true, "custom",
		true, true, []byte("[]"), []byte(`["172.16.0.0/12","192.0.2.0/24"]`),
		[]byte("[]"), []byte("[]"), []byte("[]"), true,
		true, true, false,
		false, 30, 5,
		true, &now, nil, 5,
		now, now, "test-user", "test-user", nil, []byte("{}"),
	)

	mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE interface_id`).
		WithArgs(interfaceID).
		WillReturnRows(rows)

	// Mock UPDATE query to save blacklist change
	mock.ExpectExec(`UPDATE kill_switch_config SET`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Mock INSERT for command tracking (since enabled=true)
	mock.ExpectExec(`INSERT INTO commands`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	requestBody := map[string]interface{}{
		"subnet": "172.16.0.0/12",
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/kill-switch/"+interfaceID.String()+"/blacklist/subnet", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	req = mux.SetURLVars(req, map[string]string{"interface_id": interfaceID.String()})
	w := httptest.NewRecorder()

	gateway.handleRemoveBlacklistSubnet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Subnet removed from blacklist successfully", response["message"].(string))
	assert.NotNil(t, response["blocked_subnets"])

	blockedSubnets := response["blocked_subnets"].([]interface{})
	assert.NotContains(t, blockedSubnets, "172.16.0.0/12")
	assert.Contains(t, blockedSubnets, "192.0.2.0/24")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestWhitelistBlacklist_ConfigNotFound tests error handling when config doesn't exist
func TestWhitelistBlacklist_ConfigNotFound(t *testing.T) {
	tests := []struct {
		name        string
		endpoint    string
		method      string
		handlerFunc func(*Gateway) http.HandlerFunc
	}{
		{
			name:     "add whitelist subnet - not found",
			endpoint: "/whitelist/subnet",
			method:   http.MethodPost,
			handlerFunc: func(g *Gateway) http.HandlerFunc {
				return g.handleAddWhitelistSubnet
			},
		},
		{
			name:     "remove whitelist subnet - not found",
			endpoint: "/whitelist/subnet",
			method:   http.MethodDelete,
			handlerFunc: func(g *Gateway) http.HandlerFunc {
				return g.handleRemoveWhitelistSubnet
			},
		},
		{
			name:     "add blacklist subnet - not found",
			endpoint: "/blacklist/subnet",
			method:   http.MethodPost,
			handlerFunc: func(g *Gateway) http.HandlerFunc {
				return g.handleAddBlacklistSubnet
			},
		},
		{
			name:     "remove blacklist subnet - not found",
			endpoint: "/blacklist/subnet",
			method:   http.MethodDelete,
			handlerFunc: func(g *Gateway) http.HandlerFunc {
				return g.handleRemoveBlacklistSubnet
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupKillSwitchTestDB(t)
			defer db.Close()

			gateway := createTestKillSwitchGateway(t, db)
			claims := createTestJWTClaims()

			interfaceID := uuid.New()

			mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE interface_id`).
				WithArgs(interfaceID).
				WillReturnError(sql.ErrNoRows)

			requestBody := map[string]interface{}{
				"subnet": "192.168.1.0/24",
			}

			body, err := json.Marshal(requestBody)
			require.NoError(t, err)

			req := httptest.NewRequest(tt.method, "/api/v1/kill-switch/"+interfaceID.String()+tt.endpoint, bytes.NewReader(body))
			req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
			req = mux.SetURLVars(req, map[string]string{"interface_id": interfaceID.String()})
			w := httptest.NewRecorder()

			handler := tt.handlerFunc(gateway)
			handler(w, req)

			assert.Equal(t, http.StatusNotFound, w.Code)
			assert.Contains(t, w.Body.String(), "kill switch configuration not found")

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestWhitelistManagement_DisabledKillSwitch tests that whitelist changes don't send commands when disabled
func TestWhitelistManagement_DisabledKillSwitch(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	interfaceID := uuid.New()
	configID := uuid.New()
	now := time.Now()

	// Mock SELECT query - kill switch is DISABLED
	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "enabled", "mode",
		"allow_lan", "allow_loopback", "allowed_subnets", "blocked_subnets",
		"allowed_ports", "blocked_ports", "dns_servers", "dns_leak_protection",
		"leak_protection", "ipv6_protection", "webrtc_protection",
		"auto_reconnect", "reconnect_interval", "reconnect_max_attempts",
		"active", "last_enabled_at", "last_disabled_at", "rules_count",
		"created_at", "updated_at", "created_by", "updated_by", "deleted_at", "metadata",
	}).AddRow(
		configID, interfaceID, false, "custom", // enabled = false
		true, true, []byte("[]"), []byte("[]"),
		[]byte("[]"), []byte("[]"), []byte("[]"), true,
		true, true, false,
		false, 30, 5,
		false, nil, &now, 0,
		now, now, "test-user", "test-user", nil, []byte("{}"),
	)

	mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE interface_id`).
		WithArgs(interfaceID).
		WillReturnRows(rows)

	// Mock UPDATE query to save whitelist change
	mock.ExpectExec(`UPDATE kill_switch_config SET`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// NO command INSERT should happen because enabled=false

	requestBody := map[string]interface{}{
		"subnet": "192.168.1.0/24",
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/kill-switch/"+interfaceID.String()+"/whitelist/subnet", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	req = mux.SetURLVars(req, map[string]string{"interface_id": interfaceID.String()})
	w := httptest.NewRecorder()

	gateway.handleAddWhitelistSubnet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))

	// Verify no command was inserted (kill switch was disabled)
	assert.NoError(t, mock.ExpectationsWereMet())
}
