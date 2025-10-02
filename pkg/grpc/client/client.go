package client

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonpb "github.com/hoep/privycs/pkg/proto/common/v1"
	securitypb "github.com/hoep/privycs/pkg/proto/security/v1"
	userpb "github.com/hoep/privycs/pkg/proto/user/v1"
	workerpb "github.com/hoep/privycs/pkg/proto/worker/v1"
)

// ClientConfig holds configuration for gRPC clients
type ClientConfig struct {
	Address          string
	Timeout          time.Duration
	MaxRetries       int
	EnableTLS        bool
	InsecureSkipTLS  bool
	CertFile         string
	KeyFile          string
	CAFile           string
	KeepAliveTime    time.Duration
	KeepAliveTimeout time.Duration
	MaxMessageSize   int
	UserAgent        string
}

// DefaultClientConfig returns default client configuration
func DefaultClientConfig() *ClientConfig {
	return &ClientConfig{
		Timeout:          30 * time.Second,
		MaxRetries:       3,
		EnableTLS:        false,
		InsecureSkipTLS:  true,
		KeepAliveTime:    30 * time.Second,
		KeepAliveTimeout: 5 * time.Second,
		MaxMessageSize:   4 * 1024 * 1024, // 4MB
		UserAgent:        "privycs-grpc-client/1.0",
	}
}

// ClientManager manages gRPC client connections
type ClientManager struct {
	connections map[string]*grpc.ClientConn
	config      *ClientConfig
}

// NewClientManager creates a new client manager
func NewClientManager(config *ClientConfig) *ClientManager {
	if config == nil {
		config = DefaultClientConfig()
	}

	return &ClientManager{
		connections: make(map[string]*grpc.ClientConn),
		config:      config,
	}
}

// getConnection creates or reuses a gRPC connection
func (cm *ClientManager) getConnection(ctx context.Context, address string) (*grpc.ClientConn, error) {
	// Check if connection exists and is healthy
	if conn, exists := cm.connections[address]; exists {
		if conn.GetState().String() != "SHUTDOWN" {
			return conn, nil
		}
		// Clean up dead connection
		delete(cm.connections, address)
	}

	// Create dial options
	var opts []grpc.DialOption

	// Setup credentials
	if cm.config.EnableTLS {
		var creds credentials.TransportCredentials
		if cm.config.InsecureSkipTLS {
			// WARNING: InsecureSkipVerify disables certificate validation
			// Only use for development/testing environments
			creds = credentials.NewTLS(&tls.Config{
				InsecureSkipVerify: true, // #nosec G402 - Controlled by config for dev environments
				MinVersion:         tls.VersionTLS13,
			})
		} else if cm.config.CertFile != "" && cm.config.KeyFile != "" {
			cert, err := tls.LoadX509KeyPair(cm.config.CertFile, cm.config.KeyFile)
			if err != nil {
				return nil, fmt.Errorf("failed to load TLS certificates: %w", err)
			}
			creds = credentials.NewTLS(&tls.Config{
				Certificates: []tls.Certificate{cert},
				MinVersion:   tls.VersionTLS13,
				CipherSuites: []uint16{
					tls.TLS_AES_256_GCM_SHA384,
					tls.TLS_AES_128_GCM_SHA256,
					tls.TLS_CHACHA20_POLY1305_SHA256,
				},
			})
		} else {
			creds = credentials.NewTLS(&tls.Config{
				MinVersion: tls.VersionTLS13,
				CipherSuites: []uint16{
					tls.TLS_AES_256_GCM_SHA384,
					tls.TLS_AES_128_GCM_SHA256,
					tls.TLS_CHACHA20_POLY1305_SHA256,
				},
			})
		}
		opts = append(opts, grpc.WithTransportCredentials(creds))
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	// Keep alive parameters
	opts = append(opts, grpc.WithKeepaliveParams(keepalive.ClientParameters{
		Time:                cm.config.KeepAliveTime,
		Timeout:             cm.config.KeepAliveTimeout,
		PermitWithoutStream: true,
	}))

	// Message size limits
	opts = append(opts,
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(cm.config.MaxMessageSize),
			grpc.MaxCallSendMsgSize(cm.config.MaxMessageSize),
		),
	)

	// User agent
	opts = append(opts, grpc.WithUserAgent(cm.config.UserAgent))

	// Create connection with timeout
	ctx, cancel := context.WithTimeout(ctx, cm.config.Timeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, address, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", address, err)
	}

	// Store connection for reuse
	cm.connections[address] = conn

	return conn, nil
}

