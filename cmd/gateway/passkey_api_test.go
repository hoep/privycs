package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRespondJSON(t *testing.T) {
	tests := []struct {
		name        string
		data        interface{}
		expectError bool
	}{
		{
			name: "valid JSON object",
			data: map[string]interface{}{
				"success": true,
				"message": "Operation successful",
			},
			expectError: false,
		},
		{
			name: "valid JSON array",
			data: []string{"item1", "item2", "item3"},
			expectError: false,
		},
		{
			name: "string value",
			data: "simple string",
			expectError: false,
		},
		{
			name: "nil value",
			data: nil,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &PasskeyAPI{}
			w := httptest.NewRecorder()

			api.respondJSON(w, tt.data)

			if !tt.expectError {
				assert.Equal(t, http.StatusOK, w.Code)

				if tt.data != nil {
					var result interface{}
					err := json.Unmarshal(w.Body.Bytes(), &result)
					assert.NoError(t, err)
				}
			}
		})
	}
}

func TestSendJSONError(t *testing.T) {
	tests := []struct {
		name       string
		message    string
		statusCode int
	}{
		{
			name:       "bad request error",
			message:    "Invalid input",
			statusCode: http.StatusBadRequest,
		},
		{
			name:       "unauthorized error",
			message:    "Authentication required",
			statusCode: http.StatusUnauthorized,
		},
		{
			name:       "not found error",
			message:    "Resource not found",
			statusCode: http.StatusNotFound,
		},
		{
			name:       "internal server error",
			message:    "Internal error occurred",
			statusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &PasskeyAPI{}
			w := httptest.NewRecorder()

			api.sendJSONError(w, tt.message, tt.statusCode)

			assert.Equal(t, tt.statusCode, w.Code)
			assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			assert.Equal(t, false, response["success"])
			assert.Equal(t, tt.message, response["message"])
		})
	}
}

func TestPasskeyGetClientIP(t *testing.T) {
	tests := []struct {
		name      string
		headers   map[string]string
		remoteAddr string
		expectIP  string
	}{
		{
			name: "X-Forwarded-For header present",
			headers: map[string]string{
				"X-Forwarded-For": "1.2.3.4, 5.6.7.8",
			},
			remoteAddr: "10.0.0.1:5000",
			expectIP:   "1.2.3.4, 5.6.7.8",
		},
		{
			name: "X-Real-IP header present",
			headers: map[string]string{
				"X-Real-IP": "9.10.11.12",
			},
			remoteAddr: "10.0.0.1:5000",
			expectIP:   "9.10.11.12",
		},
		{
			name: "X-Forwarded-For takes precedence",
			headers: map[string]string{
				"X-Forwarded-For": "1.2.3.4",
				"X-Real-IP":       "5.6.7.8",
			},
			remoteAddr: "10.0.0.1:5000",
			expectIP:   "1.2.3.4",
		},
		{
			name:       "fallback to RemoteAddr",
			headers:    map[string]string{},
			remoteAddr: "13.14.15.16:6000",
			expectIP:   "13.14.15.16:6000",
		},
		{
			name: "empty X-Forwarded-For falls back to X-Real-IP",
			headers: map[string]string{
				"X-Forwarded-For": "",
				"X-Real-IP":       "17.18.19.20",
			},
			remoteAddr: "10.0.0.1:5000",
			expectIP:   "17.18.19.20",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = tt.remoteAddr

			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}

			ip := getClientIP(req)
			assert.Equal(t, tt.expectIP, ip)
		})
	}
}

func TestBeginPasskeyRegistration(t *testing.T) {
	tests := []struct {
		name         string
		setupContext func(*http.Request) *http.Request
		setupService func() *PasskeyService
		expectStatus int
		expectError  bool
	}{
		{
			name: "missing user claims",
			setupContext: func(r *http.Request) *http.Request {
				return r
			},
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusUnauthorized,
			expectError:  true,
		},
		{
			name: "successful registration begin",
			setupContext: func(r *http.Request) *http.Request {
				claims := &JWTClaims{
					UserID: "user123",
					Email:  "user@example.com",
				}
				ctx := context.WithValue(r.Context(), "user_claims", claims)
				return r.WithContext(ctx)
			},
			setupService: func() *PasskeyService {
				webAuthn, _ := webauthn.New(&webauthn.Config{
					RPDisplayName: "Test App",
					RPID:          "localhost",
					RPOrigins:     []string{"http://localhost:8080"},
				})

				return &PasskeyService{
					webAuthn: webAuthn,
					gateway:  &Gateway{},
				}
			},
			expectStatus: http.StatusOK,
			expectError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &PasskeyAPI{
				passkeyService: tt.setupService(),
			}

			req := httptest.NewRequest("POST", "/api/v1/user/passkey/register/begin", nil)
			req = tt.setupContext(req)

			w := httptest.NewRecorder()
			api.BeginPasskeyRegistration(w, req)

			assert.Equal(t, tt.expectStatus, w.Code)

			if !tt.expectError && w.Code == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.True(t, response["success"].(bool))
				assert.NotEmpty(t, response["session_id"])
				assert.NotNil(t, response["options"])
			}
		})
	}
}

