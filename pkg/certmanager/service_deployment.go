package certmanager

import (
	"context"
	"fmt"
	"log"

	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

// DeployCertificate deploys certificates to registered services
func (s *Service) DeployCertificate(ctx context.Context, req *pb.DeployCertificateRequest) (*pb.DeployCertificateResponse, error) {
	log.Printf("Certificate deployment requested for domain: %s, services: %v",
		req.Domain, req.TargetServices)

	results := []*pb.ServiceDeploymentResult{}

	s.servicesMutex.RLock()
	targetServices := s.registeredServices
	s.servicesMutex.RUnlock()

	// Filter services if specific targets are requested
	if len(req.TargetServices) > 0 {
		filteredServices := make(map[string]*pb.RegisteredService)
		for _, serviceName := range req.TargetServices {
			for id, service := range targetServices {
				if service.ServiceName == serviceName {
					filteredServices[id] = service
				}
			}
		}
		targetServices = filteredServices
	}

	// Deploy to each service
	for _, service := range targetServices {
		result := s.deployToService(service, req)
		results = append(results, result)

		if req.HotReload && result.Success {
			s.reloadService(service)
		}
	}

	// Update metrics
	s.metrics.mutex.Lock()
	s.metrics.DeploymentsLast24h++
	s.metrics.mutex.Unlock()

	// Send event
	s.broadcastEvent(&pb.CertificateEvent{
		Type:      pb.CertificateEventType_CERTIFICATE_DEPLOYED,
		Domain:    req.Domain,
		Message:   fmt.Sprintf("Certificate deployed to %d services", len(results)),
		Timestamp: timestamppb.Now(),
	})

	return &pb.DeployCertificateResponse{
		Success:    true,
		Message:    fmt.Sprintf("Certificate deployed to %d services", len(results)),
		Results:    results,
		DeployedAt: timestamppb.Now(),
	}, nil
}

// ReloadCertificate reloads certificates in services
func (s *Service) ReloadCertificate(ctx context.Context, req *pb.ReloadCertificateRequest) (*pb.ReloadCertificateResponse, error) {
	log.Printf("Certificate reload requested for services: %v", req.ServiceNames)

	results := []*pb.ServiceReloadResult{}

	s.servicesMutex.RLock()
	defer s.servicesMutex.RUnlock()

	// Reload all services if none specified
	targetServices := req.ServiceNames
	if len(targetServices) == 0 {
		for _, service := range s.registeredServices {
			targetServices = append(targetServices, service.ServiceName)
		}
	}

	for _, serviceName := range targetServices {
		for _, service := range s.registeredServices {
			if service.ServiceName == serviceName {
				result := s.reloadService(service)
				results = append(results, result)
				break
			}
		}
	}

	return &pb.ReloadCertificateResponse{
		Success: true,
		Message: fmt.Sprintf("Reloaded %d services", len(results)),
		Results: results,
	}, nil
}
