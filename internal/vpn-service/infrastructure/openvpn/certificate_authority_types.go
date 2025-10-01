package openvpn

import (
	"sync"
	"time"
)

// CertificateAuthority manages PKI operations for OpenVPN
type CertificateAuthority struct {
	caDir       string
	caKeyPath   string
	caCertPath  string
	dhPath      string
	tlsAuthPath string
	serialPath  string
	indexPath   string
	mutex       sync.RWMutex
	initialized bool
}

// CertificateInfo contains certificate information
type CertificateInfo struct {
	CommonName   string    `json:"common_name"`
	CertPath     string    `json:"cert_path"`
	KeyPath      string    `json:"key_path"`
	CAPath       string    `json:"ca_path"`
	DHPath       string    `json:"dh_path"`
	TLSAuthPath  string    `json:"tls_auth_path"`
	SerialNumber string    `json:"serial_number"`
	NotBefore    time.Time `json:"not_before"`
	NotAfter     time.Time `json:"not_after"`
	IsRevoked    bool      `json:"is_revoked"`
}

// ClientCertificateRequest represents a client certificate request
type ClientCertificateRequest struct {
	CommonName   string `json:"common_name"`
	Country      string `json:"country,omitempty"`
	Province     string `json:"province,omitempty"`
	City         string `json:"city,omitempty"`
	Organization string `json:"organization,omitempty"`
	Email        string `json:"email,omitempty"`
	KeySize      int    `json:"key_size,omitempty"`
	ValidDays    int    `json:"valid_days,omitempty"`
}

// CAStatus represents the status of the Certificate Authority
type CAStatus struct {
	Initialized   bool      `json:"initialized"`
	CAPath        string    `json:"ca_path"`
	CACertExists  bool      `json:"ca_cert_exists"`
	CAKeyExists   bool      `json:"ca_key_exists"`
	DHExists      bool      `json:"dh_exists"`
	TLSAuthExists bool      `json:"tls_auth_exists"`
	CreatedAt     time.Time `json:"created_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	IssuedCerts   int       `json:"issued_certs"`
	RevokedCerts  int       `json:"revoked_certs"`
	SerialNumber  string    `json:"serial_number"`
}
