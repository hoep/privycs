package fiber

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"github.com/hoep/privycs/internal/api-gateway/config"
)

// OpenAPI specification will be read from filesystem instead of embedding

// Server represents the Fiber HTTP server
// ULTRATHINK: Enterprise-grade HTTP server with security middleware
type Server struct {
	app    *fiber.App
	config *config.ServerConfig
}

// NewServer creates a new Fiber server instance with ULTRATHINK security
func NewServer(cfg *config.ServerConfig) *Server {
	// ULTRATHINK: Configure Fiber with enterprise security settings
	app := fiber.New(fiber.Config{
		ServerHeader:          "Privycs-API-Gateway",
		AppName:               "Privycs API Gateway v2.0",
		DisableStartupMessage: true,
		// Performance optimizations for bare metal deployment
		Prefork:                 false,
		CaseSensitive:           true,
		StrictRouting:           true,
		EnableTrustedProxyCheck: true,
		// Security configurations
		DisableHeaderNormalizing: false,
		DisableKeepalive:         false,
		ReadTimeout:              cfg.ReadTimeout,
		WriteTimeout:             cfg.WriteTimeout,
		IdleTimeout:              30 * time.Second,
		ReadBufferSize:           4096,
		WriteBufferSize:          4096,
		CompressedFileSuffix:     ".gz",
		ProxyHeader:              "X-Forwarded-For",
		// Custom error handler
		ErrorHandler: customErrorHandler,
	})

	return &Server{
		app:    app,
		config: cfg,
	}
}

// SetupMiddleware configures all enterprise middleware for bare metal deployment
func (s *Server) SetupMiddleware(rateLimitCfg *config.RateLimitConfig, securityCfg *config.SecurityConfig) {
	s.setupCoreMiddleware()
	s.setupSecurityMiddleware(securityCfg)
	s.setupOptionalMiddleware(rateLimitCfg, securityCfg)
	s.setupOpenAPIMiddleware()
}

// setupCoreMiddleware configures essential middleware
func (s *Server) setupCoreMiddleware() {
	s.app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))
	s.app.Use(requestid.New())
	s.setupLoggingMiddleware()
}

// setupSecurityMiddleware configures security-related middleware
func (s *Server) setupSecurityMiddleware(securityCfg *config.SecurityConfig) {
	s.app.Use(helmet.New(helmet.Config{
		XSSProtection:         "1; mode=block",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		HSTSMaxAge:            31536000,
		ContentSecurityPolicy: "default-src 'self'",
		ReferrerPolicy:        "strict-origin-when-cross-origin",
	}))

	s.setupCustomSecurityHeaders(securityCfg)
}

// setupOptionalMiddleware configures conditional middleware
func (s *Server) setupOptionalMiddleware(rateLimitCfg *config.RateLimitConfig, securityCfg *config.SecurityConfig) {
	s.setupCORSMiddleware()
	s.setupCompressionMiddleware()
	s.setupRateLimitingMiddleware(rateLimitCfg)
}

// setupLoggingMiddleware configures structured logging
func (s *Server) setupLoggingMiddleware() {
	s.app.Use(logger.New(logger.Config{
		Format:     `{"time":"${time}","level":"info","method":"${method}","url":"${url}","status":${status},"latency":"${latency}","ip":"${ip}","user_agent":"${ua}","request_id":"${locals:requestid}"}` + "\n",
		TimeFormat: time.RFC3339,
		TimeZone:   "UTC",
	}))
}

// setupCORSMiddleware configures CORS if enabled
func (s *Server) setupCORSMiddleware() {
	if !s.config.CORSEnabled {
		return
	}

	s.app.Use(cors.New(cors.Config{
		AllowOrigins:     getAllowedOrigins(s.config.CORSOrigins),
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Request-ID",
		AllowCredentials: true,
		MaxAge:           300,
	}))
}

// setupCompressionMiddleware configures compression if enabled
func (s *Server) setupCompressionMiddleware() {
	if !s.config.EnableCompression {
		return
	}

	s.app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))
}

// setupRateLimitingMiddleware configures rate limiting if enabled
func (s *Server) setupRateLimitingMiddleware(rateLimitCfg *config.RateLimitConfig) {
	if !rateLimitCfg.Enabled {
		return
	}

	s.app.Use(limiter.New(limiter.Config{
		Max:        int(rateLimitCfg.GlobalLimit),
		Expiration: rateLimitCfg.GlobalWindow,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached:           createRateLimitHandler(rateLimitCfg),
		SkipFailedRequests:     false,
		SkipSuccessfulRequests: false,
		Storage:                nil,
	}))
}

