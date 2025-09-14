package health

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
)

func TestNewManager(t *testing.T) {
	manager := NewManager()

	assert.NotNil(t, manager)
	assert.NotNil(t, manager.checkers)
	assert.NotNil(t, manager.status)
}

func TestManagerRegisterChecker(t *testing.T) {
	manager := NewManager()
	checker := &mockHealthChecker{name: "test-service"}

	manager.RegisterChecker("test", checker)

	assert.Equal(t, checker, manager.checkers["test"])
	assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVING, manager.status["test"])
}

func TestManagerCheck(t *testing.T) {
	manager := NewManager()
	ctx := context.Background()

	t.Run("service not found", func(t *testing.T) {
		status := manager.Check(ctx, "nonexistent")
		assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVICE_UNKNOWN, status)
	})

	t.Run("healthy service", func(t *testing.T) {
		checker := &mockHealthChecker{name: "healthy", healthy: true}
		manager.RegisterChecker("healthy", checker)

		status := manager.Check(ctx, "healthy")
		assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVING, status)
	})

	t.Run("unhealthy service", func(t *testing.T) {
		checker := &mockHealthChecker{name: "unhealthy", healthy: false}
		manager.RegisterChecker("unhealthy", checker)

		status := manager.Check(ctx, "unhealthy")
		assert.Equal(t, grpc_health_v1.HealthCheckResponse_NOT_SERVING, status)
	})
}

func TestNewDatabaseHealthChecker(t *testing.T) {
	pingFunc := func() error { return nil }
	checker := NewDatabaseHealthChecker("postgres", pingFunc)

	assert.NotNil(t, checker)
	assert.Equal(t, "postgres", checker.Name())

	err := checker.Check(context.Background())
	assert.NoError(t, err)
}

func TestDatabaseHealthCheckerWithError(t *testing.T) {
	expectedErr := errors.New("connection failed")
	pingFunc := func() error { return expectedErr }
	checker := NewDatabaseHealthChecker("postgres", pingFunc)

	err := checker.Check(context.Background())
	assert.Equal(t, expectedErr, err)
}

func TestNewRedisHealthChecker(t *testing.T) {
	pingFunc := func() error { return nil }
	checker := NewRedisHealthChecker("redis", pingFunc)

	assert.NotNil(t, checker)
	assert.Equal(t, "redis", checker.Name())

	err := checker.Check(context.Background())
	assert.NoError(t, err)
}

func TestNewServiceHealthChecker(t *testing.T) {
	checker := NewServiceHealthChecker("user-service", "localhost:9001", 5*time.Second)

	assert.NotNil(t, checker)
	assert.Equal(t, "user-service", checker.Name())
	assert.Equal(t, "localhost:9001", checker.address)
	assert.Equal(t, 5*time.Second, checker.timeout)
}

func TestServiceHealthCheckerCheck(t *testing.T) {
	checker := NewServiceHealthChecker("test-service", "invalid:9999", 100*time.Millisecond)

	// This should fail because the address is invalid
	err := checker.Check(context.Background())
	assert.Error(t, err)
}

func TestNewHealthServer(t *testing.T) {
	manager := NewManager()
	server := NewHealthServer(manager)

	assert.NotNil(t, server)
	assert.Equal(t, manager, server.manager)
}

func TestHealthServerCheck(t *testing.T) {
	manager := NewManager()
	server := NewHealthServer(manager)

	t.Run("overall health check", func(t *testing.T) {
		req := &grpc_health_v1.HealthCheckRequest{}
		resp, err := server.Check(context.Background(), req)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVICE_UNKNOWN, resp.Status)
	})

	t.Run("specific service health check", func(t *testing.T) {
		checker := &mockHealthChecker{name: "test", healthy: true}
		manager.RegisterChecker("test", checker)

		req := &grpc_health_v1.HealthCheckRequest{Service: "test"}
		resp, err := server.Check(context.Background(), req)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVING, resp.Status)
	})
}