// UserServiceClient represents a user service client
type UserServiceClient struct {
	client userpb.UserServiceClient
	cm     *ClientManager
}

// NewUserServiceClient creates a new user service client
func (cm *ClientManager) NewUserServiceClient(ctx context.Context, address string) (*UserServiceClient, error) {
	conn, err := cm.getConnection(ctx, address)
	if err != nil {
		return nil, err
	}

	return &UserServiceClient{
		client: userpb.NewUserServiceClient(conn),
		cm:     cm,
	}, nil
}

// Login performs user login
func (c *UserServiceClient) Login(ctx context.Context, email, password, deviceID string) (*userpb.LoginResponse, error) {
	req := &userpb.LoginRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: generateRequestID(),
			Timestamp: timestampNow(),
		},
		Email:    email,
		Password: password,
		DeviceId: deviceID,
	}

	return c.client.Login(ctx, req)
}

// GetUser retrieves user information
func (c *UserServiceClient) GetUser(ctx context.Context, userID string) (*userpb.GetUserResponse, error) {
	req := &userpb.GetUserRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: generateRequestID(),
			UserId:    userID,
			Timestamp: timestampNow(),
		},
		UserId: userID,
	}

	return c.client.GetUser(ctx, req)
}

// ValidateToken validates an access token
func (c *UserServiceClient) ValidateToken(ctx context.Context, token string) (*userpb.ValidateTokenResponse, error) {
	req := &userpb.ValidateTokenRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: generateRequestID(),
			Timestamp: timestampNow(),
		},
		Token: token,
	}

	return c.client.ValidateToken(ctx, req)
}

// SecurityServiceClient represents a security service client
type SecurityServiceClient struct {
	client securitypb.SecurityServiceClient
	cm     *ClientManager
}

// NewSecurityServiceClient creates a new security service client
func (cm *ClientManager) NewSecurityServiceClient(ctx context.Context, address string) (*SecurityServiceClient, error) {
	conn, err := cm.getConnection(ctx, address)
	if err != nil {
		return nil, err
	}

	return &SecurityServiceClient{
		client: securitypb.NewSecurityServiceClient(conn),
		cm:     cm,
	}, nil
}

// CreatePolicy creates a new security policy
func (c *SecurityServiceClient) CreatePolicy(ctx context.Context, policy *securitypb.SecurityPolicy) (*securitypb.CreatePolicyResponse, error) {
	req := &securitypb.CreatePolicyRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: generateRequestID(),
			Timestamp: timestampNow(),
		},
		Policy: policy,
	}

	return c.client.CreatePolicy(ctx, req)
}

// GetPolicy retrieves a security policy
func (c *SecurityServiceClient) GetPolicy(ctx context.Context, policyID string) (*securitypb.GetPolicyResponse, error) {
	req := &securitypb.GetPolicyRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: generateRequestID(),
			Timestamp: timestampNow(),
		},
		PolicyId: policyID,
	}

	return c.client.GetPolicy(ctx, req)
}

// CheckAccess checks access permissions
func (c *SecurityServiceClient) CheckAccess(ctx context.Context, principal *securitypb.Principal, resource *securitypb.Resource, permission string) (*securitypb.CheckAccessResponse, error) {
	req := &securitypb.CheckAccessRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: generateRequestID(),
			Timestamp: timestampNow(),
		},
		Principal:  principal,
		Resource:   resource,
		Permission: permission,
	}

	return c.client.CheckAccess(ctx, req)
}

