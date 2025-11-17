package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockEndpointHistoryRepository is a mock implementation
type mockEndpointHistoryRepository struct {
	entries    []*entities.EndpointHistory
	totalCount int
	err        error
}

func (m *mockEndpointHistoryRepository) GetByInterface(
	ctx context.Context,
	interfaceID int,
	limit, offset int,
) ([]*entities.EndpointHistory, error) {
	if m.err != nil {
		return nil, m.err
	}
	end := offset + limit
	if end > len(m.entries) {
		end = len(m.entries)
	}
	if offset >= len(m.entries) {
		return []*entities.EndpointHistory{}, nil
	}
	return m.entries[offset:end], nil
}

func (m *mockEndpointHistoryRepository) CountByInterface(
	ctx context.Context,
	interfaceID int,
) (int, error) {
	if m.err != nil {
		return 0, m.err
	}
	return m.totalCount, nil
}

func (m *mockEndpointHistoryRepository) Create(
	ctx context.Context,
	history *entities.EndpointHistory,
) error {
	return m.err
}

func (m *mockEndpointHistoryRepository) GetByProvider(
	ctx context.Context,
	providerID uuid.UUID,
	limit, offset int,
) ([]*entities.EndpointHistory, error) {
	return nil, m.err
}

func (m *mockEndpointHistoryRepository) CountByProvider(
	ctx context.Context,
	providerID uuid.UUID,
) (int, error) {
	return 0, m.err
}

func (m *mockEndpointHistoryRepository) GetRecent(
	ctx context.Context,
	limit, offset int,
) ([]*entities.EndpointHistory, error) {
	return nil, m.err
}

func (m *mockEndpointHistoryRepository) GetCurrentActiveProvider(
	ctx context.Context,
	interfaceID int,
) (*entities.EndpointHistory, error) {
	return nil, m.err
}

// TestNewOverlayHistoryAPIHandler tests handler creation
func TestNewOverlayHistoryAPIHandler(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	handler := NewOverlayHistoryAPIHandler(db)
	assert.NotNil(t, handler)
	assert.NotNil(t, handler.historyRepo)
}

