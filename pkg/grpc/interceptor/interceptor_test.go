package interceptor

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestGetMetadataValue(t *testing.T) {
	md := metadata.New(map[string]string{
		"key1": "value1",
		"key2": "value2",
	})

	assert.Equal(t, "value1", getMetadataValue(md, "key1"))
	assert.Equal(t, "value2", getMetadataValue(md, "key2"))
	assert.Equal(t, "", getMetadataValue(md, "nonexistent"))
}

func TestIsPublicMethod(t *testing.T) {
	testCases := []struct {
		method   string
		expected bool
	}{
		{"/privycs.user.v1.UserService/Login", true},
		{"/privycs.user.v1.UserService/HealthCheck", true},
		{"/privycs.security.v1.SecurityService/HealthCheck", true},
		{"/privycs.worker.v1.WorkerService/HealthCheck", true},
		{"/privycs.user.v1.UserService/GetUser", false},
		{"/unknown.service/Method", false},
	}

	for _, tc := range testCases {
		t.Run(tc.method, func(t *testing.T) {
			assert.Equal(t, tc.expected, isPublicMethod(tc.method))
		})
	}
}

func TestValidateToken(t *testing.T) {
	testCases := []struct {
		name      string
		token     string
		expectErr bool
	}{
		{"empty token", "", true},
		{"short token", "abc", true},
		{"valid token", "valid_token_12345", false},
		{"bearer token", "Bearer valid_token_12345", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			userID, err := validateToken(tc.token)

			if tc.expectErr {
				assert.Error(t, err)
				assert.Empty(t, userID)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, userID)
			}
		})
	}
}

func TestIsRetryableError(t *testing.T) {
	testCases := []struct {
		name      string
		err       error
		retryable bool
	}{
		{"nil error", nil, false},
		{"non-grpc error", errors.New("regular error"), false},
		{"unavailable", status.Error(codes.Unavailable, "service unavailable"), true},
		{"deadline exceeded", status.Error(codes.DeadlineExceeded, "timeout"), true},
		{"resource exhausted", status.Error(codes.ResourceExhausted, "rate limited"), true},
		{"permission denied", status.Error(codes.PermissionDenied, "not allowed"), false},
		{"invalid argument", status.Error(codes.InvalidArgument, "bad request"), false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.retryable, isRetryableError(tc.err))
		})
	}
}

func TestLoggingInterceptor(t *testing.T) {
	interceptor := LoggingInterceptor()

	ctx := context.Background()
	req := &struct{}{}
	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Method",
	}

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return &struct{}{}, nil
	}

	resp, err := interceptor(ctx, req, info, handler)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestLoggingInterceptorWithError(t *testing.T) {
	interceptor := LoggingInterceptor()

	ctx := context.Background()
	req := &struct{}{}
	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Method",
	}

	expectedErr := errors.New("test error")
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return nil, expectedErr
	}

	resp, err := interceptor(ctx, req, info, handler)

	assert.Equal(t, expectedErr, err)
	assert.Nil(t, resp)
}

func TestAuthenticationInterceptor(t *testing.T) {
	interceptor := AuthenticationInterceptor()

	t.Run("public method", func(t *testing.T) {
		ctx := context.Background()
		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/privycs.user.v1.UserService/Login",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("protected method without auth", func(t *testing.T) {
		ctx := context.Background()
		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/privycs.user.v1.UserService/GetUser",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.Error(t, err)
		assert.Nil(t, resp)

		st, ok := status.FromError(err)
		assert.True(t, ok)
		assert.Equal(t, codes.Unauthenticated, st.Code())
	})

	t.Run("protected method with valid auth", func(t *testing.T) {
		md := metadata.New(map[string]string{
			"authorization": "Bearer valid_token_12345",
		})
		ctx := metadata.NewIncomingContext(context.Background(), md)

		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/privycs.user.v1.UserService/GetUser",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})
}

func TestRecoveryInterceptor(t *testing.T) {
	interceptor := RecoveryInterceptor()

	ctx := context.Background()
	req := &struct{}{}
	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Method",
	}

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		panic("test panic")
	}

	resp, err := interceptor(ctx, req, info, handler)

	assert.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
}

