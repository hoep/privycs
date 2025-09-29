package vpn

import (
	"context"
	"fmt"
	"net/http"
	"sync"
)

// RemoteDeploymentService handles VPN deployment requests from central management
type RemoteDeploymentService struct {
	agentVPN    *AgentVPNManager
	server      *http.Server
	port        int
	enableAuth  bool
	authToken   string
	deployments map[string]*DeploymentTracker
	mutex       sync.RWMutex
}

// NewRemoteDeploymentService creates a new remote deployment service
func NewRemoteDeploymentService(agentVPN *AgentVPNManager, port int) *RemoteDeploymentService {
	return &RemoteDeploymentService{
		agentVPN:    agentVPN,
		port:        port,
		enableAuth:  true,
		authToken:   generateAuthToken(),
		deployments: make(map[string]*DeploymentTracker),
	}
}

// Start starts the remote deployment service HTTP server
func (rds *RemoteDeploymentService) Start(ctx context.Context) error {
	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/v1/deploy", rds.authMiddleware(rds.handleDeploy))
	mux.HandleFunc("/api/v1/status", rds.authMiddleware(rds.handleStatus))
	mux.HandleFunc("/api/v1/health", rds.authMiddleware(rds.handleHealth))
	mux.HandleFunc("/api/v1/deployments", rds.authMiddleware(rds.handleDeployments))
	mux.HandleFunc("/api/v1/deployments/", rds.authMiddleware(rds.handleDeploymentStatus))
	mux.HandleFunc("/api/v1/stop", rds.authMiddleware(rds.handleStop))

	// Health check endpoint (no auth required)
	mux.HandleFunc("/health", rds.handleSimpleHealth)

	// Frontend compatibility endpoints (no auth for now)
	mux.HandleFunc("/api/dashboard/stats", rds.handleDashboardStats)
	mux.HandleFunc("/api/servers", rds.handleServers)

	rds.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", rds.port),
		Handler: mux,
	}

	// Start server in goroutine
	go func() {
		if err := rds.server.ListenAndServe(); err != http.ErrServerClosed {
			// fmt.Printf("Failed to start deployment service: %v\n", err)
		}
	}()

	// fmt.Printf("Remote deployment service started on port %d\n", rds.port)
	return nil
}

// Stop stops the remote deployment service
func (rds *RemoteDeploymentService) Stop(ctx context.Context) error {
	if rds.server != nil {
		return rds.server.Shutdown(ctx)
	}
	return nil
}

// authMiddleware provides authentication for API endpoints
func (rds *RemoteDeploymentService) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !rds.enableAuth {
			next(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		expectedAuth := "Bearer " + rds.authToken

		if authHeader != expectedAuth {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
