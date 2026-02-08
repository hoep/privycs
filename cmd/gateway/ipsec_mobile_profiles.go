package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"strings"
	"text/template"

	"github.com/google/uuid"
)

// ============================================================================
// IPSec Mobile Profile Generation
// ============================================================================
//
// Generates mobile device VPN profiles for IPSec/IKEv2 connections:
//   - iOS .mobileconfig (Apple Configuration Profile XML plist)
//   - Android .sswan (strongSwan app JSON profile)
//
// Both formats embed a PKCS#12 bundle containing the client certificate,
// private key, and CA certificate chain.
// ============================================================================

// ============================================================================
// COMMON TYPES
// ============================================================================

// MobileProfileParams contains all data needed to generate a mobile profile.
type MobileProfileParams struct {
	// Connection identification
	ConnectionName string
	RemoteAddress  string
	RemoteID       string
	LocalID        string

	// Crypto proposals
	IKEProposals string
	ESPProposals string

	// PKCS12 bundle (DER bytes, base64-encoded for embedding)
	PKCS12Base64   string
	PKCS12Password string

	// CA certificate (DER bytes, base64-encoded for trust root)
	CACertBase64 string

	// Certificate key type for Apple profile (RSA, ECDSA256, ECDSA384, ECDSA521)
	CertKeyType string

	// Split tunneling (bypass networks)
	BypassNetworks []string

	// Profile metadata
	ProfileDisplayName string
	ProfileDescription string
	OrganizationName   string
}

// ============================================================================
// iOS .mobileconfig GENERATION
// ============================================================================

// Apple Configuration Profile XML template for IKEv2 VPN
const iosMobileConfigTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>PayloadContent</key>
	<array>
		<!-- CA Certificate Trust Root Payload -->
		<dict>
			<key>PayloadType</key>
			<string>com.apple.security.root</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
			<key>PayloadIdentifier</key>
			<string>com.privycs.vpn.ca.{{.CAUUID}}</string>
			<key>PayloadUUID</key>
			<string>{{.CAUUID}}</string>
			<key>PayloadDisplayName</key>
			<string>{{.CACommonName}}</string>
			<key>PayloadContent</key>
			<data>{{.CACertBase64}}</data>
		</dict>
		<!-- PKCS12 Certificate Payload -->
		<dict>
			<key>PayloadType</key>
			<string>com.apple.security.pkcs12</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
			<key>PayloadIdentifier</key>
			<string>com.privycs.vpn.cert.{{.CertUUID}}</string>
			<key>PayloadUUID</key>
			<string>{{.CertUUID}}</string>
			<key>PayloadDisplayName</key>
			<string>{{.ProfileDisplayName}} Certificate</string>
			<key>PayloadContent</key>
			<data>{{.PKCS12Base64}}</data>
			<key>Password</key>
			<string>{{.PKCS12Password}}</string>
		</dict>
		<!-- IKEv2 VPN Payload -->
		<dict>
			<key>PayloadType</key>
			<string>com.apple.vpn.managed</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
			<key>PayloadIdentifier</key>
			<string>com.privycs.vpn.ikev2.{{.VPNUUID}}</string>
			<key>PayloadUUID</key>
			<string>{{.VPNUUID}}</string>
			<key>PayloadDisplayName</key>
			<string>{{.ProfileDisplayName}}</string>
			<key>UserDefinedName</key>
			<string>{{.ProfileDisplayName}}</string>
			<key>VPNType</key>
			<string>IKEv2</string>
			<key>IKEv2</key>
			<dict>
				<key>RemoteAddress</key>
				<string>{{.RemoteAddress}}</string>
				<key>RemoteIdentifier</key>
				<string>{{.RemoteID}}</string>
				<key>LocalIdentifier</key>
				<string>{{.LocalID}}</string>
				<key>AuthenticationMethod</key>
				<string>Certificate</string>
				<key>PayloadCertificateUUID</key>
				<string>{{.CertUUID}}</string>
				<key>CertificateType</key>
				<string>{{.CertKeyType}}</string>
				<key>ServerCertificateIssuerCommonName</key>
				<string>{{.CACommonName}}</string>
				<key>EnablePFS</key>
				<true/>
				<key>IKESecurityAssociationParameters</key>
				<dict>
					<key>EncryptionAlgorithm</key>
					<string>{{.IKEEncryption}}</string>
					<key>IntegrityAlgorithm</key>
					<string>{{.IKEIntegrity}}</string>
					<key>DiffieHellmanGroup</key>
					<integer>{{.IKEDHGroup}}</integer>
				</dict>
				<key>ChildSecurityAssociationParameters</key>
				<dict>
					<key>EncryptionAlgorithm</key>
					<string>{{.ESPEncryption}}</string>
					<key>IntegrityAlgorithm</key>
					<string>{{.ESPIntegrity}}</string>
					<key>DiffieHellmanGroup</key>
					<integer>{{.ESPDHGroup}}</integer>
				</dict>{{if .HasOnDemandRules}}
				<key>OnDemandEnabled</key>
				<integer>1</integer>
				<key>OnDemandRules</key>
				<array>
					<dict>
						<key>Action</key>
						<string>Connect</string>
					</dict>
				</array>{{end}}
			</dict>
		</dict>
	</array>
	<key>PayloadDisplayName</key>
	<string>{{.ProfileDisplayName}}</string>
	<key>PayloadDescription</key>
	<string>{{.ProfileDescription}}</string>
	<key>PayloadIdentifier</key>
	<string>com.privycs.vpn.profile.{{.ProfileUUID}}</string>
	<key>PayloadUUID</key>
	<string>{{.ProfileUUID}}</string>
	<key>PayloadType</key>
	<string>Configuration</string>
	<key>PayloadVersion</key>
	<integer>1</integer>{{if .OrganizationName}}
	<key>PayloadOrganization</key>
	<string>{{.OrganizationName}}</string>{{end}}
	<key>PayloadRemovalDisallowed</key>
	<false/>
