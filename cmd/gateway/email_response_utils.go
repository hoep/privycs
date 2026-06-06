package main

import (
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// Email response utilities

// writeJSONResponse writes JSON response with given status code
func writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Info("Failed to encode JSON response: %v", err)
	}
}

// writeSuccessResponse writes successful JSON response
func writeSuccessResponse(w http.ResponseWriter, data interface{}) {
	writeJSONResponse(w, http.StatusOK, data)
}

// writeCreatedResponse writes created response
func writeCreatedResponse(w http.ResponseWriter, data interface{}) {
	writeJSONResponse(w, http.StatusCreated, data)
}

// writeErrorResponse writes error response
func writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	response := APIResponse{
		Success: false,
		Message: message,
	}
	writeJSONResponse(w, statusCode, response)
}

// writeBadRequestResponse writes bad request error
func writeBadRequestResponse(w http.ResponseWriter, message string) {
	writeErrorResponse(w, http.StatusBadRequest, message)
}

// writeNotFoundResponse writes not found error
func writeNotFoundResponse(w http.ResponseWriter, message string) {
	writeErrorResponse(w, http.StatusNotFound, message)
}

// writeInternalErrorResponse writes internal server error
func writeInternalErrorResponse(w http.ResponseWriter, message string) {
	writeErrorResponse(w, http.StatusInternalServerError, message)
}

// writeConflictResponse writes conflict error
func writeConflictResponse(w http.ResponseWriter, message string) {
	writeErrorResponse(w, http.StatusConflict, message)
}

// removeSMTPPasswordFromResponse removes password from SMTP config
func removeSMTPPasswordFromResponse(config *SMTPConfiguration) {
	if config != nil {
		config.Password = ""
	}
}

// removeSMTPPasswordsFromResponse removes passwords from SMTP configs slice
func removeSMTPPasswordsFromResponse(configs []*SMTPConfiguration) {
	for _, config := range configs {
		removeSMTPPasswordFromResponse(config)
	}
}

// createSMTPConfigResponse creates SMTP configuration response
func createSMTPConfigResponse(success bool, configs []*SMTPConfiguration, config *SMTPConfiguration, message string) SMTPConfigResponse {
	if configs != nil {
		removeSMTPPasswordsFromResponse(configs)
	}
	if config != nil {
		removeSMTPPasswordFromResponse(config)
	}

	return SMTPConfigResponse{
		Success:        success,
		Configurations: configs,
		Configuration:  config,
		Message:        message,
	}
}

// createEmailSendResponse creates email send response
func createEmailSendResponse(success bool, message string, email *EmailQueueItem, errorMsg string) EmailSendResponse {
	return EmailSendResponse{
		Success: success,
		Message: message,
		Email:   email,
		Error:   errorMsg,
	}
}

// createFrontendConfigResponse creates frontend config response
func createFrontendConfigResponse(config map[string]interface{}) FrontendEmailConfigResponse {
	return FrontendEmailConfigResponse{
		Success: true,
		Config:  config,
	}
}

// createDefaultFrontendConfig creates default frontend email config
func createDefaultFrontendConfig() map[string]interface{} {
	return map[string]interface{}{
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

// createFrontendConfigFromSMTP creates frontend config from SMTP configuration
func createFrontendConfigFromSMTP(config *SMTPConfiguration) map[string]interface{} {
	return map[string]interface{}{
		"enabled":    config.Enabled,
		"host":       config.SMTPHost,
		"port":       config.SMTPPort,
		"username":   config.Username,
		"password":   "", // Never send password
		"encryption": services.ConvertSecurityTypeToFrontend(config.SecurityType),
		"fromEmail":  config.FromEmail,
		"fromName":   config.FromName,
	}
}
