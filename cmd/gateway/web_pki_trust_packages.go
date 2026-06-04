package main

import (
	"bytes"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"strings"
	"text/template"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/gateway/services"
)

// ============================================================================
// WEB PKI TRUST PACKAGES - Platform-specific CA Trust Installers
// ============================================================================
//
// Generates downloadable files that install the Privycs Web CA root certificate
// into the OS trust store. These are INDEPENDENT of VPN protocol configs.
//
// Supported platforms:
//   - iOS/macOS: .mobileconfig (Apple Configuration Profile)
//   - Windows:   .cmd (batch script with PowerShell one-liners, double-click to run)
//   - Linux:     .sh (Bash script with distro detection)
//   - Android:   .crt (DER-encoded, manual install)

// trustPackageData holds template data for all trust package formats
type trustPackageData struct {
	CACertBase64         string // DER base64 for iOS/Windows
	CACertPEM            string // PEM for Linux
	CACommonName         string
	DomainSuffixes       []string
	SuffixesJoined       string // space-separated for Linux
	SuffixesQuoted       string // PowerShell array format (double quotes)
	SuffixesSingleQuoted string // PowerShell array in single quotes (for cmd.exe context)
	ProfileUUID          string
	CAUUID               string
	Fingerprint          string
}

func buildTrustPackageData(ca *WebCA, suffixes []string) trustPackageData {
	// Convert PEM to DER base64
	block, _ := pem.Decode([]byte(ca.CACertPEM))
	var derBase64 string
	if block != nil {
		derBase64 = base64.StdEncoding.EncodeToString(block.Bytes)
	}

	// PowerShell array: @("branchsite.vpn", "homesite.vpn")
	quoted := make([]string, len(suffixes))
	singleQuoted := make([]string, len(suffixes))
	for i, s := range suffixes {
		quoted[i] = fmt.Sprintf(`"%s"`, s)
		singleQuoted[i] = fmt.Sprintf(`'%s'`, s)
	}

	return trustPackageData{
		CACertBase64:         derBase64,
		CACertPEM:            ca.CACertPEM,
		CACommonName:         ca.CommonName,
		DomainSuffixes:       suffixes,
		SuffixesJoined:       strings.Join(suffixes, " "),
		SuffixesQuoted:       strings.Join(quoted, ", "),
		SuffixesSingleQuoted: strings.Join(singleQuoted, ", "),
		ProfileUUID:          uuid.NewSHA1(services.PrivycsUUIDNamespace, []byte("web-ca-trust-profile")).String(),
		CAUUID:               uuid.NewSHA1(services.PrivycsUUIDNamespace, []byte("web-ca-trust-cert")).String(),
		Fingerprint:          ca.FingerprintSHA256,
	}
}

// ============================================================================
// iOS / macOS .mobileconfig
// ============================================================================

const iosTrustTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>PayloadContent</key>
	<array>
		<dict>
			<key>PayloadType</key>
			<string>com.apple.security.root</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
			<key>PayloadIdentifier</key>
			<string>com.privycs.web-ca.{{.CAUUID}}</string>
			<key>PayloadUUID</key>
			<string>{{.CAUUID}}</string>
			<key>PayloadDisplayName</key>
			<string>{{.CACommonName}}</string>
			<key>PayloadDescription</key>
			<string>Installs the Privycs Web CA for trusted HTTPS access to internal domains{{range .DomainSuffixes}} (*.{{.}}){{end}}</string>
			<key>PayloadContent</key>
			<data>{{.CACertBase64}}</data>
		</dict>
	</array>
	<key>PayloadDisplayName</key>
	<string>Privycs DNS Trust</string>
	<key>PayloadDescription</key>
	<string>Enables trusted HTTPS for internal Privycs domains ({{range $i, $s := .DomainSuffixes}}{{if $i}}, {{end}}*.{{$s}}{{end}}).

IMPORTANT: After installing this profile, you must manually enable certificate trust:
Settings → General → About → Certificate Trust Settings → Enable "{{.CACommonName}}"

Without this step, HTTPS connections to internal domains will show certificate warnings.</string>
	<key>PayloadIdentifier</key>
	<string>com.privycs.dns-trust.{{.ProfileUUID}}</string>
	<key>PayloadUUID</key>
	<string>{{.ProfileUUID}}</string>
	<key>PayloadType</key>
	<string>Configuration</string>
	<key>PayloadVersion</key>
	<integer>1</integer>
	<key>PayloadOrganization</key>
	<string>Privycs</string>
	<key>PayloadRemovalDisallowed</key>
	<false/>
