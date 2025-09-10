package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/hoep/privycs/cmd/real-api-gateway/handler"
	"github.com/hoep/privycs/cmd/real-api-gateway/middleware"
	"github.com/hoep/privycs/cmd/real-api-gateway/types"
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

	grpcTarget := fmt.Sprintf("%s:8081", hostIP)
	conn, err := grpc.Dial(grpcTarget, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to user service: %v", err)
	}
	defer conn.Close()

	userClient := userpb.NewUserServiceClient(conn)

	gateway := &types.APIGateway{
		UserClient: userClient,
	}

	h := handler.NewHandler(gateway)
	corsMiddleware := middleware.EnableCORS(hostIP)

	http.HandleFunc("/health", corsMiddleware(h.HealthHandler))
	http.HandleFunc("/api/auth/login", corsMiddleware(h.LoginHandler))
	http.HandleFunc("/api/auth/logout", corsMiddleware(h.LogoutHandler))
	http.HandleFunc("/api/dashboard/stats", corsMiddleware(h.DashboardHandler))
	http.HandleFunc("/api/servers", corsMiddleware(h.ServersHandler))
	http.HandleFunc("/api/interfaces", corsMiddleware(h.InterfacesHandler))
	http.HandleFunc("/api/users", corsMiddleware(h.UsersHandler))

	http.HandleFunc("/", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]string{
			"message": "Privycs Real API Gateway - ULTRATHINK Mode",
			"version": "1.0.0",
			"status":  "operational",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))

	serverAddr := fmt.Sprintf("%s:8080", hostIP)
	log.Printf("Real API Gateway starting on %s", serverAddr)
	log.Printf("CORS enabled for http://%s:3000", hostIP)
	log.Printf("Connected to gRPC user service at %s", grpcTarget)

	if err := http.ListenAndServe(serverAddr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
