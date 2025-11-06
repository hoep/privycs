package usecases

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

// AllowedIPsCalculator calculates permitted WireGuard AllowedIPs based on user access rights
// This enforces Access Control Matrix decisions at the VPN tunnel level
type AllowedIPsCalculator struct {
	accessRepo AccessControlResolver
}

// AccessControlResolver defines interface for resolving user access rights
// This abstraction allows testing with mock repositories
type AccessControlResolver interface {
	GetUserPermittedNetworks(ctx context.Context, userID string) ([]NetworkPermission, error)
	GetUserDeniedNetworks(ctx context.Context, userID string) ([]string, error)
}

// NetworkPermission represents a network that a user has access to
type NetworkPermission struct {
	NetworkID        string
	NetworkName      string
	NetworkCIDR      string
	AccessType       string   // 'full', 'restricted', 'deny'
	AllowedProtocols []string // tcp, udp, icmp
	AllowedPorts     []int
	DeniedPorts      []int
	Priority         int
	StartsAt         *time.Time
	ExpiresAt        *time.Time
}

// AllowedIPsResult represents the calculation result
type AllowedIPsResult struct {
	CalculatedIPs     []string
	PermittedNetworks []string
	DeniedNetworks    []string
	RequestedIPs      []string
	WasRestricted     bool
	RestrictionReason string
}

// NewAllowedIPsCalculator creates a new AllowedIPs calculator
func NewAllowedIPsCalculator(accessRepo AccessControlResolver) *AllowedIPsCalculator {
	return &AllowedIPsCalculator{
		accessRepo: accessRepo,
	}
}

// CalculateAllowedIPsForPeer calculates enforced AllowedIPs for a peer based on user permissions
// This is the main entry point for Access Control enforcement
//
// Logic:
//  1. Get user's permitted networks from Access Control Matrix
//  2. Get user's explicitly denied networks (DENY beats ALLOW)
//  3. Validate requested AllowedIPs against permitted networks
//  4. Return intersection of (Requested ∩ Permitted) - Denied
//
// Parameters:
//   - ctx: Context for cancellation and timeouts
//   - userID: Owner of the peer (from wireguard_peers.user_id)
//   - requestedIPs: AllowedIPs requested by user or admin
//
// Returns:
//   - AllowedIPsResult with calculated IPs and restriction info
//   - Error if user has no network access or validation fails
func (c *AllowedIPsCalculator) CalculateAllowedIPsForPeer(ctx context.Context, userID string, requestedIPs []string) (*AllowedIPsResult, error) {
	if userID == "" {
		return nil, fmt.Errorf("user_id cannot be empty")
	}

	if len(requestedIPs) == 0 {
		return nil, fmt.Errorf("requested_ips cannot be empty")
	}

	// Step 1: Get user's permitted networks
	permittedNetworks, err := c.accessRepo.GetUserPermittedNetworks(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user permitted networks: %w", err)
	}

	if len(permittedNetworks) == 0 {
		return nil, fmt.Errorf("user %s has no network access permissions", userID)
	}

	// Step 2: Get user's explicitly denied networks
	deniedCIDRs, err := c.accessRepo.GetUserDeniedNetworks(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user denied networks: %w", err)
	}

	// Extract permitted CIDRs
	permittedCIDRs := make([]string, 0, len(permittedNetworks))
	for _, perm := range permittedNetworks {
		if perm.AccessType != "deny" {
			permittedCIDRs = append(permittedCIDRs, perm.NetworkCIDR)
		}
	}

	// Step 3: Calculate intersection of requested and permitted
	calculatedIPs, wasRestricted, reason := c.intersectCIDRLists(requestedIPs, permittedCIDRs, deniedCIDRs)

	if len(calculatedIPs) == 0 {
		return nil, fmt.Errorf("no allowed IPs: user %s has no access to requested networks", userID)
	}

	result := &AllowedIPsResult{
		CalculatedIPs:     calculatedIPs,
		PermittedNetworks: permittedCIDRs,
		DeniedNetworks:    deniedCIDRs,
		RequestedIPs:      requestedIPs,
		WasRestricted:     wasRestricted,
		RestrictionReason: reason,
	}

	return result, nil
}

