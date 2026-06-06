package main

import (
	"context"
	"database/sql"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/pkg/security"
)

// FirewallService manages firewall rules and applies them atomically
type FirewallService struct {
	db                *sql.DB
	ruleGenerator     *FirewallRuleGenerator
	firewallCacheRepo *FirewallRulesCacheRepository
	mode              string // "iptables" or "nftables"
}

// NewFirewallService creates a new firewall service
func NewFirewallService(db *sql.DB, ruleGenerator *FirewallRuleGenerator, firewallCacheRepo *FirewallRulesCacheRepository) *FirewallService {
	return &FirewallService{
		db:                db,
		ruleGenerator:     ruleGenerator,
		firewallCacheRepo: firewallCacheRepo,
		mode:              "iptables", // Default to iptables
	}
}

// SyncUserRules generates and applies firewall rules for a user atomically
func (s *FirewallService) SyncUserRules(ctx context.Context, userID string, interfaceID int) error {
	// Generate rules for user
	rules, err := s.ruleGenerator.GenerateRulesForUser(ctx, userID, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to generate rules: %w", err)
	}

	// Create user chain name
	chainName := fmt.Sprintf("PRIVYCS_USER_%s", services.SanitizeChainName(userID))

	// Create temporary chain for atomic swap
	tempChainName := fmt.Sprintf("%s_TMP", chainName)

	// Create temporary chain
	if err := s.createChain(tempChainName); err != nil {
		return fmt.Errorf("failed to create temporary chain: %w", err)
	}

	// Add rules to temporary chain
	if err := s.addRulesToChain(tempChainName, rules); err != nil {
		// Cleanup temporary chain on failure
		_ = s.deleteChain(tempChainName)
		return fmt.Errorf("failed to add rules to temporary chain: %w", err)
	}

	// Atomic swap: rename chains
	if err := s.atomicSwapChains(chainName, tempChainName); err != nil {
		// Cleanup temporary chain on failure
		_ = s.deleteChain(tempChainName)
		return fmt.Errorf("failed to swap chains atomically: %w", err)
	}

	// Cache rules in database
	if err := s.cacheRules(ctx, userID, rules); err != nil {
		// Log error but don't fail (caching is non-critical)
		fmt.Printf("Warning: failed to cache rules in database: %v\n", err)
	}

	return nil
}

// ApplyRulesAtomic applies rules atomically using iptables-restore
func (s *FirewallService) ApplyRulesAtomic(ctx context.Context, userID string, rules []services.FirewallRule) error {
	// Generate iptables-restore format
	restoreInput := services.GenerateIPTablesRestoreFormat(userID, rules)

	// Execute iptables-restore with --noflush to preserve existing rules
	cmd := exec.CommandContext(ctx, "iptables-restore", "--noflush")
	cmd.Stdin = strings.NewReader(restoreInput)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("iptables-restore failed: %w, output: %s", err, string(output))
	}

	return nil
}

// ClearUserChain removes all rules from a user's chain and deletes the chain
func (s *FirewallService) ClearUserChain(ctx context.Context, userID string) error {
	chainName := fmt.Sprintf("PRIVYCS_USER_%s", services.SanitizeChainName(userID))

	// Remove jump rule from FORWARD chain
	if err := s.removeJumpRule(chainName); err != nil {
		// Log error but continue (rule might not exist)
		fmt.Printf("Warning: failed to remove jump rule for chain %s: %v\n", chainName, err)
	}

	// Flush chain (remove all rules)
	if err := s.flushChain(chainName); err != nil {
		return fmt.Errorf("failed to flush chain: %w", err)
	}

	// Delete chain
	if err := s.deleteChain(chainName); err != nil {
		return fmt.Errorf("failed to delete chain: %w", err)
	}

	// Clear cached rules from database
	if err := s.firewallCacheRepo.ClearUserRules(ctx, userID); err != nil {
		// Log error but don't fail
		fmt.Printf("Warning: failed to clear cached rules: %v\n", err)
	}

	return nil
}

// CreateUserChain creates a new chain for a user
func (s *FirewallService) CreateUserChain(userID string) error {
	chainName := fmt.Sprintf("PRIVYCS_USER_%s", services.SanitizeChainName(userID))

	// Create chain
	if err := s.createChain(chainName); err != nil {
		return fmt.Errorf("failed to create chain: %w", err)
	}

	// Add jump rule from FORWARD chain to user chain
	if err := s.addJumpRule(chainName); err != nil {
		// Cleanup chain on failure
		_ = s.deleteChain(chainName)
		return fmt.Errorf("failed to add jump rule: %w", err)
	}

	return nil
}

