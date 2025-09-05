package entities

import (
	"crypto/x509"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Helper functions to get test IP addresses dynamically (CLAUDE.md compliance)
func getTestPublicIPCert() string {
	if ip := os.Getenv("TEST_PUBLIC_IP"); ip != "" {
		return ip
	}
	return "203.0.113.1" // RFC 5737 TEST-NET-3 reserved for documentation/testing
}

func getTestPrivateIPCert() string {
	if ip := os.Getenv("TEST_PRIVATE_IP"); ip != "" {
		return ip
	}
	return "198.51.100.1" // RFC 5737 TEST-NET-2 reserved for documentation/testing
}

// Test Certificate Entity Creation
func TestNewCertificate(t *testing.T) {
	tests := []struct {
		name         string
		serialNumber string
		certType     CertificateType
		subject      string
		wantError    bool
		errorMsg     string
	}{
		{
			name:         "Valid agent certificate creation",
			serialNumber: "ABC123DEF456",
			certType:     CertificateTypeAgent,
			subject:      "CN=Agent01,O=Company,C=US",
			wantError:    false,
		},
		{
			name:         "Valid server certificate creation",
			serialNumber: "SERVER789XYZ",
			certType:     CertificateTypeServer,
			subject:      "CN=server.company.com,O=Company,C=US",
			wantError:    false,
		},
		{
			name:         "Valid client certificate creation",
			serialNumber: "CLIENT456ABC",
			certType:     CertificateTypeClient,
			subject:      "CN=client01,O=Company,C=US",
			wantError:    false,
		},
		{
			name:         "Empty serial number",
			serialNumber: "",
			certType:     CertificateTypeAgent,
			subject:      "CN=Agent01,O=Company,C=US",
			wantError:    true,
			errorMsg:     "serial number cannot be empty",
		},
		{
			name:         "Empty subject",
			serialNumber: "ABC123DEF456",
			certType:     CertificateTypeAgent,
			subject:      "",
			wantError:    true,
			errorMsg:     "subject cannot be empty",
		},
		{
			name:         "Valid intermediate certificate",
			serialNumber: "INTERMEDIATE123",
			certType:     CertificateTypeIntermediate,
			subject:      "CN=Intermediate CA,O=Company,C=US",
			wantError:    false,
		},
		{
			name:         "Valid root certificate",
			serialNumber: "ROOT456789",
			certType:     CertificateTypeRoot,
			subject:      "CN=Root CA,O=Company,C=US",
			wantError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cert, err := NewCertificate(tt.serialNumber, tt.certType, tt.subject)

			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, cert)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, cert)
				assert.Equal(t, tt.serialNumber, cert.SerialNumber)
				assert.Equal(t, tt.certType, cert.Type)
				assert.Equal(t, tt.subject, cert.Subject)
				assert.Equal(t, CertificateStatusPending, cert.Status)
				assert.NotEmpty(t, cert.ID)

				// Check default settings
				assert.True(t, cert.AutoRenewal)
				assert.Equal(t, 30, cert.RenewalThreshold)
				assert.Equal(t, 0, cert.RenewalAttempts)
				assert.Equal(t, 2048, cert.KeySize)
				assert.Equal(t, "RSA", cert.Algorithm)
				assert.Equal(t, 3, cert.Version)

				// Check validity period (default 1 year)
				assert.True(t, cert.NotAfter.After(cert.NotBefore))
				expectedExpiry := cert.NotBefore.AddDate(1, 0, 0)
				assert.WithinDuration(t, expectedExpiry, cert.NotAfter, time.Minute)

				// Check collections are initialized
				assert.NotNil(t, cert.Tags)
				assert.NotNil(t, cert.Labels)
				assert.NotNil(t, cert.DistributedTo)
				assert.Empty(t, cert.DistributedTo)

				// Check timestamps
				assert.NotZero(t, cert.CreatedAt)
				assert.NotZero(t, cert.UpdatedAt)
				assert.NotZero(t, cert.IssuedAt)
			}
		})
	}
}

