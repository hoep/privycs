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
	ID       string `json:"id,omitempty"`
	P12      string `json:"p12,omitempty"`
	Password string `json:"p12-password,omitempty"`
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
			ID:       params.LocalID,
			P12:      params.PKCS12Base64,
			Password: params.PKCS12Password,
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
# Step 2: Import Client PKCS#12 Certificate
# ---------------------------------------------------------------------------
Write-Host "[2/4] Importing client certificate..." -ForegroundColor Yellow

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

# Use certutil for PKCS12 import - the most reliable method for machine certificates.
# Unlike Import-PfxCertificate and .NET X509Certificate2, certutil always stores the
# private key in the machine key container when run elevated, which is required for
# the IKEEXT service (runs as Network Service) to access the key.
$certutilOutput = certutil -f -p "{{.PKCS12Password}}" -importPFX My $p12TempFile 2>&1
$certutilExitCode = $LASTEXITCODE
Remove-Item $p12TempFile -Force -ErrorAction SilentlyContinue

if ($certutilExitCode -ne 0) {
    Write-Host "  ERROR: certutil import failed (exit code $certutilExitCode)" -ForegroundColor Red
    Write-Host "  $certutilOutput" -ForegroundColor Red
    Write-Host "" -ForegroundColor Red
    Write-Host "  Trying fallback import via .NET..." -ForegroundColor Yellow
    $p12TempFile2 = [System.IO.Path]::Combine([System.IO.Path]::GetTempPath(), "privycs-cert-fb.p12")
    [System.IO.File]::WriteAllBytes($p12TempFile2, $p12Bytes)
    $keyFlags = [System.Security.Cryptography.X509Certificates.X509KeyStorageFlags]::MachineKeySet -bor ` + "`" + `
                [System.Security.Cryptography.X509Certificates.X509KeyStorageFlags]::PersistKeySet -bor ` + "`" + `
                [System.Security.Cryptography.X509Certificates.X509KeyStorageFlags]::Exportable
    $fallbackCert = [System.Security.Cryptography.X509Certificates.X509Certificate2]::new($p12TempFile2, "{{.PKCS12Password}}", $keyFlags)
    $myStore = New-Object System.Security.Cryptography.X509Certificates.X509Store("My", "LocalMachine")
    $myStore.Open("ReadWrite")
    $myStore.Add($fallbackCert)
    $myStore.Close()
    Remove-Item $p12TempFile2 -Force -ErrorAction SilentlyContinue
    Write-Host "  Fallback import completed" -ForegroundColor Yellow
} else {
    Write-Host "  certutil import successful" -ForegroundColor Green
}

# Verify the certificate was imported with a usable private key.
# Find the most recently imported cert issued by our CA (match by issuer thumbprint).
$clientCert = Get-ChildItem Cert:\LocalMachine\My | Where-Object {
    $chain = New-Object System.Security.Cryptography.X509Certificates.X509Chain
    $chain.Build($_) | Out-Null
    ($chain.ChainElements | Where-Object { $_.Certificate.Thumbprint -eq $caThumbprint }) -ne $null
} | Sort-Object NotBefore -Descending | Select-Object -First 1

if ($clientCert -and $clientCert.HasPrivateKey) {
    Write-Host "  Client certificate verified: $($clientCert.Subject)" -ForegroundColor Green
    Write-Host "  HasPrivateKey: True | Thumbprint: $($clientCert.Thumbprint)" -ForegroundColor Green
} elseif ($clientCert) {
    Write-Host "  WARNING: Certificate found but private key NOT accessible" -ForegroundColor Red
    Write-Host "  HasPrivateKey: $($clientCert.HasPrivateKey)" -ForegroundColor Red
} else {
    Write-Host "  WARNING: Could not verify certificate by CA chain, checking by recency..." -ForegroundColor Yellow
    $clientCert = Get-ChildItem Cert:\LocalMachine\My | Sort-Object NotBefore -Descending | Select-Object -First 1
    if ($clientCert -and $clientCert.HasPrivateKey) {
        Write-Host "  Found recent cert: $($clientCert.Subject) | HasPrivateKey: True" -ForegroundColor Green
    } else {
        Write-Host "  ERROR: No usable certificate found in LocalMachine\My" -ForegroundColor Red
        Get-ChildItem Cert:\LocalMachine\My | Format-Table Subject, Thumbprint, HasPrivateKey -AutoSize
    }
}

