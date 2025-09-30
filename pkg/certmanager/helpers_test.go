package certmanager

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

func TestCalculateFingerprint(t *testing.T) {
	service := setupTestService()

	// Create a test certificate
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName: "test.example.com",
		},
		NotBefore: time.Now(),
		NotAfter:  time.Now().Add(365 * 24 * time.Hour),
		Raw:       []byte("test certificate data"),
	}

	fingerprint := service.calculateFingerprint(cert)

	if fingerprint == "" {
		t.Error("calculateFingerprint() returned empty string")
	}

	// Fingerprint should be a hex string
	if len(fingerprint) != 64 { // SHA256 hex is 64 characters
		t.Errorf("Expected fingerprint length 64, got %d", len(fingerprint))
	}

	// Should contain only hex characters
	for _, char := range fingerprint {
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f')) {
			t.Errorf("Fingerprint contains invalid hex character: %c", char)
		}
	}
}

func TestDetermineCertificateType(t *testing.T) {
	service := setupTestService()

	tests := []struct {
		name         string
		cert         *x509.Certificate
		expectedType pb.CertificateType
	}{
		{
			name: "wildcard certificate",
			cert: &x509.Certificate{
				DNSNames: []string{"*.example.com", "example.com"},
				Issuer: pkix.Name{
					CommonName: "Let's Encrypt Authority X3",
				},
				Subject: pkix.Name{
					CommonName: "*.example.com",
				},
			},
			expectedType: pb.CertificateType_WILDCARD,
		},
		{
			name: "Let's Encrypt certificate",
			cert: &x509.Certificate{
				DNSNames: []string{"example.com"},
				Issuer: pkix.Name{
					CommonName: "Let's Encrypt Authority X3",
				},
				Subject: pkix.Name{
					CommonName: "example.com",
				},
			},
			expectedType: pb.CertificateType_LETS_ENCRYPT,
		},
		{
			name: "self-signed certificate",
			cert: &x509.Certificate{
				DNSNames: []string{"localhost"},
				Issuer: pkix.Name{
					CommonName: "localhost",
				},
				Subject: pkix.Name{
					CommonName: "localhost",
				},
			},
			expectedType: pb.CertificateType_SELF_SIGNED,
		},
		{
			name: "CA-signed certificate",
			cert: &x509.Certificate{
				DNSNames: []string{"example.com"},
				Issuer: pkix.Name{
					CommonName: "DigiCert SHA2 Secure Server CA",
				},
				Subject: pkix.Name{
					CommonName: "example.com",
				},
			},
			expectedType: pb.CertificateType_CA_SIGNED,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.determineCertificateType(tt.cert)
			if got != tt.expectedType {
				t.Errorf("determineCertificateType() = %v, want %v", got, tt.expectedType)
			}
		})
	}
}

