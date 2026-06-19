package main

// Coverage tests for ldap_sync_service.go (Phase F).
//
// Scope: the PURE / non-network decision functions only.
//
// Covered here:
//   mapLDAPBindError -- maps a raw LDAP bind error string into a readable
//                       reason via the Active-Directory "data <hex>" sub-code,
//                       and wraps a genuine wrong-password (data 52e) in the
//                       errLDAPInvalidCredentials sentinel so the caller can
//                       count it toward lockout. All other AD codes (and the
//                       generic fallback) are NOT wrapped.
//   dialLDAP        -- the reachable PURE early-return path: an empty
//                       ServerURL returns an error WITHOUT any network I/O.
//                       (The actual dial/StartTLS branches need a live server.)
//
// Skipped -- require a live *ldap.Conn and/or a wired *Gateway + DB, which is
// not reachable in a -short unit test without an LDAP directory:
//   loadLDAPConfig, connectLDAP, searchLDAPUsers, syncUsers,
//   updateSyncStatus, testLDAPConnection, authenticateViaLDAP,
//   runScheduledLDAPSync.

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// ============================================================================
// mapLDAPBindError
// ============================================================================

func TestMapLDAPBindError_ADSubCodes(t *testing.T) {
	t.Parallel()

	const userDN = "CN=alice,OU=Users,DC=example,DC=com"

	tests := []struct {
		name string
		// rawMsg is the diagnostic text of the underlying LDAP error, as it
		// would arrive embedded in an Invalid-Credentials (49) result.
		rawMsg string
		// wantReason is the human reason that must appear in the mapped error.
		wantReason string
		// wantCode is the AD sub-code that must appear in the mapped error.
		wantCode string
		// wantInvalidCreds is true only for a genuine wrong-password (52e),
		// which must wrap errLDAPInvalidCredentials.
		wantInvalidCreds bool
	}{
		{
			name:             "wrong password 52e wraps sentinel",
			rawMsg:           "80090308: LdapErr: DSID-0C09042A, comment: AcceptSecurityContext error, data 52e, v3839",
			wantReason:       "invalid password",
			wantCode:         "data 52e",
			wantInvalidCreds: true,
		},
		{
			name:       "user not found 525",
			rawMsg:     "LdapErr: comment: AcceptSecurityContext error, data 525, v3839",
			wantReason: "user not found",
			wantCode:   "data 525",
		},
		{
			name:       "logon time restriction 530",
			rawMsg:     "comment: AcceptSecurityContext error, data 530, v3839",
			wantReason: "not permitted to log on at this time",
			wantCode:   "data 530",
		},
		{
			name:       "logon host restriction 531",
			rawMsg:     "comment: AcceptSecurityContext error, data 531, v3839",
			wantReason: "not permitted to log on from this host",
			wantCode:   "data 531",
		},
		{
			name:       "password expired 532",
			rawMsg:     "comment: AcceptSecurityContext error, data 532, v3839",
			wantReason: "password expired",
			wantCode:   "data 532",
		},
		{
			name:       "account disabled 533",
			rawMsg:     "comment: AcceptSecurityContext error, data 533, v3839",
			wantReason: "account disabled",
			wantCode:   "data 533",
		},
		{
			name:       "account expired 701",
			rawMsg:     "comment: AcceptSecurityContext error, data 701, v3839",
			wantReason: "account expired",
			wantCode:   "data 701",
		},
		{
			name:       "must change password 773",
			rawMsg:     "comment: AcceptSecurityContext error, data 773, v3839",
			wantReason: "user must reset their password (must-change-password is set)",
			wantCode:   "data 773",
		},
		{
			name:       "account locked out 775",
			rawMsg:     "comment: AcceptSecurityContext error, data 775, v3839",
			wantReason: "account locked out",
			wantCode:   "data 775",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			raw := errors.New(tc.rawMsg)
			got := mapLDAPBindError(userDN, raw)
			if got == nil {
				t.Fatal("mapLDAPBindError must never return nil for a non-nil error")
			}

			gotMsg := got.Error()
			if !strings.Contains(gotMsg, tc.wantReason) {
				t.Errorf("mapped error %q missing reason %q", gotMsg, tc.wantReason)
			}
			if !strings.Contains(gotMsg, tc.wantCode) {
				t.Errorf("mapped error %q missing AD code %q", gotMsg, tc.wantCode)
			}
			if !strings.Contains(gotMsg, userDN) {
				t.Errorf("mapped error %q must reference the user DN %q", gotMsg, userDN)
			}

			isInvalidCreds := errors.Is(got, errLDAPInvalidCredentials)
			if isInvalidCreds != tc.wantInvalidCreds {
				t.Errorf("errors.Is(errLDAPInvalidCredentials) = %v, want %v (only 52e must wrap it)",
					isInvalidCreds, tc.wantInvalidCreds)
			}
		})
	}
}