# Restart IKEEXT service to pick up new certificate
# IKEEXT caches the list of available machine certificates and may not
# recognize newly imported certs until restarted.
$ikeService = Get-Service -Name IKEEXT -ErrorAction SilentlyContinue
if ($ikeService -and $ikeService.Status -eq "Running") {
    Restart-Service IKEEXT -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 1
    Write-Host "  IKEEXT service restarted (certificate cache refreshed)" -ForegroundColor Green
}

# ---------------------------------------------------------------------------
# Step 3: Configure IKEv2 Services and CRL Policy
# ---------------------------------------------------------------------------
Write-Host "[3/4] Configuring IKEv2 services..." -ForegroundColor Yellow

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
Write-Host "[4/4] Creating VPN connection..." -ForegroundColor Yellow

# Remove existing connection with same name if present (check both all-user and per-user)
if (Get-VpnConnection -Name $VPNName -AllUserConnection -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -AllUserConnection -Force
    Write-Host "  Removed existing all-user VPN: $VPNName" -ForegroundColor DarkYellow
}
if (Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -Force
    Write-Host "  Removed existing per-user VPN: $VPNName" -ForegroundColor DarkYellow
}

# Create per-user VPN connection (NOT AllUserConnection).
# Windows IKEEXT has a known issue where AllUserConnection and/or
# Set-VpnConnectionIPsecConfiguration break machine certificate selection
# (error 13806). Per-user connections with default crypto work correctly.
# The server accepts Windows default proposals (aes256-sha1 ESP with
# NegotiateDH2048_AES256=2 for IKE aes256-sha256-modp2048).
# Force IPv4 transport for the VPN tunnel. The server's CHILD_SA covers both
# 0.0.0.0/0 AND ::/0 (full IPv4+IPv6 tunnel). If Windows connects via IPv6,
# the ::/0 default route through the VPN adapter captures the tunnel's own
# IPv6 transport traffic, creating a routing loop (0 bytes on CHILD_SA, total
# connectivity loss). By pinning the FQDN to its IPv4 address in the hosts
# file, Windows uses IPv4 transport. The IPv4 host route exception prevents
# a routing loop for the 0.0.0.0/0 route.
$serverFQDN = "{{.RemoteAddress}}"
$hostsFile = "$env:SystemRoot\System32\drivers\etc\hosts"
$serverIPv4 = $null
try {
    $serverIPv4 = ([System.Net.Dns]::GetHostAddresses($serverFQDN) |
        Where-Object { $_.AddressFamily -eq 'InterNetwork' } |
        Select-Object -First 1).IPAddressToString
} catch {}

if ($serverIPv4) {
    # Remove any existing hosts entry for this FQDN, then add IPv4 pin
    $hostsContent = Get-Content $hostsFile -ErrorAction SilentlyContinue
    $filtered = $hostsContent | Where-Object { $_ -notmatch [regex]::Escape($serverFQDN) }
    $filtered += "# Privycs VPN - force IPv4 transport (prevents IPv6 routing loop)"
    $filtered += "$serverIPv4 $serverFQDN"
    $filtered | Set-Content $hostsFile -Force
    Write-Host "  Pinned $serverFQDN -> $serverIPv4 in hosts file (IPv4 transport)" -ForegroundColor Green
    # Flush DNS cache so Windows picks up the hosts entry immediately
    ipconfig /flushdns | Out-Null
} else {
    Write-Host "  WARNING: Could not resolve $serverFQDN to IPv4" -ForegroundColor Red
    Write-Host "  VPN may use IPv6 transport (risk of routing loop)" -ForegroundColor Red
}

Add-VpnConnection ` + "`" + `
    -Name $VPNName ` + "`" + `
    -ServerAddress $serverFQDN ` + "`" + `
    -TunnelType "Ikev2" ` + "`" + `
    -AuthenticationMethod "MachineCertificate" ` + "`" + `
    -EncryptionLevel "Required" ` + "`" + `
    -SplitTunneling $false

