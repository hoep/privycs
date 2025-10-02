package main

// This file has been refactored into multiple focused modules:
// - ssl_certificate_handlers.go: Core certificate operations (generate, renew, deploy, export)
// - ssl_certificate_status.go: Certificate status checking
// - ssl_certificate_autorenewal.go: Auto-renewal configuration with cron management
// - ssl_certificate_streaming.go: Real-time streaming execution for certbot operations
//
// All functionality has been preserved with 100% compatibility.
