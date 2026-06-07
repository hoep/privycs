package services

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
)

// Windows (cert-based) IKEv2 polyglot .cmd/PowerShell profile generation,
// extracted from cmd/gateway's ipsec_mobile_profiles.go. Pure template rendering
// from MobileProfileParams; deterministic. The strongSwan deploy stays.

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
# Step 0: Ensure we run in the target USER's context, not SYSTEM.
# ---------------------------------------------------------------------------
# When the privileged helper runs this script it runs as SYSTEM. A per-user
# Add-VpnConnection (required -- AllUserConnection breaks machine-cert auth,
# error 13806) would then land in SYSTEM's profile, invisible to the real user.
# Fix: when running as SYSTEM with a known target user, re-launch this SAME
# script as that interactive user (elevated) via a one-shot scheduled task, so
# every step -- including the per-user VPN connection -- happens in the user's
# profile. The target user must be a local admin (same requirement as the
# manual double-click path, which self-elevates via RunAs). The re-launched run
# is NOT SYSTEM, so it skips this block (no recursion). Manual runs are not
# SYSTEM either, so they fall straight through unchanged.
$isSystem = [System.Security.Principal.WindowsIdentity]::GetCurrent().IsSystem
$targetUser = $env:PRIVYCS_TARGET_USER
if (-not $targetUser -and $isSystem) {
    try { $targetUser = (Get-CimInstance Win32_ComputerSystem -ErrorAction Stop).UserName } catch {}
}
if ($isSystem -and $targetUser) {
    Write-Host "Running as SYSTEM -- re-launching setup as user '$targetUser'..." -ForegroundColor Yellow
    $relaunch = Join-Path $env:ProgramData ('privycs-vpn-setup-' + [guid]::NewGuid().ToString('N') + '.ps1')
    Copy-Item -Path $PSCommandPath -Destination $relaunch -Force
    $taskName = 'PrivycsVpnSetup_' + ($VPNName -replace '[^A-Za-z0-9_]', '_')
    $action = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument ('-ExecutionPolicy Bypass -NoProfile -WindowStyle Hidden -File "' + $relaunch + '"')
    $principal = New-ScheduledTaskPrincipal -UserId $targetUser -LogonType Interactive -RunLevel Highest
    $rc = -1
    try {
        Register-ScheduledTask -TaskName $taskName -Action $action -Principal $principal -Force -ErrorAction Stop | Out-Null
        Start-ScheduledTask -TaskName $taskName
        Start-Sleep -Seconds 1
        $deadline = (Get-Date).AddSeconds(120)
        while (((Get-ScheduledTask -TaskName $taskName).State -eq 'Running') -and ((Get-Date) -lt $deadline)) {
            Start-Sleep -Milliseconds 500
        }
        $rc = (Get-ScheduledTaskInfo -TaskName $taskName).LastTaskResult
        Write-Host "User-context setup finished (exit code $rc)" -ForegroundColor $(if ($rc -eq 0) { 'Green' } else { 'Yellow' })
    } catch {
        Write-Host "Could not run setup as user '$targetUser': $_" -ForegroundColor Red
        Write-Host "Falling back to SYSTEM-context setup (VPN may not be visible to the user)." -ForegroundColor Yellow
    } finally {
        Unregister-ScheduledTask -TaskName $taskName -Confirm:$false -ErrorAction SilentlyContinue
        Remove-Item $relaunch -Force -ErrorAction SilentlyContinue
    }
    if ($rc -eq 0) { exit 0 }
    # Relaunch failed -- fall through to a best-effort SYSTEM-context install.
    Write-Host ""
}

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

{{if .BypassNetworks}}# Split tunnel: bypass networks go via local gateway, everything else through VPN.
#
# IMPORTANT: Windows native IKEv2 does NOT auto-install routes from negotiated
# traffic selectors (unlike Linux/macOS/iOS). We must explicitly add each route
# using Add-VpnConnectionRoute. The server uses 0.0.0.0/0 as local_ts for Windows
# (full tunnel at IPsec level), and split-tunneling is handled here at the OS
# routing level. Traffic not matching any VPN route goes via the local gateway.
try {
    Add-VpnConnection ` + "`" + `
        -Name $VPNName ` + "`" + `
        -ServerAddress $serverFQDN ` + "`" + `
        -TunnelType "Ikev2" ` + "`" + `
        -AuthenticationMethod "MachineCertificate" ` + "`" + `
        -EncryptionLevel "Required" ` + "`" + `
        -ErrorAction Stop
} catch {
    Write-Host "  FAILED to create VPN connection: $_" -ForegroundColor Red
    exit 1
}

