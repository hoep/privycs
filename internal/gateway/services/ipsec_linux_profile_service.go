package services

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
)

// Linux strongSwan shell-installer profile generation, extracted from
// cmd/gateway's ipsec_mobile_profiles.go. Pure template rendering from a flat
// params DTO (the cmd/gateway adapter maps MobileProfileParams + the sanitized
// connection name onto it). The strongSwan deploy stays in cmd/gateway.

// LinuxProfileParams is the flat input for GenerateLinuxShellProfile.
// ConnectionSafe is the filesystem-safe connection name (the adapter computes it
// with cmd/gateway's sanitizeFilename).
type LinuxProfileParams struct {
	ConnectionName string
	ConnectionSafe string
	RemoteAddress  string
	RemoteID       string
	LocalID        string
	PKCS12Password string
	CACertBase64   string
	PKCS12Base64   string
	BypassNetworks []string
	ServerNetworks []string
	DNSServers     []string
	// PPKID and PPKSecret (hex) are the client's post-quantum pre-shared key
	// (RFC 8784), empty when the interface has none.
	PPKID     string
	PPKSecret string
}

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

# Embedded certificates (base64-encoded, line-wrapped for portability)
read -r -d '' CA_CERT_B64 << 'CA_EOF' || true
{{.CACertBase64Wrapped}}
CA_EOF
CA_CERT_B64="${CA_CERT_B64//$'\n'/}"

read -r -d '' PKCS12_B64 << 'P12_EOF' || true
{{.PKCS12Base64Wrapped}}
P12_EOF
PKCS12_B64="${PKCS12_B64//$'\n'/}"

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
# Step 2: Install strongSwan with ALL required packages
# =============================================================================
echo "[2/6] Setting up strongSwan..."

# Detect distribution
DISTRO="unknown"
if command -v apt-get &>/dev/null; then
    DISTRO="debian"
elif command -v dnf &>/dev/null; then
    DISTRO="fedora"
elif command -v yum &>/dev/null; then
    DISTRO="rhel"
elif command -v pacman &>/dev/null; then
    DISTRO="arch"
elif command -v zypper &>/dev/null; then
    DISTRO="suse"
fi

if [[ "$DISTRO" == "unknown" ]]; then
    echo "ERROR: Unsupported distribution."
    echo "Please install strongSwan (with swanctl + plugins) and openssl manually, then re-run."
    exit 1
fi

echo "  Detected: $DISTRO"

