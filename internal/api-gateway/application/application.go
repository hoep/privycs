package application

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/internal/api-gateway/application/use_cases"
	"github.com/hoep/privycs/internal/api-gateway/config"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// Application represents the application layer
// ULTRATHINK: Clean Architecture - Application orchestrates use cases
type Application struct {
	// Use cases
	TokenUseCase *use_cases.TokenUseCase

	// Configuration
	config *config.Config

	// Infrastructure dependencies will be injected
}

// NewApplication creates a new application instance
func NewApplication(ctx context.Context, cfg *config.Config) (*Application, error) {
	if cfg == nil {
		return nil, fmt.Errorf("configuration is required")
	}

	app := &Application{
		config: cfg,
	}

	// Initialize use cases with repository implementations
	// This will be properly implemented when we have concrete repositories
	app.initializeUseCases(ctx)

	return app, nil
}

// Shutdown gracefully shuts down the application
func (app *Application) Shutdown() error {
	// Cleanup resources, close connections, etc.
	// ULTRATHINK: Graceful shutdown with resource cleanup
	return nil
}

// initializeUseCases initializes all application use cases
func (app *Application) initializeUseCases(ctx context.Context) {
	// This is a placeholder - in a real implementation,
	// repository implementations would be injected here

	// For now, we'll use nil values to prevent import errors
	var tokenRepo repositories.TokenRepository
	var metricsCollector repositories.MetricsCollector

	// Initialize token use case
	app.TokenUseCase = use_cases.NewTokenUseCase(
		tokenRepo,
		metricsCollector,
	)
}

// GetConfig returns the application configuration
func (app *Application) GetConfig() *config.Config {
	return app.config
}
