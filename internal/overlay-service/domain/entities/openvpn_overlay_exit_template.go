package entities

import (
	"fmt"
	"regexp"
	"time"
)

// OpenVPNOverlayExitTemplate represents a reusable configuration template for OpenVPN exits
// Templates allow quick creation of multiple exits with consistent settings
type OpenVPNOverlayExitTemplate struct {
	ID         int
	ProviderID int

	// Template Identification
	TemplateName string
	Description  *string

	// Default Connection Settings (can be overridden per exit)
	DefaultPort     int    // Default: 1194
	DefaultProtocol string // udp, tcp, udp6, tcp6

	// Cipher and Auth (override provider defaults if set)
	Cipher *string // e.g., AES-256-GCM
	Auth   *string // e.g., SHA512

	// Geo Targeting Preferences
	PreferredCountries []string // ISO country codes, e.g., ["AT", "DE", "CH"]
	ExcludedCountries  []string // Countries to avoid
	PreferredRegion    *string  // europe, americas, asia, oceania, africa

	// Load Balancing & Routing
	DefaultWeight       int    // Default weight for exits created from template (1-1000)
	RoutingMode         string // round_robin, lowest_latency, geo_proximity, weighted
	FailoverEnabled     bool   // Enable automatic failover to next exit
	FailoverThreshold   int    // Consecutive failures before failover (default: 3)
	HealthCheckInterval int    // Health check interval in seconds (default: 30)

	// Network Namespace Configuration
	NamespacePrefix *string // Prefix for generated namespace names
	VethSubnetBase  *string // Base subnet for veth pairs (e.g., 10.201.0.0/16)

	// Autostart Settings
	Autostart        bool     // Whether exits should auto-start
	MaxAutostarted   int      // Maximum number of exits to auto-start (0 = unlimited)
	AutostartRegions []string // Regions to auto-start exits in

	// Capacity Limits
	MaxConnections int // Maximum connections per exit (default: 1000)

	// Audit
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy *string
}

