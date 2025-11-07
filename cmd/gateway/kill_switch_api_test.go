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
// KILL SWITCH API UNIT TESTS
// ============================================================================
//
// Comprehensive unit tests for kill switch API endpoints with database mocking.
//
// COMPLIANCE: CLAUDE.md
// - All test functions focused and under 50 lines where possible
// - Table-driven tests for multiple scenarios
// - Comprehensive coverage of success and error cases

// setupKillSwitchTestDB creates a mock database for kill switch tests
func setupKillSwitchTestDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	return db, mock
}

// createTestKillSwitchGateway creates a test gateway instance
func createTestKillSwitchGateway(t *testing.T, db *sql.DB) *Gateway {
	// Create connection pool manager for test
	poolManager := &ConnectionPoolManager{currentDB: db}

	dbManager := &DatabaseManager{
		connectionPool: poolManager,
	}

	tracker := NewCommandTracker(db)
	t.Cleanup(func() {
		tracker.Stop()
	})

	return &Gateway{
		dbManager:      dbManager,
		config:         &GatewayConfig{JWTSecret: "test-secret-key"},
		commandTracker: tracker,
	}
}

// createTestJWTClaims creates test JWT claims for admin user
func createTestJWTClaims() *JWTClaims {
	return &JWTClaims{
		UserID:    "test-user-id",
		Email:     "admin@test.com",
		Role:      "admin",
		SessionID: "test-session-id",
	}
}

