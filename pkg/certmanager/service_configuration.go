package certmanager

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

// GetConfig returns current configuration
func (s *Service) GetConfig(ctx context.Context, req *emptypb.Empty) (*pb.ConfigResponse, error) {
	return &pb.ConfigResponse{
		Domain:                s.config.Domain,
		Email:                 s.config.Email,
		DnsProvider:           s.config.DNSProvider,
		RenewalWarningDays:    s.config.RenewalWarningDays,
		RenewalCriticalDays:   s.config.RenewalCriticalDays,
		AutoRenewalEnabled:    s.config.AutoRenewalEnabled,
		AutoDeploymentEnabled: s.config.AutoDeploymentEnabled,
		SslDirectory:          s.config.SSLDirectory,
		BackupDirectory:       s.config.BackupDirectory,
		NotificationWebhooks:  s.config.NotificationWebhooks,
		DnsConfiguration:      s.config.DNSConfiguration,
	}, nil
}

// UpdateConfig updates service configuration
func (s *Service) UpdateConfig(ctx context.Context, req *pb.UpdateConfigRequest) (*emptypb.Empty, error) {
	// Update configuration fields
	if contains(req.UpdateFields, "domain") {
		s.config.Domain = req.Config.Domain
	}
	if contains(req.UpdateFields, "email") {
		s.config.Email = req.Config.Email
	}
	// ... other fields

	// Send event
	s.broadcastEvent(&pb.CertificateEvent{
		Type:      pb.CertificateEventType_CONFIG_UPDATED,
		Domain:    s.config.Domain,
		Message:   "Configuration updated",
		Timestamp: timestamppb.Now(),
	})

	return &emptypb.Empty{}, nil
}
