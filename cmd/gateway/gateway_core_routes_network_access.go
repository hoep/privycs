package main

import (
	"github.com/gorilla/mux"
)

// registerNetworkAccessRoutes registers data plane access control API endpoints
func (g *Gateway) registerNetworkAccessRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Create network access API handler with repositories
	networkAccessHandler := NewNetworkAccessAPIHandler(
		g.networkAccessRepo,
		g.userGroupsRepo,
		g.vpnPeersRepo,
	)

	// Create firewall API handler
	firewallHandler := NewFirewallAPIHandler(g.firewallService, g.firewallCacheRepo)

	// User network access routes
	router.HandleFunc("/api/v1/users/{user_id}/network-access",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.GrantUserNetworkAccess))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/users/{user_id}/network-access",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ListUserNetworkAccess))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/users/{user_id}/network-access/{network_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.RevokeUserNetworkAccess))))).Methods("DELETE", "OPTIONS")

	// List all network access grants
	router.HandleFunc("/api/v1/network-access",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ListAllNetworkAccess))))).Methods("GET", "OPTIONS")

	// User Groups CRUD endpoints
	router.HandleFunc("/api/v1/user-groups",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.CreateUserGroup))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ListUserGroups))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.GetUserGroup))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.UpdateUserGroup))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.DeleteUserGroup))))).Methods("DELETE", "OPTIONS")

	// Group members routes
	router.HandleFunc("/api/v1/user-groups/{group_id}/members",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.AddGroupMember))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}/members",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ListGroupMembers))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}/members/{user_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.RemoveGroupMember))))).Methods("DELETE", "OPTIONS")

	// Group network access routes
	router.HandleFunc("/api/v1/user-groups/{group_id}/network-access",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.GrantGroupNetworkAccess))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}/network-access",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ListGroupNetworkAccess))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}/network-access/{network_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.RevokeGroupNetworkAccess))))).Methods("DELETE", "OPTIONS")

	// Firewall rules endpoints
	router.HandleFunc("/api/v1/firewall/rules",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(firewallHandler.GetAllFirewallRules))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/firewall/sync-all",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(firewallHandler.SyncAllFirewalls))))).Methods("POST", "OPTIONS")
}
