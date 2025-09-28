package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// Email API Handlers for SMTP configuration and email management

// GetSMTPConfigurationsHandler returns all SMTP configurations (admin only)
func (g *Gateway) GetSMTPConfigurationsHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	configs, err := g.emailService.GetSMTPConfigurations()
	if err != nil {
		log.Printf("Failed to get SMTP configurations: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Remove passwords from response
	for _, config := range configs {
		config.Password = ""
	}

	response := map[string]interface{}{
		"success":        true,
		"configurations": configs,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetSMTPConfigurationHandler returns a specific SMTP configuration (admin only)
func (g *Gateway) GetSMTPConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	configID := vars["id"]

	config, err := g.emailService.GetSMTPConfiguration(configID)
	if err != nil {
		if err.Error() == "SMTP configuration not found" {
			http.Error(w, "Configuration not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to get SMTP configuration %s: %v", configID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Remove password from response
	config.Password = ""

	response := map[string]interface{}{
		"success":       true,
		"configuration": config,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// CreateSMTPConfigurationHandler creates a new SMTP configuration (admin only)
func (g *Gateway) CreateSMTPConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	var config SMTPConfiguration
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if config.Name == "" {
		http.Error(w, "Configuration name is required", http.StatusBadRequest)
		return
	}
	if config.SMTPHost == "" {
		http.Error(w, "SMTP host is required", http.StatusBadRequest)
		return
	}
	if config.FromEmail == "" {
		http.Error(w, "From email is required", http.StatusBadRequest)
		return
	}

	// Validate email format
	if !isValidEmail(config.FromEmail) {
		http.Error(w, "Invalid from email format", http.StatusBadRequest)
		return
	}
	if config.ReplyToEmail != "" && !isValidEmail(config.ReplyToEmail) {
		http.Error(w, "Invalid reply-to email format", http.StatusBadRequest)
		return
	}

	// Validate port range
	if config.SMTPPort <= 0 || config.SMTPPort > 65535 {
		config.SMTPPort = 587 // Default
	}

	// Validate security type
	if config.SecurityType != "NONE" && config.SecurityType != "SSL" && config.SecurityType != "STARTTLS" {
		config.SecurityType = "STARTTLS" // Default
	}

	err = g.emailService.CreateSMTPConfiguration(&config, claims.UserID)
	if err != nil {
		log.Printf("Failed to create SMTP configuration: %v", err)
		if err.Error() == "name, smtp_host, and from_email are required" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Remove password from response
	config.Password = ""

	response := map[string]interface{}{
		"success":       true,
		"message":       "SMTP configuration created successfully",
		"configuration": config,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// UpdateSMTPConfigurationHandler updates an SMTP configuration (admin only)
func (g *Gateway) UpdateSMTPConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	configID := vars["id"]

	var updates SMTPConfiguration
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate email formats if provided
	if updates.FromEmail != "" && !isValidEmail(updates.FromEmail) {
		http.Error(w, "Invalid from email format", http.StatusBadRequest)
		return
	}
	if updates.ReplyToEmail != "" && !isValidEmail(updates.ReplyToEmail) {
		http.Error(w, "Invalid reply-to email format", http.StatusBadRequest)
		return
	}

	err = g.emailService.UpdateSMTPConfiguration(configID, &updates, claims.UserID)
	if err != nil {
		if err.Error() == "SMTP configuration not found" {
			http.Error(w, "Configuration not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to update SMTP configuration %s: %v", configID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "SMTP configuration updated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// DeleteSMTPConfigurationHandler deletes an SMTP configuration (admin only)
func (g *Gateway) DeleteSMTPConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	configID := vars["id"]

	err = g.emailService.DeleteSMTPConfiguration(configID)
	if err != nil {
		if err.Error() == "SMTP configuration not found" {
			http.Error(w, "Configuration not found", http.StatusNotFound)
			return
		}
		if err.Error() == fmt.Sprintf("cannot delete SMTP configuration: %d emails are queued using this configuration", 0) {
			http.Error(w, "Cannot delete configuration: emails are queued using this configuration", http.StatusConflict)
			return
		}
		log.Printf("Failed to delete SMTP configuration %s: %v", configID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "SMTP configuration deleted successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// TestSMTPConfigurationHandler tests SMTP configuration (admin only)
func (g *Gateway) TestSMTPConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	configID := vars["id"]

	err = g.emailService.TestSMTPConfiguration(configID)
	if err != nil {
		response := map[string]interface{}{
			"success": false,
			"message": "SMTP configuration test failed",
			"error":   err.Error(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "SMTP configuration test successful",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// SendTestEmailHandler sends a test email (admin only)
func (g *Gateway) SendTestEmailHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	configID := vars["id"]

	var requestBody struct {
		ToEmail string `json:"to_email"`
		Subject string `json:"subject"`
		Message string `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate inputs
	if requestBody.ToEmail == "" {
		http.Error(w, "To email is required", http.StatusBadRequest)
		return
	}
	if !isValidEmail(requestBody.ToEmail) {
		http.Error(w, "Invalid email format", http.StatusBadRequest)
		return
	}
	if requestBody.Subject == "" {
		requestBody.Subject = "Test Email from Privycs"
	}
	if requestBody.Message == "" {
		requestBody.Message = "This is a test email sent from Privycs email service."
	}

	// Get SMTP configuration
	smtpConfig, err := g.emailService.GetSMTPConfiguration(configID)
	if err != nil {
		if err.Error() == "SMTP configuration not found" {
			http.Error(w, "Configuration not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to get SMTP configuration %s: %v", configID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Create test email
	testEmail := &EmailQueueItem{
		ToEmail:     requestBody.ToEmail,
		Subject:     requestBody.Subject,
		TextContent: requestBody.Message,
		HTMLContent: fmt.Sprintf("<p>%s</p>", requestBody.Message),
		Priority:    5,
		SendAfter:   time.Now(),
		Status:      "sending",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Send email immediately (bypass queue for test)
	err = g.emailService.SendEmail(testEmail, smtpConfig)
	if err != nil {
		log.Printf("Failed to send test email: %v", err)
		response := map[string]interface{}{
			"success": false,
			"message": "Failed to send test email",
			"error":   err.Error(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Test email sent successfully to %s", requestBody.ToEmail),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetEmailTemplatesHandler returns email templates (admin only)
func (g *Gateway) GetEmailTemplatesHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	category := r.URL.Query().Get("category")

	templates, err := g.emailService.GetEmailTemplates(category)
	if err != nil {
		log.Printf("Failed to get email templates: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success":   true,
		"templates": templates,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// SendEmailFromTemplateHandler sends an email using a template (admin only)
func (g *Gateway) SendEmailFromTemplateHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only for now (could be extended to allow users to send certain templates)
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	var requestBody struct {
		TemplateKey  string                 `json:"template_key"`
		ToEmail      string                 `json:"to_email"`
		ToName       string                 `json:"to_name"`
		Variables    map[string]interface{} `json:"variables"`
		SMTPConfigID string                 `json:"smtp_config_id"`
		SendAfter    *time.Time             `json:"send_after"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate inputs
	if requestBody.TemplateKey == "" {
		http.Error(w, "Template key is required", http.StatusBadRequest)
		return
	}
	if requestBody.ToEmail == "" {
		http.Error(w, "To email is required", http.StatusBadRequest)
		return
	}
	if !isValidEmail(requestBody.ToEmail) {
		http.Error(w, "Invalid email format", http.StatusBadRequest)
		return
	}
	if requestBody.Variables == nil {
		requestBody.Variables = make(map[string]interface{})
	}

	// Render email from template
	email, err := g.emailService.RenderEmailTemplate(requestBody.TemplateKey, requestBody.Variables)
	if err != nil {
		log.Printf("Failed to render email template %s: %v", requestBody.TemplateKey, err)
		if err.Error() == fmt.Sprintf("email template not found: %s", requestBody.TemplateKey) {
			http.Error(w, "Template not found", http.StatusNotFound)
			return
		}
		if err.Error() == fmt.Sprintf("required template variable missing: %s", "variable") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Set recipient
	email.ToEmail = requestBody.ToEmail
	email.ToName = requestBody.ToName
	email.SMTPConfigID = requestBody.SMTPConfigID
	email.UserID = claims.UserID

	// Set send time
	if requestBody.SendAfter != nil {
		email.SendAfter = *requestBody.SendAfter
	}

	// Queue email for sending (implement queue later)
	// For now, send immediately if no future send time
	if email.SendAfter.Before(time.Now()) || email.SendAfter.Equal(time.Now()) {
		// Get default SMTP configuration if not specified
		if email.SMTPConfigID == "" {
			configs, err := g.emailService.GetSMTPConfigurations()
			if err != nil {
				log.Printf("Failed to get SMTP configurations: %v", err)
				http.Error(w, "No SMTP configuration available", http.StatusInternalServerError)
				return
			}

			// Find default configuration
			var defaultConfig *SMTPConfiguration
			for _, config := range configs {
				if config.IsDefault && config.Enabled {
					defaultConfig = config
					break
				}
			}

			if defaultConfig == nil {
				// Use first enabled configuration
				for _, config := range configs {
					if config.Enabled {
						defaultConfig = config
						break
					}
				}
			}

			if defaultConfig == nil {
				http.Error(w, "No enabled SMTP configuration available", http.StatusInternalServerError)
				return
			}

			email.SMTPConfigID = defaultConfig.ID
		}

		// Get SMTP configuration with credentials
		smtpConfig, err := g.emailService.GetSMTPConfiguration(email.SMTPConfigID)
		if err != nil {
			log.Printf("Failed to get SMTP configuration %s: %v", email.SMTPConfigID, err)
			http.Error(w, "SMTP configuration error", http.StatusInternalServerError)
			return
		}

		// Send email immediately
		err = g.emailService.SendEmail(email, smtpConfig)
		if err != nil {
			log.Printf("Failed to send email: %v", err)
			response := map[string]interface{}{
				"success": false,
				"message": "Failed to send email",
				"error":   err.Error(),
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(response)
			return
		}

		response := map[string]interface{}{
			"success": true,
			"message": fmt.Sprintf("Email sent successfully to %s", requestBody.ToEmail),
			"email":   email,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)

	} else {
		// TODO: Add to queue for future sending
		response := map[string]interface{}{
			"success": true,
			"message": fmt.Sprintf("Email scheduled for sending at %s", email.SendAfter.Format(time.RFC3339)),
			"email":   email,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

// GetEmailConfigHandler returns current email configuration (simplified for frontend)
func (g *Gateway) GetEmailConfigHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	configs, err := g.emailService.GetSMTPConfigurations()
	if err != nil {
		log.Printf("Failed to get SMTP configurations: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Find default or first enabled configuration
	var activeConfig *SMTPConfiguration
	for _, config := range configs {
		if config.IsDefault && config.Enabled {
			activeConfig = config
			break
		}
	}

	if activeConfig == nil {
		for _, config := range configs {
			if config.Enabled {
				activeConfig = config
				break
			}
		}
	}

	// Create simplified config response for frontend
	var configResponse map[string]interface{}
	if activeConfig != nil {
		// Convert SecurityType to frontend format
		frontendEncryption := strings.ToLower(activeConfig.SecurityType)
		if frontendEncryption == "starttls" {
			frontendEncryption = "TLS"
		}

		configResponse = map[string]interface{}{
			"enabled":    activeConfig.Enabled,
			"host":       activeConfig.SMTPHost,
			"port":       activeConfig.SMTPPort,
			"username":   activeConfig.Username,
			"password":   "", // Never send password
			"encryption": frontendEncryption,
			"fromEmail":  activeConfig.FromEmail,
			"fromName":   activeConfig.FromName,
		}
	} else {
		configResponse = map[string]interface{}{
			"enabled":    false,
			"host":       "",
			"port":       587,
			"username":   "",
			"password":   "",
			"encryption": "TLS",
			"fromEmail":  "",
			"fromName":   "Privycs System",
		}
	}

	response := map[string]interface{}{
		"success": true,
		"config":  configResponse,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// SaveEmailConfigHandler saves email configuration (simplified for frontend)
func (g *Gateway) SaveEmailConfigHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	var configRequest struct {
		Enabled    bool   `json:"enabled"`
		Host       string `json:"host"`
		Port       int    `json:"port"`
		Username   string `json:"username"`
		Password   string `json:"password"`
		Encryption string `json:"encryption"`
		FromEmail  string `json:"fromEmail"`
		FromName   string `json:"fromName"`
	}

	if err := json.NewDecoder(r.Body).Decode(&configRequest); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Convert encryption naming
	securityType := "STARTTLS"
	switch strings.ToLower(configRequest.Encryption) {
	case "tls", "starttls":
		securityType = "STARTTLS"
	case "ssl":
		securityType = "SSL"
	case "none":
		securityType = "NONE"
	}

	// Validate required fields if enabled
	if configRequest.Enabled {
		if configRequest.Host == "" {
			http.Error(w, "SMTP host is required", http.StatusBadRequest)
			return
		}
		if configRequest.Username == "" {
			http.Error(w, "SMTP username is required", http.StatusBadRequest)
			return
		}
		if configRequest.FromEmail == "" {
			http.Error(w, "From email is required", http.StatusBadRequest)
			return
		}
		if !isValidEmail(configRequest.FromEmail) {
			http.Error(w, "Invalid from email format", http.StatusBadRequest)
			return
		}
		if configRequest.Port <= 0 || configRequest.Port > 65535 {
			http.Error(w, "Invalid port number", http.StatusBadRequest)
			return
		}
	}

	// Get existing configurations
	configs, err := g.emailService.GetSMTPConfigurations()
	if err != nil {
		log.Printf("Failed to get SMTP configurations: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Find default or first configuration to update
	var targetConfig *SMTPConfiguration
	for _, config := range configs {
		if config.IsDefault {
			targetConfig = config
			break
		}
	}

	// If no default found, use the first configuration (especially one named "Default SMTP")
	if targetConfig == nil && len(configs) > 0 {
		for _, config := range configs {
			if config.Name == "Default SMTP" {
				targetConfig = config
				break
			}
		}
		// If still no "Default SMTP" found, use the first one
		if targetConfig == nil {
			targetConfig = configs[0]
		}
	}

	if targetConfig != nil {
		// Update existing configuration
		updates := SMTPConfiguration{
			Name:              "Default SMTP",
			SMTPHost:          configRequest.Host,
			SMTPPort:          configRequest.Port,
			Username:          configRequest.Username,
			SecurityType:      securityType,
			FromEmail:         configRequest.FromEmail,
			FromName:          configRequest.FromName,
			Enabled:           configRequest.Enabled,
			ConnectionTimeout: 30,
			ReadTimeout:       30,
			MaxConnections:    10,
			MaxEmailsPerHour:  100,
			MaxEmailsPerDay:   1000,
			VerifySSL:         true,
			TestMode:          false,
		}

		// Only update password if provided
		if configRequest.Password != "" {
			updates.Password = configRequest.Password
		}

		err = g.emailService.UpdateSMTPConfiguration(targetConfig.ID, &updates, claims.UserID)
	} else {
		// Create new configuration
		newConfig := SMTPConfiguration{
			Name:              "Default SMTP",
			SMTPHost:          configRequest.Host,
			SMTPPort:          configRequest.Port,
			Username:          configRequest.Username,
			Password:          configRequest.Password,
			SecurityType:      securityType,
			FromEmail:         configRequest.FromEmail,
			FromName:          configRequest.FromName,
			Enabled:           configRequest.Enabled,
			IsDefault:         true,
			ConnectionTimeout: 30,
			ReadTimeout:       30,
			MaxConnections:    10,
			MaxEmailsPerHour:  100,
			MaxEmailsPerDay:   1000,
			VerifySSL:         true,
			TestMode:          false,
		}

		err = g.emailService.CreateSMTPConfiguration(&newConfig, claims.UserID)
	}

	if err != nil {
		log.Printf("Failed to save SMTP configuration: %v", err)
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "SMTP configuration saved successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// TestEmailConfigHandler tests email configuration (simplified for frontend)
func (g *Gateway) TestEmailConfigHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	var testRequest struct {
		Enabled    bool   `json:"enabled"`
		Host       string `json:"host"`
		Port       int    `json:"port"`
		Username   string `json:"username"`
		Password   string `json:"password"`
		Encryption string `json:"encryption"`
		FromEmail  string `json:"fromEmail"`
		FromName   string `json:"fromName"`
	}

	if err := json.NewDecoder(r.Body).Decode(&testRequest); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Convert encryption naming first
	securityType := "STARTTLS"
	switch strings.ToLower(testRequest.Encryption) {
	case "tls", "starttls":
		securityType = "STARTTLS"
	case "ssl":
		securityType = "SSL"
	case "none":
		securityType = "NONE"
	}

	// Create temporary SMTP config for testing
	testConfig := &SMTPConfiguration{
		SMTPHost:     testRequest.Host,
		SMTPPort:     testRequest.Port,
		Username:     testRequest.Username,
		Password:     testRequest.Password,
		SecurityType: securityType,
		FromEmail:    testRequest.FromEmail,
		FromName:     testRequest.FromName,
		Enabled:      true,
	}

	// Create test email
	testEmail := &EmailQueueItem{
		ToEmail: testRequest.Username, // Send to same email as username
		Subject: "Privycs SMTP Configuration Test",
		TextContent: fmt.Sprintf("This is a test email from Privycs.\n\nIf you received this message, your SMTP configuration is working correctly.\n\nConfiguration details:\n- SMTP Server: %s:%d\n- Encryption: %s\n- From: %s <%s>\n\nSent at: %s\n\nBest regards,\nPrivycs System",
			testConfig.SMTPHost, testConfig.SMTPPort, testConfig.SecurityType, testConfig.FromName, testConfig.FromEmail, time.Now().Format(time.RFC3339)),
		HTMLContent: fmt.Sprintf(`<html><body><h2>Privycs SMTP Configuration Test</h2><p>This is a test email from Privycs.</p><p>If you received this message, your SMTP configuration is working correctly.</p><h3>Configuration details:</h3><ul><li>SMTP Server: %s:%d</li><li>Encryption: %s</li><li>From: %s &lt;%s&gt;</li></ul><p>Sent at: %s</p><p>Best regards,<br>Privycs System</p></body></html>`,
			testConfig.SMTPHost, testConfig.SMTPPort, testConfig.SecurityType, testConfig.FromName, testConfig.FromEmail, time.Now().Format(time.RFC3339)),
		Priority:  5,
		SendAfter: time.Now(),
		Status:    "sending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Send test email
	err = g.emailService.SendEmail(testEmail, testConfig)
	if err != nil {
		log.Printf("Failed to send test email: %v", err)
		response := map[string]interface{}{
			"success": false,
			"message": "SMTP test failed",
			"error":   err.Error(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Test email sent successfully to %s", testEmail.ToEmail),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Helper function to validate email format
func isValidEmail(email string) bool {
	// Simple email validation - could be enhanced with more sophisticated regex
	if len(email) < 5 || len(email) > 254 {
		return false
	}

	// Must contain @ symbol
	atIndex := strings.LastIndex(email, "@")
	if atIndex <= 0 || atIndex == len(email)-1 {
		return false
	}

	localPart := email[:atIndex]
	domainPart := email[atIndex+1:]

	// Basic validation
	if len(localPart) == 0 || len(localPart) > 64 {
		return false
	}
	if len(domainPart) == 0 || len(domainPart) > 253 {
		return false
	}

	// Domain must contain at least one dot
	if !strings.Contains(domainPart, ".") {
		return false
	}

	return true
}
