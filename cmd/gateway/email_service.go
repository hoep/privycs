package main

import (
	"time"
)

// NewEmailService creates a new email service
func NewEmailService(connectionPool *ConnectionPoolManager) (*EmailService, error) {
	config := &EmailConfig{
		MaxQueueSize:      1000,
		MaxRetryAttempts:  3,
		RetryDelay:        5 * time.Minute,
		QueueProcessDelay: 10 * time.Second,
		DefaultFromName:   "Privycs",
	}

	return &EmailService{
		connectionPool: connectionPool,
		config:         config,
	}, nil
}