func TestFinishPasskeyRegistration(t *testing.T) {
	tests := []struct {
		name         string
		setupContext func(*http.Request) *http.Request
		requestBody  map[string]interface{}
		setupService func() *PasskeyService
		expectStatus int
		expectError  bool
	}{
		{
			name: "missing user claims",
			setupContext: func(r *http.Request) *http.Request {
				return r
			},
			requestBody: map[string]interface{}{
				"session_id": "session123",
				"name":       "My Passkey",
				"credential": map[string]interface{}{},
			},
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusUnauthorized,
			expectError:  true,
		},
		{
			name: "missing session_id",
			setupContext: func(r *http.Request) *http.Request {
				claims := &JWTClaims{
					UserID: "user123",
					Email:  "user@example.com",
				}
				ctx := context.WithValue(r.Context(), "user_claims", claims)
				return r.WithContext(ctx)
			},
			requestBody: map[string]interface{}{
				"name":       "My Passkey",
				"credential": map[string]interface{}{},
			},
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusBadRequest,
			expectError:  true,
		},
		{
			name: "missing name",
			setupContext: func(r *http.Request) *http.Request {
				claims := &JWTClaims{
					UserID: "user123",
					Email:  "user@example.com",
				}
				ctx := context.WithValue(r.Context(), "user_claims", claims)
				return r.WithContext(ctx)
			},
			requestBody: map[string]interface{}{
				"session_id": "session123",
				"credential": map[string]interface{}{},
			},
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusBadRequest,
			expectError:  true,
		},
		{
			name: "invalid JSON body",
			setupContext: func(r *http.Request) *http.Request {
				claims := &JWTClaims{
					UserID: "user123",
					Email:  "user@example.com",
				}
				ctx := context.WithValue(r.Context(), "user_claims", claims)
				return r.WithContext(ctx)
			},
			requestBody: nil,
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusBadRequest,
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &PasskeyAPI{
				passkeyService: tt.setupService(),
			}

			var body []byte
			if tt.requestBody != nil {
				body, _ = json.Marshal(tt.requestBody)
			} else {
				body = []byte("invalid json")
			}

			req := httptest.NewRequest("POST", "/api/v1/user/passkey/register/finish", bytes.NewReader(body))
			req = tt.setupContext(req)

			w := httptest.NewRecorder()
			api.FinishPasskeyRegistration(w, req)

			assert.Equal(t, tt.expectStatus, w.Code)
		})
	}
}

func TestBeginPasskeyLogin(t *testing.T) {
	tests := []struct {
		name         string
		requestBody  map[string]interface{}
		setupService func() *PasskeyService
		expectStatus int
		validateResp func(*testing.T, map[string]interface{})
	}{
		{
			name: "usernameless authentication",
			requestBody: map[string]interface{}{
				"usernameless": true,
			},
			setupService: func() *PasskeyService {
				webAuthn, _ := webauthn.New(&webauthn.Config{
					RPDisplayName: "Test App",
					RPID:          "localhost",
					RPOrigins:     []string{"http://localhost:8080"},
				})

				return &PasskeyService{
					webAuthn: webAuthn,
				}
			},
			expectStatus: http.StatusOK,
			validateResp: func(t *testing.T, resp map[string]interface{}) {
				assert.True(t, resp["success"].(bool))
				assert.True(t, resp["usernameless"].(bool))
				assert.NotEmpty(t, resp["session_id"])
				assert.NotNil(t, resp["options"])
			},
		},
		{
			name: "missing user identification",
			requestBody: map[string]interface{}{
				"usernameless": false,
			},
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusBadRequest,
		},
		{
			name: "invalid JSON body",
			requestBody: nil,
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &PasskeyAPI{
				passkeyService: tt.setupService(),
				gateway:        &Gateway{},
			}

			var body []byte
			if tt.requestBody != nil {
				body, _ = json.Marshal(tt.requestBody)
			} else {
				body = []byte("invalid json")
			}

			req := httptest.NewRequest("POST", "/api/v1/auth/passkey/login/begin", bytes.NewReader(body))
			w := httptest.NewRecorder()

			api.BeginPasskeyLogin(w, req)

			assert.Equal(t, tt.expectStatus, w.Code)

			if tt.expectStatus == http.StatusOK && tt.validateResp != nil {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				tt.validateResp(t, response)
			}
		})
	}
}

