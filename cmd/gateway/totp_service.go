package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"math/big"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/skip2/go-qrcode"
)

// TOTPService handles Time-based One-Time Password operations
type TOTPService struct {
	getDB func() *sql.DB
}

// NewTOTPService creates a new TOTP service
func NewTOTPService(getDB func() *sql.DB) *TOTPService {
	return &TOTPService{
		getDB: getDB,
	}
}

// TOTPSecret represents a TOTP secret configuration
type TOTPSecret struct {
	UserID      string    `json:"user_id"`
	SecretKey   string    `json:"secret_key"`
	QRCodeURL   string    `json:"qr_code_url"`
	ManualKey   string    `json:"manual_entry_key"`
	BackupCodes []string  `json:"backup_codes"`
	Verified    bool      `json:"verified"`
	CreatedAt   time.Time `json:"created_at"`
}

// GenerateTOTPSecret creates a new TOTP secret with QR code
func (ts *TOTPService) GenerateTOTPSecret(ctx context.Context, userID, email string) (*TOTPSecret, error) {
	// Generate TOTP key
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Privycs",
		AccountName: email,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA256,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate TOTP key: %w", err)
	}

	// Generate QR code as base64 data URL
	qrCode, err := qrcode.Encode(key.URL(), qrcode.Medium, 256)
	if err != nil {
		return nil, fmt.Errorf("failed to generate QR code: %w", err)
	}
	qrCodeDataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(qrCode)

	// Generate backup codes
	backupCodes, err := ts.generateBackupCodes(10)
	if err != nil {
		return nil, fmt.Errorf("failed to generate backup codes: %w", err)
	}

	// Store secret in database
	err = ts.storeTOTPSecret(ctx, userID, key.Secret(), backupCodes)
	if err != nil {
		return nil, fmt.Errorf("failed to store TOTP secret: %w", err)
	}

	return &TOTPSecret{
		UserID:      userID,
		SecretKey:   key.Secret(),
		QRCodeURL:   qrCodeDataURL,
		ManualKey:   formatManualKey(key.Secret()),
		BackupCodes: backupCodes,
		Verified:    false,
		CreatedAt:   time.Now(),
	}, nil
}

// ValidateTOTPCode validates a TOTP code for a user
func (ts *TOTPService) ValidateTOTPCode(ctx context.Context, userID, code string) (bool, error) {
	// Get user's TOTP secret
	secret, err := ts.getTOTPSecret(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("failed to get TOTP secret: %w", err)
	}

	if secret == "" {
		return false, fmt.Errorf("TOTP not enabled for user")
	}

	// Validate TOTP code (github.com/pquerna/otp/totp.Validate uses current time automatically)
	valid := totp.Validate(code, secret)

	if valid {
		// Update last_used timestamp
		err = ts.updateLastUsed(ctx, userID)
		if err != nil {
			logger.Warning("Failed to update TOTP last_used: %v", err)
		}
	}

	return valid, nil
}

// VerifyTOTPSetup verifies the initial TOTP setup
func (ts *TOTPService) VerifyTOTPSetup(ctx context.Context, userID, code string) (bool, error) {
	// Get unverified TOTP secret for setup
	secret, err := ts.getUnverifiedTOTPSecret(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("failed to get unverified TOTP secret: %w", err)
	}

	if secret == "" {
		return false, fmt.Errorf("no TOTP setup found for user")
	}

	// Validate TOTP code with the secret
	valid := totp.Validate(code, secret)

	if valid {
		// Mark as verified and enable TOTP for user
		err = ts.markTOTPVerified(ctx, userID)
		if err != nil {
			return false, fmt.Errorf("failed to mark TOTP as verified: %w", err)
		}
	}

	return valid, nil
}

// getUnverifiedTOTPSecret gets TOTP secret for setup verification (not yet verified)
func (ts *TOTPService) getUnverifiedTOTPSecret(ctx context.Context, userID string) (string, error) {
	var secret string
	query := `SELECT secret_key FROM user_totp_secrets WHERE user_id = $1 AND verified = false`

	err := ts.getDB().QueryRowContext(ctx, query, userID).Scan(&secret)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get unverified TOTP secret: %w", err)
	}

	return secret, nil
}

// ValidateBackupCode validates a backup code
func (ts *TOTPService) ValidateBackupCode(ctx context.Context, userID, code string) (bool, error) {
	// Get backup codes from database
	backupCodes, err := ts.getBackupCodes(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("failed to get backup codes: %w", err)
	}

	// Check if code exists in backup codes
	for i, backupCode := range backupCodes {
		if strings.TrimSpace(backupCode) == strings.TrimSpace(code) {
			// Remove used backup code
			err = ts.removeUsedBackupCode(ctx, userID, i)
			if err != nil {
				logger.Warning("Failed to remove used backup code: %v", err)
			}
			return true, nil
		}
	}

	return false, nil
}

// GetTOTPStatus returns the TOTP status for a user
func (ts *TOTPService) GetTOTPStatus(ctx context.Context, userID string) (bool, bool, error) {
	// Get TOTP enabled status from users table
	var totpEnabled bool
	var mfaEnabled bool

	query := `SELECT totp_enabled, mfa_enabled FROM users WHERE id = $1`
	err := ts.getDB().QueryRowContext(ctx, query, userID).Scan(&totpEnabled, &mfaEnabled)
	if err != nil {
		return false, false, fmt.Errorf("failed to get TOTP status: %w", err)
	}

	return totpEnabled, mfaEnabled, nil
}

