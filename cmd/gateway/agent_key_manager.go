package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// AgentKeyManager handles encryption key generation and distribution for agents
type AgentKeyManager struct {
	getDB     func() *sql.DB // Function to get database connection from pool
	masterKey []byte
	// keyMu guards masterKey: a rotation replaces it while requests encrypt
	// and decrypt.
	keyMu sync.RWMutex
}

// key returns the AES-256 master key currently in use.
func (km *AgentKeyManager) key() []byte {
	km.keyMu.RLock()
	defer km.keyMu.RUnlock()
	return km.masterKey
}

// setKey switches to a new AES-256 master key.
func (km *AgentKeyManager) setKey(k []byte) {
	km.keyMu.Lock()
	defer km.keyMu.Unlock()
	km.masterKey = k
}

// keyFingerprint identifies the master key without revealing any of it.
func (km *AgentKeyManager) keyFingerprint() string {
	sum := sha256.Sum256(km.key())
	return hex.EncodeToString(sum[:8])
}

// AgentEncryptionKey represents an agent's encryption key record
type AgentEncryptionKey struct {
	ID                     int       `json:"id"`
	AgentID                string    `json:"agent_id"`
	EncryptionKeyEncrypted string    `json:"encryption_key_encrypted"`
	KeyVersion             int       `json:"key_version"`
	CreatedAt              time.Time `json:"created_at"`
	LastUsed               time.Time `json:"last_used"`
	LastRotated            time.Time `json:"last_rotated"`
	IsActive               bool      `json:"is_active"`
}

// NewAgentKeyManager creates a new agent key manager instance
func NewAgentKeyManager(getDB func() *sql.DB, masterKey string) *AgentKeyManager {
	// Derive 32-byte key from master key using SHA-256
	hash := sha256.Sum256([]byte(masterKey))

	return &AgentKeyManager{
		getDB:     getDB,
		masterKey: hash[:],
	}
}

// GetOrGenerateAgentKey retrieves or generates a unique encryption key for an agent
func (km *AgentKeyManager) GetOrGenerateAgentKey(agentID string) (string, error) {
	// Try to get existing active key
	key, err := km.getActiveKeyForAgent(agentID)
	if err == nil && key != "" {
		// Update last used timestamp
		_ = km.updateKeyLastUsed(agentID)
		return key, nil
	}

	// Generate new key if none exists
	return km.generateNewKeyForAgent(agentID)
}

// getActiveKeyForAgent retrieves the active encryption key for an agent
func (km *AgentKeyManager) getActiveKeyForAgent(agentID string) (string, error) {
	var encryptedKey string

	err := repository.NewAgentKeySQL(km.getDB()).GetActiveKeyEncryptedRow(context.Background(), agentID).Scan(&encryptedKey)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no active key found for agent %s", agentID)
		}
		return "", fmt.Errorf("failed to query agent key: %w", err)
	}

	// Decrypt the key
	decryptedKey, err := km.decryptKey(encryptedKey)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt agent key: %w", err)
	}

	return decryptedKey, nil
}

// generateNewKeyForAgent creates a new encryption key for an agent
func (km *AgentKeyManager) generateNewKeyForAgent(agentID string) (string, error) {
	// Generate 32-byte random key
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		return "", fmt.Errorf("failed to generate random key: %w", err)
	}

	// Convert to hex string for easier handling
	agentKey := hex.EncodeToString(keyBytes)

	// Encrypt the key with master key
	encryptedKey, err := km.EncryptKey(agentKey)
	if err != nil {
		return "", fmt.Errorf("failed to encrypt agent key: %w", err)
	}

	// Deactivate old keys
	err = km.deactivateOldKeys(agentID)
	if err != nil {
		logger.Warning("Failed to deactivate old keys for agent %s: %v", agentID, err)
	}

	// Store in database
	err = repository.NewAgentKeySQL(km.getDB()).InsertNewAgentKey(context.Background(), agentID, encryptedKey)
	if err != nil {
		return "", fmt.Errorf("failed to store agent key: %w", err)
	}

	// Log audit entry
	km.logKeyAction(agentID, "created", 0, map[string]interface{}{
		"generated_at": time.Now(),
		"key_length":   len(agentKey),
	})

	logger.Info("Generated new encryption key for agent %s", agentID)
	return agentKey, nil
}

// EncryptKey encrypts a key using the master key (public for peer key import)
func (km *AgentKeyManager) EncryptKey(plainKey string) (string, error) {
	block, err := aes.NewCipher(km.key())
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plainKey), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decryptKey decrypts a key using the master key
func (km *AgentKeyManager) decryptKey(encryptedKey string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedKey)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	block, err := aes.NewCipher(km.key())
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	return string(plaintext), nil
}