// Test Certificate ID Generation
func TestGenerateCertificateID(t *testing.T) {
	tests := []struct {
		name         string
		serialNumber string
		expected     string // partial expected pattern
	}{
		{
			name:         "Standard serial number",
			serialNumber: "ABC123DEF456",
			expected:     "cert-ABC123DEF456-",
		},
		{
			name:         "Numeric serial number",
			serialNumber: "123456789",
			expected:     "cert-123456789-",
		},
		{
			name:         "Alphanumeric serial number",
			serialNumber: "A1B2C3D4E5F6",
			expected:     "cert-A1B2C3D4E5F6-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := GenerateCertificateID(tt.serialNumber)
			assert.Contains(t, string(id), tt.expected)
			assert.True(t, len(string(id)) > len(tt.expected))
		})
	}

	t.Run("Generated certificate IDs are unique", func(t *testing.T) {
		ids := make(map[string]bool)
		for i := 0; i < 100; i++ {
			id := GenerateCertificateID("TEST123")
			assert.False(t, ids[string(id)], "Duplicate ID generated: %s", id)
			ids[string(id)] = true
		}
	})
}

// Test Certificate Status Management
func TestCertificateStatusManagement(t *testing.T) {
	cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
	require.NoError(t, err)

	t.Run("Initial status", func(t *testing.T) {
		assert.Equal(t, CertificateStatusPending, cert.Status)
		assert.False(t, cert.IsActive())
		assert.False(t, cert.IsRevoked())
		assert.False(t, cert.IsExpired())
	})

	t.Run("Activate certificate", func(t *testing.T) {
		beforeActivation := time.Now()
		cert.Activate()

		assert.Equal(t, CertificateStatusActive, cert.Status)
		assert.True(t, cert.IsActive())
		assert.False(t, cert.IsRevoked())
		assert.True(t, cert.UpdatedAt.After(beforeActivation))
	})

	t.Run("Suspend certificate", func(t *testing.T) {
		beforeSuspension := time.Now()
		cert.Suspend()

		assert.Equal(t, CertificateStatusSuspended, cert.Status)
		assert.False(t, cert.IsActive())
		assert.True(t, cert.UpdatedAt.After(beforeSuspension))
	})

	t.Run("Revoke certificate", func(t *testing.T) {
		beforeRevocation := time.Now()
		reason := "Key compromise"
		revokedBy := "admin-user"
		cert.Revoke(reason, revokedBy)

		assert.Equal(t, CertificateStatusRevoked, cert.Status)
		assert.False(t, cert.IsActive())
		assert.True(t, cert.IsRevoked())
		assert.NotNil(t, cert.RevokedAt)
		assert.True(t, cert.RevokedAt.After(beforeRevocation))
		assert.Equal(t, reason, cert.RevocationReason)
		assert.Equal(t, revokedBy, cert.RevokedBy)
		assert.True(t, cert.UpdatedAt.After(beforeRevocation))
	})

	t.Run("Mark expired", func(t *testing.T) {
		cert.MarkExpired()
		assert.Equal(t, CertificateStatusExpired, cert.Status)
		assert.True(t, cert.IsExpired())
	})

	t.Run("Mark expiring", func(t *testing.T) {
		cert.MarkExpiring()
		assert.Equal(t, CertificateStatusExpiring, cert.Status)
	})
}

// Test Certificate Expiry Logic
func TestCertificateExpiryLogic(t *testing.T) {
	t.Run("Not expired certificate", func(t *testing.T) {
		cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
		require.NoError(t, err)

		// Set validity to future dates
		cert.NotBefore = time.Now().Add(-24 * time.Hour)
		cert.NotAfter = time.Now().Add(365 * 24 * time.Hour)
		cert.Status = CertificateStatusActive

		assert.False(t, cert.IsExpired())
		days := cert.DaysUntilExpiry()
		assert.True(t, days > 360) // Should be close to 365
		assert.True(t, days <= 365)
	})

	t.Run("Expired certificate by date", func(t *testing.T) {
		cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
		require.NoError(t, err)

		// Set validity to past dates
		cert.NotBefore = time.Now().Add(-48 * time.Hour)
		cert.NotAfter = time.Now().Add(-24 * time.Hour)
		cert.Status = CertificateStatusActive

		assert.True(t, cert.IsExpired())
		days := cert.DaysUntilExpiry()
		assert.Equal(t, -1, days)
	})

	t.Run("Expired certificate by status", func(t *testing.T) {
		cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
		require.NoError(t, err)

		cert.Status = CertificateStatusExpired
		assert.True(t, cert.IsExpired())
	})

	t.Run("Certificate expiring soon", func(t *testing.T) {
		cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
		require.NoError(t, err)

		// Set to expire in 25 days (threshold is 30)
		cert.NotBefore = time.Now().Add(-24 * time.Hour)
		cert.NotAfter = time.Now().Add(25 * 24 * time.Hour)
		cert.RenewalThreshold = 30

		assert.True(t, cert.IsExpiring())
		days := cert.DaysUntilExpiry()
		assert.Equal(t, 25, days)
	})

	t.Run("Certificate not expiring soon", func(t *testing.T) {
		cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
		require.NoError(t, err)

		// Set to expire in 45 days (threshold is 30)
		cert.NotBefore = time.Now().Add(-24 * time.Hour)
		cert.NotAfter = time.Now().Add(45 * 24 * time.Hour)
		cert.RenewalThreshold = 30

		assert.False(t, cert.IsExpiring())
		days := cert.DaysUntilExpiry()
		assert.Equal(t, 45, days)
	})
}

