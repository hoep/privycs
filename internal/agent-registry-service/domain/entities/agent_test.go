package entities

import (
	"crypto/x509"
	"net"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Helper function to get test IP addresses dynamically (CLAUDE.md compliance)
func getTestPublicIP() string {
	if ip := os.Getenv("TEST_PUBLIC_IP"); ip != "" {
		return ip
	}
	return "203.0.113.1" // RFC 5737 TEST-NET-3 reserved for documentation/testing
}

func getTestPrivateIP() string {
	if ip := os.Getenv("TEST_PRIVATE_IP"); ip != "" {
		return ip
	}
	return "198.51.100.1" // RFC 5737 TEST-NET-2 reserved for documentation/testing
}

func getTestGatewayIP() string {
	if ip := os.Getenv("TEST_GATEWAY_IP"); ip != "" {
		return ip
	}
	return "198.51.100.254" // RFC 5737 TEST-NET-2 reserved for documentation/testing
}

// Test Agent Entity Creation
func TestNewAgent(t *testing.T) {
	tests := []struct {
		name        string
		agentName   string
		agentType   string
		environment string
		platform    Platform
		wantError   bool
	}{
		{
			name:        "Valid agent creation",
			agentName:   "Test Agent",
			agentType:   string(AgentTypeVPN),
			environment: "production",
			platform: Platform{
				OS:           "Linux",
				Architecture: "x86_64",
				Version:      "20.04",
				Kernel:       "5.4.0",
				Distribution: "Ubuntu",
			},
			wantError: false,
		},
		{
			name:        "Valid gateway agent",
			agentName:   "Gateway Agent",
			agentType:   string(AgentTypeGateway),
			environment: "staging",
			platform: Platform{
				OS:           "Windows",
				Architecture: "x86_64",
				Version:      "10",
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent, err := NewAgent(tt.agentName, tt.agentType, tt.environment, tt.platform)

			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, agent)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, agent)
				assert.Equal(t, tt.agentName, agent.Name)
				assert.Equal(t, AgentType(tt.agentType), agent.Type)
				assert.Equal(t, tt.environment, agent.Environment)
				assert.Equal(t, tt.platform, agent.Platform)
				assert.Equal(t, AgentStatusRegistering, agent.Status)
				assert.Equal(t, HealthStatusUnknown, agent.Health)
				assert.NotEmpty(t, agent.ID)
				assert.NotZero(t, agent.RegisteredAt)
				assert.NotZero(t, agent.LastSeen)
				assert.NotZero(t, agent.LastUpdatedAt)
				assert.NotNil(t, agent.Tags)
				assert.NotNil(t, agent.Labels)
				assert.NotNil(t, agent.Location)
				assert.NotNil(t, agent.Configuration)
			}
		})
	}
}

// Test Agent ID Generation and String Representation
func TestAgentID(t *testing.T) {
	t.Run("AgentID string representation", func(t *testing.T) {
		id := AgentID("test-agent-123")
		assert.Equal(t, "test-agent-123", id.String())
	})

	t.Run("Generated agent IDs are unique", func(t *testing.T) {
		ids := make(map[string]bool)
		for i := 0; i < 100; i++ {
			id := generateAgentID()
			assert.False(t, ids[id], "Duplicate ID generated: %s", id)
			ids[id] = true
			assert.Contains(t, id, "agent-")
			assert.True(t, len(id) > 20) // Ensure reasonable length
		}
	})
}

