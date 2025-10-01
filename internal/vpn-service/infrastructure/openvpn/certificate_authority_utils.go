package openvpn

import (
	"os"
)

// isInitialized checks if the CA is already initialized
func (ca *CertificateAuthority) isInitialized() bool {
	return ca.fileExists(ca.caCertPath) && ca.fileExists(ca.caKeyPath)
}

// fileExists checks if a file exists
func (ca *CertificateAuthority) fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
