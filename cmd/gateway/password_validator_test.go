package main

import (
	"strings"
	"testing"
	"unicode"
)

// TestPVNewPasswordValidatorDefaults pins the default requirement set returned
// by NewPasswordValidator. These defaults drive every other behavior in the
// validator, so they are asserted explicitly.
func TestPVNewPasswordValidatorDefaults(t *testing.T) {
	t.Parallel()
	pv := NewPasswordValidator()
	if pv == nil {
		t.Fatal("NewPasswordValidator returned nil")
	}
	req := pv.requirements
	if req.MinLength != 12 {
		t.Errorf("MinLength = %d, want 12", req.MinLength)
	}
	if req.MaxLength != 128 {
		t.Errorf("MaxLength = %d, want 128", req.MaxLength)
	}
	if !req.RequireUppercase || !req.RequireLowercase || !req.RequireNumbers || !req.RequireSymbols {
		t.Errorf("expected all char-class requirements true, got %+v", req)
	}
	if len(pv.commonPasswords) == 0 {
		t.Error("expected a non-empty common-password blocklist")
	}
}

// containsErr reports whether the result carries an error whose text contains
// substr (case-sensitive substring match against each error message).
func containsErr(result *PasswordValidationResult, substr string) bool {
	for _, e := range result.Errors {
		if strings.Contains(e, substr) {
			return true
		}
	}
	return false
}

// TestPVValidatePassword exercises ValidatePassword across the major branches:
// length floor/ceiling, each missing character class, common-password match,
// sequential and repeating patterns, and the score/strength mapping.
func TestPVValidatePassword(t *testing.T) {
	t.Parallel()
	pv := NewPasswordValidator()

	cases := []struct {
		name         string
		password     string
		wantValid    bool
		wantScore    int
		wantStrength string
		// errSubstr, if non-empty, must appear in at least one error message.
		errSubstr string
		// noErrSubstr, if non-empty, must NOT appear in any error message.
		noErrSubstr string
	}{
		{
			// 12 chars, all four classes, no sequential/repeat, not common.
			// Score: 20 + 15*4 = 80 -> strong, valid.
			name:         "valid minimum-length strong password",
			password:     "Gxr%Tplmv8Qk",
			wantValid:    true,
			wantScore:    80,
			wantStrength: "strong",
		},
		{
			// 16 chars adds +10 -> 90, still capped behavior, strong.
			name:         "valid 16-char gets length bonus",
			password:     "Gxr%Tplmv8QkWzb#",
			wantValid:    true,
			wantScore:    90,
			wantStrength: "strong",
		},
		{
			// 20 chars adds +10 and +10 -> 80+20 = 100, strong.
			name:         "valid 20-char gets both length bonuses",
			password:     "Gxr%Tplmv8QkWzb#Hjp7",
			wantValid:    true,
			wantScore:    100,
			wantStrength: "strong",
		},
		{
			// Empty: too short, missing all classes. Score stays 0 -> weak.
			name:         "empty password",
			password:     "",
			wantValid:    false,
			wantScore:    0,
			wantStrength: "weak",
			errSubstr:    "at least 12 characters",
		},
		{
			// 11 chars but otherwise complete: only the length rule fails.
			// Score: missing length-bonus(20) -> 15*4 = 60 -> good.
			name:         "one below min length",
			password:     "Gxr%Tplmv8Q",
			wantValid:    false,
			wantScore:    60,
			wantStrength: "good",
			errSubstr:    "at least 12 characters",
		},
		{
			// Missing uppercase only. Score 20 + 15*3 = 65 -> good.
			name:         "missing uppercase",
			password:     "gxr%tplmv8qk",
			wantValid:    false,
			wantScore:    65,
			wantStrength: "good",
			errSubstr:    "uppercase",
		},
		{
			// Missing lowercase only. Score 20 + 15*3 = 65 -> good.
			name:         "missing lowercase",
			password:     "GXR%TPLMV8QK",
			wantValid:    false,
			wantScore:    65,
			wantStrength: "good",
			errSubstr:    "lowercase",
		},
		{
			// Missing numbers only. Score 20 + 15*3 = 65 -> good.
			name:         "missing numbers",
			password:     "Gxr%TplmvWQk",
			wantValid:    false,
			wantScore:    65,
			wantStrength: "good",
			errSubstr:    "number",
		},
		{
			// Missing symbols only. Score 20 + 15*3 = 65 -> good.
			name:         "missing symbols",
			password:     "GxrZTplmv8Qk",
			wantValid:    false,
			wantScore:    65,
			wantStrength: "good",
			errSubstr:    "special character",
		},
		{
			// Common substring "password" present (case-insensitive).
			name:        "contains common password substring",
			password:    "MyPassword99#X",
			wantValid:   false,
			errSubstr:   "too common",
			noErrSubstr: "uppercase",
		},
		{
			// Sequential "123" present -> adds an error + -10 score but is NOT
			// invalidating: the password still satisfies every requirement, so
			// Valid stays true. Score: 20 + 15*4 - 10 = 70 -> good.
			name:         "sequential digits flagged but still valid",
			password:     "Gxr%Tplmv123Qk",
			wantValid:    true,
			wantScore:    70,
			wantStrength: "good",
			errSubstr:    "sequential",
		},
		{
			// Repeating "aaa" present -> adds an error + -10 score but is NOT
			// invalidating. Score: 20 + 15*4 - 10 = 70 -> good.
			name:         "repeating chars flagged but still valid",
			password:     "Gxraaa%Tplmv8Qk",
			wantValid:    true,
			wantScore:    70,
			wantStrength: "good",
			errSubstr:    "repeating",
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := pv.ValidatePassword(c.password)
			if got.Valid != c.wantValid {
				t.Errorf("Valid = %v, want %v (errors: %v)", got.Valid, c.wantValid, got.Errors)
			}
			// Score/strength are only asserted when an exact value was specified.
			if c.wantScore != 0 || c.wantStrength != "" {
				if c.wantScore != 0 && got.Score != c.wantScore {
					t.Errorf("Score = %d, want %d", got.Score, c.wantScore)
				}
				if c.wantStrength != "" && got.Strength != c.wantStrength {
					t.Errorf("Strength = %q, want %q (score %d)", got.Strength, c.wantStrength, got.Score)
				}
			}
			if c.errSubstr != "" && !containsErr(got, c.errSubstr) {
				t.Errorf("expected an error containing %q, got %v", c.errSubstr, got.Errors)
			}
			if c.noErrSubstr != "" && containsErr(got, c.noErrSubstr) {
				t.Errorf("did not expect an error containing %q, got %v", c.noErrSubstr, got.Errors)
			}
			// Score must always be clamped into [0,100].
			if got.Score < 0 || got.Score > 100 {
				t.Errorf("Score %d out of bounds [0,100]", got.Score)
			}
			// Requirements must always echo the validator's configuration.
			if got.Requirements != pv.requirements {
				t.Errorf("Requirements = %+v, want %+v", got.Requirements, pv.requirements)
			}
		})
	}
}

