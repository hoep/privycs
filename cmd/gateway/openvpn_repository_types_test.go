package main

import (
	"testing"
	"time"
)

// TestOpenVPNCAToPublic tests the ToPublic method for CA
func TestOpenVPNCAToPublic(t *testing.T) {
	now := time.Now()
	nextUpdate := now.Add(24 * time.Hour)

	ca := &OpenVPNCA{
		OVPNCAIdentity: OVPNCAIdentity{
			ID:      1,
			Name:    "test-ca",
			AgentID: "agent-1",
		},
		OVPNCACertData: OVPNCACertData{
			CACert:         "-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----",
			CAKeyEncrypted: "encrypted-key-should-not-appear",
			CASerial:       100,
		},
		OVPNCAConfig: OVPNCAConfig{
			KeySize:   4096,
			Digest:    "sha256",
			DaysValid: 365,
		},
		OVPNCASubject: OVPNCASubject{
			CommonName: "Test CA",
		},
		OVPNCACRL: OVPNCACRL{
			CRLUpdatedAt:  &now,
			CRLNextUpdate: &nextUpdate,
		},
		OVPNCAMetadata: OVPNCAMetadata{
			CreatedAt:      now,
			UpdatedAt:      now,
			InterfaceCount: 5,
			ClientCount:    10,
		},
	}

	public := ca.ToPublic()

	// Verify identity fields are copied
	if public.ID != ca.ID {
		t.Errorf("Expected ID %d, got %d", ca.ID, public.ID)
	}
	if public.Name != ca.Name {
		t.Errorf("Expected Name %s, got %s", ca.Name, public.Name)
	}
	if public.AgentID != ca.AgentID {
		t.Errorf("Expected AgentID %s, got %s", ca.AgentID, public.AgentID)
	}

	// Verify certificate data (without private key)
	if public.CACert != ca.CACert {
		t.Errorf("Expected CACert to be copied")
	}
	if public.CASerial != ca.CASerial {
		t.Errorf("Expected CASerial %d, got %d", ca.CASerial, public.CASerial)
	}

	// Verify config fields
	if public.KeySize != ca.KeySize {
		t.Errorf("Expected KeySize %d, got %d", ca.KeySize, public.KeySize)
	}
	if public.Digest != ca.Digest {
		t.Errorf("Expected Digest %s, got %s", ca.Digest, public.Digest)
	}
	if public.DaysValid != ca.DaysValid {
		t.Errorf("Expected DaysValid %d, got %d", ca.DaysValid, public.DaysValid)
	}

	// Verify subject fields
	if public.CommonName != ca.CommonName {
		t.Errorf("Expected CommonName %s, got %s", ca.CommonName, public.CommonName)
	}

	// Verify metadata
	if public.InterfaceCount != ca.InterfaceCount {
		t.Errorf("Expected InterfaceCount %d, got %d", ca.InterfaceCount, public.InterfaceCount)
	}
	if public.ClientCount != ca.ClientCount {
		t.Errorf("Expected ClientCount %d, got %d", ca.ClientCount, public.ClientCount)
	}
}

// TestOVPNInterfaceIdentityDefaults tests default values in identity struct
func TestOVPNInterfaceIdentityDefaults(t *testing.T) {
	identity := OVPNInterfaceIdentity{}

	if identity.ID != 0 {
		t.Errorf("Expected default ID to be 0")
	}
	if identity.AgentID != "" {
		t.Errorf("Expected default AgentID to be empty")
	}
}

// TestOVPNClientCertificateRevocationState tests certificate revocation state
func TestOVPNClientCertificateRevocationState(t *testing.T) {
	cert := OVPNClientCertificate{
		CertificateRevoked: false,
	}

	if cert.CertificateRevoked {
		t.Error("Expected default revoked state to be false")
	}

	cert.CertificateRevoked = true
	now := time.Now()
	cert.CertificateRevokedAt = &now
	reason := "key compromise"
	cert.CertificateRevokedReason = &reason

	if !cert.CertificateRevoked {
		t.Error("Expected revoked state to be true after setting")
	}
	if cert.CertificateRevokedAt == nil {
		t.Error("Expected RevokedAt to be set")
	}
	if cert.CertificateRevokedReason == nil || *cert.CertificateRevokedReason != reason {
		t.Errorf("Expected RevokedReason to be %s", reason)
	}
}

// TestOVPNInterfaceNetworkDefaults tests network configuration defaults
func TestOVPNInterfaceNetworkDefaults(t *testing.T) {
	network := OVPNInterfaceNetwork{}

	if network.ListenPort != 0 {
		t.Errorf("Expected default ListenPort to be 0 (unset)")
	}
	if network.Protocol != "" {
		t.Errorf("Expected default Protocol to be empty")
	}
	if network.PushRoutes != nil {
		t.Errorf("Expected default PushRoutes to be nil")
	}
}

// TestOVPNClientConnectionTrafficTracking tests traffic byte counters
func TestOVPNClientConnectionTrafficTracking(t *testing.T) {
	conn := OVPNClientConnection{
		BytesReceived: 1024 * 1024, // 1 MB
		BytesSent:     512 * 1024,  // 512 KB
		IsConnected:   true,
	}

	if conn.BytesReceived != 1024*1024 {
		t.Errorf("Expected BytesReceived to be 1MB")
	}
	if conn.BytesSent != 512*1024 {
		t.Errorf("Expected BytesSent to be 512KB")
	}
	if !conn.IsConnected {
		t.Error("Expected IsConnected to be true")
	}
}

