package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/hoep/privycs/pkg/config"
)

var (
	healthCheck = flag.Bool("health", false, "Run health check")
)

func main() {
	flag.Parse()

	// Enterprise: Dynamic service configuration with security-first approach
	serviceConfig, err := config.GetServiceConfig("api-gateway", 8080)
	if err != nil {
		log.Fatalf("Failed to load service configuration: %v", err)
	}

	if *healthCheck {
		// Enterprise: Dynamic health check URL - no hardcoded values
		healthURL := serviceConfig.GetHealthCheckURL()
		resp, err := http.Get(healthURL)
		if err != nil || resp.StatusCode != 200 {
			log.Printf("Health check failed for %s: %v", healthURL, err)
			os.Exit(1)
		}
		fmt.Printf("Health check successful for %s\n", healthURL)
		os.Exit(0)
	}

	// Enterprise: Dynamic service information with environment awareness
	serviceInfo := serviceConfig.GetServiceInfo()
	fmt.Printf("Privycs %s %s starting on %s:%d (env: %s)\n",
		serviceInfo["service"], serviceInfo["version"],
		serviceInfo["host"], serviceInfo["port"], serviceInfo["environment"])

	// Enterprise: Dynamic health endpoint with comprehensive service information
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		healthResponse := map[string]interface{}{
			"status":      "healthy",
			"service":     serviceConfig.ServiceName,
			"version":     serviceConfig.Version,
			"host":        serviceConfig.Host,
			"environment": serviceConfig.Environment,
			"timestamp":   serviceInfo["started_at"],
		}

		json.NewEncoder(w).Encode(healthResponse)
	})

	// Enterprise: Dynamic root endpoint with comprehensive service metadata
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		rootResponse := map[string]interface{}{
			"message":      fmt.Sprintf("Privycs %s", serviceConfig.ServiceName),
			"version":      serviceConfig.Version,
			"host":         serviceConfig.Host,
			"environment":  serviceConfig.Environment,
			"service_info": serviceInfo,
		}

		json.NewEncoder(w).Encode(rootResponse)
	})

	// Enterprise: Dynamic listen address - fully configurable
	listenAddr := serviceConfig.GetListenAddress()
	log.Printf("%s listening on %s (full URL: %s)",
		serviceConfig.ServiceName, listenAddr, serviceConfig.GetHealthCheckURL())

	if err := http.ListenAndServe(listenAddr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