// HandleUserConnect handles firewall rules when a user connects to VPN
func (s *FirewallService) HandleUserConnect(ctx context.Context, userID string, vpnIP string, interfaceID int) error {
	// Update last handshake (already done by VPN hook)

	// Generate and apply firewall rules
	if err := s.SyncUserRules(ctx, userID, interfaceID); err != nil {
		return fmt.Errorf("failed to sync user rules on connect: %w", err)
	}

	// Log connection event (this could be extended to write to network_access_audit_log)
	fmt.Printf("User %s connected from VPN IP %s, firewall rules applied\n", userID, vpnIP)

	return nil
}

// HandleUserDisconnect handles firewall rules when a user disconnects from VPN
func (s *FirewallService) HandleUserDisconnect(ctx context.Context, userID string, interfaceID int) error {
	// Clear user firewall rules
	if err := s.ClearUserChain(ctx, userID); err != nil {
		return fmt.Errorf("failed to clear user chain on disconnect: %w", err)
	}

	// Log disconnection event
	fmt.Printf("User %s disconnected, firewall rules cleared\n", userID)

	return nil
}

// TestUserAccess performs a dry-run test to check if rules would allow access
func (s *FirewallService) TestUserAccess(ctx context.Context, userID string, destIP string, protocol string, port int) (bool, error) {
	// This is a simulation - actual implementation would query iptables
	// For now, we'll check against generated rules

	interfaceID := 1 // Default interface (should be parameterized)
	rules, err := s.ruleGenerator.GenerateRulesForUser(ctx, userID, interfaceID)
	if err != nil {
		return false, fmt.Errorf("failed to generate rules for test: %w", err)
	}

	// Check if any rule would allow this access
	for _, rule := range rules {
		if rule.Action == "ACCEPT" {
			// Check if destination IP matches rule's CIDR
			// This is a simplified check - full implementation would use proper CIDR matching
			if strings.Contains(rule.DestinationCIDR, destIP) || rule.DestinationCIDR == "0.0.0.0/0" {
				// Check protocol and port
				if rule.Protocol == "all" || rule.Protocol == protocol {
					if rule.DestinationPort == 0 || rule.DestinationPort == port {
						return true, nil
					}
				}
			}
		}
	}

	return false, nil
}

// Private helper methods

func (s *FirewallService) createChain(chainName string) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("iptables", "-N", chainName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Chain might already exist
		if strings.Contains(string(output), "Chain already exists") {
			return nil
		}
		return fmt.Errorf("failed to create chain %s: %w, output: %s", chainName, err, string(output))
	}
	return nil
}

func (s *FirewallService) deleteChain(chainName string) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("iptables", "-X", chainName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to delete chain %s: %w, output: %s", chainName, err, string(output))
	}
	return nil
}

func (s *FirewallService) flushChain(chainName string) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("iptables", "-F", chainName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to flush chain %s: %w, output: %s", chainName, err, string(output))
	}
	return nil
}

func (s *FirewallService) addJumpRule(chainName string) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("iptables", "-A", "FORWARD", "-j", chainName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to add jump rule to %s: %w, output: %s", chainName, err, string(output))
	}
	return nil
}

func (s *FirewallService) removeJumpRule(chainName string) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("iptables", "-D", "FORWARD", "-j", chainName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to remove jump rule from %s: %w, output: %s", chainName, err, string(output))
	}
	return nil
}

func (s *FirewallService) addRulesToChain(chainName string, rules []services.FirewallRule) error {
	for _, rule := range rules {
		// Convert rule to iptables command
		args := s.ruleToIPTablesArgs(chainName, rule)

		// Validate all arguments
		if err := security.ValidateArguments(args); err != nil {
			return fmt.Errorf("invalid iptables arguments: %w", err)
		}

		cmd := exec.Command("iptables", args...) // #nosec G204 -- all args validated by security.ValidateArguments above
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("failed to add rule to chain %s: %w, output: %s", chainName, err, string(output))
		}
	}
	return nil
}

func (s *FirewallService) atomicSwapChains(oldChainName, newChainName string) error {
	// Remove old jump rule
	_ = s.removeJumpRule(oldChainName)

	// Add new jump rule
	if err := s.addJumpRule(newChainName); err != nil {
		// Rollback: re-add old jump rule
		_ = s.addJumpRule(oldChainName)
		return fmt.Errorf("failed to add jump rule for new chain: %w", err)
	}

	// Delete old chain (if exists)
	_ = s.flushChain(oldChainName)
	_ = s.deleteChain(oldChainName)

	// Rename new chain to old chain name
	if err := s.renameChain(newChainName, oldChainName); err != nil {
		return fmt.Errorf("failed to rename chain: %w", err)
	}

	return nil
}

func (s *FirewallService) renameChain(oldName, newName string) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("iptables", "-E", oldName, newName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to rename chain from %s to %s: %w, output: %s", oldName, newName, err, string(output))
	}
	return nil
}

