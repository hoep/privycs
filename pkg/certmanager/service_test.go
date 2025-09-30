package certmanager

import (
	"context"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
)

func TestNewService(t *testing.T) {
	config := &Config{
		Domain:                "test.example.com",
		Email:                 "test@example.com",
		DNSProvider:           pb.DNSProvider_CLOUDFLARE,
		SSLDirectory:          "/tmp/ssl",
		BackupDirectory:       "/tmp/backup",
		RenewalWarningDays:    30,
		RenewalCriticalDays:   7,
		AutoRenewalEnabled:    true,
		AutoDeploymentEnabled: true,
		NotificationWebhooks:  []string{"https://hooks.example.com/webhook"},
		DNSConfiguration:      map[string]string{"api_token": "test_token"},
	}

	service := NewService(config)

	if service.config != config {
		t.Error("NewService() did not set config correctly")
	}
	if service.registeredServices == nil {
		t.Error("NewService() did not initialize registeredServices map")
	}
	if service.eventStreamers == nil {
		t.Error("NewService() did not initialize eventStreamers map")
	}
	if service.metrics == nil {
		t.Error("NewService() did not initialize metrics")
	}
	if service.startTime.IsZero() {
		t.Error("NewService() did not set startTime")
	}
}

func TestService_RegisterService(t *testing.T) {
	service := setupTestService()
	ctx := context.Background()

	req := &pb.RegisterServiceRequest{
		ServiceName:           "test-service",
		ServiceType:           "web",
		Endpoint:              "https://test.example.com",
		PreferredReloadMethod: "systemctl",
		Configuration:         map[string]string{"config_key": "config_value"},
		CertificatePaths:      []string{"/path/to/cert.pem", "/path/to/key.pem"},
	}

	resp, err := service.RegisterService(ctx, req)
	if err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}

	if !resp.Success {
		t.Errorf("RegisterService() success = %v, want %v", resp.Success, true)
	}
	if resp.ServiceId == "" {
		t.Error("RegisterService() did not return service ID")
	}
	if resp.Message == "" {
		t.Error("RegisterService() did not return message")
	}

	// Verify service was registered
	service.servicesMutex.RLock()
	defer service.servicesMutex.RUnlock()

	if len(service.registeredServices) != 1 {
		t.Errorf("Expected 1 registered service, got %d", len(service.registeredServices))
	}

	registeredService := service.registeredServices[resp.ServiceId]
	if registeredService == nil {
		t.Error("Service not found in registered services map")
		return
	}

	if registeredService.ServiceName != req.ServiceName {
		t.Errorf("RegisteredService.ServiceName = %v, want %v", registeredService.ServiceName, req.ServiceName)
	}
	if registeredService.ServiceType != req.ServiceType {
		t.Errorf("RegisteredService.ServiceType = %v, want %v", registeredService.ServiceType, req.ServiceType)
	}
	if registeredService.Endpoint != req.Endpoint {
		t.Errorf("RegisteredService.Endpoint = %v, want %v", registeredService.Endpoint, req.Endpoint)
	}
}

func TestService_UnregisterService(t *testing.T) {
	service := setupTestService()
	ctx := context.Background()

	// First register a service
	registerReq := &pb.RegisterServiceRequest{
		ServiceName: "test-service",
		ServiceType: "web",
		Endpoint:    "https://test.example.com",
	}

	registerResp, err := service.RegisterService(ctx, registerReq)
	if err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}

	serviceID := registerResp.ServiceId

	// Test unregistering by service ID
	unregisterReq := &pb.UnregisterServiceRequest{
		ServiceId: serviceID,
	}

	_, err = service.UnregisterService(ctx, unregisterReq)
	if err != nil {
		t.Fatalf("UnregisterService() error = %v", err)
	}

	// Verify service was unregistered
	service.servicesMutex.RLock()
	defer service.servicesMutex.RUnlock()

	if len(service.registeredServices) != 0 {
		t.Errorf("Expected 0 registered services after unregistering, got %d", len(service.registeredServices))
	}
}

