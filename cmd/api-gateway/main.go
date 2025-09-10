package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application"
	"github.com/hoep/privycs/internal/api-gateway/config"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/auth"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/fiber"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/monitoring"
	"github.com/hoep/privycs/internal/api-gateway/presentation"
)

// Version information (set during build)
var (
	Version   = "v0.2.0"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	log.Printf("Starting Privycs API Gateway %s", Version)

	if err := runServer(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// runServer initializes and runs the API Gateway server
func runServer() error {
	cfg, err := initializeConfig()
	if err != nil {
		return err
	}

	services, err := initializeServices(cfg)
	if err != nil {
		return err
	}
	defer services.Cleanup()

	return startAndWaitForShutdown(services, cfg.Server.ListenAddress)
}

// initializeConfig loads and validates configuration
func initializeConfig() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	if err := validateSecurityConfig(cfg); err != nil {
		return nil, fmt.Errorf("security validation failed: %w", err)
	}

	return cfg, nil
}

// Services holds initialized service components
type Services struct {
	App        *application.Application
	JWTManager *auth.JWTManager
	Server     *fiber.Server
	cancel     context.CancelFunc
}

// Cleanup performs graceful cleanup of all services
func (s *Services) Cleanup() {
	if s.App != nil {
		s.App.Shutdown()
	}
	if s.cancel != nil {
		s.cancel()
	}
}

// initializeServices creates and initializes all service components
func initializeServices(cfg *config.Config) (*Services, error) {
	monitoring.Initialize(&cfg.Monitoring)

	ctx, cancel := context.WithCancel(context.Background())

	app, err := application.NewApplication(ctx, cfg)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to initialize application: %w", err)
	}

	jwtManager, err := auth.NewJWTManager(&cfg.Security)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to initialize JWT manager: %w", err)
	}

	server := setupServer(cfg, app, jwtManager)

	return &Services{
		App:        app,
		JWTManager: jwtManager,
		Server:     server,
		cancel:     cancel,
	}, nil
}

// setupServer configures the Fiber server with middleware and routes
func setupServer(cfg *config.Config, app *application.Application, jwtManager *auth.JWTManager) *fiber.Server {
	server := fiber.NewServer(&cfg.Server)
	server.SetupMiddleware(&cfg.RateLimit, &cfg.Security)
	presentation.SetupRoutes(server, app, jwtManager)
	return server
}

// startAndWaitForShutdown starts the server and handles shutdown signals
func startAndWaitForShutdown(services *Services, address string) error {
	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("API Gateway listening on %s", address)
		serverErrors <- services.Server.Listen(address)
	}()

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)
	case sig := <-shutdownChan:
		log.Printf("Received signal %v, shutting down...", sig)
		return gracefulShutdown(services.Server)
	}
}

// gracefulShutdown performs graceful server shutdown
func gracefulShutdown(server *fiber.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.ShutdownWithContext(ctx); err != nil {
		return fmt.Errorf("shutdown failed: %w", err)
	}

	log.Println("API Gateway shutdown complete")
	return nil
}

// validateSecurityConfig ensures all security requirements are met
func validateSecurityConfig(cfg *config.Config) error {
	// ULTRATHINK: Validate JWT keys exist
	if cfg.Security.JWT.Secret == "" {
		return fmt.Errorf("JWT secret not configured")
	}

	// ULTRATHINK: Validate TLS configuration for production
	if cfg.Environment == "production" && !cfg.Server.TLSEnabled {
		return fmt.Errorf("TLS must be enabled in production")
	}

	// ULTRATHINK: Validate rate limiting is enabled
	if !cfg.RateLimit.Enabled {
		return fmt.Errorf("rate limiting must be enabled")
	}

	// ULTRATHINK: Validate security headers are configured
	if len(cfg.Security.HTTPSecurity.Headers) == 0 {
		return fmt.Errorf("security headers not configured")
	}

	return nil
}