// TestPVValidatePasswordOverMaxLength verifies the upper length bound: a
// password longer than MaxLength is rejected with the corresponding error.
func TestPVValidatePasswordOverMaxLength(t *testing.T) {
	t.Parallel()
	pv := NewPasswordValidator()
	// 132 chars: starts with required classes so only the max-length rule trips.
	long := "Aa1#" + strings.Repeat("Qx7r", 32) // 4 + 128 = 132 > 128
	got := pv.ValidatePassword(long)
	if got.Valid {
		t.Errorf("expected over-max password to be invalid")
	}
	if !containsErr(got, "must not exceed 128 characters") {
		t.Errorf("expected max-length error, got %v", got.Errors)
	}
}

// TestPVValidatePasswordScorePenalties documents the exact score arithmetic for
// a weak password that trips both pattern penalties.
//
// "aaa123": 6 chars (no length bonus), hasLower(+15), hasNumber(+15) = 30 base.
// Sequential "123" (-10) and repeating "aaa" (-10) -> 30 - 20 = 10. Not common.
func TestPVValidatePasswordScorePenalties(t *testing.T) {
	t.Parallel()
	pv := NewPasswordValidator()
	got := pv.ValidatePassword("aaa123")
	if got.Score != 10 {
		t.Errorf("Score = %d, want 10", got.Score)
	}
	if got.Strength != "weak" {
		t.Errorf("Strength = %q, want weak", got.Strength)
	}
	if !containsErr(got, "sequential") {
		t.Errorf("expected sequential-pattern error, got %v", got.Errors)
	}
	if !containsErr(got, "repeating") {
		t.Errorf("expected repeating-char error, got %v", got.Errors)
	}
}

// TestPVHasSequentialChars pins the sequential-pattern detector. Patterns are
// matched case-insensitively against an explicit table of triplets/keyboard
// runs.
func TestPVHasSequentialChars(t *testing.T) {
	t.Parallel()
	pv := NewPasswordValidator()
	cases := []struct {
		name     string
		password string
		want     bool
	}{
		{"digit run 123", "xx123yy", true},
		{"digit run 890", "z890z", true},
		{"alpha run abc", "QabcQ", true},
		{"alpha run xyz", "..xyz..", true},
		{"keyboard qwerty", "myQWERTYpass", true},
		{"keyboard asdf", "asdfgg", true},
		{"keyboard zxcv", "ZXCVbnm", true},
		{"case-insensitive ABC", "ABC", true},
		{"no sequence", "Gx9#Tp%mWk", false},
		{"empty", "", false},
		{"non-contiguous 1a2b3c", "1a2b3c", false},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := pv.hasSequentialChars(c.password); got != c.want {
				t.Errorf("hasSequentialChars(%q) = %v, want %v", c.password, got, c.want)
			}
		})
	}
}

