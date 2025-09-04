package health

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/health/grpc_health_v1"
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
