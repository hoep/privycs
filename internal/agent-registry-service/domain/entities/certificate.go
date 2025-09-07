package entities

import (
	"crypto/x509"
	"fmt"
	"time"
)

// CertificateID represents a unique identifier for a certificate
type CertificateID string

// CertificateStatus represents the status of a certificate
type CertificateStatus string

const (
	CertificateStatusPending   CertificateStatus = "pending"
	CertificateStatusActive    CertificateStatus = "active"
	CertificateStatusExpiring  CertificateStatus = "expiring"
	CertificateStatusExpired   CertificateStatus = "expired"
	CertificateStatusRevoked   CertificateStatus = "revoked"
	CertificateStatusSuspended CertificateStatus = "suspended"
)

// CertificateType represents the type of certificate
type CertificateType string

const (
	CertificateTypeAgent        CertificateType = "agent"
	CertificateTypeServer       CertificateType = "server"
	CertificateTypeClient       CertificateType = "client"
	CertificateTypeIntermediate CertificateType = "intermediate"
	CertificateTypeRoot         CertificateType = "root"
)

// CertificateAlgorithm represents the certificate algorithm
type CertificateAlgorithm string

const (
	CertificateAlgorithmRSA2048   CertificateAlgorithm = "rsa_2048"
	CertificateAlgorithmRSA4096   CertificateAlgorithm = "rsa_4096"
	CertificateAlgorithmECDSAP256 CertificateAlgorithm = "ecdsa_p256"
	CertificateAlgorithmECDSAP384 CertificateAlgorithm = "ecdsa_p384"
	CertificateAlgorithmECDSAP521 CertificateAlgorithm = "ecdsa_p521"
	CertificateAlgorithmEdDSA     CertificateAlgorithm = "ed25519"
)

// RevocationInfo contains certificate revocation information
type RevocationInfo struct {
	RevokedAt    time.Time `json:"revoked_at"`
	RevokedBy    string    `json:"revoked_by"`
	Reason       string    `json:"reason"`
	ReasonCode   int       `json:"reason_code"`
	SerialNumber string    `json:"serial_number"`
	CRLEntry     bool      `json:"crl_entry"`
}

// Certificate represents a TLS certificate for agents
type Certificate struct {
	ID           CertificateID     `json:"id" validate:"required"`
	SerialNumber string            `json:"serial_number" validate:"required"`
	Status       CertificateStatus `json:"status" validate:"required"`
	Type         CertificateType   `json:"type" validate:"required"`

	// Certificate metadata
	Subject      string `json:"subject"`
	Issuer       string `json:"issuer"`
	CommonName   string `json:"common_name"`
	Organization string `json:"organization,omitempty"`
	Country      string `json:"country,omitempty"`

	// Validity period
	NotBefore time.Time `json:"not_before"`
	NotAfter  time.Time `json:"not_after"`

	// Certificate data
	PublicKey       []byte `json:"public_key"`
	PrivateKey      []byte `json:"private_key,omitempty"`
	CertificateData []byte `json:"certificate_data"`
	CSR             []byte `json:"csr,omitempty"`

	// Certificate properties
	KeySize     int                `json:"key_size"`
	Algorithm   string             `json:"algorithm"`
	KeyUsage    []x509.KeyUsage    `json:"key_usage,omitempty"`
	ExtKeyUsage []x509.ExtKeyUsage `json:"ext_key_usage,omitempty"`
	DNSNames    []string           `json:"dns_names,omitempty"`
	IPAddresses []string           `json:"ip_addresses,omitempty"`

	// Agent relationship
	AgentID AgentID `json:"agent_id,omitempty"`

	// Renewal information
	AutoRenewal        bool       `json:"auto_renewal"`
	RenewalThreshold   int        `json:"renewal_threshold_days"`
	RenewalAttempts    int        `json:"renewal_attempts"`
	LastRenewalAttempt *time.Time `json:"last_renewal_attempt,omitempty"`

	// Security information
	Fingerprint        string `json:"fingerprint"`
	SignatureAlgorithm string `json:"signature_algorithm"`
	Version            int    `json:"version"`

	// Revocation information
	RevokedAt        *time.Time `json:"revoked_at,omitempty"`
	RevokedBy        string     `json:"revoked_by,omitempty"`
	RevocationReason string     `json:"revocation_reason,omitempty"`

	// Distribution information
	DistributedTo      []AgentID `json:"distributed_to,omitempty"`
	DistributionStatus string    `json:"distribution_status,omitempty"`

	// Metadata and tagging
	Tags   map[string]string `json:"tags,omitempty"`
	Labels map[string]string `json:"labels,omitempty"`

	// Audit trail
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by,omitempty"`
	IssuedAt  time.Time `json:"issued_at"`
	IssuedBy  string    `json:"issued_by,omitempty"`
}

// NewCertificate creates a new certificate entity
func NewCertificate(serialNumber string, certType CertificateType, subject string) (*Certificate, error) {
	if serialNumber == "" {
		return nil, fmt.Errorf("serial number cannot be empty")
	}
	if subject == "" {
		return nil, fmt.Errorf("subject cannot be empty")
	}

	now := time.Now()
	cert := &Certificate{
		ID:           GenerateCertificateID(serialNumber),
		SerialNumber: serialNumber,
		Status:       CertificateStatusPending,
		Type:         certType,
		Subject:      subject,

		// Default validity period (1 year)
		NotBefore: now,
		NotAfter:  now.AddDate(1, 0, 0),

		// Default settings
		AutoRenewal:      true,
		RenewalThreshold: 30, // renew 30 days before expiration
		RenewalAttempts:  0,
		KeySize:          2048,
		Algorithm:        "RSA",
		Version:          3,

		// Initialize collections
		Tags:          make(map[string]string),
		Labels:        make(map[string]string),
		DistributedTo: make([]AgentID, 0),

		// Audit trail
		CreatedAt: now,
		UpdatedAt: now,
		IssuedAt:  now,
	}

	return cert, nil
}

