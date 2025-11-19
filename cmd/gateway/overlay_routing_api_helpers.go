package main

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/application/use_cases"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// RoutingInterfaceResponse represents a routing interface in API response
type RoutingInterfaceResponse struct {
	ID            string   `json:"id"`
	ProviderName  string   `json:"provider_name"`
	CountryCode   *string  `json:"country_code,omitempty"`
	City          *string  `json:"city,omitempty"`
	InterfaceName string   `json:"interface_name"`
	PeerEndpoint  string   `json:"peer_endpoint"`
	HealthStatus  string   `json:"health_status"`
	LatencyMs     *int     `json:"latency_ms,omitempty"`
	ClientAddress string   `json:"client_address"`
	ClientDNS     []string `json:"client_dns"`
}

// GeoRuleResponse represents a geo-rule in API response
type GeoRuleResponse struct {
	ID                 int    `json:"id"`
	CountryCode        string `json:"country_code"`
	RoutingInterfaceID string `json:"routing_interface_id"`
	Priority           int    `json:"priority"`
	Enabled            bool   `json:"enabled"`
}

// buildRoutingInterfacesResponse builds response for routing interfaces list
func buildRoutingInterfacesResponse(
	providers []*entities.OverlayProvider,
) map[string]interface{} {
	interfaces := make([]RoutingInterfaceResponse, len(providers))

	for i, p := range providers {
		interfaces[i] = RoutingInterfaceResponse{
			ID:            p.ID.String(),
			ProviderName:  p.ProviderName,
			CountryCode:   p.CountryCode,
			City:          p.City,
			InterfaceName: p.InterfaceName,
			PeerEndpoint:  p.PeerEndpoint,
			HealthStatus:  string(p.HealthStatus),
			LatencyMs:     p.LatencyMs,
			ClientAddress: p.ClientAddress,
			ClientDNS:     p.ClientDNS,
		}
	}

	return map[string]interface{}{
		"routing_interfaces": interfaces,
		"total":              len(interfaces),
	}
}

// buildGeoRulesResponse builds response for geo-rules list
func buildGeoRulesResponse(
	rules []*entities.PeerRoutingRule,
) map[string]interface{} {
	geoRules := make([]GeoRuleResponse, 0)

	for _, r := range rules {
		if r.PeerCountryCode != nil {
			geoRules = append(geoRules, GeoRuleResponse{
				ID:                 r.ID,
				CountryCode:        *r.PeerCountryCode,
				RoutingInterfaceID: r.RoutingInterfaceID.String(),
				Priority:           r.Priority,
				Enabled:            r.Enabled,
			})
		}
	}

	return map[string]interface{}{
		"geo_rules": geoRules,
		"total":     len(geoRules),
	}
}

// parseProviderIDs parses provider ID strings to UUIDs
func parseProviderIDs(idStrings []string) ([]uuid.UUID, error) {
	if len(idStrings) == 0 {
		return nil, fmt.Errorf("at least one routing interface required")
	}

	ids := make([]uuid.UUID, len(idStrings))
	for i, idStr := range idStrings {
		id, err := uuid.Parse(idStr)
		if err != nil {
			return nil, fmt.Errorf("invalid provider ID: %s", idStr)
		}
		ids[i] = id
	}

	return ids, nil
}

// parseGeoRules parses geo-rule inputs to use case format
func parseGeoRules(inputs []GeoRuleInput) ([]use_cases.GeoRule, error) {
	if len(inputs) == 0 {
		return nil, fmt.Errorf("at least one geo-rule required")
	}

	rules := make([]use_cases.GeoRule, len(inputs))
	for i, input := range inputs {
		if input.CountryCode == "" {
			return nil, fmt.Errorf("country code required for rule %d", i+1)
		}
		if len(input.CountryCode) != 2 {
			return nil, fmt.Errorf("country code must be 2 letters: %s", input.CountryCode)
		}

		routingInterfaceID, err := uuid.Parse(input.RoutingInterfaceID)
		if err != nil {
			return nil, fmt.Errorf("invalid routing interface ID: %s", input.RoutingInterfaceID)
		}

		rules[i] = use_cases.GeoRule{
			CountryCode:        input.CountryCode,
			RoutingInterfaceID: routingInterfaceID,
			Priority:           input.Priority,
		}
	}

	return rules, nil
}
