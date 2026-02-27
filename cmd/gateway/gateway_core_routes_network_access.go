package main

import (
	"log"

	"github.com/gorilla/mux"
)

// registerNetworkAccessRoutes registers data plane access control API endpoints
func (g *Gateway) registerNetworkAccessRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	log.Println("[INFO] Registering Network Access Control API routes...")

	// Create network access API handler with repositories
	networkAccessHandler := NewNetworkAccessAPIHandler(
		g.networkAccessRepo,
		g.userGroupsRepo,
		g.vpnPeersRepo,
	)
	networkAccessHandler.SetGateway(g)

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

	// Manual sync trigger for network access policies
	router.HandleFunc("/api/v1/network-access/sync",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.TriggerSyncAll))))).Methods("POST", "OPTIONS")

	// List all networks (VPN networks/peers)
	router.HandleFunc("/api/v1/networks",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ListNetworks))))).Methods("GET", "OPTIONS")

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

	// Firewall routes (per-user sync, rules, test, status, clear) registered via RegisterFirewallRoutes
	// Only register routes here that are not in RegisterFirewallRoutes to avoid conflicts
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

	// Network Groups Management endpoints
	router.HandleFunc("/api/v1/network-groups",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.CreateNetworkGroup))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ListNetworkGroups))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.GetNetworkGroup))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.UpdateNetworkGroup))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.DeleteNetworkGroup))))).Methods("DELETE", "OPTIONS")

	// Network group members routes
	router.HandleFunc("/api/v1/network-groups/{group_id}/members",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.AddNetworkToGroup))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups/{group_id}/members",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.GetNetworkGroupMembers))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups/{group_id}/members/{network_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.RemoveNetworkFromGroup))))).Methods("DELETE", "OPTIONS")

	// VPN Peers routes
	router.HandleFunc("/api/v1/vpn/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.CreateVPNPeer))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/peers/{peer_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.GetVPNPeer))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/peers/{peer_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.UpdateVPNPeer))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/peers/{peer_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.DeleteVPNPeer))))).Methods("DELETE", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/users/{user_id}/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ListUserVPNPeers))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/interfaces/{interface_id}/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ListInterfaceVPNPeers))))).Methods("GET", "OPTIONS")

	// Unified Access Control Matrix endpoints
	router.HandleFunc("/api/v1/access-control",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.GrantAccessFromMatrix))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/access-control",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ListAllAccessFromMatrix))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/access-control/{grant_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.RevokeAccessFromMatrix))))).Methods("DELETE", "OPTIONS")

	router.HandleFunc("/api/v1/access-control/resolve/{user_id}/{network_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.ResolveUserAccess))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/access-control/check/{user_id}/{network_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(networkAccessHandler.CheckUserAccess))))).Methods("GET", "OPTIONS")

	log.Println("[INFO] Network Access Control API routes registered successfully (including Network Groups and Access Control Matrix)")
}
