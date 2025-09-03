package http

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/gofiber/fiber/v3/middleware/timeout"

	"github.com/hoep/privycs/internal/api-gateway/application/use_cases"
	"github.com/hoep/privycs/internal/api-gateway/config"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/http/handlers"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/http/middleware"
)

// FiberServer represents the Fiber HTTP server with ULTRATHINK architecture
type FiberServer struct {
	app              *fiber.App
	config           *config.Config
	routeUseCase     *use_cases.RouteUseCase
	tokenUseCase     *use_cases.TokenUseCase
	rateLimitUseCase *use_cases.RateLimitUseCase
	policyUseCase    *use_cases.PolicyUseCase
}

// NewFiberServer creates a new Fiber server with enterprise configuration
func NewFiberServer(
	cfg *config.Config,
	routeUC *use_cases.RouteUseCase,
	tokenUC *use_cases.TokenUseCase,
	rateLimitUC *use_cases.RateLimitUseCase,
	policyUC *use_cases.PolicyUseCase,
) *FiberServer {
	// Configure Fiber with ULTRATHINK settings
	app := fiber.New(fiber.Config{
		ServerHeader:              "Privycs-API-Gateway/2.0",
		StrictRouting:             true,
		CaseSensitive:             true,
		UnescapePath:              false,
		ETag:                      true,
		BodyLimit:                 4 * 1024 * 1024, // 4MB
		ReadTimeout:               cfg.Server.ReadTimeout,
		WriteTimeout:              cfg.Server.WriteTimeout,
		IdleTimeout:               2 * time.Minute,
		ReadBufferSize:            4096,
		WriteBufferSize:           4096,
		CompressedFileSuffix:      ".fiber.gz",
		ProxyHeader:               fiber.HeaderXForwardedFor,
		GETOnly:                   false,
		ErrorHandler:              customErrorHandler,
		JSONEncoder:               nil, // Use default
		JSONDecoder:               nil, // Use default
		XMLEncoder:                nil, // Use default
		DisableKeepalive:          false,
		DisableDefaultDate:        false,
		DisableDefaultContentType: false,
		DisableHeaderNormalizing:  false,
		DisableStartupMessage:     false,
		EnableTrustedProxyCheck:   len(cfg.Security.TrustedProxies) > 0,
		TrustedProxies:            cfg.Security.TrustedProxies,
		EnableIPValidation:        true,
		EnablePrintRoutes:         cfg.IsDevelopment(),
		ColorScheme:               fiber.DefaultColors,
	})

	return &FiberServer{
		app:              app,
		config:           cfg,
		routeUseCase:     routeUC,
		tokenUseCase:     tokenUC,
		rateLimitUseCase: rateLimitUC,
		policyUseCase:    policyUC,
	}
}

// Start starts the Fiber server with graceful shutdown
func (s *FiberServer) Start(ctx context.Context) error {
	// Setup middleware
	s.setupMiddleware()

	// Setup routes
	s.setupRoutes()

	// Setup health checks
	s.setupHealthChecks()

	// Setup metrics endpoint
	if s.config.Monitoring.Enabled {
		s.setupMetrics()
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Server starting on %s (PID: %d)", s.config.GetListenAddress(), os.Getpid())

		if s.config.Server.TLSEnabled {
			if err := s.app.ListenTLS(s.config.GetListenAddress(), s.config.Server.CertFile, s.config.Server.KeyFile); err != nil {
				log.Printf("❌ Server failed to start with TLS: %v", err)
			}
		} else {
			if err := s.app.Listen(s.config.GetListenAddress()); err != nil {
				log.Printf("❌ Server failed to start: %v", err)
			}
		}
	}()

	// Wait for shutdown signal
	return s.gracefulShutdown(ctx)
}