// Test Agent Status Management
func TestAgentStatusManagement(t *testing.T) {
	agent, err := NewAgent("Test Agent", string(AgentTypeVPN), "test", Platform{})
	require.NoError(t, err)

	t.Run("Initial status", func(t *testing.T) {
		assert.Equal(t, AgentStatusRegistering, agent.Status)
		assert.False(t, agent.IsActive())
	})

	t.Run("Activate agent", func(t *testing.T) {
		beforeActivation := time.Now()
		agent.Activate()

		assert.Equal(t, AgentStatusActive, agent.Status)
		assert.True(t, agent.IsActive())
		assert.Equal(t, HealthStatusHealthy, agent.Health)
		assert.NotNil(t, agent.ActivatedAt)
		assert.True(t, agent.ActivatedAt.After(beforeActivation))
		assert.True(t, agent.LastUpdatedAt.After(beforeActivation))
	})

	t.Run("Suspend agent", func(t *testing.T) {
		beforeSuspension := time.Now()
		agent.Suspend()

		assert.Equal(t, AgentStatusSuspended, agent.Status)
		assert.False(t, agent.IsActive())
		assert.Equal(t, HealthStatusDegraded, agent.Health)
		assert.True(t, agent.LastUpdatedAt.After(beforeSuspension))
	})

	t.Run("Terminate agent", func(t *testing.T) {
		beforeTermination := time.Now()
		agent.Terminate()

		assert.Equal(t, AgentStatusTerminated, agent.Status)
		assert.False(t, agent.IsActive())
		assert.Equal(t, HealthStatusUnhealthy, agent.Health)
		assert.NotNil(t, agent.TerminatedAt)
		assert.True(t, agent.TerminatedAt.After(beforeTermination))
		assert.True(t, agent.LastUpdatedAt.After(beforeTermination))
	})
}

// Test Agent Health Management
func TestAgentHealthManagement(t *testing.T) {
	agent, err := NewAgent("Test Agent", string(AgentTypeVPN), "test", Platform{})
	require.NoError(t, err)

	tests := []struct {
		name       string
		health     HealthStatus
		wantHealth bool
	}{
		{"Healthy status", HealthStatusHealthy, true},
		{"Degraded status", HealthStatusDegraded, false},
		{"Unhealthy status", HealthStatusUnhealthy, false},
		{"Unknown status", HealthStatusUnknown, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			beforeUpdate := time.Now()
			agent.UpdateHealth(tt.health)

			assert.Equal(t, tt.health, agent.Health)
			assert.Equal(t, tt.wantHealth, agent.IsHealthy())
			assert.True(t, agent.LastUpdatedAt.After(beforeUpdate))
		})
	}
}

// Test Agent Last Seen Updates
func TestUpdateLastSeen(t *testing.T) {
	agent, err := NewAgent("Test Agent", string(AgentTypeVPN), "test", Platform{})
	require.NoError(t, err)

	originalLastSeen := agent.LastSeen
	originalLastUpdated := agent.LastUpdatedAt
	time.Sleep(10 * time.Millisecond) // Ensure time difference

	agent.UpdateLastSeen()

	assert.True(t, agent.LastSeen.After(originalLastSeen))
	assert.True(t, agent.LastUpdatedAt.After(originalLastUpdated))
}

// Test Agent Uptime Calculations
func TestGetUptime(t *testing.T) {
	agent, err := NewAgent("Test Agent", string(AgentTypeVPN), "test", Platform{})
	require.NoError(t, err)

	t.Run("Not activated agent", func(t *testing.T) {
		uptime := agent.GetUptime()
		assert.Equal(t, time.Duration(0), uptime)
	})

	t.Run("Recently activated agent", func(t *testing.T) {
		agent.Activate()
		time.Sleep(10 * time.Millisecond)

		uptime := agent.GetUptime()
		assert.True(t, uptime > 0)
		assert.True(t, uptime < time.Second) // Should be very small
	})

	t.Run("Terminated agent", func(t *testing.T) {
		activatedTime := time.Now().Add(-time.Hour)
		agent.ActivatedAt = &activatedTime

		terminatedTime := time.Now().Add(-30 * time.Minute)
		agent.TerminatedAt = &terminatedTime

		uptime := agent.GetUptime()
		expectedUptime := terminatedTime.Sub(activatedTime)
		assert.InDelta(t, expectedUptime.Seconds(), uptime.Seconds(), 1.0)
	})
}

