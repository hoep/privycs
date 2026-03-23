package main

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// registerRoutingAPIRoutes registers routing architecture API routes
func (g *Gateway) registerRoutingAPIRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Initialize RoutingRepository with connection pool
	routingRepo := &RoutingRepository{
		connectionPool: g.connectionPool,
	}

	// Register all routing API routes with authentication middleware
	// Wrap authMiddleware.RequireAdmin method as required function signature
	authFunc := func(h http.HandlerFunc) http.HandlerFunc {
		return authMiddleware.RequireAdmin(h)
	}

	RegisterRoutingAPIRoutes(router, routingRepo, g, authFunc)

	logger.Info("Routing Architecture API initialized with %d endpoints", 21)
}
