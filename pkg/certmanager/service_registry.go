package certmanager

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

// RegisterService registers a service for certificate management
func (s *Service) RegisterService(ctx context.Context, req *pb.RegisterServiceRequest) (*pb.RegisterServiceResponse, error) {
	serviceID := fmt.Sprintf("%s-%d", req.ServiceName, time.Now().Unix())

	service := &pb.RegisteredService{
		ServiceId:             serviceID,
		ServiceName:           req.ServiceName,
		ServiceType:           req.ServiceType,
		Endpoint:              req.Endpoint,
		PreferredReloadMethod: req.PreferredReloadMethod,
		HealthStatus:          pb.HealthStatus_HEALTHY,
		RegisteredAt:          timestamppb.Now(),
		Configuration:         req.Configuration,
		CertificatePaths:      req.CertificatePaths,
	}

	s.servicesMutex.Lock()
	s.registeredServices[serviceID] = service
	s.servicesMutex.Unlock()

	// Update metrics
	s.metrics.mutex.Lock()
	s.metrics.ServicesRegistered++
	s.metrics.mutex.Unlock()

	// Send event
	s.broadcastEvent(&pb.CertificateEvent{
		Type:      pb.CertificateEventType_SERVICE_REGISTERED,
		Domain:    s.config.Domain,
		Message:   fmt.Sprintf("Service %s registered", req.ServiceName),
		Timestamp: timestamppb.Now(),
		Metadata: map[string]string{
			"service_id":   serviceID,
			"service_type": req.ServiceType,
			"endpoint":     req.Endpoint,
		},
	})

	log.Printf("Service registered: %s (ID: %s)", req.ServiceName, serviceID)

	return &pb.RegisterServiceResponse{
		Success:   true,
		Message:   "Service registered successfully",
		ServiceId: serviceID,
	}, nil
}

// UnregisterService unregisters a service
func (s *Service) UnregisterService(ctx context.Context, req *pb.UnregisterServiceRequest) (*emptypb.Empty, error) {
	s.servicesMutex.Lock()
	defer s.servicesMutex.Unlock()

	var serviceName string
	if req.ServiceId != "" {
		if service, exists := s.registeredServices[req.ServiceId]; exists {
			serviceName = service.ServiceName
			delete(s.registeredServices, req.ServiceId)
		}
	} else if req.ServiceName != "" {
		for id, service := range s.registeredServices {
			if service.ServiceName == req.ServiceName {
				serviceName = service.ServiceName
				delete(s.registeredServices, id)
				break
			}
		}
	}

	if serviceName != "" {
		// Send event
		s.broadcastEvent(&pb.CertificateEvent{
			Type:      pb.CertificateEventType_SERVICE_UNREGISTERED,
			Domain:    s.config.Domain,
			Message:   fmt.Sprintf("Service %s unregistered", serviceName),
			Timestamp: timestamppb.Now(),
		})

		log.Printf("Service unregistered: %s", serviceName)
	}

	return &emptypb.Empty{}, nil
}

// ListServices returns all registered services
func (s *Service) ListServices(ctx context.Context, req *emptypb.Empty) (*pb.ListServicesResponse, error) {
	s.servicesMutex.RLock()
	defer s.servicesMutex.RUnlock()

	services := make([]*pb.RegisteredService, 0, len(s.registeredServices))
	for _, service := range s.registeredServices {
		services = append(services, service)
	}

	return &pb.ListServicesResponse{
		Services: services,
	}, nil
}
