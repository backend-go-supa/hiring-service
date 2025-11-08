# OpenTelemetry - Usage Examples

This document provides practical examples of using OpenTelemetry in the go-template project.

## Table of Contents
- [Basic Usage](#basic-usage)
- [Local Development](#local-development)
- [Production Deployment](#production-deployment)
- [Custom Instrumentation](#custom-instrumentation)
- [Configuration Examples](#configuration-examples)

## Basic Usage

### 1. Start with Default Settings

The application works out-of-the-box with sensible defaults:

```bash
# Just run the application
go run cmd/app/main.go
```

Traces will attempt to connect to `localhost:4317` (default OTLP endpoint).

### 2. View Application Logs

When telemetry initializes, you'll see:

```json
{
  "time": "2025-11-08T19:16:52.741732+05:30",
  "level": "INFO",
  "msg": "telemetry initialized",
  "service": "go-template",
  "version": "1.0.0",
  "endpoint": "localhost:4317"
}
```

This confirms OpenTelemetry is active and sending traces.

## Local Development

### Complete Local Setup

1. **Start Jaeger (tracing backend):**
   ```bash
   make otel-up
   ```

2. **Run your application:**
   ```bash
   make run
   ```

3. **Make gRPC requests** (using grpcurl or your client):
   ```bash
   # Install grpcurl if needed
   go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
   
   # Create a user
   grpcurl -plaintext \
     -d '{"email": "user@example.com", "name": "Test User"}' \
     localhost:50051 \
     go_template.v1.UserService/CreateUser
   ```

4. **View traces in Jaeger UI:**
   ```bash
   open http://localhost:16686
   ```
   - Select "go-template" from the Service dropdown
   - Click "Find Traces"
   - Click on a trace to see details

5. **Stop Jaeger when done:**
   ```bash
   make otel-down
   ```

### Example: Trace a Complete User Workflow

```bash
# 1. Start infrastructure
make otel-up

# 2. Start app in one terminal
make run

# 3. In another terminal, create multiple requests
grpcurl -plaintext -d '{"email": "alice@example.com", "name": "Alice"}' \
  localhost:50051 go_template.v1.UserService/CreateUser

grpcurl -plaintext -d '{"id": 1}' \
  localhost:50051 go_template.v1.UserService/GetUser

grpcurl -plaintext -d '{"page": 1, "page_size": 10}' \
  localhost:50051 go_template.v1.UserService/ListUsers

# 4. View traces in Jaeger
open http://localhost:16686
```

Each request creates a trace showing:
- Request duration
- RPC method called
- Success/error status
- Service and version

## Production Deployment

### Kubernetes with Helm

1. **Ensure OTEL Collector is running in your cluster:**
   ```bash
   kubectl get pods -n observability
   ```

2. **Deploy with default production settings:**
   ```bash
   helm install go-template ./charts/go-template \
     -f charts/go-template/values-prod.yaml \
     --namespace your-namespace
   ```

3. **Or customize the OTLP endpoint:**
   ```bash
   helm install go-template ./charts/go-template \
     -f charts/go-template/values-prod.yaml \
     --set telemetry.otlpEndpoint=your-collector.observability.svc.cluster.local:4317 \
     --namespace your-namespace
   ```

4. **Verify telemetry is working:**
   ```bash
   # Check logs
   kubectl logs -n your-namespace deployment/go-template | grep telemetry
   
   # Expected output:
   # {"level":"INFO","msg":"telemetry initialized","service":"go-template",...}
   ```

### Disable Telemetry in Production

If needed, disable telemetry without redeploying:

```bash
helm upgrade go-template ./charts/go-template \
  --reuse-values \
  --set telemetry.enabled=false
```

## Custom Instrumentation

Beyond automatic gRPC tracing, you can add custom spans.

### Example: Add Span to Business Logic

Edit `internal/app/user_handler.go`:

```go
package app

import (
    "context"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/codes"
    gen "github.com/gosupa/go-template/proto/go-template/gen"
)

func (s *Server) CreateUser(ctx context.Context, req *gen.CreateUserRequest) (*gen.CreateUserResponse, error) {
    // Start a custom span
    tracer := s.telemetry.Tracer()
    ctx, span := tracer.Start(ctx, "create-user-business-logic")
    defer span.End()
    
    // Add custom attributes
    span.SetAttributes(
        attribute.String("user.email", req.Email),
        attribute.String("user.name", req.Name),
    )
    
    // Your business logic here
    user := &gen.User{
        Id:    1,
        Email: req.Email,
        Name:  req.Name,
    }
    
    // Record success
    span.SetAttributes(attribute.Int64("user.id", user.Id))
    
    return &gen.CreateUserResponse{User: user}, nil
}
```

### Example: Trace Database Operations

If you add database code later:

```go
func (s *Server) getUserFromDB(ctx context.Context, userID int64) (*models.User, error) {
    tracer := s.telemetry.Tracer()
    ctx, span := tracer.Start(ctx, "db.get_user")
    defer span.End()
    
    span.SetAttributes(
        attribute.String("db.system", "postgresql"),
        attribute.String("db.operation", "SELECT"),
        attribute.Int64("db.user_id", userID),
    )
    
    // Database query here
    user, err := s.db.GetUserByID(ctx, userID)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, "failed to get user")
        return nil, err
    }
    
    span.SetStatus(codes.Ok, "user retrieved")
    return user, nil
}
```

### Example: Trace External API Calls

Edit `internal/clients/example.go`:

```go
func (c *exampleClient) FetchData(ctx context.Context, id string) ([]byte, error) {
    tracer := c.telemetry.Tracer()
    ctx, span := tracer.Start(ctx, "external-api.fetch-data")
    defer span.End()
    
    span.SetAttributes(
        attribute.String("http.method", "GET"),
        attribute.String("http.url", c.baseURL+"/data/"+id),
        attribute.String("resource.id", id),
    )
    
    // Make HTTP request
    resp, err := c.httpClient.Get(c.baseURL + "/data/" + id)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, "request failed")
        return nil, err
    }
    defer resp.Body.Close()
    
    span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))
    
    // Read body
    data, err := io.ReadAll(resp.Body)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, "failed to read response")
        return nil, err
    }
    
    span.SetStatus(codes.Ok, "data fetched")
    return data, nil
}
```

## Configuration Examples

### Environment Variables

#### Development
```bash
# .env
APP_NAME=go-template
APP_ENV=development
APP_PORT=50051

LOG_LEVEL=debug
LOG_FORMAT=text

TELEMETRY_ENABLED=true
TELEMETRY_SERVICE_NAME=go-template
TELEMETRY_SERVICE_VERSION=1.0.0
OTEL_EXPORTER_OTLP_ENDPOINT=localhost:4317
```

#### Production
```bash
# .env.prod
APP_NAME=go-template
APP_ENV=production
APP_PORT=50051

LOG_LEVEL=info
LOG_FORMAT=json

TELEMETRY_ENABLED=true
TELEMETRY_SERVICE_NAME=go-template
TELEMETRY_SERVICE_VERSION=2.1.0
OTEL_EXPORTER_OTLP_ENDPOINT=otel-collector.observability.svc.cluster.local:4317
```

#### Telemetry Disabled
```bash
TELEMETRY_ENABLED=false
# Other OTEL variables ignored when disabled
```

### Helm Values

#### Custom Backend (Grafana Tempo)
```yaml
# values-tempo.yaml
telemetry:
  enabled: true
  serviceName: go-template
  serviceVersion: "1.0.0"
  otlpEndpoint: "tempo-distributor.observability.svc.cluster.local:4317"
```

#### Development Environment
```yaml
# values-dev.yaml
telemetry:
  enabled: true
  serviceName: go-template-dev
  serviceVersion: "0.0.1-dev"
  otlpEndpoint: "jaeger-collector.dev.svc.cluster.local:4317"

log:
  level: debug
  format: text
```

## Testing Traces

### Using Docker Compose

```bash
# 1. Start complete stack
docker-compose -f docker-compose.otel.yaml up -d

# 2. Check services are running
docker ps

# Expected output:
# jaeger          - Jaeger all-in-one
# otel-collector  - OpenTelemetry Collector

# 3. Run application
make run

# 4. Generate some traffic
for i in {1..10}; do
  grpcurl -plaintext \
    -d "{\"email\": \"user$i@example.com\", \"name\": \"User $i\"}" \
    localhost:50051 go_template.v1.UserService/CreateUser
done

# 5. View traces
open http://localhost:16686

# 6. Cleanup
make otel-down
```

### Trace Verification Checklist

When viewing traces in Jaeger, verify:

- ✅ Service name: "go-template"
- ✅ Operation name: RPC method (e.g., "CreateUser")
- ✅ Tags include:
  - `rpc.system: grpc`
  - `rpc.service: go_template.v1.UserService`
  - `rpc.method: CreateUser`
  - `net.peer.name: <client-address>`
- ✅ Status: OK (for successful requests)
- ✅ Duration: reasonable time (< 100ms for mock data)

## Advanced Usage

### Change Sampling Rate

Edit `internal/telemetry/telemetry.go`:

```go
tp := trace.NewTracerProvider(
    trace.WithBatcher(exp),
    trace.WithResource(res),
    // Sample 10% of traces
    trace.WithSampler(trace.ParentBased(trace.TraceIDRatioBased(0.1))),
)
```

### Add Baggage (Cross-service Context)

```go
import (
    "go.opentelemetry.io/otel/baggage"
)

func (s *Server) CreateUser(ctx context.Context, req *gen.CreateUserRequest) (*gen.CreateUserResponse, error) {
    // Add baggage
    member, _ := baggage.NewMember("user.type", "premium")
    bag, _ := baggage.New(member)
    ctx = baggage.ContextWithBaggage(ctx, bag)
    
    // Baggage is now propagated to downstream services
    // ...
}
```

### Export to Multiple Backends

Edit `internal/telemetry/telemetry.go` to add multiple exporters:

```go
// Create OTLP exporter
otlpExp, err := otlptracegrpc.New(ctx, /*...*/)

// Create console exporter for debugging
consoleExp, err := stdouttrace.New(stdouttrace.WithPrettyPrint())

// Use both
tp := trace.NewTracerProvider(
    trace.WithBatcher(otlpExp),
    trace.WithSyncer(consoleExp), // Sync for immediate console output
    trace.WithResource(res),
)
```

## Troubleshooting Examples

### No traces appearing

```bash
# 1. Check telemetry is enabled
echo $TELEMETRY_ENABLED

# 2. Check OTLP endpoint
echo $OTEL_EXPORTER_OTLP_ENDPOINT

# 3. Test endpoint connectivity
nc -zv localhost 4317

# 4. Check application logs
make run 2>&1 | grep telemetry

# Expected: "telemetry initialized"
```

### Connection refused

```bash
# Ensure Jaeger is running
docker ps | grep jaeger

# If not running, start it
make otel-up

# Verify port is listening
lsof -i :4317
```

## Summary

This guide covers:
- ✅ Basic usage for getting started
- ✅ Local development workflow
- ✅ Production deployment with Helm
- ✅ Custom instrumentation examples
- ✅ Configuration for various scenarios
- ✅ Testing and verification
- ✅ Troubleshooting common issues

For more details, see:
- Architecture and concepts: `docs/TELEMETRY.md`
- Implementation details: `docs/OTEL_IMPLEMENTATION.md`
- Verification: `docs/OTEL_CHECKLIST.md`