</dict>
</plist>`

// GenerateIOSTrustPackage creates a signed .mobileconfig with the Web CA root cert.
func GenerateIOSTrustPackage(ca *WebCA, suffixes []string) ([]byte, error) {
	data := buildTrustPackageData(ca, suffixes)
	tmpl, err := template.New("ios-trust").Parse(iosTrustTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse iOS trust template: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute iOS trust template: %w", err)
	}
	// Sign with Let's Encrypt cert if available
	return signMobileConfig(buf.Bytes()), nil
}

// ============================================================================
// Windows .cmd (pure batch with PowerShell one-liners)
// ============================================================================

const windowsTrustTemplate = `@echo off
title Privycs DNS Trust Setup
echo.
echo =========================================================================
echo  Privycs DNS Trust - Certificate Authority Installation
echo =========================================================================
echo  This will install the Privycs Web CA certificate and configure
echo  DNS suffixes for trusted HTTPS access to internal domains:
{{- range .DomainSuffixes}}
echo    *.{{.}}
{{- end}}
echo =========================================================================
echo.

:: Check for administrator privileges
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo Requesting administrator privileges...
    powershell -Command "Start-Process cmd.exe -ArgumentList '/c \"\"%~f0\"\"' -Verb RunAs"
    exit /b
)

echo [1/2] Installing Privycs Web CA certificate...
powershell -ExecutionPolicy Bypass -Command "$b='{{.CACertBase64}}';$f=Join-Path $env:TEMP 'privycs-web-ca.cer';[IO.File]::WriteAllBytes($f,[Convert]::FromBase64String($b));try{$c=Import-Certificate -FilePath $f -CertStoreLocation Cert:\LocalMachine\Root;Write-Host('  Installed: '+$c.Subject) -ForegroundColor Green;Write-Host('  Thumbprint: '+$c.Thumbprint) -ForegroundColor Gray}catch{Write-Host('  ERROR: '+$_) -ForegroundColor Red};Remove-Item $f -EA 0"

echo.
echo [2/2] Configuring DNS suffix search list...
powershell -Command "try{Set-DnsClientGlobalSetting -SuffixSearchList @({{.SuffixesSingleQuoted}}) -EA Stop;Write-Host '  DNS suffixes configured' -ForegroundColor Green}catch{Write-Host('  WARNING: '+$_) -ForegroundColor Yellow}"

echo.
echo ==========================================================================
echo  Privycs DNS Trust installation complete!
echo.
echo  You can now access these domains with trusted HTTPS:
{{- range .DomainSuffixes}}
echo    https://*.{{.}}
{{- end}}
echo.
echo ==========================================================================
echo.
pause
`

// GenerateWindowsTrustPackage creates a .cmd batch installer with PowerShell one-liners.
// Output uses CRLF line endings which Windows cmd.exe requires to parse batch commands.
func GenerateWindowsTrustPackage(ca *WebCA, suffixes []string) ([]byte, error) {
	data := buildTrustPackageData(ca, suffixes)
	tmpl, err := template.New("win-trust").Parse(windowsTrustTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Windows trust template: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute Windows trust template: %w", err)
	}
	// Convert LF to CRLF — cmd.exe requires CRLF to parse batch commands
	content := strings.ReplaceAll(buf.String(), "\r\n", "\n") // normalize first
	content = strings.ReplaceAll(content, "\n", "\r\n")
	return []byte(content), nil
}

// ============================================================================
// Linux .sh
// ============================================================================

const linuxTrustTemplate = `#!/bin/bash
# =========================================================================
# Privycs DNS Trust - Certificate Authority Installation
# =========================================================================
# Run this script to install the Privycs Web CA certificate.
# This enables trusted HTTPS access to internal domains:
{{- range .DomainSuffixes}}
#   *.{{.}}
{{- end}}
# =========================================================================

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

echo ""
echo -e "${CYAN}Privycs DNS Trust Setup${NC}"
echo -e "${CYAN}========================${NC}"
echo ""

# Check root
if [ "$EUID" -ne 0 ]; then
    echo -e "${YELLOW}Requesting root privileges...${NC}"
    exec sudo "$0" "$@"
fi

# Step 1: Write CA certificate
echo -e "${YELLOW}[1/3] Installing Privycs Web CA certificate...${NC}"

CA_CERT_PEM=$(cat << 'CERT_EOF'
{{.CACertPEM}}CERT_EOF
)

# Detect distro and install accordingly
if [ -d /usr/local/share/ca-certificates ]; then
    # Debian/Ubuntu
    echo "$CA_CERT_PEM" > /usr/local/share/ca-certificates/privycs-web-ca.crt
    update-ca-certificates
    echo -e "  ${GREEN}CA certificate installed (Debian/Ubuntu)${NC}"
elif command -v trust &> /dev/null; then
    # Fedora/RHEL/SUSE
    echo "$CA_CERT_PEM" > /etc/pki/ca-trust/source/anchors/privycs-web-ca.pem
    update-ca-trust
    echo -e "  ${GREEN}CA certificate installed (Fedora/RHEL)${NC}"