func TestService_UnregisterServiceByName(t *testing.T) {
	service := setupTestService()
	ctx := context.Background()

	// Register a service
	registerReq := &pb.RegisterServiceRequest{
		ServiceName: "test-service-by-name",
		ServiceType: "api",
		Endpoint:    "https://api.example.com",
	}

	_, err := service.RegisterService(ctx, registerReq)
	if err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}

	// Test unregistering by service name
	unregisterReq := &pb.UnregisterServiceRequest{
		ServiceName: "test-service-by-name",
	}

	_, err = service.UnregisterService(ctx, unregisterReq)
	if err != nil {
		t.Fatalf("UnregisterService() error = %v", err)
	}

	// Verify service was unregistered
	service.servicesMutex.RLock()
	defer service.servicesMutex.RUnlock()

	if len(service.registeredServices) != 0 {
		t.Errorf("Expected 0 registered services after unregistering, got %d", len(service.registeredServices))
	}
}

func TestService_ListServices(t *testing.T) {
	service := setupTestService()
	ctx := context.Background()

	// Register multiple services
	services := []struct {
		name     string
		svcType  string
		endpoint string
	}{
		{"service-1", "web", "https://service1.example.com"},
		{"service-2", "api", "https://service2.example.com"},
		{"service-3", "database", "https://service3.example.com"},
	}

	for _, svc := range services {
		req := &pb.RegisterServiceRequest{
			ServiceName: svc.name,
			ServiceType: svc.svcType,
			Endpoint:    svc.endpoint,
		}
		_, err := service.RegisterService(ctx, req)
		if err != nil {
			t.Fatalf("RegisterService() error = %v", err)
		}
	}

	// Test ListServices
	resp, err := service.ListServices(ctx, &emptypb.Empty{})
	if err != nil {
		t.Fatalf("ListServices() error = %v", err)
	}

	if len(resp.Services) != len(services) {
		t.Errorf("ListServices() returned %d services, want %d", len(resp.Services), len(services))
	}

	// Verify service names are present
	serviceNames := make(map[string]bool)
	for _, svc := range resp.Services {
		serviceNames[svc.ServiceName] = true
	}

	for _, expected := range services {
		if !serviceNames[expected.name] {
			t.Errorf("ListServices() missing service %s", expected.name)
		}
	}
}

func TestService_GetConfig(t *testing.T) {
	config := &Config{
		Domain:                "test.example.com",
		Email:                 "test@example.com",
		DNSProvider:           pb.DNSProvider_ROUTE53,
		SSLDirectory:          "/test/ssl",
		BackupDirectory:       "/test/backup",
		RenewalWarningDays:    15,
		RenewalCriticalDays:   3,
		AutoRenewalEnabled:    false,
		AutoDeploymentEnabled: true,
		NotificationWebhooks:  []string{"https://webhook.example.com"},
		DNSConfiguration:      map[string]string{"region": "us-west-2"},
	}

	service := NewService(config)
	ctx := context.Background()

	resp, err := service.GetConfig(ctx, &emptypb.Empty{})
	if err != nil {
		t.Fatalf("GetConfig() error = %v", err)
	}

	if resp.Domain != config.Domain {
		t.Errorf("GetConfig() Domain = %v, want %v", resp.Domain, config.Domain)
	}
	if resp.Email != config.Email {
		t.Errorf("GetConfig() Email = %v, want %v", resp.Email, config.Email)
	}
	if resp.DnsProvider != config.DNSProvider {
		t.Errorf("GetConfig() DnsProvider = %v, want %v", resp.DnsProvider, config.DNSProvider)
	}
	if resp.RenewalWarningDays != config.RenewalWarningDays {
		t.Errorf("GetConfig() RenewalWarningDays = %v, want %v", resp.RenewalWarningDays, config.RenewalWarningDays)
	}
	if resp.RenewalCriticalDays != config.RenewalCriticalDays {
		t.Errorf("GetConfig() RenewalCriticalDays = %v, want %v", resp.RenewalCriticalDays, config.RenewalCriticalDays)
	}
	if resp.AutoRenewalEnabled != config.AutoRenewalEnabled {
		t.Errorf("GetConfig() AutoRenewalEnabled = %v, want %v", resp.AutoRenewalEnabled, config.AutoRenewalEnabled)
	}
	if resp.AutoDeploymentEnabled != config.AutoDeploymentEnabled {
		t.Errorf("GetConfig() AutoDeploymentEnabled = %v, want %v", resp.AutoDeploymentEnabled, config.AutoDeploymentEnabled)
	}
}