# Enable split tunneling (Set-VpnConnection uses -SplitTunneling as Boolean,
# unlike Add-VpnConnection where it is a SwitchParameter).
Set-VpnConnection -Name $VPNName -SplitTunneling $true -ErrorAction SilentlyContinue

# Disable class-based default route. When the VPN adapter gets a 10.x.x.x IP,
# Windows auto-adds a classful 10.0.0.0/8 route that captures ALL 10.x traffic
# including bypass networks. We must set DisableClassBasedDefaultRoute=1 in the
# RAS phonebook to prevent this. Only our explicit Add-VpnConnectionRoute entries
# should determine what goes through the VPN.
# Also set DNS servers and interface metric directly in the phonebook so that:
#   - VPN DNS servers are used when connected (IpDnsAddress/IpDns2Address)
#   - VPN adapter gets lowest metric = highest DNS priority (IpInterfaceMetric=1)
# This ensures VPN DNS overrides the physical adapter's DNS (e.g., AD controller).
$pbkPath = "$env:APPDATA\Microsoft\Network\Connections\Pbk\rasphone.pbk"
if (Test-Path $pbkPath) {
    $lines = Get-Content $pbkPath
    $inSection = $false
    $output = @()
    # Settings to inject into the VPN's phonebook section
    $pbkSettings = @{
        "DisableClassBasedDefaultRoute" = "1"
        "IpInterfaceMetric" = "1"
{{if .DNSServers}}{{$first := index .DNSServers 0}}        "IpDnsAddress" = "{{$first}}"
{{if gt (len .DNSServers) 1}}{{$second := index .DNSServers 1}}        "IpDns2Address" = "{{$second}}"
{{end}}{{end}}    }
    $injected = @{}
    foreach ($line in $lines) {
        if ($line -match "^\[") {
            # Leaving a section - inject any missing settings
            if ($inSection) {
                foreach ($key in $pbkSettings.Keys) {
                    if (-not $injected.ContainsKey($key)) {
                        $output += "$key=$($pbkSettings[$key])"
                    }
                }
            }
            $inSection = ($line -eq "[$VPNName]")
            $injected = @{}
        }
        if ($inSection) {
            foreach ($key in $pbkSettings.Keys) {
                if ($line -match "^$key=") {
                    $line = "$key=$($pbkSettings[$key])"
                    $injected[$key] = $true
                }
            }
        }
        $output += $line
    }
    # Handle case where VPN section is the last section in the file
    if ($inSection) {
        foreach ($key in $pbkSettings.Keys) {
            if (-not $injected.ContainsKey($key)) {
                $output += "$key=$($pbkSettings[$key])"
            }
        }
    }
    $output | Set-Content $pbkPath
    Write-Host "  Phonebook: DisableClassBasedDefaultRoute=1, IpInterfaceMetric=1" -ForegroundColor Green
{{if .DNSServers}}    Write-Host "  Phonebook: DNS={{index .DNSServers 0}}{{if gt (len .DNSServers) 1}}, {{index .DNSServers 1}}{{end}}" -ForegroundColor Green
{{end}}}

# Verify VPN connection was created before adding routes
$vpnCreated = Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue
if (-not $vpnCreated) {
    Write-Host "  CRITICAL: VPN connection was not created! Cannot add routes." -ForegroundColor Red
    exit 1
}

# Add complement CIDR routes (0.0.0.0/0 minus bypass networks).
# These routes tell Windows which traffic to send through the VPN adapter.
# Bypass network traffic has no VPN route and goes via the local gateway.
Write-Host "Adding split-tunnel routes..." -ForegroundColor Gray
$routeCount = 0
$routeErrors = 0
{{range .TunnelRoutes}}try { Add-VpnConnectionRoute -ConnectionName $VPNName -DestinationPrefix "{{.}}" -ErrorAction Stop; $routeCount++ } catch { $routeErrors++ }
{{end}}# IPv6 split-tunnel routes (2000::/3 minus IPv6 excluded networks).
# Windows rejects ::/0 but accepts 2000::/3. Excluded IPv6 networks are
# carved out so they are NOT sent through the VPN (the client reaches them
# via its own path, e.g. site2site) -- mirrors the IPv4 complement above.
{{range .TunnelRoutesV6}}try { Add-VpnConnectionRoute -ConnectionName $VPNName -DestinationPrefix "{{.}}" -ErrorAction Stop; $routeCount++ } catch { $routeErrors++ }
{{end}}{{if .DNSHostRoutes}}# Force VPN routing for DNS server IPs with host routes.
# DNS servers may sit inside an excluded network (e.g. 10.100.10.150 in
# excluded 10.100.10.0/24). A host route (/32 IPv4, /128 IPv6) has higher
# priority than the wider exclusion, ensuring DNS always goes through VPN.
{{range .DNSHostRoutes}}try { Add-VpnConnectionRoute -ConnectionName $VPNName -DestinationPrefix "{{.}}" -ErrorAction Stop; $routeCount++; Write-Host "  DNS host route: {{.}} (forced through VPN)" -ForegroundColor Green } catch { $routeErrors++ }
{{end}}{{end}}Write-Host "  $routeCount routes added$(if ($routeErrors -gt 0) { " ($routeErrors errors)" })" -ForegroundColor $(if ($routeErrors -eq 0) { "Green" } else { "Yellow" })

