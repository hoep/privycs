package certmanager

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

// Service implements the Certificate Manager gRPC service
type Service struct {
	pb.UnimplementedCertificateManagerServer

	config             *Config
	registeredServices map[string]*pb.RegisteredService
	servicesMutex      sync.RWMutex
	eventStreamers     map[string]chan *pb.CertificateEvent
	streamersMutex     sync.RWMutex
	metrics            *Metrics
	startTime          time.Time
}

// Config contains certificate manager configuration
type Config struct {
	Domain                string
	Email                 string
	DNSProvider           pb.DNSProvider
	SSLDirectory          string
	BackupDirectory       string
	RenewalWarningDays    int32
	RenewalCriticalDays   int32
	AutoRenewalEnabled    bool
	AutoDeploymentEnabled bool
	NotificationWebhooks  []string
	DNSConfiguration      map[string]string
}

// Metrics tracks service metrics
type Metrics struct {
	CertificatesManaged int32
	ServicesRegistered  int32
	RenewalsLast24h     int32
	DeploymentsLast24h  int32
	FailedOperations    int32
	AverageRenewalTime  float64
	mutex               sync.RWMutex
}

// NewService creates a new certificate manager service
func NewService(config *Config) *Service {
	return &Service{
		config:             config,
		registeredServices: make(map[string]*pb.RegisteredService),
		eventStreamers:     make(map[string]chan *pb.CertificateEvent),
		metrics:            &Metrics{},
		startTime:          time.Now(),
	}
}

// GetCertificateStatus returns the status of a certificate
func (s *Service) GetCertificateStatus(ctx context.Context, req *pb.GetCertificateStatusRequest) (*pb.CertificateStatus, error) {
	domain := req.Domain
	if domain == "" {
		domain = s.config.Domain
	}

	certPath := filepath.Join(s.config.SSLDirectory, "privycs.crt")
	keyPath := filepath.Join(s.config.SSLDirectory, "privycs.key")

	// Check if certificate file exists
	if _, err := os.Stat(certPath); os.IsNotExist(err) {
		return nil, status.Errorf(codes.NotFound, "certificate file not found: %s", certPath)
	}

	// Read and parse certificate
	certData, err := os.ReadFile(certPath)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to read certificate: %v", err)
	}

	block, _ := pem.Decode(certData)
	if block == nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to decode certificate PEM")
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to parse certificate: %v", err)
	}

	// Calculate days until expiry
	daysUntilExpiry := int32(time.Until(cert.NotAfter).Hours() / 24)

	// Create certificate status
	status := &pb.CertificateStatus{
		Domain:          domain,
		IsValid:         time.Now().Before(cert.NotAfter) && time.Now().After(cert.NotBefore),
		NotBefore:       timestamppb.New(cert.NotBefore),
		NotAfter:        timestamppb.New(cert.NotAfter),
		DaysUntilExpiry: daysUntilExpiry,
		DnsNames:        cert.DNSNames,
		Issuer:          cert.Issuer.String(),
		Subject:         cert.Subject.String(),
		SerialNumber:    cert.SerialNumber.String(),
		Fingerprint:     s.calculateFingerprint(cert),
		Type:            s.determineCertificateType(cert),
	}

	// Include file information if requested
	if req.IncludeFiles {
		files := []*pb.CertificateFile{}

		for _, path := range []string{certPath, keyPath} {
			if fileInfo, err := s.getCertificateFileInfo(path); err == nil {
				files = append(files, fileInfo)
			}
		}

		status.Files = files
	}

	return status, nil
}

// RenewCertificate triggers certificate renewal
func (s *Service) RenewCertificate(ctx context.Context, req *pb.RenewCertificateRequest) (*pb.RenewCertificateResponse, error) {
	log.Printf("Certificate renewal requested for domain: %s (force: %v, dry_run: %v)",
		req.Domain, req.ForceRenewal, req.DryRun)

	// Send event
	s.broadcastEvent(&pb.CertificateEvent{
		Type:      pb.CertificateEventType_CERTIFICATE_RENEWED,
		Domain:    req.Domain,
		Message:   "Certificate renewal started",
		Timestamp: timestamppb.Now(),
	})

	// Simulate renewal process (in real implementation, this would call Let's Encrypt)
	if req.DryRun {
		return &pb.RenewCertificateResponse{
			Success:   true,
			Message:   "Dry run completed successfully",
			RenewedAt: timestamppb.Now(),
		}, nil
	}

	// Update metrics
	s.metrics.mutex.Lock()
	s.metrics.RenewalsLast24h++
	s.metrics.mutex.Unlock()

	// Get updated certificate status
	statusReq := &pb.GetCertificateStatusRequest{Domain: req.Domain}
	newCert, err := s.GetCertificateStatus(ctx, statusReq)
	if err != nil {
		s.metrics.mutex.Lock()
		s.metrics.FailedOperations++
		s.metrics.mutex.Unlock()

		s.broadcastEvent(&pb.CertificateEvent{
			Type:      pb.CertificateEventType_RENEWAL_FAILED,
			Domain:    req.Domain,
			Message:   fmt.Sprintf("Renewal failed: %v", err),
			Timestamp: timestamppb.Now(),
		})

		return &pb.RenewCertificateResponse{
			Success: false,
			Message: fmt.Sprintf("Renewal failed: %v", err),
		}, nil
	}

	return &pb.RenewCertificateResponse{
		Success:        true,
		Message:        "Certificate renewed successfully",
		NewCertificate: newCert,
		RenewedAt:      timestamppb.Now(),
	}, nil
}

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

