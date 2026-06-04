package services

import "crypto/rand"

// RandomPKCS12Password returns a 12-character password for a PKCS#12 (.p12)
// bundle export, drawn from a 54-character ambiguity-free alphabet (no
// I/O/0/1/l) using crypto/rand. Extracted verbatim from cmd/gateway's
// ipsec_mobile_profiles_api.go.
//
// NOTE: the index is `b % len(alphabet)`, which carries a small modulo bias
// (256 is not a multiple of 54); this is the original behavior, preserved
// verbatim -- the password is a short-lived export wrapper, not long-term key
// material, so the bias is immaterial here.
func RandomPKCS12Password() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghjkmnpqrstuvwxyz23456789"
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i, b := range buf {
		buf[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(buf), nil
}
