# Helm Charts

This directory contains Helm charts for deploying the gRPC Go Template microservice to Kubernetes.

## Prerequisites

- Kubernetes 1.24+
- Helm 3.8+
- kubectl configured to communicate with your cluster

## Chart Structure

```
charts/
└── go-template/
    ├── Chart.yaml              # Chart metadata
    ├── values.yaml             # Default values
    ├── values-dev.yaml         # Development environment values
    ├── values-prod.yaml        # Production environment values
    └── templates/              # Kubernetes manifest templates
        ├── deployment.yaml
        ├── service.yaml
        ├── serviceaccount.yaml
        ├── configmap.yaml
        ├── hpa.yaml
        ├── pdb.yaml
        └── servicemonitor.yaml
```

## Installation

### Development Environment

Deploy to development environment:

```bash
helm install go-template-dev ./charts/go-template \
  --namespace dev \
  --create-namespace \
  --values ./charts/go-template/values-dev.yaml \
  --set image.tag=latest
```

### Production Environment

Deploy to production environment:

```bash
helm install go-template-prod ./charts/go-template \
  --namespace prod \
  --create-namespace \
  --values ./charts/go-template/values-prod.yaml \
  --set image.tag=v1.0.0
```

## Upgrading

### Development

```bash
helm upgrade go-template-dev ./charts/go-template \
  --namespace dev \
  --values ./charts/go-template/values-dev.yaml \
  --set image.tag=latest
```

### Production

```bash
helm upgrade go-template-prod ./charts/go-template \
  --namespace prod \
  --values ./charts/go-template/values-prod.yaml \
  --set image.tag=v1.0.1
```

## Uninstalling

```bash
# Development
helm uninstall go-template-dev --namespace dev

# Production
helm uninstall go-template-prod --namespace prod
```

## Configuration

### Key Configuration Values

| Parameter | Description | Default |
|-----------|-------------|---------|
| `replicaCount` | Number of replicas | `2` |
| `image.repository` | Image repository | `gosupa/go-template` |
| `image.tag` | Image tag | `""` (uses appVersion) |
| `image.pullPolicy` | Image pull policy | `IfNotPresent` |
| `service.type` | Kubernetes service type | `ClusterIP` |
| `service.port` | gRPC service port | `50051` |
| `resources.limits.cpu` | CPU limit | `500m` |
| `resources.limits.memory` | Memory limit | `512Mi` |
| `autoscaling.enabled` | Enable HPA | `false` |
| `app.env` | Application environment | `development` |
| `log.level` | Log level | `info` |

### Environment-Specific Configurations

#### Development (`values-dev.yaml`)
- Single replica for cost savings
- Debug logging enabled
- Text format logs for easier reading
- Lower resource limits
- No autoscaling
- No pod disruption budget

#### Production (`values-prod.yaml`)
- 3 replicas minimum for high availability
- Autoscaling enabled (3-10 replicas)
- JSON structured logging
- Higher resource limits
- Pod disruption budget enabled
- Pod anti-affinity rules
- Prometheus ServiceMonitor enabled

## Testing the Deployment

After deployment, test the service:

```bash
# Forward the gRPC port
kubectl port-forward -n dev svc/go-template-dev 50051:50051

# Test the user service (requires grpcurl)
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext -d '{"email": "test@example.com", "name": "Test User"}' \
  localhost:50051 go_template.v1.UserService/CreateUser
```

## Monitoring

### Health Checks

The chart includes Kubernetes liveness and readiness probes using gRPC native probes:

- **Liveness Probe**: Checks if the service is alive
- **Readiness Probe**: Checks if the service is ready to accept traffic

### Prometheus Monitoring

Enable ServiceMonitor for Prometheus scraping in production:

```yaml
serviceMonitor:
  enabled: true
  interval: 30s
```

## Customization

### Adding Environment Variables

Add custom environment variables:

```bash
helm upgrade go-template-dev ./charts/go-template \
  --set env[0].name=CUSTOM_VAR \
  --set env[0].value=custom-value
```

Or in a values file:

```yaml
env:
  - name: CUSTOM_VAR
    value: "custom-value"
  - name: API_KEY
    valueFrom:
      secretKeyRef:
        name: api-secrets
        key: key
```

### Adding Secrets

```yaml
secrets:
  - name: DATABASE_PASSWORD
    valueFrom:
      secretKeyRef:
        name: db-secrets
        key: password
```

### Custom Resource Limits

```bash
helm upgrade go-template-dev ./charts/go-template \
  --set resources.limits.cpu=1000m \
  --set resources.limits.memory=1Gi
```

## Troubleshooting

### Check pod status

```bash
kubectl get pods -n dev -l app.kubernetes.io/name=go-template
```

### View logs

```bash
kubectl logs -n dev -l app.kubernetes.io/name=go-template --tail=100 -f
```

### Describe deployment

```bash
kubectl describe deployment -n dev go-template-dev
```

### Check events

```bash
kubectl get events -n dev --sort-by='.lastTimestamp'
```

## CI/CD Integration

Example GitHub Actions workflow snippet:

```yaml
- name: Deploy to Kubernetes
  run: |
    helm upgrade --install go-template-${{ env.ENVIRONMENT }} \
      ./charts/go-template \
      --namespace ${{ env.ENVIRONMENT }} \
      --create-namespace \
      --values ./charts/go-template/values-${{ env.ENVIRONMENT }}.yaml \
      --set image.tag=${{ github.sha }} \
      --wait \
      --timeout 5m
```

## Best Practices

1. **Always specify image tags** - Never use `latest` in production
2. **Use resource limits** - Prevent resource exhaustion
3. **Enable PDB in production** - Ensure availability during updates
4. **Use pod anti-affinity** - Distribute pods across nodes
5. **Enable monitoring** - Use ServiceMonitor for observability
6. **Test in dev first** - Always deploy to dev before production
7. **Use secrets management** - Never hardcode sensitive values
