package use_cases

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
)

// ConfigureGeoRulesUseCase handles geo-based routing rule configuration
type ConfigureGeoRulesUseCase struct {
	routingRuleRepository repositories.PeerRoutingRuleRepository
	providerRepository    repositories.OverlayProviderRepository
	interfaceRepo         repositories.InterfaceRepository
}

// NewConfigureGeoRulesUseCase creates a new use case instance
func NewConfigureGeoRulesUseCase(
	routingRuleRepository repositories.PeerRoutingRuleRepository,
	providerRepository repositories.OverlayProviderRepository,
	interfaceRepo repositories.InterfaceRepository,
) *ConfigureGeoRulesUseCase {
	return &ConfigureGeoRulesUseCase{
		routingRuleRepository: routingRuleRepository,
		providerRepository:    providerRepository,
		interfaceRepo:         interfaceRepo,
	}
}

// GeoRule represents a single geo-routing rule
type GeoRule struct {
	CountryCode        string    // "DE", "AT", "US"
	RoutingInterfaceID uuid.UUID // Provider to route through
	Priority           int       // Rule priority
}

// ConfigureGeoRulesRequest contains the configuration request
type ConfigureGeoRulesRequest struct {
	ServerInterfaceID int       // Server interface to configure rules for
	Rules             []GeoRule // List of country → provider mappings
	CreatedBy         *string   // User who configured rules
	ReplaceExisting   bool      // Replace all existing rules or merge
}

// ConfigureGeoRulesResponse contains the configuration result
type ConfigureGeoRulesResponse struct {
	ServerInterfaceID int
	RulesCreated      int
	RulesUpdated      int
	RulesDeleted      int
	TotalActiveRules  int
}

