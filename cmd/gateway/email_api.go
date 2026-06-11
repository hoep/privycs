package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// Email API Handlers for SMTP configuration and email management

// GetSMTPConfigurationsHandler returns all SMTP configurations (admin only)
func (g *Gateway) GetSMTPConfigurationsHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	configs, err := businessLogic.GetSMTPConfigurations(r.Context())
	if err != nil {
		logger.Info("Failed to get SMTP configurations: %v", err)
		writeInternalErrorResponse(w, "Internal server error")
		return
	}

	// Response
	response := createSMTPConfigResponse(true, configs, nil, "")
	writeSuccessResponse(w, response)
}

// GetSMTPConfigurationHandler returns a specific SMTP configuration (admin only)
func (g *Gateway) GetSMTPConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Extract route parameter
	vars := mux.Vars(r)
	configID := vars["id"]

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	config, err := businessLogic.GetSMTPConfiguration(r.Context(), configID)
	if err != nil {
		if err.Error() == "SMTP configuration not found" {
			writeNotFoundResponse(w, "Configuration not found")
			return
		}
		logger.Info("Failed to get SMTP configuration %s: %v", configID, err)
		writeInternalErrorResponse(w, "Internal server error")
		return
	}

	// Response
	response := createSMTPConfigResponse(true, nil, config, "")
	writeSuccessResponse(w, response)
}

// CreateSMTPConfigurationHandler creates a new SMTP configuration (admin only)
func (g *Gateway) CreateSMTPConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Parse request
	var config SMTPConfiguration
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		writeBadRequestResponse(w, "Invalid JSON")
		return
	}

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	err := businessLogic.CreateSMTPConfiguration(r.Context(), &config, authResult.Claims.UserID)
	if err != nil {
		logger.Info("Failed to create SMTP configuration: %v", err)
		if validationErr, ok := err.(*EmailValidationError); ok {
			writeBadRequestResponse(w, validationErr.Error())
			return
		}
		if err.Error() == "name, smtp_host, and from_email are required" {
			writeBadRequestResponse(w, err.Error())
			return
		}
		writeInternalErrorResponse(w, "Internal server error")
		return
	}

	// Response
	response := createSMTPConfigResponse(true, nil, &config, "SMTP configuration created successfully")
	writeCreatedResponse(w, response)
}

// UpdateSMTPConfigurationHandler updates an SMTP configuration (admin only)
func (g *Gateway) UpdateSMTPConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Extract route parameter
	vars := mux.Vars(r)
	configID := vars["id"]

	// Parse request
	var updates SMTPConfiguration
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		writeBadRequestResponse(w, "Invalid JSON")
		return
	}

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	err := businessLogic.UpdateSMTPConfiguration(r.Context(), configID, &updates, authResult.Claims.UserID)
	if err != nil {
		if validationErr, ok := err.(*EmailValidationError); ok {
			writeBadRequestResponse(w, validationErr.Error())
			return
		}
		if err.Error() == "SMTP configuration not found" {
			writeNotFoundResponse(w, "Configuration not found")
			return
		}
		logger.Info("Failed to update SMTP configuration %s: %v", configID, err)
		writeInternalErrorResponse(w, "Internal server error")
		return
	}

	// Response
	response := APIResponse{
		Success: true,
		Message: "SMTP configuration updated successfully",
	}
	writeSuccessResponse(w, response)
}

// DeleteSMTPConfigurationHandler deletes an SMTP configuration (admin only)
func (g *Gateway) DeleteSMTPConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Extract route parameter
	vars := mux.Vars(r)
	configID := vars["id"]

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	err := businessLogic.DeleteSMTPConfiguration(r.Context(), configID)
	if err != nil {
		if err.Error() == "SMTP configuration not found" {
			writeNotFoundResponse(w, "Configuration not found")
			return
		}
		if err.Error() == fmt.Sprintf("cannot delete SMTP configuration: %d emails are queued using this configuration", 0) {
			writeConflictResponse(w, "Cannot delete configuration: emails are queued using this configuration")
			return
		}
		logger.Info("Failed to delete SMTP configuration %s: %v", configID, err)
		writeInternalErrorResponse(w, "Internal server error")
		return
	}

	// Response
	response := APIResponse{
		Success: true,
		Message: "SMTP configuration deleted successfully",
	}
	writeSuccessResponse(w, response)
}

// TestSMTPConfigurationHandler tests SMTP configuration (admin only)
func (g *Gateway) TestSMTPConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Extract route parameter
	vars := mux.Vars(r)
	configID := vars["id"]

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	err := businessLogic.TestSMTPConfiguration(r.Context(), configID)
	if err != nil {
		response := APIResponse{
			Success: false,
			Message: "SMTP configuration test failed",
			Error:   err.Error(),
		}
		writeJSONResponse(w, http.StatusBadRequest, response)
		return
	}

	// Response
	response := APIResponse{
		Success: true,
		Message: "SMTP configuration test successful",
	}
	writeSuccessResponse(w, response)
}

// SendTestEmailHandler sends a test email (admin only)
func (g *Gateway) SendTestEmailHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Extract route parameter
	vars := mux.Vars(r)
	configID := vars["id"]

	// Parse request
	var requestBody TestEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		writeBadRequestResponse(w, "Invalid JSON")
		return
	}

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	err := businessLogic.SendTestEmail(r.Context(), configID, &requestBody)
	if err != nil {
		if validationErr, ok := err.(*EmailValidationError); ok {
			writeBadRequestResponse(w, validationErr.Error())
			return
		}
		if err.Error() == "SMTP configuration not found" {
			writeNotFoundResponse(w, "Configuration not found")
			return
		}
		logger.Info("Failed to send test email: %v", err)
		response := createEmailSendResponse(false, "Failed to send test email", nil, err.Error())
		writeJSONResponse(w, http.StatusBadRequest, response)
		return
	}

	// Response
	response := createEmailSendResponse(true, fmt.Sprintf("Test email sent successfully to %s", requestBody.ToEmail), nil, "")
	writeSuccessResponse(w, response)
}