func TestService_GetMetrics(t *testing.T) {
	service := setupTestService()
	ctx := context.Background()

	// Register some services to affect metrics
	registerReq := &pb.RegisterServiceRequest{
		ServiceName: "metrics-test-service",
		ServiceType: "web",
		Endpoint:    "https://metrics.example.com",
	}
	_, err := service.RegisterService(ctx, registerReq)
	if err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}

	// Update some metrics manually
	service.metrics.mutex.Lock()
	service.metrics.RenewalsLast24h = 5
	service.metrics.DeploymentsLast24h = 3
	service.metrics.FailedOperations = 1
	service.metrics.AverageRenewalTime = 45.5
	service.metrics.mutex.Unlock()

	resp, err := service.GetMetrics(ctx, &emptypb.Empty{})
	if err != nil {
		t.Fatalf("GetMetrics() error = %v", err)
	}

	if resp.CertificatesManaged != 1 {
		t.Errorf("GetMetrics() CertificatesManaged = %v, want %v", resp.CertificatesManaged, 1)
	}
	if resp.ServicesRegistered != 1 {
		t.Errorf("GetMetrics() ServicesRegistered = %v, want %v", resp.ServicesRegistered, 1)
	}
	if resp.RenewalsLast24h != 5 {
		t.Errorf("GetMetrics() RenewalsLast24h = %v, want %v", resp.RenewalsLast24h, 5)
	}
	if resp.DeploymentsLast24h != 3 {
		t.Errorf("GetMetrics() DeploymentsLast24h = %v, want %v", resp.DeploymentsLast24h, 3)
	}
	if resp.FailedOperations != 1 {
		t.Errorf("GetMetrics() FailedOperations = %v, want %v", resp.FailedOperations, 1)
	}
	if resp.AverageRenewalTimeSeconds != 45.5 {
		t.Errorf("GetMetrics() AverageRenewalTimeSeconds = %v, want %v", resp.AverageRenewalTimeSeconds, 45.5)
	}
	if resp.UptimeSince == nil {
		t.Error("GetMetrics() UptimeSince is nil")
	}
}

func TestService_UpdateConfig(t *testing.T) {
	service := setupTestService()
	ctx := context.Background()

	updateReq := &pb.UpdateConfigRequest{
		UpdateFields: []string{"domain", "email"},
		Config: &pb.ConfigResponse{
			Domain: "updated.example.com",
			Email:  "updated@example.com",
		},
	}

	_, err := service.UpdateConfig(ctx, updateReq)
	if err != nil {
		t.Fatalf("UpdateConfig() error = %v", err)
	}

	// Verify configuration was updated
	if service.config.Domain != "updated.example.com" {
		t.Errorf("Config.Domain was not updated, got %v", service.config.Domain)
	}
	if service.config.Email != "updated@example.com" {
		t.Errorf("Config.Email was not updated, got %v", service.config.Email)
	}
}

func TestService_RenewCertificateDryRun(t *testing.T) {
	service := setupTestService()
	ctx := context.Background()

	req := &pb.RenewCertificateRequest{
		Domain:       "test.example.com",
		ForceRenewal: false,
		DryRun:       true,
	}

	resp, err := service.RenewCertificate(ctx, req)
	if err != nil {
		t.Fatalf("RenewCertificate() error = %v", err)
	}

	if !resp.Success {
		t.Errorf("RenewCertificate() success = %v, want %v", resp.Success, true)
	}
	if !contains([]string{resp.Message}, "Dry run") {
		t.Errorf("RenewCertificate() message should mention dry run, got %v", resp.Message)
	}
	if resp.RenewedAt == nil {
		t.Error("RenewCertificate() RenewedAt is nil")
	}
}

