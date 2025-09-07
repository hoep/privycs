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

func (h *Handler) UsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("Users request from %s", r.RemoteAddr)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	grpcReq := &userpb.ListUsersRequest{
		Metadata: &commonpb.RequestMetadata{
			RequestId: fmt.Sprintf("list-users-%d", time.Now().Unix()),
			Timestamp: timestamppb.New(time.Now()),
		},
		Pagination: &commonpb.PaginationRequest{
			PageSize: 50,
		},
	}

	resp, err := h.Gateway.UserClient.ListUsers(ctx, grpcReq)
	if err != nil {
		log.Printf("Failed to list users: %v", err)
		http.Error(w, "Failed to retrieve users", http.StatusInternalServerError)
		return
	}

	users := make([]*types.User, len(resp.Users))
	for i, grpcUser := range resp.Users {
		users[i] = &types.User{
			ID:            grpcUser.Id,
			Email:         grpcUser.Email,
			Username:      grpcUser.Username,
			FirstName:     grpcUser.FirstName,
			LastName:      grpcUser.LastName,
			EmailVerified: grpcUser.EmailVerified,
			IsActive:      grpcUser.IsActive,
			IsLocked:      grpcUser.IsLocked,
			Roles:         grpcUser.Roles,
			CreatedAt:     grpcUser.CreatedAt.AsTime().Format(time.RFC3339),
			UpdatedAt:     grpcUser.UpdatedAt.AsTime().Format(time.RFC3339),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