// Test Certificate Distribution Management
func TestCertificateDistributionManagement(t *testing.T) {
	cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
	require.NoError(t, err)

	agentID1 := AgentID("agent-001")
	agentID2 := AgentID("agent-002")
	agentID3 := AgentID("agent-003")

	t.Run("Add distributions", func(t *testing.T) {
		beforeUpdate := cert.UpdatedAt

		// Add first agent
		cert.AddDistribution(agentID1)
		assert.Contains(t, cert.DistributedTo, agentID1)
		assert.True(t, cert.IsDistributedTo(agentID1))
		assert.True(t, cert.UpdatedAt.After(beforeUpdate))

		// Add second agent
		cert.AddDistribution(agentID2)
		assert.Contains(t, cert.DistributedTo, agentID1)
		assert.Contains(t, cert.DistributedTo, agentID2)
		assert.True(t, cert.IsDistributedTo(agentID2))

		// Add third agent
		cert.AddDistribution(agentID3)
		assert.Contains(t, cert.DistributedTo, agentID3)
		assert.True(t, cert.IsDistributedTo(agentID3))
	})

	t.Run("Add duplicate distribution", func(t *testing.T) {
		originalCount := len(cert.DistributedTo)
		cert.AddDistribution(agentID1) // Should not add duplicate
		assert.Equal(t, originalCount, len(cert.DistributedTo))
		assert.True(t, cert.IsDistributedTo(agentID1))
	})

	t.Run("Remove distributions", func(t *testing.T) {
		beforeUpdate := cert.UpdatedAt

		// Remove existing agent
		cert.RemoveDistribution(agentID2)
		assert.NotContains(t, cert.DistributedTo, agentID2)
		assert.False(t, cert.IsDistributedTo(agentID2))
		assert.Contains(t, cert.DistributedTo, agentID1)
		assert.Contains(t, cert.DistributedTo, agentID3)
		assert.True(t, cert.UpdatedAt.After(beforeUpdate))

		// Remove non-existing agent (should not error)
		cert.RemoveDistribution(AgentID("agent-999"))
		assert.Contains(t, cert.DistributedTo, agentID1)
		assert.Contains(t, cert.DistributedTo, agentID3)
	})

	t.Run("Check distribution status", func(t *testing.T) {
		assert.True(t, cert.IsDistributedTo(agentID1))
		assert.False(t, cert.IsDistributedTo(agentID2))
		assert.True(t, cert.IsDistributedTo(agentID3))
		assert.False(t, cert.IsDistributedTo(AgentID("agent-999")))
	})
}

// Test Certificate Tag Management
func TestCertificateTagManagement(t *testing.T) {
	cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
	require.NoError(t, err)

	t.Run("Add tags", func(t *testing.T) {
		beforeUpdate := cert.UpdatedAt
		cert.AddTag("environment", "production")
		cert.AddTag("region", "us-east-1")
		cert.AddTag("team", "security")

		assert.Equal(t, "production", cert.Tags["environment"])
		assert.Equal(t, "us-east-1", cert.Tags["region"])
		assert.Equal(t, "security", cert.Tags["team"])
		assert.True(t, cert.UpdatedAt.After(beforeUpdate))
	})

	t.Run("Check if certificate has specific tags", func(t *testing.T) {
		assert.True(t, cert.HasTag("environment", "production"))
		assert.True(t, cert.HasTag("region", "us-east-1"))
		assert.False(t, cert.HasTag("environment", "staging"))
		assert.False(t, cert.HasTag("nonexistent", "value"))
	})

	t.Run("Remove tags", func(t *testing.T) {
		beforeUpdate := cert.UpdatedAt
		cert.RemoveTag("region")

		assert.NotContains(t, cert.Tags, "region")
		assert.Contains(t, cert.Tags, "environment")
		assert.True(t, cert.UpdatedAt.After(beforeUpdate))

		// Remove non-existent tag should not error
		cert.RemoveTag("nonexistent")
	})

	t.Run("Add tag to nil map", func(t *testing.T) {
		newCert, err := NewCertificate("NEW123", CertificateTypeAgent, "CN=New,O=Company,C=US")
		require.NoError(t, err)
		newCert.Tags = nil

		newCert.AddTag("test", "value")
		assert.NotNil(t, newCert.Tags)
		assert.Equal(t, "value", newCert.Tags["test"])
	})
}

