package service

import (
	"context"
	"log"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	commonpb "github.com/hoep/privycs/pkg/proto/common/v1"
	userpb "github.com/hoep/privycs/pkg/proto/user/v1"
)

func (s *UserServer) ListUsers(ctx context.Context, req *userpb.ListUsersRequest) (*userpb.ListUsersResponse, error) {
	log.Printf("ListUsers request")

	var users []*userpb.User
	for _, mockUser := range MockUsers {
		user := &userpb.User{
			Id:            mockUser.ID,
			Email:         mockUser.Email,
			Username:      mockUser.Username,
			FirstName:     mockUser.FirstName,
			LastName:      mockUser.LastName,
			EmailVerified: mockUser.EmailVerified,
			IsActive:      mockUser.IsActive,
			IsLocked:      mockUser.IsLocked,
			Roles:         mockUser.Roles,
			CreatedAt:     timestamppb.New(mockUser.CreatedAt),
			UpdatedAt:     timestamppb.New(mockUser.UpdatedAt),
		}
		users = append(users, user)
	}

	response := &userpb.ListUsersResponse{
		Metadata: &commonpb.ResponseMetadata{
			RequestId:     req.GetMetadata().GetRequestId(),
			Timestamp:     timestamppb.New(time.Now()),
			StatusCode:    200,
			StatusMessage: "Users retrieved successfully",
		},
		Users: users,
	}

	log.Printf("ListUsers successful - returned %d users", len(users))
	return response, nil
}