</dict>
</plist>`

// iosTemplateData holds the expanded parameters for the iOS template.
type iosTemplateData struct {
	MobileProfileParams
	ProfileUUID      string
	CertUUID         string
	CAUUID           string
	VPNUUID          string
	CACommonName     string
	IKEEncryption    string
	IKEIntegrity     string
	IKEDHGroup       int
	ESPEncryption    string
	ESPIntegrity     string
	ESPDHGroup       int
	HasOnDemandRules bool
}

// generateIOSMobileConfig generates an Apple Configuration Profile (.mobileconfig)
// for IKEv2 VPN with certificate-based authentication.
func generateIOSMobileConfig(params MobileProfileParams, caCommonName string) ([]byte, error) {
	// When DB proposals are empty, use the same defaults as the agent's
	// strongSwan config generator to ensure client and server proposals match.
	ikeProposals := params.IKEProposals
	if ikeProposals == "" {
		ikeProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}
	espProposals := params.ESPProposals
	if espProposals == "" {
		// Include DH group for PFS in Child SA, matching the IKE default
		espProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}

	// Parse IKE proposals into Apple-compatible values
	ikeEnc, ikeInt, ikeDH := parseProposalForApple(ikeProposals)
	espEnc, espInt, espDH := parseProposalForApple(espProposals)

	data := iosTemplateData{
		MobileProfileParams: params,
		ProfileUUID:         uuid.New().String(),
		CertUUID:            uuid.New().String(),
		CAUUID:              uuid.New().String(),
		VPNUUID:             uuid.New().String(),
		CACommonName:        caCommonName,
		IKEEncryption:       ikeEnc,
		IKEIntegrity:        ikeInt,
		IKEDHGroup:          ikeDH,
		ESPEncryption:       espEnc,
		ESPIntegrity:        espInt,
		ESPDHGroup:          espDH,
		HasOnDemandRules:    true,
	}

	tmpl, err := template.New("mobileconfig").Parse(iosMobileConfigTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.Bytes(), nil
}

// parseProposalForApple converts strongSwan proposal strings to Apple VPN profile values.
// Input: "aes256-sha256-modp2048" or "aes256gcm16-sha384-ecp384"
// Returns: encryption algorithm, integrity algorithm, DH group number
func parseProposalForApple(proposal string) (encryption, integrity string, dhGroup int) {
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

// ============================================================================
// ANDROID .sswan GENERATION
// ============================================================================

// SSWANProfile represents the strongSwan Android app profile format.
type SSWANProfile struct {
	UUID           string         `json:"uuid"`
	Name           string         `json:"name"`
	Type           string         `json:"type"`
	Remote         SSWANRemote    `json:"remote"`
	Local          SSWANLocal     `json:"local"`
	SplitTunneling []string       `json:"split-tunneling,omitempty"`
}

// SSWANRemote contains the remote (server) configuration.
type SSWANRemote struct {
	Addr string `json:"addr"`
	ID   string `json:"id,omitempty"`
}

// SSWANLocal contains the local (client) configuration.
type SSWANLocal struct {
	ID   string `json:"id,omitempty"`
	P12  string `json:"p12,omitempty"`
}

// generateAndroidSSWANProfile generates a strongSwan Android app profile (.sswan).
// The profile is a JSON file containing connection parameters and an embedded
// PKCS#12 bundle as base64.
func generateAndroidSSWANProfile(params MobileProfileParams) ([]byte, error) {
	profile := SSWANProfile{
		UUID: uuid.New().String(),
		Name: params.ProfileDisplayName,
		Type: "ikev2-cert",
		Remote: SSWANRemote{
			Addr: params.RemoteAddress,
			ID:   params.RemoteID,
		},
		Local: SSWANLocal{
			ID:  params.LocalID,
			P12: params.PKCS12Base64,
		},
		SplitTunneling: params.BypassNetworks,
	}

	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal sswan profile: %w", err)
	}

	return data, nil
}

// ============================================================================
// PROFILE DATA BUILDER
// ============================================================================

// buildMobileProfileParams constructs MobileProfileParams from database records.
// This is called by the API handlers after loading connection, interface, and
// certificate data from the database.
func buildMobileProfileParams(
	connectionName, remoteAddress, remoteID, localID string,
	ikeProposals, espProposals string,
	pkcs12Data []byte,
	pkcs12Password string,
	bypassNetworks []string,
	orgName string,
	caCertPEM string,
	caKeyType string,
) MobileProfileParams {
	displayName := connectionName
	if displayName == "" {
		displayName = "Privycs VPN"
	}

	p12Base64 := base64.StdEncoding.EncodeToString(pkcs12Data)

	// Convert CA certificate PEM to DER base64 for Apple trust root payload
	var caCertBase64 string
	if caCertPEM != "" {
		block, _ := pem.Decode([]byte(caCertPEM))
		if block != nil {
			caCertBase64 = base64.StdEncoding.EncodeToString(block.Bytes)
		}
	}

	// Map CA key type to Apple CertificateType value
	certKeyType := "RSA"
	switch strings.ToLower(caKeyType) {
	case "ecdsa", "ec":
		certKeyType = "ECDSA384"
	case "rsa", "":
		certKeyType = "RSA"
	}

	return MobileProfileParams{
		ConnectionName:     connectionName,
		RemoteAddress:      remoteAddress,
		RemoteID:           remoteID,
		LocalID:            localID,
		IKEProposals:       ikeProposals,
		ESPProposals:       espProposals,
		PKCS12Base64:       p12Base64,
		PKCS12Password:     pkcs12Password,
		CACertBase64:       caCertBase64,
		CertKeyType:        certKeyType,
		BypassNetworks:     bypassNetworks,
		ProfileDisplayName: displayName,
		ProfileDescription: fmt.Sprintf("IKEv2 VPN profile for %s", displayName),
		OrganizationName:   orgName,
	}
}