func TestFinishPasskeyLogin(t *testing.T) {
	tests := []struct {
		name         string
		requestBody  map[string]interface{}
		setupService func() *PasskeyService
		expectStatus int
		expectError  bool
	}{
		{
			name: "usernameless auth - session not found",
			requestBody: map[string]interface{}{
				"usernameless": true,
				"session_id":   "nonexistent-session",
				"credential": map[string]interface{}{
					"id": "cred-id-123",
				},
			},
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusUnauthorized,
			expectError:  true,
		},
		{
			name: "usernameless auth - invalid credential format",
			requestBody: map[string]interface{}{
				"usernameless": true,
				"session_id":   "session123",
				"credential":   "invalid-string",
			},
			setupService: func() *PasskeyService {
				usernamelessChallenges["session123"] = "challenge-data"
				return &PasskeyService{}
			},
			expectStatus: http.StatusBadRequest,
			expectError:  true,
		},
		{
			name: "traditional auth - missing user_id and email",
			requestBody: map[string]interface{}{
				"usernameless": false,
				"session_id":   "session456",
				"credential":   map[string]interface{}{},
			},
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusBadRequest,
			expectError:  true,
		},
		{
			name: "missing session_id",
			requestBody: map[string]interface{}{
				"user_id":    "user123",
				"credential": map[string]interface{}{},
			},
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusBadRequest,
			expectError:  true,
		},
		{
			name: "invalid JSON body",
			requestBody: nil,
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusBadRequest,
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &PasskeyAPI{
				passkeyService: tt.setupService(),
				gateway:        &Gateway{},
			}

			var body []byte
			if tt.requestBody != nil {
				body, _ = json.Marshal(tt.requestBody)
			} else {
				body = []byte("invalid json")
			}

			req := httptest.NewRequest("POST", "/api/v1/auth/passkey/login/finish", bytes.NewReader(body))
			w := httptest.NewRecorder()

			api.FinishPasskeyLogin(w, req)

			assert.Equal(t, tt.expectStatus, w.Code)

			if tt.expectError {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				if err == nil {
					assert.False(t, response["success"].(bool))
				}
			}
		})
	}
}

func TestListUserPasskeys(t *testing.T) {
	tests := []struct {
		name         string
		setupContext func(*http.Request) *http.Request
		setupService func() *PasskeyService
		expectStatus int
		expectError  bool
	}{
		{
			name: "missing user claims",
			setupContext: func(r *http.Request) *http.Request {
				return r
			},
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusUnauthorized,
			expectError:  true,
		},
		{
			name: "successful passkey list retrieval",
			setupContext: func(r *http.Request) *http.Request {
				claims := &JWTClaims{
					UserID: "user123",
					Email:  "user@example.com",
				}
				ctx := context.WithValue(r.Context(), "user_claims", claims)
				return r.WithContext(ctx)
			},
			setupService: func() *PasskeyService {
				mock := &MockPasskeyService{
					passkeys: []*PasskeyCredential{
						{
							ID:           "pk1",
							UserID:       "user123",
							CredentialID: "cred1",
							Name:         "My Device",
							CreatedAt:    time.Now(),
						},
					},
				}
				_ = mock // unused
				return &PasskeyService{
					webAuthn: nil,
					gateway:  &Gateway{},
				}
			},
			expectStatus: http.StatusOK,
			expectError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &PasskeyAPI{
				passkeyService: tt.setupService(),
			}

			req := httptest.NewRequest("GET", "/api/v1/user/passkey/list", nil)
			req = tt.setupContext(req)

			w := httptest.NewRecorder()
			api.ListUserPasskeys(w, req)

			assert.Equal(t, tt.expectStatus, w.Code)

			if !tt.expectError && w.Code == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.True(t, response["success"].(bool))
				assert.NotNil(t, response["passkeys"])
			}
		})
	}
}

