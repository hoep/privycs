package health

import (
	"context"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// HealthChecker interface for checking service health
type HealthChecker interface {
	Check(ctx context.Context) error
	Name() string
}

// Manager manages health checks for multiple services
type Manager struct {
	mu       sync.RWMutex
	checkers map[string]HealthChecker
	status   map[string]grpc_health_v1.HealthCheckResponse_ServingStatus
}

// NewManager creates a new health check manager
func NewManager() *Manager {
	return &Manager{
		checkers: make(map[string]HealthChecker),
		status:   make(map[string]grpc_health_v1.HealthCheckResponse_ServingStatus),
	}
}

// RegisterChecker registers a health checker for a service
func (m *Manager) RegisterChecker(service string, checker HealthChecker) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.checkers[service] = checker
	m.status[service] = grpc_health_v1.HealthCheckResponse_SERVING
}

// Check performs health check for a specific service
func (m *Manager) Check(ctx context.Context, service string) grpc_health_v1.HealthCheckResponse_ServingStatus {
	m.mu.RLock()
	checker, exists := m.checkers[service]
	if !exists {
		m.mu.RUnlock()
		return grpc_health_v1.HealthCheckResponse_SERVICE_UNKNOWN
	}

	m.mu.RUnlock()

	// Perform actual health check
	err := checker.Check(ctx)

	// Update status
	m.mu.Lock()
	if err != nil {
		m.status[service] = grpc_health_v1.HealthCheckResponse_NOT_SERVING
	} else {
		m.status[service] = grpc_health_v1.HealthCheckResponse_SERVING
	}
	newStatus := m.status[service]
	m.mu.Unlock()

	return newStatus
}

// Watch provides streaming health status updates
func (m *Manager) Watch(service string, stream grpc_health_v1.Health_WatchServer) error {
	// Send initial status
	status := m.Check(stream.Context(), service)
	if err := stream.Send(&grpc_health_v1.HealthCheckResponse{
		Status: status,
	}); err != nil {
		return err
	}

	// Watch for status changes (simplified implementation)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	lastStatus := status
	for {
		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		case <-ticker.C:
			currentStatus := m.Check(stream.Context(), service)
			if currentStatus != lastStatus {
				if err := stream.Send(&grpc_health_v1.HealthCheckResponse{
					Status: currentStatus,
				}); err != nil {
					return err
				}
				lastStatus = currentStatus
			}
		}
	}
}

// DatabaseHealthChecker checks database connectivity
type DatabaseHealthChecker struct {
	name string
	ping func() error
}

// NewDatabaseHealthChecker creates a database health checker
func NewDatabaseHealthChecker(name string, ping func() error) *DatabaseHealthChecker {
	return &DatabaseHealthChecker{
		name: name,
		ping: ping,
	}
}

func (c *DatabaseHealthChecker) Name() string {
	return c.name
}

func (c *DatabaseHealthChecker) Check(ctx context.Context) error {
	return c.ping()
}

// RedisHealthChecker checks Redis connectivity
type RedisHealthChecker struct {
	name string
	ping func() error
}

// NewRedisHealthChecker creates a Redis health checker
func NewRedisHealthChecker(name string, ping func() error) *RedisHealthChecker {
	return &RedisHealthChecker{
		name: name,
		ping: ping,
	}
}

func (c *RedisHealthChecker) Name() string {
	return c.name
}

func (c *RedisHealthChecker) Check(ctx context.Context) error {
	return c.ping()
}

// ServiceHealthChecker checks external service health
type ServiceHealthChecker struct {
	name    string
	address string
	timeout time.Duration
}

// NewServiceHealthChecker creates a service health checker
func NewServiceHealthChecker(name, address string, timeout time.Duration) *ServiceHealthChecker {
	return &ServiceHealthChecker{
		name:    name,
		address: address,
		timeout: timeout,
	}
}

func (c *ServiceHealthChecker) Name() string {
	return c.name
}

func (c *ServiceHealthChecker) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	// Create gRPC connection and check health
	conn, err := grpc.DialContext(ctx, c.address, grpc.WithInsecure())
	if err != nil {
		return err
	}
	defer conn.Close()

	client := grpc_health_v1.NewHealthClient(conn)
	_, err = client.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	return err
}

// HealthServer implements grpc_health_v1.HealthServer
type HealthServer struct {
	grpc_health_v1.UnimplementedHealthServer
	manager *Manager
}

// NewHealthServer creates a new health server
func NewHealthServer(manager *Manager) *HealthServer {
	return &HealthServer{
		manager: manager,
	}
}

// Check implements health check RPC
func (s *HealthServer) Check(ctx context.Context, req *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	service := req.GetService()
	if service == "" {
		service = "overall"
	}

	status := s.manager.Check(ctx, service)

	return &grpc_health_v1.HealthCheckResponse{
		Status: status,
	}, nil
}

// Watch implements health watch RPC
func (s *HealthServer) Watch(req *grpc_health_v1.HealthCheckRequest, stream grpc_health_v1.Health_WatchServer) error {
	service := req.GetService()
	if service == "" {
		service = "overall"
	}

	return s.manager.Watch(service, stream)
}

// RegisterHealthServer registers the health server with a gRPC server
func RegisterHealthServer(server *grpc.Server, manager *Manager) {
	healthServer := NewHealthServer(manager)
	grpc_health_v1.RegisterHealthServer(server, healthServer)
}

// BasicHealthCheck performs a basic health check with timeout
func BasicHealthCheck(ctx context.Context, timeout time.Duration, checks ...func() error) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		for _, check := range checks {
			if err := check(); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}
