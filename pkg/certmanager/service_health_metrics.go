package certmanager

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

// HealthCheck returns service health status
func (s *Service) HealthCheck(ctx context.Context, req *emptypb.Empty) (*pb.HealthResponse, error) {
	checks := []*pb.HealthCheck{}
	overallStatus := pb.HealthStatus_HEALTHY

	// Check certificate validity
	certStatus, err := s.GetCertificateStatus(ctx, &pb.GetCertificateStatusRequest{})
	if err != nil {
		checks = append(checks, &pb.HealthCheck{
			Component: "certificate",
			Status:    pb.HealthStatus_ERROR,
			Message:   fmt.Sprintf("Certificate check failed: %v", err),
			LastCheck: timestamppb.Now(),
		})
		overallStatus = pb.HealthStatus_ERROR
	} else {
		status := pb.HealthStatus_HEALTHY
		message := "Certificate is valid"

		if certStatus.DaysUntilExpiry <= s.config.RenewalCriticalDays {
			status = pb.HealthStatus_CRITICAL
			message = fmt.Sprintf("Certificate expires in %d days", certStatus.DaysUntilExpiry)
			overallStatus = pb.HealthStatus_CRITICAL
		} else if certStatus.DaysUntilExpiry <= s.config.RenewalWarningDays {
			status = pb.HealthStatus_WARNING
			message = fmt.Sprintf("Certificate expires in %d days", certStatus.DaysUntilExpiry)
			if overallStatus == pb.HealthStatus_HEALTHY {
				overallStatus = pb.HealthStatus_WARNING
			}
		}

		checks = append(checks, &pb.HealthCheck{
			Component: "certificate",
			Status:    status,
			Message:   message,
			LastCheck: timestamppb.Now(),
		})
	}

	// Check registered services
	s.servicesMutex.RLock()
	serviceCount := len(s.registeredServices)
	s.servicesMutex.RUnlock()

	checks = append(checks, &pb.HealthCheck{
		Component: "services",
		Status:    pb.HealthStatus_HEALTHY,
		Message:   fmt.Sprintf("%d services registered", serviceCount),
		LastCheck: timestamppb.Now(),
	})

	return &pb.HealthResponse{
		Status:    overallStatus,
		Message:   "Health check completed",
		Checks:    checks,
		Timestamp: timestamppb.Now(),
	}, nil
}

// GetMetrics returns service metrics
func (s *Service) GetMetrics(ctx context.Context, req *emptypb.Empty) (*pb.MetricsResponse, error) {
	s.metrics.mutex.RLock()
	defer s.metrics.mutex.RUnlock()

	s.servicesMutex.RLock()
	servicesCount := int32(len(s.registeredServices))
	s.servicesMutex.RUnlock()

	return &pb.MetricsResponse{
		CertificatesManaged:       1, // Currently managing one wildcard certificate
		ServicesRegistered:        servicesCount,
		RenewalsLast24h:           s.metrics.RenewalsLast24h,
		DeploymentsLast24h:        s.metrics.DeploymentsLast24h,
		FailedOperations:          s.metrics.FailedOperations,
		AverageRenewalTimeSeconds: s.metrics.AverageRenewalTime,
		UptimeSince:               timestamppb.New(s.startTime),
	}, nil
}
