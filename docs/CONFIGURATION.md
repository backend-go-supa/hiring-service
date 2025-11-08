# Configuration Management

## Overview

This project uses **environment-based configuration** with `.env` files for managing settings across different environments (development, staging, production).

## Environment Files

### File Hierarchy (Priority Order)

Configuration files are loaded in the following order, with later files overriding earlier ones:

1. **`.env`** (Base) - Committed to git, contains sensible defaults
2. **`.env.local`** (Local Override) - Gitignored, for developer-specific settings
3. **`.env.{environment}`** (Environment) - Committed to git, environment-specific settings

### Available Environment Files

- **`.env.development`** - Local development settings
  - Debug logging enabled
  - Text-formatted logs for readability
  - Local Jaeger endpoint for telemetry
  - Fast export intervals for immediate feedback

- **`.env.production`** - Production settings
  - JSON logging only
  - Production OTLP collector endpoint
  - Optimized batch sizes for performance
  - Comments for secrets (use env vars/secrets manager)

- **`.env.local`** - Personal overrides (gitignored)
  - Use for custom ports, local database URLs, etc.
  - Never committed to git
  - Useful for team members with different local setups

### Example Usage

#### Development (Default)
```bash
# No APP_ENV needed, defaults to development
go run cmd/app/main.go
```

#### Production
```bash
APP_ENV=production go run cmd/app/main.go
```

#### Using .env.local for Personal Settings
```bash
# Create .env.local (gitignored)
cat > .env.local << EOF
APP_PORT=50052
LOG_LEVEL=debug
TELEMETRY_ENABLED=false
EOF

# Now run - your local settings override everything
go run cmd/app/main.go
```

## Configuration Structure

### AppConfig
- `APP_NAME` - Application name
- `APP_ENV` - Environment (development/staging/production)
- `APP_PORT` - gRPC server port
- `APP_HOST` - Server bind address
- `SHUTDOWN_TIMEOUT` - Graceful shutdown timeout

### LogConfig
- `LOG_LEVEL` - Logging level (debug/info/warn/error)
- `LOG_FORMAT` - Log format (json/text)

### TelemetryConfig
- `TELEMETRY_ENABLED` - Enable/disable OpenTelemetry
- `TELEMETRY_SERVICE_NAME` - Service name for traces/metrics
- `TELEMETRY_SERVICE_VERSION` - Service version
- `TELEMETRY_ENDPOINT` - OTLP gRPC endpoint
- `TELEMETRY_BATCH_SIZE` - Batch size for export
- `TELEMETRY_EXPORT_INTERVAL` - Export interval (e.g., "5s")

## Best Practices

### Development
✅ Use `.env.development` for team-wide dev defaults  
✅ Use `.env.local` for personal overrides  
✅ Keep text logs for readability  
✅ Enable debug logging  

### Production
✅ Use JSON logs only  
✅ Never commit secrets - use env vars or secrets manager  
✅ Optimize batch sizes and intervals  
✅ Point to production OTLP collector/endpoint  

### Security
❌ **Never commit** `.env.local` (already in `.gitignore`)  
❌ **Never commit** real secrets to `.env.production`  
✅ Use placeholders in committed files: `API_KEY=${API_KEY}`  
✅ Set real secrets via K8s secrets, AWS Secrets Manager, etc.  

## Docker & Kubernetes

### Docker
```dockerfile
# In Dockerfile
ENV APP_ENV=production
# Or pass at runtime
docker run -e APP_ENV=production myapp
```

### Kubernetes
```yaml
# Use ConfigMaps for non-sensitive config
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
data:
  APP_ENV: "production"
  LOG_LEVEL: "info"

---
# Use Secrets for sensitive data
apiVersion: v1
kind: Secret
metadata:
  name: app-secrets
type: Opaque
stringData:
  TELEMETRY_ENDPOINT: "otel-collector.monitoring.svc.cluster.local:4317"
```

## Implementation

The configuration loading logic is in `internal/config/config.go`:

```go
func Load() (*Config, error) {
    // Get environment
    env := os.Getenv("APP_ENV")
    if env == "" {
        env = "development"
    }

    // Load in priority order
    _ = godotenv.Load(".env")              // Base
    _ = godotenv.Load(".env.local")         // Local overrides
    _ = godotenv.Load(".env." + env)        // Environment-specific
    
    // Build config from environment variables
    // ...
}
```

This approach:
- ✅ Works locally and in containers
- ✅ Supports multiple environments
- ✅ Allows personal overrides
- ✅ Compatible with 12-factor app principles
- ✅ No code changes needed between environments