// Only a genuine wrong-password (52e) counts toward lockout. Every other
// AD account-state code must NOT wrap errLDAPInvalidCredentials, otherwise a
// disabled/expired/locked account would be penalised as if the password were
// wrong.
func TestMapLDAPBindError_OnlyWrongPasswordCountsTowardLockout(t *testing.T) {
	t.Parallel()

	nonCredentialCodes := []string{
		"data 525", "data 530", "data 531", "data 532",
		"data 533", "data 701", "data 773", "data 775",
	}
	for _, code := range nonCredentialCodes {
		code := code
		t.Run(code, func(t *testing.T) {
			t.Parallel()
			raw := errors.New("AcceptSecurityContext error, " + code + ", v3839")
			got := mapLDAPBindError("CN=bob,DC=example,DC=com", raw)
			if errors.Is(got, errLDAPInvalidCredentials) {
				t.Errorf("code %s must NOT wrap errLDAPInvalidCredentials (would falsely count toward lockout)", code)
			}
		})
	}
}

// An error with no recognised AD sub-code falls through to the generic
// wrapper, which must wrap the ORIGINAL error (for %w chaining) but must NOT
// wrap errLDAPInvalidCredentials.
func TestMapLDAPBindError_GenericFallbackWrapsOriginal(t *testing.T) {
	t.Parallel()

	const userDN = "uid=carol,ou=people,dc=example,dc=org"
	orig := errors.New("connection reset by peer")
	got := mapLDAPBindError(userDN, orig)

	if got == nil {
		t.Fatal("expected non-nil error")
	}
	if !errors.Is(got, orig) {
		t.Errorf("generic fallback must wrap the original error for %%w chaining; got %q", got.Error())
	}
	if errors.Is(got, errLDAPInvalidCredentials) {
		t.Error("an unrecognised error must NOT be treated as invalid credentials")
	}
	if !strings.Contains(got.Error(), userDN) {
		t.Errorf("fallback error %q must reference the user DN", got.Error())
	}
	if !strings.Contains(got.Error(), "failed") {
		t.Errorf("fallback error %q should read as a generic bind failure", got.Error())
	}
}

// The matcher uses strings.Contains, so a sub-code embedded anywhere in a
// larger diagnostic string is still detected.
func TestMapLDAPBindError_SubCodeDetectedAnywhereInMessage(t *testing.T) {
	t.Parallel()

	raw := fmt.Errorf("wrapped: %w", errors.New("...lots of text... data 52e ...trailing..."))
	got := mapLDAPBindError("CN=dan,DC=x,DC=y", raw)
	if !errors.Is(got, errLDAPInvalidCredentials) {
		t.Error("data 52e embedded mid-string must still be classified as invalid credentials")
	}
}

// ============================================================================
// dialLDAP -- pure early-return path (no network)
// ============================================================================

func TestDialLDAP_EmptyServerURLReturnsErrorWithoutNetwork(t *testing.T) {
	t.Parallel()

	conn, err := dialLDAP(&LDAPConfig{ServerURL: ""})
	if err == nil {
		t.Fatal("expected an error when ServerURL is empty")
	}
	if conn != nil {
		t.Errorf("expected nil conn on config error, got %v", conn)
	}
	if !strings.Contains(err.Error(), "not configured") {
		t.Errorf("error %q should explain that the server URL is not configured", err.Error())
	}
}