{{else}}# Full tunnel: all traffic through VPN (no bypass networks configured).
try {
    Add-VpnConnection ` + "`" + `
        -Name $VPNName ` + "`" + `
        -ServerAddress $serverFQDN ` + "`" + `
        -TunnelType "Ikev2" ` + "`" + `
        -AuthenticationMethod "MachineCertificate" ` + "`" + `
        -EncryptionLevel "Required" ` + "`" + `
        -ErrorAction Stop
} catch {
    Write-Host "  FAILED to create VPN connection: $_" -ForegroundColor Red
    exit 1
}
{{end}}

# Configure DNS suffix on VPN connection so Windows routes internal domain
# queries to VPN DNS servers. Without this, Windows uses the physical adapter's
# DNS for all queries, completely bypassing VPN DNS.
{{if .DomainSuffixes}}$dnsSuffix = "{{index .DomainSuffixes 0}}"
Set-VpnConnection -Name $VPNName -DnsSuffix $dnsSuffix -ErrorAction SilentlyContinue
Write-Host "  DNS suffix: $dnsSuffix" -ForegroundColor Green
{{end}}
# Configure DNS servers for the VPN adapter via NRPT (Name Resolution Policy Table).
# NRPT rules tell Windows to send queries for specific domains to VPN DNS servers
# instead of the physical adapter's DNS. This is critical for split-DNS: internal
# domains (e.g., *.privycs.internal) go to VPN DNS, everything else stays local.
{{if .DNSServers}}Write-Host "Configuring DNS servers..." -ForegroundColor Gray
$dnsServers = @({{range $i, $dns := .DNSServers}}{{if $i}},{{end}}"{{$dns}}"{{end}})
{{if .DomainSuffixes}}# Create per-domain NRPT rules for each internal domain suffix.
# This ensures Windows resolves *.privycs.internal etc. via VPN DNS.
$nrptBase = "HKLM:\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig"
{{range $i, $suffix := .DomainSuffixes}}$nrptPath = "$nrptBase\Privycs-$VPNName-{{$i}}"
if (-not (Test-Path $nrptPath)) { New-Item -Path $nrptPath -Force | Out-Null }
Set-ItemProperty -Path $nrptPath -Name "Name" -Value @(".{{$suffix}}") -Type MultiString -Force
Set-ItemProperty -Path $nrptPath -Name "GenericDNSServers" -Value ($dnsServers -join ";") -Type String -Force
Set-ItemProperty -Path $nrptPath -Name "ConfigOptions" -Value 0x8 -Type DWord -Force
Write-Host "  NRPT rule: *.{{$suffix}} -> $($dnsServers -join ', ')" -ForegroundColor Green
{{end}}{{else}}# No domain suffixes configured - set catch-all NRPT rule for VPN DNS
$nrptPath = "HKLM:\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig\Privycs-$VPNName"
if (-not (Test-Path $nrptPath)) { New-Item -Path $nrptPath -Force | Out-Null }
Set-ItemProperty -Path $nrptPath -Name "GenericDNSServers" -Value ($dnsServers -join ";") -Type String -Force
Set-ItemProperty -Path $nrptPath -Name "ConfigOptions" -Value 0x8 -Type DWord -Force
Write-Host "  DNS servers: $($dnsServers -join ', ')" -ForegroundColor Green
{{end}}{{end}}

