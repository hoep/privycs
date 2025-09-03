package docs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewDocumentationGenerator(t *testing.T) {
	generator := NewDocumentationGenerator()

	if generator == nil {
		t.Fatal("NewDocumentationGenerator() returned nil")
	}

	if generator.version != "v2.0.1" {
		t.Errorf("Expected version v2.0.1, got %s", generator.version)
	}

	if generator.serviceName != "Privycs API Gateway" {
		t.Errorf("Expected service name 'Privycs API Gateway', got %s", generator.serviceName)
	}

	if generator.timestamp.IsZero() {
		t.Error("Timestamp should be set")
	}

	// Verify timestamp is recent (within last minute)
	if time.Since(generator.timestamp) > time.Minute {
		t.Error("Timestamp should be recent")
	}
}

func TestGenerateMarkdownDocs(t *testing.T) {
	generator := NewDocumentationGenerator()

	markdown, err := generator.GenerateMarkdownDocs()
	if err != nil {
		t.Errorf("GenerateMarkdownDocs() error = %v", err)
		return
	}

	if len(markdown) == 0 {
		t.Error("GenerateMarkdownDocs() returned empty string")
	}

	// Test that all major sections are included
	expectedSections := []string{
		"# Privycs API Gateway API Documentation",
		"**Version:** v2.0.1",
		"**Architecture:** Enterprise-grade with bare metal optimizations",
		"## Table of Contents",
		"## Authentication",
		"## Endpoints",
		"### Authentication & Authorization",
		"### User Management",
		"### System Administration",
		"## Error Handling",
		"## Security",
		"## Support",
	}

	for _, section := range expectedSections {
		if !strings.Contains(markdown, section) {
			t.Errorf("Generated markdown missing expected section: %s", section)
		}
	}

	// Verify timestamp is included in the generated content
	timestampStr := generator.timestamp.Format(time.RFC3339)
	if !strings.Contains(markdown, timestampStr) {
		t.Error("Generated markdown should contain timestamp")
	}
}

func TestGenerateQuickReference(t *testing.T) {
	generator := NewDocumentationGenerator()

	quickRef := generator.GenerateQuickReference()

	if len(quickRef) == 0 {
		t.Error("GenerateQuickReference() returned empty string")
	}

	// Test that essential sections are included
	expectedSections := []string{
		"# Privycs API Gateway - Quick Reference",
		"**Version:** v2.0.1",
		"## Essential Endpoints",
		"## Authentication",
		"curl -X POST /api/v1/auth/login",
		"curl -H \"Authorization: Bearer <jwt_token>\"",
		"## Common Error Codes",
		"| Status | Code | Description |",
		"| 400 | Bad Request |",
		"| 401 | Unauthorized |",
		"| 403 | Forbidden |",
		"| 429 | Too Many Requests |",
		"| 500 | Internal Server Error |",
	}

	for _, section := range expectedSections {
		if !strings.Contains(quickRef, section) {
			t.Errorf("Generated quick reference missing expected section: %s", section)
		}
	}

	// Verify essential endpoints table
	essentialEndpoints := []string{
		"`/api/v1/health`",
		"`/api/v1/auth/login`",
		"`/api/v1/auth/token/refresh`",
		"`/api/v1/auth/logout`",
		"`/api/v1/admin/users`",
		"`/api/v1/admin/system/stats`",
		"`/api/docs/openapi.yaml`",
	}

	for _, endpoint := range essentialEndpoints {
		if !strings.Contains(quickRef, endpoint) {
			t.Errorf("Quick reference missing expected endpoint: %s", endpoint)
		}
	}
}