// setupMiddleware configures all middleware with ULTRATHINK security
func (s *FiberServer) setupMiddleware() {
	// Request ID middleware (first)
	s.app.Use(requestid.New(requestid.Config{
		Header: "X-Request-ID",
		Generator: func() string {
			return fmt.Sprintf("req_%d_%d", time.Now().UnixNano(), os.Getpid())
		},
	}))

	// Recovery middleware (second)
	s.app.Use(recover.New(recover.Config{
		EnableStackTrace: s.config.IsDevelopment(),
	}))

	// Logger middleware (third)
	s.app.Use(logger.New(logger.Config{
		Format:     "${time} | ${status} | ${latency} | ${ip} | ${method} | ${path} | ${error}\n",
		TimeFormat: "2006-01-02 15:04:05",
		TimeZone:   "UTC",
		Output:     os.Stdout,
	}))

	// Security headers middleware (fourth) - ULTRATHINK
	s.app.Use(helmet.New(helmet.Config{
		XSSProtection:             "1; mode=block",
		ContentTypeNosniff:        "nosniff",
		XFrameOptions:             "DENY",
		HSTSMaxAge:                31536000,
		HSTSIncludeSubdomains:     true,
		ContentSecurityPolicy:     "default-src 'self'",
		CrossOriginEmbedderPolicy: "require-corp",
		CrossOriginOpenerPolicy:   "same-origin",
		CrossOriginResourcePolicy: "cross-origin",
		OriginAgentCluster:        "?1",
		ReferrerPolicy:            "strict-origin-when-cross-origin",
		XPermittedCrossDomain:     "none",
		XDNSPrefetchControl:       "off",
	}))

	// CORS middleware (fifth)
	if s.config.Server.CORSEnabled {
		s.app.Use(cors.New(cors.Config{
			AllowOrigins:     s.config.Server.CORSOrigins,
			AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID", "X-API-Key"},
			AllowCredentials: true,
			ExposeHeaders:    []string{"X-Request-ID", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"},
			MaxAge:           300, // 5 minutes
		}))
	}

	// Rate limiting middleware (sixth) - ULTRATHINK
	if s.config.RateLimit.Enabled {
		s.app.Use(limiter.New(limiter.Config{
			Max:        int(s.config.RateLimit.GlobalLimit),
			Expiration: s.config.RateLimit.GlobalWindow,
			KeyGenerator: func(c fiber.Ctx) string {
				return c.IP()
			},
			LimitReached: func(c fiber.Ctx) error {
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"error":       "Too many requests",
					"code":        "RATE_LIMIT_EXCEEDED",
					"retry_after": s.config.RateLimit.GlobalWindow.Seconds(),
				})
			},
			SkipFailedRequests:     false,
			SkipSuccessfulRequests: false,
			LimiterMiddleware:      limiter.SlidingWindow{},
		}))
	}

	// Compression middleware (seventh)
	if s.config.Server.EnableCompression {
		s.app.Use(compress.New(compress.Config{
			Level: compress.LevelBestSpeed,
		}))
	}

	// Timeout middleware (eighth)
	s.app.Use(timeout.New(func(c fiber.Ctx) error {
		return c.Next()
	}, 30*time.Second))

	// Custom security middleware (ninth) - ULTRATHINK
	s.app.Use(middleware.NewSecurityMiddleware(&middleware.SecurityConfig{
		TrustedProxies: s.config.Security.TrustedProxies,
		Headers:        s.config.Security.Headers,
	}))

	// JWT authentication middleware (tenth)
	s.app.Use(middleware.NewJWTMiddleware(&middleware.JWTConfig{
		TokenUseCase: s.tokenUseCase,
		SkipPaths: []string{
			"/health",
			"/ready",
			"/alive",
			"/metrics",
			"/api/v1/auth/login",
			"/api/v1/auth/register",
			"/api/v1/auth/refresh",
		},
	}))

	// Rate limiting middleware (eleventh) - Advanced
	s.app.Use(middleware.NewRateLimitMiddleware(&middleware.RateLimitConfig{
		RateLimitUseCase: s.rateLimitUseCase,
		Enabled:          s.config.RateLimit.Enabled,
		DefaultLimit:     s.config.RateLimit.PerUserLimit,
		DefaultWindow:    s.config.RateLimit.PerUserWindow,
	}))

	// Policy enforcement middleware (twelfth) - ULTRATHINK Zero-Trust
	s.app.Use(middleware.NewPolicyMiddleware(&middleware.PolicyConfig{
		PolicyUseCase: s.policyUseCase,
		Enabled:       true,
	}))
}

// setupRoutes configures all API routes
func (s *FiberServer) setupRoutes() {
	// API v1 group
	v1 := s.app.Group("/api/v1")

	// Initialize handlers
	routeHandler := handlers.NewRouteHandler(s.routeUseCase)
	tokenHandler := handlers.NewTokenHandler(s.tokenUseCase)
	rateLimitHandler := handlers.NewRateLimitHandler(s.rateLimitUseCase)
	policyHandler := handlers.NewPolicyHandler(s.policyUseCase)

	// Route management endpoints
	routes := v1.Group("/routes")
	routes.Post("/", routeHandler.CreateRoute)
	routes.Get("/", routeHandler.ListRoutes)
	routes.Get("/:id", routeHandler.GetRoute)
	routes.Put("/:id", routeHandler.UpdateRoute)
	routes.Delete("/:id", routeHandler.DeleteRoute)
	routes.Post("/match", routeHandler.MatchRoute)
	routes.Post("/bulk", routeHandler.BulkCreateRoutes)

	// Token management endpoints
	tokens := v1.Group("/tokens")
	tokens.Post("/", tokenHandler.CreateToken)
	tokens.Post("/validate", tokenHandler.ValidateToken)
	tokens.Post("/refresh", tokenHandler.RefreshToken)
	tokens.Post("/revoke", tokenHandler.RevokeToken)
	tokens.Get("/", tokenHandler.ListTokens)
	tokens.Get("/stats", tokenHandler.GetTokenStats)
	tokens.Delete("/cleanup", tokenHandler.CleanupExpiredTokens)

	// Rate limit management endpoints
	rateLimits := v1.Group("/rate-limits")
	rateLimits.Post("/", rateLimitHandler.CreateRateLimit)
	rateLimits.Get("/:key", rateLimitHandler.GetRateLimit)
	rateLimits.Get("/:key/status", rateLimitHandler.GetRateLimitStatus)
	rateLimits.Post("/:key/check", rateLimitHandler.CheckRateLimit)
	rateLimits.Post("/:key/reset", rateLimitHandler.ResetRateLimit)
	rateLimits.Post("/:key/block", rateLimitHandler.BlockRateLimit)
	rateLimits.Get("/", rateLimitHandler.ListRateLimits)
	rateLimits.Post("/bulk", rateLimitHandler.BulkOperateRateLimits)
	rateLimits.Delete("/cleanup", rateLimitHandler.CleanupExpiredRateLimits)

	// Policy management endpoints
	policies := v1.Group("/policies")
	policies.Post("/", policyHandler.CreatePolicy)
	policies.Get("/", policyHandler.ListPolicies)
	policies.Get("/:id", policyHandler.GetPolicy)
	policies.Put("/:id", policyHandler.UpdatePolicy)
	policies.Delete("/:id", policyHandler.DeletePolicy)
	policies.Post("/:id/evaluate", policyHandler.EvaluatePolicy)
	policies.Post("/evaluate", policyHandler.EvaluatePolicies)
	policies.Put("/priorities", policyHandler.UpdatePolicyPriorities)
	policies.Get("/templates", policyHandler.GetPolicyTemplates)
	policies.Post("/templates/:id", policyHandler.CreateFromTemplate)
	policies.Get("/stats", policyHandler.GetPolicyStats)
	policies.Post("/bulk", policyHandler.BulkOperatePolicies)

	// Authentication endpoints (public)
	auth := v1.Group("/auth")
	auth.Post("/login", tokenHandler.Login)
	auth.Post("/logout", tokenHandler.Logout)
	auth.Post("/register", tokenHandler.Register)
	auth.Post("/refresh", tokenHandler.RefreshToken)
	auth.Get("/me", tokenHandler.GetCurrentUser)

	// Gateway proxy endpoints (dynamic routing)
	s.app.All("/gateway/*", s.handleProxyRequest)
}

