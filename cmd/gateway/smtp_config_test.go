package main

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetSMTPConfigurations(t *testing.T) {
	tests := []struct {
		name        string
		setupDB     func(sqlmock.Sqlmock)
		expectCount int
		expectError bool
	}{
		{
			name: "successful retrieval with multiple configs",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "name", "smtp_host", "smtp_port", "security_type", "username",
					"from_email", "from_name", "reply_to_email", "connection_timeout",
					"read_timeout", "max_connections", "max_emails_per_hour",
					"max_emails_per_day", "enabled", "is_default", "verify_ssl",
					"test_mode", "created_at", "updated_at", "created_by",
					"last_tested_at", "test_status", "test_error_message",
				}).
					AddRow("cfg1", "Primary SMTP", "smtp.example.com", 587, "starttls", "user@example.com",
						"noreply@example.com", "Example Corp", "support@example.com", 30,
						60, 10, 100, 1000, true, true, true,
						false, time.Now(), time.Now(), "admin@example.com",
						time.Now(), "success", "").
					AddRow("cfg2", "Backup SMTP", "smtp2.example.com", 465, "ssl", "backup@example.com",
						"noreply@example.com", "Example Corp", nil, 30,
						60, 5, 50, 500, true, false, true,
						false, time.Now(), time.Now(), nil,
						nil, nil, nil)

				mock.ExpectQuery("SELECT id, name, smtp_host").WillReturnRows(rows)
			},
			expectCount: 2,
			expectError: false,
		},
		{
			name: "empty result set",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "name", "smtp_host", "smtp_port", "security_type", "username",
					"from_email", "from_name", "reply_to_email", "connection_timeout",
					"read_timeout", "max_connections", "max_emails_per_hour",
					"max_emails_per_day", "enabled", "is_default", "verify_ssl",
					"test_mode", "created_at", "updated_at", "created_by",
					"last_tested_at", "test_status", "test_error_message",
				})

				mock.ExpectQuery("SELECT id, name, smtp_host").WillReturnRows(rows)
			},
			expectCount: 0,
			expectError: false,
		},
		{
			name: "database query error",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id, name, smtp_host").
					WillReturnError(sql.ErrConnDone)
			},
			expectCount: 0,
			expectError: true,
		},
		{
			name: "scan error with invalid data",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "name", "smtp_host", "smtp_port", "security_type", "username",
					"from_email", "from_name", "reply_to_email", "connection_timeout",
					"read_timeout", "max_connections", "max_emails_per_hour",
					"max_emails_per_day", "enabled", "is_default", "verify_ssl",
					"test_mode", "created_at", "updated_at", "created_by",
					"last_tested_at", "test_status", "test_error_message",
				}).
					AddRow("cfg1", "Test", "smtp.test.com", "invalid_port", "starttls", "user",
						"from@test.com", "Test", nil, 30,
						60, 10, 100, 1000, true, true, true,
						false, time.Now(), time.Now(), nil,
						nil, nil, nil)

				mock.ExpectQuery("SELECT id, name, smtp_host").WillReturnRows(rows)
			},
			expectCount: 0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupDB(mock)

			service := &EmailService{
				connectionPool: &ConnectionPoolManager{currentDB: db},
			}

			configs, err := service.GetSMTPConfigurations(context.Background())

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectCount, len(configs))
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetSMTPConfiguration(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name         string
		configID     string
		setupDB      func(sqlmock.Sqlmock)
		expectError  bool
		errorMessage string
		validateFunc func(*testing.T, *SMTPConfiguration)
	}{
		{
			name:     "successful retrieval",
			configID: "cfg1",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "name", "smtp_host", "smtp_port", "security_type", "username",
					"password_encrypted", "encryption_key_id", "from_email", "from_name",
					"reply_to_email", "connection_timeout", "read_timeout", "max_connections",
					"max_emails_per_hour", "max_emails_per_day", "enabled", "is_default",
					"verify_ssl", "test_mode", "created_at", "updated_at", "created_by",
					"last_tested_at", "test_status", "test_error_message",
				}).AddRow(
					"cfg1", "Primary SMTP", "smtp.example.com", 587, "starttls", "user@example.com",
					"encrypted_password", "key123", "noreply@example.com", "Example Corp",
					"support@example.com", 30, 60, 10, 100, 1000, true, true,
					true, false, now, now, "admin@example.com",
					now, "success", "",
				)

				mock.ExpectQuery("SELECT id, name, smtp_host").
					WithArgs("cfg1").WillReturnRows(rows)
			},
			expectError: false,
			validateFunc: func(t *testing.T, cfg *SMTPConfiguration) {
				assert.Equal(t, "cfg1", cfg.ID)
				assert.Equal(t, "Primary SMTP", cfg.Name)
				assert.Equal(t, "smtp.example.com", cfg.SMTPHost)
				assert.Equal(t, 587, cfg.SMTPPort)
				assert.Equal(t, "starttls", cfg.SecurityType)
				assert.Equal(t, "user@example.com", cfg.Username)
				assert.Equal(t, "noreply@example.com", cfg.FromEmail)
				assert.Equal(t, "Example Corp", cfg.FromName)
				assert.Equal(t, "support@example.com", cfg.ReplyToEmail)
				assert.True(t, cfg.Enabled)
				assert.True(t, cfg.IsDefault)
				assert.True(t, cfg.VerifySSL)
				assert.Equal(t, "success", cfg.TestStatus)
			},
		},
		{
			name:     "config not found",
			configID: "nonexistent",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id, name, smtp_host").
					WithArgs("nonexistent").WillReturnError(sql.ErrNoRows)
			},
			expectError:  true,
			errorMessage: "SMTP configuration not found",
		},
		{
			name:     "database connection error",
			configID: "cfg2",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id, name, smtp_host").
					WithArgs("cfg2").WillReturnError(sql.ErrConnDone)
			},
			expectError:  true,
			errorMessage: "failed to get SMTP configuration",
		},
		{
			name:     "config with encrypted placeholder password",
			configID: "cfg3",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "name", "smtp_host", "smtp_port", "security_type", "username",
					"password_encrypted", "encryption_key_id", "from_email", "from_name",
					"reply_to_email", "connection_timeout", "read_timeout", "max_connections",
					"max_emails_per_hour", "max_emails_per_day", "enabled", "is_default",
					"verify_ssl", "test_mode", "created_at", "updated_at", "created_by",
					"last_tested_at", "test_status", "test_error_message",
				}).AddRow(
					"cfg3", "Test SMTP", "smtp.test.com", 465, "ssl", "test@example.com",
					"ENCRYPTED_PLACEHOLDER", "key456", "from@test.com", "Test Corp",
					nil, 30, 60, 10, 100, 1000, true, false,
					false, true, now, now, nil,
					nil, nil, nil,
				)

				mock.ExpectQuery("SELECT id, name, smtp_host").
					WithArgs("cfg3").WillReturnRows(rows)
			},
			expectError: false,
			validateFunc: func(t *testing.T, cfg *SMTPConfiguration) {
				assert.Equal(t, "", cfg.Password, "password should be empty for placeholder")
				assert.True(t, cfg.TestMode)
				assert.False(t, cfg.VerifySSL)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupDB(mock)

			service := &EmailService{
				connectionPool: &ConnectionPoolManager{currentDB: db},
			}

			config, err := service.GetSMTPConfiguration(context.Background(), tt.configID)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMessage != "" {
					assert.Contains(t, err.Error(), tt.errorMessage)
				}
			} else {
				assert.NoError(t, err)
				require.NotNil(t, config)
				if tt.validateFunc != nil {
					tt.validateFunc(t, config)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCreateSMTPConfiguration(t *testing.T) {
	tests := []struct {
		name         string
		config       *SMTPConfiguration
		userID       string
		setupDB      func(sqlmock.Sqlmock)
		expectError  bool
		errorMessage string
	}{
		{
			name: "successful creation with defaults",
			config: &SMTPConfiguration{
				Name:      "Test SMTP",
				SMTPHost:  "smtp.test.com",
				FromEmail: "test@example.com",
				Password:  "secretpass",
			},
			userID: "user123",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("INSERT INTO smtp_configurations").
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
		{
			name: "successful creation with custom values",
			config: &SMTPConfiguration{
				Name:              "Custom SMTP",
				SMTPHost:          "smtp.custom.com",
				SMTPPort:          465,
				SecurityType:      "ssl",
				FromEmail:         "custom@example.com",
				FromName:          "Custom Sender",
				ReplyToEmail:      "reply@example.com",
				ConnectionTimeout: 60,
				ReadTimeout:       120,
				MaxConnections:    20,
				MaxEmailsPerHour:  200,
				MaxEmailsPerDay:   2000,
				Enabled:           true,
				IsDefault:         true,
				VerifySSL:         true,
			},
			userID: "user456",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("INSERT INTO smtp_configurations").
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
		{
			name: "missing required field - name",
			config: &SMTPConfiguration{
				SMTPHost:  "smtp.test.com",
				FromEmail: "test@example.com",
			},
			userID:       "user123",
			expectError:  true,
			errorMessage: "name, smtp_host, and from_email are required",
		},
		{
			name: "missing required field - smtp_host",
			config: &SMTPConfiguration{
				Name:      "Test",
				FromEmail: "test@example.com",
			},
			userID:       "user123",
			expectError:  true,
			errorMessage: "name, smtp_host, and from_email are required",
		},
		{
			name: "missing required field - from_email",
			config: &SMTPConfiguration{
				Name:     "Test",
				SMTPHost: "smtp.test.com",
			},
			userID:       "user123",
			expectError:  true,
			errorMessage: "name, smtp_host, and from_email are required",
		},
		{
			name: "database insert error",
			config: &SMTPConfiguration{
				Name:      "Test SMTP",
				SMTPHost:  "smtp.test.com",
				FromEmail: "test@example.com",
			},
			userID: "user123",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("INSERT INTO smtp_configurations").
					WillReturnError(fmt.Errorf("duplicate key violation"))
			},
			expectError:  true,
			errorMessage: "failed to create SMTP configuration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			if tt.setupDB != nil {
				tt.setupDB(mock)
			}

			service := &EmailService{
				connectionPool: &ConnectionPoolManager{currentDB: db},
				config: &EmailConfig{
					DefaultFromName: "Default Sender",
				},
			}

			err = service.CreateSMTPConfiguration(context.Background(), tt.config, tt.userID)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMessage != "" {
					assert.Contains(t, err.Error(), tt.errorMessage)
				}
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, tt.config.ID)
				assert.NotZero(t, tt.config.CreatedAt)
				assert.NotZero(t, tt.config.UpdatedAt)
				assert.Equal(t, tt.userID, tt.config.CreatedBy)

				// Check defaults were applied
				if tt.config.SMTPPort == 0 {
					assert.Equal(t, 587, tt.config.SMTPPort)
				}
				if tt.config.SecurityType == "" {
					assert.Equal(t, "starttls", tt.config.SecurityType)
				}
			}

			if tt.setupDB != nil {
				assert.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}

func TestUpdateSMTPConfiguration(t *testing.T) {
	tests := []struct {
		name         string
		configID     string
		updates      *SMTPConfiguration
		userID       string
		setupDB      func(sqlmock.Sqlmock)
		expectError  bool
		errorMessage string
	}{
		{
			name:     "successful update without password change",
			configID: "cfg1",
			updates: &SMTPConfiguration{
				Name:              "Updated SMTP",
				SMTPHost:          "smtp.updated.com",
				SMTPPort:          587,
				SecurityType:      "starttls",
				Username:          "updated@example.com",
				FromEmail:         "updated@example.com",
				FromName:          "Updated Sender",
				ReplyToEmail:      "reply@updated.com",
				ConnectionTimeout: 45,
				ReadTimeout:       90,
				MaxConnections:    15,
				MaxEmailsPerHour:  150,
				MaxEmailsPerDay:   1500,
				Enabled:           true,
				IsDefault:         false,
				VerifySSL:         true,
				TestMode:          false,
			},
			userID: "user123",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("UPDATE smtp_configurations SET").
					WithArgs("cfg1", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
						sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
						sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
						sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
						sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), "user123").
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectError: false,
		},
		{
			name:     "successful update with password change",
			configID: "cfg2",
			updates: &SMTPConfiguration{
				Name:              "SMTP With New Password",
				SMTPHost:          "smtp.secure.com",
				SMTPPort:          465,
				SecurityType:      "ssl",
				Username:          "secure@example.com",
				Password:          "newpassword123",
				FromEmail:         "secure@example.com",
				FromName:          "Secure Sender",
				ConnectionTimeout: 30,
				ReadTimeout:       60,
				MaxConnections:    10,
				MaxEmailsPerHour:  100,
				MaxEmailsPerDay:   1000,
				Enabled:           true,
				IsDefault:         true,
				VerifySSL:         true,
				TestMode:          false,
			},
			userID: "user456",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("UPDATE smtp_configurations SET").
					WithArgs("cfg2", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
						sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
						sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
						sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
						sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
						sqlmock.AnyArg(), "user456").
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectError: false,
		},
		{
			name:     "configuration not found",
			configID: "nonexistent",
			updates: &SMTPConfiguration{
				Name:      "Test",
				SMTPHost:  "smtp.test.com",
				FromEmail: "test@example.com",
			},
			userID: "user123",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("UPDATE smtp_configurations SET").
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectError:  true,
			errorMessage: "SMTP configuration not found",
		},
		{
			name:     "database update error",
			configID: "cfg3",
			updates: &SMTPConfiguration{
				Name:      "Test",
				SMTPHost:  "smtp.test.com",
				FromEmail: "test@example.com",
			},
			userID: "user123",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("UPDATE smtp_configurations SET").
					WillReturnError(sql.ErrConnDone)
			},
			expectError:  true,
			errorMessage: "failed to update SMTP configuration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupDB(mock)

			service := &EmailService{
				connectionPool: &ConnectionPoolManager{currentDB: db},
			}

			err = service.UpdateSMTPConfiguration(context.Background(), tt.configID, tt.updates, tt.userID)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMessage != "" {
					assert.Contains(t, err.Error(), tt.errorMessage)
				}
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDeleteSMTPConfiguration(t *testing.T) {
	tests := []struct {
		name         string
		configID     string
		setupDB      func(sqlmock.Sqlmock)
		expectError  bool
		errorMessage string
	}{
		{
			name:     "successful deletion",
			configID: "cfg1",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT COUNT").
					WithArgs("cfg1").
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				mock.ExpectExec("DELETE FROM smtp_configurations").
					WithArgs("cfg1").
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectError: false,
		},
		{
			name:     "configuration in use",
			configID: "cfg2",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT COUNT").
					WithArgs("cfg2").
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))
			},
			expectError:  true,
			errorMessage: "cannot delete SMTP configuration: 5 emails are queued",
		},
		{
			name:     "configuration not found",
			configID: "nonexistent",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT COUNT").
					WithArgs("nonexistent").
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				mock.ExpectExec("DELETE FROM smtp_configurations").
					WithArgs("nonexistent").
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectError:  true,
			errorMessage: "SMTP configuration not found",
		},
		{
			name:     "database delete error",
			configID: "cfg3",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT COUNT").
					WithArgs("cfg3").
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				mock.ExpectExec("DELETE FROM smtp_configurations").
					WithArgs("cfg3").
					WillReturnError(sql.ErrConnDone)
			},
			expectError:  true,
			errorMessage: "failed to delete SMTP configuration",
		},
		{
			name:     "error checking usage",
			configID: "cfg4",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT COUNT").
					WithArgs("cfg4").
					WillReturnError(sql.ErrConnDone)
			},
			expectError:  true,
			errorMessage: "failed to check SMTP configuration usage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupDB(mock)

			service := &EmailService{
				connectionPool: &ConnectionPoolManager{currentDB: db},
			}

			err = service.DeleteSMTPConfiguration(context.Background(), tt.configID)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMessage != "" {
					assert.Contains(t, err.Error(), tt.errorMessage)
				}
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestTestSMTPConfiguration(t *testing.T) {
	tests := []struct {
		name         string
		configID     string
		setupDB      func(sqlmock.Sqlmock)
		expectError  bool
		errorMessage string
	}{
		{
			name:     "configuration not found",
			configID: "nonexistent",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id, name, smtp_host").
					WithArgs("nonexistent").
					WillReturnError(sql.ErrNoRows)
			},
			expectError:  true,
			errorMessage: "SMTP configuration not found",
		},
		{
			name:     "get configuration error",
			configID: "cfg1",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id, name, smtp_host").
					WithArgs("cfg1").
					WillReturnError(sql.ErrConnDone)
			},
			expectError:  true,
			errorMessage: "failed to get SMTP configuration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupDB(mock)

			service := &EmailService{
				connectionPool: &ConnectionPoolManager{currentDB: db},
			}

			err = service.TestSMTPConfiguration(context.Background(), tt.configID)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMessage != "" {
					assert.Contains(t, err.Error(), tt.errorMessage)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTestSMTPConnection(t *testing.T) {
	tests := []struct {
		name        string
		config      *SMTPConfiguration
		expectError bool
		skipActual  bool
	}{
		{
			name: "valid starttls configuration",
			config: &SMTPConfiguration{
				SMTPHost:     "smtp.invalid-test-domain-12345.com",
				SMTPPort:     587,
				SecurityType: "starttls",
				Username:     "test@example.com",
				Password:     "testpass",
				VerifySSL:    false,
			},
			expectError: true,
			skipActual:  false,
		},
		{
			name: "invalid host",
			config: &SMTPConfiguration{
				SMTPHost:     "nonexistent.invalid",
				SMTPPort:     587,
				SecurityType: "starttls",
				VerifySSL:    false,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipActual {
				t.Skip("Skipping actual network test")
			}

			service := &EmailService{}
			err := service.testSMTPConnection(tt.config)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSMTPConfigurationDefaults(t *testing.T) {
	tests := []struct {
		name            string
		input           *SMTPConfiguration
		expectedPort    int
		expectedSec     string
		expectedFrom    string
		expectedConnTO  int
		expectedReadTO  int
		expectedMaxConn int
		expectedPerHour int
		expectedPerDay  int
	}{
		{
			name: "all defaults applied",
			input: &SMTPConfiguration{
				Name:      "Test",
				SMTPHost:  "smtp.test.com",
				FromEmail: "test@example.com",
			},
			expectedPort:    587,
			expectedSec:     "starttls",
			expectedFrom:    "Default Sender",
			expectedConnTO:  30,
			expectedReadTO:  60,
			expectedMaxConn: 10,
			expectedPerHour: 100,
			expectedPerDay:  1000,
		},
		{
			name: "custom values preserved",
			input: &SMTPConfiguration{
				Name:              "Custom",
				SMTPHost:          "smtp.custom.com",
				FromEmail:         "custom@example.com",
				SMTPPort:          465,
				SecurityType:      "ssl",
				FromName:          "Custom Name",
				ConnectionTimeout: 60,
				ReadTimeout:       120,
				MaxConnections:    20,
				MaxEmailsPerHour:  200,
				MaxEmailsPerDay:   2000,
			},
			expectedPort:    465,
			expectedSec:     "ssl",
			expectedFrom:    "Custom Name",
			expectedConnTO:  60,
			expectedReadTO:  120,
			expectedMaxConn: 20,
			expectedPerHour: 200,
			expectedPerDay:  2000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			mock.ExpectExec("INSERT INTO smtp_configurations").
				WillReturnResult(sqlmock.NewResult(1, 1))

			service := &EmailService{
				connectionPool: &ConnectionPoolManager{currentDB: db},
				config: &EmailConfig{
					DefaultFromName: "Default Sender",
				},
			}

			err = service.CreateSMTPConfiguration(context.Background(), tt.input, "test-user")
			require.NoError(t, err)

			assert.Equal(t, tt.expectedPort, tt.input.SMTPPort)
			assert.Equal(t, tt.expectedSec, tt.input.SecurityType)
			assert.Equal(t, tt.expectedFrom, tt.input.FromName)
			assert.Equal(t, tt.expectedConnTO, tt.input.ConnectionTimeout)
			assert.Equal(t, tt.expectedReadTO, tt.input.ReadTimeout)
			assert.Equal(t, tt.expectedMaxConn, tt.input.MaxConnections)
			assert.Equal(t, tt.expectedPerHour, tt.input.MaxEmailsPerHour)
			assert.Equal(t, tt.expectedPerDay, tt.input.MaxEmailsPerDay)
		})
	}
}

func TestSMTPConfigurationNullableFields(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name         string
		setupDB      func(sqlmock.Sqlmock)
		expectFields map[string]bool
	}{
		{
			name: "all nullable fields present",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "name", "smtp_host", "smtp_port", "security_type", "username",
					"from_email", "from_name", "reply_to_email", "connection_timeout",
					"read_timeout", "max_connections", "max_emails_per_hour",
					"max_emails_per_day", "enabled", "is_default", "verify_ssl",
					"test_mode", "created_at", "updated_at", "created_by",
					"last_tested_at", "test_status", "test_error_message",
				}).AddRow(
					"cfg1", "Test", "smtp.test.com", 587, "starttls", "user",
					"from@test.com", "From Name", "reply@test.com", 30,
					60, 10, 100, 1000, true, true, true,
					false, now, now, "creator",
					now, "success", "no errors",
				)

				mock.ExpectQuery("SELECT id, name, smtp_host").WillReturnRows(rows)
			},
			expectFields: map[string]bool{
				"ReplyToEmail":     true,
				"CreatedBy":        true,
				"LastTestedAt":     true,
				"TestStatus":       true,
				"TestErrorMessage": true,
			},
		},
		{
			name: "all nullable fields null",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "name", "smtp_host", "smtp_port", "security_type", "username",
					"from_email", "from_name", "reply_to_email", "connection_timeout",
					"read_timeout", "max_connections", "max_emails_per_hour",
					"max_emails_per_day", "enabled", "is_default", "verify_ssl",
					"test_mode", "created_at", "updated_at", "created_by",
					"last_tested_at", "test_status", "test_error_message",
				}).AddRow(
					"cfg2", "Test", "smtp.test.com", 587, "starttls", "user",
					"from@test.com", "From Name", nil, 30,
					60, 10, 100, 1000, true, false, true,
					false, now, now, nil,
					nil, nil, nil,
				)

				mock.ExpectQuery("SELECT id, name, smtp_host").WillReturnRows(rows)
			},
			expectFields: map[string]bool{
				"ReplyToEmail":     false,
				"CreatedBy":        false,
				"LastTestedAt":     false,
				"TestStatus":       false,
				"TestErrorMessage": false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupDB(mock)

			service := &EmailService{
				connectionPool: &ConnectionPoolManager{currentDB: db},
			}

			configs, err := service.GetSMTPConfigurations(context.Background())
			require.NoError(t, err)
			require.Len(t, configs, 1)

			cfg := configs[0]

			if tt.expectFields["ReplyToEmail"] {
				assert.NotEmpty(t, cfg.ReplyToEmail)
			} else {
				assert.Empty(t, cfg.ReplyToEmail)
			}

			if tt.expectFields["CreatedBy"] {
				assert.NotEmpty(t, cfg.CreatedBy)
			} else {
				assert.Empty(t, cfg.CreatedBy)
			}

			if tt.expectFields["LastTestedAt"] {
				assert.NotNil(t, cfg.LastTestedAt)
			} else {
				assert.Nil(t, cfg.LastTestedAt)
			}

			if tt.expectFields["TestStatus"] {
				assert.NotEmpty(t, cfg.TestStatus)
			} else {
				assert.Empty(t, cfg.TestStatus)
			}

			if tt.expectFields["TestErrorMessage"] {
				assert.NotEmpty(t, cfg.TestErrorMessage)
			} else {
				assert.Empty(t, cfg.TestErrorMessage)
			}
		})
	}
}