func TestTimeoutInterceptor(t *testing.T) {
	timeout := 100 * time.Millisecond
	interceptor := TimeoutInterceptor(timeout)

	t.Run("fast handler", func(t *testing.T) {
		ctx := context.Background()
		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/test.Service/Method",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("slow handler", func(t *testing.T) {
		ctx := context.Background()
		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/test.Service/Method",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			time.Sleep(200 * time.Millisecond)
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, context.DeadlineExceeded, err)
	})
}

func TestClientRetryInterceptor(t *testing.T) {
	maxRetries := 2
	interceptor := ClientRetryInterceptor(maxRetries)

	t.Run("successful call", func(t *testing.T) {
		callCount := 0
		invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			callCount++
			return nil
		}

		err := interceptor(context.Background(), "/test.Service/Method", nil, nil, nil, invoker)

		assert.NoError(t, err)
		assert.Equal(t, 1, callCount)
	})

	t.Run("retryable error", func(t *testing.T) {
		callCount := 0
		invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			callCount++
			return status.Error(codes.Unavailable, "service unavailable")
		}

		err := interceptor(context.Background(), "/test.Service/Method", nil, nil, nil, invoker)

		assert.Error(t, err)
		assert.Equal(t, maxRetries+1, callCount)

		st, ok := status.FromError(err)
		assert.True(t, ok)
		assert.Equal(t, codes.Unavailable, st.Code())
	})

	t.Run("non-retryable error", func(t *testing.T) {
		callCount := 0
		invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			callCount++
			return status.Error(codes.InvalidArgument, "bad request")
		}

		err := interceptor(context.Background(), "/test.Service/Method", nil, nil, nil, invoker)

		assert.Error(t, err)
		assert.Equal(t, 1, callCount)

		st, ok := status.FromError(err)
		assert.True(t, ok)
		assert.Equal(t, codes.InvalidArgument, st.Code())
	})
}

func TestDefaultServerInterceptors(t *testing.T) {
	timeout := 30 * time.Second
	interceptors := DefaultServerInterceptors(timeout)

	assert.Len(t, interceptors, 6)
	assert.NotNil(t, interceptors)
}

func TestDefaultClientInterceptors(t *testing.T) {
	maxRetries := 3
	interceptors := DefaultClientInterceptors(maxRetries)

	assert.Len(t, interceptors, 2)
	assert.NotNil(t, interceptors)
}

