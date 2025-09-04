package grpc

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonpb "github.com/hoep/privycs/pkg/proto/common/v1"
	securitypb "github.com/hoep/privycs/pkg/proto/security/v1"
)

// SecurityServerMinimal implements the SecurityService gRPC interface with minimal functionality
type SecurityServerMinimal struct {
	securitypb.UnimplementedSecurityServiceServer
	logger       *log.Logger
	healthServer *health.Server
}

// NewSecurityServerMinimal creates a new minimal security service gRPC server
func NewSecurityServerMinimal() *SecurityServerMinimal {
	return &SecurityServerMinimal{
		logger:       log.New(log.Writer(), "[SECURITY-GRPC] ", log.LstdFlags|log.Lshortfile),
		healthServer: health.NewServer(),
	}
}

// Start starts the gRPC server
func (s *SecurityServerMinimal) Start(port int) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", port, err)
	}

	grpcServer := grpc.NewServer()
	securitypb.RegisterSecurityServiceServer(grpcServer, s)
	grpc_health_v1.RegisterHealthServer(grpcServer, s.healthServer)
	reflection.Register(grpcServer)

	s.healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	s.logger.Printf("Security gRPC server starting on port %d", port)

	return grpcServer.Serve(lis)
}

// Security Policy Methods

func (s *SecurityServerMinimal) CreatePolicy(ctx context.Context, req *securitypb.CreatePolicyRequest) (*securitypb.CreatePolicyResponse, error) {
	s.logger.Printf("CreatePolicy request received")

	responsePolicy := &securitypb.SecurityPolicy{
		Id:        fmt.Sprintf("pol_%d", time.Now().UnixNano()),
		Name:      "Mock Policy",
		Enabled:   true,
		Version:   1,
		CreatedAt: timestamppb.Now(),
		UpdatedAt: timestamppb.Now(),
		CreatedBy: "system",
	}

	return &securitypb.CreatePolicyResponse{
		Metadata: s.createResponseMetadata(ctx),
		Policy:   responsePolicy,
	}, nil
}

func (s *SecurityServerMinimal) GetPolicy(ctx context.Context, req *securitypb.GetPolicyRequest) (*securitypb.GetPolicyResponse, error) {
	s.logger.Printf("GetPolicy request received: %s", req.PolicyId)

	policy := &securitypb.SecurityPolicy{
		Id:        req.PolicyId,
		Name:      "Mock Policy",
		Enabled:   true,
		Version:   1,
		CreatedAt: timestamppb.Now(),
		UpdatedAt: timestamppb.Now(),
		CreatedBy: "system",
	}

	return &securitypb.GetPolicyResponse{
		Metadata: s.createResponseMetadata(ctx),
		Policy:   policy,
	}, nil
}

func (s *SecurityServerMinimal) UpdatePolicy(ctx context.Context, req *securitypb.UpdatePolicyRequest) (*securitypb.UpdatePolicyResponse, error) {
	s.logger.Printf("UpdatePolicy request received")

	policy := &securitypb.SecurityPolicy{
		Id:        "updated-policy",
		Name:      "Updated Policy",
		Enabled:   true,
		Version:   2,
		CreatedAt: timestamppb.Now(),
		UpdatedAt: timestamppb.Now(),
		CreatedBy: "system",
	}

	return &securitypb.UpdatePolicyResponse{
		Metadata: s.createResponseMetadata(ctx),
		Policy:   policy,
	}, nil
}

func (s *SecurityServerMinimal) DeletePolicy(ctx context.Context, req *securitypb.DeletePolicyRequest) (*emptypb.Empty, error) {
	s.logger.Printf("DeletePolicy request received: %s", req.PolicyId)
	return &emptypb.Empty{}, nil
}

func (s *SecurityServerMinimal) ListPolicies(ctx context.Context, req *securitypb.ListPoliciesRequest) (*securitypb.ListPoliciesResponse, error) {
	s.logger.Printf("ListPolicies request received")

	policies := []*securitypb.SecurityPolicy{
		{
			Id:        "pol_001",
			Name:      "Mock Policy 1",
			Enabled:   true,
			Version:   1,
			CreatedAt: timestamppb.Now(),
			UpdatedAt: timestamppb.Now(),
			CreatedBy: "system",
		},
	}

	return &securitypb.ListPoliciesResponse{
		Metadata: s.createResponseMetadata(ctx),
		Policies: policies,
	}, nil
}

func (s *SecurityServerMinimal) EvaluatePolicy(ctx context.Context, req *securitypb.EvaluatePolicyRequest) (*securitypb.EvaluatePolicyResponse, error) {
	return nil, status.Error(codes.Unimplemented, "EvaluatePolicy not implemented")
}

