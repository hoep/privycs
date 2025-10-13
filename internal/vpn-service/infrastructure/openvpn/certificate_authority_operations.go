package openvpn

import (
	"fmt"
	"os"
	"strings"
)

// RevokeCertificate revokes a certificate
func (ca *CertificateAuthority) RevokeCertificate(serialNumber string) error {
	if !ca.initialized {
		return fmt.Errorf("CA is not initialized")
	}

	ca.mutex.Lock()
	defer ca.mutex.Unlock()

	// Update index file to mark certificate as revoked
	return ca.updateIndexFile(serialNumber, "", "R")
}

// GetCAStatus returns the status of the Certificate Authority
func (ca *CertificateAuthority) GetCAStatus() (*CAStatus, error) {
	status := &CAStatus{
		Initialized:   ca.initialized,
		CAPath:        ca.caDir,
		CACertExists:  ca.fileExists(ca.caCertPath),
		CAKeyExists:   ca.fileExists(ca.caKeyPath),
		DHExists:      ca.fileExists(ca.dhPath),
		TLSAuthExists: ca.fileExists(ca.tlsAuthPath),
	}

	if ca.initialized {
		// Get CA certificate info
		if caCert, err := ca.loadCACertificate(); err == nil {
			status.CreatedAt = caCert.NotBefore
			status.ExpiresAt = caCert.NotAfter
		}

		// Count issued and revoked certificates
		issued, revoked := ca.countCertificates()
		status.IssuedCerts = issued
		status.RevokedCerts = revoked

		// Get current serial number
		if serialData, err := os.ReadFile(ca.serialPath); err == nil { // #nosec G304 -- serialPath is constructed from trusted caDir in NewCertificateAuthority
			status.SerialNumber = strings.TrimSpace(string(serialData))
		}
	}

	return status, nil
}