// GetEmailTemplatesHandler returns email templates (admin only)
func (g *Gateway) GetEmailTemplatesHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Extract query parameter
	category := r.URL.Query().Get("category")

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	templates, err := businessLogic.GetEmailTemplates(r.Context(), category)
	if err != nil {
		logger.Info("Failed to get email templates: %v", err)
		writeInternalErrorResponse(w, "Internal server error")
		return
	}

	// Response
	response := EmailTemplatesResponse{
		Success:   true,
		Templates: templates,
	}
	writeSuccessResponse(w, response)
}

// SendEmailFromTemplateHandler sends an email using a template (admin only)
func (g *Gateway) SendEmailFromTemplateHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Parse request
	var requestBody TemplateEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		writeBadRequestResponse(w, "Invalid JSON")
		return
	}

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	email, err := businessLogic.SendEmailFromTemplate(r.Context(), &requestBody, authResult.Claims.UserID)
	if err != nil {
		if validationErr, ok := err.(*EmailValidationError); ok {
			writeBadRequestResponse(w, validationErr.Error())
			return
		}
		if err.Error() == fmt.Sprintf("email template not found: %s", requestBody.TemplateKey) {
			writeNotFoundResponse(w, "Template not found")
			return
		}
		if err.Error() == fmt.Sprintf("required template variable missing: %s", "variable") {
			writeBadRequestResponse(w, err.Error())
			return
		}
		logger.Info("Failed to render email template %s: %v", requestBody.TemplateKey, err)
		writeInternalErrorResponse(w, "Internal server error")
		return
	}

	// Handle immediate vs scheduled sending
	if email.SendAfter.Before(time.Now()) || email.SendAfter.Equal(time.Now()) {
		// Send immediately
		err = businessLogic.SendEmailImmediately(r.Context(), email)
		if err != nil {
			logger.Info("Failed to send email: %v", err)
			response := createEmailSendResponse(false, "Failed to send email", nil, err.Error())
			writeJSONResponse(w, http.StatusBadRequest, response)
			return
		}

		// Response
		response := createEmailSendResponse(true, fmt.Sprintf("Email sent successfully to %s", requestBody.ToEmail), email, "")
		writeSuccessResponse(w, response)
	} else {
		// Schedule for future sending (TODO: Add to queue)
		response := createEmailSendResponse(true, fmt.Sprintf("Email scheduled for sending at %s", email.SendAfter.Format(time.RFC3339)), email, "")
		writeSuccessResponse(w, response)
	}
}

// GetEmailConfigHandler returns current email configuration (simplified for frontend)
func (g *Gateway) GetEmailConfigHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	activeConfig, err := businessLogic.GetActiveEmailConfig(r.Context())
	if err != nil {
		logger.Info("Failed to get SMTP configurations: %v", err)
		writeInternalErrorResponse(w, "Internal server error")
		return
	}

	// Create simplified config response for frontend
	var configResponse map[string]interface{}
	if activeConfig != nil {
		configResponse = createFrontendConfigFromSMTP(activeConfig)
	} else {
		configResponse = createDefaultFrontendConfig()
	}

	// Response
	response := createFrontendConfigResponse(configResponse)
	writeSuccessResponse(w, response)
}

// SaveEmailConfigHandler saves email configuration (simplified for frontend)
func (g *Gateway) SaveEmailConfigHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Parse request
	var configRequest FrontendEmailConfig
	if err := json.NewDecoder(r.Body).Decode(&configRequest); err != nil {
		writeBadRequestResponse(w, "Invalid JSON")
		return
	}

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	err := businessLogic.SaveFrontendEmailConfig(r.Context(), &configRequest, authResult.Claims.UserID)
	if err != nil {
		if validationErr, ok := err.(*EmailValidationError); ok {
			writeBadRequestResponse(w, validationErr.Error())
			return
		}
		logger.Info("Failed to save SMTP configuration: %v", err)
		writeInternalErrorResponse(w, "Failed to save configuration")
		return
	}

	// Response
	response := APIResponse{
		Success: true,
		Message: "SMTP configuration saved successfully",
	}
	writeSuccessResponse(w, response)
}

// TestEmailConfigHandler tests email configuration (simplified for frontend)
func (g *Gateway) TestEmailConfigHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	authResult := g.validateEmailAdminAuth(r)
	if authResult.Error != nil {
		writeAuthError(w, authResult.Error)
		return
	}

	// Parse request
	var testRequest FrontendEmailTestRequest
	if err := json.NewDecoder(r.Body).Decode(&testRequest); err != nil {
		writeBadRequestResponse(w, "Invalid JSON")
		return
	}

	// Business logic
	businessLogic := NewEmailBusinessLogic(g.emailService)
	err := businessLogic.TestFrontendEmailConfig(&testRequest)
	if err != nil {
		logger.Info("Failed to send test email: %v", err)
		response := createEmailSendResponse(false, "SMTP test failed", nil, err.Error())
		writeJSONResponse(w, http.StatusBadRequest, response)
		return
	}

	// Response
	response := createEmailSendResponse(true, fmt.Sprintf("Test email sent successfully to %s", testRequest.Username), nil, "")
	writeSuccessResponse(w, response)
}