// TestPVHasRepeatingChars pins the "three identical in a row" detector,
// including the boundary where only two repeat.
func TestPVHasRepeatingChars(t *testing.T) {
	t.Parallel()
	pv := NewPasswordValidator()
	cases := []struct {
		name     string
		password string
		want     bool
	}{
		{"three a's", "aaa", true},
		{"three in the middle", "xQ111ml", true},
		{"only two in a row", "aa", false},
		{"two pairs not triple", "aabb", false},
		{"empty", "", false},
		{"single char", "a", false},
		{"two chars", "ab", false},
		{"triple at end", "xyzooo", true},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := pv.hasRepeatingChars(c.password); got != c.want {
				t.Errorf("hasRepeatingChars(%q) = %v, want %v", c.password, got, c.want)
			}
		})
	}
}

// TestPVGetRandomInt verifies the cryptographic integer helper: it errors on
// non-positive bounds and otherwise returns a value in [0, max).
func TestPVGetRandomInt(t *testing.T) {
	t.Parallel()
	pv := NewPasswordValidator()

	if _, err := pv.getRandomInt(0); err == nil {
		t.Error("getRandomInt(0) expected error, got nil")
	}
	if _, err := pv.getRandomInt(-5); err == nil {
		t.Error("getRandomInt(-5) expected error, got nil")
	}

	for _, max := range []int{1, 2, 10, 26, 95} {
		for i := 0; i < 200; i++ {
			n, err := pv.getRandomInt(max)
			if err != nil {
				t.Fatalf("getRandomInt(%d) unexpected error: %v", max, err)
			}
			if n < 0 || n >= max {
				t.Fatalf("getRandomInt(%d) = %d, out of range [0,%d)", max, n, max)
			}
		}
	}
}

// TestPVGetRandomChar verifies the char helper: empty charset errors, and a
// returned byte is always a member of the supplied charset.
func TestPVGetRandomChar(t *testing.T) {
	t.Parallel()
	pv := NewPasswordValidator()

	if _, err := pv.getRandomChar(""); err == nil {
		t.Error("getRandomChar(\"\") expected error, got nil")
	}

	charset := "abcXYZ0!@"
	for i := 0; i < 300; i++ {
		b, err := pv.getRandomChar(charset)
		if err != nil {
			t.Fatalf("getRandomChar unexpected error: %v", err)
		}
		if !strings.ContainsRune(charset, rune(b)) {
			t.Fatalf("getRandomChar returned %q not in charset %q", string(b), charset)
		}
	}
}

// classesIn reports which character classes appear in s, mirroring the
// classification logic in ValidatePassword.
func classesIn(s string) (upper, lower, number, symbol bool) {
	for _, r := range s {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsNumber(r):
			number = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			symbol = true
		}
	}
	return
}

// TestPVGenerateSecurePassword checks length clamping and that generated
// passwords satisfy every required character class.
func TestPVGenerateSecurePassword(t *testing.T) {
	t.Parallel()
	pv := NewPasswordValidator()

	t.Run("length below min is clamped up to MinLength", func(t *testing.T) {
		t.Parallel()
		pw, err := pv.GenerateSecurePassword(4)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(pw) != pv.requirements.MinLength {
			t.Errorf("len = %d, want clamped to MinLength %d", len(pw), pv.requirements.MinLength)
		}
	})

	t.Run("length above max is clamped down to MaxLength", func(t *testing.T) {
		t.Parallel()
		pw, err := pv.GenerateSecurePassword(1000)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(pw) != pv.requirements.MaxLength {
			t.Errorf("len = %d, want clamped to MaxLength %d", len(pw), pv.requirements.MaxLength)
		}
	})

	t.Run("requested length within range is honored", func(t *testing.T) {
		t.Parallel()
		pw, err := pv.GenerateSecurePassword(24)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(pw) != 24 {
			t.Errorf("len = %d, want 24", len(pw))
		}
	})

	t.Run("contains every required class", func(t *testing.T) {
		t.Parallel()
		// Repeat to guard against rare class-omission in the random fill.
		for i := 0; i < 50; i++ {
			pw, err := pv.GenerateSecurePassword(16)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			up, lo, num, sym := classesIn(pw)
			if !up || !lo || !num || !sym {
				t.Fatalf("generated %q missing a class (upper=%v lower=%v number=%v symbol=%v)", pw, up, lo, num, sym)
			}
		}
	})
}

// TestPVGenerateSecurePasswordNoRequiredClasses covers the branch where the
// validator requires no specific classes: the charset is built purely from the
// random-fill loop, so the empty-charset guard in getRandomChar triggers.
func TestPVGenerateSecurePasswordNoRequiredClasses(t *testing.T) {
	t.Parallel()
	pv := &PasswordValidator{
		requirements: PasswordRequirements{
			MinLength: 8,
			MaxLength: 64,
			// all Require* false
		},
	}
	_, err := pv.GenerateSecurePassword(16)
	// With no required classes, charset is empty when the fill loop starts,
	// so getRandomChar("") returns an "empty charset" error.
	if err == nil {
		t.Error("expected error generating with empty charset, got nil")
	}
}
