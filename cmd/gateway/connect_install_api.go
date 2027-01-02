package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleConnectInstallScript serves the one-liner install script
// GET /install-connect.sh (NO AUTH)
func (g *Gateway) HandleConnectInstallScript(w http.ResponseWriter, r *http.Request) {
	// Determine the gateway URL from the request
	scheme := "https"
	if r.TLS == nil {
		if fwdProto := r.Header.Get("X-Forwarded-Proto"); fwdProto != "" {
			scheme = fwdProto
		}
	}
	gatewayURL := fmt.Sprintf("%s://%s", scheme, r.Host)

	script := generateConnectInstallScript(gatewayURL)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "inline; filename=install-connect.sh")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(script))
}

// HandleConnectVersionCheck returns version and SHA-256 checksum for the connect binary.
// GET /api/v1/connect/version-check?os=linux&arch=amd64&client_version=0.7.6.149 (NO AUTH)
func (g *Gateway) HandleConnectVersionCheck(w http.ResponseWriter, r *http.Request) {
	clientVersion := r.URL.Query().Get("client_version")
	targetOS := r.URL.Query().Get("os")
	targetArch := r.URL.Query().Get("arch")
	if targetOS == "" {
		targetOS = "linux"
	}
	if targetArch == "" {
		targetArch = "amd64"
	}

	// Build filename and compute checksum
	filename := fmt.Sprintf("privycs-connect-%s-%s", targetOS, targetArch)
	if targetOS == "windows" {
		filename += ".exe"
	}

	releasesDir := g.getConnectReleasesDir()
	binaryPath := filepath.Join(releasesDir, filename)

	var checksum string
	var fileSize int64
	// #nosec G304 -- gateway-internal file path, not unsanitized external input
	if data, err := os.ReadFile(binaryPath); err == nil {
		h := sha256.Sum256(data)
		checksum = "sha256:" + hex.EncodeToString(h[:])
		fileSize = int64(len(data))
	}

	// Gateway version = connect version (same release cycle)
	gatewayVersion := version.Version
	updateAvailable := clientVersion != gatewayVersion

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"update_available": updateAvailable,
		"gateway_version":  gatewayVersion,
		"client_version":   clientVersion,
		"checksum":         checksum,
		"file_size":        fileSize,
		"download_url":     fmt.Sprintf("/api/v1/connect/download/%s/%s", targetOS, targetArch),
	})
}

// HandleConnectBinaryDownload serves the privycs-connect binary for a given OS/arch
// GET /api/v1/connect/download/{os}/{arch} (NO AUTH)
func (g *Gateway) HandleConnectBinaryDownload(w http.ResponseWriter, r *http.Request) {
	g.serveConnectBinary(w, r, g.getConnectReleasesDir())
}

// serveConnectBinary validates the OS/arch pair and serves the matching binary
// from releasesDir.
func (g *Gateway) serveConnectBinary(w http.ResponseWriter, r *http.Request, releasesDir string) {
	vars := mux.Vars(r)
	targetOS := strings.ToLower(vars["os"])
	targetArch := strings.ToLower(vars["arch"])

	// Validate OS/arch. Every pair is served only where its binary is present
	// in releasesDir (the local release build, or install.sh/update.sh from
	// the GitHub release); a missing one answers 404 below.
	validCombos := map[string][]string{
		"linux":   {"amd64", "arm64", "arm"}, // arm = 32-bit (armv6/armv7), e.g. 32-bit Raspberry Pi OS
		"darwin":  {"amd64", "arm64"},
		"windows": {"amd64", "arm64"},
	}

	arches, ok := validCombos[targetOS]
	if !ok {
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf("Unsupported OS: %s. Supported: linux, darwin, windows", targetOS), nil)
		return
	}

	validArch := false
	for _, a := range arches {
		if a == targetArch {
			validArch = true
			break
		}
	}
	if !validArch {
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf("Unsupported arch: %s for %s. Supported: %s", targetArch, targetOS, strings.Join(arches, ", ")), nil)
		return
	}

	// Build filename
	filename := fmt.Sprintf("privycs-connect-%s-%s", targetOS, targetArch)
	if targetOS == "windows" {
		filename += ".exe"
	}

	// Look for binary in releases directory
	binaryPath := filepath.Join(releasesDir, filename)

	// #nosec G304 -- gateway-internal file path, not unsanitized external input
	data, err := os.ReadFile(binaryPath)
	if err != nil {
		logger.Error("Binary not found: %s (%v)", binaryPath, err)
		respondWithError(w, http.StatusNotFound, fmt.Sprintf("Binary not available for %s/%s", targetOS, targetArch), nil)
		return
	}

	downloadName := "privycs-connect"
	if targetOS == "windows" {
		downloadName = "privycs-connect.exe"
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", downloadName))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// getConnectReleasesDir returns the path to the connect binary releases directory
func (g *Gateway) getConnectReleasesDir() string {
	// Check relative to the gateway binary
	execPath, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(execPath)
		releasesDir := filepath.Join(dir, "connect-releases")
		if info, err := os.Stat(releasesDir); err == nil && info.IsDir() {
			return releasesDir
		}
	}

	// Fallback: check common paths (derived install root first, then conventions)
	paths := []string{
		filepath.Join(privycsBasePath(), "bin", "connect-releases"),
		"/opt/privycs/bin/connect-releases",
		"/usr/local/bin/connect-releases",
		"bin/connect-releases",
	}
	for _, p := range paths {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			return p
		}
	}

	return "bin/connect-releases"
}

