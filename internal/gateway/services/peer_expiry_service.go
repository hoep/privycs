package services

import "time"

// MinExpiresAtLeadTime is the minimum lead time a peer expiry (expires_at) must
// have over "now". Matches the original inline 15-minute guard in
// HandleUpdatePeer.
const MinExpiresAtLeadTime = 15 * time.Minute

// ValidateExpiresAtFuture rejects an expires_at that is less than 15 minutes in
// the future relative to now. A nil expiresAt is always valid (there is no
// expiry change to validate), so the handler's surrounding ClearExpiry /
// ExpiresAt branching is preserved byte-for-byte. now is injected to keep the
// check deterministically testable without mocking the clock.
func ValidateExpiresAtFuture(expiresAt *time.Time, now time.Time) *ValidationError {
	if expiresAt != nil && expiresAt.Before(now.Add(MinExpiresAtLeadTime)) {
		return &ValidationError{Msg: "expires_at must be at least 15 minutes in the future"}
	}
	return nil
}
