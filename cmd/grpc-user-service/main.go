package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/hoep/privycs/cmd/grpc-user-service/service"
	userpb "github.com/hoep/privycs/pkg/proto/user/v1"
)

func getHostIP() string {
	if ip := os.Getenv("HOST_IP"); ip != "" {
		return ip
	}

	cmd := exec.Command("hostname", "-I")
	output, err := cmd.Output()
	if err != nil {
		// Fallback to hostname instead of localhost
		if hostname, herr := os.Hostname(); herr == nil {
			log.Printf("Failed to get host IP: %v, falling back to hostname: %s", err, hostname)
			return hostname
		}
		log.Printf("Failed to get host IP and hostname: %v, using enterprise fallback", err)
		return "privycs-dev"
	}

	ips := strings.Fields(string(output))
	if len(ips) > 0 {
		return strings.TrimSpace(ips[0])
	}

	// Final fallback to hostname
	if hostname, err := os.Hostname(); err == nil {
		return hostname
	}
	return "privycs-dev"
}

func main() {
	hostIP := getHostIP()

	log.Printf("Starting Privycs gRPC User Service on %s...", hostIP)

	s := grpc.NewServer()

	userpb.RegisterUserServiceServer(s, &service.UserServer{})

	reflection.Register(s)

	lis, err := net.Listen("tcp", fmt.Sprintf("%s:8081", hostIP))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("gRPC User Service listening on %s:8081", hostIP)

	go func() {
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status":"healthy","service":"grpc-user-service","port":8081}`))
		})

		log.Printf("HTTP health check server listening on %s:8082", hostIP)
		if err := http.ListenAndServe(fmt.Sprintf("%s:8082", hostIP), nil); err != nil {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