# Belt-and-suspenders: explicitly set SplitTunneling off after creation.
# Some Windows versions/builds may not honor the Add-VpnConnection flag reliably.
Set-VpnConnection -Name $VPNName -SplitTunneling $false -ErrorAction SilentlyContinue

# Verify the VPN connection was created correctly
$vpnCheck = Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue
if ($vpnCheck) {
    Write-Host "  VPN connection created: $VPNName (per-user, full tunnel)" -ForegroundColor Green
    if ($vpnCheck.SplitTunneling) {
        Write-Host "  WARNING: SplitTunneling is ON - forcing OFF..." -ForegroundColor Red
        Set-VpnConnection -Name $VPNName -SplitTunneling $false
        $vpnCheck = Get-VpnConnection -Name $VPNName
        if ($vpnCheck.SplitTunneling) {
            Write-Host "  CRITICAL: SplitTunneling could not be disabled!" -ForegroundColor Red
            Write-Host "  Run manually: Set-VpnConnection -Name $VPNName -SplitTunneling 0" -ForegroundColor Red
        } else {
            Write-Host "  SplitTunneling forced OFF successfully" -ForegroundColor Green
        }
    } else {
        Write-Host "  SplitTunneling: OFF (full tunnel - all traffic through VPN)" -ForegroundColor Green
    }
    Write-Host "  ServerAddress:  $($vpnCheck.ServerAddress)" -ForegroundColor Gray
    Write-Host "  TunnelType:     $($vpnCheck.TunnelType)" -ForegroundColor Gray
    Write-Host "  AuthMethod:     $($vpnCheck.AuthenticationMethod)" -ForegroundColor Gray
} else {
    Write-Host "  CRITICAL: VPN connection was not created!" -ForegroundColor Red
}
Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " VPN Setup Complete!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Connection:  $VPNName"
Write-Host "Server:      $serverFQDN$(if ($serverIPv4) { ' (' + $serverIPv4 + ')' })"
Write-Host "Mode:        Full tunnel (IPv4 + IPv6, no leakage)"
Write-Host ""
Write-Host "To connect:"
Write-Host "  rasphone -d '$VPNName'"
Write-Host "  Or: Settings > Network & Internet > VPN > $VPNName > Connect"
Write-Host ""
Write-Host "To verify (while connected):" -ForegroundColor Yellow
Write-Host "  route print 0.0.0.0   (should show VPN adapter as default route)"
Write-Host "  curl ipinfo.io        (should show VPN exit IP, NOT your ISP)"
Write-Host ""
{{if .BypassNetworks}}Write-Host "Bypass networks (routed locally, not through VPN):" -ForegroundColor Yellow
{{range .BypassNetworks}}Write-Host "  - {{.}}"
{{end}}Write-Host ""
{{end}}
`

// windowsTemplateData holds the expanded parameters for the Windows PowerShell template.
// No custom IPsec configuration is needed -- the server accepts Windows' default
// proposals (aes256-sha1 ESP, aes256-sha256-modp2048 IKE with NegotiateDH2048_AES256=2).
type windowsTemplateData struct {
	MobileProfileParams
	CACertBase64Wrapped string
	PKCS12Base64Wrapped string
}

// generateWindowsPowerShellProfile generates a polyglot .cmd file that works as
// both a batch script and PowerShell script. The batch section auto-elevates as
// Administrator and re-launches the file as PowerShell with -ExecutionPolicy Bypass.
// The user just double-clicks the file -- no manual steps required.
func generateWindowsPowerShellProfile(params MobileProfileParams) ([]byte, error) {
	data := windowsTemplateData{
		MobileProfileParams: params,
		CACertBase64Wrapped: wrapBase64(params.CACertBase64, 76),
		PKCS12Base64Wrapped: wrapBase64(params.PKCS12Base64, 76),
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
// LINUX SHELL SCRIPT PROFILE GENERATION
// ============================================================================

// Linux shell script template for IKEv2 VPN setup with certificate auth.
// The script is a self-contained installer that:
//   - Detects the Linux distribution
//   - Installs strongSwan if not present
//   - Imports CA certificate, client cert, and private key
//   - Writes a swanctl connection config
//   - Reloads strongSwan and connects
const linuxShellTemplate = `#!/bin/bash
# =============================================================================
# Privycs VPN Setup - {{.ConnectionName}}
# =============================================================================
# Run as root: sudo bash {{.ScriptFilename}}
# =============================================================================

