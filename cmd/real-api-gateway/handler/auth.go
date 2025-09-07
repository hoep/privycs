package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/hoep/privycs/cmd/real-api-gateway/types"
	commonpb "github.com/hoep/privycs/pkg/proto/common/v1"
	userpb "github.com/hoep/privycs/pkg/proto/user/v1"
)

func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req types.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(types.LoginResponse{
			Success: false,
			Message: "Invalid request body",
		})
		return
	}

	log.Printf("Login attempt: %s", req.Email)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	grpcReq := &userpb.LoginRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: fmt.Sprintf("login-%d", time.Now().Unix()),
			Timestamp: timestamppb.New(time.Now()),
		},
		Email:    req.Email,
		Password: req.Password,
	}

	resp, err := h.Gateway.UserClient.Login(ctx, grpcReq)
	if err != nil {
		log.Printf("gRPC authentication failed: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(types.LoginResponse{
			Success: false,
			Message: "Authentication failed",
		})
		return
	}

	if resp.User == nil {
		log.Printf("Authentication failed for %s: no user returned", req.Email)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(types.LoginResponse{
			Success: false,
			Message: "Authentication failed",
		})
		return
	}

	user := &types.User{
		ID:            resp.User.Id,
		Email:         resp.User.Email,
		Username:      resp.User.Username,
		FirstName:     resp.User.FirstName,
		LastName:      resp.User.LastName,
		EmailVerified: resp.User.EmailVerified,
		IsActive:      resp.User.IsActive,
		IsLocked:      resp.User.IsLocked,
		Roles:         resp.User.Roles,
		CreatedAt:     resp.User.CreatedAt.AsTime().Format(time.RFC3339),
		UpdatedAt:     resp.User.UpdatedAt.AsTime().Format(time.RFC3339),
	}

	log.Printf("Authentication successful for %s", req.Email)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(types.LoginResponse{
		Success: true,
		Token:   resp.AccessToken,
		User:    user,
		Message: "Authentication successful",
	})
}

func (h *Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Successfully logged out",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
