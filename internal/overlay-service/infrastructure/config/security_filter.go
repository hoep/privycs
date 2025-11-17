package config

import (
	"fmt"
	"strings"
)

// SecurityFilter filters dangerous commands from PostUp/PostDown scripts
type SecurityFilter struct {
	allowedCommands []string
	dangerousCommands []string
}

// NewSecurityFilter creates a new security filter instance
func NewSecurityFilter() *SecurityFilter {
	return &SecurityFilter{
		// Whitelist of safe WireGuard-related commands
		allowedCommands: []string{
			"wg",
			"wg-quick",
			"ip",
			"iptables",
			"ip6tables",
			"nft",
			"sysctl",
			"resolvconf",
			"systemd-resolve",
		},
		// Blacklist of dangerous commands
		dangerousCommands: []string{
			"rm",
			"dd",
			"mkfs",
			"fdisk",
			"parted",
			"mount",
			"umount",
			"curl",
			"wget",
			"nc",
			"netcat",
			"bash",
			"sh",
			"python",
			"perl",
			"ruby",
			"php",
			"eval",
			"exec",
			"sudo",
			"su",
			"chown",
			"chmod",
			"shutdown",
			"reboot",
			"init",
			"systemctl",
			"service",
		},
	}
}

// FilterResult contains the result of security filtering
type FilterResult struct {
	AllowedCommands  []string
	BlockedCommands  []string
	Warnings         []string
}

// FilterPostUpDown filters PostUp and PostDown commands
func (sf *SecurityFilter) FilterPostUpDown(
	postUp, postDown []string,
) (*FilterResult, error) {
	result := &FilterResult{
		AllowedCommands: []string{},
		BlockedCommands: []string{},
		Warnings:        []string{},
	}

	// Filter PostUp commands
	for _, cmd := range postUp {
		if sf.isCommandSafe(cmd) {
			result.AllowedCommands = append(result.AllowedCommands, cmd)
		} else {
			result.BlockedCommands = append(result.BlockedCommands, cmd)
			result.Warnings = append(result.Warnings,
				fmt.Sprintf("PostUp command blocked for security: %s", cmd))
		}
	}

	// Filter PostDown commands
	for _, cmd := range postDown {
		if sf.isCommandSafe(cmd) {
			result.AllowedCommands = append(result.AllowedCommands, cmd)
		} else {
			result.BlockedCommands = append(result.BlockedCommands, cmd)
			result.Warnings = append(result.Warnings,
				fmt.Sprintf("PostDown command blocked for security: %s", cmd))
		}
	}

	return result, nil
}

// isCommandSafe checks if a command is safe to execute
func (sf *SecurityFilter) isCommandSafe(cmd string) bool {
	if cmd == "" {
		return false
	}

	// Extract first word (command name)
	cmdParts := strings.Fields(cmd)
	if len(cmdParts) == 0 {
		return false
	}

	firstWord := cmdParts[0]

	// Remove path if present
	if strings.Contains(firstWord, "/") {
		parts := strings.Split(firstWord, "/")
		firstWord = parts[len(parts)-1]
	}

	// Check against dangerous commands first
	for _, dangerous := range sf.dangerousCommands {
		if firstWord == dangerous {
			return false
		}
	}

	// Check against allowed commands
	for _, allowed := range sf.allowedCommands {
		if firstWord == allowed {
			return sf.validateCommandArguments(cmdParts)
		}
	}

	// Unknown command - block by default
	return false
}

// validateCommandArguments performs additional validation on command arguments
func (sf *SecurityFilter) validateCommandArguments(cmdParts []string) bool {
	// Check for shell metacharacters that could be used for injection
	for _, part := range cmdParts {
		if sf.containsShellMetacharacters(part) {
			return false
		}
	}

	return true
}

// containsShellMetacharacters checks for dangerous shell characters
func (sf *SecurityFilter) containsShellMetacharacters(arg string) bool {
	dangerousChars := []string{
		";",   // Command separator
		"|",   // Pipe
		"&",   // Background execution
		"$",   // Variable expansion
		"`",   // Command substitution
		"(",   // Subshell
		")",   // Subshell
		">",   // Redirection
		"<",   // Redirection
		"'",   // String delimiter
		"\"",  // String delimiter
		"\\",  // Escape character
	}

	for _, char := range dangerousChars {
		if strings.Contains(arg, char) {
			return true
		}
	}

	return false
}

// SanitizeConfig removes or sanitizes dangerous parts of a config
func (sf *SecurityFilter) SanitizeConfig(config *ParsedConfig) (*FilterResult, error) {
	if config == nil || config.InterfaceSection == nil {
		return nil, fmt.Errorf("invalid config")
	}

	// Filter PostUp and PostDown commands
	filterResult, err := sf.FilterPostUpDown(
		config.InterfaceSection.PostUp,
		config.InterfaceSection.PostDown,
	)
	if err != nil {
		return nil, err
	}

	// Clear PostUp/PostDown in config if any were blocked
	if len(filterResult.BlockedCommands) > 0 {
		config.InterfaceSection.PostUp = []string{}
		config.InterfaceSection.PostDown = []string{}
	}

	// Also clear PreUp/PreDown for safety (rarely used in provider configs)
	if len(config.InterfaceSection.PreUp) > 0 {
		config.InterfaceSection.PreUp = []string{}
		filterResult.Warnings = append(filterResult.Warnings,
			"PreUp commands were removed for security")
	}

	if len(config.InterfaceSection.PreDown) > 0 {
		config.InterfaceSection.PreDown = []string{}
		filterResult.Warnings = append(filterResult.Warnings,
			"PreDown commands were removed for security")
	}

	return filterResult, nil
}

// GetBlockedCommandsCount returns count of blocked commands
func (fr *FilterResult) GetBlockedCommandsCount() int {
	return len(fr.BlockedCommands)
}

// HasWarnings checks if there are any warnings
func (fr *FilterResult) HasWarnings() bool {
	return len(fr.Warnings) > 0
}

// GetWarningsString returns all warnings as a single string
func (fr *FilterResult) GetWarningsString() string {
	return strings.Join(fr.Warnings, "; ")
}