# ---- Debian / Ubuntu ----
if [[ "$DISTRO" == "debian" ]]; then
    export DEBIAN_FRONTEND=noninteractive

    # Full package list - core daemon, swanctl, ALL plugin packages, openssl
    REQUIRED_PKGS=(
        strongswan
        strongswan-swanctl
        charon-systemd
        libstrongswan
        libstrongswan-standard-plugins
        libcharon-extra-plugins
        libcharon-extauth-plugins
        openssl
    )

    # Check which packages are missing
    MISSING_PKGS=()
    for pkg in "${REQUIRED_PKGS[@]}"; do
        if ! dpkg -l "$pkg" 2>/dev/null | grep -q '^ii'; then
            MISSING_PKGS+=("$pkg")
        fi
    done

    if [[ ${#MISSING_PKGS[@]} -gt 0 ]]; then
        echo "  Installing: ${MISSING_PKGS[*]}"
        apt-get update -qq 2>/dev/null
        if ! apt-get install -y "${MISSING_PKGS[@]}" 2>&1 | tail -3; then
            echo "  Retrying with full package set..."
            apt-get install -y strongswan strongswan-swanctl charon-systemd libstrongswan-standard-plugins openssl 2>&1 | tail -3
        fi
    else
        echo "  All strongSwan packages present"
    fi

# ---- Fedora / RHEL 8+ ----
elif [[ "$DISTRO" == "fedora" ]]; then
    if ! rpm -q strongswan &>/dev/null; then
        echo "  Installing strongSwan..."
        dnf install -y strongswan openssl 2>&1 | tail -3
    else
        echo "  strongSwan already installed"
    fi

# ---- RHEL 7 / CentOS 7 ----
elif [[ "$DISTRO" == "rhel" ]]; then
    if ! rpm -q strongswan &>/dev/null; then
        echo "  Installing strongSwan..."
        yum install -y strongswan openssl 2>&1 | tail -3
    else
        echo "  strongSwan already installed"
    fi

# ---- Arch Linux ----
elif [[ "$DISTRO" == "arch" ]]; then
    if ! pacman -Q strongswan &>/dev/null; then
        echo "  Installing strongSwan..."
        pacman -Sy --noconfirm strongswan openssl 2>&1 | tail -3
    else
        echo "  strongSwan already installed"
    fi

# ---- openSUSE ----
elif [[ "$DISTRO" == "suse" ]]; then
    if ! rpm -q strongswan &>/dev/null; then
        echo "  Installing strongSwan..."
        zypper install -y strongswan openssl 2>&1 | tail -3
    else
        echo "  strongSwan already installed"
    fi
fi

# Verify swanctl binary exists
if ! command -v swanctl &>/dev/null; then
    echo "ERROR: swanctl not found after installation."
    echo "Please install strongSwan manually for your distribution, then re-run."
    exit 1
fi

# Verify openssl binary exists
if ! command -v openssl &>/dev/null; then
    echo "ERROR: openssl not found. Please install openssl manually."
    exit 1
fi

# Find the plugin .so directory
# strongSwan 5.x: /usr/lib/*/ipsec/plugins/  (plugin names: aes, sha2, hmac, ...)
# strongSwan 6.x: /usr/lib/*/ipsec/plugins/  (many plugins merged into libstrongswan.so,
#                  only extras like aesni, bypass-lan, eap-* remain as .so files)
find_plugin_dir() {
    for pdir in \
        "/usr/lib/ipsec/plugins" \
        "/usr/lib/x86_64-linux-gnu/ipsec/plugins" \
        "/usr/lib/aarch64-linux-gnu/ipsec/plugins" \
        "/usr/lib/arm-linux-gnueabihf/ipsec/plugins" \
        "/usr/lib64/ipsec/plugins" \
        "/usr/lib/strongswan/plugins" \
        "/usr/lib/x86_64-linux-gnu/strongswan/plugins" \
        "/usr/lib/aarch64-linux-gnu/strongswan/plugins" \
        "/usr/lib64/strongswan/plugins"; do
        if [[ -d "$pdir" ]] && ls "$pdir"/libstrongswan-*.so &>/dev/null 2>&1; then
            echo "$pdir"
            return 0
        fi
    done
    # Fallback: find ANY strongswan plugin .so
    local found
    found=$(find /usr/lib -name "libstrongswan-*.so" -type f 2>/dev/null | head -1)
    if [[ -n "$found" ]]; then
        dirname "$found"
        return 0
    fi
    return 1
}

PLUGIN_DIR=$(find_plugin_dir)

if [[ -z "$PLUGIN_DIR" ]]; then
    echo "  WARNING: No strongSwan plugin .so files found"
    if [[ "$DISTRO" == "debian" ]]; then
        echo "  Attempting repair: reinstalling packages..."
        apt-get install -y --reinstall libstrongswan libstrongswan-standard-plugins 2>&1 | tail -3
        PLUGIN_DIR=$(find_plugin_dir)
    fi
fi

if [[ -n "$PLUGIN_DIR" ]]; then
    PLUGIN_COUNT=$(ls "$PLUGIN_DIR"/*.so 2>/dev/null | wc -l)
    echo "  Plugin directory: $PLUGIN_DIR ($PLUGIN_COUNT plugins)"
else
    echo "  No separate plugin .so files (may be built into libstrongswan)"
fi

# ---- Ensure default strongswan.conf ----
# A previous script version may have broken strongswan.conf with "load_modular = no"
# and an explicit plugin list that crashes charon. Restore the Debian/default config.
if grep -q 'load_modular = no' /etc/strongswan.conf 2>/dev/null; then
    echo "  Fixing broken strongswan.conf (restoring default)..."
    cat > /etc/strongswan.conf << 'SWCONF_EOF'
charon {
    load_modular = yes
    plugins {
        include strongswan.d/charon/*.conf
    }
}

include strongswan.d/*.conf
SWCONF_EOF
    echo "  Restored default strongswan.conf"
fi

# ---- Suppress strongSwan 6.x plugin warnings ----
# In strongSwan 6.x, many crypto plugins (aes, sha1, sha2, hmac, gmp, etc.) are
# compiled directly into libstrongswan.so. But the per-plugin .conf files in
# /etc/strongswan.d/charon/ still have "load = yes", causing harmless but noisy
# "failed to load" warnings. Fix: set load = no for plugins without .so files.
# See: https://docs.strongswan.org/docs/latest/plugins/pluginLoad.html
CHARON_CONF_DIR="/etc/strongswan.d/charon"
if [[ -d "$CHARON_CONF_DIR" ]] && [[ -n "$PLUGIN_DIR" ]]; then
    FIXED_COUNT=0
    for conf_file in "$CHARON_CONF_DIR"/*.conf; do
        [[ -f "$conf_file" ]] || continue
        # Extract plugin name from filename: aes.conf -> aes, eap-tls.conf -> eap-tls
        plugin_name=$(basename "$conf_file" .conf)
        # Check if a matching .so file exists in the plugin directory
        # Plugin .so names: libstrongswan-<name>.so or libcharon-<name>.so
        if [[ ! -f "$PLUGIN_DIR/libstrongswan-${plugin_name}.so" ]] && \
           [[ ! -f "$PLUGIN_DIR/libcharon-${plugin_name}.so" ]]; then
            # No .so file - plugin is either built-in or not available
            # Set load = no to suppress the warning
            if grep -q 'load = yes' "$conf_file" 2>/dev/null; then
                sed -i 's/load = yes/load = no/' "$conf_file"
                FIXED_COUNT=$((FIXED_COUNT + 1))
            fi
        fi
    done
    if [[ "$FIXED_COUNT" -gt 0 ]]; then
        echo "  Disabled $FIXED_COUNT plugin configs without .so files (built into libstrongswan)"
    fi
fi

# Detect strongSwan service name (will be started in Step 6)
SWAN_SERVICE=""
for svc in strongswan-swanctl strongswan charon-systemd strongswan-starter; do
    if systemctl list-unit-files "$svc.service" 2>/dev/null | grep -q "$svc"; then
        SWAN_SERVICE="$svc"
        break
    fi
done
echo "  Service: ${SWAN_SERVICE:-not found} (will start in Step 6)"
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

# Extract client certificate (try modern OpenSSL 3.x first, then -legacy fallback)
if ! openssl pkcs12 -in "$P12_TEMP" -clcerts -nokeys -passin "pass:$PKCS12_PASSWORD" -out "$CERT_FILE" 2>/dev/null; then
    echo "  Retrying with -legacy flag (OpenSSL 3.x compat)..."
    openssl pkcs12 -in "$P12_TEMP" -clcerts -nokeys -passin "pass:$PKCS12_PASSWORD" -legacy -out "$CERT_FILE" 2>/dev/null || {
        echo "  ERROR: Failed to extract client certificate from PKCS12"
        rm -f "$P12_TEMP"
        exit 1
    }
fi
chmod 644 "$CERT_FILE"

# Verify certificate was extracted
if ! openssl x509 -in "$CERT_FILE" -noout -subject 2>/dev/null; then
    echo "  ERROR: Extracted certificate file is invalid or empty"
    rm -f "$P12_TEMP"
    exit 1
fi
echo "  Client cert: $CERT_FILE"
echo "  Subject: $(openssl x509 -in "$CERT_FILE" -noout -subject 2>/dev/null | sed 's/subject=//')"

# Extract private key (same OpenSSL version handling)
if ! openssl pkcs12 -in "$P12_TEMP" -nocerts -nodes -passin "pass:$PKCS12_PASSWORD" -out "$KEY_FILE" 2>/dev/null; then
    echo "  Retrying with -legacy flag..."
    openssl pkcs12 -in "$P12_TEMP" -nocerts -nodes -passin "pass:$PKCS12_PASSWORD" -legacy -out "$KEY_FILE" 2>/dev/null || {
        echo "  ERROR: Failed to extract private key from PKCS12"
        rm -f "$P12_TEMP"
        exit 1
    }
fi
chmod 600 "$KEY_FILE"

# Verify private key was extracted
if ! openssl pkey -in "$KEY_FILE" -noout 2>/dev/null; then
    echo "  ERROR: Extracted private key file is invalid or empty"
    rm -f "$P12_TEMP"
    exit 1
fi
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

install -m 600 /dev/null "$CONF_FILE"
cat > "$CONF_FILE" << 'SWANCTL_EOF'
connections {
    {{.ConnectionSafe}} {
        version = 2
        remote_addrs = {{.RemoteAddress}}
        proposals = aes256gcm16-sha384-ecp384, aes256gcm16-sha256-ecp256, aes256-sha256-ecp384, aes256-sha256-modp2048
        vips = 0.0.0.0, ::
        encap = yes
        fragmentation = yes
        mobike = yes
        dpd_delay = 60

        send_cert = always
{{- if .PPKID}}
        ppk_id = {{.PPKID}}
{{- end}}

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
                remote_ts = {{.TunnelRemoteTS}}
                esp_proposals = aes256gcm16-sha384, aes256gcm16-sha256, aes256-sha256
                start_action = start
                dpd_action = restart
            }
        }
    }
}
{{- if .PPKID}}

# Post-quantum pre-shared key (RFC 8784)
secrets {
    ppk-{{.ConnectionSafe}} {
        id = {{.PPKID}}
        secret = 0x{{.PPKSecret}}
    }
}
{{- end}}
SWANCTL_EOF

echo "  Config: $CONF_FILE"

# Create systemd autostart service for VPN reconnect on boot
SYSTEMD_SERVICE="/etc/systemd/system/privycs-vpn-${CONNECTION_SAFE}.service"
cat > "$SYSTEMD_SERVICE" << SYSTEMD_EOF
[Unit]
Description=Privycs VPN - ${CONNECTION_SAFE}
After=network-online.target strongswan-swanctl.service strongswan.service
Wants=network-online.target
Requires=strongswan-swanctl.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStartPre=/bin/sh -c 'for i in 1 2 3 4 5 6 7 8 9 10; do swanctl --stats >/dev/null 2>&1 && exit 0; sleep 1; done; exit 1'
ExecStart=/usr/sbin/swanctl --load-all
ExecStartPost=/usr/sbin/swanctl --initiate --child ${CONNECTION_SAFE}
ExecStop=/usr/sbin/swanctl --terminate --child ${CONNECTION_SAFE}

[Install]
WantedBy=multi-user.target
SYSTEMD_EOF

systemctl daemon-reload
systemctl enable "privycs-vpn-${CONNECTION_SAFE}.service" 2>/dev/null
echo "  Autostart: privycs-vpn-${CONNECTION_SAFE}.service (enabled)"

# =============================================================================
# Step 6: Reload strongSwan and connect
# =============================================================================
echo "[6/6] Activating VPN connection..."

# Re-detect service if not found in Step 2 (might have been installed since)
if [[ -z "${SWAN_SERVICE:-}" ]]; then
    for svc in strongswan-swanctl strongswan charon-systemd strongswan-starter; do
        if systemctl list-unit-files "$svc.service" 2>/dev/null | grep -q "$svc"; then
            systemctl enable --now "$svc" 2>/dev/null && SWAN_SERVICE="$svc" && break
        fi
    done
fi

# Start/restart strongSwan service to pick up all config
if [[ -n "${SWAN_SERVICE:-}" ]]; then
    # Stop cleanly first (don't hang on stuck daemon)
    echo "  Stopping $SWAN_SERVICE..."
    systemctl stop "$SWAN_SERVICE" 2>/dev/null || true
    # Kill any leftover charon processes
    pkill -9 charon 2>/dev/null || true
    sleep 1

    echo "  Starting $SWAN_SERVICE..."
    systemctl enable "$SWAN_SERVICE" 2>/dev/null || true
    systemctl start "$SWAN_SERVICE" 2>&1 || true

    # Wait for charon VICI socket - essential before swanctl commands
    echo "  Waiting for strongSwan daemon..."
    VICI_READY=0
    for i in 1 2 3 4 5 6 7 8 9 10; do
        if swanctl --stats >/dev/null 2>&1; then
            VICI_READY=1
            break
        fi
        sleep 1
    done

    if [[ "$VICI_READY" -eq 1 ]]; then
        echo "  strongSwan daemon ready"
    else
        echo "  ERROR: strongSwan daemon not responding after 10 seconds"
        echo "  Checking service status..."
        systemctl status "$SWAN_SERVICE" --no-pager 2>&1 | head -15
        echo ""
        echo "  Check: journalctl -u $SWAN_SERVICE --no-pager -n 30"
        echo "  Then manually run: swanctl --load-all && swanctl --initiate --child $CONNECTION_SAFE"
        exit 1
    fi
else
    echo "  WARNING: Could not find strongSwan service"
    echo "  Please start strongSwan manually, then run:"
    echo "    swanctl --load-all"
    echo "    swanctl --initiate --child $CONNECTION_SAFE"
    exit 1
fi

# Reload all credentials and connections
echo "  Loading credentials and connections..."
swanctl --load-all 2>&1

# Initiate the connection
echo "  Connecting to $SERVER_FQDN..."
if swanctl --initiate --child "$CONNECTION_SAFE" 2>&1; then
    echo ""
    echo "  VPN connection established!"
else
    echo ""
    echo "  WARNING: Initial connection attempt failed"
    echo "  The connection will retry automatically (start_action = start)"
    echo "  Check logs: journalctl -u $SWAN_SERVICE -n 30 --no-pager"
fi

{{if .DNSServers}}
# =============================================================================
# Step 7: Configure DNS servers
# =============================================================================
echo "[7/7] Configuring DNS..."

# Detect the VPN virtual interface (strongSwan assigns VIP to an xfrm interface)
VPN_IFACE=""
for iface in $(ip -o link show type xfrm 2>/dev/null | awk -F': ' '{print $2}'); do
    VPN_IFACE="$iface"
    break
done

if command -v resolvectl &>/dev/null; then
    # systemd-resolved: set DNS servers on the VPN interface
    if [[ -n "$VPN_IFACE" ]]; then
        resolvectl dns "$VPN_IFACE" {{range .DNSServers}}{{.}} {{end}}2>/dev/null && \
            echo "  DNS set via resolvectl on $VPN_IFACE: {{range .DNSServers}}{{.}} {{end}}" || \
            echo "  NOTE: DNS will apply after VPN connection is fully up"
        # Set as default route for DNS (all queries go through VPN DNS)
        resolvectl default-route "$VPN_IFACE" true 2>/dev/null
    else
        echo "  NOTE: VPN interface not yet up - DNS will be configured on connect"
    fi

    # Create a NetworkManager dispatcher script for persistent DNS on reconnect
    DISPATCH_DIR="/etc/NetworkManager/dispatcher.d"
    if [[ -d "$DISPATCH_DIR" ]] || mkdir -p "$DISPATCH_DIR" 2>/dev/null; then
        DISPATCH_FILE="$DISPATCH_DIR/99-privycs-${CONNECTION_SAFE}-dns"
        cat > "$DISPATCH_FILE" << 'DNS_DISPATCH_EOF'
#!/bin/bash
# Privycs VPN DNS dispatcher - sets DNS when VPN interface comes up
if [[ "$2" == "vpn-up" ]] || [[ "$2" == "up" ]]; then
    for iface in $(ip -o link show type xfrm 2>/dev/null | awk -F': ' '{print $2}'); do
        resolvectl dns "$iface" {{range .DNSServers}}{{.}} {{end}}2>/dev/null
        resolvectl default-route "$iface" true 2>/dev/null
    done
fi
DNS_DISPATCH_EOF
        chmod 755 "$DISPATCH_FILE"
        echo "  DNS dispatcher installed: $DISPATCH_FILE"
    fi
else
    # Fallback: write resolv.conf directly
    echo "  Writing DNS servers to /etc/resolv.conf..."
    {
        echo "# Privycs VPN DNS servers (managed by setup script)"
        {{range .DNSServers}}echo "nameserver {{.}}"
        {{end}}
    } > /etc/resolv.conf
    echo "  DNS configured via /etc/resolv.conf"
fi
{{end}}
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
{{if .BypassNetworks}}echo "Bypass networks (excluded from tunnel, routed via local gateway):"
{{range .BypassNetworks}}echo "  - {{.}}"
{{end}}echo ""
{{end}}echo "To uninstall:"
echo "  swanctl --terminate --child $CONNECTION_SAFE"
echo "  systemctl disable --now privycs-vpn-${CONNECTION_SAFE}.service"
echo "  rm -f $CA_FILE $CERT_FILE $KEY_FILE $CONF_FILE $SYSTEMD_SERVICE"
echo "  systemctl daemon-reload"
echo "  swanctl --load-all"
echo ""
`

// linuxTemplateData holds the expanded parameters for the Linux shell script template.
type linuxTemplateData struct {
	ConnectionName      string
	ConnectionSafe      string
	ScriptFilename      string
	RemoteAddress       string
	RemoteID            string
	LocalID             string
	PKCS12Password      string
	CACertBase64        string
	PKCS12Base64        string
	CACertBase64Wrapped string
	PKCS12Base64Wrapped string
	BypassNetworks      []string
	TunnelRemoteTS      string // Computed: 0.0.0.0/0 minus bypass networks (like WireGuard AllowedIPs)
	DNSServers          []string
	PPKID               string
	PPKSecret           string
}

// GenerateLinuxShellProfile renders the strongSwan setup shell script. tunnel
// remote_ts priority: bypass-network complement > server networks (exact) >
// full tunnel.
func GenerateLinuxShellProfile(p LinuxProfileParams) ([]byte, error) {
	safeName := p.ConnectionSafe

	var tunnelRemoteTS string
	switch {
	case len(p.BypassNetworks) > 0:
		tunnelRemoteTS = CalculateExcludedAllowedIPs(p.BypassNetworks)
	case len(p.ServerNetworks) > 0:
		tunnelRemoteTS = strings.Join(p.ServerNetworks, ", ")
	default:
		tunnelRemoteTS = "0.0.0.0/0, ::/0"
	}

	data := linuxTemplateData{
		ConnectionName:      p.ConnectionName,
		ConnectionSafe:      safeName,
		ScriptFilename:      safeName + "-vpn-setup.sh",
		RemoteAddress:       p.RemoteAddress,
		RemoteID:            p.RemoteID,
		LocalID:             p.LocalID,
		PKCS12Password:      p.PKCS12Password,
		CACertBase64:        p.CACertBase64,
		PKCS12Base64:        p.PKCS12Base64,
		CACertBase64Wrapped: WrapBase64(p.CACertBase64, 76),
		PKCS12Base64Wrapped: WrapBase64(p.PKCS12Base64, 76),
		BypassNetworks:      p.BypassNetworks,
		TunnelRemoteTS:      tunnelRemoteTS,
		DNSServers:          p.DNSServers,
		PPKID:               p.PPKID,
		PPKSecret:           strings.TrimPrefix(p.PPKSecret, "0x"),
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
