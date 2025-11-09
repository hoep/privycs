package advanced

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/hoep/privycs/pkg/security"
)

// applyFirewallRules applies all firewall rules
func (ks *KillSwitch) applyFirewallRules(ctx context.Context) error {
	// Sort rules by priority (lowest priority number = highest importance = first in chain)
	// CRITICAL: Must use -A (append) instead of -I 1 (insert) to maintain priority order
	// Rules are already added in priority order, so we append them sequentially
	for _, rule := range ks.rules {
		// Use -A (append) to add rules in correct order (low priority number = first)
		args := append([]string{"-t", rule.Table, "-A", rule.Chain}, strings.Split(rule.Rule, " ")...)
		if err := security.ValidateCommand("iptables"); err != nil {
			return fmt.Errorf("command validation failed: %w", err)
		}
		if err := security.ValidateArguments(args); err != nil {
			return fmt.Errorf("argument validation failed: %w", err)
		}
		// Use sudo for iptables commands (requires root privileges)
		sudoArgs := append([]string{"iptables"}, args...)
		cmd := exec.CommandContext(ctx, "sudo", sudoArgs...) // #nosec G204 -- arguments validated by security package
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to apply firewall rule: %w", err)
		}
	}

	return nil
}

// removeFirewallRules removes all kill switch firewall rules
func (ks *KillSwitch) removeFirewallRules(ctx context.Context) error {
	// CRITICAL: Flush ALL chains to ensure complete cleanup
	// This is more reliable than trying to delete individual rules
	// especially when mixing iptables and ip6tables

	chains := []string{"OUTPUT", "INPUT", "FORWARD"}

	// Flush IPv4 chains
	for _, chain := range chains {
		cmd := exec.CommandContext(ctx, "sudo", "iptables", "-t", "filter", "-F", chain)
		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to flush iptables chain %s: %v\n", chain, err)
		}
	}

	// Flush IPv6 chains
	for _, chain := range chains {
		cmd := exec.CommandContext(ctx, "sudo", "ip6tables", "-t", "filter", "-F", chain)
		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to flush ip6tables chain %s: %v\n", chain, err)
		}
	}

	return nil
}

// backupFirewallRules backs up current firewall rules
func (ks *KillSwitch) backupFirewallRules(ctx context.Context) error {
	// Save current iptables rules with sudo
	cmd := exec.CommandContext(ctx, "sudo", "iptables-save")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to backup firewall rules: %w", err)
	}

	// Store backup (in production, this would be saved to a file)
	ks.backupRules = []FirewallRule{
		{Table: "backup", Chain: "all", Rule: string(output), Priority: 0, Type: "backup"},
	}

	return nil
}

// restoreFirewallRules restores backed up firewall rules
func (ks *KillSwitch) restoreFirewallRules(ctx context.Context) error {
	if len(ks.backupRules) == 0 {
		return nil
	}

	// Restore from backup (in production, this would restore from file)
	for _, backup := range ks.backupRules {
		if backup.Type == "backup" {
			cmd := exec.CommandContext(ctx, "sudo", "iptables-restore")
			cmd.Stdin = strings.NewReader(backup.Rule)
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to restore firewall rules: %w", err)
			}
		}
	}

	return nil
}