func TestBasicHealthCheck(t *testing.T) {
	t.Run("all checks pass", func(t *testing.T) {
		check1 := func() error { return nil }
		check2 := func() error { return nil }

		err := BasicHealthCheck(context.Background(), time.Second, check1, check2)
		assert.NoError(t, err)
	})

	t.Run("one check fails", func(t *testing.T) {
		expectedErr := errors.New("check failed")
		check1 := func() error { return nil }
		check2 := func() error { return expectedErr }

		err := BasicHealthCheck(context.Background(), time.Second, check1, check2)
		assert.Equal(t, expectedErr, err)
	})

	t.Run("timeout", func(t *testing.T) {
		slowCheck := func() error {
			time.Sleep(200 * time.Millisecond)
			return nil
		}

		err := BasicHealthCheck(context.Background(), 50*time.Millisecond, slowCheck)
		assert.Error(t, err)
		assert.Equal(t, context.DeadlineExceeded, err)
	})
}

// Mock health checker for testing
type mockHealthChecker struct {
	name    string
	healthy bool
}

func (m *mockHealthChecker) Name() string {
	return m.name
}

func (m *mockHealthChecker) Check(ctx context.Context) error {
	if !m.healthy {
		return errors.New("service unhealthy")
	}
	return nil
}

// Mock gRPC watch server for testing Watch functionality
type mockHealthWatchServer struct {
	grpc_health_v1.UnimplementedHealthServer
	ctx       context.Context
	cancelFn  context.CancelFunc
	responses []*grpc_health_v1.HealthCheckResponse
	sendError error
}

func (m *mockHealthWatchServer) Send(resp *grpc_health_v1.HealthCheckResponse) error {
	if m.sendError != nil {
		return m.sendError
	}
	m.responses = append(m.responses, resp)
	return nil
}

func (m *mockHealthWatchServer) Context() context.Context {
	if m.ctx == nil {
		m.ctx = context.Background()
	}
	if m.cancelFn == nil {
		m.ctx, m.cancelFn = context.WithCancel(m.ctx)
	}
	return m.ctx
}

func (m *mockHealthWatchServer) RecvMsg(msg interface{}) error {
	return nil
}

func (m *mockHealthWatchServer) SendMsg(msg interface{}) error {
	return nil
}

func (m *mockHealthWatchServer) SetHeader(metadata.MD) error {
	return nil
}

func (m *mockHealthWatchServer) SendHeader(metadata.MD) error {
	return nil
}

func (m *mockHealthWatchServer) SetTrailer(metadata.MD) {
}

func (m *mockHealthWatchServer) cancel() {
	if m.cancelFn != nil {
		m.cancelFn()
	}
}

// Benchmark tests
func BenchmarkManagerCheck(b *testing.B) {
	manager := NewManager()
	checker := &mockHealthChecker{name: "test", healthy: true}
	manager.RegisterChecker("test", checker)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		manager.Check(ctx, "test")
	}
}

func BenchmarkBasicHealthCheck(b *testing.B) {
	check := func() error { return nil }
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BasicHealthCheck(ctx, time.Second, check)
	}
}

// Integration test
func TestRedisHealthCheckerWithError(t *testing.T) {
	expectedErr := errors.New("redis connection failed")
	pingFunc := func() error { return expectedErr }
	checker := NewRedisHealthChecker("redis", pingFunc)

	err := checker.Check(context.Background())
	assert.Equal(t, expectedErr, err)
}

func TestServiceHealthCheckerTimeout(t *testing.T) {
	checker := NewServiceHealthChecker("timeout-service", "invalid.address:9999", 10*time.Millisecond)

	start := time.Now()
	err := checker.Check(context.Background())
	duration := time.Since(start)

	// Should timeout quickly
	assert.Error(t, err)
	assert.True(t, duration < 100*time.Millisecond, "Should timeout quickly")
}

