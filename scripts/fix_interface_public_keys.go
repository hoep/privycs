package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	_ "github.com/lib/pq"
)

// fixInterfacePublicKeys repairs interfaces with missing public keys
// by decrypting their private keys and deriving the public keys
func main() {
	// Database connection
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://privycs:privycs@localhost:5432/privycs?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Get master key from environment
	masterKey := os.Getenv("GATEWAY_MASTER_KEY")
	if masterKey == "" {
		log.Fatal("GATEWAY_MASTER_KEY environment variable not set")
	}

	// Create AgentKeyManager
	getDB := func() *sql.DB { return db }
	keyManager := NewAgentKeyManager(getDB, masterKey)

	// Find all interfaces with empty public keys
	query := `
		SELECT id, interface_name, agent_id, private_key_encrypted
		FROM wireguard_interfaces
		WHERE public_key IS NULL OR public_key = ''
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Fatalf("Failed to query interfaces: %v", err)
	}
	defer rows.Close()

	fixedCount := 0
	for rows.Next() {
		var id int
		var interfaceName string
		var agentID string
		var privateKeyEncrypted string

		if err := rows.Scan(&id, &interfaceName, &agentID, &privateKeyEncrypted); err != nil {
			log.Printf("Failed to scan row: %v", err)
			continue
		}

		log.Printf("Processing interface %s (ID: %d, Agent: %s)", interfaceName, id, agentID)

		// Decrypt private key with Agent Key
		privateKey, err := keyManager.DecryptWithAgentKey(agentID, privateKeyEncrypted)
		if err != nil {
			log.Printf("Failed to decrypt private key for %s: %v", interfaceName, err)
			continue
		}

		// Derive public key using wg pubkey
		publicKey, err := derivePublicKey(privateKey)
		if err != nil {
			log.Printf("Failed to derive public key for %s: %v", interfaceName, err)
			continue
		}

		log.Printf("Derived public key for %s: %s", interfaceName, publicKey)

		// Update database
		updateQuery := `UPDATE wireguard_interfaces SET public_key = $1 WHERE id = $2`
		_, err = db.Exec(updateQuery, publicKey, id)
		if err != nil {
			log.Printf("Failed to update public key for %s: %v", interfaceName, err)
			continue
		}

		log.Printf("✓ Fixed interface %s (ID: %d)", interfaceName, id)
		fixedCount++
	}

	if err := rows.Err(); err != nil {
		log.Fatalf("Error iterating rows: %v", err)
	}

	log.Printf("\n=== Summary ===")
	log.Printf("Fixed %d interface(s) with missing public keys", fixedCount)
}

// derivePublicKey derives a WireGuard public key from a private key
func derivePublicKey(privateKey string) (string, error) {
	// Create command: echo '<privatekey>' | wg pubkey
	cmd := exec.Command("sh", "-c", fmt.Sprintf("echo '%s' | sudo wg pubkey", privateKey))

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("wg pubkey command failed: %w", err)
	}

	publicKey := strings.TrimSpace(string(output))

	// Validate public key format (44 chars base64)
	if len(publicKey) != 44 {
		return "", fmt.Errorf("invalid public key format: expected 44 chars, got %d", len(publicKey))
	}

	return publicKey, nil
}