// DecryptWithAgentKey decrypts data that was encrypted with the agent's encryption key
// This is used for WireGuard keys that were encrypted by the Agent before sending to Gateway
func (km *AgentKeyManager) DecryptWithAgentKey(agentID string, encryptedData string) (string, error) {
	if encryptedData == "" {
		return "", nil
	}

	// Get the agent's encryption key (decrypted)
	agentKey, err := km.GetOrGenerateAgentKey(agentID)
	if err != nil {
		return "", fmt.Errorf("failed to get agent key: %w", err)
	}

	// Convert hex agent key to bytes (agent key is 64 hex chars = 32 bytes)
	agentKeyBytes := make([]byte, 32)
	for i := 0; i < 32; i++ {
		var b byte
		if _, err := fmt.Sscanf(agentKey[i*2:i*2+2], "%02x", &b); err != nil {
			return "", fmt.Errorf("failed to decode hex agent key at position %d: %w", i, err)
		}
		agentKeyBytes[i] = b
	}

	// Decode base64 encrypted data
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	// Create AES cipher with agent key
	block, err := aes.NewCipher(agentKeyBytes)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	// Extract nonce and ciphertext
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// Decrypt
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt with agent key: %w", err)
	}

	return string(plaintext), nil
}

// decryptSecretStrict opens a stored secret (interface private key, peer PSK)
// that is either a master-key or an agent-key envelope. Unlike
// decryptKeyMaterial it returns an error when no key opens it, so a caller
// that renders a WireGuard config can refuse to deploy one without keys.
func (km *AgentKeyManager) decryptSecretStrict(agentID, stored string) (string, error) {
	if km == nil {
		return "", fmt.Errorf("no key manager")
	}
	if dec, err := km.decryptKey(stored); err == nil {
		return dec, nil
	}
	if km.getDB == nil || km.getDB() == nil {
		return "", fmt.Errorf("master key does not open the secret and no DB is available for agent keys")
	}
	dec, err := km.DecryptWithAnyAgentKey(agentID, stored)
	if err != nil {
		return "", err
	}
	if dec == "" {
		return "", fmt.Errorf("secret of agent %s decrypted to an empty value", agentID)
	}
	return dec, nil
}

