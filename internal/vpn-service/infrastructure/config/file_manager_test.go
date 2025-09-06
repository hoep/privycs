package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultFileManager_WriteFile(t *testing.T) {
	manager := NewDefaultFileManager()

	// Create temporary directory
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.txt")
	testContent := []byte("Hello, World!")

	t.Run("WriteFile", func(t *testing.T) {
		err := manager.WriteFile(testFile, testContent, 0644)
		if err != nil {
			t.Errorf("Expected no error writing file, got: %v", err)
		}

		// Verify file exists
		if !manager.Exists(testFile) {
			t.Error("File should exist after writing")
		}

		// Verify file content
		content, err := manager.ReadFile(testFile)
		if err != nil {
			t.Errorf("Expected no error reading file, got: %v", err)
		}
		if string(content) != string(testContent) {
			t.Errorf("Expected content %s, got %s", testContent, content)
		}
	})

	t.Run("WriteFileInvalidPath", func(t *testing.T) {
		invalidPath := filepath.Join("/non/existent/directory", "test.txt")
		err := manager.WriteFile(invalidPath, testContent, 0644)
		if err == nil {
			t.Error("Expected error writing to invalid path")
		}
	})
}

func TestDefaultFileManager_ReadFile(t *testing.T) {
	manager := NewDefaultFileManager()

	// Create temporary directory
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.txt")
	testContent := []byte("Test content for reading")

	// Write test file first
	err := os.WriteFile(testFile, testContent, 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	t.Run("ReadExistingFile", func(t *testing.T) {
		content, err := manager.ReadFile(testFile)
		if err != nil {
			t.Errorf("Expected no error reading file, got: %v", err)
		}
		if string(content) != string(testContent) {
			t.Errorf("Expected content %s, got %s", testContent, content)
		}
	})

	t.Run("ReadNonExistentFile", func(t *testing.T) {
		nonExistentFile := filepath.Join(tempDir, "non-existent.txt")
		_, err := manager.ReadFile(nonExistentFile)
		if err == nil {
			t.Error("Expected error reading non-existent file")
		}
	})
}

func TestDefaultFileManager_RemoveFile(t *testing.T) {
	manager := NewDefaultFileManager()

	// Create temporary directory
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.txt")
	testContent := []byte("File to be removed")

	// Create test file
	err := manager.WriteFile(testFile, testContent, 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	t.Run("RemoveExistingFile", func(t *testing.T) {
		// Verify file exists
		if !manager.Exists(testFile) {
			t.Fatal("Test file should exist before removal")
		}

		err := manager.RemoveFile(testFile)
		if err != nil {
			t.Errorf("Expected no error removing file, got: %v", err)
		}

		// Verify file no longer exists
		if manager.Exists(testFile) {
			t.Error("File should not exist after removal")
		}
	})

	t.Run("RemoveNonExistentFile", func(t *testing.T) {
		nonExistentFile := filepath.Join(tempDir, "non-existent.txt")
		err := manager.RemoveFile(nonExistentFile)
		if err == nil {
			t.Error("Expected error removing non-existent file")
		}
	})
}

func TestDefaultFileManager_MkdirAll(t *testing.T) {
	manager := NewDefaultFileManager()

	// Create temporary directory
	tempDir := t.TempDir()
	testDir := filepath.Join(tempDir, "nested", "directory", "structure")

	t.Run("CreateNestedDirectories", func(t *testing.T) {
		err := manager.MkdirAll(testDir, 0755)
		if err != nil {
			t.Errorf("Expected no error creating directories, got: %v", err)
		}

		// Verify directory exists
		if !manager.Exists(testDir) {
			t.Error("Directory should exist after creation")
		}

		// Verify directory permissions (on Unix systems)
		if info, err := os.Stat(testDir); err == nil {
			if info.Mode().Perm() != 0755 {
				t.Errorf("Expected directory permissions 0755, got %o", info.Mode().Perm())
			}
		}
	})

	t.Run("CreateExistingDirectory", func(t *testing.T) {
		// Try to create the same directory again
		err := manager.MkdirAll(testDir, 0755)
		if err != nil {
			t.Errorf("Expected no error creating existing directory, got: %v", err)
		}
	})
}

func TestDefaultFileManager_Exists(t *testing.T) {
	manager := NewDefaultFileManager()

	// Create temporary directory
	tempDir := t.TempDir()
	existingFile := filepath.Join(tempDir, "existing.txt")
	nonExistentFile := filepath.Join(tempDir, "non-existent.txt")

	// Create test file
	err := os.WriteFile(existingFile, []byte("test"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	t.Run("ExistingFile", func(t *testing.T) {
		if !manager.Exists(existingFile) {
			t.Error("Existing file should be detected as existing")
		}
	})

	t.Run("NonExistentFile", func(t *testing.T) {
		if manager.Exists(nonExistentFile) {
			t.Error("Non-existent file should not be detected as existing")
		}
	})

	t.Run("ExistingDirectory", func(t *testing.T) {
		if !manager.Exists(tempDir) {
			t.Error("Existing directory should be detected as existing")
		}
	})
}

func TestDefaultFileManager_BackupFile(t *testing.T) {
	manager := NewDefaultFileManager()

	// Create temporary directory
	tempDir := t.TempDir()
	sourceFile := filepath.Join(tempDir, "source.txt")
	backupFile := filepath.Join(tempDir, "backup.txt")
	testContent := []byte("Content to backup")

	// Create source file
	err := manager.WriteFile(sourceFile, testContent, 0644)
	if err != nil {
		t.Fatalf("Failed to create source file: %v", err)
	}

	t.Run("BackupExistingFile", func(t *testing.T) {
		err := manager.BackupFile(sourceFile, backupFile)
		if err != nil {
			t.Errorf("Expected no error backing up file, got: %v", err)
		}

		// Verify backup file exists
		if !manager.Exists(backupFile) {
			t.Error("Backup file should exist after backup")
		}

		// Verify backup file content
		backupContent, err := manager.ReadFile(backupFile)
		if err != nil {
			t.Errorf("Expected no error reading backup file, got: %v", err)
		}
		if string(backupContent) != string(testContent) {
			t.Errorf("Expected backup content %s, got %s", testContent, backupContent)
		}

		// Verify source file still exists
		if !manager.Exists(sourceFile) {
			t.Error("Source file should still exist after backup")
		}
	})

	t.Run("BackupNonExistentFile", func(t *testing.T) {
		nonExistentFile := filepath.Join(tempDir, "non-existent.txt")
		backupFile2 := filepath.Join(tempDir, "backup2.txt")
		err := manager.BackupFile(nonExistentFile, backupFile2)
		if err == nil {
			t.Error("Expected error backing up non-existent file")
		}
	})

	t.Run("BackupToInvalidPath", func(t *testing.T) {
		invalidBackupPath := "/invalid/path/backup.txt"
		err := manager.BackupFile(sourceFile, invalidBackupPath)
		if err == nil {
			t.Error("Expected error backing up to invalid path")
		}
	})
}

func TestDefaultFileManager_IntegrationWorkflow(t *testing.T) {
	manager := NewDefaultFileManager()

	// Create temporary directory
	tempDir := t.TempDir()
	workDir := filepath.Join(tempDir, "work")
	configFile := filepath.Join(workDir, "config.txt")
	backupFile := filepath.Join(workDir, "config.backup.txt")

	originalContent := []byte("original configuration")
	updatedContent := []byte("updated configuration")

	t.Run("CompleteWorkflow", func(t *testing.T) {
		// 1. Create work directory
		err := manager.MkdirAll(workDir, 0755)
		if err != nil {
			t.Fatalf("Failed to create work directory: %v", err)
		}

		// 2. Write initial config file
		err = manager.WriteFile(configFile, originalContent, 0644)
		if err != nil {
			t.Fatalf("Failed to write initial config: %v", err)
		}

		// 3. Backup original file
		err = manager.BackupFile(configFile, backupFile)
		if err != nil {
			t.Fatalf("Failed to backup config file: %v", err)
		}

		// 4. Update config file
		err = manager.WriteFile(configFile, updatedContent, 0644)
		if err != nil {
			t.Fatalf("Failed to update config file: %v", err)
		}

		// 5. Verify both files exist with correct content
		if !manager.Exists(configFile) || !manager.Exists(backupFile) {
			t.Fatal("Both config and backup files should exist")
		}

		configContent, err := manager.ReadFile(configFile)
		if err != nil {
			t.Fatalf("Failed to read config file: %v", err)
		}
		if string(configContent) != string(updatedContent) {
			t.Errorf("Expected updated content, got %s", configContent)
		}

		backupContent, err := manager.ReadFile(backupFile)
		if err != nil {
			t.Fatalf("Failed to read backup file: %v", err)
		}
		if string(backupContent) != string(originalContent) {
			t.Errorf("Expected original content in backup, got %s", backupContent)
		}

		// 6. Cleanup
		err = manager.RemoveFile(configFile)
		if err != nil {
			t.Errorf("Failed to remove config file: %v", err)
		}

		err = manager.RemoveFile(backupFile)
		if err != nil {
			t.Errorf("Failed to remove backup file: %v", err)
		}

		// 7. Verify cleanup
		if manager.Exists(configFile) || manager.Exists(backupFile) {
			t.Error("Files should not exist after cleanup")
		}
	})
}

// Benchmark tests
func BenchmarkWriteFile(b *testing.B) {
	manager := NewDefaultFileManager()
	tempDir := b.TempDir()
	testContent := []byte("benchmark test content")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		testFile := filepath.Join(tempDir, "bench.txt")
		err := manager.WriteFile(testFile, testContent, 0644)
		if err != nil {
			b.Fatal(err)
		}
		// Clean up for next iteration
		manager.RemoveFile(testFile)
	}
}

func BenchmarkReadFile(b *testing.B) {
	manager := NewDefaultFileManager()
	tempDir := b.TempDir()
	testFile := filepath.Join(tempDir, "bench.txt")
	testContent := []byte("benchmark test content for reading")

	// Create test file
	err := manager.WriteFile(testFile, testContent, 0644)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := manager.ReadFile(testFile)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBackupFile(b *testing.B) {
	manager := NewDefaultFileManager()
	tempDir := b.TempDir()
	sourceFile := filepath.Join(tempDir, "source.txt")
	testContent := []byte("content to backup repeatedly")

	// Create source file
	err := manager.WriteFile(sourceFile, testContent, 0644)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		backupFile := filepath.Join(tempDir, "backup.txt")
		err := manager.BackupFile(sourceFile, backupFile)
		if err != nil {
			b.Fatal(err)
		}
		// Clean up for next iteration
		manager.RemoveFile(backupFile)
	}
}
