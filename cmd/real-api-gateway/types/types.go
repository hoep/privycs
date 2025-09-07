package types

import (
	userpb "github.com/hoep/privycs/pkg/proto/user/v1"
)

type APIGateway struct {
	UserClient userpb.UserServiceClient
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Success bool   `json:"success"`
	Token   string `json:"token,omitempty"`
	User    *User  `json:"user,omitempty"`
	Message string `json:"message,omitempty"`
}

type User struct {
	ID            string   `json:"id"`
	Email         string   `json:"email"`
	Username      string   `json:"username"`
	FirstName     string   `json:"firstName"`
	LastName      string   `json:"lastName"`
	EmailVerified bool     `json:"emailVerified"`
	IsActive      bool     `json:"isActive"`
	IsLocked      bool     `json:"isLocked"`
	Roles         []string `json:"roles"`
	CreatedAt     string   `json:"createdAt"`
	UpdatedAt     string   `json:"updatedAt"`
	LastLoginAt   string   `json:"lastLoginAt,omitempty"`
}

type DashboardStats struct {
	TotalServers     int    `json:"totalServers"`
	ActiveUsers      int    `json:"activeUsers"`
	SystemUptime     string `json:"systemUptime"`
	TotalTraffic     string `json:"totalTraffic"`
	CPUUsage         string `json:"cpuUsage"`
	MemoryUsage      string `json:"memoryUsage"`
	DiskUsage        string `json:"diskUsage"`
	NetworkUpload    string `json:"networkUpload"`
	NetworkDownload  string `json:"networkDownload"`
	WireGuardServers int    `json:"wireGuardServers"`
	OpenVPNServers   int    `json:"openVPNServers"`
}

type Server struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Status         string `json:"status"`
	Location       string `json:"location"`
	IPAddress      string `json:"ipAddress"`
	Port           int    `json:"port"`
	ConnectedUsers int    `json:"connectedUsers"`
	CreatedAt      string `json:"createdAt"`
}

type Interface struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Network  string `json:"network"`
	Protocol string `json:"protocol"`
	Status   string `json:"status"`
	Peers    int    `json:"peers"`
	Port     int    `json:"port"`
	Traffic  string `json:"traffic"`
}
