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
// WINDOWS POWERSHELL PROFILE GENERATION
// ============================================================================

// Windows polyglot .cmd template for IKEv2 VPN setup with certificate auth.
// The file works as both a .cmd batch script AND a PowerShell script:
//   - When double-clicked: the batch section auto-elevates as Administrator
//     and re-launches itself as PowerShell with -ExecutionPolicy Bypass
//   - The PowerShell section handles cert import + VPN creation
// No manual steps required -- just double-click.
const windowsPowerShellTemplate = `<# :
@echo off
title Privycs VPN Setup - {{.ConnectionName}}
:: =========================================================================
:: Privycs VPN Setup - {{.ConnectionName}}
:: =========================================================================
:: Double-click this file to install. Administrator privileges will be
:: requested automatically.
:: =========================================================================

:: Check for administrator privileges
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo Requesting administrator privileges...
    powershell -Command "Start-Process cmd.exe -ArgumentList '/c \"%~f0\"' -Verb RunAs"
    exit /b
)

:: Copy as .ps1 and run (PowerShell requires .ps1 extension)
copy "%~f0" "%TEMP%\privycs-vpn-setup.ps1" >nul
powershell -ExecutionPolicy Bypass -NoProfile -File "%TEMP%\privycs-vpn-setup.ps1"
del "%TEMP%\privycs-vpn-setup.ps1" >nul 2>&1
echo.
pause
exit /b
#>

# =============================================================================
# Privycs VPN Setup - {{.ConnectionName}}
# =============================================================================

$ErrorActionPreference = "Stop"
$VPNName = "{{.ConnectionName}}"

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " Privycs VPN Setup: $VPNName" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# ---------------------------------------------------------------------------
# Step 1: Import CA Certificate into Trusted Root Store
# ---------------------------------------------------------------------------
Write-Host "[1/5] Importing CA certificate..." -ForegroundColor Yellow

$caCertBase64 = @"
{{.CACertBase64Wrapped}}
"@

$caCertBytes = [Convert]::FromBase64String(($caCertBase64 -replace '\s',''))
$caCert = [System.Security.Cryptography.X509Certificates.X509Certificate2]::new($caCertBytes)
$caStore = New-Object System.Security.Cryptography.X509Certificates.X509Store("Root", "LocalMachine")
$caStore.Open("ReadWrite")
$caStore.Add($caCert)
$caStore.Close()
Write-Host "  CA certificate imported: $($caCert.Subject)" -ForegroundColor Green

# ---------------------------------------------------------------------------
# Step 2: Import Client PKCS#12 Certificate
# ---------------------------------------------------------------------------
Write-Host "[2/5] Importing client certificate..." -ForegroundColor Yellow

# Remove any existing client certs from the same CA to avoid certificate selection conflicts.
# Windows IKEv2 can pick the wrong cert when multiple certs from the same CA exist.
$caThumbprint = $caCert.Thumbprint
Get-ChildItem Cert:\LocalMachine\My | Where-Object {
    $chain = New-Object System.Security.Cryptography.X509Certificates.X509Chain
    $chain.Build($_) | Out-Null
    $chain.ChainElements | Where-Object { $_.Certificate.Thumbprint -eq $caThumbprint }
} | Remove-Item -Force -ErrorAction SilentlyContinue
Write-Host "  Cleaned up old certificates from same CA" -ForegroundColor DarkYellow

$p12Base64 = @"
{{.PKCS12Base64Wrapped}}
"@

$p12Bytes = [Convert]::FromBase64String(($p12Base64 -replace '\s',''))
$p12TempFile = [System.IO.Path]::Combine([System.IO.Path]::GetTempPath(), "privycs-cert-$([guid]::NewGuid().ToString('N').Substring(0,8)).p12")
[System.IO.File]::WriteAllBytes($p12TempFile, $p12Bytes)
$p12Password = ConvertTo-SecureString "{{.PKCS12Password}}" -AsPlainText -Force
$clientCert = Import-PfxCertificate -CertStoreLocation "Cert:\LocalMachine\My" -FilePath $p12TempFile -Password $p12Password
Remove-Item $p12TempFile -Force -ErrorAction SilentlyContinue
Write-Host "  Client certificate imported: $($clientCert.Subject)" -ForegroundColor Green

# ---------------------------------------------------------------------------
# Step 3: Configure IKEv2 Services and CRL Policy
# ---------------------------------------------------------------------------
Write-Host "[3/5] Configuring IKEv2 services..." -ForegroundColor Yellow

# Disable strong CRL checking for VPN connections.
# Self-signed CAs have no CRL Distribution Point, so Windows IKE rejects the
# certificate with "RevocationStatusUnknown" unless we disable this check.
$rasmanPath = "HKLM:\SYSTEM\CurrentControlSet\Services\RasMan\Parameters"
$currentCRL = Get-ItemProperty -Path $rasmanPath -Name "StrongCRLCheck" -ErrorAction SilentlyContinue
if (-not $currentCRL -or $currentCRL.StrongCRLCheck -ne 0) {
    Set-ItemProperty -Path $rasmanPath -Name "StrongCRLCheck" -Type DWord -Value 0 -Force
    Write-Host "  CRL revocation check disabled for VPN" -ForegroundColor DarkYellow
    # RasMan must be restarted for registry change to take effect
    Restart-Service RasMan
    Start-Sleep -Seconds 1
    Write-Host "  RasMan service restarted" -ForegroundColor Green
} else {
    Write-Host "  CRL policy already configured" -ForegroundColor Green
}

# Enable AES-256 and DH Group 14+ for IKEv2 (strongSwan requirement)
# Without this, Windows only proposes weak modp1024 (DH Group 2)
Set-ItemProperty -Path $rasmanPath -Name "NegotiateDH2048_AES256" -Type DWord -Value 2 -Force
Write-Host "  Enabled strong DH groups (modp2048+)" -ForegroundColor Green

# Ensure IKEEXT (IKE and AuthIP IPsec Keying Modules) is running
$ikeService = Get-Service -Name IKEEXT -ErrorAction SilentlyContinue
if ($ikeService) {
    if ($ikeService.StartType -eq "Disabled") {
        Set-Service IKEEXT -StartupType Manual
        Write-Host "  IKEEXT startup type set to Manual" -ForegroundColor DarkYellow
    }
    if ($ikeService.Status -ne "Running") {
        try {
            Start-Service IKEEXT -ErrorAction Stop
            Write-Host "  IKEEXT service started" -ForegroundColor Green
        } catch {
            Write-Host "  IKEEXT will auto-start on connect (trigger start)" -ForegroundColor DarkYellow
        }
    } else {
        Write-Host "  IKEEXT service already running" -ForegroundColor Green
    }
}

# ---------------------------------------------------------------------------
# Step 4: Create IKEv2 VPN Connection
# ---------------------------------------------------------------------------
Write-Host "[4/5] Creating VPN connection..." -ForegroundColor Yellow

# Remove existing connection with same name if present
if (Get-VpnConnection -Name $VPNName -AllUserConnection -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -AllUserConnection -Force
    Write-Host "  Removed existing all-user VPN: $VPNName" -ForegroundColor DarkYellow
}
if (Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -Force
    Write-Host "  Removed existing per-user VPN: $VPNName" -ForegroundColor DarkYellow
}

Add-VpnConnection ` + "`" + `
    -Name $VPNName ` + "`" + `
    -ServerAddress "{{.RemoteAddress}}" ` + "`" + `
    -TunnelType "Ikev2" ` + "`" + `
    -AuthenticationMethod "MachineCertificate" ` + "`" + `
    -EncryptionLevel "Required" ` + "`" + `
    -AllUserConnection

Write-Host "  VPN connection created: $VPNName" -ForegroundColor Green

# ---------------------------------------------------------------------------
# Step 5: Configure IPSec Security Parameters
# ---------------------------------------------------------------------------
Write-Host "[5/5] Configuring IPSec security parameters..." -ForegroundColor Yellow

Set-VpnConnectionIPsecConfiguration ` + "`" + `
    -ConnectionName $VPNName ` + "`" + `
    -AuthenticationTransformConstants {{.WinAuthTransform}} ` + "`" + `
    -CipherTransformConstants {{.WinCipherTransform}} ` + "`" + `
    -EncryptionMethod {{.WinEncryptionMethod}} ` + "`" + `
    -IntegrityCheckMethod {{.WinIntegrityCheck}} ` + "`" + `
    -DHGroup {{.WinDHGroup}} ` + "`" + `
    -PfsGroup {{.WinPfsGroup}} ` + "`" + `
    -AllUserConnection ` + "`" + `
    -Force

Write-Host "  IPSec parameters configured" -ForegroundColor Green

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " VPN Setup Complete!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Connection:  $VPNName"
Write-Host "Server:      {{.RemoteAddress}}"
Write-Host ""
Write-Host "To connect:"
Write-Host "  Settings > Network & Internet > VPN > $VPNName > Connect"
Write-Host "  Or run: rasphone -d $VPNName"
Write-Host ""
`

