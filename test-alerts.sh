#!/bin/bash

# Test Alert System Integration
echo "Testing Alert System Database Integration"
echo "========================================="

# Create a test alert
echo -e "\n1. Creating test critical alert..."
curl -X POST http://localhost:8090/api/v1/alerts/create \
  -H "Content-Type: application/json" \
  -d '{
    "alert_id": "test_001",
    "alert_type": "cpu_usage",
    "severity": "critical",
    "category": "system",
    "title": "Critical CPU Usage",
    "message": "CPU usage is at 92.5% (threshold: 90%)",
    "metric_value": 92.5,
    "threshold_value": 90,
    "hostname": "privycs-dev",
    "actions_available": [{"label": "View Processes", "action": "view_processes"}]
  }'

echo -e "\n\n2. Creating test warning alert..."
curl -X POST http://localhost:8090/api/v1/alerts/create \
  -H "Content-Type: application/json" \
  -d '{
    "alert_id": "test_002",
    "alert_type": "memory_usage",
    "severity": "warning",
    "category": "system",
    "title": "High Memory Usage",
    "message": "Memory usage is at 87% (threshold: 85%)",
    "metric_value": 87,
    "threshold_value": 85,
    "hostname": "privycs-dev"
  }'

echo -e "\n\n3. Getting active alerts..."
curl -X GET http://localhost:8090/api/v1/alerts/active

echo -e "\n\n4. Getting alert statistics..."
curl -X GET http://localhost:8090/api/v1/alerts/statistics

echo -e "\n\n5. Getting alert history (last 24 hours)..."
curl -X GET "http://localhost:8090/api/v1/alerts/history?hours=24"

echo -e "\n\n6. Acknowledging first alert..."
curl -X POST http://localhost:8090/api/v1/alerts/acknowledge \
  -H "Content-Type: application/json" \
  -d '{
    "alert_id": "test_001",
    "acknowledged_by": "admin"
  }'

echo -e "\n\n7. Resolving second alert..."
curl -X POST http://localhost:8090/api/v1/alerts/resolve \
  -H "Content-Type: application/json" \
  -d '{
    "alert_id": "test_002",
    "method": "manual",
    "resolved_by": "admin"
  }'

echo -e "\n\n8. Checking database directly..."
psql -U privycs -d privycs -c "SELECT alert_id, severity, title, resolved, created_at FROM system_alerts_history ORDER BY created_at DESC LIMIT 5;"

echo -e "\nTest complete!"
