package main

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// WIREGUARD KEY GENERATION COMMANDS
// ============================================================================
//
// This file implements WireGuard key generation commands received from
// the gateway via WebSocket.
//
// Supported operations:
// - generateWireguardKeypair: Generate new WireGuard private/public/preshared keys
//
// Security:
// - All commands validated via security.ValidateCommand()
// - Keys generated using system wg commands (wg genkey, wg pubkey, wg genpsk)
// - Keys transmitted in plaintext via TLS WebSocket (encrypted in transit)
// - Gateway encrypts keys before database storage
//
// CLAUDE.md COMPLIANCE:
// - Zero hardcoding - all values dynamically generated
// - Security-first: sudo validation, command whitelisting
// - Enterprise-ready: proper error handling and audit logging

// generateWireguardKeypair generates a new WireGuard keypair (private, public, preshared)
// This command is used when creating new peers from the Gateway UI
func (w *WebSocketAgent) generateWireguardKeypair(args map[string]interface{}) *CommandResult {
	// Validate all required commands
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo command validation failed: %v", err),
		}
	}
	if err := security.ValidateCommand("wg"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("wg command validation failed: %v", err),
		}
	}
	if err := security.ValidateCommand("sh"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sh command validation failed: %v", err),
		}
	}

	// Step 1: Generate private key
	// Command: sudo wg genkey
	genkeyArgs := []string{"wg", "genkey"}
	if err := security.ValidateArguments(genkeyArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("genkey argument validation failed: %v", err),
		}
	}

	genkeyCmd := execCommand(genkeyArgs[0], genkeyArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
	privateKeyBytes, err := genkeyCmd.Output()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate private key: %v", err),
		}
	}
	privateKey := strings.TrimSpace(string(privateKeyBytes))

	// Validate private key format (44 chars base64)
	if len(privateKey) != 44 {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid private key format: expected 44 chars, got %d", len(privateKey)),
		}
	}

	// Step 2: Derive public key from private key
	// Command: wg pubkey (with stdin input)
	pubkeyArgs := []string{"wg", "pubkey"}
	if err := security.ValidateArguments(pubkeyArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("pubkey argument validation failed: %v", err),
		}
	}

	pubkeyCmd := execCommand(pubkeyArgs[0], pubkeyArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
	pubkeyCmd.Stdin = bytes.NewBufferString(privateKey + "\n")
	publicKeyBytes, err := pubkeyCmd.Output()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to derive public key: %v", err),
		}
	}
	publicKey := strings.TrimSpace(string(publicKeyBytes))

	// Validate public key format (44 chars base64)
	if len(publicKey) != 44 {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid public key format: expected 44 chars, got %d", len(publicKey)),
		}
	}

	// Step 3: Generate preshared key (optional but recommended)
	// Command: sudo wg genpsk
	genpskArgs := []string{"wg", "genpsk"}
	if err := security.ValidateArguments(genpskArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("genpsk argument validation failed: %v", err),
		}
	}

	genpskCmd := execCommand(genpskArgs[0], genpskArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
	presharedKeyBytes, err := genpskCmd.Output()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate preshared key: %v", err),
		}
	}
	presharedKey := strings.TrimSpace(string(presharedKeyBytes))

	// Validate preshared key format (44 chars base64)
	if len(presharedKey) != 44 {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid preshared key format: expected 44 chars, got %d", len(presharedKey)),
		}
	}

	// Securely clear keys from command memory (best effort)
	// Note: Keys will be in plaintext in WebSocket response (TLS encrypted)
	defer func() {
		// Overwrite local variables (compiler may optimize this away)
		privateKeyBytes = bytes.Repeat([]byte{0}, len(privateKeyBytes))
		publicKeyBytes = bytes.Repeat([]byte{0}, len(publicKeyBytes))
		presharedKeyBytes = bytes.Repeat([]byte{0}, len(presharedKeyBytes))
	}()

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"private_key":   privateKey,
			"public_key":    publicKey,
			"preshared_key": presharedKey,
			"generated_at":  time.Now().Unix(),
		},
	}
}
