package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/curve25519"
)

// Public-key fingerprints of a provider exit, reported to the gateway for its
// exit key drift check. Only PUBLIC keys leave this file; the private key read
// from the config is used solely to derive its public key.

// exitConfigPaths lists where an exit's config may live: vanilla WireGuard first,
// AmneziaWG second (same order as the recovery path).
var exitConfigPaths = func(peerName string) []string {
	return []string{
		"/etc/wireguard/" + peerName + ".conf",
		"/etc/amnezia/amneziawg/" + peerName + ".conf",
	}
}

// liveInterfacePublicKey returns the public key of the exit's running interface
// ("" when it cannot be read).
func liveInterfacePublicKey(namespace, iface string) string {
	out, err := wgShowInterface(namespace, iface, "public-key")
	if err != nil {
		return ""
	}
	pub := strings.TrimSpace(string(out))
	if !isWireGuardKey(pub) {
		return ""
	}
	return pub
}

// configFilePublicKey returns the public key belonging to the PrivateKey in the
// exit's config file ("" when no readable config or key exists).
func configFilePublicKey(peerName string) string {
	for _, path := range exitConfigPaths(peerName) {
		data, err := readFileWithSudo(path)
		if err != nil {
			continue
		}
		priv := privateKeyFromConfig(string(data))
		if priv == "" {
			return ""
		}
		pub, err := publicKeyFromPrivate(priv)
		if err != nil {
			return ""
		}
		return pub
	}
	return ""
}

// privateKeyFromConfig extracts the [Interface] PrivateKey value of a WireGuard
// config ("" if absent).
func privateKeyFromConfig(config string) string {
	scanner := bufio.NewScanner(strings.NewReader(config))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		key, value, ok := strings.Cut(line, "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(key), "PrivateKey") {
			continue
		}
		return strings.TrimSpace(value)
	}
	return ""
}

// publicKeyFromPrivate derives the base64 WireGuard public key of a base64
// private key.
func publicKeyFromPrivate(priv string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(priv))
	if err != nil {
		return "", fmt.Errorf("private key is not valid base64: %w", err)
	}
	if len(raw) != curve25519.ScalarSize {
		return "", fmt.Errorf("private key decodes to %d bytes, want %d", len(raw), curve25519.ScalarSize)
	}
	pub, err := curve25519.X25519(raw, curve25519.Basepoint)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(pub), nil
}

// isWireGuardKey reports whether s is a base64 encoding of 32 bytes.
func isWireGuardKey(s string) bool {
	raw, err := base64.StdEncoding.DecodeString(s)
	return err == nil && len(raw) == 32
}
