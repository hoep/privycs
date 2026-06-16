package main

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/curve25519"
)

// External (non-agent) site-to-site endpoint profiles. A "standard" router (UniFi,
// OPNsense/pfSense, generic WireGuard) accepts a normal client config; a FRITZ!Box
// is special — FRITZ!OS rewrites/refuses extras, needs its OWN LAN IP in Address
// (to suppress its automatic VPN-internal NAT), and only the far-side destinations
// in AllowedIPs. See memory: reference_fritzbox_wireguard_conf_rules.
const (
	extProfileStandard = "standard"
	extProfileFritzbox = "fritzbox"
)

// generateWGKeyPair generates a Curve25519 WireGuard keypair (base64-encoded). Used
// for external sides where we mint the device's identity ("generate" direction).
func generateWGKeyPair() (privKey, pubKey string, err error) {
	var priv [32]byte
	if _, err = rand.Read(priv[:]); err != nil {
		return "", "", err
	}
	// Clamp per Curve25519 / WireGuard convention.
	priv[0] &= 248
	priv[31] &= 127
	priv[31] |= 64
	pub, err := curve25519.X25519(priv[:], curve25519.Basepoint)
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(priv[:]), base64.StdEncoding.EncodeToString(pub), nil
}

// wgPublicFromPrivate derives the base64 WireGuard public key from a base64
// private key. Used when an agent side ADOPTS a private key from an uploaded
// device config (the device already registered the matching public key).
func wgPublicFromPrivate(privKey string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privKey))
	if err != nil {
		return "", fmt.Errorf("private key is not valid base64: %w", err)
	}
	if len(raw) != 32 {
		return "", fmt.Errorf("private key decodes to %d bytes, want 32", len(raw))
	}
	pub, err := curve25519.X25519(raw, curve25519.Basepoint)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(pub), nil
}

// generateWGPresharedKey returns a fresh 32-byte base64 WireGuard preshared key.
func generateWGPresharedKey() (string, error) {
	var psk [32]byte
	if _, err := rand.Read(psk[:]); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(psk[:]), nil
}

// externalConfigParams holds everything needed to render a WireGuard .conf for an
// external site-to-site peer (the device the user imports the file into).
type externalConfigParams struct {
	profile string // extProfileStandard | extProfileFritzbox

	// [Interface] of the external device
	devicePrivateKey string // generated keypair for the device
	deviceAddress    string // standard: device tunnel IP CIDR (e.g. 10.100.50.253/24)
	//                         fritzbox: the box's OWN LAN IP (e.g. 192.168.178.1/24)
	deviceListenPort int // when the device LISTENS (>0); 0 = dial-out only

	// [Peer] = our Privycs gateway
	serverPublicKey     string
	serverEndpoint      string   // FQDN/IP:port — only when the device DIALS us
	presharedKey        string   // optional but recommended
	allowedIPs          []string // FAR side only: our tunnel /32 + our server LAN subnets
	persistentKeepalive int      // 25 when the device dials (or behind NAT)
}

// generateExternalWGConfig renders a minimal, LF-only WireGuard .conf for the
// external device. Both profiles stay minimal (no DNS/MTU/Table/PreUp/PostUp/
// comments) because a site-to-site router routes rather than resolves, and because
// FRITZ!OS silently rewrites or refuses such extras. The only profile difference is
// what the caller puts in deviceAddress (tunnel /32 for standard; the box LAN IP for
// FRITZ!Box) and allowedIPs (far-side destinations) — the renderer keeps them honest.
func generateExternalWGConfig(p externalConfigParams) string {
	var b strings.Builder
	wl := func(s string) { b.WriteString(s); b.WriteByte('\n') }

	wl("[Interface]")
	wl("PrivateKey = " + p.devicePrivateKey)
	wl("Address = " + p.deviceAddress)
	if p.deviceListenPort > 0 {
		wl(fmt.Sprintf("ListenPort = %d", p.deviceListenPort))
	}
	wl("")
	wl("[Peer]")
	wl("PublicKey = " + p.serverPublicKey)
	if p.presharedKey != "" {
		wl("PresharedKey = " + p.presharedKey)
	}
	if len(p.allowedIPs) > 0 {
		wl("AllowedIPs = " + strings.Join(p.allowedIPs, ", "))
	}
	if p.serverEndpoint != "" {
		wl("Endpoint = " + p.serverEndpoint)
	}
	if p.persistentKeepalive > 0 {
		wl(fmt.Sprintf("PersistentKeepalive = %d", p.persistentKeepalive))
	}
	return b.String()
}

// parsedExternalConfig holds the fields extracted from an external device's exported
// WireGuard .conf (a standard router export, or a FRITZ!Box "share connection" which
// uses a <id>.myfritz.net:<port> endpoint, a PresharedKey and PersistentKeepalive=25).
type parsedExternalConfig struct {
	interfaceAddress    []string
	peerPublicKey       string
	peerPresharedKey    string
	peerEndpoint        string
	peerAllowedIPs      []string
	persistentKeepalive int
}

// splitConfigCSV splits a comma-separated config value into trimmed, non-empty parts.
func splitConfigCSV(s string) []string {
	parts := strings.Split(s, ",")
	res := make([]string, 0, len(parts))
	for _, x := range parts {
		if t := strings.TrimSpace(x); t != "" {
			res = append(res, t)
		}
	}
	return res
}

// parseExternalWGConfig parses a WireGuard .conf exported by an external device. It
// is lenient about whitespace, CRLF, full-line and inline comments (# or ;), and
// section-name case, so it accepts both standard exports and FRITZ!Box exports.
func parseExternalWGConfig(raw string) (parsedExternalConfig, error) {
	var out parsedExternalConfig
	section := ""
	sc := bufio.NewScanner(strings.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			if end := strings.IndexByte(line, ']'); end > 1 { // tolerate a trailing inline comment
				section = strings.ToLower(strings.TrimSpace(line[1:end]))
				continue
			}
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:eq]))
		val := strings.TrimSpace(line[eq+1:])
		if i := strings.IndexAny(val, "#;"); i >= 0 { // base64/CIDR never contain # or ;
			val = strings.TrimSpace(val[:i])
		}
		parseExternalConfigField(&out, section, key, val)
	}
	if out.peerPublicKey == "" {
		return out, fmt.Errorf("no [Peer] PublicKey found in WireGuard config")
	}
	return out, nil
}

// parseExternalConfigField assigns a single key/value to the parsed config.
func parseExternalConfigField(out *parsedExternalConfig, section, key, val string) {
	switch section {
	case "interface":
		if key == "address" {
			out.interfaceAddress = splitConfigCSV(val)
		}
	case "peer":
		switch key {
		case "publickey":
			out.peerPublicKey = val
		case "presharedkey":
			out.peerPresharedKey = val
		case "endpoint":
			out.peerEndpoint = val
		case "allowedips":
			out.peerAllowedIPs = splitConfigCSV(val)
		case "persistentkeepalive":
			_, _ = fmt.Sscanf(val, "%d", &out.persistentKeepalive)
		}
	}
}
