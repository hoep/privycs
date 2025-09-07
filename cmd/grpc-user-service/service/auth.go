package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonpb "github.com/hoep/privycs/pkg/proto/common/v1"
	userpb "github.com/hoep/privycs/pkg/proto/user/v1"
)

type UserServer struct {
	userpb.UnimplementedUserServiceServer
}

func (s *UserServer) Login(ctx context.Context, req *userpb.LoginRequest) (*userpb.LoginResponse, error) {
	log.Printf("Login attempt for email: %s", req.GetEmail())

	if req.GetEmail() == "" || req.GetPassword() == "" {
		return nil, fmt.Errorf("email and password are required")
	}

	user, exists := MockUsers[req.GetEmail()]
	if !exists {
		log.Printf("User not found: %s", req.GetEmail())
		return nil, fmt.Errorf("invalid credentials")
	}

	if user.Password != req.GetPassword() {
		log.Printf("Invalid password for user: %s", req.GetEmail())
		return nil, fmt.Errorf("invalid credentials")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	if user.IsLocked {
		return nil, fmt.Errorf("account is locked")
	}

	accessToken := generateToken("access", user.ID)
	refreshToken := generateToken("refresh", user.ID)

	userProto := &userpb.User{
		Id:            user.ID,
		Email:         user.Email,
		Username:      user.Username,
		FirstName:     user.FirstName,
		LastName:      user.LastName,
		EmailVerified: user.EmailVerified,
		IsActive:      user.IsActive,
		IsLocked:      user.IsLocked,
		Roles:         user.Roles,
		CreatedAt:     timestamppb.New(user.CreatedAt),
		UpdatedAt:     timestamppb.New(user.UpdatedAt),
		LastLoginAt:   timestamppb.New(time.Now()),
	}

	response := &userpb.LoginResponse{
		Metadata: &commonpb.ResponseMetadata{
			RequestId:     req.GetMetadata().GetRequestId(),
			Timestamp:     timestamppb.New(time.Now()),
			StatusCode:    200,
			StatusMessage: "Login successful",
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    3600,
		User:         userProto,
		MfaRequired:  false,
	}

	log.Printf("Login successful for user: %s (%s)", user.Email, user.ID)
	return response, nil
}

func (s *UserServer) Logout(ctx context.Context, req *userpb.LogoutRequest) (*emptypb.Empty, error) {
	log.Printf("Logout request for session: %s", req.GetSessionId())
	return &emptypb.Empty{}, nil
}

func (s *UserServer) RefreshToken(ctx context.Context, req *userpb.RefreshTokenRequest) (*userpb.RefreshTokenResponse, error) {
	log.Printf("Token refresh request")

	refreshToken := req.GetRefreshToken()
	if refreshToken == "" {
		return nil, fmt.Errorf("refresh token is required")
	}

	if !strings.HasPrefix(refreshToken, "refresh_") {
		return nil, fmt.Errorf("invalid refresh token")
	}

	userID := "user_demo_001"
	newAccessToken := generateToken("access", userID)
	newRefreshToken := generateToken("refresh", userID)

	response := &userpb.RefreshTokenResponse{
		Metadata: &commonpb.ResponseMetadata{
			RequestId:     req.GetMetadata().GetRequestId(),
			Timestamp:     timestamppb.New(time.Now()),
			StatusCode:    200,
			StatusMessage: "Token refreshed successfully",
		},
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    3600,
	}

	return response, nil
}

func (s *UserServer) ValidateToken(ctx context.Context, req *userpb.ValidateTokenRequest) (*userpb.ValidateTokenResponse, error) {
	log.Printf("Token validation request")

	token := req.GetToken()
	if token == "" {
		return nil, fmt.Errorf("token is required")
	}

	valid := strings.HasPrefix(token, "access_") || strings.HasPrefix(token, "refresh_")
	var userID string
	var permissions []string

	if valid {
		userID = "user_demo_001"
		permissions = []string{"read", "write", "admin"}
	}

	response := &userpb.ValidateTokenResponse{
		Metadata: &commonpb.ResponseMetadata{
			RequestId:     req.GetMetadata().GetRequestId(),
			Timestamp:     timestamppb.New(time.Now()),
			StatusCode:    200,
			StatusMessage: "Token validation completed",
		},
		Valid:       valid,
		UserId:      userID,
		Permissions: permissions,
		ExpiresAt:   timestamppb.New(time.Now().Add(time.Hour)),
	}

	return response, nil
}

func (s *UserServer) VerifyMFA(ctx context.Context, req *userpb.VerifyMFARequest) (*userpb.VerifyMFAResponse, error) {
	return nil, fmt.Errorf("MFA verification not implemented")
}

func generateToken(tokenType, userID string) string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return fmt.Sprintf("%s_%s_%x_%d", tokenType, userID, bytes, time.Now().Unix())
}