// intersectCIDRLists calculates the intersection of requested and permitted CIDRs
// Excludes any denied CIDRs (DENY beats ALLOW)
//
// Logic:
//  1. If requested contains 0.0.0.0/0 or ::/0 → return all permitted networks
//  2. For each requested CIDR:
//     - Check if contained in any permitted CIDR
//     - Check if NOT in any denied CIDR
//  3. Return list of allowed CIDRs
//
// Returns:
//   - calculatedIPs: List of allowed CIDRs
//   - wasRestricted: True if requested IPs were restricted
//   - reason: Human-readable explanation of restriction
func (c *AllowedIPsCalculator) intersectCIDRLists(requested, permitted, denied []string) ([]string, bool, string) {
	var calculatedIPs []string
	wasRestricted := false
	var restrictionReasons []string

	// Check if user requested full access (0.0.0.0/0 or ::/0)
	hasFullAccessRequest := false
	for _, reqCIDR := range requested {
		if reqCIDR == "0.0.0.0/0" || reqCIDR == "::/0" {
			hasFullAccessRequest = true
			break
		}
	}

	if hasFullAccessRequest {
		// User requested full access → restrict to permitted networks only
		wasRestricted = true
		restrictionReasons = append(restrictionReasons, "full access requested but restricted to permitted networks")

		// Return all permitted networks minus denied
		for _, permCIDR := range permitted {
			if !c.isCIDRInList(permCIDR, denied) {
				calculatedIPs = append(calculatedIPs, permCIDR)
			}
		}

		return calculatedIPs, wasRestricted, strings.Join(restrictionReasons, "; ")
	}

	// Check each requested CIDR
	for _, reqCIDR := range requested {
		// Parse requested CIDR
		_, reqNet, err := net.ParseCIDR(reqCIDR)
		if err != nil {
			// Invalid CIDR → skip with warning
			restrictionReasons = append(restrictionReasons, fmt.Sprintf("invalid CIDR %s skipped", reqCIDR))
			wasRestricted = true
			continue
		}

		// Check if requested CIDR is explicitly denied
		if c.isCIDRInList(reqCIDR, denied) {
			restrictionReasons = append(restrictionReasons, fmt.Sprintf("network %s explicitly denied", reqCIDR))
			wasRestricted = true
			continue
		}

		// Check if requested CIDR is contained in any permitted CIDR
		isPermitted := false
		for _, permCIDR := range permitted {
			if c.isCIDRContainedIn(reqNet, permCIDR) {
				isPermitted = true
				break
			}
		}

		if isPermitted {
			// Requested CIDR is permitted → include it
			calculatedIPs = append(calculatedIPs, reqCIDR)
		} else {
			// Requested CIDR not in permitted list
			restrictionReasons = append(restrictionReasons, fmt.Sprintf("network %s not in permitted networks", reqCIDR))
			wasRestricted = true
		}
	}

	reason := ""
	if wasRestricted && len(restrictionReasons) > 0 {
		reason = strings.Join(restrictionReasons, "; ")
	}

	return calculatedIPs, wasRestricted, reason
}

// isCIDRInList checks if a CIDR is in a list of CIDRs
func (c *AllowedIPsCalculator) isCIDRInList(cidr string, list []string) bool {
	for _, item := range list {
		if cidr == item {
			return true
		}
	}
	return false
}