// Test NetworkInfo Structure
func TestNetworkInfo(t *testing.T) {
	t.Run("NetworkInfo initialization", func(t *testing.T) {
		publicIP := getTestPublicIP()
		privateIP := getTestPrivateIP()

		networkInfo := NetworkInfo{
			PublicIP:    net.ParseIP(publicIP),
			PrivateIP:   net.ParseIP(privateIP),
			MACAddress:  "00:11:22:33:44:55",
			Interfaces:  []string{"eth0", "wg0"},
			Hostname:    "agent-01",
			FQDN:        "agent-01.vpn.company.com",
			ListenPorts: []int{51820, 443},
		}

		assert.Equal(t, publicIP, networkInfo.PublicIP.String())
		assert.Equal(t, privateIP, networkInfo.PrivateIP.String())
		assert.Equal(t, "00:11:22:33:44:55", networkInfo.MACAddress)
		assert.Contains(t, networkInfo.Interfaces, "eth0")
		assert.Contains(t, networkInfo.Interfaces, "wg0")
		assert.Equal(t, "agent-01", networkInfo.Hostname)
		assert.Equal(t, "agent-01.vpn.company.com", networkInfo.FQDN)
		assert.Contains(t, networkInfo.ListenPorts, 51820)
		assert.Contains(t, networkInfo.ListenPorts, 443)
	})
}

// Test Platform Structure
func TestPlatform(t *testing.T) {
	t.Run("Platform initialization", func(t *testing.T) {
		platform := Platform{
			OS:           "Linux",
			Architecture: "x86_64",
			Version:      "20.04",
			Kernel:       "5.4.0-66-generic",
			Distribution: "Ubuntu",
		}

		assert.Equal(t, "Linux", platform.OS)
		assert.Equal(t, "x86_64", platform.Architecture)
		assert.Equal(t, "20.04", platform.Version)
		assert.Equal(t, "5.4.0-66-generic", platform.Kernel)
		assert.Equal(t, "Ubuntu", platform.Distribution)
	})
}

// Test VersionInfo Structure
func TestVersionInfo(t *testing.T) {
	t.Run("VersionInfo initialization", func(t *testing.T) {
		versionInfo := VersionInfo{
			Version:       "1.2.3",
			BuildNumber:   "build-456",
			BuildDate:     "2024-01-15T10:30:00Z",
			UpdateVersion: "1.2.4-beta",
		}

		assert.Equal(t, "1.2.3", versionInfo.Version)
		assert.Equal(t, "build-456", versionInfo.BuildNumber)
		assert.Equal(t, "2024-01-15T10:30:00Z", versionInfo.BuildDate)
		assert.Equal(t, "1.2.4-beta", versionInfo.UpdateVersion)
	})
}

// Test Capabilities Structure
func TestCapabilities(t *testing.T) {
	t.Run("Capabilities initialization", func(t *testing.T) {
		capabilities := Capabilities{
			SupportedProtocols: []string{"WireGuard", "OpenVPN", "IKEv2"},
			Features:           []string{"NAT-T", "Split-Tunneling", "Kill-Switch"},
			MaxConnections:     1000,
			ResourceLimits:     map[string]string{"memory": "2GB", "cpu": "4 cores"},
			Extensions:         []string{"monitoring", "logging"},
		}

		assert.Contains(t, capabilities.SupportedProtocols, "WireGuard")
		assert.Contains(t, capabilities.Features, "NAT-T")
		assert.Equal(t, 1000, capabilities.MaxConnections)
		assert.Equal(t, "2GB", capabilities.ResourceLimits["memory"])
		assert.Contains(t, capabilities.Extensions, "monitoring")
	})
}

// Test CertificateInfo Structure
func TestCertificateInfo(t *testing.T) {
	t.Run("CertificateInfo initialization", func(t *testing.T) {
		notBefore := time.Now()
		notAfter := notBefore.Add(365 * 24 * time.Hour)

		certInfo := CertificateInfo{
			SerialNumber: "ABC123DEF456",
			Subject:      CertificateSubject("CN=Agent01,O=Company,C=US"),
			Issuer:       CertificateIssuer("CN=CompanyCA,O=Company,C=US"),
			NotBefore:    notBefore,
			NotAfter:     notAfter,
			KeyUsage:     []x509.KeyUsage{x509.KeyUsageDigitalSignature, x509.KeyUsageKeyEncipherment},
			ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			IsCA:         false,
			DNSNames:     []string{"agent01.company.com"},
			IPAddresses:  []net.IP{net.ParseIP(getTestPrivateIP())},
		}

		assert.Equal(t, "ABC123DEF456", certInfo.SerialNumber)
		assert.Equal(t, "CN=Agent01,O=Company,C=US", string(certInfo.Subject))
		assert.Equal(t, "CN=CompanyCA,O=Company,C=US", string(certInfo.Issuer))
		assert.False(t, certInfo.IsCA)
		assert.Contains(t, certInfo.DNSNames, "agent01.company.com")
		assert.Contains(t, certInfo.KeyUsage, x509.KeyUsageDigitalSignature)
		assert.Contains(t, certInfo.ExtKeyUsage, x509.ExtKeyUsageClientAuth)
	})
}

