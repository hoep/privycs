package main

import (
	"crypto/rand"
	"encoding/hex"
	"math/big"
	"strings"
)

// TV device-code enrollment helpers (RFC 8628, trimmed). Pure functions kept
// separate from the HTTP handlers so the code generation is unit-testable.

const (
	// tvUserCodeCharset excludes visually ambiguous characters (0/O, 1/I/L) so
	// a user typing the code off a TV screen onto a phone can't confuse them.
	tvUserCodeCharset = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
	// tvUserCodeLen is the number of significant characters (shown grouped as
	// XXXX-XXXX, i.e. 8 chars + one dash).
	tvUserCodeLen = 8
	// tvPollInterval is the minimum seconds a client must wait between polls.
	tvPollInterval = 5
	// tvExpiresInSeconds is the lifetime of a device-code handshake (10 min).
	tvExpiresInSeconds = 600
)

// generateTVUserCode returns a short, human-enterable code grouped as
// "XXXX-XXXX" drawn from the unambiguous charset using a CSPRNG with unbiased
// selection (crypto/rand.Int over the charset length, no modulo bias).
func generateTVUserCode() (string, error) {
	b := make([]byte, 0, tvUserCodeLen+1)
	max := big.NewInt(int64(len(tvUserCodeCharset)))
	for i := 0; i < tvUserCodeLen; i++ {
		if i == tvUserCodeLen/2 {
			b = append(b, '-')
		}
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b = append(b, tvUserCodeCharset[n.Int64()])
	}
	return string(b), nil
}

// generateTVDeviceCode returns an opaque 256-bit (32-byte) CSPRNG token, hex
// encoded. This is the server-side handle the TV polls with; it is never shown
// to the user.
func generateTVDeviceCode() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// normalizeTVUserCode canonicalises a user-entered code for lookup: upper-cased,
// with dashes and surrounding whitespace removed. "wdjb-mjht " -> "WDJBMJHT".
func normalizeTVUserCode(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, " ", "")
	return s
}