// setupCustomSecurityHeaders applies custom security headers
func (s *Server) setupCustomSecurityHeaders(securityCfg *config.SecurityConfig) {
	if len(securityCfg.HTTPSecurity.Headers) == 0 {
		return
	}

	s.app.Use(func(c *fiber.Ctx) error {
		for key, value := range securityCfg.HTTPSecurity.Headers {
			c.Set(key, value)
		}
		return c.Next()
	})
}

// setupOpenAPIMiddleware configures OpenAPI documentation endpoints
func (s *Server) setupOpenAPIMiddleware() {
	s.setupOpenAPISpecEndpoint()
	s.setupDocsIndexEndpoint()
	s.setupHealthCheckEndpoint()
}

// setupOpenAPISpecEndpoint serves OpenAPI specification YAML
func (s *Server) setupOpenAPISpecEndpoint() {
	s.app.Get("/api/docs/openapi.yaml", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "application/yaml")
		c.Set("Cache-Control", "public, max-age=3600")

		wd, err := os.Getwd()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Failed to determine working directory",
				"message": "API documentation temporarily unavailable",
			})
		}

		specPath := filepath.Join(wd, "api", "openapi", "privycs-api-gateway.yaml")
		data, err := os.ReadFile(specPath)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Failed to load OpenAPI specification",
				"message": "API documentation temporarily unavailable",
			})
		}

		return c.Send(data)
	})
}

// setupDocsIndexEndpoint serves API documentation index
func (s *Server) setupDocsIndexEndpoint() {
	s.app.Get("/api/docs", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":        "Privycs API Gateway Documentation",
			"version":     "v2.0.1",
			"description": "Enterprise-grade API Gateway with bare metal optimizations",
			"openapi": fiber.Map{
				"version": "3.1.0",
				"url":     "/api/docs/openapi.yaml",
			},
			"endpoints": fiber.Map{
				"specification": "/api/docs/openapi.yaml",
				"health":        "/api/v1/health",
				"auth":          "/api/v1/auth/login",
				"admin":         "/api/v1/admin/*",
			},
		})
	})
}

// setupHealthCheckEndpoint serves health check endpoint
func (s *Server) setupHealthCheckEndpoint() {
	s.app.Get("/api/v1/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "healthy",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"service":   "api-gateway",
			"version":   "v2.0.1",
			"uptime":    "operational",
		})
	})
}

// createRateLimitHandler creates rate limit error handler
func createRateLimitHandler(rateLimitCfg *config.RateLimitConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
			"error":       "Rate limit exceeded",
			"message":     "Too many requests from this IP address",
			"retry_after": int(rateLimitCfg.GlobalWindow.Seconds()),
		})
	}
}

// Listen starts the server with TLS support
func (s *Server) Listen(addr string) error {
	if s.config.TLSEnabled {
		log.Printf("Starting HTTPS server on %s", addr)
		return s.app.ListenTLS(addr, s.config.CertFile, s.config.KeyFile)
	}
	log.Printf("Starting HTTP server on %s", addr)
	return s.app.Listen(addr)
}

// ShutdownWithContext gracefully shuts down the server
func (s *Server) ShutdownWithContext(ctx context.Context) error {
	return s.app.ShutdownWithTimeout(30 * time.Second)
}

// App returns the underlying Fiber app for route setup
func (s *Server) App() *fiber.App {
	return s.app
}

// customErrorHandler handles errors with structured logging
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	// Check if it's a Fiber error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	// Log error for monitoring
	log.Printf(`{"level":"error","method":"%s","url":"%s","status":%d,"error":"%s","request_id":"%s","ip":"%s"}`,
		c.Method(), c.OriginalURL(), code, err.Error(),
		c.Locals("requestid"), c.IP())

	// Return structured error response
	return c.Status(code).JSON(fiber.Map{
		"error":      message,
		"status":     code,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"request_id": c.Locals("requestid"),
		"path":       c.Path(),
	})
}

// getAllowedOrigins processes CORS origins for security
func getAllowedOrigins(origins []string) string {
	if len(origins) == 0 {
		return "*" // Default fallback
	}

	// Join origins with comma for Fiber CORS middleware
	result := ""
	for i, origin := range origins {
		if i > 0 {
			result += ","
		}
		result += origin
	}
	return result
}
