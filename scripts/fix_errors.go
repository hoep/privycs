package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type errorFixer struct {
	fset          *token.FileSet
	fixCount      int
	modifiedFiles []string
}

func main() {
	fixer := &errorFixer{
		fset:          token.NewFileSet(),
		modifiedFiles: []string{},
	}

	// Process cmd/agent and cmd/gateway directories
	dirs := []string{
		"/home/privycs/projects/privycs/cmd/agent",
		"/home/privycs/projects/privycs/cmd/gateway",
	}

	for _, dir := range dirs {
		if err := filepath.Walk(dir, fixer.processFile); err != nil {
			log.Fatalf("Error walking directory %s: %v", dir, err)
		}
	}

	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("Total fixes applied: %d\n", fixer.fixCount)
	fmt.Printf("Total files modified: %d\n", len(fixer.modifiedFiles))
	fmt.Printf("\nModified files:\n")
	for _, file := range fixer.modifiedFiles {
		fmt.Printf("  - %s\n", file)
	}
}

func (f *errorFixer) processFile(path string, info os.FileInfo, err error) error {
	if err != nil {
		return err
	}

	// Only process .go files, skip test files for now
	if !strings.HasSuffix(path, ".go") || info.IsDir() {
		return nil
	}

	content, err := ioutil.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", path, err)
	}

	// Parse the file
	node, err := parser.ParseFile(f.fset, path, content, parser.ParseComments)
	if err != nil {
		// Skip files with syntax errors
		return nil
	}

	// Check if file needs imports
	needsLog := false

	// Create visitor to find and fix error handling issues
	modified := false
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.DeferStmt:
			// Check for defer xxx.Close()
			if call, ok := x.Call.Fun.(*ast.SelectorExpr); ok {
				if call.Sel.Name == "Close" {
					// This is a defer xxx.Close() - needs error handling
					modified = true
					needsLog = true
					f.fixCount++
				}
			}
		case *ast.ExprStmt:
			// Check for standalone xxx.Close() calls
			if call, ok := x.X.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if sel.Sel.Name == "Close" {
						modified = true
						needsLog = true
						f.fixCount++
					}
				}
			}
		}
		return true
	})

	if !modified {
		return nil
	}

	// Add log import if needed
	if needsLog {
		hasLogImport := false
		for _, imp := range node.Imports {
			if imp.Path.Value == `"log"` {
				hasLogImport = true
				break
			}
		}

		if !hasLogImport {
			// We need to manually fix imports - simpler to use string replacement
			contentStr := string(content)
			if strings.Contains(contentStr, "import (") {
				// Add to existing import block
				contentStr = strings.Replace(contentStr, "import (", "import (\n\t\"log\"", 1)
			} else if strings.Contains(contentStr, "import \"") {
				// Convert single import to block
				contentStr = strings.Replace(contentStr, "import \"", "import (\n\t\"log\"\n\t\"", 1)
				contentStr = strings.Replace(contentStr, "\"\n\n", "\"\n)\n\n", 1)
			} else {
				// Add new import block
				contentStr = strings.Replace(contentStr, "package main", "package main\n\nimport \"log\"", 1)
			}
			content = []byte(contentStr)
		}
	}

	// Now do string-based replacements for the actual error handling
	fixed := f.fixErrorHandling(string(content))

	// Format the result
	formatted, err := format.Source([]byte(fixed))
	if err != nil {
		// If formatting fails, use the unfixed version
		log.Printf("Warning: failed to format %s: %v", path, err)
		return nil
	}

	// Write back
	if err := ioutil.WriteFile(path, formatted, info.Mode()); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}

	f.modifiedFiles = append(f.modifiedFiles, path)
	return nil
}

func (f *errorFixer) fixErrorHandling(content string) string {
	lines := strings.Split(content, "\n")
	var result []string

	for i, line := range lines {
		// Pattern 1: defer xxx.Close()
		if strings.Contains(line, "defer") && strings.Contains(line, ".Close()") && !strings.Contains(line, "if err") {
			indent := getIndent(line)
			varName := extractVarName(line)

			result = append(result, indent+"defer func() {")
			result = append(result, indent+"\tif err := "+varName+".Close(); err != nil {")
			result = append(result, indent+"\t\tlog.Printf(\"Failed to close "+varName+": %v\", err)")
			result = append(result, indent+"\t}")
			result = append(result, indent+"}()")
			continue
		}

		// Pattern 2: standalone xxx.Close() (not in defer, not already error-checked)
		if strings.Contains(line, ".Close()") && !strings.Contains(line, "defer") && !strings.Contains(line, "if err") && !strings.Contains(line, ":=") {
			// Check if previous line already has error handling
			if i > 0 && strings.Contains(lines[i-1], "if err") {
				result = append(result, line)
				continue
			}

			indent := getIndent(line)
			varName := extractVarName(line)

			result = append(result, indent+"if err := "+varName+".Close(); err != nil {")
			result = append(result, indent+"\tlog.Printf(\"Failed to close "+varName+": %v\", err)")
			result = append(result, indent+"}")
			continue
		}

		result = append(result, line)
	}

	return strings.Join(result, "\n")
}

func getIndent(line string) string {
	for i, ch := range line {
		if ch != ' ' && ch != '\t' {
			return line[:i]
		}
	}
	return ""
}

func extractVarName(line string) string {
	// Extract variable name from patterns like "xxx.Close()" or "defer xxx.Close()"
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "defer ")
	line = strings.TrimSpace(line)

	if idx := strings.Index(line, ".Close()"); idx > 0 {
		return line[:idx]
	}

	return "resource"
}