// GenerateCertificateID generates a unique certificate ID
func GenerateCertificateID(serialNumber string) CertificateID {
	timestamp := time.Now().UnixNano()
	return CertificateID(fmt.Sprintf("cert-%s-%d", serialNumber, timestamp))
}

// IsActive returns true if the certificate is active
func (c *Certificate) IsActive() bool {
	return c.Status == CertificateStatusActive
}

// IsExpired returns true if the certificate is expired
func (c *Certificate) IsExpired() bool {
	return c.Status == CertificateStatusExpired || time.Now().After(c.NotAfter)
}

// IsExpiring returns true if the certificate is expiring soon
func (c *Certificate) IsExpiring() bool {
	threshold := time.Now().AddDate(0, 0, c.RenewalThreshold)
	return c.NotAfter.Before(threshold)
}

// IsRevoked returns true if the certificate is revoked
func (c *Certificate) IsRevoked() bool {
	return c.Status == CertificateStatusRevoked
}

// DaysUntilExpiry returns the number of days until the certificate expires
func (c *Certificate) DaysUntilExpiry() int {
	if c.IsExpired() {
		return -1
	}
	duration := time.Until(c.NotAfter)
	return int(duration.Hours()/24 + 0.5) // Add 0.5 for proper rounding
}

// Activate activates the certificate
func (c *Certificate) Activate() {
	c.Status = CertificateStatusActive
	c.UpdatedAt = time.Now()
}

// Revoke revokes the certificate
func (c *Certificate) Revoke(reason string, revokedBy string) {
	now := time.Now()
	c.Status = CertificateStatusRevoked
	c.RevokedAt = &now
	c.RevokedBy = revokedBy
	c.RevocationReason = reason
	c.UpdatedAt = now
}

// Suspend suspends the certificate
func (c *Certificate) Suspend() {
	c.Status = CertificateStatusSuspended
	c.UpdatedAt = time.Now()
}

// MarkExpired marks the certificate as expired
func (c *Certificate) MarkExpired() {
	c.Status = CertificateStatusExpired
	c.UpdatedAt = time.Now()
}

// MarkExpiring marks the certificate as expiring
func (c *Certificate) MarkExpiring() {
	c.Status = CertificateStatusExpiring
	c.UpdatedAt = time.Now()
}

// AddDistribution adds an agent to the distribution list
func (c *Certificate) AddDistribution(agentID AgentID) {
	for _, id := range c.DistributedTo {
		if id == agentID {
			return // Already distributed
		}
	}
	c.DistributedTo = append(c.DistributedTo, agentID)
	c.UpdatedAt = time.Now()
}

// RemoveDistribution removes an agent from the distribution list
func (c *Certificate) RemoveDistribution(agentID AgentID) {
	for i, id := range c.DistributedTo {
		if id == agentID {
			c.DistributedTo = append(c.DistributedTo[:i], c.DistributedTo[i+1:]...)
			c.UpdatedAt = time.Now()
			return
		}
	}
}

// IsDistributedTo checks if the certificate is distributed to an agent
func (c *Certificate) IsDistributedTo(agentID AgentID) bool {
	for _, id := range c.DistributedTo {
		if id == agentID {
			return true
		}
	}
	return false
}

// AddTag adds a tag to the certificate
func (c *Certificate) AddTag(key, value string) {
	if c.Tags == nil {
		c.Tags = make(map[string]string)
	}
	c.Tags[key] = value
	c.UpdatedAt = time.Now()
}

// RemoveTag removes a tag from the certificate
func (c *Certificate) RemoveTag(key string) {
	if c.Tags != nil {
		delete(c.Tags, key)
		c.UpdatedAt = time.Now()
	}
}

// HasTag checks if the certificate has a specific tag
func (c *Certificate) HasTag(key, value string) bool {
	if c.Tags == nil {
		return false
	}
	tagValue, exists := c.Tags[key]
	return exists && tagValue == value
}

// IncrementRenewalAttempts increments the renewal attempts counter
func (c *Certificate) IncrementRenewalAttempts() {
	c.RenewalAttempts++
	now := time.Now()
	c.LastRenewalAttempt = &now
	c.UpdatedAt = now
}

// ResetRenewalAttempts resets the renewal attempts counter
func (c *Certificate) ResetRenewalAttempts() {
	c.RenewalAttempts = 0
	c.LastRenewalAttempt = nil
	c.UpdatedAt = time.Now()
}

// Validate validates the certificate entity
func (c *Certificate) Validate() error {
	if c.ID == "" {
		return fmt.Errorf("certificate ID cannot be empty")
	}
	if c.SerialNumber == "" {
		return fmt.Errorf("serial number cannot be empty")
	}
	if c.Subject == "" {
		return fmt.Errorf("subject cannot be empty")
	}
	if c.NotBefore.After(c.NotAfter) {
		return fmt.Errorf("not before time cannot be after not after time")
	}
	if c.RenewalThreshold < 0 || c.RenewalThreshold > 365 {
		return fmt.Errorf("renewal threshold must be between 0 and 365 days")
	}
	return nil
}