// Execute performs geo-routing rule configuration
func (uc *ConfigureGeoRulesUseCase) Execute(
	ctx context.Context,
	req *ConfigureGeoRulesRequest,
) (*ConfigureGeoRulesResponse, error) {
	// Step 1: Validate request
	if err := uc.validateRequest(ctx, req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Step 2: If replace mode, delete existing rules
	var rulesDeleted int
	if req.ReplaceExisting {
		deleted, err := uc.deleteExistingRules(ctx, req.ServerInterfaceID)
		if err != nil {
			return nil, fmt.Errorf("delete existing rules failed: %w", err)
		}
		rulesDeleted = deleted
	}

	// Step 3: Create or update rules
	rulesCreated, rulesUpdated, err := uc.createOrUpdateRules(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("create/update rules failed: %w", err)
	}

	// Step 4: Count total active rules
	totalActive, err := uc.countActiveRules(ctx, req.ServerInterfaceID)
	if err != nil {
		return nil, fmt.Errorf("count active rules failed: %w", err)
	}

	response := &ConfigureGeoRulesResponse{
		ServerInterfaceID: req.ServerInterfaceID,
		RulesCreated:      rulesCreated,
		RulesUpdated:      rulesUpdated,
		RulesDeleted:      rulesDeleted,
		TotalActiveRules:  totalActive,
	}

	return response, nil
}

// validateRequest validates the configuration request
func (uc *ConfigureGeoRulesUseCase) validateRequest(
	ctx context.Context,
	req *ConfigureGeoRulesRequest,
) error {
	if req.ServerInterfaceID <= 0 {
		return fmt.Errorf("invalid server_interface_id")
	}

	// Verify server interface exists
	exists, err := uc.interfaceRepo.Exists(ctx, req.ServerInterfaceID)
	if err != nil {
		return fmt.Errorf("check interface existence: %w", err)
	}
	if !exists {
		return fmt.Errorf("server interface %d not found", req.ServerInterfaceID)
	}

	// Validate each rule
	seenCountries := make(map[string]bool)
	for i, rule := range req.Rules {
		// Validate country code
		if !isValidCountryCode(rule.CountryCode) {
			return fmt.Errorf("rule %d: invalid country_code: %s", i, rule.CountryCode)
		}

		// Check for duplicates
		if seenCountries[rule.CountryCode] {
			return fmt.Errorf("rule %d: duplicate country_code: %s", i, rule.CountryCode)
		}
		seenCountries[rule.CountryCode] = true

		// Verify routing interface exists
		provider, err := uc.providerRepository.GetByID(ctx, rule.RoutingInterfaceID)
		if err != nil {
			return fmt.Errorf("rule %d: routing interface not found: %w", i, err)
		}
		if provider == nil {
			return fmt.Errorf("rule %d: routing interface %s not found", i, rule.RoutingInterfaceID)
		}

		// Verify priority is valid
		if rule.Priority < 0 {
			return fmt.Errorf("rule %d: priority cannot be negative", i)
		}
	}

	return nil
}

// deleteExistingRules removes all existing geo-routing rules for interface
func (uc *ConfigureGeoRulesUseCase) deleteExistingRules(
	ctx context.Context,
	interfaceID int,
) (int, error) {
	return uc.routingRuleRepository.DeleteByInterfaceAndType(
		ctx,
		interfaceID,
		"country", // Delete country-based rules only
	)
}

// createOrUpdateRules creates new rules or updates existing ones
func (uc *ConfigureGeoRulesUseCase) createOrUpdateRules(
	ctx context.Context,
	req *ConfigureGeoRulesRequest,
) (int, int, error) {
	rulesCreated := 0
	rulesUpdated := 0

	for _, geoRule := range req.Rules {
		// Create domain entity
		rule, err := entities.NewPeerRoutingRuleByCountry(
			req.ServerInterfaceID,
			geoRule.CountryCode,
			geoRule.RoutingInterfaceID,
		)
		if err != nil {
			return rulesCreated, rulesUpdated, fmt.Errorf("create rule entity: %w", err)
		}

		// Set priority
		if err := rule.SetPriority(geoRule.Priority); err != nil {
			return rulesCreated, rulesUpdated, fmt.Errorf("set priority: %w", err)
		}

		// Set creator
		if req.CreatedBy != nil {
			rule.CreatedBy = req.CreatedBy
		}

		// Check if rule already exists
		existing, err := uc.routingRuleRepository.GetByInterfaceAndCountry(
			ctx,
			req.ServerInterfaceID,
			geoRule.CountryCode,
		)

		if err != nil && !isNotFoundError(err) {
			return rulesCreated, rulesUpdated, fmt.Errorf("check existing rule: %w", err)
		}

		if existing != nil {
			// Update existing rule
			rule.ID = existing.ID
			if err := uc.routingRuleRepository.Update(ctx, rule); err != nil {
				return rulesCreated, rulesUpdated, fmt.Errorf("update rule: %w", err)
			}
			rulesUpdated++
		} else {
			// Create new rule
			if err := uc.routingRuleRepository.Create(ctx, rule); err != nil {
				return rulesCreated, rulesUpdated, fmt.Errorf("create rule: %w", err)
			}
			rulesCreated++
		}
	}

	return rulesCreated, rulesUpdated, nil
}

// countActiveRules counts total active geo-routing rules for interface
func (uc *ConfigureGeoRulesUseCase) countActiveRules(
	ctx context.Context,
	interfaceID int,
) (int, error) {
	rules, err := uc.routingRuleRepository.GetByInterface(ctx, interfaceID)
	if err != nil {
		return 0, err
	}

	activeCount := 0
	for _, rule := range rules {
		if rule.Enabled && rule.IsGeoBasedRule() {
			activeCount++
		}
	}

	return activeCount, nil
}

// isValidCountryCode checks if country code is valid ISO 3166-1 alpha-2
func isValidCountryCode(code string) bool {
	if len(code) != 2 {
		return false
	}
	// Check if uppercase letters
	for _, c := range code {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}

// isNotFoundError checks if error indicates resource not found
func isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return contains(errMsg, "not found") ||
	       contains(errMsg, "no rows") ||
	       contains(errMsg, "does not exist")
}
