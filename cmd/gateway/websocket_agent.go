package main

// WebSocket Agent Management
// All WebSocket agent functionality has been modularized into focused components:
//
// websocket_connection_handler.go - Connection lifecycle management  
// websocket_message_router.go - Message routing and processing
// websocket_auth_handler.go - Authentication and authorization
// websocket_metrics_handler.go - Metrics processing and buffering
// websocket_frontend_forwarder.go - Frontend client forwarding
// websocket_metrics_calculator.go - Metric calculations and formatting
// websocket_special_handlers.go - Special message type handlers
// websocket_wireguard_sync.go - WireGuard interface synchronization
//
// This modular architecture improves maintainability while preserving
// all existing WebSocket agent communication functionality.