// generateConnectInstallScript returns the shell script for one-liner privycs-connect installation
func generateConnectInstallScript(gatewayURL string) string {
	return fmt.Sprintf(`#!/bin/sh
# privycs-connect installer
# Usage:
#   curl -fsSL %s/install-connect.sh | sudo bash
#   curl -fsSL %s/install-connect.sh | sudo bash -s -- <enrollment-token>
#
# The gateway's TLS certificate is verified. For a self-signed one, skip that:
#   curl -fsSLk %s/install-connect.sh | sudo bash -s -- --insecure <enrollment-token>
#
set -e

GATEWAY_URL="%s"
INSTALL_DIR="/usr/local/bin"
BINARY_NAME="privycs-connect"

# Colors (if terminal supports it)
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

info()  { printf "${GREEN}[INFO]${NC}  %%s\n" "$1"; }
warn()  { printf "${YELLOW}[WARN]${NC}  %%s\n" "$1"; }
error() { printf "${RED}[ERROR]${NC} %%s\n" "$1"; exit 1; }

TOKEN=""
INSECURE=""   # empty = verify; the ${INSECURE:+...} below test for "not empty"
for arg in "$@"; do
    case "$arg" in
        --insecure|-k) INSECURE=1 ;;
        *) [ -n "$TOKEN" ] || TOKEN="$arg" ;;
    esac
done

# Check root
if [ "$(id -u)" -ne 0 ]; then
    error "This script must be run as root (use sudo)"
fi

# Detect OS
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$OS" in
    linux)  OS="linux" ;;
    darwin) OS="darwin" ;;
    *)      error "Unsupported operating system: $OS" ;;
esac

# Detect architecture
ARCH="$(uname -m)"
case "$ARCH" in
    x86_64|amd64) ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    armv7l|armv6l|armhf|arm) ARCH="arm" ;;
    *) error "Unsupported architecture: $ARCH" ;;
esac

info "Detected: $OS/$ARCH"

# sudo resets PATH to secure_path, which on macOS lacks Homebrew's prefix
# (/opt/homebrew on Apple Silicon): an installed wg was reported missing.
if [ "$OS" = "darwin" ]; then
    PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"
    export PATH
fi

# Check for WireGuard
if ! command -v wg >/dev/null 2>&1; then
    warn "WireGuard tools not found."
    case "$OS" in
        linux)
            if command -v apt-get >/dev/null 2>&1; then
                info "Installing wireguard-tools via apt..."
                apt-get update -qq && apt-get install -y -qq wireguard-tools
            elif command -v dnf >/dev/null 2>&1; then
                info "Installing wireguard-tools via dnf..."
                dnf install -y -q wireguard-tools
            elif command -v yum >/dev/null 2>&1; then
                info "Installing wireguard-tools via yum..."
                yum install -y -q wireguard-tools
            elif command -v pacman >/dev/null 2>&1; then
                info "Installing wireguard-tools via pacman..."
                pacman -S --noconfirm wireguard-tools
            else
                error "Cannot install wireguard-tools automatically. Install manually: https://www.wireguard.com/install/"
            fi
            ;;
        darwin)
            if command -v brew >/dev/null 2>&1; then
                # Homebrew refuses to run as root, so install as the user who
                # called sudo.
                if [ -n "${SUDO_USER:-}" ] && [ "$SUDO_USER" != "root" ]; then
                    info "Installing wireguard-tools via brew (as $SUDO_USER)..."
                    sudo -u "$SUDO_USER" brew install wireguard-tools
                else
                    error "Homebrew cannot run as root. Run 'brew install wireguard-tools' as your user, then re-run this installer"
                fi
            else
                error "Install wireguard-tools: brew install wireguard-tools"
            fi
            ;;
    esac
fi

# Check for resolvconf (needed by wg-quick for DNS)
if ! command -v resolvconf >/dev/null 2>&1; then
    warn "resolvconf not found (needed by wg-quick for DNS)."
    case "$OS" in
        linux)
            if command -v apt-get >/dev/null 2>&1; then
                info "Installing openresolv via apt..."
                apt-get install -y -qq openresolv 2>/dev/null || apt-get install -y -qq resolvconf 2>/dev/null || true
            elif command -v dnf >/dev/null 2>&1; then
                info "Installing systemd-resolved via dnf..."
                dnf install -y -q systemd-resolved 2>/dev/null || true
            elif command -v pacman >/dev/null 2>&1; then
                info "Installing openresolv via pacman..."
                pacman -S --noconfirm openresolv 2>/dev/null || true
            fi
            ;;
    esac
fi

# Download binary
DOWNLOAD_URL="${GATEWAY_URL}/api/v1/connect/download/${OS}/${ARCH}"
info "Downloading privycs-connect from ${GATEWAY_URL}..."

TMPFILE="$(mktemp)"
trap 'rm -f "$TMPFILE"' EXIT

# TLS_ERRORS: exit codes for a certificate that could not be verified.
if command -v curl >/dev/null 2>&1; then
    TLS_ERRORS="51 60 77"
    fetch() { curl -fsSL ${INSECURE:+--insecure} -o "$2" "$1" 2>/dev/null; }
elif command -v wget >/dev/null 2>&1; then
    TLS_ERRORS="5"
    fetch() { wget -q ${INSECURE:+--no-check-certificate} -O "$2" "$1" 2>/dev/null; }
else
    error "Neither curl nor wget found"
fi

# fetch_failed <exit code> <message>
fetch_failed() {
    case " $TLS_ERRORS " in
        *" $1 "*)
            warn "If this gateway uses a self-signed certificate, add it (or its CA) to the"
            warn "trusted certificates of this system, or skip the check:"
            warn "  curl -fsSLk ${GATEWAY_URL}/install-connect.sh | sudo bash -s -- --insecure <enrollment-token>"
            error "The TLS certificate of ${GATEWAY_URL} could not be verified. privycs-connect was not installed." ;;
    esac
    error "$2"
}

# The checksum the gateway reports for this binary
fetch "${GATEWAY_URL}/api/v1/connect/version-check?os=${OS}&arch=${ARCH}" "$TMPFILE" \
    || fetch_failed $? "Cannot read the checksum. Check that the gateway is reachable."
WANT_SHA256="$(sed -n 's/.*"checksum"[[:space:]]*:[[:space:]]*"sha256:\([0-9a-f]*\)".*/\1/p' "$TMPFILE")"
[ -n "$WANT_SHA256" ] || error "The gateway offers no privycs-connect binary for ${OS}/${ARCH}."

fetch "$DOWNLOAD_URL" "$TMPFILE" \
    || fetch_failed $? "Download failed. Check that the gateway is reachable."

if command -v sha256sum >/dev/null 2>&1; then
    GOT_SHA256="$(sha256sum "$TMPFILE" | cut -d' ' -f1)"
elif command -v shasum >/dev/null 2>&1; then
    GOT_SHA256="$(shasum -a 256 "$TMPFILE" | cut -d' ' -f1)"
else
    error "Neither sha256sum nor shasum found: cannot verify the download"
fi
if [ "$GOT_SHA256" != "$WANT_SHA256" ]; then
    error "The downloaded binary does not match the checksum from the gateway. Nothing was installed."
fi

# Install binary (/usr/local/bin does not exist on a fresh macOS)
mkdir -p "$INSTALL_DIR"
chmod +x "$TMPFILE"
mv "$TMPFILE" "${INSTALL_DIR}/${BINARY_NAME}"
trap - EXIT

info "Installed ${BINARY_NAME} to ${INSTALL_DIR}/${BINARY_NAME}"

# License terms. ELv2 requires that anyone who receives a copy of the software
# also receives the terms, and this installer is how most people receive it.
DOC_DIR="/usr/local/share/doc/privycs-connect"
mkdir -p "$DOC_DIR"
LEGAL_OK=1
for f in LICENSE NOTICE; do
    # A gateway whose nginx lacks the /LICENSE route answers 200 with the SPA's
    # index.html, which is non-empty and would pass a naive check. Require the
    # known first line so we never install an HTML page as the licence.
    case "$f" in
        LICENSE) want="Privycs" ;;
        *)       want="NOTICE" ;;
    esac
    if ! fetch "${GATEWAY_URL}/${f}" "${DOC_DIR}/${f}" \
       || [ ! -s "${DOC_DIR}/${f}" ] \
       || [ "$(head -1 "${DOC_DIR}/${f}")" != "$want" ]; then
        rm -f "${DOC_DIR}/${f}"
        LEGAL_OK=0
    fi
done
if [ "$LEGAL_OK" -eq 1 ]; then
    info "License terms installed to ${DOC_DIR}"
else
    warn "Could not fetch the license terms from the gateway. Privycs is licensed"
    warn "under the Elastic License 2.0 with a supplemental term; the text is at"
    warn "https://github.com/hoep/privycs/blob/main/LICENSE"
fi

# Verify
if ! "${INSTALL_DIR}/${BINARY_NAME}" version >/dev/null 2>&1; then
    error "Installation verification failed"
fi

VERSION=$("${INSTALL_DIR}/${BINARY_NAME}" version 2>&1 | head -1)
info "Installed: $VERSION"

# Create state directory
mkdir -p /etc/privycs/connect
chmod 700 /etc/privycs/connect

# If enrollment token was passed as argument, enroll immediately
if [ -n "$TOKEN" ]; then
    info "Enrolling with gateway..."
    # Under set -e a failing enroll used to end the script without a word;
    # the "$? -eq 0" check that followed could never see a failure.
    if ! "${INSTALL_DIR}/${BINARY_NAME}" ${INSECURE:+--insecure} enroll "$GATEWAY_URL" "$TOKEN"; then
        error "Enrollment failed. privycs-connect is installed; retry with: sudo privycs-connect ${INSECURE:+--insecure }enroll ${GATEWAY_URL} <token>"
    fi
    info "Enrollment successful!"

    # Install and enable systemd service for auto-start
    if command -v systemctl >/dev/null 2>&1; then
        info "Installing systemd service..."
        "${INSTALL_DIR}/${BINARY_NAME}" service install 2>/dev/null && \
        "${INSTALL_DIR}/${BINARY_NAME}" service enable 2>/dev/null && \
        info "Service installed and enabled (auto-start on boot)"
    fi

    info ""
    info "To connect:  sudo privycs-connect up"
    info "To check:    privycs-connect status"
    info "Auto-start:  sudo privycs-connect service enable"
else
    info ""
    info "Installation complete. To enroll this device:"
    info "  sudo privycs-connect ${INSECURE:+--insecure }enroll ${GATEWAY_URL} <token>"
    info ""
    info "Then connect:"
    info "  sudo privycs-connect up"
    info ""
    info "For auto-start on boot:"
    info "  sudo privycs-connect service install"
    info "  sudo privycs-connect service enable"
fi
`, gatewayURL, gatewayURL, gatewayURL, gatewayURL)
}