// Tests for getIntFromEnv function
func TestGetIntFromEnv(t *testing.T) {
	testCases := []struct {
		name       string
		envName    string
		envValue   string
		defaultVal int
		expected   int
		setEnv     bool
	}{
		{"environment variable not set", "TEST_INT_ENV", "", 42, 42, false},
		{"valid integer in environment", "TEST_INT_ENV", "100", 42, 100, true},
		{"invalid integer in environment", "TEST_INT_ENV", "invalid", 42, 42, true},
		{"zero value in environment", "TEST_INT_ENV", "0", 42, 0, true},
		{"negative value in environment", "TEST_INT_ENV", "-10", 42, -10, true},
		{"empty string in environment", "TEST_INT_ENV", "", 42, 42, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Clean up environment
			os.Unsetenv(tc.envName)

			if tc.setEnv && tc.envValue != "" {
				os.Setenv(tc.envName, tc.envValue)
				defer os.Unsetenv(tc.envName)
			} else if tc.setEnv {
				os.Setenv(tc.envName, "")
				defer os.Unsetenv(tc.envName)
			}

			result := getIntFromEnv(tc.envName, tc.defaultVal)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// Tests for RateLimitingInterceptor
func TestRateLimitingInterceptor(t *testing.T) {
	// Clean up any existing environment variables
	os.Unsetenv("GRPC_RATE_LIMIT")

	t.Run("successful request within rate limit", func(t *testing.T) {
		interceptor := RateLimitingInterceptor()

		md := metadata.New(map[string]string{
			"user-id":         "user123",
			"x-forwarded-for": "192.168.1.1",
		})
		ctx := metadata.NewIncomingContext(context.Background(), md)

		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/test.Service/Method",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("request with empty metadata gets unique identifier", func(t *testing.T) {
		interceptor := RateLimitingInterceptor()

		ctx := context.Background()
		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/test.Service/Method",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("rate limit exceeded", func(t *testing.T) {
		// Set low rate limit for testing
		os.Setenv("GRPC_RATE_LIMIT", "2")
		defer os.Unsetenv("GRPC_RATE_LIMIT")

		interceptor := RateLimitingInterceptor()

		md := metadata.New(map[string]string{
			"user-id":         "user123",
			"x-forwarded-for": "192.168.1.1",
		})
		ctx := metadata.NewIncomingContext(context.Background(), md)

		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/test.Service/Method",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		// First two requests should succeed
		resp, err := interceptor(ctx, req, info, handler)
		assert.NoError(t, err)
		assert.NotNil(t, resp)

		resp, err = interceptor(ctx, req, info, handler)
		assert.NoError(t, err)
		assert.NotNil(t, resp)

		// Third request should be rate limited
		resp, err = interceptor(ctx, req, info, handler)
		assert.Error(t, err)
		assert.Nil(t, resp)

		st, ok := status.FromError(err)
		assert.True(t, ok)
		assert.Equal(t, codes.ResourceExhausted, st.Code())
		assert.Contains(t, st.Message(), "rate limit exceeded")
	})

	t.Run("rate limit cleanup works", func(t *testing.T) {
		// Set custom rate limit
		os.Setenv("GRPC_RATE_LIMIT", "10")
		defer os.Unsetenv("GRPC_RATE_LIMIT")

		interceptor := RateLimitingInterceptor()

		md := metadata.New(map[string]string{
			"user-id":         "cleanup_test",
			"x-forwarded-for": "192.168.1.10",
		})
		ctx := metadata.NewIncomingContext(context.Background(), md)

		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/test.Service/Method",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		// Make several requests
		for i := 0; i < 5; i++ {
			resp, err := interceptor(ctx, req, info, handler)
			assert.NoError(t, err)
			assert.NotNil(t, resp)
		}
	})
}

// Tests for MetricsInterceptor
func TestMetricsInterceptor(t *testing.T) {
	interceptor := MetricsInterceptor()

	t.Run("successful request", func(t *testing.T) {
		ctx := context.Background()
		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/test.Service/Method",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("request with error", func(t *testing.T) {
		ctx := context.Background()
		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/test.Service/Method",
		}

		expectedErr := errors.New("test error")
		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return nil, expectedErr
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.Equal(t, expectedErr, err)
		assert.Nil(t, resp)
	})

	t.Run("request with grpc status error", func(t *testing.T) {
		ctx := context.Background()
		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/test.Service/Method",
		}

		expectedErr := status.Error(codes.InvalidArgument, "invalid input")
		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return nil, expectedErr
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.Equal(t, expectedErr, err)
		assert.Nil(t, resp)
	})

	t.Run("request with unknown error type", func(t *testing.T) {
		ctx := context.Background()
		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/test.Service/Method",
		}

		expectedErr := errors.New("non-grpc error")
		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return nil, expectedErr
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.Equal(t, expectedErr, err)
		assert.Nil(t, resp)
	})
}

// Tests for ClientLoggingInterceptor
func TestClientLoggingInterceptor(t *testing.T) {
	interceptor := ClientLoggingInterceptor()

	t.Run("successful client call", func(t *testing.T) {
		callCount := 0
		invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			callCount++
			return nil
		}

		err := interceptor(context.Background(), "/test.Service/Method", nil, nil, nil, invoker)

		assert.NoError(t, err)
		assert.Equal(t, 1, callCount)
	})

	t.Run("failed client call", func(t *testing.T) {
		callCount := 0
		expectedErr := errors.New("client error")
		invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			callCount++
			return expectedErr
		}

		err := interceptor(context.Background(), "/test.Service/Method", nil, nil, nil, invoker)

		assert.Equal(t, expectedErr, err)
		assert.Equal(t, 1, callCount)
	})

	t.Run("client call with grpc status error", func(t *testing.T) {
		callCount := 0
		expectedErr := status.Error(codes.Unavailable, "service unavailable")
		invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			callCount++
			return expectedErr
		}

		err := interceptor(context.Background(), "/test.Service/Method", nil, nil, nil, invoker)

		assert.Equal(t, expectedErr, err)
		assert.Equal(t, 1, callCount)
	})
}