func TestService_DeployCertificate(t *testing.T) {
	service := setupTestService()
	ctx := context.Background()

	// Register a test service first
	registerReq := &pb.RegisterServiceRequest{
		ServiceName: "deploy-test",
		ServiceType: "web",
		Endpoint:    "https://deploy.example.com",
	}
	_, err := service.RegisterService(ctx, registerReq)
	if err != nil {
		t.Fatalf("RegisterService() error = %v", err)
	}

	req := &pb.DeployCertificateRequest{
		Domain:         "test.example.com",
		TargetServices: []string{"deploy-test"},
		HotReload:      true,
	}

	resp, err := service.DeployCertificate(ctx, req)
	if err != nil {
		t.Fatalf("DeployCertificate() error = %v", err)
	}

	if !resp.Success {
		t.Errorf("DeployCertificate() success = %v, want %v", resp.Success, true)
	}
	if len(resp.Results) != 1 {
		t.Errorf("DeployCertificate() results count = %v, want %v", len(resp.Results), 1)
	}
	if resp.DeployedAt == nil {
		t.Error("DeployCertificate() DeployedAt is nil")
	}

	// Verify deployment result
	result := resp.Results[0]
	if result.ServiceName != "deploy-test" {
		t.Errorf("DeploymentResult.ServiceName = %v, want %v", result.ServiceName, "deploy-test")
	}
	if !result.Success {
		t.Errorf("DeploymentResult.Success = %v, want %v", result.Success, true)
	}
	if !result.Reloaded {
		t.Errorf("DeploymentResult.Reloaded = %v, want %v", result.Reloaded, true)
	}
}

func TestService_ReloadCertificate(t *testing.T) {
	service := setupTestService()
	ctx := context.Background()

	// Register test services
	serviceNames := []string{"reload-test-1", "reload-test-2"}
	for _, name := range serviceNames {
		registerReq := &pb.RegisterServiceRequest{
			ServiceName: name,
			ServiceType: "web",
			Endpoint:    "https://" + name + ".example.com",
		}
		_, err := service.RegisterService(ctx, registerReq)
		if err != nil {
			t.Fatalf("RegisterService() error = %v", err)
		}
	}

	req := &pb.ReloadCertificateRequest{
		ServiceNames: serviceNames,
	}

	resp, err := service.ReloadCertificate(ctx, req)
	if err != nil {
		t.Fatalf("ReloadCertificate() error = %v", err)
	}

	if !resp.Success {
		t.Errorf("ReloadCertificate() success = %v, want %v", resp.Success, true)
	}
	if len(resp.Results) != len(serviceNames) {
		t.Errorf("ReloadCertificate() results count = %v, want %v", len(resp.Results), len(serviceNames))
	}

	// Verify each result
	for i, result := range resp.Results {
		expectedName := serviceNames[i]
		if result.ServiceName != expectedName {
			t.Errorf("ReloadResult[%d].ServiceName = %v, want %v", i, result.ServiceName, expectedName)
		}
		if !result.Success {
			t.Errorf("ReloadResult[%d].Success = %v, want %v", i, result.Success, true)
		}
		if result.ReloadTime == nil {
			t.Errorf("ReloadResult[%d].ReloadTime is nil", i)
		}
	}
}

// Helper functions

func setupTestService() *Service {
	config := &Config{
		Domain:              "test.example.com",
		Email:               "test@example.com",
		DNSProvider:         pb.DNSProvider_CLOUDFLARE,
		SSLDirectory:        "/tmp/test-ssl",
		BackupDirectory:     "/tmp/test-backup",
		RenewalWarningDays:  30,
		RenewalCriticalDays: 7,
	}
	return NewService(config)
}

