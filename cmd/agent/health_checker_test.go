package main

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
)

func TestHealthChecker(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	t.Run("NewHealthChecker", func(t *testing.T) {
		interval := 5 * time.Second
		hc := vpn.NewHealthChecker(interval)

		if hc == nil {
			t.Fatal("Expected health checker to be created")
		}

		results := hc.GetResults()
		if results == nil {
			t.Error("Expected results map to be initialized")
		}
		if len(results) != 0 {
			t.Error("Expected empty results map initially")
		}
	})

	t.Run("Start_and_Stop", func(t *testing.T) {
		hc := vpn.NewHealthChecker(100 * time.Millisecond)
		ctx := context.Background()

		err := hc.Start(ctx)
		if err != nil {
			t.Fatalf("Failed to start health checker: %v", err)
		}

		// Try to start again - should fail
		err = hc.Start(ctx)
		if err == nil {
			t.Error("Expected error when starting already running health checker")
		}

		// Wait for health checks to run
		time.Sleep(150 * time.Millisecond)

		results := hc.GetResults()
		if len(results) == 0 {
			t.Error("Expected some health check results after running")
		}

		err = hc.Stop()
		if err != nil {
			t.Fatalf("Failed to stop health checker: %v", err)
		}

		// Try to stop again - should fail
		err = hc.Stop()
		if err == nil {
			t.Error("Expected error when stopping already stopped health checker")
		}
	})

	t.Run("AddCallback", func(t *testing.T) {
		hc := vpn.NewHealthChecker(50 * time.Millisecond)

		var callbackCalled atomic.Bool
		callback := func(service string, result vpn.HealthResult) {
			callbackCalled.Store(true)
		}

		hc.AddCallback(callback)

		ctx := context.Background()
		err := hc.Start(ctx)
		if err != nil {
			t.Fatalf("Failed to start health checker: %v", err)
		}
		defer hc.Stop()

		// Wait for callback to be called
		time.Sleep(100 * time.Millisecond)

		if !callbackCalled.Load() {
			t.Error("Expected callback to be called")
		}
	})

	t.Run("GetResults_concurrent_access", func(t *testing.T) {
		hc := vpn.NewHealthChecker(25 * time.Millisecond)
		ctx := context.Background()

		err := hc.Start(ctx)
		if err != nil {
			t.Fatalf("Failed to start health checker: %v", err)
		}
		defer hc.Stop()

		// Test concurrent access to GetResults
		done := make(chan bool, 10)
		for i := 0; i < 10; i++ {
			go func() {
				for j := 0; j < 5; j++ {
					results := hc.GetResults()
					if results == nil {
						t.Error("GetResults returned nil")
					}
					time.Sleep(10 * time.Millisecond)
				}
				done <- true
			}()
		}

		// Wait for all goroutines
		for i := 0; i < 10; i++ {
			<-done
		}
	})

	t.Run("health_check_services", func(t *testing.T) {
		hc := vpn.NewHealthChecker(50 * time.Millisecond)
		ctx := context.Background()

		err := hc.Start(ctx)
		if err != nil {
			t.Fatalf("Failed to start health checker: %v", err)
		}
		defer hc.Stop()

		// Wait for health checks
		time.Sleep(100 * time.Millisecond)

		results := hc.GetResults()
		expectedServices := []string{
			"wireguard",
			"openvpn",
			"split_tunnel",
			"kill_switch",
			"performance",
			"system",
		}

		for _, service := range expectedServices {
			result, exists := results[service]
			if !exists {
				t.Errorf("Expected health result for service %s", service)
				continue
			}

			if result.Service != service {
				t.Errorf("Expected service name %s, got %s", service, result.Service)
			}

			if !result.Healthy {
				t.Errorf("Expected service %s to be healthy", service)
			}

			if result.Metrics == nil {
				t.Errorf("Expected metrics for service %s", service)
			}

			if result.ResponseTime == 0 {
				t.Errorf("Expected response time for service %s", service)
			}

			if result.Timestamp.IsZero() {
				t.Errorf("Expected timestamp for service %s", service)
			}
		}
	})

	t.Run("callback_status_change", func(t *testing.T) {
		hc := vpn.NewHealthChecker(30 * time.Millisecond)

		var mu sync.Mutex
		statusChanges := make(map[string]int)
		callback := func(service string, result vpn.HealthResult) {
			mu.Lock()
			statusChanges[service]++
			mu.Unlock()
		}

		hc.AddCallback(callback)

		ctx := context.Background()
		err := hc.Start(ctx)
		if err != nil {
			t.Fatalf("Failed to start health checker: %v", err)
		}
		defer hc.Stop()

		// Wait for initial health checks
		time.Sleep(100 * time.Millisecond)

		// Each service should have triggered callback at least once
		expectedServices := []string{
			"wireguard", "openvpn", "split_tunnel",
			"kill_switch", "performance", "system",
		}

		mu.Lock()
		for _, service := range expectedServices {
			if statusChanges[service] == 0 {
				t.Errorf("Expected status change callback for service %s", service)
			}
		}
		mu.Unlock()
	})

	t.Run("context_cancellation", func(t *testing.T) {
		hc := vpn.NewHealthChecker(20 * time.Millisecond)
		ctx, cancel := context.WithCancel(context.Background())

		err := hc.Start(ctx)
		if err != nil {
			t.Fatalf("Failed to start health checker: %v", err)
		}

		// Let it run for a bit
		time.Sleep(50 * time.Millisecond)

		// Cancel context
		cancel()

		// Wait a bit more to ensure cancellation takes effect
		time.Sleep(50 * time.Millisecond)

		// Should be able to stop without error
		err = hc.Stop()
		if err != nil {
			t.Fatalf("Failed to stop health checker after context cancellation: %v", err)
		}
	})
}