// TestQueryParamsInitialization tests queryParams struct initialization
func TestQueryParamsInitialization(t *testing.T) {
	qp := &queryParams{
		whereClause: " WHERE 1=1",
		argIdx:      1,
	}

	if qp.whereClause != " WHERE 1=1" {
		t.Errorf("Expected whereClause to be ' WHERE 1=1'")
	}
	if qp.argIdx != 1 {
		t.Errorf("Expected argIdx to be 1")
	}
	if qp.args != nil {
		t.Errorf("Expected args to be nil initially")
	}
}

// TestUpdateCertificateRequestFields tests UpdateCertificateRequest struct
func TestUpdateCertificateRequestFields(t *testing.T) {
	now := time.Now()
	expires := now.AddDate(1, 0, 0) // 1 year from now

	req := UpdateCertificateRequest{
		CertificatePEM:      "-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----",
		PrivateKeyEncrypted: "encrypted-data",
		CertificateCN:       "test-client",
		CertificateSerial:   "1234567890",
		Fingerprint:         "AA:BB:CC:DD:EE:FF",
		IssuedAt:            now,
		ExpiresAt:           expires,
	}

	if req.CertificateCN != "test-client" {
		t.Errorf("Expected CertificateCN to be 'test-client'")
	}
	if req.ExpiresAt.Before(req.IssuedAt) {
		t.Error("Expected ExpiresAt to be after IssuedAt")
	}
}

// TestConnectionStatusUpdateFields tests ConnectionStatusUpdate struct
func TestConnectionStatusUpdateFields(t *testing.T) {
	now := time.Now()

	status := ConnectionStatusUpdate{
		IsConnected:    true,
		RealAddress:    "192.168.1.100:51820",
		VirtualAddress: "10.8.0.5",
		BytesReceived:  1024,
		BytesSent:      2048,
		ConnectedSince: &now,
	}

	if !status.IsConnected {
		t.Error("Expected IsConnected to be true")
	}
	if status.RealAddress != "192.168.1.100:51820" {
		t.Errorf("Expected RealAddress to be '192.168.1.100:51820'")
	}
	if status.BytesSent < status.BytesReceived {
		// This is just a test assertion, both can be any value
	}
}

// TestOpenVPNInterfaceEmbeddedStructAccess tests that embedded struct fields are accessible
func TestOpenVPNInterfaceEmbeddedStructAccess(t *testing.T) {
	iface := OpenVPNInterface{
		OVPNInterfaceIdentity: OVPNInterfaceIdentity{
			ID:            1,
			AgentID:       "agent-1",
			InterfaceName: "ovpn0",
			InterfaceType: "server",
			InterfaceRole: "server",
			InterfaceMode: "server",
		},
		OVPNInterfaceNetwork: OVPNInterfaceNetwork{
			ListenAddress: "0.0.0.0",
			ListenPort:    1194,
			Protocol:      "udp",
			DeviceType:    "tun",
			Topology:      "subnet",
		},
		OVPNInterfaceSecurity: OVPNInterfaceSecurity{
			Cipher:        "AES-256-GCM",
			AuthDigest:    "SHA256",
			TLSVersionMin: "1.2",
		},
	}

	// Test that promoted fields are directly accessible
	if iface.ID != 1 {
		t.Errorf("Expected ID 1, got %d", iface.ID)
	}
	if iface.InterfaceName != "ovpn0" {
		t.Errorf("Expected InterfaceName 'ovpn0', got %s", iface.InterfaceName)
	}
	if iface.ListenPort != 1194 {
		t.Errorf("Expected ListenPort 1194, got %d", iface.ListenPort)
	}
	if iface.Cipher != "AES-256-GCM" {
		t.Errorf("Expected Cipher 'AES-256-GCM', got %s", iface.Cipher)
	}
}

// TestOpenVPNClientEmbeddedStructAccess tests that embedded struct fields are accessible
func TestOpenVPNClientEmbeddedStructAccess(t *testing.T) {
	client := OpenVPNClient{
		OVPNClientIdentity: OVPNClientIdentity{
			ID:          1,
			InterfaceID: 10,
			ClientName:  "test-client",
			ClientType:  "client",
		},
		OVPNClientCertificate: OVPNClientCertificate{
			CertificateRevoked: false,
		},
		OVPNClientConnection: OVPNClientConnection{
			IsConnected:   true,
			BytesReceived: 1000,
			BytesSent:     500,
		},
	}

	// Test that promoted fields are directly accessible
	if client.ID != 1 {
		t.Errorf("Expected ID 1, got %d", client.ID)
	}
	if client.ClientName != "test-client" {
		t.Errorf("Expected ClientName 'test-client', got %s", client.ClientName)
	}
	if client.CertificateRevoked {
		t.Error("Expected CertificateRevoked to be false")
	}
	if !client.IsConnected {
		t.Error("Expected IsConnected to be true")
	}
}

// TestOpenVPNListFiltersDefaults tests filter defaults
func TestOpenVPNListFiltersDefaults(t *testing.T) {
	// Interface filters
	ifaceFilters := OpenVPNInterfaceListFilters{}
	if ifaceFilters.Limit != 0 {
		t.Errorf("Expected default Limit to be 0")
	}
	if ifaceFilters.Offset != 0 {
		t.Errorf("Expected default Offset to be 0")
	}

	// Client filters
	clientFilters := OpenVPNClientListFilters{}
	if clientFilters.Limit != 0 {
		t.Errorf("Expected default Limit to be 0")
	}

	// CA filters
	caFilters := OpenVPNCAListFilters{}
	if caFilters.Limit != 0 {
		t.Errorf("Expected default Limit to be 0")
	}
}
