package services

import (
	"bytes"
	"fmt"
	"text/template"
)

// Windows EAP (EAP-based, CA-only) IKEv2 PowerShell profile generation,
// extracted from cmd/gateway's ipsec_mobile_profiles.go. Pure template
// rendering from flat primitives (no DB/state); the strongSwan deploy stays.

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
# Step 5: Configure DNS servers
# ---------------------------------------------------------------------------
{{if .DomainSuffixes}}$dnsSuffix = "{{index .DomainSuffixes 0}}"
Set-VpnConnection -Name $VPNName -DnsSuffix $dnsSuffix -ErrorAction SilentlyContinue
Write-Host "  DNS suffix: $dnsSuffix" -ForegroundColor Green
{{end}}{{if .DNSServers}}Write-Host "[5/6] Configuring DNS servers..." -ForegroundColor Yellow
$dnsServers = @({{range $i, $dns := .DNSServers}}{{if $i}},{{end}}"{{$dns}}"{{end}})
{{if .DomainSuffixes}}$nrptBase = "HKLM:\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig"
{{range $i, $suffix := .DomainSuffixes}}$nrptPath = "$nrptBase\Privycs-$VPNName-{{$i}}"
if (-not (Test-Path $nrptPath)) { New-Item -Path $nrptPath -Force | Out-Null }
Set-ItemProperty -Path $nrptPath -Name "Name" -Value @(".{{$suffix}}") -Type MultiString -Force
Set-ItemProperty -Path $nrptPath -Name "GenericDNSServers" -Value ($dnsServers -join ";") -Type String -Force
Set-ItemProperty -Path $nrptPath -Name "ConfigOptions" -Value 0x8 -Type DWord -Force
Write-Host "  NRPT rule: *.{{$suffix}} -> $($dnsServers -join ', ')" -ForegroundColor Green
{{end}}{{else}}$nrptPath = "HKLM:\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig\Privycs-$VPNName"
if (-not (Test-Path $nrptPath)) { New-Item -Path $nrptPath -Force | Out-Null }
Set-ItemProperty -Path $nrptPath -Name "GenericDNSServers" -Value ($dnsServers -join ";") -Type String -Force
Set-ItemProperty -Path $nrptPath -Name "ConfigOptions" -Value 0x8 -Type DWord -Force
Write-Host "  DNS servers: $($dnsServers -join ', ')" -ForegroundColor Green
{{end}}{{else}}Write-Host "[5/6] DNS: using system defaults" -ForegroundColor Gray
{{end}}
# ---------------------------------------------------------------------------
# Step 6: Final Verification
# ---------------------------------------------------------------------------
Write-Host "[6/6] Verifying setup..." -ForegroundColor Yellow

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
	ConnectionName      string
	RemoteAddress       string
	CACertBase64Wrapped string
	WinAuthTransform    string
	WinCipherTransform  string
	WinEncryptionMethod string
	WinIntegrityCheck   string
	WinDHGroup          string
	WinPfsGroup         string
	DNSServers          []string
	DomainSuffixes      []string
}

// generateWindowsEAPProfile generates a polyglot .cmd file for Windows IKEv2
// VPN setup with EAP-MSCHAPv2 authentication. Unlike the cert-based profile,
// this only imports the CA certificate (to verify the server) and sets the
// authentication method to "EAP" instead of "MachineCertificate".
func GenerateWindowsEAPProfile(connectionName, remoteAddress, caCertBase64, ikeProposals, espProposals string, dnsServers, domainSuffixes []string) ([]byte, error) {
	if ikeProposals == "" {
		ikeProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}
	if espProposals == "" {
		espProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}

	// Parse IKE proposals for Windows (IKE phase uses EncryptionMethod + IntegrityCheckMethod + DHGroup)
	_, _, winEnc, winInt, winDH, _ := ParseProposalForWindows(ikeProposals)
	// Parse ESP proposals for Windows (ESP phase uses AuthTransform + CipherTransform + PfsGroup)
	winAuth, winCipher, _, _, _, winPfs := ParseProposalForWindows(espProposals)

	data := windowsEAPTemplateData{
		ConnectionName:      connectionName,
		RemoteAddress:       remoteAddress,
		CACertBase64Wrapped: WrapBase64(caCertBase64, 76),
		WinAuthTransform:    winAuth,
		WinCipherTransform:  winCipher,
		WinEncryptionMethod: winEnc,
		WinIntegrityCheck:   winInt,
		WinDHGroup:          winDH,
		WinPfsGroup:         winPfs,
		DNSServers:          dnsServers,
		DomainSuffixes:      domainSuffixes,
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