// WorkerServiceClient represents a worker service client
type WorkerServiceClient struct {
	client workerpb.WorkerServiceClient
	cm     *ClientManager
}

// NewWorkerServiceClient creates a new worker service client
func (cm *ClientManager) NewWorkerServiceClient(ctx context.Context, address string) (*WorkerServiceClient, error) {
	conn, err := cm.getConnection(ctx, address)
	if err != nil {
		return nil, err
	}

	return &WorkerServiceClient{
		client: workerpb.NewWorkerServiceClient(conn),
		cm:     cm,
	}, nil
}

// CreateJob creates a new job
func (c *WorkerServiceClient) CreateJob(ctx context.Context, jobType string, payload map[string]interface{}, queueName string) (*workerpb.CreateJobResponse, error) {
	// Convert payload to protobuf Struct
	structPayload, err := convertToStruct(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to convert payload: %w", err)
	}

	req := &workerpb.CreateJobRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: generateRequestID(),
			Timestamp: timestampNow(),
		},
		Type:      jobType,
		Payload:   structPayload,
		QueueName: queueName,
		Priority:  workerpb.JobPriority_JOB_PRIORITY_NORMAL,
	}

	return c.client.CreateJob(ctx, req)
}

// GetJob retrieves job information
func (c *WorkerServiceClient) GetJob(ctx context.Context, jobID string) (*workerpb.GetJobResponse, error) {
	req := &workerpb.GetJobRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: generateRequestID(),
			Timestamp: timestampNow(),
		},
		JobId: jobID,
	}

	return c.client.GetJob(ctx, req)
}

// CreateQueue creates a new job queue
func (c *WorkerServiceClient) CreateQueue(ctx context.Context, queue *workerpb.Queue) (*workerpb.CreateQueueResponse, error) {
	req := &workerpb.CreateQueueRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: generateRequestID(),
			Timestamp: timestampNow(),
		},
		Queue: queue,
	}

	return c.client.CreateQueue(ctx, req)
}

// HealthCheck performs health check on all services
func (cm *ClientManager) HealthCheck(ctx context.Context, serviceAddress, serviceName string) (*commonpb.HealthCheckResponse, error) {
	conn, err := cm.getConnection(ctx, serviceAddress)
	if err != nil {
		return nil, err
	}

	// Create health check client based on service type
	req := &commonpb.HealthCheckRequest{
		Service: serviceName,
	}

	// Try different service clients for health check
	switch serviceName {
	case "user":
		client := userpb.NewUserServiceClient(conn)
		return client.HealthCheck(ctx, req)
	case "security":
		client := securitypb.NewSecurityServiceClient(conn)
		return client.HealthCheck(ctx, req)
	case "worker":
		client := workerpb.NewWorkerServiceClient(conn)
		return client.HealthCheck(ctx, req)
	default:
		return nil, fmt.Errorf("unknown service: %s", serviceName)
	}
}

// Close closes all connections
func (cm *ClientManager) Close() error {
	var lastErr error
	for address, conn := range cm.connections {
		if err := conn.Close(); err != nil {
			lastErr = err
		}
		delete(cm.connections, address)
	}
	return lastErr
}

// withAuth adds authentication metadata to context
func withAuth(ctx context.Context, token string) context.Context {
	if token == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}

// withUserID adds user ID metadata to context
func withUserID(ctx context.Context, userID string) context.Context {
	if userID == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "user-id", userID)
}

// Helper functions

func generateRequestID() string {
	return fmt.Sprintf("req_%d", time.Now().UnixNano())
}

func timestampNow() *timestamppb.Timestamp {
	return timestamppb.Now()
}

func convertToStruct(data map[string]interface{}) (*structpb.Struct, error) {
	return structpb.NewStruct(data)
}
