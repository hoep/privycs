package application

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/internal/api-gateway/config"
)

// Application represents the application layer
// ULTRATHINK: Clean Architecture - Application orchestrates use cases
type Application struct {
	// Configuration
	config *config.Config

	// Infrastructure dependencies will be injected through DI Container
}

// NewApplication creates a new application instance
func NewApplication(ctx context.Context, cfg *config.Config) (*Application, error) {
	if cfg == nil {
		return nil, fmt.Errorf("configuration is required")
	}

	app := &Application{
		config: cfg,
	}

	// Use cases are now managed by the DI Container
	// Application layer is simplified and delegates to container

	return app, nil
}

// Shutdown gracefully shuts down the application
func (app *Application) Shutdown() error {
	// Cleanup resources, close connections, etc.
	// ULTRATHINK: Graceful shutdown with resource cleanup
	return nil
}

// NOTE: Use cases initialization is now handled by the DI Container
// The application layer delegates dependency management to the container
// which provides proper Clean Architecture separation of concerns

// GetConfig returns the application configuration
func (app *Application) GetConfig() *config.Config {
	return app.config
}
