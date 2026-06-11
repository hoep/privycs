package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	texttemplate "text/template"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
)

// GetEmailTemplates retrieves email templates
func (s *EmailService) GetEmailTemplates(ctx context.Context, category string) ([]*EmailTemplate, error) {
	db := s.connectionPool.GetDB()

	query := `
		SELECT id, template_key, name, description, subject, html_content,
		       text_content, required_variables, optional_variables,
		       category, priority, enabled, created_at, updated_at,
		       created_by, version
		FROM email_templates
	`

	var args []interface{}
	if category != "" {
		query += " WHERE category = $1"
		args = append(args, category)
	}
	query += " ORDER BY category, name"

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query email templates: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var templates []*EmailTemplate
	for rows.Next() {
		var template EmailTemplate
		var description, textContent, optionalVariablesJSON sql.NullString
		var requiredVariablesJSON string
		var createdBy sql.NullString

		err := rows.Scan(
			&template.ID, &template.TemplateKey, &template.Name, &description,
			&template.Subject, &template.HTMLContent, &textContent,
			&requiredVariablesJSON, &optionalVariablesJSON, &template.Category,
			&template.Priority, &template.Enabled, &template.CreatedAt,
			&template.UpdatedAt, &createdBy, &template.Version,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan email template: %w", err)
		}

		if description.Valid {
			template.Description = description.String
		}
		if textContent.Valid {
			template.TextContent = textContent.String
		}
		if createdBy.Valid {
			template.CreatedBy = createdBy.String
		}

		// Parse JSON arrays
		if err := json.Unmarshal([]byte(requiredVariablesJSON), &template.RequiredVariables); err != nil {
			logger.Warning("failed to parse required variables for template %s: %v", template.ID, err)
			template.RequiredVariables = []string{}
		}

		if optionalVariablesJSON.Valid {
			if err := json.Unmarshal([]byte(optionalVariablesJSON.String), &template.OptionalVariables); err != nil {
				logger.Warning("failed to parse optional variables for template %s: %v", template.ID, err)
			}
		}

		templates = append(templates, &template)
	}

	return templates, nil
}

// RenderEmailTemplate renders an email template with variables
func (s *EmailService) RenderEmailTemplate(ctx context.Context, templateKey string, variables map[string]interface{}) (*EmailQueueItem, error) {
	db := s.connectionPool.GetDB()

	// Get template
	query := `
		SELECT id, template_key, name, subject, html_content, text_content,
		       required_variables, priority
		FROM email_templates
		WHERE template_key = $1 AND enabled = true
	`

	var template EmailTemplate
	var textContent sql.NullString
	var requiredVariablesJSON string

	err := db.QueryRowContext(ctx, query, templateKey).Scan(
		&template.ID, &template.TemplateKey, &template.Name,
		&template.Subject, &template.HTMLContent, &textContent,
		&requiredVariablesJSON, &template.Priority,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("email template not found: %s", templateKey)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get email template: %w", err)
	}

	if textContent.Valid {
		template.TextContent = textContent.String
	}

	// Parse required variables
	if err := json.Unmarshal([]byte(requiredVariablesJSON), &template.RequiredVariables); err != nil {
		return nil, fmt.Errorf("failed to parse required variables: %w", err)
	}

	// Validate required variables
	for _, required := range template.RequiredVariables {
		if _, exists := variables[required]; !exists {
			return nil, fmt.Errorf("required template variable missing: %s", required)
		}
	}

	// Render templates
	renderedSubject, err := s.renderTemplate(template.Subject, variables)
	if err != nil {
		return nil, fmt.Errorf("failed to render subject: %w", err)
	}

	renderedHTML, err := s.renderTemplate(template.HTMLContent, variables)
	if err != nil {
		return nil, fmt.Errorf("failed to render HTML content: %w", err)
	}

	var renderedText string
	if template.TextContent != "" {
		renderedText, err = s.renderTemplate(template.TextContent, variables)
		if err != nil {
			return nil, fmt.Errorf("failed to render text content: %w", err)
		}
	}

	// Create email queue item
	email := &EmailQueueItem{
		ID:                uuid.New().String(),
		TemplateID:        template.ID,
		Subject:           renderedSubject,
		HTMLContent:       renderedHTML,
		TextContent:       renderedText,
		TemplateVariables: variables,
		Priority:          template.Priority,
		SendAfter:         time.Now(),
		MaxAttempts:       s.config.MaxRetryAttempts,
		Status:            "pending",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	return email, nil
}

// renderTemplate renders a template with variables
func (s *EmailService) renderTemplate(templateStr string, variables map[string]interface{}) (string, error) {
	tmpl, err := texttemplate.New("email").Parse(templateStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buffer bytes.Buffer
	err = tmpl.Execute(&buffer, variables)
	if err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buffer.String(), nil
}