func TestDeletePasskey(t *testing.T) {
	tests := []struct {
		name         string
		setupContext func(*http.Request) *http.Request
		passkeyID    string
		setupService func() *PasskeyService
		expectStatus int
		expectError  bool
	}{
		{
			name: "missing user claims",
			setupContext: func(r *http.Request) *http.Request {
				return r
			},
			passkeyID: "pk1",
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusUnauthorized,
			expectError:  true,
		},
		{
			name: "missing passkey ID",
			setupContext: func(r *http.Request) *http.Request {
				claims := &JWTClaims{
					UserID: "user123",
					Email:  "user@example.com",
				}
				ctx := context.WithValue(r.Context(), "user_claims", claims)
				return r.WithContext(ctx)
			},
			passkeyID: "",
			setupService: func() *PasskeyService {
				return &PasskeyService{}
			},
			expectStatus: http.StatusBadRequest,
			expectError:  true,
		},
		{
			name: "successful passkey deletion",
			setupContext: func(r *http.Request) *http.Request {
				claims := &JWTClaims{
					UserID: "user123",
					Email:  "user@example.com",
				}
				ctx := context.WithValue(r.Context(), "user_claims", claims)
				return r.WithContext(ctx)
			},
			passkeyID: "pk1",
			setupService: func() *PasskeyService {
				return &PasskeyService{
					webAuthn: nil,
					gateway:  &Gateway{},
				}
			},
			expectStatus: http.StatusOK,
			expectError:  false,
		},
		{
			name: "passkey not found",
			setupContext: func(r *http.Request) *http.Request {
				claims := &JWTClaims{
					UserID: "user123",
					Email:  "user@example.com",
				}
				ctx := context.WithValue(r.Context(), "user_claims", claims)
				return r.WithContext(ctx)
			},
			passkeyID: "nonexistent",
			setupService: func() *PasskeyService {
				return &PasskeyService{
					webAuthn: nil,
					gateway:  &Gateway{},
				}
			},
			expectStatus: http.StatusNotFound,
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &PasskeyAPI{
				passkeyService: tt.setupService(),
			}

			req := httptest.NewRequest("DELETE", "/api/v1/user/passkey/"+tt.passkeyID+"/delete", nil)
			req = tt.setupContext(req)

			if tt.passkeyID != "" {
				req = mux.SetURLVars(req, map[string]string{"id": tt.passkeyID})
			}

			w := httptest.NewRecorder()
			api.DeletePasskey(w, req)

			assert.Equal(t, tt.expectStatus, w.Code)

			if !tt.expectError && w.Code == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.True(t, response["success"].(bool))
			}
		})
	}
}

func TestRegisterPasskeyEndpoints(t *testing.T) {
	router := mux.NewRouter()
	authMiddleware := &AuthMiddleware{}

	gateway := &Gateway{}
	passkeyService := &PasskeyService{}
	api := NewPasskeyAPI(gateway, passkeyService)

	api.RegisterPasskeyEndpoints(router, authMiddleware)

	tests := []struct {
		path   string
		method string
	}{
		{"/api/v1/user/passkey/register/begin", "POST"},
		{"/api/v1/user/passkey/register/finish", "POST"},
		{"/api/v1/auth/passkey/login/begin", "POST"},
		{"/api/v1/auth/passkey/login/finish", "POST"},
		{"/api/v1/user/passkey/list", "GET"},
		{"/api/v1/user/passkey/test-id/delete", "DELETE"},
	}

	for _, tt := range tests {
		t.Run(tt.path+" "+tt.method, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)

			var match mux.RouteMatch
			matches := router.Match(req, &match)
			assert.True(t, matches, "Route %s %s should be registered", tt.method, tt.path)
		})
	}
}

func TestGeneratePasskeySessionTest(t *testing.T) {
	tests := []struct {
		name       string
		length     int
	}{
		{
			name:      "32 byte session",
			length:    32,
		},
		{
			name:      "16 byte session",
			length:    16,
		},
		{
			name:      "64 byte session",
			length:    64,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessionID := generatePasskeySession(tt.length)
			assert.NotEmpty(t, sessionID)

			sessionID2 := generatePasskeySession(tt.length)
			assert.NotEqual(t, sessionID, sessionID2, "sessions should be unique")
		})
	}
}

func TestUsernamelessChallengeStorage(t *testing.T) {
	usernamelessChallenges = make(map[string]string)

	sessionID := "test-session-123"
	challenge := "challenge-data-456"

	usernamelessChallenges[sessionID] = challenge

	stored, exists := usernamelessChallenges[sessionID]
	assert.True(t, exists)
	assert.Equal(t, challenge, stored)

	delete(usernamelessChallenges, sessionID)
	_, exists = usernamelessChallenges[sessionID]
	assert.False(t, exists)
}