func setupTestCertificate(t *testing.T, sslDir string) {
	// Create SSL directory
	err := os.MkdirAll(sslDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create SSL directory: %v", err)
	}

	// Create a test certificate (self-signed)
	certPath := filepath.Join(sslDir, "privycs.crt")
	keyPath := filepath.Join(sslDir, "privycs.key")

	// Create mock certificate content (PEM format)
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName: "test.example.com",
		},
		NotBefore:   time.Now(),
		NotAfter:    time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:    x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:    []string{"test.example.com", "*.test.example.com"},
	}

	certPEM := `-----BEGIN CERTIFICATE-----
MIIBkTCB+wIJAMlyFqk69v+9MA0GCSqGSIb3DQEBCwUAMBQxEjAQBgNVBAMMCXRl
c3QuY29tMB4XDTI0MDEwMTAwMDAwMFoXDTI1MDEwMTAwMDAwMFowFDESMBAGA1UE
AwwJdGVzdC5jb20wXDANBgkqhkiG9w0BAQEFAANLADCBhwKBgQDK5h1v1K2Mv1qH
+Qf4g5j6k2l3m4n5o6p7q8r9s0t1u2v3w4x5y6z7A0B1C2D3E4F5G6H7I8J9K0L1
M2N3O4P5Q6R7S8T9U0V1W2X3Y4Z5a6b7c8d9e0f1g2h3i4j5k6l7m8n9o0p1q2r3
s4t5u6v7w8x9y0z1A2B3C4D5E6F7G8H9I0J1K2L3M4N5O6P7Q8R9S0T1U2V3W4X5
Y6Z7QIDAQABMA0GCSqGSIb3DQEBCwUAA0EAk5j6l2m3n4o5p6q7r8s9t0u1v2w3
x4y5z6A7B8C9D0E1F2G3H4I5J6K7L8M9N0O1P2Q3R4S5T6U7V8W9X0Y1Z2a3b4c5
d6e7f8g9h0i1j2k3l4m5n6o7p8q9r0s1t2u3v4w5x6y7z8A9B0C1D2E3F4G5H6I7
J8K9L0M1N2O3P4Q5R6S7T8U9V0W1X2Y3Z4a5b6c7d8e9f0g1h2i3j4k5l6m7n8o9
p0q1r2s3t4u5v6w7x8y9z0==
-----END CERTIFICATE-----`

	keyPEM := `-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC1y2O3n4o5p6q7
r8s9t0u1v2w3x4y5z6A7B8C9D0E1F2G3H4I5J6K7L8M9N0O1P2Q3R4S5T6U7V8W9
X0Y1Z2a3b4c5d6e7f8g9h0i1j2k3l4m5n6o7p8q9r0s1t2u3v4w5x6y7z8A9B0C1
D2E3F4G5H6I7J8K9L0M1N2O3P4Q5R6S7T8U9V0W1X2Y3Z4a5b6c7d8e9f0g1h2i3
j4k5l6m7n8o9p0q1r2s3t4u5v6w7x8y9z0QIDAQABAoIBABr6h4i5j6k7l8m9n0o1
p2q3r4s5t6u7v8w9x0y1z2a3b4c5d6e7f8g9h0i1j2k3l4m5n6o7p8q9r0s1t2u3
v4w5x6y7z8a9b0c1d2e3f4g5h6i7j8k9l0m1n2o3p4q5r6s7t8u9v0w1x2y3z4a5
b6c7d8e9f0g1h2i3j4k5l6m7n8o9p0q1r2s3t4u5v6w7x8y9z0QJBAMFyN2O3p4q5
r6s7t8u9v0w1x2y3z4a5b6c7d8e9f0g1h2i3j4k5l6m7n8o9p0q1r2s3t4u5v6w7
x8y9z0a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6ECQQDy
h0i1j2k3l4m5n6o7p8q9r0s1t2u3v4w5x6y7z8a9b0c1d2e3f4g5h6i7j8k9l0m1
n2o3p4q5r6s7t8u9v0w1x2y3z4a5b6c7d8e9f0g1h2i3j4k5l6m7n8o9p0q1r2s3
t4u5v6w7x8y9z0AkEAvN2O3p4q5r6s7t8u9v0w1x2y3z4a5b6c7d8e9f0g1h2i3
j4k5l6m7n8o9p0q1r2s3t4u5v6w7x8y9z0a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5
p6q7r8s9t0u1v2w3x4y5z6ECQQC0o1p2q3r4s5t6u7v8w9x0y1z2a3b4c5d6e7f8
g9h0i1j2k3l4m5n6o7p8q9r0s1t2u3v4w5x6y7z8a9b0c1d2e3f4g5h6i7j8k9l0
m1n2o3p4q5r6s7t8u9v0w1x2y3z4a5b6c7d8e9f0g1h2i3AkEAo6p7q8r9s0t1u2
v3w4x5y6z7a8b9c0d1e2f3g4h5i6j7k8l9m0n1o2p3q4r5s6t7u8v9w0x1y2z3a4
b5c6d7e8f9g0h1i2j3k4l5m6n7o8p9q0r1s2t3u4v5w6x7y8z9a0b1c2d3e4f5g6
h7i8j9k0l1m2n3o4p5q6r7s8t9u0v1w2x3y4z5==
-----END PRIVATE KEY-----`

	err = os.WriteFile(certPath, []byte(certPEM), 0644)
	if err != nil {
		t.Fatalf("Failed to create test certificate: %v", err)
	}

	err = os.WriteFile(keyPath, []byte(keyPEM), 0644)
	if err != nil {
		t.Fatalf("Failed to create test key: %v", err)
	}
}

func cleanupTestCertificate(sslDir string) {
	os.RemoveAll(sslDir)
}
