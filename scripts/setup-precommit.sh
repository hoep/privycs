#!/bin/bash

set -e

echo "Setting up pre-commit hooks for Privycs project..."

# Install pre-commit if not available
if ! command -v pre-commit >/dev/null 2>&1; then
    echo "Installing pre-commit..."
    pip3 install pre-commit
fi

# Install Go tools if not available
install_go_tool() {
    local tool=$1
    local package=$2
    
    if ! command -v "$tool" >/dev/null 2>&1; then
        echo "Installing $tool..."
        go install "$package"
    else
        echo "$tool is already installed"
    fi
}

# Install required Go tools
install_go_tool "gocyclo" "github.com/fzipp/gocyclo/cmd/gocyclo@latest"
install_go_tool "gosec" "github.com/securecodewarrior/gosec/v2/cmd/gosec@latest"

# Install pre-commit hooks
echo "Installing pre-commit hooks..."
pre-commit install

# Run a test to ensure everything works
echo "Testing pre-commit configuration..."
if pre-commit run --all-files; then
    echo "✅ Pre-commit setup completed successfully!"
else
    echo "⚠️  Pre-commit setup completed with warnings"
    echo "Some checks failed - this is normal for the initial setup"
    echo "Run 'pre-commit run --all-files' to see detailed results"
fi

echo ""
echo "Pre-commit hooks are now configured with:"
echo "- Coverage threshold: 75% (adjustable in .pre-commit-config.yaml)"
echo "- Cyclomatic complexity: ≤15 (adjustable)"  
echo "- Integration tests: Skipped by default"
echo "- Security scans: High severity only"
echo ""
echo "To adjust thresholds, edit .pre-commit-config.yaml"
echo "To run manually: pre-commit run --all-files"