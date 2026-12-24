package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ServiceHealthScheduler periodically triggers health checks for all
// registered services by dispatching check requests to connected agents.
type ServiceHealthScheduler struct {
	gateway  *Gateway
	interval time.Duration
	stopCh   chan struct{}
	lastRun  map[int]time.Time // service -> when it was last checked
}

// NewServiceHealthScheduler creates a scheduler that looks at the given interval
// which services are due. How often a service is checked is its own setting.
func NewServiceHealthScheduler(gw *Gateway, interval time.Duration) *ServiceHealthScheduler {
	return &ServiceHealthScheduler{
		gateway:  gw,
		interval: interval,
		stopCh:   make(chan struct{}),
		lastRun:  map[int]time.Time{},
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

// triggerAll has every connected site check the services that are due.
func (s *ServiceHealthScheduler) triggerAll() {
	s.gateway.agentsMutex.RLock()
	connected := len(s.gateway.agents)
	s.gateway.agentsMutex.RUnlock()
	if connected == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	services, err := NewServiceDiscoveryRepository(s.gateway.dbManager.GetDB()).GetServicesForHealthCheck(ctx)
	if err != nil {
		logger.Error("Failed to get services for health check: %v", err)
		return
	}
	if checks := s.due(services, time.Now()); len(checks) > 0 {
		sent := s.gateway.sendHealthChecks(checks)
		logger.Debug("Sent %d health checks to %d sites", len(checks), sent)
	}
}

// due returns the checks whose interval has passed and notes that they run now.
func (s *ServiceHealthScheduler) due(services []Service, now time.Time) []ServiceHealthCheckEntry {
	var checks []ServiceHealthCheckEntry
	lastRun := make(map[int]time.Time, len(services))
	for i := range services {
		svc := &services[i]
		last, checked := s.lastRun[svc.ID]
		// Half a tick of tolerance, or a check would slip to the next tick.
		if !checked || now.Sub(last)+s.interval/2 >= time.Duration(svc.HealthCheckIntervalSecs)*time.Second {
			checks = append(checks, serviceHealthCheckEntry(svc))
			last = now
		}
		lastRun[svc.ID] = last
	}
	s.lastRun = lastRun
	return checks
}
