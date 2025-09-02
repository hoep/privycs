# Privycs Enterprise VPN Management Platform - Helm Chart

This Helm chart deploys the Privycs Enterprise VPN Management Platform on Kubernetes with production-ready configurations including zero-trust security, service mesh, and comprehensive observability.

## Prerequisites

- Kubernetes 1.24+
- Helm 3.8+
- Istio 1.17+ (optional, for service mesh)
- Cert-Manager (for TLS certificates)

## Architecture

Privycs consists of 9 microservices:

- **api-gateway**: Central routing, authentication, rate limiting
- **user-service**: User management, MFA, RBAC
- **security-service**: Zero-trust policies, firewall rules
- **orchestrator-service**: Multi-protocol VPN orchestration
- **monitoring-service**: Real-time metrics and alerting
- **analytics-service**: Traffic analysis and reporting
- **notification-service**: Multi-channel notifications
- **worker-service**: Background job processing
- **agent-registry**: Distributed agent management

## Quick Start

### Add Helm Repository

```bash
# Add required Helm repositories
helm repo add bitnami https://charts.bitnami.com/bitnami
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo add grafana https://grafana.github.io/helm-charts
helm repo add jaegertracing https://jaegertracing.github.io/helm-charts
helm repo update
```

### Install with Default Values

```bash
# Create namespace
kubectl create namespace privycs

# Install Privycs
helm install privycs ./deployments/helm-chart/privycs \
  --namespace privycs \
  --wait --timeout=10m
```

### Install with Custom Values

```bash
# Create custom values file
cp values.yaml custom-values.yaml

# Edit custom-values.yaml with your configuration

# Install with custom values
helm install privycs ./deployments/helm-chart/privycs \
  --namespace privycs \
  --values custom-values.yaml \
  --wait --timeout=10m
```

## Configuration

### Key Configuration Options

| Parameter | Description | Default |
|-----------|-------------|---------|
| `global.imageRegistry` | Global container registry | `""` |
| `image.registry` | Image registry for Privycs services | `privycs` |
| `image.tag` | Image tag | `v0.1.4` |
| `postgresql.enabled` | Enable PostgreSQL | `true` |
| `redis.enabled` | Enable Redis | `true` |
| `serviceMesh.istio.enabled` | Enable Istio service mesh | `false` |
| `monitoring.prometheus.enabled` | Enable Prometheus | `true` |
| `monitoring.grafana.enabled` | Enable Grafana | `true` |

### Service Configuration

Each service can be configured independently:

```yaml
apiGateway:
  enabled: true
  replicaCount: 3
  resources:
    requests:
      cpu: 250m
      memory: 256Mi
    limits:
      cpu: 500m
      memory: 512Mi
  autoscaling:
    enabled: true
    minReplicas: 3
    maxReplicas: 10
```

### Security Configuration

```yaml
security:
  podSecurityPolicy:
    enabled: true
  networkPolicy:
    enabled: true
  rbac:
    enabled: true
  secrets:
    encryption:
      enabled: true
```

### Service Mesh (Istio)

```yaml
serviceMesh:
  istio:
    enabled: true
    mTLS:
      mode: STRICT
```

## Advanced Configuration

### High Availability Setup

```yaml
# Enable HA for critical services
apiGateway:
  replicaCount: 3
  autoscaling:
    enabled: true
    minReplicas: 3
    maxReplicas: 10

postgresql:
  enabled: true
  primary:
    persistence:
      enabled: true
      size: 100Gi
  readReplicas:
    replicaCount: 2
```

### Production Security

```yaml
security:
  podSecurityPolicy:
    enabled: true
  networkPolicy:
    enabled: true
  rbac:
    enabled: true
    
serviceMesh:
  istio:
    enabled: true
    mTLS:
      mode: STRICT

ingress:
  enabled: true
  annotations:
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
  tls:
    - secretName: privycs-tls
      hosts:
        - privycs.yourdomain.com
```

### Resource Management

```yaml
# Resource limits per service
resources:
  limits:
    cpu: 500m
    memory: 512Mi
  requests:
    cpu: 250m
    memory: 256Mi

# Cluster resource quotas
resourceQuota:
  enabled: true
  hard:
    requests.cpu: "8"
    requests.memory: "16Gi"
    limits.cpu: "16"
    limits.memory: "32Gi"
```

## Operations

### Upgrade

```bash
# Upgrade to newer version
helm upgrade privycs ./deployments/helm-chart/privycs \
  --namespace privycs \
  --values custom-values.yaml
```

### Backup

```bash
# Backup PostgreSQL
kubectl exec -n privycs privycs-postgresql-0 -- \
  pg_dump -U privycs privycs > backup.sql
```

### Monitoring

Access monitoring interfaces:

```bash
# Port forward to Grafana
kubectl port-forward -n privycs svc/privycs-grafana 3000:80

# Port forward to Prometheus
kubectl port-forward -n privycs svc/privycs-prometheus-server 9090:80
```

### Troubleshooting

```bash
# Check pod status
kubectl get pods -n privycs

# Check service logs
kubectl logs -n privycs deployment/privycs-api-gateway -f

# Check service mesh status (if enabled)
istioctl proxy-status -n privycs
```

## Security Considerations

1. **mTLS**: All inter-service communication is encrypted
2. **Network Policies**: Micro-segmentation with least-privilege access
3. **Pod Security**: Non-root containers with read-only filesystems
4. **RBAC**: Role-based access control for all components
5. **Secret Management**: Encrypted secrets with rotation capability

## Performance Optimization

1. **Resource Limits**: Properly sized containers (< 100MB each)
2. **Horizontal Scaling**: Auto-scaling based on CPU/memory usage
3. **Connection Pooling**: Database and Redis connection pooling
4. **Caching**: Multi-layer caching with Redis
5. **Load Balancing**: Intelligent traffic distribution

## Support

For issues and questions:
- GitHub: https://github.com/hoep/privycs
- Documentation: https://docs.privycs.com