func (s *FirewallService) ruleToIPTablesArgs(chainName string, rule services.FirewallRule) []string {
	args := []string{"-A", chainName}

	// Add source IP
	if rule.SourceIP != "" {
		args = append(args, "-s", rule.SourceIP)
	}

	// Add destination CIDR
	if rule.DestinationCIDR != "" && rule.DestinationCIDR != "0.0.0.0/0" {
		args = append(args, "-d", rule.DestinationCIDR)
	}

	// Add protocol
	if rule.Protocol != "" && rule.Protocol != "all" {
		args = append(args, "-p", rule.Protocol)

		// Add destination port (only if protocol is specified and not "all")
		if rule.DestinationPort > 0 {
			args = append(args, "--dport", fmt.Sprintf("%d", rule.DestinationPort))
		}
	}

	// Add action
	args = append(args, "-j", rule.Action)

	// Add comment
	if rule.Comment != "" {
		args = append(args, "-m", "comment", "--comment", rule.Comment)
	}

	return args
}

func (s *FirewallService) cacheRules(ctx context.Context, userID string, rules []services.FirewallRule) error {
	// Clear existing cached rules for user
	if err := s.firewallCacheRepo.ClearUserRules(ctx, userID); err != nil {
		return fmt.Errorf("failed to clear existing cached rules: %w", err)
	}

	// Insert new rules into cache
	for _, rule := range rules {
		cacheEntry := &FirewallRuleCacheEntry{
			UserID:          userID,
			RuleChain:       rule.Chain,
			RuleType:        "iptables",
			RuleContent:     rule.RuleContent,
			SourceIP:        rule.SourceIP,
			DestinationCIDR: rule.DestinationCIDR,
			Protocol:        rule.Protocol,
			DestinationPort: rule.DestinationPort,
			Action:          rule.Action,
			IsApplied:       true,
			AppliedAt:       time.Now(),
			GeneratedAt:     time.Now(),
		}

		if err := s.firewallCacheRepo.InsertRule(ctx, cacheEntry); err != nil {
			// Log but continue (caching is non-critical)
			fmt.Printf("Warning: failed to cache rule: %v\n", err)
		}
	}

	return nil
}

// FirewallRulesCacheRepository manages firewall rules cache in database
type FirewallRulesCacheRepository struct {
	db *sql.DB
}

// NewFirewallRulesCacheRepository creates a new firewall rules cache repository
func NewFirewallRulesCacheRepository(db *sql.DB) *FirewallRulesCacheRepository {
	return &FirewallRulesCacheRepository{
		db: db,
	}
}

// FirewallRuleCacheEntry represents a cached firewall rule
type FirewallRuleCacheEntry struct {
	ID              string     `json:"id"`
	UserID          string     `json:"user_id"`
	AgentID         string     `json:"agent_id"`
	RuleChain       string     `json:"rule_chain"`
	RuleType        string     `json:"rule_type"`
	RuleContent     string     `json:"rule_content"`
	SourceIP        string     `json:"source_ip"`
	DestinationCIDR string     `json:"destination_cidr"`
	Protocol        string     `json:"protocol"`
	DestinationPort int        `json:"destination_port"`
	Action          string     `json:"action"`
	IsApplied       bool       `json:"is_applied"`
	AppliedAt       time.Time  `json:"applied_at"`
	GeneratedAt     time.Time  `json:"generated_at"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	PeerName        string     `json:"peer_name,omitempty"`
	VPNProtocol     string     `json:"vpn_protocol,omitempty"`
}

// InsertRule inserts a firewall rule into the cache
func (r *FirewallRulesCacheRepository) InsertRule(ctx context.Context, entry *FirewallRuleCacheEntry) error {
	query := `
		INSERT INTO firewall_rules_cache (
			user_id, agent_id, rule_chain, rule_type, rule_content,
			source_ip, destination_cidr, protocol, destination_port, action,
			is_applied, applied_at, generated_at, expires_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		)
	`

	_, err := r.db.ExecContext(
		ctx, query,
		entry.UserID, entry.AgentID, entry.RuleChain, entry.RuleType, entry.RuleContent,
		entry.SourceIP, entry.DestinationCIDR, entry.Protocol, entry.DestinationPort, entry.Action,
		entry.IsApplied, entry.AppliedAt, entry.GeneratedAt, entry.ExpiresAt,
	)

	if err != nil {
		return fmt.Errorf("failed to insert firewall rule cache entry: %w", err)
	}

	return nil
}

// ClearUserRules removes all cached rules for a user
func (r *FirewallRulesCacheRepository) ClearUserRules(ctx context.Context, userID string) error {
	query := `DELETE FROM firewall_rules_cache WHERE user_id = $1`

	_, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to clear user rules from cache: %w", err)
	}

	return nil
}

// ListUserRules lists all cached rules for a user
func (r *FirewallRulesCacheRepository) ListUserRules(ctx context.Context, userID string) ([]FirewallRuleCacheEntry, error) {
	query := `
		SELECT
			id, user_id, agent_id, rule_chain, rule_type, rule_content,
			source_ip, destination_cidr, protocol, destination_port, action,
			is_applied, applied_at, generated_at, expires_at
		FROM firewall_rules_cache
		WHERE user_id = $1
		ORDER BY generated_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list user rules: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var rules []FirewallRuleCacheEntry
	for rows.Next() {
		var rule FirewallRuleCacheEntry
		var agentID sql.NullString

		err := rows.Scan(
			&rule.ID, &rule.UserID, &agentID, &rule.RuleChain, &rule.RuleType, &rule.RuleContent,
			&rule.SourceIP, &rule.DestinationCIDR, &rule.Protocol, &rule.DestinationPort, &rule.Action,
			&rule.IsApplied, &rule.AppliedAt, &rule.GeneratedAt, &rule.ExpiresAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan firewall rule: %w", err)
		}

		if agentID.Valid {
			rule.AgentID = agentID.String
		}

		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating firewall rules: %w", err)
	}

	return rules, nil
}

