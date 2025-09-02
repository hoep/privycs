package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

var (
	version     = "dev"
	service     = "notification-service"
	healthCheck = flag.Bool("health", false, "Run health check")
)

func main() {
	flag.Parse()

	if *healthCheck {
		resp, err := http.Get("http://localhost:8086/health")
		if err != nil || resp.StatusCode != 200 {
			os.Exit(1)
		}
		os.Exit(0)
	}

	fmt.Printf("Privycs %s %s starting...\n", service, version)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy","service":"notification-service"}`))
	})

	log.Printf("Notification Service listening on :8086")
	if err := http.ListenAndServe(":8086", nil); err != nil {
		log.Fatal(err)
	}
}
