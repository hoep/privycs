package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

// RegisterDomainRoutingRoutes registers all domain routing API routes
func (g *Gateway) RegisterDomainRoutingRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	authChain := createAuthChain(authMiddleware)

	// Presets (non-parameterized, register first)
	router.HandleFunc("/api/v1/domain-routing/presets",
		authChain(g.HandleListDomainRoutingPresets)).Methods(http.MethodGet, http.MethodOptions)

	// ================================================================
	// Service Template endpoints
	// ================================================================
	router.HandleFunc("/api/v1/domain-routing/templates",
		authChain(g.HandleListDomainServiceTemplates)).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/templates",
		authChain(g.HandleCreateDomainServiceTemplate)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/templates/{id}",
		authChain(g.HandleGetDomainServiceTemplate)).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/templates/{id}",
		authChain(g.HandleUpdateDomainServiceTemplate)).Methods(http.MethodPut, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/templates/{id}",
		authChain(g.HandleDeleteDomainServiceTemplate)).Methods(http.MethodDelete, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/templates/{id}/domains",
		authChain(g.HandleAddDomainServiceTemplateDomain)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/template-domains/{id}",
		authChain(g.HandleRemoveDomainServiceTemplateDomain)).Methods(http.MethodDelete, http.MethodOptions)

	// ================================================================
	// All-groups endpoint (cross-agent, must be registered before /groups/{id})
	// ================================================================
	router.HandleFunc("/api/v1/domain-routing/groups",
		authChain(g.HandleListAllDomainRoutingGroups)).Methods(http.MethodGet, http.MethodOptions)

	// ================================================================
	// Agent-scoped group endpoints
	// ================================================================
	router.HandleFunc("/api/v1/domain-routing/agents/{agentId}/groups",
		authChain(g.HandleListDomainRoutingGroups)).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/agents/{agentId}/groups",
		authChain(g.HandleCreateDomainRoutingGroup)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/agents/{agentId}/from-preset",
		authChain(g.HandleCreateDomainRoutingFromPreset)).Methods(http.MethodPost, http.MethodOptions)

	// Group endpoints
	router.HandleFunc("/api/v1/domain-routing/groups/{id}",
		authChain(g.HandleGetDomainRoutingGroup)).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/groups/{id}",
		authChain(g.HandleUpdateDomainRoutingGroup)).Methods(http.MethodPut, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/groups/{id}",
		authChain(g.HandleDeleteDomainRoutingGroup)).Methods(http.MethodDelete, http.MethodOptions)

	// Group actions
	router.HandleFunc("/api/v1/domain-routing/groups/{id}/rules",
		authChain(g.HandleAddDomainRoutingRule)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/groups/{id}/sync",
		authChain(g.HandleForceSyncDomainRouting)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/groups/{id}/test",
		authChain(g.HandleTestDomainRoutingGroup)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/domain-routing/groups/{id}/copy-to-agent",
		authChain(g.HandleCopyDomainRoutingGroupToAgent)).Methods(http.MethodPost, http.MethodOptions)

	// Manual learned-IP sync trigger for a single synced target group.
	router.HandleFunc("/api/v1/domain-routing/groups/{id}/sync-learned",
		authChain(g.HandleSyncLearnedDomainRouting)).Methods(http.MethodPost, http.MethodOptions)

	// DNS stack deployment to an agent (dnsmasq/ipset/ip-rule + optional CoreDNS).
	router.HandleFunc("/api/v1/agents/{agentId}/dns/deploy-stack",
		authChain(g.HandleDeployDNSStack)).Methods(http.MethodPost, http.MethodOptions)

	// Rule endpoints
	router.HandleFunc("/api/v1/domain-routing/rules/{id}",
		authChain(g.HandleRemoveDomainRoutingRule)).Methods(http.MethodDelete, http.MethodOptions)
}