// GetRuleStats gets statistics about cached firewall rules
func (r *FirewallRulesCacheRepository) GetRuleStats(ctx context.Context) (map[string]interface{}, error) {
	query := `
		SELECT
			COUNT(*) as total_rules,
			COUNT(DISTINCT user_id) as total_users,
			SUM(CASE WHEN is_applied = TRUE THEN 1 ELSE 0 END) as applied_rules,
			SUM(CASE WHEN expires_at IS NOT NULL AND expires_at <= NOW() THEN 1 ELSE 0 END) as expired_rules
		FROM firewall_rules_cache
	`

	var totalRules, totalUsers, appliedRules, expiredRules int
	err := r.db.QueryRowContext(ctx, query).Scan(&totalRules, &totalUsers, &appliedRules, &expiredRules)
	if err != nil {
		return nil, fmt.Errorf("failed to get rule stats: %w", err)
	}

	stats := map[string]interface{}{
		"total_rules":   totalRules,
		"total_users":   totalUsers,
		"applied_rules": appliedRules,
		"expired_rules": expiredRules,
	}

	return stats, nil
}

// ListAllRules retrieves all firewall rules from cache across all users
func (r *FirewallRulesCacheRepository) ListAllRules(ctx context.Context) ([]FirewallRuleCacheEntry, error) {
	query := `
		SELECT
			id, user_id, agent_id, rule_chain, rule_type, rule_content,
			source_ip, destination_cidr, protocol, destination_port, action,
			is_applied, applied_at, generated_at, expires_at,
			COALESCE(peer_name, ''), COALESCE(vpn_protocol, '')
		FROM firewall_rules_cache
		WHERE is_applied = TRUE
		ORDER BY user_id, generated_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query all rules: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var rules []FirewallRuleCacheEntry
	for rows.Next() {
		var rule FirewallRuleCacheEntry
		var agentID sql.NullString
		err := rows.Scan(
			&rule.ID, &rule.UserID, &agentID, &rule.RuleChain, &rule.RuleType, &rule.RuleContent,
			&rule.SourceIP, &rule.DestinationCIDR, &rule.Protocol, &rule.DestinationPort, &rule.Action,
			&rule.IsApplied, &rule.AppliedAt, &rule.GeneratedAt, &rule.ExpiresAt,
			&rule.PeerName, &rule.VPNProtocol,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rule: %w", err)
		}
		if agentID.Valid {
			rule.AgentID = agentID.String
		}
		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rules: %w", err)
	}

	return rules, nil
}

// SyncAllUsers synchronizes firewall rules for all users with network access
func (s *FirewallService) SyncAllUsers(ctx context.Context, interfaceID int) error {
	// Get all unique user IDs from firewall rules cache
	query := `
		SELECT DISTINCT user_id
		FROM firewall_rules_cache
		WHERE is_applied = TRUE
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to query user IDs: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var userIDs []string
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return fmt.Errorf("failed to scan user ID: %w", err)
		}
		userIDs = append(userIDs, userID)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("error iterating user IDs: %w", err)
	}

	// Sync rules for each user
	successCount := 0
	failureCount := 0
	for _, userID := range userIDs {
		if err := s.SyncUserRules(ctx, userID, interfaceID); err != nil {
			fmt.Printf("Warning: failed to sync rules for user %s: %v\n", userID, err)
			failureCount++
			continue
		}
		successCount++
	}

	if failureCount > 0 {
		return fmt.Errorf("synced %d users successfully, %d failures", successCount, failureCount)
	}

	return nil
}
