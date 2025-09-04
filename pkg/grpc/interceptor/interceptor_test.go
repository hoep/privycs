package interceptor

import (
	"context"
	"errors"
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