// templateNamePattern validates template names
var templateNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_\- ]{0,98}[a-zA-Z0-9]$|^[a-zA-Z0-9]$`)

// ValidRoutingModes lists valid routing modes
var ValidRoutingModes = map[string]bool{
	"round_robin":    true,
	"lowest_latency": true,
	"geo_proximity":  true,
	"weighted":       true,
	"manual":         true,
}

// ValidRegions lists valid region identifiers
var ValidRegions = map[string]bool{
	"europe":   true,
	"americas": true,
	"asia":     true,
	"oceania":  true,
	"africa":   true,
	"all":      true,
}

// NewOpenVPNOverlayExitTemplate creates a new exit template with validation
func NewOpenVPNOverlayExitTemplate(
	providerID int,
	templateName string,
) (*OpenVPNOverlayExitTemplate, error) {
	if providerID <= 0 {
		return nil, fmt.Errorf("provider_id required")
	}
	if templateName == "" {
		return nil, fmt.Errorf("template_name required")
	}
	if !templateNamePattern.MatchString(templateName) {
		return nil, fmt.Errorf("invalid template_name format: must be 1-100 alphanumeric characters with underscores, hyphens, or spaces")
	}

	now := time.Now()
	template := &OpenVPNOverlayExitTemplate{
		ProviderID:          providerID,
		TemplateName:        templateName,
		DefaultPort:         1194,
		DefaultProtocol:     "udp",
		DefaultWeight:       100,
		RoutingMode:         "round_robin",
		FailoverEnabled:     true,
		FailoverThreshold:   3,
		HealthCheckInterval: 30,
		Autostart:           false,
		MaxAutostarted:      0,
		MaxConnections:      1000,
		PreferredCountries:  []string{},
		ExcludedCountries:   []string{},
		AutostartRegions:    []string{},
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	return template, nil
}

// Validate performs comprehensive validation
func (t *OpenVPNOverlayExitTemplate) Validate() error {
	if t.ProviderID <= 0 {
		return fmt.Errorf("provider_id required")
	}
	if t.TemplateName == "" {
		return fmt.Errorf("template_name required")
	}
	if !templateNamePattern.MatchString(t.TemplateName) {
		return fmt.Errorf("invalid template_name format")
	}

	// Validate port
	if t.DefaultPort <= 0 || t.DefaultPort > 65535 {
		return fmt.Errorf("invalid default_port: must be 1-65535")
	}

	// Validate protocol
	validProtocols := map[string]bool{"udp": true, "tcp": true, "udp6": true, "tcp6": true}
	if !validProtocols[t.DefaultProtocol] {
		return fmt.Errorf("invalid default_protocol: must be udp, tcp, udp6, or tcp6")
	}

	// Validate weight
	if t.DefaultWeight < 0 || t.DefaultWeight > 1000 {
		return fmt.Errorf("default_weight must be 0-1000")
	}

	// Validate routing mode
	if t.RoutingMode != "" && !ValidRoutingModes[t.RoutingMode] {
		return fmt.Errorf("invalid routing_mode: must be round_robin, lowest_latency, geo_proximity, weighted, or manual")
	}

	// Validate failover threshold
	if t.FailoverThreshold < 1 || t.FailoverThreshold > 100 {
		return fmt.Errorf("failover_threshold must be 1-100")
	}

	// Validate health check interval
	if t.HealthCheckInterval < 5 || t.HealthCheckInterval > 3600 {
		return fmt.Errorf("health_check_interval must be 5-3600 seconds")
	}

	// Validate preferred region
	if t.PreferredRegion != nil && *t.PreferredRegion != "" {
		if !ValidRegions[*t.PreferredRegion] {
			return fmt.Errorf("invalid preferred_region")
		}
	}

	// Validate country codes
	for _, code := range t.PreferredCountries {
		if !countryCodePattern.MatchString(code) {
			return fmt.Errorf("invalid preferred_country code: %s", code)
		}
	}
	for _, code := range t.ExcludedCountries {
		if !countryCodePattern.MatchString(code) {
			return fmt.Errorf("invalid excluded_country code: %s", code)
		}
	}

	// Validate max autostarted
	if t.MaxAutostarted < 0 {
		return fmt.Errorf("max_autostarted cannot be negative")
	}

	// Validate max connections
	if t.MaxConnections < 0 {
		return fmt.Errorf("max_connections cannot be negative")
	}

	return nil
}

// SetDescription sets the template description
func (t *OpenVPNOverlayExitTemplate) SetDescription(desc string) {
	if desc == "" {
		t.Description = nil
	} else {
		t.Description = &desc
	}
	t.UpdatedAt = time.Now()
}

// SetConnectionDefaults sets default connection parameters
func (t *OpenVPNOverlayExitTemplate) SetConnectionDefaults(port int, protocol string) error {
	if port <= 0 || port > 65535 {
		return fmt.Errorf("invalid port: must be 1-65535")
	}
	validProtocols := map[string]bool{"udp": true, "tcp": true, "udp6": true, "tcp6": true}
	if !validProtocols[protocol] {
		return fmt.Errorf("invalid protocol")
	}

	t.DefaultPort = port
	t.DefaultProtocol = protocol
	t.UpdatedAt = time.Now()
	return nil
}

// SetCipherAuth sets cipher and auth overrides
func (t *OpenVPNOverlayExitTemplate) SetCipherAuth(cipher, auth *string) {
	t.Cipher = cipher
	t.Auth = auth
	t.UpdatedAt = time.Now()
}

// SetPreferredCountries sets the list of preferred countries
func (t *OpenVPNOverlayExitTemplate) SetPreferredCountries(countries []string) error {
	for _, code := range countries {
		if !countryCodePattern.MatchString(code) {
			return fmt.Errorf("invalid country code: %s", code)
		}
	}
	t.PreferredCountries = countries
	t.UpdatedAt = time.Now()
	return nil
}

// SetExcludedCountries sets the list of excluded countries
func (t *OpenVPNOverlayExitTemplate) SetExcludedCountries(countries []string) error {
	for _, code := range countries {
		if !countryCodePattern.MatchString(code) {
			return fmt.Errorf("invalid country code: %s", code)
		}
	}
	t.ExcludedCountries = countries
	t.UpdatedAt = time.Now()
	return nil
}

// SetPreferredRegion sets the preferred region
func (t *OpenVPNOverlayExitTemplate) SetPreferredRegion(region string) error {
	if region != "" && !ValidRegions[region] {
		return fmt.Errorf("invalid region: %s", region)
	}
	if region == "" {
		t.PreferredRegion = nil
	} else {
		t.PreferredRegion = &region
	}
	t.UpdatedAt = time.Now()
	return nil
}

// SetRoutingMode sets the routing mode
func (t *OpenVPNOverlayExitTemplate) SetRoutingMode(mode string) error {
	if !ValidRoutingModes[mode] {
		return fmt.Errorf("invalid routing_mode: %s", mode)
	}
	t.RoutingMode = mode
	t.UpdatedAt = time.Now()
	return nil
}

// SetWeight sets the default weight
func (t *OpenVPNOverlayExitTemplate) SetWeight(weight int) error {
	if weight < 0 || weight > 1000 {
		return fmt.Errorf("weight must be 0-1000")
	}
	t.DefaultWeight = weight
	t.UpdatedAt = time.Now()
	return nil
}

// SetFailoverConfig configures failover settings
func (t *OpenVPNOverlayExitTemplate) SetFailoverConfig(enabled bool, threshold int) error {
	if threshold < 1 || threshold > 100 {
		return fmt.Errorf("failover_threshold must be 1-100")
	}
	t.FailoverEnabled = enabled
	t.FailoverThreshold = threshold
	t.UpdatedAt = time.Now()
	return nil
}

// SetHealthCheckInterval sets the health check interval
func (t *OpenVPNOverlayExitTemplate) SetHealthCheckInterval(seconds int) error {
	if seconds < 5 || seconds > 3600 {
		return fmt.Errorf("health_check_interval must be 5-3600 seconds")
	}
	t.HealthCheckInterval = seconds
	t.UpdatedAt = time.Now()
	return nil
}

// SetNamespaceConfig sets namespace configuration
func (t *OpenVPNOverlayExitTemplate) SetNamespaceConfig(prefix, vethSubnetBase string) {
	if prefix == "" {
		t.NamespacePrefix = nil
	} else {
		t.NamespacePrefix = &prefix
	}
	if vethSubnetBase == "" {
		t.VethSubnetBase = nil
	} else {
		t.VethSubnetBase = &vethSubnetBase
	}
	t.UpdatedAt = time.Now()
}

// SetAutostart enables or disables autostart
func (t *OpenVPNOverlayExitTemplate) SetAutostart(enabled bool) {
	t.Autostart = enabled
	t.UpdatedAt = time.Now()
}

// SetMaxAutostarted sets maximum auto-started exits
func (t *OpenVPNOverlayExitTemplate) SetMaxAutostarted(max int) error {
	if max < 0 {
		return fmt.Errorf("max_autostarted cannot be negative")
	}
	t.MaxAutostarted = max
	t.UpdatedAt = time.Now()
	return nil
}

// SetAutostartRegions sets regions for autostart
func (t *OpenVPNOverlayExitTemplate) SetAutostartRegions(regions []string) error {
	for _, region := range regions {
		if !ValidRegions[region] {
			return fmt.Errorf("invalid region: %s", region)
		}
	}
	t.AutostartRegions = regions
	t.UpdatedAt = time.Now()
	return nil
}

// SetMaxConnections sets maximum connections per exit
func (t *OpenVPNOverlayExitTemplate) SetMaxConnections(max int) error {
	if max < 0 {
		return fmt.Errorf("max_connections cannot be negative")
	}
	t.MaxConnections = max
	t.UpdatedAt = time.Now()
	return nil
}

// IsCountryPreferred checks if a country is in the preferred list
func (t *OpenVPNOverlayExitTemplate) IsCountryPreferred(countryCode string) bool {
	if len(t.PreferredCountries) == 0 {
		return true // No preferences means all are accepted
	}
	for _, code := range t.PreferredCountries {
		if code == countryCode {
			return true
		}
	}
	return false
}

// IsCountryExcluded checks if a country is in the excluded list
func (t *OpenVPNOverlayExitTemplate) IsCountryExcluded(countryCode string) bool {
	for _, code := range t.ExcludedCountries {
		if code == countryCode {
			return true
		}
	}
	return false
}

// ShouldAutostart checks if an exit with given properties should autostart
func (t *OpenVPNOverlayExitTemplate) ShouldAutostart(countryCode, region string, currentAutostartedCount int) bool {
	if !t.Autostart {
		return false
	}

	// Check max autostarted limit
	if t.MaxAutostarted > 0 && currentAutostartedCount >= t.MaxAutostarted {
		return false
	}

	// Check region filter
	if len(t.AutostartRegions) > 0 {
		found := false
		for _, r := range t.AutostartRegions {
			if r == region || r == "all" {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check country exclusions
	if t.IsCountryExcluded(countryCode) {
		return false
	}

	return true
}

// Clone creates a deep copy of the template
func (t *OpenVPNOverlayExitTemplate) Clone() *OpenVPNOverlayExitTemplate {
	clone := *t

	// Deep copy slices
	clone.PreferredCountries = make([]string, len(t.PreferredCountries))
	copy(clone.PreferredCountries, t.PreferredCountries)

	clone.ExcludedCountries = make([]string, len(t.ExcludedCountries))
	copy(clone.ExcludedCountries, t.ExcludedCountries)

	clone.AutostartRegions = make([]string, len(t.AutostartRegions))
	copy(clone.AutostartRegions, t.AutostartRegions)

	// Deep copy pointers
	if t.Description != nil {
		desc := *t.Description
		clone.Description = &desc
	}
	if t.Cipher != nil {
		cipher := *t.Cipher
		clone.Cipher = &cipher
	}
	if t.Auth != nil {
		auth := *t.Auth
		clone.Auth = &auth
	}
	if t.PreferredRegion != nil {
		region := *t.PreferredRegion
		clone.PreferredRegion = &region
	}
	if t.NamespacePrefix != nil {
		prefix := *t.NamespacePrefix
		clone.NamespacePrefix = &prefix
	}
	if t.VethSubnetBase != nil {
		base := *t.VethSubnetBase
		clone.VethSubnetBase = &base
	}

	return &clone
}

// GetDisplayName returns a user-friendly display name
func (t *OpenVPNOverlayExitTemplate) GetDisplayName() string {
	return t.TemplateName
}

// GetRoutingModeDescription returns a description of the routing mode
func (t *OpenVPNOverlayExitTemplate) GetRoutingModeDescription() string {
	switch t.RoutingMode {
	case "round_robin":
		return "Round Robin (rotate through exits)"
	case "lowest_latency":
		return "Lowest Latency (prefer fastest exit)"
	case "geo_proximity":
		return "Geo Proximity (prefer closest exit)"
	case "weighted":
		return "Weighted (use weight values)"
	case "manual":
		return "Manual (explicit selection)"
	default:
		return t.RoutingMode
	}
}

// ApplyToExit applies template settings to an exit entity
func (t *OpenVPNOverlayExitTemplate) ApplyToExit(exit *OpenVPNOverlayExit) {
	// Apply connection defaults
	if exit.Port == 0 {
		exit.Port = t.DefaultPort
	}
	if exit.Protocol == "" {
		exit.Protocol = t.DefaultProtocol
	}

	// Apply cipher/auth if set in template
	if t.Cipher != nil && exit.Cipher == nil {
		exit.Cipher = t.Cipher
	}
	if t.Auth != nil && exit.Auth == nil {
		exit.Auth = t.Auth
	}

	// Apply weight
	if exit.Weight == 0 {
		exit.Weight = t.DefaultWeight
	}

	// Apply max connections
	if exit.MaxConnections == 0 {
		exit.MaxConnections = t.MaxConnections
	}

	// Apply autostart based on template rules
	countryCode := ""
	if exit.CountryCode != nil {
		countryCode = *exit.CountryCode
	}
	// Note: Region mapping would need to be done separately
	exit.Autostart = t.ShouldAutostart(countryCode, "", 0)

	exit.UpdatedAt = time.Now()
}
