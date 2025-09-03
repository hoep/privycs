package fiber

import (
	"context"
	"log"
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
	// ULTRATHINK: Security middleware first
	s.app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	// Request ID for tracing
	s.app.Use(requestid.New())

	// Structured logging middleware
	s.app.Use(logger.New(logger.Config{
		Format:     `{"time":"${time}","level":"info","method":"${method}","url":"${url}","status":${status},"latency":"${latency}","ip":"${ip}","user_agent":"${ua}","request_id":"${locals:requestid}"}` + "\n",
		TimeFormat: time.RFC3339,
		TimeZone:   "UTC",
	}))

	// Security headers (Helmet)
	s.app.Use(helmet.New(helmet.Config{
		XSSProtection:         "1; mode=block",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		HSTSMaxAge:            31536000,
		ContentSecurityPolicy: "default-src 'self'",
		ReferrerPolicy:        "strict-origin-when-cross-origin",
	}))

	// CORS configuration
	if s.config.CORSEnabled {
		s.app.Use(cors.New(cors.Config{
			AllowOrigins:     getAllowedOrigins(s.config.CORSOrigins),
			AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
			AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Request-ID",
			AllowCredentials: true,
			MaxAge:           300,
		}))
	}

	// Compression for bare metal performance
	if s.config.EnableCompression {
		s.app.Use(compress.New(compress.Config{
			Level: compress.LevelBestSpeed, // Optimized for bare metal
		}))
	}

	// Enterprise-grade rate limiting
	if rateLimitCfg.Enabled {
		s.app.Use(limiter.New(limiter.Config{
			Max:        int(rateLimitCfg.GlobalLimit),
			Expiration: rateLimitCfg.GlobalWindow,
			KeyGenerator: func(c *fiber.Ctx) string {
				// IP-based rate limiting for bare metal deployment
				return c.IP()
			},
			LimitReached: func(c *fiber.Ctx) error {
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"error":       "Rate limit exceeded",
					"message":     "Too many requests from this IP address",
					"retry_after": int(rateLimitCfg.GlobalWindow.Seconds()),
				})
			},
			SkipFailedRequests:     false,
			SkipSuccessfulRequests: false,
			Storage:                nil, // Use memory storage for bare metal
		}))
	}

	// Custom security headers
	if len(securityCfg.Headers) > 0 {
		s.app.Use(func(c *fiber.Ctx) error {
			for key, value := range securityCfg.Headers {
				c.Set(key, value)
			}
			return c.Next()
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