set -euo pipefail

CONNECTION_NAME="{{.ConnectionName}}"
CONNECTION_SAFE="{{.ConnectionSafe}}"
SERVER_FQDN="{{.RemoteAddress}}"
SERVER_ID="{{.RemoteID}}"
CLIENT_ID="{{.LocalID}}"
PKCS12_PASSWORD="{{.PKCS12Password}}"

# Embedded certificates (base64-encoded)
CA_CERT_B64="{{.CACertBase64}}"

PKCS12_B64="{{.PKCS12Base64}}"

# =============================================================================
# Step 1: Check root privileges
# =============================================================================
echo ""
echo "========================================"
echo " Privycs VPN Setup: $CONNECTION_NAME"
echo "========================================"
echo ""

if [[ $EUID -ne 0 ]]; then
    echo "ERROR: This script must be run as root"
    echo "Usage: sudo bash $0"
    exit 1
fi
echo "[1/6] Root privileges confirmed"

# =============================================================================
# Step 2: Detect distribution and install strongSwan + openssl
# =============================================================================
echo "[2/6] Checking dependencies..."

install_packages() {
    if command -v apt-get &>/dev/null; then
        # Debian / Ubuntu
        export DEBIAN_FRONTEND=noninteractive
        apt-get update -qq
        apt-get install -y -qq strongswan strongswan-swanctl libcharon-extra-plugins openssl >/dev/null 2>&1
    elif command -v dnf &>/dev/null; then
        # Fedora / RHEL 8+
        dnf install -y -q strongswan openssl >/dev/null 2>&1
    elif command -v yum &>/dev/null; then
        # RHEL 7 / CentOS 7
        yum install -y -q strongswan openssl >/dev/null 2>&1
    elif command -v pacman &>/dev/null; then
        # Arch Linux
        pacman -Sy --noconfirm --quiet strongswan openssl >/dev/null 2>&1
    elif command -v zypper &>/dev/null; then
        # openSUSE
        zypper install -y -q strongswan openssl >/dev/null 2>&1
    else
        echo "ERROR: Unsupported distribution. Please install strongSwan and openssl manually."
        exit 1
    fi
}

if ! command -v swanctl &>/dev/null; then
    echo "  Installing strongSwan..."
    install_packages
    echo "  strongSwan installed"
else
    echo "  strongSwan already installed"
fi

if ! command -v openssl &>/dev/null; then
    echo "  Installing openssl..."
    install_packages
fi
echo "  openssl available"

# =============================================================================
# Step 3: Decode and install CA certificate
# =============================================================================
echo "[3/6] Installing CA certificate..."

SWANCTL_DIR="/etc/swanctl"
CA_DIR="$SWANCTL_DIR/x509ca"
CERT_DIR="$SWANCTL_DIR/x509"
KEY_DIR="$SWANCTL_DIR/private"

mkdir -p "$CA_DIR" "$CERT_DIR" "$KEY_DIR"

# Decode CA certificate (DER) and convert to PEM
CA_FILE="$CA_DIR/${CONNECTION_SAFE}-ca.pem"
echo "$CA_CERT_B64" | base64 -d | openssl x509 -inform DER -out "$CA_FILE"
chmod 644 "$CA_FILE"
echo "  CA certificate: $CA_FILE"
echo "  Subject: $(openssl x509 -in "$CA_FILE" -noout -subject 2>/dev/null | sed 's/subject=//')"

# =============================================================================
# Step 4: Extract client certificate and private key from PKCS12
# =============================================================================
echo "[4/6] Extracting client certificate and key from PKCS12..."