// windowsTemplateData holds the expanded parameters for the Windows PowerShell template.
type windowsTemplateData struct {
	MobileProfileParams
	CACertBase64Wrapped string
	PKCS12Base64Wrapped string
	WinAuthTransform    string
	WinCipherTransform  string
	WinEncryptionMethod string
	WinIntegrityCheck   string
	WinDHGroup          string
	WinPfsGroup         string
}

// generateWindowsPowerShellProfile generates a polyglot .cmd file that works as
// both a batch script and PowerShell script. The batch section auto-elevates as
// Administrator and re-launches the file as PowerShell with -ExecutionPolicy Bypass.
// The user just double-clicks the file -- no manual steps required.
func generateWindowsPowerShellProfile(params MobileProfileParams) ([]byte, error) {
	ikeProposals := params.IKEProposals
	if ikeProposals == "" {
		ikeProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}
	espProposals := params.ESPProposals
	if espProposals == "" {
		espProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}

	// Parse IKE proposals for Windows (IKE phase uses EncryptionMethod + IntegrityCheckMethod + DHGroup)
	_, _, winEnc, winInt, winDH, _ := parseProposalForWindows(ikeProposals)
	// Parse ESP proposals for Windows (ESP phase uses AuthTransform + CipherTransform + PfsGroup)
	winAuth, winCipher, _, _, _, winPfs := parseProposalForWindows(espProposals)

	data := windowsTemplateData{
		MobileProfileParams: params,
		CACertBase64Wrapped: wrapBase64(params.CACertBase64, 76),
		PKCS12Base64Wrapped: wrapBase64(params.PKCS12Base64, 76),
		WinAuthTransform:    winAuth,
		WinCipherTransform:  winCipher,
		WinEncryptionMethod: winEnc,
		WinIntegrityCheck:   winInt,
		WinDHGroup:          winDH,
		WinPfsGroup:         winPfs,
	}

	tmpl, err := template.New("windows-ps1").Parse(windowsPowerShellTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.Bytes(), nil
}

// parseProposalForWindows converts strongSwan proposal strings to Windows PowerShell
// VPN IPSec configuration enum values.
//
// Returns: authTransform, cipherTransform (ESP), encMethod, intCheck (IKE), dhGroup, pfsGroup
func parseProposalForWindows(proposal string) (authTransform, cipherTransform, encMethod, intCheck, dhGroup, pfsGroup string) {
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

// wrapBase64 splits a base64 string into lines of the given width for embedding
// in PowerShell here-strings.
func wrapBase64(b64 string, lineWidth int) string {
	if lineWidth <= 0 || len(b64) <= lineWidth {
		return b64
	}
	var sb strings.Builder
	for i := 0; i < len(b64); i += lineWidth {
		end := i + lineWidth
		if end > len(b64) {
			end = len(b64)
		}
		sb.WriteString(b64[i:end])
		if end < len(b64) {
			sb.WriteString("\n")
		}
	}
	return sb.String()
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

// ============================================================================
// WINDOWS EAP POWERSHELL PROFILE GENERATION
// ============================================================================

// Windows polyglot .cmd template for IKEv2 VPN setup with EAP authentication.
// Unlike the certificate-based template, this does NOT import a PKCS12 client
// certificate -- EAP users authenticate with username/password via EAP-MSCHAPv2.
// Only the CA certificate is imported to validate the server's identity.
const windowsEAPPowerShellTemplate = `<# :
@echo off
title Privycs VPN Setup (EAP) - {{.ConnectionName}}
:: =========================================================================
:: Privycs VPN Setup (EAP) - {{.ConnectionName}}
:: =========================================================================
:: Double-click this file to install. Administrator privileges will be
:: requested automatically.
:: =========================================================================

:: Check for administrator privileges
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo Requesting administrator privileges...
    powershell -Command "Start-Process cmd.exe -ArgumentList '/c \"%~f0\"' -Verb RunAs"
    exit /b
)

:: Copy as .ps1 and run (PowerShell requires .ps1 extension)
copy "%~f0" "%TEMP%\privycs-vpn-eap-setup.ps1" >nul
powershell -ExecutionPolicy Bypass -NoProfile -File "%TEMP%\privycs-vpn-eap-setup.ps1"
del "%TEMP%\privycs-vpn-eap-setup.ps1" >nul 2>&1
echo.
pause
exit /b
#>

# =============================================================================
# Privycs VPN Setup (EAP) - {{.ConnectionName}}
# =============================================================================

$ErrorActionPreference = "Stop"
$VPNName = "{{.ConnectionName}}"

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " Privycs VPN Setup (EAP): $VPNName" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# ---------------------------------------------------------------------------
# Step 1: Import CA Certificate into Trusted Root Store
# ---------------------------------------------------------------------------
Write-Host "[1/4] Importing CA certificate..." -ForegroundColor Yellow

$caCertBase64 = @"
{{.CACertBase64Wrapped}}
"@

$caCertBytes = [Convert]::FromBase64String(($caCertBase64 -replace '\s',''))
$caCert = [System.Security.Cryptography.X509Certificates.X509Certificate2]::new($caCertBytes)
$caStore = New-Object System.Security.Cryptography.X509Certificates.X509Store("Root", "LocalMachine")
$caStore.Open("ReadWrite")
$caStore.Add($caCert)
$caStore.Close()
Write-Host "  CA certificate imported: $($caCert.Subject)" -ForegroundColor Green

# ---------------------------------------------------------------------------
# Step 2: Configure IKEv2 Services, CRL Policy, and DH Groups
# ---------------------------------------------------------------------------
Write-Host "[2/4] Configuring IKEv2 services..." -ForegroundColor Yellow

# Disable strong CRL checking for VPN connections.
# Self-signed CAs have no CRL Distribution Point, so Windows IKE rejects the
# certificate with "RevocationStatusUnknown" unless we disable this check.
$rasmanPath = "HKLM:\SYSTEM\CurrentControlSet\Services\RasMan\Parameters"
$currentCRL = Get-ItemProperty -Path $rasmanPath -Name "StrongCRLCheck" -ErrorAction SilentlyContinue
if (-not $currentCRL -or $currentCRL.StrongCRLCheck -ne 0) {
    Set-ItemProperty -Path $rasmanPath -Name "StrongCRLCheck" -Type DWord -Value 0 -Force
    Write-Host "  CRL revocation check disabled for VPN" -ForegroundColor DarkYellow
    # RasMan must be restarted for registry change to take effect
    Restart-Service RasMan
    Start-Sleep -Seconds 1
    Write-Host "  RasMan service restarted" -ForegroundColor Green
} else {
    Write-Host "  CRL policy already configured" -ForegroundColor Green
}

# Enable AES-256 and DH Group 14+ for IKEv2 (strongSwan requirement)
# Without this, Windows only proposes weak modp1024 (DH Group 2)
Set-ItemProperty -Path $rasmanPath -Name "NegotiateDH2048_AES256" -Type DWord -Value 2 -Force
Write-Host "  Enabled strong DH groups (modp2048+)" -ForegroundColor Green

# Ensure IKEEXT (IKE and AuthIP IPsec Keying Modules) is running
$ikeService = Get-Service -Name IKEEXT -ErrorAction SilentlyContinue
if ($ikeService) {
    if ($ikeService.StartType -eq "Disabled") {
        Set-Service IKEEXT -StartupType Manual
        Write-Host "  IKEEXT startup type set to Manual" -ForegroundColor DarkYellow
    }
    if ($ikeService.Status -ne "Running") {
        try {
            Start-Service IKEEXT -ErrorAction Stop
            Write-Host "  IKEEXT service started" -ForegroundColor Green
        } catch {
            Write-Host "  IKEEXT will auto-start on connect (trigger start)" -ForegroundColor DarkYellow
        }
    } else {
        Write-Host "  IKEEXT service already running" -ForegroundColor Green
    }
}

# ---------------------------------------------------------------------------
# Step 3: Create IKEv2 VPN Connection with EAP Authentication
# ---------------------------------------------------------------------------
Write-Host "[3/4] Creating VPN connection (EAP)..." -ForegroundColor Yellow

# Remove existing connection with same name if present
if (Get-VpnConnection -Name $VPNName -AllUserConnection -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -AllUserConnection -Force
    Write-Host "  Removed existing all-user VPN: $VPNName" -ForegroundColor DarkYellow
}
if (Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -Force
    Write-Host "  Removed existing per-user VPN: $VPNName" -ForegroundColor DarkYellow
}

Add-VpnConnection ` + "`" + `
    -Name $VPNName ` + "`" + `
    -ServerAddress "{{.RemoteAddress}}" ` + "`" + `
    -TunnelType "Ikev2" ` + "`" + `
    -AuthenticationMethod "EAP" ` + "`" + `
    -EncryptionLevel "Required"

Write-Host "  VPN connection created (EAP auth): $VPNName" -ForegroundColor Green

# ---------------------------------------------------------------------------
# Step 4: Configure IPSec Security Parameters
# ---------------------------------------------------------------------------
Write-Host "[4/4] Configuring IPSec security parameters..." -ForegroundColor Yellow

Set-VpnConnectionIPsecConfiguration ` + "`" + `
    -ConnectionName $VPNName ` + "`" + `
    -AuthenticationTransformConstants {{.WinAuthTransform}} ` + "`" + `
    -CipherTransformConstants {{.WinCipherTransform}} ` + "`" + `
    -EncryptionMethod {{.WinEncryptionMethod}} ` + "`" + `
    -IntegrityCheckMethod {{.WinIntegrityCheck}} ` + "`" + `
    -DHGroup {{.WinDHGroup}} ` + "`" + `
    -PfsGroup {{.WinPfsGroup}} ` + "`" + `
    -Force

Write-Host "  IPSec parameters configured" -ForegroundColor Green

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " VPN Setup Complete!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Connection:  $VPNName"
Write-Host "Server:      {{.RemoteAddress}}"
Write-Host "Auth:        EAP (username/password)"
Write-Host ""
Write-Host "To connect:"
Write-Host "  Settings > Network & Internet > VPN > $VPNName > Connect"
Write-Host "  Or run: rasphone -d $VPNName"
Write-Host ""
Write-Host "You will be prompted for your username and password" -ForegroundColor Yellow
Write-Host "when connecting for the first time."
Write-Host ""
`

// windowsEAPTemplateData holds the expanded parameters for the Windows EAP template.
// Simpler than the cert-based version -- no PKCS12 fields needed.
type windowsEAPTemplateData struct {
	ConnectionName     string
	RemoteAddress      string
	CACertBase64Wrapped string
	WinAuthTransform    string
	WinCipherTransform  string
	WinEncryptionMethod string
	WinIntegrityCheck   string
	WinDHGroup          string
	WinPfsGroup         string
}

// generateWindowsEAPProfile generates a polyglot .cmd file for Windows IKEv2
// VPN setup with EAP-MSCHAPv2 authentication. Unlike the cert-based profile,
// this only imports the CA certificate (to verify the server) and sets the
// authentication method to "EAP" instead of "MachineCertificate".
func generateWindowsEAPProfile(connectionName, remoteAddress, caCertBase64, ikeProposals, espProposals string) ([]byte, error) {
	if ikeProposals == "" {
		ikeProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}
	if espProposals == "" {
		espProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}

	// Parse IKE proposals for Windows (IKE phase uses EncryptionMethod + IntegrityCheckMethod + DHGroup)
	_, _, winEnc, winInt, winDH, _ := parseProposalForWindows(ikeProposals)
	// Parse ESP proposals for Windows (ESP phase uses AuthTransform + CipherTransform + PfsGroup)
	winAuth, winCipher, _, _, _, winPfs := parseProposalForWindows(espProposals)

	data := windowsEAPTemplateData{
		ConnectionName:      connectionName,
		RemoteAddress:       remoteAddress,
		CACertBase64Wrapped: wrapBase64(caCertBase64, 76),
		WinAuthTransform:    winAuth,
		WinCipherTransform:  winCipher,
		WinEncryptionMethod: winEnc,
		WinIntegrityCheck:   winInt,
		WinDHGroup:          winDH,
		WinPfsGroup:         winPfs,
	}

	tmpl, err := template.New("windows-eap").Parse(windowsEAPPowerShellTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse EAP template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute EAP template: %w", err)
	}

	return buf.Bytes(), nil
}
