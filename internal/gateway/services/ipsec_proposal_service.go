package services

import "strings"

// IPSec crypto-proposal parsing, extracted from cmd/gateway's
// ipsec_mobile_profiles.go. Pure string parsing: it maps a strongSwan IKE/ESP
// proposal string (e.g. "aes256gcm16-sha384-ecp384") into the per-platform
// transform parameters the iOS/Windows profile generators emit. No DB/state.

// ParseProposalForApple maps a strongSwan proposal to Apple (iOS/macOS) profile
// values, defaulting to AES-256 / SHA2-256 / modp2048 (DH group 14) for an
// empty or unrecognized proposal. Only the first comma-separated proposal is
// considered.
func ParseProposalForApple(proposal string) (encryption, integrity string, dhGroup int) {
	// Default values
	encryption = "AES-256"
	integrity = "SHA2-256"
	dhGroup = 14 // modp2048

	if proposal == "" {
		return
	}

	// Take the first proposal if comma-separated
	parts := strings.Split(proposal, ",")
	firstProposal := strings.TrimSpace(parts[0])

	// Split into components (encryption-integrity-dhgroup)
	components := strings.Split(firstProposal, "-")

	for _, comp := range components {
		comp = strings.ToLower(comp)
		switch {
		// Encryption algorithms
		case comp == "aes256gcm16" || comp == "aes256gcm128":
			encryption = "AES-256-GCM"
		case comp == "aes256" || comp == "aes256cbc":
			encryption = "AES-256"
		case comp == "aes128gcm16" || comp == "aes128gcm128":
			encryption = "AES-128-GCM"
		case comp == "aes128":
			encryption = "AES-128"
		case comp == "chacha20poly1305":
			encryption = "ChaCha20Poly1305"

		// Integrity algorithms
		case comp == "sha256" || comp == "sha2_256" || comp == "prfsha256":
			integrity = "SHA2-256"
		case comp == "sha384" || comp == "sha2_384" || comp == "prfsha384":
			integrity = "SHA2-384"
		case comp == "sha512" || comp == "sha2_512" || comp == "prfsha512":
			integrity = "SHA2-512"
		case comp == "sha1":
			integrity = "SHA1-96"

		// DH Groups
		case comp == "modp2048":
			dhGroup = 14
		case comp == "modp3072":
			dhGroup = 15
		case comp == "modp4096":
			dhGroup = 16
		case comp == "ecp256":
			dhGroup = 19
		case comp == "ecp384":
			dhGroup = 20
		case comp == "ecp521":
			dhGroup = 21
		case comp == "curve25519":
			dhGroup = 31
		}
	}

	return
}

// ParseProposalForWindows maps a strongSwan proposal to Windows VPN profile
// transform values, defaulting to the aes256gcm16-sha384-ecp384 set. For GCM
// ciphers the authentication transform is forced to equal the cipher transform.
// Only the first comma-separated proposal is considered.
func ParseProposalForWindows(proposal string) (authTransform, cipherTransform, encMethod, intCheck, dhGroup, pfsGroup string) {
	// Defaults matching aes256gcm16-sha384-ecp384
	authTransform = "GCMAES256"
	cipherTransform = "GCMAES256"
	encMethod = "GCMAES256"
	intCheck = "SHA384"
	dhGroup = "ECP384"
	pfsGroup = "ECP384"

	if proposal == "" {
		return
	}

	parts := strings.Split(proposal, ",")
	firstProposal := strings.TrimSpace(parts[0])
	components := strings.Split(firstProposal, "-")

	isGCM := false

	for _, comp := range components {
		comp = strings.ToLower(comp)
		switch {
		// Encryption algorithms
		case comp == "aes256gcm16" || comp == "aes256gcm128":
			cipherTransform = "GCMAES256"
			encMethod = "GCMAES256"
			isGCM = true
		case comp == "aes256" || comp == "aes256cbc":
			cipherTransform = "AES256"
			encMethod = "AES256"
		case comp == "aes128gcm16" || comp == "aes128gcm128":
			cipherTransform = "GCMAES128"
			encMethod = "GCMAES128"
			isGCM = true
		case comp == "aes128":
			cipherTransform = "AES128"
			encMethod = "AES128"

		// Integrity / hash algorithms
		case comp == "sha256" || comp == "sha2_256" || comp == "prfsha256":
			intCheck = "SHA256"
			if !isGCM {
				authTransform = "SHA256128"
			}
		case comp == "sha384" || comp == "sha2_384" || comp == "prfsha384":
			intCheck = "SHA384"
			if !isGCM {
				authTransform = "SHA256128" // Windows has no SHA384 for ESP AuthTransform
			}
		case comp == "sha1":
			intCheck = "SHA1"
			if !isGCM {
				authTransform = "SHA196"
			}

		// DH groups
		case comp == "modp2048":
			dhGroup = "Group14"
			pfsGroup = "PFS2048"
		case comp == "modp3072":
			dhGroup = "Group14" // Windows has no Group15, closest fallback
			pfsGroup = "PFS2048"
		case comp == "modp4096":
			dhGroup = "Group24"
			pfsGroup = "PFS24"
		case comp == "ecp256":
			dhGroup = "ECP256"
			pfsGroup = "ECP256"
		case comp == "ecp384":
			dhGroup = "ECP384"
			pfsGroup = "ECP384"
		}
	}

	// For GCM ciphers, AuthenticationTransformConstants must also be GCM
	if isGCM {
		authTransform = cipherTransform
	}

	return
}