// TestHandleGetEndpointHistory_Success tests successful history retrieval
func TestHandleGetEndpointHistory_Success(t *testing.T) {
	providerID := uuid.New()
	now := time.Now()

	mockRepo := &mockEndpointHistoryRepository{
		entries: []*entities.EndpointHistory{
			{
				ID:          uuid.New(),
				InterfaceID: 1,
				ProviderID:  &providerID,
				EventType:   entities.EventActivated,
				TriggerType: entities.TriggerManual,
				Metadata:    map[string]interface{}{"test": "data"},
				CreatedAt:   now,
			},
		},
		totalCount: 1,
		err:        nil,
	}

	handler := &OverlayHistoryAPIHandler{
		historyRepo: mockRepo,
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/overlay/endpoint-history?interface_id=1&limit=10&offset=0",
		nil,
	)
	w := httptest.NewRecorder()

	handler.HandleGetEndpointHistory(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response EndpointHistoryResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	require.NoError(t, err)

	assert.Equal(t, 1, response.TotalCount)
	assert.Equal(t, 10, response.Limit)
	assert.Equal(t, 0, response.Offset)
	assert.Len(t, response.History, 1)
	assert.Equal(t, 1, response.History[0].InterfaceID)
}

// TestHandleGetEndpointHistory_MissingInterfaceID tests missing parameter
func TestHandleGetEndpointHistory_MissingInterfaceID(t *testing.T) {
	handler := &OverlayHistoryAPIHandler{
		historyRepo: &mockEndpointHistoryRepository{},
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/overlay/endpoint-history",
		nil,
	)
	w := httptest.NewRecorder()

	handler.HandleGetEndpointHistory(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestHandleGetEndpointHistory_InvalidInterfaceID tests invalid parameter
func TestHandleGetEndpointHistory_InvalidInterfaceID(t *testing.T) {
	handler := &OverlayHistoryAPIHandler{
		historyRepo: &mockEndpointHistoryRepository{},
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/overlay/endpoint-history?interface_id=invalid",
		nil,
	)
	w := httptest.NewRecorder()

	handler.HandleGetEndpointHistory(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestHandleGetEndpointHistory_WithPagination tests pagination
func TestHandleGetEndpointHistory_WithPagination(t *testing.T) {
	entries := make([]*entities.EndpointHistory, 25)
	for i := 0; i < 25; i++ {
		providerID := uuid.New()
		entries[i] = &entities.EndpointHistory{
			ID:          uuid.New(),
			InterfaceID: 1,
			ProviderID:  &providerID,
			EventType:   entities.EventActivated,
			TriggerType: entities.TriggerManual,
			Metadata:    map[string]interface{}{},
			CreatedAt:   time.Now(),
		}
	}

	mockRepo := &mockEndpointHistoryRepository{
		entries:    entries,
		totalCount: 25,
		err:        nil,
	}

	handler := &OverlayHistoryAPIHandler{
		historyRepo: mockRepo,
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/overlay/endpoint-history?interface_id=1&limit=10&offset=10",
		nil,
	)
	w := httptest.NewRecorder()

	handler.HandleGetEndpointHistory(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response EndpointHistoryResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	require.NoError(t, err)

	assert.Equal(t, 25, response.TotalCount)
	assert.Equal(t, 10, response.Limit)
	assert.Equal(t, 10, response.Offset)
	assert.Len(t, response.History, 10)
}

// TestParseInterfaceID tests interface ID parsing
func TestParseInterfaceID(t *testing.T) {
	handler := &OverlayHistoryAPIHandler{}

	tests := []struct {
		name      string
		url       string
		wantID    int
		wantError bool
	}{
		{
			name:      "valid_id",
			url:       "/test?interface_id=123",
			wantID:    123,
			wantError: false,
		},
		{
			name:      "missing_id",
			url:       "/test",
			wantID:    0,
			wantError: true,
		},
		{
			name:      "invalid_id",
			url:       "/test?interface_id=abc",
			wantID:    0,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			id, err := handler.parseInterfaceID(req)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantID, id)
			}
		})
	}
}

// TestParseIntParam tests integer parameter parsing
func TestParseIntParam(t *testing.T) {
	handler := &OverlayHistoryAPIHandler{}

	tests := []struct {
		name         string
		url          string
		paramName    string
		defaultValue int
		want         int
	}{
		{
			name:         "valid_param",
			url:          "/test?limit=100",
			paramName:    "limit",
			defaultValue: 50,
			want:         100,
		},
		{
			name:         "missing_param_uses_default",
			url:          "/test",
			paramName:    "limit",
			defaultValue: 50,
			want:         50,
		},
		{
			name:         "invalid_param_uses_default",
			url:          "/test?limit=invalid",
			paramName:    "limit",
			defaultValue: 50,
			want:         50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			result := handler.parseIntParam(req, tt.paramName, tt.defaultValue)
			assert.Equal(t, tt.want, result)
		})
	}
}

// TestConvertToHistoryEntries tests entity conversion
func TestConvertToHistoryEntries(t *testing.T) {
	providerID := uuid.New()
	historyID := uuid.New()
	now := time.Now()

	handler := &OverlayHistoryAPIHandler{}

	entries := []*entities.EndpointHistory{
		{
			ID:          historyID,
			InterfaceID: 1,
			ProviderID:  &providerID,
			EventType:   entities.EventActivated,
			TriggerType: entities.TriggerManual,
			Metadata:    map[string]interface{}{"key": "value"},
			CreatedAt:   now,
		},
	}

	result := handler.convertToHistoryEntries(entries)

	require.Len(t, result, 1)
	assert.Equal(t, historyID.String(), result[0].ID)
	assert.Equal(t, 1, result[0].InterfaceID)
	assert.Equal(t, providerID.String(), result[0].ProviderID)
	assert.Equal(t, string(entities.EventActivated), result[0].EventType)
	assert.Equal(t, string(entities.TriggerManual), result[0].TriggerType)
	assert.Equal(t, "value", result[0].Metadata["key"])
}

// TestHistoryRespondJSON tests JSON response helper
func TestHistoryRespondJSON(t *testing.T) {
	handler := &OverlayHistoryAPIHandler{}

	data := map[string]string{
		"test": "data",
	}

	w := httptest.NewRecorder()
	handler.respondJSON(w, data, http.StatusOK)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var result map[string]string
	err := json.NewDecoder(w.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "data", result["test"])
}
