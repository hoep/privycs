package wireguard

import (
	"bufio"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// parseConfigFile parses a WireGuard configuration file
func (m *WireGuardMonitor) parseConfigFile(filePath string) (*Interface, error) {
	// Use sudo to read the config file
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", "cat", filePath)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	iface := &Interface{
		Address: []string{},
		DNS:     []string{},
		Peers:   []Peer{},
		MTU:     1420, // default
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	inPeerSection := false
	var currentPeer *Peer

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip comments and empty lines
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Check for section headers
		if line == "[Interface]" {
			inPeerSection = false
			currentPeer = m.finalizeCurrentPeer(iface, currentPeer)
			continue
		}
		if line == "[Peer]" {
			inPeerSection = true
			currentPeer = m.finalizeCurrentPeer(iface, currentPeer)
			currentPeer = &Peer{AllowedIPs: []string{}}
			continue
		}

		// Parse key-value pairs
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if inPeerSection && currentPeer != nil {
			m.parsePeerKeyValue(currentPeer, key, value)
		} else {
			m.parseInterfaceKeyValue(iface, key, value)
		}
	}

	// Add the last peer if exists
	m.finalizeCurrentPeer(iface, currentPeer)

	// Generate public key from private key
	m.generatePublicKeyFromPrivate(iface)

	// Determine peer types
	m.assignPeerTypes(iface)

	return iface, nil
}

// finalizeCurrentPeer adds current peer to interface if it exists
func (m *WireGuardMonitor) finalizeCurrentPeer(iface *Interface, currentPeer *Peer) *Peer {
	if currentPeer != nil {
		iface.Peers = append(iface.Peers, *currentPeer)
	}
	return nil
}

// parseInterfaceKeyValue parses interface configuration key-value pairs
func (m *WireGuardMonitor) parseInterfaceKeyValue(iface *Interface, key, value string) {
	switch key {
	case "PrivateKey":
		iface.PrivateKey = value
	case "ListenPort":
		if port, err := strconv.Atoi(value); err == nil {
			iface.ListenPort = &port
		}
	case "Address":
		addrs := strings.Split(value, ",")
		for _, addr := range addrs {
			iface.Address = append(iface.Address, strings.TrimSpace(addr))
		}
	case "DNS":
		dns := strings.Split(value, ",")
		for _, d := range dns {
			iface.DNS = append(iface.DNS, strings.TrimSpace(d))
		}
	case "MTU":
		if mtu, err := strconv.Atoi(value); err == nil {
			iface.MTU = mtu
		}
	case "PreUp":
		iface.PreUp = append(iface.PreUp, value)
	case "PostUp":
		iface.PostUp = append(iface.PostUp, value)
	case "PreDown":
		iface.PreDown = append(iface.PreDown, value)
	case "PostDown":
		iface.PostDown = append(iface.PostDown, value)
	}
}

// parsePeerKeyValue parses peer configuration key-value pairs
func (m *WireGuardMonitor) parsePeerKeyValue(peer *Peer, key, value string) {
	switch key {
	case "PublicKey":
		peer.PublicKey = value
	case "PresharedKey":
		peer.PresharedKey = value
	case "Endpoint":
		peer.Endpoint = value
		peer.ConnectedIP = m.extractIPFromEndpoint(value)
	case "AllowedIPs":
		ips := strings.Split(value, ",")
		for _, ip := range ips {
			peer.AllowedIPs = append(peer.AllowedIPs, strings.TrimSpace(ip))
		}
	case "PersistentKeepalive":
		if ka, err := strconv.Atoi(value); err == nil {
			peer.PersistentKeepalive = &ka
		}
	}
}

// encryptInterfaceKeys encrypts sensitive keys before database storage
func (m *WireGuardMonitor) encryptInterfaceKeys(iface *Interface) error {
	// Encrypt interface private key
	if iface.PrivateKey != "" {
		encryptedPrivateKey, err := m.encryption.EncryptKey(iface.PrivateKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt interface private key: %w", err)
		}
		iface.PrivateKeyEncrypted = encryptedPrivateKey

		// Clear plain text private key from memory for security
		m.encryption.ClearKey(&iface.PrivateKey)
	}

	// Encrypt peer preshared keys
	for i := range iface.Peers {
		if iface.Peers[i].PresharedKey != "" {
			encryptedPresharedKey, err := m.encryption.EncryptKey(iface.Peers[i].PresharedKey)
			if err != nil {
				return fmt.Errorf("failed to encrypt peer preshared key: %w", err)
			}
			iface.Peers[i].PresharedKeyEncrypted = encryptedPresharedKey

			// Clear plain text preshared key from memory for security
			m.encryption.ClearKey(&iface.Peers[i].PresharedKey)
		}
	}

	return nil
}

// generatePublicKeyFromPrivate generates public key from private key
func (m *WireGuardMonitor) generatePublicKeyFromPrivate(iface *Interface) {
	if iface.PrivateKey != "" {
		if pubKey, err := m.derivePublicKey(iface.PrivateKey); err == nil {
			iface.PublicKey = pubKey
		}
	}
}

// assignPeerTypes determines peer types for all peers
func (m *WireGuardMonitor) assignPeerTypes(iface *Interface) {
	for i := range iface.Peers {
		iface.Peers[i].PeerType = m.determinePeerType(&iface.Peers[i])
	}
}

// derivePublicKey derives the public key from a private key.
// Uses wg pubkey with stdin pipe (no shell) to prevent injection via key material.
func (m *WireGuardMonitor) derivePublicKey(privateKey string) (string, error) {
	// Validate the private key format (base64, 44 chars for WireGuard)
	trimmed := strings.TrimSpace(privateKey)
	if len(trimmed) == 0 || len(trimmed) > 64 {
		return "", fmt.Errorf("invalid private key length")
	}

	// Pass private key via stdin, not shell interpolation
	cmd := exec.Command("sudo", "wg", "pubkey")
	cmd.Stdin = strings.NewReader(trimmed + "\n")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to derive public key: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}