// isCIDRContainedIn checks if a requested network is contained within a permitted network
// Examples:
//   - 10.1.5.0/24 is contained in 10.1.0.0/16 → true
//   - 10.2.0.0/24 is contained in 10.1.0.0/16 → false
//   - 10.1.0.0/16 is contained in 10.1.0.0/16 → true (exact match)
func (c *AllowedIPsCalculator) isCIDRContainedIn(requestedNet *net.IPNet, permittedCIDR string) bool {
	_, permittedNet, err := net.ParseCIDR(permittedCIDR)
	if err != nil {
		return false
	}

	// Check if requested network is contained in permitted network
	// This is true if:
	//  1. The requested network's first IP is in the permitted network
	//  2. The requested network's last IP is in the permitted network
	//  3. OR the networks are identical

	// Get network addresses
	reqIP := requestedNet.IP
	reqMaskSize, _ := requestedNet.Mask.Size()
	permMaskSize, _ := permittedNet.Mask.Size()

	// If requested network is larger (less specific) than permitted, cannot be contained
	if reqMaskSize < permMaskSize {
		return false
	}

	// Check if requested IP is in permitted network
	return permittedNet.Contains(reqIP)
}

// ValidateCIDRFormat validates that a CIDR string is properly formatted
func (c *AllowedIPsCalculator) ValidateCIDRFormat(cidr string) error {
	_, _, err := net.ParseCIDR(cidr)
	if err != nil {
		return fmt.Errorf("invalid CIDR format %s: %w", cidr, err)
	}
	return nil
}

// GetUserPermittedNetworkCIDRs is a convenience method that returns only the CIDR strings
// This is useful for display purposes or simple validation
func (c *AllowedIPsCalculator) GetUserPermittedNetworkCIDRs(ctx context.Context, userID string) ([]string, error) {
	permissions, err := c.accessRepo.GetUserPermittedNetworks(ctx, userID)
	if err != nil {
		return nil, err
	}

	cidrs := make([]string, 0, len(permissions))
	for _, perm := range permissions {
		if perm.AccessType != "deny" {
			cidrs = append(cidrs, perm.NetworkCIDR)
		}
	}

	return cidrs, nil
}

// SubtractDeniedFromAllowed removes denied CIDRs from allowed CIDRs
// This implements DENY beats ALLOW logic
//
// Note: This is a simplified implementation that removes exact matches.
// For complex CIDR subtraction (e.g., removing 10.1.5.0/24 from 10.1.0.0/16),
// more sophisticated CIDR math would be required.
func (c *AllowedIPsCalculator) SubtractDeniedFromAllowed(allowed, denied []string) []string {
	result := make([]string, 0, len(allowed))

	for _, allowedCIDR := range allowed {
		isDenied := false
		for _, deniedCIDR := range denied {
			if allowedCIDR == deniedCIDR {
				isDenied = true
				break
			}

			// Check if allowed CIDR is contained in denied CIDR
			_, allowedNet, err1 := net.ParseCIDR(allowedCIDR)
			_, deniedNet, err2 := net.ParseCIDR(deniedCIDR)
			if err1 == nil && err2 == nil {
				if deniedNet.Contains(allowedNet.IP) {
					// Allowed network is within denied network
					isDenied = true
					break
				}
			}
		}

		if !isDenied {
			result = append(result, allowedCIDR)
		}
	}

	return result
}

// CalculateAllowedIPsForMultiplePeers calculates AllowedIPs for multiple peers in one operation
// This is useful for bulk operations and performance optimization
func (c *AllowedIPsCalculator) CalculateAllowedIPsForMultiplePeers(ctx context.Context, peerRequests []PeerAllowedIPsRequest) (map[string]*AllowedIPsResult, error) {
	results := make(map[string]*AllowedIPsResult)

	for _, req := range peerRequests {
		result, err := c.CalculateAllowedIPsForPeer(ctx, req.UserID, req.RequestedIPs)
		if err != nil {
			// Store error in result
			results[req.PeerID] = &AllowedIPsResult{
				RequestedIPs:      req.RequestedIPs,
				WasRestricted:     true,
				RestrictionReason: fmt.Sprintf("calculation failed: %v", err),
			}
			continue
		}

		results[req.PeerID] = result
	}

	return results, nil
}

// PeerAllowedIPsRequest represents a request to calculate AllowedIPs for a peer
type PeerAllowedIPsRequest struct {
	PeerID       string
	UserID       string
	RequestedIPs []string
}
