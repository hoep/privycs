package services

import "testing"

// Characterization tests for the compliance validators, capturing their ACTUAL
// behavior (golden values taken from the original cmd/gateway code before
// extraction) -- including the over-matching quirks. These PIN current behavior;
// they are not an endorsement of the heuristics.
func TestComplianceValidators(t *testing.T) {
	t.Run("NoHardcodedValues", func(t *testing.T) {
		cases := []struct {
			in   string
			fail bool
		}{
			{"x:=0.0.0.0", false},            // allow-listed
			{"lo:=127.0.0.1", false},         // allow-listed
			{"v:=255.255.255.255", false},    // allow-listed
			{"ip:=10.1.2.3", true},           // disallowed literal
			{"no ip here", false},            // no IPv4
			{"a:=1.2.3.4 and 5.6.7.8", true}, // first disallowed match
		}
		for _, c := range cases {
			if got := ValidateNoHardcodedValues(c.in) != nil; got != c.fail {
				t.Errorf("ValidateNoHardcodedValues(%q) fail=%v, want %v", c.in, got, c.fail)
			}
		}
	})

	t.Run("InputValidation", func(t *testing.T) {
		cases := []struct {
			in   string
			fail bool
		}{
			{"func f(){}", true},                                // func, no validation token
			{"func f(){ validator.Validate(x) }", false},        // token present
			{"no func", false},                                  // no func at all
			{"func g(){ ValidateRequest() } func h(){}", false}, // token anywhere passes the whole blob
		}
		for _, c := range cases {
			if got := ValidateInputValidation(c.in) != nil; got != c.fail {
				t.Errorf("ValidateInputValidation(%q) fail=%v, want %v", c.in, got, c.fail)
			}
		}
	})

	t.Run("SQLParameterization", func(t *testing.T) {
		cases := []struct {
			in   string
			fail bool
		}{
			{`fmt.Sprintf("SELECT * FROM x")`, true},
			{`"SELECT "+x+""`, true},
			{`db.Query("SELECT 1", a)`, false},
			{"no sql", false},
		}
		for _, c := range cases {
			if got := ValidateSQLParameterization(c.in) != nil; got != c.fail {
				t.Errorf("ValidateSQLParameterization(%q) fail=%v, want %v", c.in, got, c.fail)
			}
		}
	})

	t.Run("ErrorHandling_overmatches", func(t *testing.T) {
		// QUIRK PIN: the regex flags an `err :=` followed by a newline + another
		// line even when the error IS handled by the next `if err != nil`.
		cases := []struct {
			in   string
			fail bool
		}{
			{"  err := f()\n  return x", true},
			{"  err := f()\n  if err!=nil{}", true}, // over-matches a HANDLED error
			{"no err", false},
			{"x:=1\ny:=2", false},
		}
		for _, c := range cases {
			if got := ValidateErrorHandling(c.in) != nil; got != c.fail {
				t.Errorf("ValidateErrorHandling(%q) fail=%v, want %v", c.in, got, c.fail)
			}
		}
	})

	t.Run("NoEmojis", func(t *testing.T) {
		cases := []struct {
			in   string
			fail bool
		}{
			{"clean code", false},
			{"rocket \U0001F680 here", true},
			{"check ✅", true},
		}
		for _, c := range cases {
			if got := ValidateNoEmojis(c.in) != nil; got != c.fail {
				t.Errorf("ValidateNoEmojis(%q) fail=%v, want %v", c.in, got, c.fail)
			}
		}
	})
}