// WatchCertificateEvents streams certificate events
func (s *Service) WatchCertificateEvents(req *pb.WatchEventsRequest, stream pb.CertificateManager_WatchCertificateEventsServer) error {
	eventChan := make(chan *pb.CertificateEvent, 100)
	streamID := fmt.Sprintf("stream-%d", time.Now().UnixNano())

	s.streamersMutex.Lock()
	s.eventStreamers[streamID] = eventChan
	s.streamersMutex.Unlock()

	defer func() {
		s.streamersMutex.Lock()
		delete(s.eventStreamers, streamID)
		s.streamersMutex.Unlock()
		close(eventChan)
	}()

	for {
		select {
		case event, ok := <-eventChan:
			if !ok {
				return nil
			}

			// Filter events if needed
			if len(req.EventTypes) > 0 && !contains(req.EventTypes, event.Type) {
				continue
			}

			if req.DomainFilter != "" && event.Domain != req.DomainFilter {
				continue
			}

			if err := stream.Send(event); err != nil {
				return err
			}

		case <-stream.Context().Done():
			return stream.Context().Err()
		}
	}
}

// Helper methods

func (s *Service) calculateFingerprint(cert *x509.Certificate) string {
	hash := sha256.Sum256(cert.Raw)
	return fmt.Sprintf("%x", hash)
}

func (s *Service) determineCertificateType(cert *x509.Certificate) pb.CertificateType {
	issuer := cert.Issuer.String()

	if contains(cert.DNSNames, "*") {
		return pb.CertificateType_WILDCARD
	}

	if contains([]string{issuer}, "Let's Encrypt") {
		return pb.CertificateType_LETS_ENCRYPT
	}

	if cert.Subject.String() == cert.Issuer.String() {
		return pb.CertificateType_SELF_SIGNED
	}

	return pb.CertificateType_CA_SIGNED
}

func (s *Service) getCertificateFileInfo(path string) (*pb.CertificateFile, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	// Calculate file hash
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return nil, err
	}

	return &pb.CertificateFile{
		Path:         path,
		Hash:         fmt.Sprintf("%x", hasher.Sum(nil)),
		LastModified: timestamppb.New(info.ModTime()),
		Size:         info.Size(),
		Permissions:  fmt.Sprintf("%o", info.Mode().Perm()),
	}, nil
}

func (s *Service) deployToService(service *pb.RegisteredService, req *pb.DeployCertificateRequest) *pb.ServiceDeploymentResult {
	// Simulate deployment to service
	log.Printf("Deploying certificate to service: %s", service.ServiceName)

	return &pb.ServiceDeploymentResult{
		ServiceName:    service.ServiceName,
		Success:        true,
		Message:        "Certificate deployed successfully",
		Reloaded:       req.HotReload,
		DeploymentTime: timestamppb.Now(),
	}
}

func (s *Service) reloadService(service *pb.RegisteredService) *pb.ServiceReloadResult {
	log.Printf("Reloading service: %s", service.ServiceName)

	// Update last reload time
	s.servicesMutex.Lock()
	service.LastReload = timestamppb.Now()
	s.servicesMutex.Unlock()

	return &pb.ServiceReloadResult{
		ServiceName: service.ServiceName,
		Success:     true,
		Message:     "Service reloaded successfully",
		Method:      service.PreferredReloadMethod,
		ReloadTime:  timestamppb.Now(),
	}
}

func (s *Service) broadcastEvent(event *pb.CertificateEvent) {
	s.streamersMutex.RLock()
	defer s.streamersMutex.RUnlock()

	for _, eventChan := range s.eventStreamers {
		select {
		case eventChan <- event:
		default:
			// Channel is full, skip this event for this stream
		}
	}
}

// Utility functions
func contains[T comparable](slice []T, item T) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