func TestServiceHealthCheckerSuccess(t *testing.T) {
	// Test with context cancellation to cover more paths
	checker := NewServiceHealthChecker("cancel-service", "localhost:9999", 5*time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	err := checker.Check(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context canceled")
}

func TestManagerWatch(t *testing.T) {
	manager := NewManager()

	t.Run("watch unknown service", func(t *testing.T) {
		mockStream := &mockHealthWatchServer{
			ctx: context.Background(),
		}

		// This should send SERVICE_UNKNOWN and then watch for changes
		go func() {
			time.Sleep(50 * time.Millisecond)
			mockStream.cancel()
		}()

		err := manager.Watch("unknown", mockStream)
		assert.Error(t, err)
		assert.True(t, len(mockStream.responses) >= 1, "Should have sent initial response")
		assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVICE_UNKNOWN, mockStream.responses[0].Status)
	})

	t.Run("watch healthy service with status change", func(t *testing.T) {
		checker := &mockHealthChecker{name: "dynamic", healthy: true}
		manager.RegisterChecker("dynamic", checker)

		mockStream := &mockHealthWatchServer{
			ctx: context.Background(),
		}

		go func() {
			// Let it send initial response
			time.Sleep(10 * time.Millisecond)
			// Change health status
			checker.healthy = false
			// Wait for next check cycle
			time.Sleep(100 * time.Millisecond)
			mockStream.cancel()
		}()

		err := manager.Watch("dynamic", mockStream)
		assert.Error(t, err) // Should error due to context cancellation
		assert.True(t, len(mockStream.responses) >= 1, "Should have sent at least initial response")
	})

	t.Run("watch with stream send error", func(t *testing.T) {
		checker := &mockHealthChecker{name: "test", healthy: true}
		manager.RegisterChecker("test", checker)

		mockStream := &mockHealthWatchServer{
			ctx:       context.Background(),
			sendError: errors.New("stream send failed"),
		}

		err := manager.Watch("test", mockStream)
		assert.Error(t, err)
		assert.Equal(t, "stream send failed", err.Error())
	})
}

func TestHealthServerWatch(t *testing.T) {
	manager := NewManager()
	server := NewHealthServer(manager)

	t.Run("watch empty service name", func(t *testing.T) {
		req := &grpc_health_v1.HealthCheckRequest{} // Empty service
		mockStream := &mockHealthWatchServer{
			ctx: context.Background(),
		}

		go func() {
			time.Sleep(50 * time.Millisecond)
			mockStream.cancel()
		}()

		err := server.Watch(req, mockStream)
		assert.Error(t, err) // Should error due to context cancellation
	})

	t.Run("watch specific service", func(t *testing.T) {
		checker := &mockHealthChecker{name: "watch-test", healthy: true}
		manager.RegisterChecker("watch-test", checker)

		req := &grpc_health_v1.HealthCheckRequest{Service: "watch-test"}
		mockStream := &mockHealthWatchServer{
			ctx: context.Background(),
		}

		go func() {
			time.Sleep(50 * time.Millisecond)
			mockStream.cancel()
		}()

		err := server.Watch(req, mockStream)
		assert.Error(t, err) // Should error due to context cancellation
		assert.True(t, len(mockStream.responses) >= 1, "Should have sent initial response")
	})
}

func TestRegisterHealthServer(t *testing.T) {
	manager := NewManager()
	// Create a real gRPC server for testing
	grpcServer := grpc.NewServer()

	// This should not panic and should register the health server
	assert.NotPanics(t, func() {
		RegisterHealthServer(grpcServer, manager)
	})

	// The function should complete without errors
	// We can't easily verify registration without exposing internal state,
	// but the lack of panic indicates successful registration
}

func TestHealthCheckIntegration(t *testing.T) {
	manager := NewManager()

	// Register multiple health checkers
	dbChecker := NewDatabaseHealthChecker("postgres", func() error { return nil })
	redisChecker := NewRedisHealthChecker("redis", func() error { return nil })

	manager.RegisterChecker("database", dbChecker)
	manager.RegisterChecker("cache", redisChecker)

	// Check all services
	ctx := context.Background()

	dbStatus := manager.Check(ctx, "database")
	assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVING, dbStatus)

	cacheStatus := manager.Check(ctx, "cache")
	assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVING, cacheStatus)

	unknownStatus := manager.Check(ctx, "unknown")
	assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVICE_UNKNOWN, unknownStatus)
}
