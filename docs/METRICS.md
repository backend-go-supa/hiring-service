# OpenTelemetry Metrics Guide

This guide explains how to emit and use custom metrics with OpenTelemetry in the go-template project.

## Overview

OpenTelemetry metrics provide observability into your application's behavior through:
- **Counters**: Track cumulative values (e.g., request count, errors)
- **Gauges**: Track current values (e.g., active connections, queue size)
- **Histograms**: Track distributions (e.g., request duration, response size)

The template includes a **simplified metrics API** that wraps OpenTelemetry primitives for cleaner code.

## Quick Start (Simplified API)

The easiest way to emit metrics is using the simplified API from `s.Telemetry.Metrics()`:

### 1. Counter - Track Events

```go
if s.Telemetry != nil && s.Telemetry.Metrics() != nil {
    m := s.Telemetry.Metrics()
    
    // Increment a counter with tags
    m.Counter(ctx, "user.create.requests", 1, 
        "operation", "create_user",
        "status", "success",
    )
}
```

### 2. Histogram - Track Distributions

```go
if s.Telemetry != nil && s.Telemetry.Metrics() != nil {
    m := s.Telemetry.Metrics()
    
    // Record a value (e.g., duration in milliseconds)
    m.Histogram(ctx, "user.create.duration", 42.5,
        "operation", "create_user",
    )
}
```

### 3. Timer - Automatic Duration Tracking

```go
if s.Telemetry != nil && s.Telemetry.Metrics() != nil {
    m := s.Telemetry.Metrics()
    
    // Automatically record duration when function returns
    defer m.Timer(ctx, "user.create.duration", 
        "operation", "create_user",
    )()
}
```

### 4. Gauge - Track Current Values

```go
if s.Telemetry != nil && s.Telemetry.Metrics() != nil {
    m := s.Telemetry.Metrics()
    
    // Add to gauge (can be positive or negative)
    m.Gauge(ctx, "database.connections.active", 1,
        "pool", "main",
    )
    
    // Later, decrement when connection closes
    m.Gauge(ctx, "database.connections.active", -1,
        "pool", "main",
    )
}
```

## Real Example (from user_handler.go)

Here's how metrics are used in the actual codebase:

```go
func (s *Server) CreateUser(ctx context.Context, req *gen.CreateUserRequest) (*gen.CreateUserResponse, error) {
    // Emit custom metrics if telemetry is enabled
    if s.Telemetry != nil && s.Telemetry.Metrics() != nil {
        m := s.Telemetry.Metrics()
        
        // Track request count
        m.Counter(ctx, "user.create.requests", 1, "operation", "create_user")
        
        // Track request duration (automatically measured on return)
        defer m.Timer(ctx, "user.create.duration", "operation", "create_user")()
    }
    
    // Your business logic here
    user := createUser(req)
    return &gen.CreateUserResponse{User: user}, nil
}
```

**That's it!** No imports, no instrument creation, no attribute building. Just 3 clean lines.

## Simplified API Reference

### Counter(ctx, name, value, tags...)
Increments a counter metric.

**Parameters:**
- `ctx`: Context
- `name`: Metric name (e.g., `"user.create.requests"`)
- `value`: Amount to add (typically `1`)
- `tags`: Key-value pairs (e.g., `"operation", "create_user", "status", "success"`)

**Example:**
```go
m.Counter(ctx, "requests.total", 1, "method", "POST", "endpoint", "/users")
```

### Histogram(ctx, name, value, tags...)
Records a value in a histogram.

**Parameters:**
- `ctx`: Context
- `name`: Metric name (e.g., `"request.duration"`)
- `value`: Measured value (e.g., `42.5` milliseconds)
- `tags`: Key-value pairs for attributes

**Example:**
```go
duration := float64(time.Since(start).Milliseconds())
m.Histogram(ctx, "request.duration", duration, "operation", "create_user")
```

### Timer(ctx, name, tags...) func()
Returns a function that records duration when called. Use with `defer`.

