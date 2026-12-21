package main

import (
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// registerNetworkAccessRoutes registers data plane access control API endpoints
func (g *Gateway) registerNetworkAccessRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	logger.Info("[INFO] Registering Network Access Control API routes...")

	// Create network access API handler with repositories
	networkAccessHandler := NewNetworkAccessAPIHandler(
		g.networkAccessRepo,
		g.userGroupsRepo,
		g.vpnPeersRepo,
	)
	networkAccessHandler.SetGateway(g)

	// Create firewall API handler
	firewallHandler := NewFirewallAPIHandler(g.firewallService, g.firewallCacheRepo)
	firewallHandler.syncAgents = g.syncNetworkAccessToAllAgents

	// User network access routes
	router.HandleFunc("/api/v1/users/{user_id}/network-access",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.GrantUserNetworkAccess))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/users/{user_id}/network-access",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ListUserNetworkAccess))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/users/{user_id}/network-access/{network_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.RevokeUserNetworkAccess))))).Methods("DELETE", "OPTIONS")

	// List all network access grants
	router.HandleFunc("/api/v1/network-access",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ListAllNetworkAccess))))).Methods("GET", "OPTIONS")

	// Manual sync trigger for network access policies
	router.HandleFunc("/api/v1/network-access/sync",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.TriggerSyncAll))))).Methods("POST", "OPTIONS")

	// List all networks (VPN networks/peers)
	router.HandleFunc("/api/v1/networks",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ListNetworks))))).Methods("GET", "OPTIONS")

	// User Groups CRUD endpoints
	router.HandleFunc("/api/v1/user-groups",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.CreateUserGroup))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ListUserGroups))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.GetUserGroup))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.UpdateUserGroup))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.DeleteUserGroup))))).Methods("DELETE", "OPTIONS")

	// Group members routes
	router.HandleFunc("/api/v1/user-groups/{group_id}/members",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.AddGroupMember))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}/members",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ListGroupMembers))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}/members/{user_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.RemoveGroupMember))))).Methods("DELETE", "OPTIONS")

	// Group network access routes
	router.HandleFunc("/api/v1/user-groups/{group_id}/network-access",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.GrantGroupNetworkAccess))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}/network-access",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ListGroupNetworkAccess))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user-groups/{group_id}/network-access/{network_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.RevokeGroupNetworkAccess))))).Methods("DELETE", "OPTIONS")

	// Firewall routes (per-user sync, rules, test, status, clear) registered via RegisterFirewallRoutes
	// Only register routes here that are not in RegisterFirewallRoutes to avoid conflicts
	router.HandleFunc("/api/v1/firewall/rules",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(firewallHandler.GetAllFirewallRules))))).Methods("GET", "OPTIONS")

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
					authMiddleware.RequireAdmin(networkAccessHandler.CreateNetworkGroup))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ListNetworkGroups))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.GetNetworkGroup))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.UpdateNetworkGroup))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups/{group_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.DeleteNetworkGroup))))).Methods("DELETE", "OPTIONS")

	// Network group members routes
	router.HandleFunc("/api/v1/network-groups/{group_id}/members",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.AddNetworkToGroup))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups/{group_id}/members",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.GetNetworkGroupMembers))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/network-groups/{group_id}/members/{network_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.RemoveNetworkFromGroup))))).Methods("DELETE", "OPTIONS")

	// VPN Peers routes
	router.HandleFunc("/api/v1/vpn/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.CreateVPNPeer))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/peers/{peer_id:[0-9a-fA-F-]{8,}}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.GetVPNPeer))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/peers/{peer_id:[0-9a-fA-F-]{8,}}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.UpdateVPNPeer))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/peers/{peer_id:[0-9a-fA-F-]{8,}}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.DeleteVPNPeer))))).Methods("DELETE", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/users/{user_id}/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ListUserVPNPeers))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/interfaces/{interface_id}/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ListInterfaceVPNPeers))))).Methods("GET", "OPTIONS")

	// Unified Access Control Matrix endpoints
	router.HandleFunc("/api/v1/access-control",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.GrantAccessFromMatrix))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/access-control",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ListAllAccessFromMatrix))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/access-control/{grant_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.RevokeAccessFromMatrix))))).Methods("DELETE", "OPTIONS")

	router.HandleFunc("/api/v1/access-control/resolve/{user_id}/{network_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.ResolveUserAccess))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/access-control/check/{user_id}/{network_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(networkAccessHandler.CheckUserAccess))))).Methods("GET", "OPTIONS")

	logger.Info("[INFO] Network Access Control API routes registered successfully (including Network Groups and Access Control Matrix)")
}