elif [ -d /etc/ca-certificates/trust-source/anchors ]; then
    # Arch Linux
    echo "$CA_CERT_PEM" > /etc/ca-certificates/trust-source/anchors/privycs-web-ca.crt
    update-ca-trust
    echo -e "  ${GREEN}CA certificate installed (Arch)${NC}"
else
    echo "$CA_CERT_PEM" > /tmp/privycs-web-ca.crt
    echo -e "  ${RED}Unknown distro. CA cert written to /tmp/privycs-web-ca.crt${NC}"
    echo -e "  ${RED}Please install it manually into your system trust store.${NC}"
fi

# Step 2: Firefox NSS database (Firefox uses its own trust store)
echo ""
echo -e "${YELLOW}[2/3] Installing CA for Firefox (NSS database)...${NC}"

if command -v certutil &> /dev/null; then
    CERT_FILE=$(mktemp /tmp/privycs-web-ca-XXXX.pem)
    echo "$CA_CERT_PEM" > "$CERT_FILE"

    # Find all Firefox/Chromium NSS databases
    INSTALLED=0
    for nssdb in $(find /home -maxdepth 4 -name "cert9.db" 2>/dev/null | xargs -I{} dirname {}); do
        certutil -d sql:"$nssdb" -A -t "C,," -n "Privycs Web CA" -i "$CERT_FILE" 2>/dev/null && INSTALLED=$((INSTALLED+1))
    done
    # Also check system-wide NSS db
    if [ -d /etc/pki/nssdb ]; then
        certutil -d sql:/etc/pki/nssdb -A -t "C,," -n "Privycs Web CA" -i "$CERT_FILE" 2>/dev/null && INSTALLED=$((INSTALLED+1))
    fi

    rm -f "$CERT_FILE"
    echo -e "  ${GREEN}CA installed in $INSTALLED NSS database(s)${NC}"
else
    echo -e "  ${YELLOW}certutil not found (install libnss3-tools). Firefox users must import CA manually.${NC}"
fi

# Step 3: DNS Search Domains (systemd-resolved)
echo ""
echo -e "${YELLOW}[3/3] Configuring DNS search domains...${NC}"

SUFFIXES="{{.SuffixesJoined}}"

if systemctl is-active --quiet systemd-resolved 2>/dev/null; then
    mkdir -p /etc/systemd/resolved.conf.d
    cat > /etc/systemd/resolved.conf.d/privycs-dns-trust.conf << DNS_EOF
[Resolve]
Domains=$SUFFIXES
DNS_EOF
    systemctl restart systemd-resolved
    echo -e "  ${GREEN}DNS search domains configured: $SUFFIXES${NC}"
elif [ -f /etc/resolv.conf ]; then
    # Fallback: append to resolv.conf search line
    if grep -q "^search" /etc/resolv.conf; then
        CURRENT=$(grep "^search" /etc/resolv.conf | sed 's/^search //')
        sed -i "s/^search .*/search $CURRENT $SUFFIXES/" /etc/resolv.conf
    else
        echo "search $SUFFIXES" >> /etc/resolv.conf
    fi
    echo -e "  ${GREEN}DNS search domains added to /etc/resolv.conf${NC}"
else
    echo -e "  ${YELLOW}Could not configure DNS search domains automatically.${NC}"
fi

echo ""
echo -e "${CYAN}==========================================================================${NC}"
echo -e "${GREEN}Privycs DNS Trust installation complete!${NC}"
echo ""
echo -e "You can now access these domains with trusted HTTPS:"
{{- range .DomainSuffixes}}
echo -e "  ${CYAN}https://*.{{.}}${NC}"
{{- end}}
echo ""
echo -e "${CYAN}==========================================================================${NC}"
echo ""
`

// GenerateLinuxTrustPackage creates a .sh installer script.
func GenerateLinuxTrustPackage(ca *WebCA, suffixes []string) ([]byte, error) {
	data := buildTrustPackageData(ca, suffixes)
	tmpl, err := template.New("linux-trust").Parse(linuxTrustTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Linux trust template: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute Linux trust template: %w", err)
	}
	return buf.Bytes(), nil
}

// ============================================================================
// Android .crt (DER-encoded)
// ============================================================================

// GenerateAndroidTrustPackage returns the CA certificate in DER format.
// Android can install .crt files via Settings > Security > Install a certificate.
func GenerateAndroidTrustPackage(ca *WebCA) ([]byte, error) {
	block, _ := pem.Decode([]byte(ca.CACertPEM))
	if block == nil {
		return nil, fmt.Errorf("failed to decode CA PEM")
	}
	return block.Bytes, nil
}