// Additional tests for AuthenticationInterceptor edge cases
func TestAuthenticationInterceptorAdvanced(t *testing.T) {
	interceptor := AuthenticationInterceptor()

	t.Run("missing authorization header", func(t *testing.T) {
		md := metadata.New(map[string]string{
			"other-header": "value",
		})
		ctx := metadata.NewIncomingContext(context.Background(), md)

		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/privycs.user.v1.UserService/GetUser",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.Error(t, err)
		assert.Nil(t, resp)

		st, ok := status.FromError(err)
		assert.True(t, ok)
		assert.Equal(t, codes.Unauthenticated, st.Code())
		assert.Contains(t, st.Message(), "missing authorization header")
	})

	t.Run("empty authorization header", func(t *testing.T) {
		md := metadata.New(map[string]string{
			"authorization": "",
		})
		ctx := metadata.NewIncomingContext(context.Background(), md)

		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/privycs.user.v1.UserService/GetUser",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.Error(t, err)
		assert.Nil(t, resp)

		st, ok := status.FromError(err)
		assert.True(t, ok)
		assert.Equal(t, codes.Unauthenticated, st.Code())
		assert.Contains(t, st.Message(), "empty authorization token")
	})

	t.Run("invalid token", func(t *testing.T) {
		md := metadata.New(map[string]string{
			"authorization": "short", // This will be too short
		})
		ctx := metadata.NewIncomingContext(context.Background(), md)

		req := &struct{}{}
		info := &grpc.UnaryServerInfo{
			FullMethod: "/privycs.user.v1.UserService/GetUser",
		}

		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return &struct{}{}, nil
		}

		resp, err := interceptor(ctx, req, info, handler)

		assert.Error(t, err)
		assert.Nil(t, resp)

		st, ok := status.FromError(err)
		assert.True(t, ok)
		assert.Equal(t, codes.Unauthenticated, st.Code())
		assert.Contains(t, st.Message(), "invalid token")
	})
}

// Additional tests for validateToken edge cases
func TestValidateTokenAdvanced(t *testing.T) {
	t.Run("token with custom bearer prefix from environment", func(t *testing.T) {
		os.Setenv("BEARER_PREFIX", "Custom-Bearer ")
		defer os.Unsetenv("BEARER_PREFIX")

		userID, err := validateToken("Custom-Bearer valid_token_12345")
		assert.NoError(t, err)
		assert.NotEmpty(t, userID)
	})

	t.Run("token with default bearer prefix from environment", func(t *testing.T) {
		os.Setenv("DEFAULT_BEARER_PREFIX", "Default-Bearer ")
		defer os.Unsetenv("DEFAULT_BEARER_PREFIX")

		userID, err := validateToken("Default-Bearer valid_token_12345")
		assert.NoError(t, err)
		assert.NotEmpty(t, userID)
	})

	t.Run("token with custom minimum length", func(t *testing.T) {
		os.Setenv("MIN_TOKEN_LENGTH", "20")
		defer os.Unsetenv("MIN_TOKEN_LENGTH")

		userID, err := validateToken("short")
		assert.Error(t, err)
		assert.Empty(t, userID)
		assert.Contains(t, err.Error(), "token too short")
	})

	t.Run("token with custom user ID from environment", func(t *testing.T) {
		os.Setenv("MOCK_USER_ID", "test-user-123")
		defer os.Unsetenv("MOCK_USER_ID")

		userID, err := validateToken("valid_token_12345")
		assert.NoError(t, err)
		assert.Equal(t, "test-user-123", userID)
	})

	t.Run("token with custom user ID generation parameters", func(t *testing.T) {
		os.Setenv("USER_ID_MODULUS", "500")
		os.Setenv("USER_ID_PREFIX", "custom-prefix")
		defer os.Unsetenv("USER_ID_MODULUS")
		defer os.Unsetenv("USER_ID_PREFIX")

		userID, err := validateToken("valid_token_12345")
		assert.NoError(t, err)
		assert.NotEmpty(t, userID)
		assert.Contains(t, userID, "custom-prefix")
	})
}

// Benchmark tests
func BenchmarkValidateToken(b *testing.B) {
	token := "Bearer valid_token_12345"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = validateToken(token)
	}
}

func BenchmarkGetMetadataValue(b *testing.B) {
	md := metadata.New(map[string]string{
		"authorization": "Bearer token",
		"user-id":       "user123",
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = getMetadataValue(md, "authorization")
	}
}
