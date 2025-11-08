# OpenTelemetry (OTEL) Integration Guide

This document describes the OpenTelemetry integration in the go-template project.

## Overview

OpenTelemetry provides comprehensive observability for your gRPC microservices:
- **Distributed Tracing**: Automatically captures traces for all gRPC requests
- **Custom Metrics**: Emit counters, histograms, and gauges for business logic
- **Standards-Based**: Uses W3C Trace Context and OTLP protocol

## Architecture

```
┌─────────────┐      OTLP/gRPC      ┌──────────────────┐
│             │     (port 4317)     │                  │
│  gRPC App   ├────────────────────►│  OTEL Collector  │
│  + Traces   │                     │  (or Jaeger)     │
│  + Metrics  │                     │                  │
└─────────────┘                     └────────┬─────────┘
                                             │
                                             ▼
                                    ┌─────────────────┐
                                    │   Jaeger UI     │
                                    │  (port 16686)   │
                                    │  Traces+Metrics │
                                    └─────────────────┘
```

## Components

### 1. Telemetry Package (`internal/telemetry/`)

#### `telemetry.go`
- **New()**: Initializes OpenTelemetry with:
  - OTLP trace exporter (gRPC)
  - OTLP metric exporter (gRPC)
  - Tracer provider with batch span processor
  - Meter provider with periodic reader
  - W3C Trace Context propagation
  - Resource attributes (service name, version, environment)
  
- **Shutdown()**: Gracefully shuts down telemetry (traces + metrics)
  
- **Tracer()**: Returns tracer for manual instrumentation

- **Meter()**: Returns meter for custom metrics

#### `grpc.go`
- **UnaryServerInterceptor()**: Automatic gRPC tracing
  - Extracts trace context from incoming metadata
  - Creates spans for each RPC call
  - Records RPC attributes (method, peer address)
  - Records errors and status codes
  - Injects trace context for propagation

### 2. Configuration

Environment variables in `.env`:

```env
# Separate flags for traces and metrics
TELEMETRY_TRACES_ENABLED=false                # Distributed tracing (requires endpoint)
TELEMETRY_METRICS_ENABLED=true                # Custom metrics (no dependencies)
TELEMETRY_SERVICE_NAME=go-template            # Service name in traces
TELEMETRY_SERVICE_VERSION=1.0.0               # Service version
TELEMETRY_ENDPOINT=localhost:4317             # OTLP endpoint
```

**Why separate flags?**
- **Traces**: Require external OTLP endpoint (Jaeger, Tempo). Disabled by default in dev.
- **Metrics**: Run in-memory, no external dependencies. Safe to enable always.

### 3. Integration Points

#### `cmd/app/main.go`
- Initializes telemetry on startup
- Adds OTEL interceptor to gRPC server (when enabled)
- Gracefully shuts down telemetry on exit

#### `internal/config/config.go`
- Loads telemetry configuration
- Provides defaults for missing values

## Quick Start

### Local Development with Jaeger

1. **Start Jaeger (with built-in OTLP receiver):**
   ```bash
   make otel-up
   ```

2. **Run your gRPC service:**
   ```bash
   make run
   ```

3. **Make gRPC calls** (generates traces)

4. **View traces in Jaeger UI:**
   - Open http://localhost:16686
   - Select `go-template` from the service dropdown
   - View distributed traces

5. **Stop Jaeger:**
   ```bash
   make otel-down
   ```

## Trace Information

Each gRPC call generates a span with:

### Span Attributes
- `rpc.system`: "grpc"
- `rpc.service`: Service name (e.g., "go_template.v1.UserService")
- `rpc.method`: Method name (e.g., "CreateUser")
- `net.peer.name`: Client address

### Span Status
- Success: Status OK
- Error: Status ERROR with error message

### Resource Attributes
- `service.name`: From TELEMETRY_SERVICE_NAME
- `service.version`: From TELEMETRY_SERVICE_VERSION
- `deployment.environment`: From APP_ENV

## Kubernetes Deployment

The Helm charts include telemetry configuration:

### values.yaml
```yaml
telemetry:
  enabled: true
  serviceName: go-template
  serviceVersion: "1.0.0"
  otlpEndpoint: "otel-collector.observability.svc.cluster.local:4317"
```

The OTLP endpoint should point to your cluster's OpenTelemetry collector.

## Supported Backends

The OTLP exporter works with any OTLP-compatible backend:

- **Jaeger** - Open source tracing (recommended for local dev)
- **Grafana Tempo** - High-scale distributed tracing
- **Honeycomb** - Observability platform
- **Datadog** - APM and monitoring
- **New Relic** - Full-stack observability
- **Lightstep** - Observability platform
- **Azure Monitor** - Microsoft's observability service
- **Google Cloud Trace** - GCP tracing

## Advanced Configuration

### Sampling

By default, all traces are sampled. To adjust sampling:

Edit `internal/telemetry/telemetry.go`:

```go
tp := trace.NewTracerProvider(
    trace.WithBatcher(exp),
    trace.WithResource(res),
    trace.WithSampler(trace.ParentBased(trace.TraceIDRatioBased(0.5))), // 50% sampling
)
```

### Manual Instrumentation

For custom spans beyond automatic gRPC tracing:

```go
import (
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/trace"
)

func someFunction(ctx context.Context, tel *telemetry.Telemetry) {
    tracer := tel.Tracer()
    ctx, span := tracer.Start(ctx, "custom-operation")
    defer span.End()
    
    // Add attributes
    span.SetAttributes(
        attribute.String("custom.key", "value"),
        attribute.Int("item.count", 42),
    )
    
    // Your code here
    
    // Record errors if any
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
    }
}
```

## Troubleshooting

### No traces appearing in Jaeger

1. Check traces are enabled: `TELEMETRY_TRACES_ENABLED=true`
2. Verify OTLP endpoint is correct: `TELEMETRY_ENDPOINT=localhost:4317`
3. Check Jaeger is running: `docker ps`
4. View logs for errors: `make otel-logs`

### Connection refused to OTLP endpoint

- Ensure Jaeger/collector is running
- Check firewall settings
- Verify the endpoint address and port

### High cardinality issues

If you see too many unique trace IDs:
- Reduce sampling rate
- Filter sensitive attributes
- Configure collector sampling

## Performance Impact

OpenTelemetry is designed for production use:

- **Low overhead**: ~5-10% latency increase
- **Async export**: Traces exported in background
- **Batch processing**: Spans batched before export
- **Resource limits**: Memory limiter in collector prevents OOM

## Security Considerations

- **No sensitive data in spans**: Avoid logging passwords, tokens, etc.
- **TLS for production**: Use secure OTLP endpoints in production
- **Access control**: Restrict access to Jaeger/tracing backend
- **Data retention**: Configure appropriate trace retention policies

## References

- [OpenTelemetry Go SDK](https://opentelemetry.io/docs/instrumentation/go/)
- [OTLP Specification](https://opentelemetry.io/docs/reference/specification/protocol/otlp/)
- [Jaeger Documentation](https://www.jaegertracing.io/docs/)
- [W3C Trace Context](https://www.w3.org/TR/trace-context/)

## Next Steps

1. **Add metrics**: Extend telemetry with OTEL metrics
2. **Add logs**: Integrate OTEL logging
3. **Custom instrumentation**: Add business-specific spans
4. **Alerts**: Set up alerts based on trace data
5. **SLOs**: Define and monitor service level objectives