func TestPasskeyAPIConstructor(t *testing.T) {
	gateway := &Gateway{}
	passkeyService := &PasskeyService{}

	api := NewPasskeyAPI(gateway, passkeyService)

	require.NotNil(t, api)
	assert.Equal(t, gateway, api.gateway)
	assert.Equal(t, passkeyService, api.passkeyService)
}

func TestPasskeyCredentialMarshaling(t *testing.T) {
	now := time.Now()
	lastUsed := now.Add(-24 * time.Hour)

	credential := &PasskeyCredential{
		ID:           "pk-123",
		UserID:       "user-456",
		CredentialID: "cred-789",
		PublicKey:    []byte{1, 2, 3, 4, 5},
		Name:         "My Device",
		AAGUID:       "aaguid-abc",
		SignCount:    42,
		CreatedAt:    now,
		LastUsed:     &lastUsed,
	}

	jsonData, err := json.Marshal(credential)
	require.NoError(t, err)

	var unmarshaled PasskeyCredential
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, credential.ID, unmarshaled.ID)
	assert.Equal(t, credential.UserID, unmarshaled.UserID)
	assert.Equal(t, credential.CredentialID, unmarshaled.CredentialID)
	assert.Equal(t, credential.Name, unmarshaled.Name)
	assert.Equal(t, credential.SignCount, unmarshaled.SignCount)
}

func TestWebAuthnUserImplementation(t *testing.T) {
	user := WebAuthnUser{
		ID:          "user-123",
		Name:        "john@example.com",
		DisplayName: "John Doe",
		Credentials: []webauthn.Credential{},
	}

	assert.Equal(t, []byte("user-123"), user.WebAuthnID())
	assert.Equal(t, "john@example.com", user.WebAuthnName())
	assert.Equal(t, "John Doe", user.WebAuthnDisplayName())
	assert.Equal(t, "", user.WebAuthnIcon())
	assert.Equal(t, 0, len(user.WebAuthnCredentials()))
}

func TestParseIPAddress(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{
			name:   "IPv4 address",
			input:  "192.168.1.1",
			expect: "192.168.1.1",
		},
		{
			name:   "IPv4 with port",
			input:  "192.168.1.1:8080",
			expect: "192.168.1.1",
		},
		{
			name:   "IPv6 address",
			input:  "2001:db8::1",
			expect: "2001:db8::1",
		},
		{
			name:   "IPv6 with port",
			input:  "[2001:db8::1]:8080",
			expect: "2001:db8::1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseIPAddressTest(tt.input)
			assert.Equal(t, tt.expect, result)
		})
	}
}

type MockPasskeyService struct {
	passkeys      []*PasskeyCredential
	deleteSuccess bool
	deleteError   string
}

func (m *MockPasskeyService) ListUserPasskeys(userID string) ([]*PasskeyCredential, error) {
	return m.passkeys, nil
}

func (m *MockPasskeyService) DeletePasskey(userID, passkeyID string) error {
	if m.deleteError != "" {
		return &PasskeyError{Message: m.deleteError}
	}
	if !m.deleteSuccess {
		return &PasskeyError{Message: "delete failed"}
	}
	return nil
}

func (m *MockPasskeyService) BeginRegistration(userID string) (*protocol.CredentialCreation, string, error) {
	return nil, "", nil
}

func (m *MockPasskeyService) FinishRegistration(userID, sessionID, name string, r *http.Request) error {
	return nil
}

func (m *MockPasskeyService) BeginLogin(userID string) (*protocol.CredentialAssertion, string, error) {
	return nil, "", nil
}

func (m *MockPasskeyService) FinishLogin(userID, sessionID string, r *http.Request) error {
	return nil
}

func (m *MockPasskeyService) GetUserByCredentialID(credentialID string) (*User, error) {
	return nil, &PasskeyError{Message: "not implemented"}
}

type PasskeyError struct {
	Message string
}

func (e *PasskeyError) Error() string {
	return e.Message
}

func parseIPAddressTest(addr string) string {
	if strings.Contains(addr, "[") {
		end := strings.Index(addr, "]")
		if end > 0 {
			return addr[1:end]
		}
	}

	if strings.Contains(addr, ":") {
		parts := strings.Split(addr, ":")
		if len(parts) == 2 {
			return parts[0]
		}
		return addr
	}

	return addr
}