P12_TEMP=$(mktemp /tmp/privycs-p12-XXXXXXXX.p12)
echo "$PKCS12_B64" | base64 -d > "$P12_TEMP"

CERT_FILE="$CERT_DIR/${CONNECTION_SAFE}-client.pem"
KEY_FILE="$KEY_DIR/${CONNECTION_SAFE}-client.pem"

# Extract client certificate
openssl pkcs12 -in "$P12_TEMP" -clcerts -nokeys -passin "pass:$PKCS12_PASSWORD" -out "$CERT_FILE" 2>/dev/null
chmod 644 "$CERT_FILE"
echo "  Client cert: $CERT_FILE"
echo "  Subject: $(openssl x509 -in "$CERT_FILE" -noout -subject 2>/dev/null | sed 's/subject=//')"

# Extract private key
openssl pkcs12 -in "$P12_TEMP" -nocerts -nodes -passin "pass:$PKCS12_PASSWORD" -out "$KEY_FILE" 2>/dev/null
chmod 600 "$KEY_FILE"
echo "  Private key: $KEY_FILE (mode 600)"

# Clean up temp file
rm -f "$P12_TEMP"

# =============================================================================
# Step 5: Write swanctl connection configuration
# =============================================================================
echo "[5/6] Writing swanctl configuration..."

CONF_DIR="$SWANCTL_DIR/conf.d"
mkdir -p "$CONF_DIR"
CONF_FILE="$CONF_DIR/${CONNECTION_SAFE}.conf"

cat > "$CONF_FILE" << 'SWANCTL_EOF'
connections {
    {{.ConnectionSafe}} {
        remote_addrs = {{.RemoteAddress}}
        vips = 0.0.0.0, ::

        local {
            auth = pubkey
            certs = {{.ConnectionSafe}}-client.pem
            id = {{.LocalID}}
        }

        remote {
            auth = pubkey
            id = {{.RemoteID}}
        }

        children {
            {{.ConnectionSafe}} {
                remote_ts = 0.0.0.0/0, ::/0
                start_action = start
                dpd_action = restart
            }
        }
    }
}
SWANCTL_EOF

chmod 644 "$CONF_FILE"
echo "  Config: $CONF_FILE"

# =============================================================================
# Step 6: Reload strongSwan and connect
# =============================================================================
echo "[6/6] Activating VPN connection..."

# Ensure strongSwan is running
if systemctl is-active --quiet strongswan 2>/dev/null; then
    SWAN_SERVICE="strongswan"
elif systemctl is-active --quiet strongswan-starter 2>/dev/null; then
    SWAN_SERVICE="strongswan-starter"
else
    # Try to start strongSwan
    for svc in strongswan strongswan-starter; do
        if systemctl list-unit-files "$svc.service" &>/dev/null; then
            systemctl enable --now "$svc" 2>/dev/null && SWAN_SERVICE="$svc" && break
        fi
    done
fi

if [[ -z "${SWAN_SERVICE:-}" ]]; then
    echo "  WARNING: Could not find strongSwan service"
    echo "  Please start strongSwan manually, then run:"
    echo "    swanctl --load-all"
    echo "    swanctl --initiate --child $CONNECTION_SAFE"
else
    echo "  strongSwan service: $SWAN_SERVICE (active)"

    # Reload all credentials and connections
    swanctl --load-all 2>/dev/null || true

    # Initiate the connection
    echo "  Connecting to $SERVER_FQDN..."
    if swanctl --initiate --child "$CONNECTION_SAFE" 2>/dev/null; then
        echo "  VPN connection established!"
    else
        echo "  WARNING: Initial connection attempt failed"
        echo "  The connection will retry automatically (start_action = start)"
        echo "  Check status with: swanctl --list-sas"
    fi
fi