// DecryptWithAnyAgentKey tries decryption with ALL agent keys (active and inactive).
// Used during migration when the source agent's key may have been deactivated.
func (km *AgentKeyManager) DecryptWithAnyAgentKey(agentID string, encryptedData string) (string, error) {
	if encryptedData == "" {
		return "", nil
	}

	// Query all keys for this agent (active and inactive)
	rows, err := repository.NewAgentKeySQL(km.getDB()).ListAllAgentKeysRows(context.Background(), agentID)
	if err != nil {
		return "", fmt.Errorf("failed to query agent keys: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var encryptedKey string
		if err := rows.Scan(&encryptedKey); err != nil {
			continue
		}
		// Decrypt the agent key with master key
		agentKey, err := km.decryptKey(encryptedKey)
		if err != nil {
			continue
		}
		if len(agentKey) != 64 {
			continue
		}
		// Try to decrypt data with this agent key
		agentKeyBytes := make([]byte, 32)
		for i := 0; i < 32; i++ {
			_, _ = fmt.Sscanf(agentKey[i*2:i*2+2], "%02x", &agentKeyBytes[i])
		}

		ciphertext, err := base64.StdEncoding.DecodeString(encryptedData)
		if err != nil {
			continue
		}
		block, err := aes.NewCipher(agentKeyBytes)
		if err != nil {
			continue
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			continue
		}
		nonceSize := gcm.NonceSize()
		if len(ciphertext) < nonceSize {
			continue
		}
		nonce, ct := ciphertext[:nonceSize], ciphertext[nonceSize:]
		plaintext, err := gcm.Open(nil, nonce, ct, nil)
		if err != nil {
			continue // Try next key
		}
		return string(plaintext), nil
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("failed to query agent keys: %w", err)
	}

	return "", fmt.Errorf("failed to decrypt with any agent key for %s", agentID)
}

// EncryptWithAgentKey encrypts plaintext data using the specified agent's active encryption key.
// Used during cross-agent clone to re-encrypt keys for the target agent.
func (km *AgentKeyManager) EncryptWithAgentKey(agentID string, plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}

	agentKey, err := km.GetOrGenerateAgentKey(agentID)
	if err != nil {
		return "", fmt.Errorf("failed to get agent key for %s: %w", agentID, err)
	}

	agentKeyBytes, err := hex.DecodeString(agentKey)
	if err != nil || len(agentKeyBytes) != 32 {
		return "", fmt.Errorf("invalid agent key format for %s", agentID)
	}

	block, err := aes.NewCipher(agentKeyBytes)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// ReEncryptForAgent decrypts data encrypted with sourceAgentID's key and re-encrypts
// it with targetAgentID's key. Returns the re-encrypted value.
// This is essential for cross-agent clones so that the target agent can decrypt the keys.
func (km *AgentKeyManager) ReEncryptForAgent(sourceAgentID, targetAgentID, encryptedData string) (string, error) {
	if encryptedData == "" {
		return "", nil
	}

	// Step 1: Decrypt with source agent key (try all versions)
	plaintext, err := km.DecryptWithAnyAgentKey(sourceAgentID, encryptedData)
	if err != nil {
		// Fallback: try master key
		plaintext, err = km.decryptKey(encryptedData)
		if err != nil {
			return "", fmt.Errorf("cannot decrypt with source agent %s or master key: %w", sourceAgentID, err)
		}
	}

	// Step 2: Re-encrypt with target agent key
	reEncrypted, err := km.EncryptWithAgentKey(targetAgentID, plaintext)
	if err != nil {
		return "", fmt.Errorf("cannot encrypt for target agent %s: %w", targetAgentID, err)
	}

	return reEncrypted, nil
}

// updateKeyLastUsed updates the last used timestamp for an agent's key
func (km *AgentKeyManager) updateKeyLastUsed(agentID string) error {
	err := repository.NewAgentKeySQL(km.getDB()).UpdateKeyLastUsed(context.Background(), agentID)
	if err != nil {
		logger.Warning("Failed to update last_used for agent %s: %v", agentID, err)
	}

	return err
}

// deactivateOldKeys deactivates old keys for an agent
func (km *AgentKeyManager) deactivateOldKeys(agentID string) error {
	return repository.NewAgentKeySQL(km.getDB()).DeactivateOldKeys(context.Background(), agentID)
}

// logKeyAction logs key management actions for audit trail
func (km *AgentKeyManager) logKeyAction(agentID, action string, keyVersion int, details map[string]interface{}) {
	detailsJSON := ""
	if len(details) > 0 {
		// Simple JSON creation for basic types
		detailsJSON = "{"
		first := true
		for k, v := range details {
			if !first {
				detailsJSON += ","
			}
			detailsJSON += fmt.Sprintf(`"%s":"%v"`, k, v)
			first = false
		}
		detailsJSON += "}"
	}

	err := repository.NewAgentKeySQL(km.getDB()).InsertKeyAudit(context.Background(), agentID, action, keyVersion, detailsJSON)
	if err != nil {
		logger.Warning("Failed to log key action for agent %s: %v", agentID, err)
	}
}

// RotateAgentKey rotates the encryption key for an agent
func (km *AgentKeyManager) RotateAgentKey(agentID string) (string, error) {
	logger.Info("Rotating encryption key for agent %s", agentID)

	// Generate new key (this automatically deactivates old ones)
	newKey, err := km.generateNewKeyForAgent(agentID)
	if err != nil {
		return "", fmt.Errorf("failed to rotate key for agent %s: %w", agentID, err)
	}

	// Log rotation
	km.logKeyAction(agentID, "rotated", 0, map[string]interface{}{
		"rotated_at": time.Now(),
		"reason":     "manual_rotation",
	})

	return newKey, nil
}

// GetAgentKeyStats returns statistics about agent keys
func (km *AgentKeyManager) GetAgentKeyStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	akRepo := repository.NewAgentKeySQL(km.getDB())

	// Total active keys
	var totalActive int
	err := akRepo.CountActiveKeysRow(context.Background()).Scan(&totalActive)
	if err != nil {
		return nil, fmt.Errorf("failed to get active key count: %w", err)
	}
	stats["total_active_keys"] = totalActive

	// Total agents with keys
	var totalAgents int
	err = akRepo.CountActiveKeyAgentsRow(context.Background()).Scan(&totalAgents)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent count: %w", err)
	}
	stats["total_agents_with_keys"] = totalAgents

	// Keys created today
	var keysToday int
	err = akRepo.CountKeysTodayRow(context.Background()).Scan(&keysToday)
	if err != nil {
		return nil, fmt.Errorf("failed to get today's key count: %w", err)
	}
	stats["keys_created_today"] = keysToday

	return stats, nil
}