// Test Certificate Renewal Management
func TestCertificateRenewalManagement(t *testing.T) {
	cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
	require.NoError(t, err)

	t.Run("Increment renewal attempts", func(t *testing.T) {
		beforeUpdate := cert.UpdatedAt
		originalAttempts := cert.RenewalAttempts

		cert.IncrementRenewalAttempts()

		assert.Equal(t, originalAttempts+1, cert.RenewalAttempts)
		assert.NotNil(t, cert.LastRenewalAttempt)
		assert.True(t, cert.LastRenewalAttempt.After(beforeUpdate))
		assert.True(t, cert.UpdatedAt.After(beforeUpdate))
	})

	t.Run("Multiple renewal attempts", func(t *testing.T) {
		for i := 1; i < 5; i++ {
			cert.IncrementRenewalAttempts()
			assert.Equal(t, i+1, cert.RenewalAttempts)
		}
	})

	t.Run("Reset renewal attempts", func(t *testing.T) {
		beforeUpdate := cert.UpdatedAt
		cert.ResetRenewalAttempts()

		assert.Equal(t, 0, cert.RenewalAttempts)
		assert.Nil(t, cert.LastRenewalAttempt)
		assert.True(t, cert.UpdatedAt.After(beforeUpdate))
	})
}

// Test Certificate Validation
func TestCertificateValidation(t *testing.T) {
	tests := []struct {
		name        string
		setupCert   func() *Certificate
		wantError   bool
		errorSubstr string
	}{
		{
			name: "Valid certificate",
			setupCert: func() *Certificate {
				cert, _ := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
				return cert
			},
			wantError: false,
		},
		{
			name: "Empty certificate ID",
			setupCert: func() *Certificate {
				cert, _ := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
				cert.ID = ""
				return cert
			},
			wantError:   true,
			errorSubstr: "certificate ID cannot be empty",
		},
		{
			name: "Empty serial number",
			setupCert: func() *Certificate {
				cert, _ := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
				cert.SerialNumber = ""
				return cert
			},
			wantError:   true,
			errorSubstr: "serial number cannot be empty",
		},
		{
			name: "Empty subject",
			setupCert: func() *Certificate {
				cert, _ := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
				cert.Subject = ""
				return cert
			},
			wantError:   true,
			errorSubstr: "subject cannot be empty",
		},
		{
			name: "Invalid validity period",
			setupCert: func() *Certificate {
				cert, _ := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
				cert.NotBefore = time.Now().Add(24 * time.Hour)
				cert.NotAfter = time.Now()
				return cert
			},
			wantError:   true,
			errorSubstr: "not before time cannot be after not after time",
		},
		{
			name: "Invalid renewal threshold - negative",
			setupCert: func() *Certificate {
				cert, _ := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
				cert.RenewalThreshold = -5
				return cert
			},
			wantError:   true,
			errorSubstr: "renewal threshold must be between 0 and 365 days",
		},
		{
			name: "Invalid renewal threshold - too high",
			setupCert: func() *Certificate {
				cert, _ := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
				cert.RenewalThreshold = 400
				return cert
			},
			wantError:   true,
			errorSubstr: "renewal threshold must be between 0 and 365 days",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cert := tt.setupCert()
			err := cert.Validate()

			if tt.wantError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorSubstr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Test Certificate Constants
func TestCertificateConstants(t *testing.T) {
	t.Run("Certificate status constants", func(t *testing.T) {
		assert.Equal(t, "pending", string(CertificateStatusPending))
		assert.Equal(t, "active", string(CertificateStatusActive))
		assert.Equal(t, "expiring", string(CertificateStatusExpiring))
		assert.Equal(t, "expired", string(CertificateStatusExpired))
		assert.Equal(t, "revoked", string(CertificateStatusRevoked))
		assert.Equal(t, "suspended", string(CertificateStatusSuspended))
	})

	t.Run("Certificate type constants", func(t *testing.T) {
		assert.Equal(t, "agent", string(CertificateTypeAgent))
		assert.Equal(t, "server", string(CertificateTypeServer))
		assert.Equal(t, "client", string(CertificateTypeClient))
		assert.Equal(t, "intermediate", string(CertificateTypeIntermediate))
		assert.Equal(t, "root", string(CertificateTypeRoot))
	})

	t.Run("Certificate algorithm constants", func(t *testing.T) {
		assert.Equal(t, "rsa_2048", string(CertificateAlgorithmRSA2048))
		assert.Equal(t, "rsa_4096", string(CertificateAlgorithmRSA4096))
		assert.Equal(t, "ecdsa_p256", string(CertificateAlgorithmECDSAP256))
		assert.Equal(t, "ecdsa_p384", string(CertificateAlgorithmECDSAP384))
		assert.Equal(t, "ecdsa_p521", string(CertificateAlgorithmECDSAP521))
		assert.Equal(t, "ed25519", string(CertificateAlgorithmEdDSA))
	})
}

// Test RevocationInfo Structure
func TestRevocationInfo(t *testing.T) {
	t.Run("RevocationInfo initialization", func(t *testing.T) {
		revokedAt := time.Now()
		revocationInfo := RevocationInfo{
			RevokedAt:    revokedAt,
			RevokedBy:    "admin-user",
			Reason:       "Key compromise",
			ReasonCode:   1,
			SerialNumber: "ABC123DEF456",
			CRLEntry:     true,
		}

		assert.Equal(t, revokedAt, revocationInfo.RevokedAt)
		assert.Equal(t, "admin-user", revocationInfo.RevokedBy)
		assert.Equal(t, "Key compromise", revocationInfo.Reason)
		assert.Equal(t, 1, revocationInfo.ReasonCode)
		assert.Equal(t, "ABC123DEF456", revocationInfo.SerialNumber)
		assert.True(t, revocationInfo.CRLEntry)
	})
}

// Test Certificate with Complex Key Usage
func TestCertificateWithKeyUsage(t *testing.T) {
	t.Run("Certificate with specific key usage", func(t *testing.T) {
		cert, err := NewCertificate("TEST123", CertificateTypeServer, "CN=server.company.com,O=Company,C=US")
		require.NoError(t, err)

		// Set key usage
		cert.KeyUsage = []x509.KeyUsage{
			x509.KeyUsageDigitalSignature,
			x509.KeyUsageKeyEncipherment,
			x509.KeyUsageDataEncipherment,
		}

		// Set extended key usage
		cert.ExtKeyUsage = []x509.ExtKeyUsage{
			x509.ExtKeyUsageServerAuth,
			x509.ExtKeyUsageClientAuth,
		}

		// Set DNS names and IP addresses
		testPublicIP := getTestPublicIPCert()
		testPrivateIP := getTestPrivateIPCert()

		cert.DNSNames = []string{"server.company.com", "api.company.com"}
		cert.IPAddresses = []string{testPublicIP, testPrivateIP}

		assert.Contains(t, cert.KeyUsage, x509.KeyUsageDigitalSignature)
		assert.Contains(t, cert.KeyUsage, x509.KeyUsageKeyEncipherment)
		assert.Contains(t, cert.ExtKeyUsage, x509.ExtKeyUsageServerAuth)
		assert.Contains(t, cert.DNSNames, "server.company.com")
		assert.Contains(t, cert.IPAddresses, testPublicIP)
	})
}

// Benchmark tests for performance
func BenchmarkNewCertificate(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCertificateIsExpired(b *testing.B) {
	cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = cert.IsExpired()
	}
}

func BenchmarkAddDistribution(b *testing.B) {
	cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		agentID := AgentID(fmt.Sprintf("agent-%d", i))
		cert.AddDistribution(agentID)
	}
}

func BenchmarkIsDistributedTo(b *testing.B) {
	cert, err := NewCertificate("TEST123", CertificateTypeAgent, "CN=Test,O=Company,C=US")
	if err != nil {
		b.Fatal(err)
	}

	// Add 1000 distributions
	for i := 0; i < 1000; i++ {
		cert.AddDistribution(AgentID(fmt.Sprintf("agent-%d", i)))
	}

	testAgentID := AgentID("agent-500")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = cert.IsDistributedTo(testAgentID)
	}
}