// Test Agent Constants
func TestAgentConstants(t *testing.T) {
	t.Run("Agent status constants", func(t *testing.T) {
		assert.Equal(t, "registering", string(AgentStatusRegistering))
		assert.Equal(t, "active", string(AgentStatusActive))
		assert.Equal(t, "inactive", string(AgentStatusInactive))
		assert.Equal(t, "suspended", string(AgentStatusSuspended))
		assert.Equal(t, "degraded", string(AgentStatusDegraded))
		assert.Equal(t, "offline", string(AgentStatusOffline))
		assert.Equal(t, "terminated", string(AgentStatusTerminated))
	})

	t.Run("Agent type constants", func(t *testing.T) {
		assert.Equal(t, "vpn", string(AgentTypeVPN))
		assert.Equal(t, "relay", string(AgentTypeRelay))
		assert.Equal(t, "gateway", string(AgentTypeGateway))
		assert.Equal(t, "collector", string(AgentTypeCollector))
		assert.Equal(t, "client", string(AgentTypeClient))
	})

	t.Run("Health status constants", func(t *testing.T) {
		assert.Equal(t, "healthy", string(HealthStatusHealthy))
		assert.Equal(t, "degraded", string(HealthStatusDegraded))
		assert.Equal(t, "unhealthy", string(HealthStatusUnhealthy))
		assert.Equal(t, "unknown", string(HealthStatusUnknown))
	})
}

// Test AuditLog Structure
func TestAuditLog(t *testing.T) {
	t.Run("AuditLog initialization", func(t *testing.T) {
		timestamp := time.Now()
		testIP := getTestPrivateIP()

		auditLog := AuditLog{
			ID:        "audit-123",
			Action:    AuditActionCreate,
			AgentID:   AgentID("agent-456"),
			UserID:    "user-789",
			Timestamp: timestamp,
			Details:   map[string]interface{}{"field": "value"},
			IPAddress: testIP,
			UserAgent: "PrivyCS-Agent/1.0",
		}

		assert.Equal(t, "audit-123", auditLog.ID)
		assert.Equal(t, AuditActionCreate, auditLog.Action)
		assert.Equal(t, AgentID("agent-456"), auditLog.AgentID)
		assert.Equal(t, "user-789", auditLog.UserID)
		assert.Equal(t, timestamp, auditLog.Timestamp)
		assert.Equal(t, "value", auditLog.Details["field"])
		assert.Equal(t, testIP, auditLog.IPAddress)
		assert.Equal(t, "PrivyCS-Agent/1.0", auditLog.UserAgent)
	})

	t.Run("Audit action constants", func(t *testing.T) {
		assert.Equal(t, "create", string(AuditActionCreate))
		assert.Equal(t, "update", string(AuditActionUpdate))
		assert.Equal(t, "delete", string(AuditActionDelete))
		assert.Equal(t, "activate", string(AuditActionActivate))
		assert.Equal(t, "suspend", string(AuditActionSuspend))
		assert.Equal(t, "login", string(AuditActionLogin))
		assert.Equal(t, "logout", string(AuditActionLogout))
	})
}

// Benchmark tests for performance
func BenchmarkNewAgent(b *testing.B) {
	platform := Platform{
		OS:           "Linux",
		Architecture: "x86_64",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := NewAgent("Test Agent", string(AgentTypeVPN), "test", platform)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGenerateAgentID(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = generateAgentID()
	}
}