echo ""
echo "========================================"
echo " VPN Setup Complete!"
echo "========================================"
echo ""
echo "Connection:  $CONNECTION_NAME"
echo "Server:      $SERVER_FQDN"
echo "Mode:        Full tunnel (IPv4 + IPv6)"
echo ""
echo "Useful commands:"
echo "  swanctl --list-sas              # Show active connections"
echo "  swanctl --initiate --child $CONNECTION_SAFE   # Connect"
echo "  swanctl --terminate --child $CONNECTION_SAFE  # Disconnect"
echo "  swanctl --load-all              # Reload configuration"
echo "  journalctl -u ${SWAN_SERVICE:-strongswan} -f  # View logs"
echo ""
echo "Files installed:"
echo "  $CA_FILE"
echo "  $CERT_FILE"
echo "  $KEY_FILE"
echo "  $CONF_FILE"
echo ""
echo "To uninstall:"
echo "  swanctl --terminate --child $CONNECTION_SAFE"
echo "  rm -f $CA_FILE $CERT_FILE $KEY_FILE $CONF_FILE"
echo "  swanctl --load-all"
echo ""
`

// linuxTemplateData holds the expanded parameters for the Linux shell script template.
type linuxTemplateData struct {
	ConnectionName  string
	ConnectionSafe  string
	ScriptFilename  string
	RemoteAddress   string
	RemoteID        string
	LocalID         string
	PKCS12Password  string
	CACertBase64    string
	PKCS12Base64    string
}

// generateLinuxShellProfile generates a self-contained shell script (.sh) for
// Linux IKEv2 VPN setup with certificate-based authentication via strongSwan/swanctl.
func generateLinuxShellProfile(params MobileProfileParams) ([]byte, error) {
	// Create a filesystem-safe connection name (alphanumeric + hyphens only)
	safeName := sanitizeFilename(params.ConnectionName)

	data := linuxTemplateData{
		ConnectionName: params.ConnectionName,
		ConnectionSafe: safeName,
		ScriptFilename: safeName + "-vpn-setup.sh",
		RemoteAddress:  params.RemoteAddress,
		RemoteID:       params.RemoteID,
		LocalID:        params.LocalID,
		PKCS12Password: params.PKCS12Password,
		CACertBase64:   params.CACertBase64,
		PKCS12Base64:   params.PKCS12Base64,
	}

	tmpl, err := template.New("linux-sh").Parse(linuxShellTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Linux template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute Linux template: %w", err)
	}

	return buf.Bytes(), nil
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
Write-Host "[3/5] Creating VPN connection (EAP)..." -ForegroundColor Yellow

# Remove existing connection with same name if present
if (Get-VpnConnection -Name $VPNName -AllUserConnection -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -AllUserConnection -Force
    Write-Host "  Removed existing all-user VPN: $VPNName" -ForegroundColor DarkYellow
}
if (Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -Force
    Write-Host "  Removed existing per-user VPN: $VPNName" -ForegroundColor DarkYellow
}

# Force IPv4 transport for the VPN tunnel. The server's CHILD_SA covers both
# 0.0.0.0/0 AND ::/0 (full IPv4+IPv6 tunnel). If Windows connects via IPv6,
# the ::/0 default route through the VPN adapter captures the tunnel's own
# IPv6 transport traffic, creating a routing loop (0 bytes on CHILD_SA, total
# connectivity loss). By pinning the FQDN to its IPv4 address in the hosts
# file, Windows uses IPv4 transport.
$serverFQDN = "{{.RemoteAddress}}"
$hostsFile = "$env:SystemRoot\System32\drivers\etc\hosts"
$serverIPv4 = $null
try {
    $serverIPv4 = ([System.Net.Dns]::GetHostAddresses($serverFQDN) |
        Where-Object { $_.AddressFamily -eq 'InterNetwork' } |
        Select-Object -First 1).IPAddressToString
} catch {}

if ($serverIPv4) {
    # Remove any existing hosts entry for this FQDN, then add IPv4 pin
    $hostsContent = Get-Content $hostsFile -ErrorAction SilentlyContinue
    $filtered = $hostsContent | Where-Object { $_ -notmatch [regex]::Escape($serverFQDN) }
    $filtered += "# Privycs VPN - force IPv4 transport (prevents IPv6 routing loop)"
    $filtered += "$serverIPv4 $serverFQDN"
    $filtered | Set-Content $hostsFile -Force
    Write-Host "  Pinned $serverFQDN -> $serverIPv4 in hosts file (IPv4 transport)" -ForegroundColor Green
    # Flush DNS cache so Windows picks up the hosts entry immediately
    ipconfig /flushdns | Out-Null
} else {
    Write-Host "  WARNING: Could not resolve $serverFQDN to IPv4" -ForegroundColor Red
    Write-Host "  VPN may use IPv6 transport (risk of routing loop)" -ForegroundColor Red
}

Add-VpnConnection ` + "`" + `
    -Name $VPNName ` + "`" + `
    -ServerAddress $serverFQDN ` + "`" + `
    -TunnelType "Ikev2" ` + "`" + `
    -AuthenticationMethod "EAP" ` + "`" + `
    -EncryptionLevel "Required" ` + "`" + `
    -SplitTunneling $false

# Belt-and-suspenders: explicitly set SplitTunneling off after creation.
# Some Windows versions/builds may not honor the Add-VpnConnection flag reliably.
Set-VpnConnection -Name $VPNName -SplitTunneling $false -ErrorAction SilentlyContinue

# Verify the VPN connection was created correctly
$vpnCheck = Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue
if ($vpnCheck) {
    Write-Host "  VPN connection created (EAP auth): $VPNName" -ForegroundColor Green
    if ($vpnCheck.SplitTunneling) {
        Write-Host "  WARNING: SplitTunneling is ON - forcing OFF..." -ForegroundColor Red
        Set-VpnConnection -Name $VPNName -SplitTunneling $false
        $vpnCheck = Get-VpnConnection -Name $VPNName
        if ($vpnCheck.SplitTunneling) {
            Write-Host "  CRITICAL: SplitTunneling could not be disabled!" -ForegroundColor Red
            Write-Host "  Run manually: Set-VpnConnection -Name $VPNName -SplitTunneling 0" -ForegroundColor Red
        } else {
            Write-Host "  SplitTunneling forced OFF successfully" -ForegroundColor Green
        }
    } else {
        Write-Host "  SplitTunneling: OFF (full tunnel - all traffic through VPN)" -ForegroundColor Green
    }
} else {
    Write-Host "  CRITICAL: VPN connection was not created!" -ForegroundColor Red
}

# ---------------------------------------------------------------------------
# Step 4: Configure IPSec Security Parameters
# ---------------------------------------------------------------------------
Write-Host "[4/5] Configuring IPSec security parameters..." -ForegroundColor Yellow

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

# ---------------------------------------------------------------------------
# Step 5: Final Verification
# ---------------------------------------------------------------------------
Write-Host "[5/5] Verifying setup..." -ForegroundColor Yellow

$vpnFinal = Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue
if ($vpnFinal) {
    Write-Host "  ServerAddress:  $($vpnFinal.ServerAddress)" -ForegroundColor Gray
    Write-Host "  TunnelType:     $($vpnFinal.TunnelType)" -ForegroundColor Gray
    Write-Host "  AuthMethod:     $($vpnFinal.AuthenticationMethod)" -ForegroundColor Gray
    Write-Host "  SplitTunneling: $($vpnFinal.SplitTunneling)" -ForegroundColor Gray
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " VPN Setup Complete!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Connection:  $VPNName"
Write-Host "Server:      $serverFQDN$(if ($serverIPv4) { ' (' + $serverIPv4 + ')' })"
Write-Host "Auth:        EAP (username/password)"
Write-Host "Mode:        Full tunnel (IPv4 + IPv6, no leakage)"
Write-Host ""
Write-Host "To connect:"
Write-Host "  Settings > Network & Internet > VPN > $VPNName > Connect"
Write-Host "  Or run: rasphone -d '$VPNName'"
Write-Host ""
Write-Host "You will be prompted for your username and password" -ForegroundColor Yellow
Write-Host "when connecting for the first time."
Write-Host ""
Write-Host "To verify (while connected):" -ForegroundColor Yellow
Write-Host "  route print 0.0.0.0   (should show VPN adapter as default route)"
Write-Host "  curl ipinfo.io        (should show VPN exit IP, NOT your ISP)"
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
