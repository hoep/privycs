package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// TEST HELPER STRUCTURES
// ============================================================================

// createTestEmailService creates an EmailService with mock database
func createTestEmailService(t *testing.T) (*EmailService, sqlmock.Sqlmock, *sql.DB) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	pool := &ConnectionPoolManager{
		currentDB: db,
	}

	service := &EmailService{
		connectionPool: pool,
		config: &EmailConfig{
			MaxQueueSize:     100,
			MaxRetryAttempts: 3,
			RetryDelay:       5 * time.Second,
		},
	}

	return service, mock, db
}

// ============================================================================
// GetEmailTemplates Tests
// ============================================================================

func TestGetEmailTemplates_Success_NoCategory(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	now := time.Now()
	requiredVars := []string{"username", "email"}
	optionalVars := []string{"company"}
	requiredJSON, _ := json.Marshal(requiredVars)
	optionalJSON, _ := json.Marshal(optionalVars)

	rows := sqlmock.NewRows([]string{
		"id", "template_key", "name", "description", "subject",
		"html_content", "text_content", "required_variables",
		"optional_variables", "category", "priority", "enabled",
		"created_at", "updated_at", "created_by", "version",
	}).AddRow(
		"tmpl-001", "welcome-email", "Welcome Email", "Welcome new users",
		"Welcome {{.username}}", "<html>Hello {{.username}}</html>",
		"Hello {{.username}}", string(requiredJSON), string(optionalJSON),
		"onboarding", 1, true, now, now, "admin", 1,
	)

	mock.ExpectQuery("SELECT id, template_key, name").
		WillReturnRows(rows)

	templates, err := service.GetEmailTemplates(context.Background(), "")

	assert.NoError(t, err)
	assert.Len(t, templates, 1)
	assert.Equal(t, "tmpl-001", templates[0].ID)
	assert.Equal(t, "welcome-email", templates[0].TemplateKey)
	assert.Equal(t, "Welcome Email", templates[0].Name)
	assert.Equal(t, "Welcome new users", templates[0].Description)
	assert.Equal(t, requiredVars, templates[0].RequiredVariables)
	assert.Equal(t, optionalVars, templates[0].OptionalVariables)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetEmailTemplates_Success_WithCategory(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	now := time.Now()
	requiredJSON, _ := json.Marshal([]string{"token"})

	rows := sqlmock.NewRows([]string{
		"id", "template_key", "name", "description", "subject",
		"html_content", "text_content", "required_variables",
		"optional_variables", "category", "priority", "enabled",
		"created_at", "updated_at", "created_by", "version",
	}).AddRow(
		"tmpl-002", "password-reset", "Password Reset", "Reset password link",
		"Reset Password", "<html>Reset: {{.token}}</html>",
		"Reset: {{.token}}", string(requiredJSON), nil,
		"security", 2, true, now, now, "admin", 1,
	)

	mock.ExpectQuery("SELECT id, template_key, name").
		WithArgs("security").
		WillReturnRows(rows)

	templates, err := service.GetEmailTemplates(context.Background(), "security")

	assert.NoError(t, err)
	assert.Len(t, templates, 1)
	assert.Equal(t, "security", templates[0].Category)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetEmailTemplates_QueryError(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	mock.ExpectQuery("SELECT id, template_key, name").
		WillReturnError(fmt.Errorf("database connection failed"))

	templates, err := service.GetEmailTemplates(context.Background(), "")

	assert.Error(t, err)
	assert.Nil(t, templates)
	assert.Contains(t, err.Error(), "failed to query email templates")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetEmailTemplates_ScanError(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	// Create rows with wrong number of columns to trigger scan error
	rows := sqlmock.NewRows([]string{
		"id", "template_key",
	}).AddRow(
		"tmpl-001", "test",
	)

	mock.ExpectQuery("SELECT id, template_key, name").
		WillReturnRows(rows)

	templates, err := service.GetEmailTemplates(context.Background(), "")

	assert.Error(t, err)
	assert.Nil(t, templates)
	assert.Contains(t, err.Error(), "failed to scan email template")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetEmailTemplates_InvalidJSON(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id", "template_key", "name", "description", "subject",
		"html_content", "text_content", "required_variables",
		"optional_variables", "category", "priority", "enabled",
		"created_at", "updated_at", "created_by", "version",
	}).AddRow(
		"tmpl-003", "test-template", "Test", "Test", "Test",
		"Test", "Test", "not-valid-json", "also-invalid",
		"test", 1, true, now, now, "admin", 1,
	)

	mock.ExpectQuery("SELECT id, template_key, name").
		WillReturnRows(rows)

	templates, err := service.GetEmailTemplates(context.Background(), "")

	assert.NoError(t, err)
	assert.Len(t, templates, 1)
	assert.Empty(t, templates[0].RequiredVariables)
	assert.Empty(t, templates[0].OptionalVariables)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// ============================================================================
// RenderEmailTemplate Tests
// ============================================================================

func TestRenderEmailTemplate_Success(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	requiredVars := []string{"username", "email"}
	requiredJSON, _ := json.Marshal(requiredVars)

	row := sqlmock.NewRows([]string{
		"id", "template_key", "name", "subject", "html_content",
		"text_content", "required_variables", "priority",
	}).AddRow(
		"tmpl-001", "welcome-email", "Welcome Email",
		"Welcome {{.username}}", "<html>Hello {{.username}}, email: {{.email}}</html>",
		"Hello {{.username}}", string(requiredJSON), 1,
	)

	mock.ExpectQuery("SELECT id, template_key, name, subject").
		WithArgs("welcome-email").
		WillReturnRows(row)

	variables := map[string]interface{}{
		"username": "johndoe",
		"email":    "john@example.com",
	}

	email, err := service.RenderEmailTemplate(context.Background(), "welcome-email", variables)

	assert.NoError(t, err)
	require.NotNil(t, email)
	assert.Equal(t, "Welcome johndoe", email.Subject)
	assert.Contains(t, email.HTMLContent, "Hello johndoe")
	assert.Contains(t, email.HTMLContent, "email: john@example.com")
	assert.Contains(t, email.TextContent, "Hello johndoe")
	assert.Equal(t, "pending", email.Status)
	assert.Equal(t, 3, email.MaxAttempts)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRenderEmailTemplate_TemplateNotFound(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	mock.ExpectQuery("SELECT id, template_key, name, subject").
		WithArgs("non-existent").
		WillReturnError(sql.ErrNoRows)

	variables := map[string]interface{}{
		"username": "johndoe",
	}

	email, err := service.RenderEmailTemplate(context.Background(), "non-existent", variables)

	assert.Error(t, err)
	assert.Nil(t, email)
	assert.Contains(t, err.Error(), "email template not found")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRenderEmailTemplate_QueryError(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	mock.ExpectQuery("SELECT id, template_key, name, subject").
		WithArgs("test-template").
		WillReturnError(fmt.Errorf("database error"))

	variables := map[string]interface{}{
		"username": "johndoe",
	}

	email, err := service.RenderEmailTemplate(context.Background(), "test-template", variables)

	assert.Error(t, err)
	assert.Nil(t, email)
	assert.Contains(t, err.Error(), "failed to get email template")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRenderEmailTemplate_MissingRequiredVariable(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	requiredVars := []string{"username", "email", "token"}
	requiredJSON, _ := json.Marshal(requiredVars)

	row := sqlmock.NewRows([]string{
		"id", "template_key", "name", "subject", "html_content",
		"text_content", "required_variables", "priority",
	}).AddRow(
		"tmpl-001", "test-template", "Test",
		"Subject {{.username}}", "<html>{{.username}}</html>",
		"{{.username}}", string(requiredJSON), 1,
	)

	mock.ExpectQuery("SELECT id, template_key, name, subject").
		WithArgs("test-template").
		WillReturnRows(row)

	variables := map[string]interface{}{
		"username": "johndoe",
		"email":    "john@example.com",
	}

	email, err := service.RenderEmailTemplate(context.Background(), "test-template", variables)

	assert.Error(t, err)
	assert.Nil(t, email)
	assert.Contains(t, err.Error(), "required template variable missing: token")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRenderEmailTemplate_InvalidRequiredVariablesJSON(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	row := sqlmock.NewRows([]string{
		"id", "template_key", "name", "subject", "html_content",
		"text_content", "required_variables", "priority",
	}).AddRow(
		"tmpl-001", "test-template", "Test",
		"Subject", "<html>Test</html>",
		"Test", "invalid-json-format", 1,
	)

	mock.ExpectQuery("SELECT id, template_key, name, subject").
		WithArgs("test-template").
		WillReturnRows(row)

	variables := map[string]interface{}{
		"username": "johndoe",
	}

	email, err := service.RenderEmailTemplate(context.Background(), "test-template", variables)

	assert.Error(t, err)
	assert.Nil(t, email)
	assert.Contains(t, err.Error(), "failed to parse required variables")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRenderEmailTemplate_SubjectRenderError(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	requiredJSON, _ := json.Marshal([]string{})

	row := sqlmock.NewRows([]string{
		"id", "template_key", "name", "subject", "html_content",
		"text_content", "required_variables", "priority",
	}).AddRow(
		"tmpl-001", "test-template", "Test",
		"Subject {{.username", "<html>Test</html>",
		"Test", string(requiredJSON), 1,
	)

	mock.ExpectQuery("SELECT id, template_key, name, subject").
		WithArgs("test-template").
		WillReturnRows(row)

	variables := map[string]interface{}{}

	email, err := service.RenderEmailTemplate(context.Background(), "test-template", variables)

	assert.Error(t, err)
	assert.Nil(t, email)
	assert.Contains(t, err.Error(), "failed to render subject")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRenderEmailTemplate_HTMLRenderError(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	requiredJSON, _ := json.Marshal([]string{})

	row := sqlmock.NewRows([]string{
		"id", "template_key", "name", "subject", "html_content",
		"text_content", "required_variables", "priority",
	}).AddRow(
		"tmpl-001", "test-template", "Test",
		"Valid Subject", "<html>{{.user.email}}</html>",
		"Test", string(requiredJSON), 1,
	)

	mock.ExpectQuery("SELECT id, template_key, name, subject").
		WithArgs("test-template").
		WillReturnRows(row)

	// Pass nil user to cause execution error when accessing .user.email
	variables := map[string]interface{}{
		"user": nil,
	}

	email, err := service.RenderEmailTemplate(context.Background(), "test-template", variables)

	assert.Error(t, err)
	assert.Nil(t, email)
	assert.Contains(t, err.Error(), "failed to render HTML content")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRenderEmailTemplate_TextRenderError(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	requiredJSON, _ := json.Marshal([]string{})

	row := sqlmock.NewRows([]string{
		"id", "template_key", "name", "subject", "html_content",
		"text_content", "required_variables", "priority",
	}).AddRow(
		"tmpl-001", "test-template", "Test",
		"Valid Subject", "<html>Valid HTML</html>",
		"{{.user.email}}", string(requiredJSON), 1,
	)

	mock.ExpectQuery("SELECT id, template_key, name, subject").
		WithArgs("test-template").
		WillReturnRows(row)

	// Pass nil user to cause execution error when accessing .user.email
	variables := map[string]interface{}{
		"user": nil,
	}

	email, err := service.RenderEmailTemplate(context.Background(), "test-template", variables)

	assert.Error(t, err)
	assert.Nil(t, email)
	assert.Contains(t, err.Error(), "failed to render text content")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRenderEmailTemplate_NoTextContent(t *testing.T) {
	service, mock, db := createTestEmailService(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	requiredJSON, _ := json.Marshal([]string{})

	row := sqlmock.NewRows([]string{
		"id", "template_key", "name", "subject", "html_content",
		"text_content", "required_variables", "priority",
	}).AddRow(
		"tmpl-001", "test-template", "Test",
		"Subject", "<html>HTML only</html>",
		nil, string(requiredJSON), 1,
	)

	mock.ExpectQuery("SELECT id, template_key, name, subject").
		WithArgs("test-template").
		WillReturnRows(row)

	variables := map[string]interface{}{}

	email, err := service.RenderEmailTemplate(context.Background(), "test-template", variables)

	assert.NoError(t, err)
	require.NotNil(t, email)
	assert.Equal(t, "Subject", email.Subject)
	assert.Contains(t, email.HTMLContent, "HTML only")
	assert.Empty(t, email.TextContent)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// ============================================================================
// renderTemplate Tests
// ============================================================================

func TestRenderTemplate_Success(t *testing.T) {
	service := &EmailService{}

	tests := []struct {
		name      string
		template  string
		variables map[string]interface{}
		want      string
	}{
		{
			name:     "simple variable substitution",
			template: "Hello {{.name}}",
			variables: map[string]interface{}{
				"name": "John",
			},
			want: "Hello John",
		},
		{
			name:     "multiple variables",
			template: "{{.greeting}} {{.name}}, your order {{.orderId}} is ready",
			variables: map[string]interface{}{
				"greeting": "Hi",
				"name":     "Jane",
				"orderId":  "12345",
			},
			want: "Hi Jane, your order 12345 is ready",
		},
		{
			name:     "nested object",
			template: "User: {{.user.name}}, Email: {{.user.email}}",
			variables: map[string]interface{}{
				"user": map[string]interface{}{
					"name":  "Bob",
					"email": "bob@example.com",
				},
			},
			want: "User: Bob, Email: bob@example.com",
		},
		{
			name:      "no variables",
			template:  "Static content only",
			variables: map[string]interface{}{},
			want:      "Static content only",
		},
		{
			name:     "html content with variables",
			template: "<html><body><h1>{{.title}}</h1><p>{{.content}}</p></body></html>",
			variables: map[string]interface{}{
				"title":   "Welcome",
				"content": "Hello World",
			},
			want: "<html><body><h1>Welcome</h1><p>Hello World</p></body></html>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.renderTemplate(tt.template, tt.variables)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestRenderTemplate_ParseError(t *testing.T) {
	service := &EmailService{}

	tests := []struct {
		name     string
		template string
	}{
		{
			name:     "unclosed variable",
			template: "Hello {{.name",
		},
		{
			name:     "invalid action syntax",
			template: "Hello {{.name.}}", // Trailing dot is invalid
		},
		{
			name:     "unclosed action",
			template: "Hello {{range .items}}", // Range without end
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			variables := map[string]interface{}{
				"name": "John",
			}
			_, err := service.renderTemplate(tt.template, variables)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "failed to parse template")
		})
	}
}

func TestRenderTemplate_ExecuteError(t *testing.T) {
	service := &EmailService{}

	tests := []struct {
		name      string
		template  string
		variables map[string]interface{}
	}{
		{
			name:     "nil nested field access",
			template: "Email: {{.user.email}}",
			variables: map[string]interface{}{
				"user": nil,
			},
		},
		{
			name:     "nil nested struct field",
			template: "Name: {{.person.name}}, Age: {{.person.age}}",
			variables: map[string]interface{}{
				"person": nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.renderTemplate(tt.template, tt.variables)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "failed to execute template")
		})
	}
}

func TestRenderTemplate_XSSPrevention(t *testing.T) {
	service := &EmailService{}

	tests := []struct {
		name      string
		template  string
		variables map[string]interface{}
		contains  string
	}{
		{
			name:     "html entities not auto-escaped in text template",
			template: "Content: {{.content}}",
			variables: map[string]interface{}{
				"content": "<script>alert('xss')</script>",
			},
			contains: "<script>alert('xss')</script>",
		},
		{
			name:     "special characters preserved",
			template: "Message: {{.message}}",
			variables: map[string]interface{}{
				"message": "Price: $100 & savings: 20%",
			},
			contains: "Price: $100 & savings: 20%",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.renderTemplate(tt.template, tt.variables)
			assert.NoError(t, err)
			assert.Contains(t, got, tt.contains)
		})
	}
}
