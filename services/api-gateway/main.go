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
	service     = "api-gateway"
	healthCheck = flag.Bool("health", false, "Run health check")
)

func main() {
	flag.Parse()

	if *healthCheck {
		resp, err := http.Get("http://localhost:8080/health")
		if err != nil || resp.StatusCode != 200 {
			os.Exit(1)
		}
		os.Exit(0)
	}

	fmt.Printf("Privycs %s %s starting...\n", service, version)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy","service":"api-gateway"}`))
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"message":"Privycs API Gateway","version":"` + version + `"}`))
	})

	log.Printf("API Gateway listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
