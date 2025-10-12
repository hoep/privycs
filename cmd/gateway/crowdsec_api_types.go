package main

// ============================================================================
// REQUEST/RESPONSE TYPES
// ============================================================================
// This file contains all CrowdSec API request and response type definitions
// Extracted from crowdsec_api.go for improved code organization

// CrowdSecStatusRequest is sent by agent to report CrowdSec status
type CrowdSecStatusRequest struct {
	Installed      bool   `json:"installed"`
	BouncerMode    string `json:"bouncer_mode"` // 'iptables', 'ipset', 'nftables'
	ServiceRunning bool   `json:"service_running"`
	IPSetSizeV4    int    `json:"ipset_size_v4"`
	IPSetSizeV6    int    `json:"ipset_size_v6"`
}

// CrowdSecDecisionRequest is used to manually block/unblock an IP
type CrowdSecDecisionRequest struct {
	IPAddress    string  `json:"ip_address"`
	DecisionType string  `json:"decision_type"` // 'ban', 'captcha', 'throttle'
	Duration     *string `json:"duration,omitempty"`
	Reason       *string `json:"reason,omitempty"`
}

// CrowdSecCommandRequest is sent to agent to execute CrowdSec commands
type CrowdSecCommandRequest struct {
	Command   string                 `json:"command"` // 'block_ip', 'unblock_ip', 'get_decisions', 'get_alerts'
	Arguments map[string]interface{} `json:"arguments,omitempty"`
}

// CrowdSecCommandResponse is sent back from agent
type CrowdSecCommandResponse struct {
	Success bool                   `json:"success"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Error   *string                `json:"error,omitempty"`
}
