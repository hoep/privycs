package presentation

import (
	"github.com/gofiber/fiber/v2"
	"github.com/hoep/privycs/internal/api-gateway/application"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/auth"
	fiberServer "github.com/hoep/privycs/internal/api-gateway/infrastructure/fiber"
)

// SetupRoutes configures all HTTP routes
// ULTRATHINK: Enterprise API routing with security middleware
func SetupRoutes(server *fiberServer.Server, app *application.Application, jwtManager *auth.JWTManager) {
	// Get the underlying Fiber app
	fiberApp := server.App()

	// Health check endpoint
	fiberApp.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(map[string]interface{}{
			"status":  "healthy",
			"service": "api-gateway",
			"version": "v0.2.4",
		})
	})

	// API v1 routes
	v1 := fiberApp.Group("/api/v1")

	// Authentication routes (no JWT required)
	authGroup := v1.Group("/auth")
	setupAuthRoutes(authGroup, app, jwtManager)

	// Token management routes (JWT required)
	tokens := v1.Group("/tokens")
	tokens.Use(jwtManager.Middleware())
	setupTokenRoutes(tokens, app, jwtManager)

	// Admin routes with additional security (JWT + admin role required)
	admin := v1.Group("/admin")
	admin.Use(jwtManager.Middleware())
	admin.Use(jwtManager.RequireRole("admin"))
	setupAdminRoutes(admin, app, jwtManager)
}

// setupAuthRoutes configures authentication endpoints
func setupAuthRoutes(router fiber.Router, app *application.Application, jwtManager *auth.JWTManager) {
	// ULTRATHINK: Authentication endpoints with enterprise security
	router.Post("/login", func(c *fiber.Ctx) error {
		return c.JSON(map[string]string{"message": "Login endpoint - implementation pending"})
	})

	router.Post("/logout", func(c *fiber.Ctx) error {
		return c.JSON(map[string]string{"message": "Logout endpoint - implementation pending"})
	})

	router.Post("/refresh", func(c *fiber.Ctx) error {
		return c.JSON(map[string]string{"message": "Token refresh endpoint - implementation pending"})
	})
}

// setupTokenRoutes configures token management endpoints
func setupTokenRoutes(router fiber.Router, app *application.Application, jwtManager *auth.JWTManager) {
	// ULTRATHINK: Token management with comprehensive security
	router.Post("/create", func(c *fiber.Ctx) error {
		return c.JSON(map[string]string{"message": "Token creation endpoint - implementation pending"})
	})

	router.Post("/validate", func(c *fiber.Ctx) error {
		return c.JSON(map[string]string{"message": "Token validation endpoint - implementation pending"})
	})

	router.Post("/revoke", func(c *fiber.Ctx) error {
		return c.JSON(map[string]string{"message": "Token revocation endpoint - implementation pending"})
	})
}

// setupAdminRoutes configures administrative endpoints
func setupAdminRoutes(router fiber.Router, app *application.Application, jwtManager *auth.JWTManager) {
	// ULTRATHINK: Admin endpoints with elevated security requirements
	router.Get("/metrics", func(c *fiber.Ctx) error {
		return c.JSON(map[string]string{"message": "Metrics endpoint - implementation pending"})
	})

	router.Get("/status", func(c *fiber.Ctx) error {
		return c.JSON(map[string]string{"message": "Status endpoint - implementation pending"})
	})
}