func TestLoadOpenAPISpec(t *testing.T) {
	generator := NewDocumentationGenerator()

	// Test with missing spec file
	originalDir, _ := os.Getwd()
	tempDir := t.TempDir()
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	_, err := generator.loadOpenAPISpec()
	if err == nil {
		t.Error("loadOpenAPISpec() should return error when spec file doesn't exist")
	}

	// Test with valid spec file
	apiDir := filepath.Join(tempDir, "api", "openapi")
	err = os.MkdirAll(apiDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	specContent := `openapi: 3.1.0
info:
  title: Privycs API Gateway
  version: 2.0.1
  description: Enterprise-grade API Gateway
paths:
  /api/v1/health:
    get:
      summary: Health check endpoint
      responses:
        '200':
          description: System is healthy
`

	specPath := filepath.Join(apiDir, "privycs-api-gateway.yaml")
	err = os.WriteFile(specPath, []byte(specContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write test spec: %v", err)
	}

	spec, err := generator.loadOpenAPISpec()
	if err != nil {
		t.Errorf("loadOpenAPISpec() error = %v", err)
		return
	}

	if len(spec) == 0 {
		t.Error("loadOpenAPISpec() returned empty content")
	}

	if !strings.Contains(spec, "openapi: 3.1.0") {
		t.Error("loadOpenAPISpec() should return spec content")
	}
}

func TestGenerateHeader(t *testing.T) {
	generator := NewDocumentationGenerator()

	header := generator.generateHeader()

	if len(header) == 0 {
		t.Error("generateHeader() returned empty string")
	}

	expectedContent := []string{
		"# Privycs API Gateway API Documentation",
		"**Version:** v2.0.1",
		"**Architecture:** Enterprise-grade with bare metal optimizations",
		"## Overview",
		"The Privycs API Gateway provides secure, high-performance access",
		"Built with Clean Architecture principles",
		"optimized for bare metal deployment",
	}

	for _, content := range expectedContent {
		if !strings.Contains(header, content) {
			t.Errorf("Generated header missing expected content: %s", content)
		}
	}
}

func TestGenerateTableOfContents(t *testing.T) {
	generator := NewDocumentationGenerator()

	toc := generator.generateTableOfContents()

	if len(toc) == 0 {
		t.Error("generateTableOfContents() returned empty string")
	}

	expectedLinks := []string{
		"## Table of Contents",
		"- [Authentication](#authentication)",
		"- [Endpoints](#endpoints)",
		"- [Authentication & Authorization](#auth-endpoints)",
		"- [User Management](#user-endpoints)",
		"- [System Administration](#admin-endpoints)",
		"- [Error Handling](#error-handling)",
		"- [Rate Limiting](#rate-limiting)",
		"- [Security](#security)",
	}

	for _, link := range expectedLinks {
		if !strings.Contains(toc, link) {
			t.Errorf("Table of contents missing expected link: %s", link)
		}
	}
}

func TestGenerateAuthenticationSection(t *testing.T) {
	generator := NewDocumentationGenerator()

	authSection := generator.generateAuthenticationSection()

	if len(authSection) == 0 {
		t.Error("generateAuthenticationSection() returned empty string")
	}

	expectedContent := []string{
		"## Authentication",
		"JWT (JSON Web Tokens)",
		"RSA-4096 signing",
		"### Login Flow",
		"**POST** `/api/v1/auth/login`",
		"Authorization: Bearer <token>",
		"`/api/v1/auth/token/refresh`",
		"### Security Features",
		"RSA-4096 token signing",
		"Role-based access control (RBAC)",
		"Multi-factor authentication (MFA)",
		"Rate limiting per endpoint",
	}

	for _, content := range expectedContent {
		if !strings.Contains(authSection, content) {
			t.Errorf("Authentication section missing expected content: %s", content)
		}
	}
}

func TestGenerateEndpointsSection(t *testing.T) {
	generator := NewDocumentationGenerator()

	endpoints := generator.generateEndpointsSection()

	if len(endpoints) == 0 {
		t.Error("generateEndpointsSection() returned empty string")
	}

	// Test major sections
	expectedSections := []string{
		"## Endpoints",
		"### Authentication & Authorization {#auth-endpoints}",
		"### User Management {#user-endpoints}",
		"### System Administration {#admin-endpoints}",
	}

	for _, section := range expectedSections {
		if !strings.Contains(endpoints, section) {
			t.Errorf("Endpoints section missing expected section: %s", section)
		}
	}

	// Test specific endpoints
	expectedEndpoints := []string{
		"POST | `/api/v1/auth/login` | User login | None |",
		"POST | `/api/v1/auth/token/refresh` | Refresh JWT token | JWT |",
		"GET | `/api/v1/admin/users` | List all users | Admin |",
		"GET | `/api/v1/health` | System health check | None |",
		"GET | `/api/docs/openapi.yaml` | OpenAPI specification | None |",
	}

	for _, endpoint := range expectedEndpoints {
		if !strings.Contains(endpoints, endpoint) {
			t.Errorf("Endpoints section missing expected endpoint: %s", endpoint)
		}
	}
}

func TestGenerateErrorHandlingSection(t *testing.T) {
	generator := NewDocumentationGenerator()

	errorSection := generator.generateErrorHandlingSection()

	if len(errorSection) == 0 {
		t.Error("generateErrorHandlingSection() returned empty string")
	}

	expectedContent := []string{
		"## Error Handling",
		"All API errors follow a consistent JSON structure",
		"```json",
		"\"error\": \"Error type\"",
		"\"message\": \"Human-readable error message\"",
		"\"status\": 400",
		"\"timestamp\":",
		"\"request_id\":",
		"\"path\":",
		"### HTTP Status Codes",
		"**200** - Success",
		"**400** - Bad Request",
		"**401** - Unauthorized",
		"**403** - Forbidden",
		"**404** - Not Found",
		"**429** - Too Many Requests",
		"**500** - Internal Server Error",
	}

	for _, content := range expectedContent {
		if !strings.Contains(errorSection, content) {
			t.Errorf("Error handling section missing expected content: %s", content)
		}
	}
}

func TestGenerateFooter(t *testing.T) {
	generator := NewDocumentationGenerator()

	footer := generator.generateFooter()

	if len(footer) == 0 {
		t.Error("generateFooter() returned empty string")
	}

	expectedContent := []string{
		"## Security",
		"All endpoints use HTTPS in production",
		"CSRF protection enabled",
		"XSS protection headers",
		"HSTS enabled",
		"Rate limiting on all endpoints",
		"Input validation and sanitization",
		"## Support",
		"**Documentation:** `/api/docs`",
		"**OpenAPI Spec:** `/api/docs/openapi.yaml`",
		"**Health Check:** `/api/v1/health`",
		"*Generated on",
		"by Privycs API Documentation Generator*",
	}

	for _, content := range expectedContent {
		if !strings.Contains(footer, content) {
			t.Errorf("Footer missing expected content: %s", content)
		}
	}

	// Verify timestamp format in footer
	expectedTimestamp := generator.timestamp.Format("2006-01-02 at 15:04:05 UTC")
	if !strings.Contains(footer, expectedTimestamp) {
		t.Error("Footer should contain formatted timestamp")
	}
}
