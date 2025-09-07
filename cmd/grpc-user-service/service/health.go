package service

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	commonpb "github.com/hoep/privycs/pkg/proto/common/v1"
)

func (s *UserServer) HealthCheck(ctx context.Context, req *commonpb.HealthCheckRequest) (*commonpb.HealthCheckResponse, error) {
	return &commonpb.HealthCheckResponse{
		Status:        commonpb.HealthCheckResponse_SERVING,
		Version:       "1.0.0",
		UptimeStarted: timestamppb.New(time.Now().Add(-time.Hour)),
		Metadata: map[string]string{
			"service": "user-service",
			"port":    "8081",
		},
	}, nil
}
