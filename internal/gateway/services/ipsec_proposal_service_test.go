package services

import "testing"

func TestParseProposalForApple(t *testing.T) {
	cases := []struct {
		name       string
		in         string
		enc, integ string
		dh         int
	}{
		{"empty -> defaults", "", "AES-256", "SHA2-256", 14},
		{"unknown -> defaults", "garbage", "AES-256", "SHA2-256", 14},
		{"gcm256 sha384 ecp384", "aes256gcm16-sha384-ecp384", "AES-256-GCM", "SHA2-384", 20},
		{"aes256cbc sha512 modp4096", "aes256cbc-sha512-modp4096", "AES-256", "SHA2-512", 16},
		{"aes128gcm sha256 ecp256", "aes128gcm16-sha256-ecp256", "AES-128-GCM", "SHA2-256", 19},
		{"chacha sha1 curve25519", "chacha20poly1305-sha1-curve25519", "ChaCha20Poly1305", "SHA1-96", 31},
		{"ecp521", "aes256-sha512-ecp521", "AES-256", "SHA2-512", 21},
		{"modp3072 -> group15", "aes256-sha256-modp3072", "AES-256", "SHA2-256", 15},
		// Only the first comma-separated proposal is parsed.
		{"first-of-list wins", "aes128-sha1-ecp256,aes256gcm16-sha384-ecp384", "AES-128", "SHA1-96", 19},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			enc, integ, dh := ParseProposalForApple(c.in)
			if enc != c.enc || integ != c.integ || dh != c.dh {
				t.Errorf("ParseProposalForApple(%q) = (%q,%q,%d), want (%q,%q,%d)", c.in, enc, integ, dh, c.enc, c.integ, c.dh)
			}
		})
	}
}

func TestParseProposalForWindows(t *testing.T) {
	cases := []struct {
		name                              string
		in                                string
		auth, cipher, encM, intC, dh, pfs string
	}{
		{"empty -> defaults", "",
			"GCMAES256", "GCMAES256", "GCMAES256", "SHA384", "ECP384", "ECP384"},
		// GCM cipher forces authTransform == cipherTransform (regardless of hash).
		{"gcm256 forces auth=cipher", "aes256gcm16-sha384-ecp384",
			"GCMAES256", "GCMAES256", "GCMAES256", "SHA384", "ECP384", "ECP384"},
		// CBC (non-GCM) keeps a separate authTransform from the hash mapping.
		{"cbc sha256 modp2048", "aes256cbc-sha256-modp2048",
			"SHA256128", "AES256", "AES256", "SHA256", "Group14", "PFS2048"},
		{"cbc sha1 modp4096", "aes256cbc-sha1-modp4096",
			"SHA196", "AES256", "AES256", "SHA1", "Group24", "PFS24"},
		{"aes128 sha384 ecp256", "aes128-sha384-ecp256",
			"SHA256128", "AES128", "AES128", "SHA384", "ECP256", "ECP256"},
		// modp3072 falls back to Group14 (Windows has no Group15).
		{"modp3072 fallback", "aes256cbc-sha256-modp3072",
			"SHA256128", "AES256", "AES256", "SHA256", "Group14", "PFS2048"},
		// gcm128 also forces auth=cipher.
		{"gcm128 forces auth=cipher", "aes128gcm16-sha256-ecp256",
			"GCMAES128", "GCMAES128", "GCMAES128", "SHA256", "ECP256", "ECP256"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			auth, cipher, encM, intC, dh, pfs := ParseProposalForWindows(c.in)
			if auth != c.auth || cipher != c.cipher || encM != c.encM || intC != c.intC || dh != c.dh || pfs != c.pfs {
				t.Errorf("ParseProposalForWindows(%q) = (%q,%q,%q,%q,%q,%q), want (%q,%q,%q,%q,%q,%q)",
					c.in, auth, cipher, encM, intC, dh, pfs, c.auth, c.cipher, c.encM, c.intC, c.dh, c.pfs)
			}
		})
	}
}