// DisableTOTP disables TOTP for a user
func (ts *TOTPService) DisableTOTP(ctx context.Context, userID string) error {
	// Begin transaction
	tx, err := ts.getDB().Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			logger.Warning("Failed to rollback transaction: %v", err)
		}
	}()

	// Delete TOTP secret
	_, err = tx.ExecContext(ctx, "DELETE FROM user_totp_secrets WHERE user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to delete TOTP secret: %w", err)
	}

	// Disable TOTP in users table
	_, err = tx.ExecContext(ctx, "UPDATE users SET totp_enabled = false WHERE id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to disable TOTP: %w", err)
	}

	// Check if any other MFA methods are enabled
	var passkeyEnabled bool
	err = tx.QueryRowContext(ctx, "SELECT passkey_enabled FROM users WHERE id = $1", userID).Scan(&passkeyEnabled)
	if err != nil {
		return fmt.Errorf("failed to check passkey status: %w", err)
	}

	// If no other MFA methods, disable MFA entirely
	if !passkeyEnabled {
		_, err = tx.ExecContext(ctx, "UPDATE users SET mfa_enabled = false WHERE id = $1", userID)
		if err != nil {
			return fmt.Errorf("failed to disable MFA: %w", err)
		}
	}

	return tx.Commit()
}

// generateBackupCodes generates secure random backup codes
func (ts *TOTPService) generateBackupCodes(count int) ([]string, error) {
	codes := make([]string, count)

	for i := 0; i < count; i++ {
		// Generate 8-digit backup code
		num, err := rand.Int(rand.Reader, big.NewInt(100000000))
		if err != nil {
			return nil, fmt.Errorf("failed to generate random number: %w", err)
		}
		codes[i] = fmt.Sprintf("%08d", num.Int64())
	}

	return codes, nil
}

// storeTOTPSecret stores TOTP secret in database
func (ts *TOTPService) storeTOTPSecret(ctx context.Context, userID, secret string, backupCodes []string) error {
	// Convert backup codes to PostgreSQL array format
	backupCodesArray := "{" + strings.Join(backupCodes, ",") + "}"

	query := `
		INSERT INTO user_totp_secrets (user_id, secret_key, backup_codes, verified, created_at)
		VALUES ($1, $2, $3, false, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id)
		DO UPDATE SET
			secret_key = EXCLUDED.secret_key,
			backup_codes = EXCLUDED.backup_codes,
			verified = false,
			created_at = CURRENT_TIMESTAMP
	`

	_, err := ts.getDB().ExecContext(ctx, query, userID, secret, backupCodesArray)
	if err != nil {
		return fmt.Errorf("failed to store TOTP secret: %w", err)
	}

	return nil
}

// getTOTPSecret retrieves TOTP secret for a user
func (ts *TOTPService) getTOTPSecret(ctx context.Context, userID string) (string, error) {
	var secret string
	query := `SELECT secret_key FROM user_totp_secrets WHERE user_id = $1 AND verified = true`

	err := ts.getDB().QueryRowContext(ctx, query, userID).Scan(&secret)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get TOTP secret: %w", err)
	}

	return secret, nil
}

// getBackupCodes retrieves backup codes for a user
func (ts *TOTPService) getBackupCodes(ctx context.Context, userID string) ([]string, error) {
	var backupCodesArray []string

	rows, err := ts.getDB().QueryContext(ctx, "SELECT unnest(backup_codes) FROM user_totp_secrets WHERE user_id = $1", userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query backup codes: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	for rows.Next() {
		var code string
		err = rows.Scan(&code)
		if err != nil {
			return nil, fmt.Errorf("failed to scan backup code: %w", err)
		}
		backupCodesArray = append(backupCodesArray, code)
	}

	return backupCodesArray, nil
}

// markTOTPVerified marks TOTP as verified and enables it
func (ts *TOTPService) markTOTPVerified(ctx context.Context, userID string) error {
	// Begin transaction
	tx, err := ts.getDB().Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			logger.Warning("Failed to rollback transaction: %v", err)
		}
	}()

	// Mark TOTP secret as verified
	_, err = tx.ExecContext(ctx, "UPDATE user_totp_secrets SET verified = true WHERE user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to mark TOTP as verified: %w", err)
	}

	// Enable TOTP and MFA in users table
	_, err = tx.ExecContext(ctx, "UPDATE users SET totp_enabled = true, mfa_enabled = true WHERE id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to enable TOTP: %w", err)
	}

	return tx.Commit()
}

// updateLastUsed updates the last_used timestamp
func (ts *TOTPService) updateLastUsed(ctx context.Context, userID string) error {
	query := `UPDATE user_totp_secrets SET last_used = CURRENT_TIMESTAMP WHERE user_id = $1`
	_, err := ts.getDB().ExecContext(ctx, query, userID)
	return err
}

// removeUsedBackupCode removes a used backup code
func (ts *TOTPService) removeUsedBackupCode(ctx context.Context, userID string, index int) error {
	// Get current backup codes
	backupCodes, err := ts.getBackupCodes(ctx, userID)
	if err != nil {
		return err
	}

	// Remove used code
	if index >= 0 && index < len(backupCodes) {
		backupCodes = append(backupCodes[:index], backupCodes[index+1:]...)
	}

	// Update database
	backupCodesArray := "{" + strings.Join(backupCodes, ",") + "}"
	query := `UPDATE user_totp_secrets SET backup_codes = $1 WHERE user_id = $2`
	_, err = ts.getDB().ExecContext(ctx, query, backupCodesArray, userID)

	return err
}

// formatManualKey formats the secret key for manual entry
func formatManualKey(secret string) string {
	// Format as groups of 4 characters separated by spaces
	result := ""
	for i, char := range secret {
		if i > 0 && i%4 == 0 {
			result += " "
		}
		result += string(char)
	}
	return result
}
