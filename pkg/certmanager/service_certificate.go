package certmanager

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/hoep/privycs/pkg/certmanager/proto"
	"github.com/hoep/privycs/pkg/security"
)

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

	// Validate path to prevent directory traversal
	if err := security.ValidatePathWithBase(certPath, s.config.SSLDirectory); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid certificate path: %v", err)
	}

	// Read and parse certificate
	certData, err := os.ReadFile(certPath) // #nosec G304 -- path validated by security.ValidatePathWithBase above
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
	certStatus := &pb.CertificateStatus{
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

		certStatus.Files = files
	}

	return certStatus, nil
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
