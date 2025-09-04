package client

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
)

func TestDefaultClientConfig(t *testing.T) {
	config := DefaultClientConfig()

	assert.Equal(t, 30*time.Second, config.Timeout)
	assert.Equal(t, 3, config.MaxRetries)
	assert.False(t, config.EnableTLS)
	assert.True(t, config.InsecureSkipTLS)
	assert.Equal(t, "privycs-grpc-client/1.0", config.UserAgent)
}

func TestNewClientManager(t *testing.T) {
	config := &ClientConfig{
		Address: "localhost:9090",
		Timeout: 10 * time.Second,
	}

	cm := NewClientManager(config)

	assert.NotNil(t, cm)
	assert.Equal(t, config, cm.config)
	assert.NotNil(t, cm.connections)
}

func TestNewClientManagerWithNilConfig(t *testing.T) {
	cm := NewClientManager(nil)

	assert.NotNil(t, cm)
	assert.NotNil(t, cm.config)
	assert.Equal(t, 30*time.Second, cm.config.Timeout)
}

func TestGenerateRequestID(t *testing.T) {
	id1 := generateRequestID()
	time.Sleep(1 * time.Millisecond)
	id2 := generateRequestID()

	assert.NotEmpty(t, id1)
	assert.NotEmpty(t, id2)
	assert.NotEqual(t, id1, id2)
	assert.Contains(t, id1, "req_")
}

func TestTimestampNow(t *testing.T) {
	ts := timestampNow()

	assert.NotNil(t, ts)
	assert.Greater(t, ts.Seconds, int64(0))
}

func TestConvertToStruct(t *testing.T) {
	testCases := []struct {
		name     string
		input    map[string]interface{}
		hasError bool
	}{
		{
			name: "valid data",
			input: map[string]interface{}{
				"string_val": "hello",
				"int_val":    42,
				"int64_val":  int64(100),
				"float_val":  3.14,
				"bool_val":   true,
				"null_val":   nil,
			},
			hasError: false,
		},
		{
			name: "unsupported type",
			input: map[string]interface{}{
				"complex_val": complex(1, 2),
			},
			hasError: true,
		},
		{
			name:     "empty map",
			input:    map[string]interface{}{},
			hasError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := convertToStruct(tc.input)

			if tc.hasError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, len(tc.input), len(result.Fields))
			}
		})
	}
}

func TestWithAuth(t *testing.T) {
	ctx := context.Background()
	token := "test-token"

	newCtx := withAuth(ctx, token)

	assert.NotEqual(t, ctx, newCtx)

	// Test with empty token
	emptyCtx := withAuth(ctx, "")
	assert.Equal(t, ctx, emptyCtx)
}

func TestWithUserID(t *testing.T) {
	ctx := context.Background()
	userID := "user123"

	newCtx := withUserID(ctx, userID)

	assert.NotEqual(t, ctx, newCtx)

	// Test with empty userID
	emptyCtx := withUserID(ctx, "")
	assert.Equal(t, ctx, emptyCtx)
}

// Mock gRPC server for testing
type mockUserServiceServer struct{}

func (s *mockUserServiceServer) Login(ctx context.Context, req interface{}) (interface{}, error) {
	return &struct{}{}, nil
}

func TestClientManagerClose(t *testing.T) {
	cm := NewClientManager(DefaultClientConfig())

	// Add a mock connection
	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "localhost:0", grpc.WithInsecure())
	if err != nil {
		t.Skip("Cannot create mock connection for testing")
	}

	cm.connections["test"] = conn

	err = cm.Close()
	assert.NoError(t, err)
	assert.Empty(t, cm.connections)
}

// Benchmark tests
func BenchmarkGenerateRequestID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = generateRequestID()
	}
}

func BenchmarkTimestampNow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = timestampNow()
	}
}

func BenchmarkConvertToStruct(b *testing.B) {
	data := map[string]interface{}{
		"string": "hello",
		"int":    42,
		"float":  3.14,
		"bool":   true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = convertToStruct(data)
	}
}
