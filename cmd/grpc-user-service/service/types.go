package service

import (
	"time"
)

type MockUser struct {
	ID            string
	Email         string
	Username      string
	FirstName     string
	LastName      string
	Password      string
	EmailVerified bool
	IsActive      bool
	IsLocked      bool
	Roles         []string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

var MockUsers = map[string]MockUser{
	"admin@privycs.com": {
		ID:            "user_admin_001",
		Email:         "admin@privycs.com",
		Username:      "admin",
		FirstName:     "System",
		LastName:      "Administrator",
		Password:      "admin123",
		EmailVerified: true,
		IsActive:      true,
		IsLocked:      false,
		Roles:         []string{"admin", "user"},
		CreatedAt:     time.Now().Add(-30 * 24 * time.Hour),
		UpdatedAt:     time.Now(),
	},
	"user@privycs.com": {
		ID:            "user_demo_001",
		Email:         "user@privycs.com",
		Username:      "user",
		FirstName:     "Demo",
		LastName:      "User",
		Password:      "user123",
		EmailVerified: true,
		IsActive:      true,
		IsLocked:      false,
		Roles:         []string{"user"},
		CreatedAt:     time.Now().Add(-7 * 24 * time.Hour),
		UpdatedAt:     time.Now(),
	},
}
