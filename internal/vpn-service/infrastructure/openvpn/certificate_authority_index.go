package openvpn

import (
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"
)

// getNextSerialNumber gets the next serial number and increments it
func (ca *CertificateAuthority) getNextSerialNumber() (*big.Int, error) {
	serialData, err := os.ReadFile(ca.serialPath) // #nosec G304 -- serialPath is constructed from trusted caDir in NewCertificateAuthority
	if err != nil {
		return nil, fmt.Errorf("failed to read serial file: %w", err)
	}

	serialStr := strings.TrimSpace(string(serialData))
	serial := new(big.Int)
	if _, ok := serial.SetString(serialStr, 16); !ok {
		return nil, fmt.Errorf("invalid serial number format: %s", serialStr)
	}

	// Increment serial number
	nextSerial := new(big.Int).Add(serial, big.NewInt(1))

	// Write back the incremented serial number
	// CA serial tracking - owner only for security
	if err := os.WriteFile(ca.serialPath, []byte(fmt.Sprintf("%X\n", nextSerial)), 0600); err != nil {
		return nil, fmt.Errorf("failed to write serial file: %w", err)
	}

	return serial, nil
}

// updateIndexFile updates the certificate index file
func (ca *CertificateAuthority) updateIndexFile(serialNumber, commonName, status string) error {
	// Read current index
	var lines []string
	if data, err := os.ReadFile(ca.indexPath); err == nil { // #nosec G304 -- indexPath is constructed from trusted caDir in NewCertificateAuthority
		lines = strings.Split(string(data), "\n")
	}

	// Find existing entry or add new one
	found := false
	for i, line := range lines {
		if strings.Contains(line, serialNumber) {
			// Update existing entry
			parts := strings.Split(line, "\t")
			if len(parts) >= 6 {
				parts[0] = status
				if status == "R" {
					parts[1] = time.Now().Format("060102150405Z")
				}
				lines[i] = strings.Join(parts, "\t")
				found = true
				break
			}
		}
	}

	if !found && status != "R" {
		// Add new entry
		entry := fmt.Sprintf("%s\t\t%s\tunknown\t/CN=%s",
			status,
			time.Now().AddDate(3, 0, 0).Format("060102150405Z"),
			commonName)
		lines = append(lines, entry)
	}

	// Write back to file
	content := strings.Join(lines, "\n")
	// CA index database - owner only for security
	// #nosec G703 -- indexPath is constructed from the trusted caDir in NewCertificateAuthority
	return os.WriteFile(ca.indexPath, []byte(content), 0600)
}

// countCertificates counts issued and revoked certificates
func (ca *CertificateAuthority) countCertificates() (int, int) {
	data, err := os.ReadFile(ca.indexPath) // #nosec G304 -- indexPath is constructed from trusted caDir in NewCertificateAuthority
	if err != nil {
		return 0, 0
	}

	lines := strings.Split(string(data), "\n")
	issued := 0
	revoked := 0

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.Split(line, "\t")
		if len(parts) > 0 {
			switch parts[0] {
			case "V":
				issued++
			case "R":
				revoked++
			}
		}
	}

	return issued, revoked
}