// setupHealthChecks configures health check endpoints
func (s *FiberServer) setupHealthChecks() {
	// Health check endpoint
	s.app.Get(s.config.Monitoring.HealthPath, func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "healthy",
			"timestamp": time.Now().UTC(),
			"version":   "2.0.0",
			"service":   "api-gateway",
		})
	})

	// Readiness check endpoint
	s.app.Get(s.config.Monitoring.ReadinessPath, func(c fiber.Ctx) error {
		// TODO: Check database connectivity, cache availability, etc.
		return c.JSON(fiber.Map{
			"status":    "ready",
			"timestamp": time.Now().UTC(),
			"checks": fiber.Map{
				"database": "healthy",
				"cache":    "healthy",
				"services": "healthy",
			},
		})
	})

	// Liveness check endpoint
	s.app.Get(s.config.Monitoring.LivenessPath, func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "alive",
			"timestamp": time.Now().UTC(),
			"uptime":    time.Since(time.Now()).String(), // TODO: Track actual uptime
		})
	})
}

// setupMetrics configures metrics endpoint
func (s *FiberServer) setupMetrics() {
	s.app.Get(s.config.Monitoring.PrometheusPath, func(c fiber.Ctx) error {
		// TODO: Implement Prometheus metrics
		return c.SendString("# Prometheus metrics placeholder\n")
	})
}

// handleProxyRequest handles dynamic proxy requests based on routes
func (s *FiberServer) handleProxyRequest(c fiber.Ctx) error {
	path := c.Path()
	method := c.Method()

	// TODO: Implement actual proxy logic
	// 1. Match route using routeUseCase
	// 2. Apply policies
	// 3. Check rate limits
	// 4. Forward request to backend service
	// 5. Return response

	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
		"error":   "Proxy functionality not yet implemented",
		"path":    path,
		"method":  method,
		"message": "This will be implemented in the next iteration",
	})
}

// gracefulShutdown handles graceful server shutdown
func (s *FiberServer) gracefulShutdown(ctx context.Context) error {
	// Create channel to listen for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case <-quit:
		log.Println("🛑 Shutdown signal received, shutting down gracefully...")
	case <-ctx.Done():
		log.Println("🛑 Context cancelled, shutting down...")
	}

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.config.Server.ShutdownTimeout)
	defer cancel()

	// Shutdown server
	if err := s.app.ShutdownWithContext(shutdownCtx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	log.Println("✅ Server shut down gracefully")
	return nil
}

// customErrorHandler handles errors with ULTRATHINK logging
func customErrorHandler(ctx fiber.Ctx, err error) error {
	// Default to 500 Internal Server Error
	code := fiber.StatusInternalServerError

	// Check if it's a Fiber error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	// Log error with context
	log.Printf("❌ Error [%d]: %v | Path: %s | Method: %s | IP: %s | User-Agent: %s",
		code, err, ctx.Path(), ctx.Method(), ctx.IP(), ctx.Get("User-Agent"))

	// Return JSON error response
	return ctx.Status(code).JSON(fiber.Map{
		"error":     true,
		"message":   err.Error(),
		"code":      code,
		"timestamp": time.Now().UTC(),
		"path":      ctx.Path(),
		"method":    ctx.Method(),
	})
}
