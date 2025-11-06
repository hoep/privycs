package config

import (
	"fmt"
	"io"
	"os"

	"github.com/hoep/privycs/pkg/security"
)

// FileManager defines interface for file operations
type FileManager interface {
	WriteFile(path string, content []byte, perm os.FileMode) error
	ReadFile(path string) ([]byte, error)
	RemoveFile(path string) error
	MkdirAll(dir string, perm os.FileMode) error
	Exists(path string) bool
	BackupFile(src, dst string) error
}

// DefaultFileManager provides filesystem operations
type DefaultFileManager struct{}

// NewDefaultFileManager creates a new file manager
func NewDefaultFileManager() *DefaultFileManager {
	return &DefaultFileManager{}
}

// WriteFile writes content to a file
func (f *DefaultFileManager) WriteFile(path string, content []byte, perm os.FileMode) error {
	return os.WriteFile(path, content, perm)
}

// ReadFile reads content from a file
func (f *DefaultFileManager) ReadFile(path string) ([]byte, error) {
	// Validate path to prevent directory traversal
	if err := security.ValidatePath(path); err != nil {
		return nil, fmt.Errorf("path validation failed for '%s': %w", path, err)
	}

	return os.ReadFile(path) // #nosec G304 -- path validated by security.ValidatePath above
}

// RemoveFile removes a file
func (f *DefaultFileManager) RemoveFile(path string) error {
	return os.Remove(path)
}

// MkdirAll creates directories
func (f *DefaultFileManager) MkdirAll(dir string, perm os.FileMode) error {
	return os.MkdirAll(dir, perm)
}

// Exists checks if a file exists
func (f *DefaultFileManager) Exists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// BackupFile creates a backup copy of a file
func (f *DefaultFileManager) BackupFile(src, dst string) error {
	// Validate source path to prevent directory traversal
	if err := security.ValidatePath(src); err != nil {
		return fmt.Errorf("source path validation failed for '%s': %w", src, err)
	}

	// Validate destination path to prevent directory traversal
	if err := security.ValidatePath(dst); err != nil {
		return fmt.Errorf("destination path validation failed for '%s': %w", dst, err)
	}

	srcFile, err := os.Open(src) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer func() {
		_ = srcFile.Close()
	}()

	dstFile, err := os.Create(dst) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer func() {
		_ = dstFile.Close()
	}()

	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}
