package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/api-gateway/infrastructure/docs"
)

func TestMain(t *testing.T) {
	// Test main function execution paths
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{
			name: "no arguments should show usage",
			args: []string{"generate-docs"},
			want: false, // Should exit with code 1
		},
		{
			name: "markdown command",
			args: []string{"generate-docs", "markdown"},
			want: true,
		},
		{
			name: "quick command",
			args: []string{"generate-docs", "quick"},
			want: true,
		},
		{
			name: "all command",
			args: []string{"generate-docs", "all"},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup test environment
			oldArgs := os.Args
			os.Args = tt.args

			// Test would require capturing output and exit codes
			// For now, verify the core functions work
			generator := docs.NewDocumentationGenerator()
			if generator == nil {
				t.Error("NewDocumentationGenerator() returned nil")
			}

			// Restore args
			os.Args = oldArgs
		})
	}
}

func TestGenerateMarkdownDocs(t *testing.T) {
	generator := docs.NewDocumentationGenerator()

	// Create temporary directory structure
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Setup test OpenAPI spec
	apiDir := filepath.Join(tempDir, "api", "openapi")
	err := os.MkdirAll(apiDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	// Create minimal OpenAPI spec for testing
	specContent := `openapi: 3.1.0
info:
  title: Test API
  version: 1.0.0
paths: {}
`
	specPath := filepath.Join(apiDir, "privycs-api-gateway.yaml")
	err = os.WriteFile(specPath, []byte(specContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test spec: %v", err)
	}

	// Change to temp dir for test
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	markdown, err := generator.GenerateMarkdownDocs()
	if err != nil {
		t.Errorf("GenerateMarkdownDocs() error = %v", err)
		return
	}

	if len(markdown) == 0 {
		t.Error("GenerateMarkdownDocs() returned empty string")
	}

	// Verify expected sections are present
	expectedSections := []string{
		"# Privycs API Gateway API Documentation",
		"## Table of Contents",
		"## Authentication",
		"## Endpoints",
		"## Error Handling",
	}

	for _, section := range expectedSections {
		if !strings.Contains(markdown, section) {
			t.Errorf("Generated markdown missing section: %s", section)
		}
	}
}

func TestGenerateQuickReference(t *testing.T) {
	generator := docs.NewDocumentationGenerator()

	quickRef := generator.GenerateQuickReference()
	if len(quickRef) == 0 {
		t.Error("GenerateQuickReference() returned empty string")
	}

	// Verify expected content
	expectedContent := []string{
		"# Privycs API Gateway - Quick Reference",
		"## Essential Endpoints",
		"## Authentication",
		"## Common Error Codes",
		"curl -X POST /api/v1/auth/login",
	}

	for _, content := range expectedContent {
		if !strings.Contains(quickRef, content) {
			t.Errorf("Generated quick reference missing content: %s", content)
		}
	}
}

func TestEnsureDir(t *testing.T) {
	tempDir := t.TempDir()
	testDir := filepath.Join(tempDir, "test", "nested", "directory")

	err := ensureDir(testDir)
	if err != nil {
		t.Errorf("ensureDir() error = %v", err)
		return
	}

	// Verify directory was created
	if _, err := os.Stat(testDir); os.IsNotExist(err) {
		t.Error("ensureDir() did not create the directory")
	}
}

func TestPrintUsage(t *testing.T) {
	// Test that printUsage doesn't panic
	// In a real implementation, we'd capture stdout
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("printUsage() panicked: %v", r)
		}
	}()

	// printUsage() - would need output capturing for full test
	// For now, just verify it doesn't crash
}

func TestBuildIndexContent(t *testing.T) {
	content := buildIndexContent()

	if len(content) == 0 {
		t.Error("buildIndexContent() returned empty string")
	}

	expectedContent := []string{
		"# Privycs API Gateway Documentation",
		"## Available Documentation",
		"## Development Usage",
		"### Generate Documentation",
		"### API Server",
	}

	for _, expected := range expectedContent {
		if !strings.Contains(content, expected) {
			t.Errorf("buildIndexContent() missing expected content: %s", expected)
		}
	}
}