**Parameters:**
- `ctx`: Context
- `name`: Metric name (e.g., `"operation.duration"`)
- `tags`: Key-value pairs for attributes

**Returns:** Function to defer

**Example:**
```go
defer m.Timer(ctx, "database.query.duration", "query", "select_users")()
```

### Gauge(ctx, name, value, tags...)
Adds to a gauge (up/down counter).

**Parameters:**
- `ctx`: Context
- `name`: Metric name (e.g., `"connections.active"`)
- `value`: Delta (positive or negative, e.g., `1` or `-1`)
- `tags`: Key-value pairs for attributes

**Example:**
```go
// Connection opened
m.Gauge(ctx, "connections.active", 1, "pool", "main")

// Connection closed
m.Gauge(ctx, "connections.active", -1, "pool", "main")
```

## Metric Types

### Counter (Int64Counter / Float64Counter)
Monotonically increasing values. Use for counting events.

**Examples:**
- Number of requests received
- Total bytes processed
- Error count

### Gauge / UpDownCounter (Int64UpDownCounter)
Values that can go up and down. Use for tracking items in a collection.

**Examples:**
- Active connections
- Queue size
- Items in cache

### Histogram (Float64Histogram)
Distribution of values. Use for measuring latency, size, etc.

**Examples:**
- Request duration
- Response payload size
- Database query time

## Metric Naming Conventions

Follow OpenTelemetry semantic conventions:

### Format
```
<namespace>.<component>.<metric_name>
```

### Examples
- `user.create.requests` - User creation request count
- `user.create.duration` - User creation duration
- `database.query.duration` - Database query duration
- `http.client.request.duration` - HTTP client request duration
- `cache.hit.count` - Cache hit count
- `queue.size` - Queue size

### Units
Use standard units:
- Time: `ms` (milliseconds), `s` (seconds)
- Size: `By` (bytes), `KiBy` (kibibytes)
- Count: `{request}`, `{error}`, `{connection}`

## Tags / Attributes

Add context to metrics using tags (converted to OTEL attributes):

```go
// Multiple tags as variadic string pairs
m.Counter(ctx, "requests.total", 1, 
    "operation", "create_user",
    "status", "success",
    "user_type", "premium",
)
```

## Attributes (Labels)

Add context to metrics using attributes:

```go
counter.Add(ctx, 1, metric.WithAttributes(
    attribute.String("operation", "create_user"),
    attribute.String("status", "success"),
    attribute.String("user_type", "premium"),
    attribute.Int("team_id", 42),
))
```

**Common tags:**
- `operation` - Operation name
- `status` - success/error
- `error_type` - Error classification
- `service_name` - Service identifier
- `endpoint` - API endpoint

**Best practices:**
- Keep cardinality low (avoid unique IDs as tags)
- Use meaningful, consistent names
- Document your custom tags

## Advanced Usage

### Low-Level API (Direct OTEL)

If you need more control (custom descriptions, units, or instrument reuse), use the low-level API:

```go
meter := s.Telemetry.Meter("github.com/gosupa/go-template/internal/app")

counter, err := meter.Int64Counter(
    "user.create.requests",
    metric.WithDescription("Number of user creation requests"),
    metric.WithUnit("{request}"),
)
if err != nil {
    // Handle error
}

counter.Add(ctx, 1, metric.WithAttributes(
    attribute.String("operation", "create_user"),
    attribute.String("status", "success"),
))
```

The simplified API is recommended for most use cases. Use the low-level API when you need:
- Custom metric descriptions
- Custom units
- Instrument caching/reuse
- Observable gauges (async callbacks)

### Observable Gauge (Async)

For values that need to be observed asynchronously:

```go
meter := s.Telemetry.Meter("github.com/gosupa/go-template/internal/app")

gauge, err := meter.Int64ObservableGauge(
    "database.connections.active",
    metric.WithDescription("Number of active database connections"),
    metric.WithUnit("{connection}"),
)

_, err = meter.RegisterCallback(func(ctx context.Context, o metric.Observer) error {
    // Get current connection count
    activeConnections := db.Stats().OpenConnections
    o.ObserveInt64(gauge, int64(activeConnections), metric.WithAttributes(
        attribute.String("pool", "main"),
    ))
    return nil
}, gauge)
```

