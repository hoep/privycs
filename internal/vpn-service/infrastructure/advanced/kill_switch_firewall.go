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
	// Sort rules by priority
	// Apply rules using iptables
	for _, rule := range ks.rules {
		args := append([]string{"-t", rule.Table, "-I", rule.Chain, "1"}, strings.Split(rule.Rule, " ")...)
		if err := security.ValidateCommand("iptables"); err != nil {
			return fmt.Errorf("command validation failed: %w", err)
		}
		if err := security.ValidateArguments(args); err != nil {
			return fmt.Errorf("argument validation failed: %w", err)
		}
		cmd := exec.CommandContext(ctx, "iptables", args...) // #nosec G204 -- arguments validated by security package
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to apply firewall rule: %w", err)
		}
	}

	return nil
}

// removeFirewallRules removes all kill switch firewall rules
func (ks *KillSwitch) removeFirewallRules(ctx context.Context) error {
	for _, rule := range ks.rules {
		// Convert -I to -D for deletion
		args := append([]string{"-t", rule.Table, "-D", rule.Chain}, strings.Split(rule.Rule, " ")...)
		if err := security.ValidateCommand("iptables"); err != nil {
			fmt.Printf("Warning: command validation failed: %v\n", err)
			continue
		}
		if err := security.ValidateArguments(args); err != nil {
			fmt.Printf("Warning: argument validation failed: %v\n", err)
			continue
		}
		cmd := exec.CommandContext(ctx, "iptables", args...) // #nosec G204 -- arguments validated by security package
		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to remove firewall rule: %v\n", err)
		}
	}

	return nil
}

// backupFirewallRules backs up current firewall rules
func (ks *KillSwitch) backupFirewallRules(ctx context.Context) error {
	// Save current iptables rules
	cmd := exec.CommandContext(ctx, "iptables-save")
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
			cmd := exec.CommandContext(ctx, "iptables-restore")
			cmd.Stdin = strings.NewReader(backup.Rule)
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to restore firewall rules: %w", err)
			}
		}
	}

	return nil
}
