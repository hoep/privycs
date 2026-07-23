package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// agentJWTClaims mirrors cmd/gateway/enrollment_service.go AgentJWTClaims so the
// tokens this harness mints validate against the gateway's ValidateAgentJWT
// (HS256 over the per-agent jwt_secret). Uses golang-jwt/jwt/v4 to match the
// gateway signer's import (see go.mod).
type agentJWTClaims struct {
	AgentID  string `json:"agent_id"`
	Location string `json:"location,omitempty"`
	jwt.RegisteredClaims
}

// mintAgentJWT signs an HS256 JWT for the given agent using its per-agent
// secret. Claims match the gateway's issueAgentJWT (agent_id + Subject + Issuer
// "privycs-gateway"), so the gateway accepts the token as if it had issued it.
func mintAgentJWT(agentID, location, jwtSecret string) (string, error) {
	if jwtSecret == "" {
		return "", fmt.Errorf("empty jwt_secret for agent %s", agentID)
	}
	now := time.Now()
	claims := agentJWTClaims{
		AgentID:  agentID,
		Location: location,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   agentID,
			IssuedAt:  jwt.NewNumericDate(now.Add(-1 * time.Minute)),
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
			Issuer:    "privycs-gateway",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT for %s: %w", agentID, err)
	}
	return signed, nil
}

// loadSecrets reads the agent_id -> jwt_secret map produced by the seed script.
// Supports two formats, auto-detected by content:
//   - JSON object: {"loadtest-agent-0001": "<secret>", ...}
//   - CSV: one "agent_id,jwt_secret" line per row (a header line whose second
//     column is literally "jwt_secret" is skipped).
func loadSecrets(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path) // #nosec G304 -- operator-supplied loadtest secrets file
	if err != nil {
		return nil, fmt.Errorf("read secrets file %q: %w", path, err)
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, fmt.Errorf("secrets file %q is empty", path)
	}

	secrets := make(map[string]string)
	if trimmed[0] == '{' {
		if err := json.Unmarshal([]byte(trimmed), &secrets); err != nil {
			return nil, fmt.Errorf("parse JSON secrets file %q: %w", path, err)
		}
	} else {
		scanner := bufio.NewScanner(strings.NewReader(trimmed))
		lineNo := 0
		for scanner.Scan() {
			lineNo++
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, ",", 2)
			if len(parts) != 2 {
				return nil, fmt.Errorf("malformed CSV at line %d of %q: expected agent_id,jwt_secret", lineNo, path)
			}
			id := strings.TrimSpace(parts[0])
			secret := strings.TrimSpace(parts[1])
			if id == "agent_id" && secret == "jwt_secret" {
				continue // header row
			}
			if id == "" || secret == "" {
				return nil, fmt.Errorf("empty field in CSV at line %d of %q", lineNo, path)
			}
			secrets[id] = secret
		}
		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("scan CSV secrets file %q: %w", path, err)
		}
	}

	if len(secrets) == 0 {
		return nil, fmt.Errorf("no agent credentials found in secrets file %q", path)
	}
	return secrets, nil
}
