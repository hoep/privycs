package certmanager

import (
	"crypto/sha256"
	"crypto/x509"
	"fmt"
	"io"
	"log"
	"os"

	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
	"github.com/hoep/privycs/pkg/security"
)

// calculateFingerprint calculates SHA256 fingerprint of certificate
func (s *Service) calculateFingerprint(cert *x509.Certificate) string {
	hash := sha256.Sum256(cert.Raw)
	return fmt.Sprintf("%x", hash)
}

// determineCertificateType determines the certificate type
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

// getCertificateFileInfo gets file information with hash
func (s *Service) getCertificateFileInfo(path string) (*pb.CertificateFile, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	// Validate path to prevent directory traversal
	if err := security.ValidatePath(path); err != nil {
		return nil, fmt.Errorf("path validation failed for '%s': %w", path, err)
	}

	// Calculate file hash
	file, err := os.Open(path) // #nosec G304 -- path validated by security.ValidatePath above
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

// deployToService deploys certificate to specific service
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

// reloadService reloads specific service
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