// TestHandleCreateKillSwitch tests creating a kill switch configuration
func TestHandleCreateKillSwitch(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	interfaceID := uuid.New()

	// Mock INSERT query
	mock.ExpectExec(`INSERT INTO kill_switch_config`).
		WithArgs(
			sqlmock.AnyArg(), // id
			interfaceID,      // interface_id
			false,            // enabled
			"strict",         // mode
			true,             // allow_lan
			true,             // allow_loopback
			sqlmock.AnyArg(), // allowed_subnets
			sqlmock.AnyArg(), // blocked_subnets
			sqlmock.AnyArg(), // allowed_ports
			sqlmock.AnyArg(), // blocked_ports
			sqlmock.AnyArg(), // dns_servers
			true,             // dns_leak_protection
			true,             // leak_protection
			true,             // ipv6_protection
			false,            // webrtc_protection
			false,            // auto_reconnect
			30,               // reconnect_interval
			5,                // reconnect_max_attempts
			false,            // active
			0,                // rules_count
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
			claims.UserID,    // created_by
			claims.UserID,    // updated_by
			sqlmock.AnyArg(), // metadata
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	requestBody := map[string]interface{}{
		"interface_id":           interfaceID.String(),
		"mode":                   "strict",
		"allow_lan":              true,
		"allow_loopback":         true,
		"allowed_subnets":        []string{},
		"blocked_subnets":        []string{},
		"allowed_ports":          []int{},
		"blocked_ports":          []int{},
		"dns_servers":            []string{},
		"dns_leak_protection":    true,
		"leak_protection":        true,
		"ipv6_protection":        true,
		"webrtc_protection":      false,
		"auto_reconnect":         false,
		"reconnect_interval":     30,
		"reconnect_max_attempts": 5,
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/kill-switch", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	w := httptest.NewRecorder()

	gateway.handleCreateKillSwitch(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Kill switch configuration created successfully", response["message"].(string))
	assert.NotNil(t, response["config"])

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleCreateKillSwitch_InvalidInterfaceID tests error handling for invalid interface ID
func TestHandleCreateKillSwitch_InvalidInterfaceID(t *testing.T) {
	db, _ := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	requestBody := map[string]interface{}{
		"interface_id": "invalid-uuid",
		"mode":         "strict",
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/kill-switch", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	w := httptest.NewRecorder()

	gateway.handleCreateKillSwitch(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "invalid interface_id format")
}

// TestHandleCreateKillSwitch_InvalidMode tests validation for invalid kill switch mode
func TestHandleCreateKillSwitch_InvalidMode(t *testing.T) {
	db, _ := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	interfaceID := uuid.New()

	requestBody := map[string]interface{}{
		"interface_id":           interfaceID.String(),
		"mode":                   "invalid-mode",
		"allow_lan":              true,
		"allow_loopback":         true,
		"reconnect_interval":     30,
		"reconnect_max_attempts": 5,
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/kill-switch", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	w := httptest.NewRecorder()

	gateway.handleCreateKillSwitch(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "validation failed")
}

// TestHandleGetKillSwitch tests retrieving kill switch configuration
func TestHandleGetKillSwitch(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)

	interfaceID := 1 // INTEGER, not UUID
	configID := uuid.New()
	now := time.Now()

	// Mock SELECT query
	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "enabled", "mode",
		"allow_lan", "allow_loopback", "allowed_subnets", "blocked_subnets",
		"allowed_ports", "blocked_ports", "dns_servers", "dns_leak_protection",
		"leak_protection", "ipv6_protection", "webrtc_protection",
		"auto_reconnect", "reconnect_interval", "reconnect_max_attempts",
		"active", "last_enabled_at", "last_disabled_at", "rules_count",
		"created_at", "updated_at", "created_by", "updated_by", "deleted_at", "metadata",
	}).AddRow(
		configID, interfaceID, true, "strict",
		true, true, []byte("[]"), []byte("[]"),
		[]byte("[]"), []byte("[]"), []byte("[]"), true,
		true, true, false,
		false, 30, 5,
		true, &now, nil, 0,
		now, now, "test-user", "test-user", nil, []byte("{}"),
	)

	mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE interface_id`).
		WithArgs(interfaceID).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/kill-switch/interface/1", nil)
	req = mux.SetURLVars(req, map[string]string{"interface_id": "1"})
	w := httptest.NewRecorder()

	gateway.handleGetKillSwitchByInterface(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.NotNil(t, response["config"])

	config := response["config"].(map[string]interface{})
	assert.Equal(t, configID.String(), config["id"].(string))
	assert.Equal(t, float64(interfaceID), config["interface_id"].(float64))
	assert.True(t, config["enabled"].(bool))
	assert.Equal(t, "strict", config["mode"].(string))

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleGetKillSwitch_NotFound tests 200 OK with null config when configuration not found
func TestHandleGetKillSwitch_NotFound(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)

	interfaceID := 999 // INTEGER, not UUID

	mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE interface_id`).
		WithArgs(interfaceID).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/kill-switch/interface/999", nil)
	req = mux.SetURLVars(req, map[string]string{"interface_id": "999"})
	w := httptest.NewRecorder()

	gateway.handleGetKillSwitchByInterface(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Nil(t, response["config"])
	assert.Contains(t, response["message"].(string), "No kill switch configuration found")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleListKillSwitch tests listing all kill switch configurations
func TestHandleListKillSwitch(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)

	interfaceID1 := uuid.New()
	interfaceID2 := uuid.New()
	configID1 := uuid.New()
	configID2 := uuid.New()
	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "enabled", "mode",
		"allow_lan", "allow_loopback", "allowed_subnets", "blocked_subnets",
		"allowed_ports", "blocked_ports", "dns_servers", "dns_leak_protection",
		"leak_protection", "ipv6_protection", "webrtc_protection",
		"auto_reconnect", "reconnect_interval", "reconnect_max_attempts",
		"active", "last_enabled_at", "last_disabled_at", "rules_count",
		"created_at", "updated_at", "created_by", "updated_by", "deleted_at", "metadata",
	}).
		AddRow(
			configID1, interfaceID1, true, "strict",
			true, true, []byte("[]"), []byte("[]"),
			[]byte("[]"), []byte("[]"), []byte("[]"), true,
			true, true, false,
			false, 30, 5,
			true, &now, nil, 5,
			now, now, "test-user", "test-user", nil, []byte("{}"),
		).
		AddRow(
			configID2, interfaceID2, false, "relaxed",
			true, true, []byte("[]"), []byte("[]"),
			[]byte("[]"), []byte("[]"), []byte("[]"), true,
			true, true, false,
			false, 30, 5,
			false, nil, &now, 0,
			now, now, "test-user", "test-user", nil, []byte("{}"),
		)

	mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE deleted_at IS NULL ORDER BY created_at DESC`).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/kill-switch", nil)
	w := httptest.NewRecorder()

	gateway.handleListKillSwitch(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, float64(2), response["count"].(float64))

	configs := response["configs"].([]interface{})
	assert.Len(t, configs, 2)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleEnableKillSwitch tests enabling kill switch
func TestHandleEnableKillSwitch(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	interfaceID := 1 // INTEGER
	configID := uuid.New()
	now := time.Now()

	// Mock SELECT query by config ID
	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "enabled", "mode",
		"allow_lan", "allow_loopback", "allowed_subnets", "blocked_subnets",
		"allowed_ports", "blocked_ports", "dns_servers", "dns_leak_protection",
		"leak_protection", "ipv6_protection", "webrtc_protection",
		"auto_reconnect", "reconnect_interval", "reconnect_max_attempts",
		"active", "last_enabled_at", "last_disabled_at", "rules_count",
		"created_at", "updated_at", "created_by", "updated_by", "deleted_at", "metadata",
	}).AddRow(
		configID, interfaceID, false, "strict",
		true, true, []byte("[]"), []byte("[]"),
		[]byte("[]"), []byte("[]"), []byte("[]"), true,
		true, true, false,
		false, 30, 5,
		false, nil, nil, 0,
		now, now, "test-user", "test-user", nil, []byte("{}"),
	)

	mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE id`).
		WithArgs(configID.String()).
		WillReturnRows(rows)

	// Mock UPDATE query for enable
	mock.ExpectExec(`UPDATE kill_switch_config SET`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Mock INSERT for command tracking
	mock.ExpectExec(`INSERT INTO commands`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/kill-switch/"+configID.String()+"/enable", nil)
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	req = mux.SetURLVars(req, map[string]string{"id": configID.String()})
	w := httptest.NewRecorder()

	gateway.handleEnableKillSwitch(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Kill switch enabled successfully", response["message"].(string))

	config := response["config"].(map[string]interface{})
	assert.True(t, config["enabled"].(bool))
	assert.True(t, config["active"].(bool))

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleDisableKillSwitch tests disabling kill switch
func TestHandleDisableKillSwitch(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	interfaceID := 1 // INTEGER
	configID := uuid.New()
	now := time.Now()

	// Mock SELECT query by config ID
	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "enabled", "mode",
		"allow_lan", "allow_loopback", "allowed_subnets", "blocked_subnets",
		"allowed_ports", "blocked_ports", "dns_servers", "dns_leak_protection",
		"leak_protection", "ipv6_protection", "webrtc_protection",
		"auto_reconnect", "reconnect_interval", "reconnect_max_attempts",
		"active", "last_enabled_at", "last_disabled_at", "rules_count",
		"created_at", "updated_at", "created_by", "updated_by", "deleted_at", "metadata",
	}).AddRow(
		configID, interfaceID, true, "strict",
		true, true, []byte("[]"), []byte("[]"),
		[]byte("[]"), []byte("[]"), []byte("[]"), true,
		true, true, false,
		false, 30, 5,
		true, &now, nil, 5,
		now, now, "test-user", "test-user", nil, []byte("{}"),
	)

	mock.ExpectQuery(`SELECT .+ FROM kill_switch_config WHERE id`).
		WithArgs(configID.String()).
		WillReturnRows(rows)

	// Mock UPDATE query for disable
	mock.ExpectExec(`UPDATE kill_switch_config SET`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Mock INSERT for command tracking
	mock.ExpectExec(`INSERT INTO commands`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/kill-switch/"+configID.String()+"/disable", nil)
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	req = mux.SetURLVars(req, map[string]string{"id": configID.String()})
	w := httptest.NewRecorder()

	gateway.handleDisableKillSwitch(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Kill switch disabled successfully", response["message"].(string))

	config := response["config"].(map[string]interface{})
	assert.False(t, config["enabled"].(bool))
	assert.False(t, config["active"].(bool))

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleDeleteKillSwitch tests soft-deleting kill switch configuration
func TestHandleDeleteKillSwitch(t *testing.T) {
	db, mock := setupKillSwitchTestDB(t)
	defer db.Close()

	gateway := createTestKillSwitchGateway(t, db)
	claims := createTestJWTClaims()

	configID := uuid.New()

	// Mock UPDATE query for soft delete
	mock.ExpectExec(`UPDATE kill_switch_config SET deleted_at`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), claims.UserID, configID.String()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/kill-switch/"+configID.String(), nil)
	req = req.WithContext(context.WithValue(req.Context(), "user_claims", claims))
	req = mux.SetURLVars(req, map[string]string{"id": configID.String()})
	w := httptest.NewRecorder()

	gateway.handleDeleteKillSwitch(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Kill switch configuration deleted successfully", response["message"].(string))

	assert.NoError(t, mock.ExpectationsWereMet())
}