func TestHealthCheckerServiceMethods(t *testing.T) {
	hc := vpn.NewHealthChecker(100 * time.Millisecond)

	t.Run("individual_service_checks", func(t *testing.T) {
		// We can't directly test the private methods, but we can verify
		// that the health checker creates results for all expected services
		ctx := context.Background()
		err := hc.Start(ctx)
		if err != nil {
			t.Fatalf("Failed to start health checker: %v", err)
		}
		defer hc.Stop()

		// Wait for health checks to complete
		time.Sleep(150 * time.Millisecond)

		results := hc.GetResults()

		// Verify each service type has expected properties
		for serviceName, result := range results {
			if result.Metrics["status"] != "simulated" {
				t.Errorf("Service %s should have simulated status", serviceName)
			}

			if !result.Healthy {
				t.Errorf("Service %s should be healthy in simulated mode", serviceName)
			}
		}
	})
}

func TestHealthCheckerConcurrency(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	t.Run("multiple_start_stop_cycles", func(t *testing.T) {
		hc := vpn.NewHealthChecker(10 * time.Millisecond)

		for i := 0; i < 3; i++ {
			ctx := context.Background()
			err := hc.Start(ctx)
			if err != nil {
				t.Fatalf("Failed to start health checker cycle %d: %v", i, err)
			}

			time.Sleep(30 * time.Millisecond)

			err = hc.Stop()
			if err != nil {
				t.Fatalf("Failed to stop health checker cycle %d: %v", i, err)
			}

			time.Sleep(10 * time.Millisecond)
		}
	})

	t.Run("concurrent_callback_addition", func(t *testing.T) {
		hc := vpn.NewHealthChecker(50 * time.Millisecond)

		// Add callbacks concurrently
		done := make(chan bool, 5)
		for i := 0; i < 5; i++ {
			go func(id int) {
				callback := func(service string, result vpn.HealthResult) {
					// Simple callback
				}
				hc.AddCallback(callback)
				done <- true
			}(i)
		}

		// Wait for all callbacks to be added
		for i := 0; i < 5; i++ {
			<-done
		}

		// Start health checker
		ctx := context.Background()
		err := hc.Start(ctx)
		if err != nil {
			t.Fatalf("Failed to start health checker: %v", err)
		}
		defer hc.Stop()

		time.Sleep(100 * time.Millisecond)
	})
}