### Reusing Instruments

Create instruments once and reuse them:

```go
type Metrics struct {
    requestCounter   metric.Int64Counter
    durationHistogram metric.Float64Histogram
}

func NewMetrics(meter metric.Meter) (*Metrics, error) {
    requestCounter, err := meter.Int64Counter(
        "requests.total",
        metric.WithDescription("Total number of requests"),
        metric.WithUnit("{request}"),
    )
    if err != nil {
        return nil, err
    }
    
    durationHistogram, err := meter.Float64Histogram(
        "request.duration",
        metric.WithDescription("Request duration"),
        metric.WithUnit("ms"),
    )
    if err != nil {
        return nil, err
    }
    
    return &Metrics{
        requestCounter:   requestCounter,
        durationHistogram: durationHistogram,
    }, nil
}
```

## Viewing Metrics

### Local Development with Jaeger

Jaeger supports metrics viewing (in addition to traces):

1. Start Jaeger:
   ```bash
   make otel-up
   ```

2. Run your app:
   ```bash
   make run
   ```

3. Generate traffic:
   ```bash
   grpcurl -plaintext -d '{"email": "test@example.com", "name": "Test"}' \
     localhost:50051 go_template.v1.UserService/CreateUser
   ```

4. View metrics:
   - Jaeger UI: http://localhost:16686
   - Metrics are exported alongside traces

### Production Monitoring

Metrics are exported via OTLP and can be visualized with:

- **Prometheus + Grafana**: Industry-standard metrics stack
- **Datadog**: APM platform with metrics dashboard
- **New Relic**: Full observability platform
- **Grafana Cloud**: Hosted Grafana with Tempo/Mimir
- **Azure Monitor**: Microsoft's observability service
- **Google Cloud Monitoring**: GCP metrics platform

## Example Metrics

The template includes these example metrics:

| Metric Name | Type | Description | Attributes |
|-------------|------|-------------|------------|
| `user.create.requests` | Counter | User creation requests | `operation` |
| `user.create.duration` | Histogram | User creation duration (ms) | `operation` |
| `user.get.requests` | Counter | User retrieval requests | `operation` |

## Best Practices

### 1. Check Telemetry Availability
```go
if s.Telemetry != nil {
    // Emit metrics
}
```

### 2. Handle Errors Gracefully
```go
counter, err := meter.Int64Counter("requests.total")
if err != nil {
    s.Logger.Warn("failed to create counter", "error", err)
    return
}
```

### 3. Use Defer for Duration Tracking
```go
startTime := time.Now()
defer func() {
    duration := time.Since(startTime).Milliseconds()
    histogram.Record(ctx, float64(duration))
}()
```

### 4. Keep Cardinality Low
❌ **Bad** (unique user IDs):
```go
attribute.String("user_id", "12345678-1234-1234-1234-123456789abc")
```

✅ **Good** (user type):
```go
attribute.String("user_type", "premium")
```