// Firewall Methods - Minimal stubs
func (s *SecurityServerMinimal) CreateFirewallRule(ctx context.Context, req *securitypb.CreateFirewallRuleRequest) (*securitypb.CreateFirewallRuleResponse, error) {
	return nil, status.Error(codes.Unimplemented, "CreateFirewallRule not implemented")
}

func (s *SecurityServerMinimal) GetFirewallRule(ctx context.Context, req *securitypb.GetFirewallRuleRequest) (*securitypb.GetFirewallRuleResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetFirewallRule not implemented")
}

func (s *SecurityServerMinimal) UpdateFirewallRule(ctx context.Context, req *securitypb.UpdateFirewallRuleRequest) (*securitypb.UpdateFirewallRuleResponse, error) {
	return nil, status.Error(codes.Unimplemented, "UpdateFirewallRule not implemented")
}

func (s *SecurityServerMinimal) DeleteFirewallRule(ctx context.Context, req *securitypb.DeleteFirewallRuleRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *SecurityServerMinimal) ListFirewallRules(ctx context.Context, req *securitypb.ListFirewallRulesRequest) (*securitypb.ListFirewallRulesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListFirewallRules not implemented")
}

func (s *SecurityServerMinimal) ApplyFirewallRules(ctx context.Context, req *securitypb.ApplyFirewallRulesRequest) (*securitypb.ApplyFirewallRulesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ApplyFirewallRules not implemented")
}

// ACL Methods - Minimal stubs
func (s *SecurityServerMinimal) CreateACL(ctx context.Context, req *securitypb.CreateACLRequest) (*securitypb.CreateACLResponse, error) {
	return nil, status.Error(codes.Unimplemented, "CreateACL not implemented")
}

func (s *SecurityServerMinimal) GetACL(ctx context.Context, req *securitypb.GetACLRequest) (*securitypb.GetACLResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetACL not implemented")
}

func (s *SecurityServerMinimal) UpdateACL(ctx context.Context, req *securitypb.UpdateACLRequest) (*securitypb.UpdateACLResponse, error) {
	return nil, status.Error(codes.Unimplemented, "UpdateACL not implemented")
}

func (s *SecurityServerMinimal) DeleteACL(ctx context.Context, req *securitypb.DeleteACLRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *SecurityServerMinimal) ListACLs(ctx context.Context, req *securitypb.ListACLsRequest) (*securitypb.ListACLsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListACLs not implemented")
}

func (s *SecurityServerMinimal) CheckAccess(ctx context.Context, req *securitypb.CheckAccessRequest) (*securitypb.CheckAccessResponse, error) {
	return nil, status.Error(codes.Unimplemented, "CheckAccess not implemented")
}

// Security Event Methods - Minimal stubs
func (s *SecurityServerMinimal) CreateSecurityEvent(ctx context.Context, req *securitypb.CreateSecurityEventRequest) (*securitypb.CreateSecurityEventResponse, error) {
	return nil, status.Error(codes.Unimplemented, "CreateSecurityEvent not implemented")
}

func (s *SecurityServerMinimal) GetSecurityEvent(ctx context.Context, req *securitypb.GetSecurityEventRequest) (*securitypb.GetSecurityEventResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetSecurityEvent not implemented")
}

func (s *SecurityServerMinimal) UpdateSecurityEvent(ctx context.Context, req *securitypb.UpdateSecurityEventRequest) (*securitypb.UpdateSecurityEventResponse, error) {
	return nil, status.Error(codes.Unimplemented, "UpdateSecurityEvent not implemented")
}

func (s *SecurityServerMinimal) ListSecurityEvents(ctx context.Context, req *securitypb.ListSecurityEventsRequest) (*securitypb.ListSecurityEventsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListSecurityEvents not implemented")
}

func (s *SecurityServerMinimal) AnalyzeThreat(ctx context.Context, req *securitypb.AnalyzeThreatRequest) (*securitypb.AnalyzeThreatResponse, error) {
	return nil, status.Error(codes.Unimplemented, "AnalyzeThreat not implemented")
}

// Health Check Implementation
func (s *SecurityServerMinimal) HealthCheck(ctx context.Context, req *commonpb.HealthCheckRequest) (*commonpb.HealthCheckResponse, error) {
	s.logger.Printf("HealthCheck request received")

	return &commonpb.HealthCheckResponse{
		Status: commonpb.HealthCheckResponse_SERVING,
	}, nil
}

// Helper methods
func (s *SecurityServerMinimal) createResponseMetadata(ctx context.Context) *commonpb.ResponseMetadata {
	return &commonpb.ResponseMetadata{
		RequestId: fmt.Sprintf("req_%d", time.Now().UnixNano()),
		Timestamp: timestamppb.Now(),
	}
}
