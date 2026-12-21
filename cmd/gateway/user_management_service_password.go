package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"
)

// Administrative password reset.
//
// Until 0.9.5.86 there was no way for an administrator to set another account's
// password. Every password endpoint was self-service -- change-password and
// /self/password both require the CURRENT password, and forgot-password needs a
// working SMTP setup and access to the mailbox. The /users screen offered a
// "Reset password" button that only raised a toast saying the feature was not
// implemented.
//
// The practical consequence: a locked-out user could not be helped. For a
// product with role-based access control that is a gap, not a nicety.

// SetUserPassword sets userID's password on an administrator's behalf.
//
// currentUserID is the acting administrator, used for the audit trail and for
// the self-reset rule below.
func (s *UserManagementService) SetUserPassword(ctx context.Context, userID, newPassword, currentUserID string) error {
	// Strength is enforced here, not only in the browser: the endpoint is
	// reachable without the UI, and an administrator setting a weak password for
	// someone else is exactly the case a client-side check does not cover.
	if res := NewPasswordValidator().ValidatePassword(newPassword); !res.Valid {
		return &passwordPolicyError{errs: res.Errors}
	}

	// An LDAP user's password lives in the directory. A local password set
	// here would become a second way in: login falls back to it when the LDAP
	// bind fails, so it would keep working after the directory disabled the
	// account or changed its password.
	var ldapSource bool
	if err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(ldap_source, false) FROM users WHERE id = $1`, userID).Scan(&ldapSource); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows
		}
		return fmt.Errorf("failed to read user: %w", err)
	}
	if ldapSource {
		return errLDAPManagedPassword
	}

	hashed, err := s.authManager.GetAuthService().HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to process password: %w", err)
	}

	// Clearing failed_attempts and locked_until is the point of the feature: the
	// account an administrator resets is usually the one that locked itself out.
	//
	// password_reset_token is cleared too. A pending "forgot password" link
	// would otherwise stay valid and let whoever holds it set the password
	// again -- including the person the reset was meant to lock out.
	//
	// There is deliberately no "must change on next login" flag: the schema has
	// no such column, and adding one without teaching the login flow to honour
	// it would be a column that promises something nothing enforces.
	query := `
		UPDATE users
		SET password_hash = $1,
		    password_changed_at = NOW(),
		    failed_attempts = 0,
		    locked_until = NULL,
		    password_reset_token = NULL,
		    password_reset_expires = NULL,
		    updated_at = NOW()
		WHERE id = $2`
	result, err := s.db.ExecContext(ctx, query, hashed, userID)
	if err != nil {
		return fmt.Errorf("failed to set password: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}

	// Existing sessions must not survive a password reset. If the reset is
	// happening because an account was compromised, leaving its sessions alive
	// hands the intruder exactly the access the reset was meant to remove.
	//
	// The administrator's OWN sessions are spared when resetting their own
	// password -- otherwise the act of using this endpoint logs the operator out
	// mid-task, which invites them to avoid using it.
	if userID != currentUserID {
		if rerr := s.authManager.GetAuthService().RevokeAllUserSessions(ctx, userID); rerr != nil {
			// Not fatal: the password is already changed, so the old one no
			// longer works. Surfacing it matters because a live session could
			// still be in use.
			logger.Warning("Password for user %s was set but existing sessions could not be revoked: %v", userID, rerr)
		}
	}

	return nil
}

// passwordPolicyError carries the validator's messages so the handler can return
// them verbatim. A caller told only "invalid password" has to guess which of the
// five requirements it missed.
// errLDAPManagedPassword refuses a password change for a user whose
// password is managed by the LDAP directory.
var errLDAPManagedPassword = errors.New("this user's password is managed by LDAP; change it in the directory")

type passwordPolicyError struct {
	errs []string
}

func (e *passwordPolicyError) Error() string {
	if len(e.errs) == 0 {
		return "password does not meet the policy"
	}
	out := e.errs[0]
	for _, m := range e.errs[1:] {
		out += "; " + m
	}
	return out
}

// PolicyMessages exposes the individual requirement failures.
func (e *passwordPolicyError) PolicyMessages() []string { return e.errs }
