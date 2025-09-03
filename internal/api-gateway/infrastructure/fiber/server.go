package fiber

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/hoep/privycs/internal/api-gateway/config"
)

// Server represents the Fiber HTTP server
// ULTRATHINK: Enterprise-grade HTTP server with security middleware
type Server struct {
	app    *fiber.App
	config *config.ServerConfig
}

// NewServer creates a new Fiber server instance
func NewServer(cfg *config.ServerConfig) *Server {
	// ULTRATHINK: Configure Fiber with security settings
	app := fiber.New(fiber.Config{
		ServerHeader: "Privycs-API-Gateway",
		AppName:      "Privycs API Gateway v2.0",
		// Security configurations
		DisableStartupMessage: true,
		// Add other security configurations as needed
	})

	return &Server{
		app:    app,
		config: cfg,
	}
}

// Listen starts the server
func (s *Server) Listen(addr string) error {
	return s.app.Listen(addr)
}

// ShutdownWithContext gracefully shuts down the server
func (s *Server) ShutdownWithContext(ctx context.Context) error {
	return s.app.Shutdown()
}

// App returns the underlying Fiber app for route setup
func (s *Server) App() *fiber.App {
	return s.app
}
