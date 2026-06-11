package main

import (
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ServiceHealthScheduler periodically triggers health checks for all
// registered services by dispatching check requests to connected agents.
type ServiceHealthScheduler struct {
	gateway  *Gateway
	interval time.Duration
	stopCh   chan struct{}
}

// NewServiceHealthScheduler creates a scheduler that ticks at the given interval.
func NewServiceHealthScheduler(gw *Gateway, interval time.Duration) *ServiceHealthScheduler {
	return &ServiceHealthScheduler{
		gateway:  gw,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

// Start begins the periodic health check loop in a background goroutine.
func (s *ServiceHealthScheduler) Start() {
	go s.run()
	logger.Info("[ServiceHealthScheduler] Started (interval: %s)", s.interval)
}

// Stop signals the scheduler to exit.
func (s *ServiceHealthScheduler) Stop() {
	close(s.stopCh)
}

func (s *ServiceHealthScheduler) run() {
	// Wait a short period on startup so agents have time to connect
	select {
	case <-time.After(15 * time.Second):
	case <-s.stopCh:
		return
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	// Run immediately after initial delay
	s.triggerAll()

	for {
		select {
		case <-ticker.C:
			s.triggerAll()
		case <-s.stopCh:
			return
		}
	}
}

// triggerAll dispatches health checks to every connected agent.
func (s *ServiceHealthScheduler) triggerAll() {
	s.gateway.agentsMutex.RLock()
	agentIDs := make([]string, 0, len(s.gateway.agents))
	for id := range s.gateway.agents {
		agentIDs = append(agentIDs, id)
	}
	s.gateway.agentsMutex.RUnlock()

	if len(agentIDs) == 0 {
		return
	}

	for _, agentID := range agentIDs {
		s.gateway.triggerHealthChecksForAgent(agentID)
	}
}
