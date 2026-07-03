package main

import (
	"bytes"
	"database/sql"
	"fmt"
	"net"
	"os"
	"os/exec"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// MOBILECONFIG SIGNING
// ============================================================================

// buildSignedMacOSMobileConfig generates a .mobileconfig from the same
// services.MobileProfileParams the iOS endpoint uses, then signs it with the
// gateway's S/MIME signing cert. The Apple IKE stack on macOS treats
// the iOS-shape .mobileconfig the same way it treats one downloaded
// to an iPhone — fields specific to one platform (iOS-only Cloud
// Private Relay restriction, Cellular OnDemand rule) are silently
// ignored on the other side.
//
// The result is meant to be embedded inline in the .sswan as
// macos_signed_profile so the desktop-macOS-Pro client never has to
// roll its own (unsigned) variant.
//
// Returns a non-nil error only when a step the caller can usefully
// log about fails. signMobileConfig itself logs and falls through to
// returning the unsigned bytes when the signing cert is missing —
// in that case we treat the result as "not signed, don't embed" so
// the client-side fallback path still kicks in instead of installing
// an unsigned profile on the macOS-Pro user.
func buildSignedMacOSMobileConfig(params services.MobileProfileParams, caCommonName string) ([]byte, error) {
	// PayloadScope = System makes macOS install the profile at
	// system scope. Without this it lands at user scope, which on
	// Sonoma+ means the VPN payload does NOT get a scutil --nc
	// service registered — the user sees "Profile installed" but
	// the VPN is invisible to the IKE-stack pre-flight check (and
	// to `scutil --nc start <name>`). System scope requires the
	// install dialog to prompt for an admin password, which is the
	// expected UX on macOS for a privileged service like VPN.
	params.MacOSPayloadScope = "System"
	// OS-level Connect-on-Demand stays OFF for the embedded macOS
	// profile. The Privycs Mac Pro app drives CoD itself via
	// NetworkMonitor + Settings.ConnectOnDemand; an OS-level
	// OnDemand handler running alongside causes flapping connects
	// (both reach for the same VPN service in opposite directions).
	params.SuppressOSOnDemand = true
	unsigned, err := services.GenerateIOSMobileConfig(params, caCommonName)
	if err != nil {
		return nil, fmt.Errorf("generate iOS-style mobileconfig: %w", err)
	}
	signed := signMobileConfig(unsigned)
	// signMobileConfig falls through silently when the cert is
	// missing or openssl smime fails — in those cases `signed` ==
	// `unsigned`. We don't want to embed an unsigned profile under
	// the "signed" field, so detect identity and fail upward.
	if bytes.Equal(signed, unsigned) {
		return nil, fmt.Errorf("signMobileConfig returned unsigned bytes (cert missing or openssl failed)")
	}
	return signed, nil
}

// signMobileConfig signs an iOS .mobileconfig profile using S/MIME (PKCS#7)
// with a publicly trusted TLS certificate (Let's Encrypt).
// This makes iOS show "Verified" instead of "Not Verified" when installing.
//
// If signing fails (cert missing, openssl error), the unsigned profile is
// returned as-is — signing is a UX improvement, not a hard requirement.
func signMobileConfig(unsignedProfile []byte) []byte {
	// Signing certificate paths (copied from Let's Encrypt by certbot deploy hook)
	certPath := signingCertDir + "/cert.pem"
	keyPath := signingCertDir + "/privkey.pem"
	chainPath := signingCertDir + "/chain.pem"

	// Verify cert files exist before attempting
	for _, path := range []string{certPath, keyPath, chainPath} {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			logger.Warning("Signing cert not found at %s, returning unsigned profile", path)
			return unsignedProfile
		}
	}

	// openssl smime -sign produces a DER-encoded PKCS#7 signed-data structure
	// that iOS recognizes as a verified mobileconfig.
	//
	// -nodetach: embeds the original profile inside the signature (opaque signing)
	// -outform der: binary DER output (required by iOS, not PEM/base64)
	// -certfile: includes the intermediate CA chain for trust verification
	cmd := exec.Command("openssl", "smime", "-sign",
		"-signer", certPath,
		"-inkey", keyPath,
		"-certfile", chainPath,
		"-nodetach",
		"-outform", "der",
	)

	cmd.Stdin = bytes.NewReader(unsignedProfile)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to sign mobileconfig (openssl smime): %v — %s", err, stderr.String())
		return unsignedProfile
	}

	logger.Info("Successfully signed mobileconfig (%d bytes unsigned -> %d bytes signed)",
		len(unsignedProfile), stdout.Len())
	return stdout.Bytes()
}

// ============================================================================
// HELPERS
// ============================================================================

// nullStr converts sql.NullString to plain string.
func nullStr(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// resolveToIP resolves a hostname to an IP address string.
// Returns empty string if the input is already an IP or if resolution fails.
// Prefers IPv4 addresses; falls back to IPv6 if no IPv4 is available.
func resolveToIP(host string) string {
	if host == "" {
		return ""
	}
	// Already an IP address - return as-is
	if net.ParseIP(host) != nil {
		return host
	}
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		logger.Warning("Failed to resolve %s to IP for iOS profile: %v", host, err)
		return ""
	}
	// Prefer IPv4
	for _, ip := range ips {
		if ip.To4() != nil {
			return ip.String()
		}
	}
	// Fall back to first available (IPv6)
	return ips[0].String()
}

// randomPKCS12Password moved to internal/gateway/services (services.RandomPKCS12Password).
