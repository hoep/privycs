package main

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// setWireguardPeerPSK handles "set_wireguard_peer_psk": it sets (or, with an
// empty preshared_key, removes) the PresharedKey of ONE existing peer in the
// interface .conf and applies it with syncconf. The interface is not taken
// down, keys, ports and routes stay as they are. Used to give an existing
// tunnel a preshared key and to rotate it.
func (w *WebSocketAgent) setWireguardPeerPSK(args map[string]interface{}) *CommandResult {
	ifaceName := getInterfaceNameFromArgs(args)
	pubKey, _ := args["public_key"].(string)
	psk, _ := args["preshared_key"].(string)
	obfuscated, _ := args["obfuscation_enabled"].(bool)

	if err := validatePeerPSKArgs(ifaceName, pubKey, psk); err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	variant := VariantFromObfuscationEnabled(obfuscated)
	path := variant.ConfigPath(ifaceName)
	defer lockInterfaceConf(ifaceName)()
	original, err := readConfigFile(path)
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to read config: %v", err)}
	}
	updated, err := setPeerPresharedKeyInConf(original, pubKey, psk)
	if err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}
	if err := writeConfigFile(path, updated); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to write config: %v", err)}
	}
	if err := syncVariantConfig(variant, ifaceName); err != nil {
		rollbackConfig(path, original)
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to apply config: %v", err)}
	}

	action := "set"
	if psk == "" {
		action = "removed"
	}
	logger.Info("Preshared key %s for peer %s... on %s", action, pubKey[:8], ifaceName)
	return &CommandResult{Success: true, Result: fmt.Sprintf("preshared key %s on %s", action, ifaceName)}
}

// validatePeerPSKArgs checks the interface name and that both keys are
// base64-encoded 32-byte WireGuard keys (the preshared key may be empty).
func validatePeerPSKArgs(ifaceName, pubKey, psk string) error {
	if err := security.ValidateInterface(ifaceName); err != nil {
		return fmt.Errorf("invalid interface name: %v", err)
	}
	if !isWGKey(pubKey) {
		return fmt.Errorf("invalid public_key")
	}
	if psk != "" && !isWGKey(psk) {
		return fmt.Errorf("invalid preshared_key")
	}
	return nil
}

// isWGKey reports whether s is a base64-encoded 32-byte key.
func isWGKey(s string) bool {
	raw, err := base64.StdEncoding.DecodeString(s)
	return err == nil && len(raw) == 32
}

// setPeerPresharedKeyInConf sets or removes the PresharedKey in the peer's section.
func setPeerPresharedKeyInConf(content, pubKey, psk string) (string, error) {
	return editPeerSectionInConf(content, pubKey, func(section []string) []string {
		return withPresharedKey(section, psk)
	})
}

// editPeerSectionInConf applies edit to the [Peer] section with this public
// key and leaves the rest of the config as it is.
func editPeerSectionInConf(content, pubKey string, edit func([]string) []string) (string, error) {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines)+1)
	found := false
	for start := 0; start < len(lines); {
		end := start + 1
		for end < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[end]), "[") {
			end++
		}
		section := lines[start:end]
		if isPeerSectionFor(section, pubKey) {
			found = true
			section = edit(section)
		}
		out = append(out, section...)
		start = end
	}
	if !found {
		return "", fmt.Errorf("peer not found in interface config")
	}
	return strings.Join(out, "\n"), nil
}

// isPeerSectionFor reports whether section is a [Peer] with PublicKey pubKey.
func isPeerSectionFor(section []string, pubKey string) bool {
	if !strings.EqualFold(strings.TrimSpace(section[0]), "[Peer]") {
		return false
	}
	for _, line := range section[1:] {
		if k, v := confKeyValue(line); k == "publickey" && v == pubKey {
			return true
		}
	}
	return false
}

// withPresharedKey drops every PresharedKey line of a peer section and, when
// psk is set, adds one right after the PublicKey line.
func withPresharedKey(section []string, psk string) []string {
	out := make([]string, 0, len(section)+1)
	for _, line := range section {
		k, _ := confKeyValue(line)
		if k == "presharedkey" {
			continue
		}
		out = append(out, line)
		if k == "publickey" && psk != "" {
			out = append(out, "PresharedKey = "+psk)
		}
	}
	return out
}

// confKeyValue splits a "Key = Value" config line into its lower-case key and
// trimmed value ("" for section headers, comments and blank lines).
func confKeyValue(line string) (string, string) {
	t := strings.TrimSpace(line)
	if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "[") {
		return "", ""
	}
	eq := strings.IndexByte(t, '=')
	if eq < 0 {
		return "", ""
	}
	return strings.ToLower(strings.TrimSpace(t[:eq])), strings.TrimSpace(t[eq+1:])
}
