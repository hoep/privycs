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
	// ULTRATHINK: Enterprise logging from start
	log.Printf("Starting Privycs API Gateway %s (Build: %s, Commit: %s)", Version, BuildTime, GitCommit)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// ULTRATHINK: Security validation at startup
	if err := validateSecurityConfig(cfg); err != nil {
		log.Fatalf("Security configuration validation failed: %v", err)
	}

	// Initialize monitoring (Prometheus, tracing)
	monitoring.Initialize(&cfg.Monitoring)

	// Create application context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize application layer
	app, err := application.NewApplication(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}
	defer app.Shutdown()

	// Initialize Fiber server with ULTRATHINK security
	server := fiber.NewServer(&cfg.Server)

	// Setup presentation layer routes
	presentation.SetupRoutes(server, app)

	// Graceful shutdown handling
	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	// Start server in goroutine
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("API Gateway listening on %s", cfg.Server.ListenAddress)
		serverErrors <- server.Listen(cfg.Server.ListenAddress)
	}()

	// Wait for shutdown signal or server error
	select {
	case err := <-serverErrors:
		log.Fatalf("Server error: %v", err)
	case sig := <-shutdownChan:
		log.Printf("Received signal %v, starting graceful shutdown...", sig)

		// ULTRATHINK: Graceful shutdown with timeout
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		if err := server.ShutdownWithContext(shutdownCtx); err != nil {
			log.Printf("Error during shutdown: %v", err)
		}

		log.Println("API Gateway shutdown complete")
	}
}

// validateSecurityConfig ensures all security requirements are met
func validateSecurityConfig(cfg *config.Config) error {
	// ULTRATHINK: Validate JWT keys exist
	if cfg.Security.JWTSecret == "" {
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
	if len(cfg.Security.Headers) == 0 {
		return fmt.Errorf("security headers not configured")
	}

	return nil
}