func TestGetCertificateFileInfo(t *testing.T) {
	service := setupTestService()

	// Create a temporary test file
	tempDir := t.TempDir()
	testFilePath := filepath.Join(tempDir, "test.crt")
	testContent := []byte("test certificate content")

	err := os.WriteFile(testFilePath, testContent, 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	fileInfo, err := service.getCertificateFileInfo(testFilePath)
	if err != nil {
		t.Fatalf("getCertificateFileInfo() error = %v", err)
	}

	if fileInfo.Path != testFilePath {
		t.Errorf("getCertificateFileInfo() Path = %v, want %v", fileInfo.Path, testFilePath)
	}
	if fileInfo.Size != int64(len(testContent)) {
		t.Errorf("getCertificateFileInfo() Size = %v, want %v", fileInfo.Size, len(testContent))
	}
	if fileInfo.Hash == "" {
		t.Error("getCertificateFileInfo() Hash is empty")
	}
	if len(fileInfo.Hash) != 64 { // SHA256 hex length
		t.Errorf("getCertificateFileInfo() Hash length = %v, want %v", len(fileInfo.Hash), 64)
	}
	if fileInfo.LastModified == nil {
		t.Error("getCertificateFileInfo() LastModified is nil")
	}
	if fileInfo.Permissions == "" {
		t.Error("getCertificateFileInfo() Permissions is empty")
	}
}

func TestGetCertificateFileInfoNonExistent(t *testing.T) {
	service := setupTestService()

	_, err := service.getCertificateFileInfo("/path/to/nonexistent/file.crt")
	if err == nil {
		t.Error("getCertificateFileInfo() should return error for non-existent file")
	}
}

func TestDeployToService(t *testing.T) {
	service := setupTestService()

	testService := &pb.RegisteredService{
		ServiceId:             "test-service-123",
		ServiceName:           "test-web-service",
		ServiceType:           "web",
		Endpoint:              "https://test.example.com",
		PreferredReloadMethod: "systemctl",
		HealthStatus:          pb.HealthStatus_HEALTHY,
		Configuration:         map[string]string{"port": "443"},
		CertificatePaths:      []string{"/etc/ssl/test.crt", "/etc/ssl/test.key"},
	}

	req := &pb.DeployCertificateRequest{
		Domain:    "test.example.com",
		HotReload: true,
	}

	result := service.deployToService(testService, req)

	if result.ServiceName != testService.ServiceName {
		t.Errorf("deployToService() ServiceName = %v, want %v", result.ServiceName, testService.ServiceName)
	}
	if !result.Success {
		t.Errorf("deployToService() Success = %v, want %v", result.Success, true)
	}
	if result.Message == "" {
		t.Error("deployToService() Message is empty")
	}
	if result.Reloaded != req.HotReload {
		t.Errorf("deployToService() Reloaded = %v, want %v", result.Reloaded, req.HotReload)
	}
	if result.DeploymentTime == nil {
		t.Error("deployToService() DeploymentTime is nil")
	}
}

func TestReloadService(t *testing.T) {
	service := setupTestService()

	testService := &pb.RegisteredService{
		ServiceId:             "reload-test-123",
		ServiceName:           "reload-service",
		ServiceType:           "api",
		Endpoint:              "https://api.example.com",
		PreferredReloadMethod: "nginx -s reload",
		HealthStatus:          pb.HealthStatus_HEALTHY,
	}

	result := service.reloadService(testService)

	if result.ServiceName != testService.ServiceName {
		t.Errorf("reloadService() ServiceName = %v, want %v", result.ServiceName, testService.ServiceName)
	}
	if !result.Success {
		t.Errorf("reloadService() Success = %v, want %v", result.Success, true)
	}
	if result.Message == "" {
		t.Error("reloadService() Message is empty")
	}
	if result.Method != testService.PreferredReloadMethod {
		t.Errorf("reloadService() Method = %v, want %v", result.Method, testService.PreferredReloadMethod)
	}
	if result.ReloadTime == nil {
		t.Error("reloadService() ReloadTime is nil")
	}

	// Verify that LastReload was updated in the service
	if testService.LastReload == nil {
		t.Error("reloadService() did not update LastReload in service")
	}
}

func TestBroadcastEvent(t *testing.T) {
	service := setupTestService()

	// Create a test event channel
	eventChan := make(chan *pb.CertificateEvent, 10)
	streamID := "test-stream-123"

	service.streamersMutex.Lock()
	service.eventStreamers[streamID] = eventChan
	service.streamersMutex.Unlock()

	// Create a test event
	testEvent := &pb.CertificateEvent{
		Type:    pb.CertificateEventType_CERTIFICATE_RENEWED,
		Domain:  "test.example.com",
		Message: "Test certificate renewal event",
	}

	// Broadcast the event
	service.broadcastEvent(testEvent)

	// Verify the event was received
	select {
	case receivedEvent := <-eventChan:
		if receivedEvent.Type != testEvent.Type {
			t.Errorf("broadcastEvent() Type = %v, want %v", receivedEvent.Type, testEvent.Type)
		}
		if receivedEvent.Domain != testEvent.Domain {
			t.Errorf("broadcastEvent() Domain = %v, want %v", receivedEvent.Domain, testEvent.Domain)
		}
		if receivedEvent.Message != testEvent.Message {
			t.Errorf("broadcastEvent() Message = %v, want %v", receivedEvent.Message, testEvent.Message)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("broadcastEvent() did not send event to channel within timeout")
	}

	// Clean up
	service.streamersMutex.Lock()
	delete(service.eventStreamers, streamID)
	service.streamersMutex.Unlock()
	close(eventChan)
}

func TestBroadcastEventFullChannel(t *testing.T) {
	service := setupTestService()

	// Create a full event channel (buffer size 0)
	eventChan := make(chan *pb.CertificateEvent)
	streamID := "full-stream-123"

	service.streamersMutex.Lock()
	service.eventStreamers[streamID] = eventChan
	service.streamersMutex.Unlock()

	testEvent := &pb.CertificateEvent{
		Type:    pb.CertificateEventType_SERVICE_REGISTERED,
		Domain:  "test.example.com",
		Message: "Test service registration event",
	}

	// This should not block even with a full channel
	done := make(chan bool, 1)
	go func() {
		service.broadcastEvent(testEvent)
		done <- true
	}()

	select {
	case <-done:
		// Success - broadcastEvent did not block
	case <-time.After(100 * time.Millisecond):
		t.Error("broadcastEvent() blocked on full channel")
	}

	// Clean up
	service.streamersMutex.Lock()
	delete(service.eventStreamers, streamID)
	service.streamersMutex.Unlock()
	close(eventChan)
}

func TestContainsFunction(t *testing.T) {
	tests := []struct {
		name     string
		slice    []string
		item     string
		expected bool
	}{
		{
			name:     "item present in slice",
			slice:    []string{"apple", "banana", "cherry"},
			item:     "banana",
			expected: true,
		},
		{
			name:     "item not present in slice",
			slice:    []string{"apple", "banana", "cherry"},
			item:     "grape",
			expected: false,
		},
		{
			name:     "empty slice",
			slice:    []string{},
			item:     "apple",
			expected: false,
		},
		{
			name:     "single item slice - match",
			slice:    []string{"single"},
			item:     "single",
			expected: true,
		},
		{
			name:     "single item slice - no match",
			slice:    []string{"single"},
			item:     "other",
			expected: false,
		},
		{
			name:     "case sensitive",
			slice:    []string{"Apple", "Banana"},
			item:     "apple",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := contains(tt.slice, tt.item)
			if got != tt.expected {
				t.Errorf("contains() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestContainsWithEventTypes(t *testing.T) {
	eventTypes := []pb.CertificateEventType{
		pb.CertificateEventType_CERTIFICATE_RENEWED,
		pb.CertificateEventType_SERVICE_REGISTERED,
		pb.CertificateEventType_CONFIG_UPDATED,
	}

	tests := []struct {
		name      string
		eventType pb.CertificateEventType
		expected  bool
	}{
		{
			name:      "event type present",
			eventType: pb.CertificateEventType_CERTIFICATE_RENEWED,
			expected:  true,
		},
		{
			name:      "event type not present",
			eventType: pb.CertificateEventType_CERTIFICATE_DEPLOYED,
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := contains(eventTypes, tt.eventType)
			if got != tt.expected {
				t.Errorf("contains() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestMetricsConcurrentAccess(t *testing.T) {
	service := setupTestService()

	// Test concurrent metric updates
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() { done <- true }()

			// Update metrics
			service.metrics.mutex.Lock()
			service.metrics.RenewalsLast24h++
			service.metrics.DeploymentsLast24h++
			service.metrics.FailedOperations++
			service.metrics.mutex.Unlock()

			// Read metrics
			service.metrics.mutex.RLock()
			_ = service.metrics.RenewalsLast24h
			_ = service.metrics.DeploymentsLast24h
			_ = service.metrics.FailedOperations
			service.metrics.mutex.RUnlock()
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify final metric values
	service.metrics.mutex.RLock()
	renewals := service.metrics.RenewalsLast24h
	deployments := service.metrics.DeploymentsLast24h
	failures := service.metrics.FailedOperations
	service.metrics.mutex.RUnlock()

	if renewals != 10 {
		t.Errorf("Expected 10 renewals, got %d", renewals)
	}
	if deployments != 10 {
		t.Errorf("Expected 10 deployments, got %d", deployments)
	}
	if failures != 10 {
		t.Errorf("Expected 10 failures, got %d", failures)
	}
}

func TestServiceConfigDefaults(t *testing.T) {
	config := &Config{
		Domain: "example.com",
		Email:  "admin@example.com",
		// Leave other fields with zero values
	}

	service := NewService(config)

	if service.config.Domain != "example.com" {
		t.Errorf("Config.Domain = %v, want %v", service.config.Domain, "example.com")
	}
	if service.config.Email != "admin@example.com" {
		t.Errorf("Config.Email = %v, want %v", service.config.Email, "admin@example.com")
	}

	// Check that maps and slices are initialized properly in NewService
	if service.registeredServices == nil {
		t.Error("registeredServices should be initialized")
	}
	if service.eventStreamers == nil {
		t.Error("eventStreamers should be initialized")
	}
	if len(service.registeredServices) != 0 {
		t.Errorf("registeredServices should be empty initially, got %d items", len(service.registeredServices))
	}
	if len(service.eventStreamers) != 0 {
		t.Errorf("eventStreamers should be empty initially, got %d items", len(service.eventStreamers))
	}
}

func TestStringContainsFunctionality(t *testing.T) {
	// Test the contains function behavior with DNS names
	dnsNames := []string{"example.com", "*.example.com", "subdomain.example.com"}

	if !contains(dnsNames, "*.example.com") {
		t.Error("contains() should find wildcard DNS name")
	}

	if contains(dnsNames, "*.test.com") {
		t.Error("contains() should not find non-existent wildcard")
	}

	// Test with issuer strings
	issuers := []string{"Let's Encrypt Authority X3", "DigiCert Inc"}

	issuerToTest := "Let's Encrypt Authority X3"
	found := false
	for _, issuer := range issuers {
		if strings.Contains(issuer, "Let's Encrypt") {
			found = true
			break
		}
	}
	if !found {
		t.Error("Should find Let's Encrypt in issuer list")
	}
}