$vpnCheck = Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue
if ($vpnCheck) {
    Write-Host "  VPN: $VPNName" -ForegroundColor Green
    Write-Host "  SplitTunneling: $($vpnCheck.SplitTunneling)" -ForegroundColor $(if ($vpnCheck.SplitTunneling) { "Green" } else { "Gray" })
    Write-Host "  ServerAddress:  $($vpnCheck.ServerAddress)" -ForegroundColor Gray
    Write-Host "  TunnelType:     $($vpnCheck.TunnelType)" -ForegroundColor Gray
    Write-Host "  AuthMethod:     $($vpnCheck.AuthenticationMethod)" -ForegroundColor Gray
    $routeList = $vpnCheck.Routes
    if ($routeList) { Write-Host "  Routes:         $($routeList.Count) configured" -ForegroundColor Gray }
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
{{if .TunnelRoutes}}Write-Host "Mode:        Split tunnel ({{len .TunnelRoutes}} routes through VPN, bypass via local gateway)"{{else}}Write-Host "Mode:        Full tunnel (IPv4 + IPv6, no leakage)"{{end}}
Write-Host ""
Write-Host "To connect:"
Write-Host "  rasphone -d '$VPNName'"
Write-Host "  Or: Settings > Network & Internet > VPN > $VPNName > Connect"
Write-Host ""
Write-Host "To verify (while connected):" -ForegroundColor Yellow
{{if .TunnelRoutes}}Write-Host "  route print          (VPN routes should show complement CIDRs)"
Write-Host "  curl ipinfo.io       (should show VPN exit IP, NOT your ISP)"{{else}}Write-Host "  route print 0.0.0.0   (should show VPN adapter as default route)"
Write-Host "  curl ipinfo.io        (should show VPN exit IP, NOT your ISP)"{{end}}
Write-Host ""
{{if .BypassNetworks}}Write-Host "Bypass networks (routed via local gateway, NOT through VPN):" -ForegroundColor Yellow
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
	TunnelRoutes        []string // IPv4 AllowedIPs complement for split-tunnel (empty = full tunnel)
	TunnelRoutesV6      []string // IPv6 complement (2000::/3 minus IPv6 excluded networks)
	DNSHostRoutes       []string // DNS server host routes forced through VPN (/32 IPv4, /128 IPv6)
}

// generateWindowsPowerShellProfile generates a polyglot .cmd file that works as
// both a batch script and PowerShell script. The batch section auto-elevates as
// Administrator and re-launches the file as PowerShell with -ExecutionPolicy Bypass.
// The user just double-clicks the file -- no manual steps required.
func GenerateWindowsPowerShellProfile(params MobileProfileParams) ([]byte, error) {
	// Compute split-tunnel routes for Windows VPN connection.
	// Priority: bypass networks (complement CIDRs) > server networks (exact routes) > full tunnel.
	var tunnelRoutes []string
	if len(params.BypassNetworks) > 0 {
		tunnelRoutes = ComputeIPv4ComplementCIDRs(params.BypassNetworks)
	} else if len(params.ServerNetworks) > 0 {
		tunnelRoutes = params.ServerNetworks
	}

	// IPv6 split-tunnel: mirror the IPv4 complement logic. Windows rejects
	// ::/0 but accepts 2000::/3 (global unicast). Carve the IPv6 excluded
	// networks OUT of 2000::/3 so they are NOT routed through the VPN (the
	// client reaches them via its own path, e.g. site2site). When no IPv6
	// excluded networks are configured, keep the full 2000::/3 route
	// (previous behaviour = full IPv6 tunnel).
	tunnelRoutesV6 := []string{"2000::/3"}
	var ipv6Excludes []string
	for _, n := range params.BypassNetworks {
		if t := strings.TrimSpace(n); t != "" && strings.Contains(t, ":") {
			ipv6Excludes = append(ipv6Excludes, t)
		}
	}
	if len(ipv6Excludes) > 0 {
		tunnelRoutesV6 = SubtractMultipleCIDRs("2000::/3", ipv6Excludes)
	}

	// DNS servers must always traverse the VPN even when they sit inside an
	// excluded network (name resolution via the VPN DNS). A host route wins
	// over the wider complement entry: /32 for IPv4, /128 for IPv6.
	var dnsHostRoutes []string
	for _, d := range params.DNSServers {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		if strings.Contains(d, ":") {
			dnsHostRoutes = append(dnsHostRoutes, d+"/128")
		} else {
			dnsHostRoutes = append(dnsHostRoutes, d+"/32")
		}
	}

	data := windowsTemplateData{
		MobileProfileParams: params,
		CACertBase64Wrapped: WrapBase64(params.CACertBase64, 76),
		PKCS12Base64Wrapped: WrapBase64(params.PKCS12Base64, 76),
		TunnelRoutes:        tunnelRoutes,
		TunnelRoutesV6:      tunnelRoutesV6,
		DNSHostRoutes:       dnsHostRoutes,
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
