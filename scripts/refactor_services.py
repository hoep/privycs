#!/usr/bin/env python3
"""
Enterprise Service Refactoring Script
Automatically refactors all service main.go files to use dynamic configuration
Following CLAUDE.md compliance requirements for zero hardcoded values
"""

import os
import re
import sys

# Service configurations
SERVICES = [
    {"name": "security-service", "port": 8082},
    {"name": "orchestrator-service", "port": 8083}, 
    {"name": "monitoring-service", "port": 8084},
    {"name": "analytics-service", "port": 8085},
    {"name": "notification-service", "port": 8086},
    {"name": "worker-service", "port": 8087},
    {"name": "agent-registry", "port": 8088},
]

REFACTORED_TEMPLATE = '''package main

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
	serviceConfig, err := config.GetServiceConfig("{service_name}", {default_port})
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
		fmt.Printf("Health check successful for %s\\n", healthURL)
		os.Exit(0)
	}

	// Enterprise: Dynamic service information with environment awareness
	serviceInfo := serviceConfig.GetServiceInfo()
	fmt.Printf("Privycs %s %s starting on %s:%d (env: %s)\\n", 
		serviceInfo["service"], serviceInfo["version"], 
		serviceInfo["host"], serviceInfo["port"], serviceInfo["environment"])

	// Enterprise: Dynamic health endpoint with comprehensive service information
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		
		healthResponse := map[string]interface{}{{
			"status":      "healthy",
			"service":     serviceConfig.ServiceName,
			"version":     serviceConfig.Version,
			"host":        serviceConfig.Host,
			"environment": serviceConfig.Environment,
			"timestamp":   serviceInfo["started_at"],
		}}
		
		json.NewEncoder(w).Encode(healthResponse)
	}})

	// Enterprise: Dynamic listen address - fully configurable
	listenAddr := serviceConfig.GetListenAddress()
	log.Printf("%s listening on %s (full URL: %s)", 
		serviceConfig.ServiceName, listenAddr, serviceConfig.GetHealthCheckURL())
	
	if err := http.ListenAndServe(listenAddr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}}
}}
'''

def refactor_service(service_name, default_port):
    """Refactor a single service to use dynamic configuration"""
    service_path = f"services/{service_name}/main.go"
    
    if not os.path.exists(service_path):
        print(f"⚠️  Service file not found: {service_path}")
        return False
    
    # Generate refactored content
    refactored_content = REFACTORED_TEMPLATE.format(
        service_name=service_name,
        default_port=default_port
    )
    
    # Write refactored content
    with open(service_path, 'w') as f:
        f.write(refactored_content)
    
    print(f"✅ Refactored {service_name} ({service_path})")
    return True

def main():
    """Main refactoring function"""
    print("🚀 Enterprise Service Refactoring Starting...")
    print("📋 Refactoring services to eliminate hardcoded values...")
    
    success_count = 0
    total_count = len(SERVICES)
    
    for service_config in SERVICES:
        service_name = service_config["name"]
        default_port = service_config["port"]
        
        if refactor_service(service_name, default_port):
            success_count += 1
    
    print(f"\n📊 REFACTORING SUMMARY:")
    print(f"✅ Successfully refactored: {success_count}/{total_count}")
    print(f"❌ Failed: {total_count - success_count}/{total_count}")
    
    if success_count == total_count:
        print("🎯 ALL SERVICES SUCCESSFULLY REFACTORED!")
        print("⚡ Enterprise compliance achieved for service discovery")
        return 0
    else:
        print("⚠️  Some services failed to refactor")
        return 1

if __name__ == "__main__":
    sys.exit(main())