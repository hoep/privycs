package services

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Connect-client JWT token helpers, extracted from cmd/gateway's
// connect_enrollment_api.go. Pure token codecs: the signing secret is passed in
// per call (no key-store access, no Gateway state), so they live in the tested
// service layer. The enrollment handlers keep the impure parts (reading the
// configured secret, the DB peer lookup, key encryption).

// IssueConnectJWT signs a long-lived (1 year) connect-client JWT carrying the
// peer and agent identity, using HS256 with the given secret.
func IssueConnectJWT(peerID int, agentID, jwtSecret string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"peer_id":  peerID,
		"agent_id": agentID,
		"iss":      "privycs-gateway",
		"iat":      now.Unix(),
		"exp":      now.Add(365 * 24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

// ExtractPeerIDFromJWT extracts peer_id from an UNVERIFIED JWT (signature not
// checked). Callers that need authenticity must also call VerifyConnectJWT.
func ExtractPeerIDFromJWT(tokenString string) (int, error) {
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	claims := jwt.MapClaims{}
	_, _, err := parser.ParseUnverified(tokenString, claims)
	if err != nil {
		return 0, fmt.Errorf("failed to parse JWT: %w", err)
	}
	peerIDFloat, ok := claims["peer_id"].(float64)
	if !ok {
		return 0, fmt.Errorf("JWT missing peer_id claim")
	}
	return int(peerIDFloat), nil
}

// VerifyConnectJWT verifies a connect-client JWT signature, rejecting any
// non-HMAC signing method.
func VerifyConnectJWT(tokenString, jwtSecret string) error {
	_, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})
	return err
}
