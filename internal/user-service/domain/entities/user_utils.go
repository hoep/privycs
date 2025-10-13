package entities

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
)

// Helper functions

func generateUserID(email string) UserID {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Crypto random failure is critical - panic is appropriate here
		panic(fmt.Sprintf("CRITICAL: Failed to generate secure random UserID: %v", err))
	}
	return UserID(fmt.Sprintf("user_%s_%s",
		strings.Split(email, "@")[0],
		base64.RawURLEncoding.EncodeToString(b)[:8]))
}

func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

func isValidUsername(username string) bool {
	pattern := `^[a-zA-Z0-9_-]{3,32}$`
	matched, _ := regexp.MatchString(pattern, username)
	return matched
}

func isValidUserStatus(status UserStatus) bool {
	switch status {
	case UserStatusActive, UserStatusInactive, UserStatusSuspended, UserStatusDeleted, UserStatusPending:
		return true
	default:
		return false
	}
}

func isValidMFAType(mfaType MFAType) bool {
	switch mfaType {
	case MFATypeNone, MFATypeTOTP, MFATypeWebAuthn, MFATypeSMS, MFATypeEmail:
		return true
	default:
		return false
	}
}