### 5. Use Semantic Conventions
Follow [OpenTelemetry semantic conventions](https://opentelemetry.io/docs/specs/semconv/):
- HTTP: `http.method`, `http.status_code`, `http.route`
- Database: `db.system`, `db.operation`, `db.name`
- RPC: `rpc.system`, `rpc.service`, `rpc.method`

## Configuration

Metrics use the same OTLP configuration as traces:

```env
TELEMETRY_ENABLED=true
OTEL_EXPORTER_OTLP_ENDPOINT=localhost:4317
```

To disable metrics but keep traces, you can modify the code or use environment-based feature flags.

## Troubleshooting

### Metrics not appearing

1. **Check telemetry is enabled:**
   ```bash
   echo $TELEMETRY_ENABLED
   ```

2. **Verify OTLP endpoint:**
   ```bash
   nc -zv localhost 4317
   ```

3. **Check logs for errors:**
   ```bash
   make run 2>&1 | grep -i metric
   ```

### High cardinality warnings

If you see warnings about high cardinality:
- Reduce the number of unique attribute values
- Remove attributes with many unique values (e.g., user IDs)
- Aggregate data before creating metrics

### Performance impact

Metrics have minimal overhead:
- Counters: ~50-100ns per increment
- Histograms: ~100-200ns per recording
- Async export doesn't block requests

## Example: Complete Metrics Implementation

```go
package app

import (
    "context"
    "time"
    
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/metric"
)

type ServiceMetrics struct {
    requestCounter    metric.Int64Counter
    errorCounter      metric.Int64Counter
    durationHistogram metric.Float64Histogram
    activeRequests    metric.Int64UpDownCounter
}

func NewServiceMetrics(meter metric.Meter) (*ServiceMetrics, error) {
    requestCounter, err := meter.Int64Counter(
        "service.requests.total",
        metric.WithDescription("Total number of requests"),
        metric.WithUnit("{request}"),
    )
    if err != nil {
        return nil, err
    }
    
    errorCounter, err := meter.Int64Counter(
        "service.errors.total",
        metric.WithDescription("Total number of errors"),
        metric.WithUnit("{error}"),
    )
    if err != nil {
        return nil, err
    }
    
    durationHistogram, err := meter.Float64Histogram(
        "service.request.duration",
        metric.WithDescription("Request duration in milliseconds"),
        metric.WithUnit("ms"),
    )
    if err != nil {
        return nil, err
    }
    
    activeRequests, err := meter.Int64UpDownCounter(
        "service.requests.active",
        metric.WithDescription("Number of active requests"),
        metric.WithUnit("{request}"),
    )
    if err != nil {
        return nil, err
    }
    
    return &ServiceMetrics{
        requestCounter:    requestCounter,
        errorCounter:      errorCounter,
        durationHistogram: durationHistogram,
        activeRequests:    activeRequests,
    }, nil
}

func (m *ServiceMetrics) RecordRequest(ctx context.Context, operation string, duration time.Duration, err error) {
    attrs := metric.WithAttributes(
        attribute.String("operation", operation),
    )
    
    // Increment request counter
    m.requestCounter.Add(ctx, 1, attrs)
    
    // Record duration
    m.durationHistogram.Record(ctx, float64(duration.Milliseconds()), attrs)
    
    // Record error if present
    if err != nil {
        errorAttrs := metric.WithAttributes(
            attribute.String("operation", operation),
            attribute.String("error_type", err.Error()),
        )
        m.errorCounter.Add(ctx, 1, errorAttrs)
    }
}

// Usage
func (s *Server) CreateUser(ctx context.Context, req *gen.CreateUserRequest) (*gen.CreateUserResponse, error) {
    startTime := time.Now()
    
    // Track active requests
    if s.Telemetry != nil && s.metrics != nil {
        s.metrics.activeRequests.Add(ctx, 1)
        defer s.metrics.activeRequests.Add(ctx, -1)
    }
    
    // Business logic
    user, err := s.createUserInDB(ctx, req)
    
    // Record metrics
    if s.Telemetry != nil && s.metrics != nil {
        s.metrics.RecordRequest(ctx, "create_user", time.Since(startTime), err)
    }
    
    return user, err
}
```

## References

- [OpenTelemetry Metrics API](https://opentelemetry.io/docs/instrumentation/go/manual/#metrics)
- [OpenTelemetry Semantic Conventions](https://opentelemetry.io/docs/specs/semconv/)
- [Metric Naming Best Practices](https://opentelemetry.io/docs/specs/otel/metrics/api/#instrument-name-syntax)
- [Go Metrics SDK Documentation](https://pkg.go.dev/go.opentelemetry.io/otel/metric)

## Next Steps

1. **Add more metrics** to your handlers
2. **Create dashboards** in Grafana/Datadog
3. **Set up alerts** based on metric thresholds
4. **Implement SLIs/SLOs** using metrics
5. **Add business metrics** specific to your domain
