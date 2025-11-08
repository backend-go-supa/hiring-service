package telemetry

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
)

// Config holds telemetry configuration
type Config struct {
	ServiceName    string
	ServiceVersion string
	Environment    string
	TracesEnabled  bool
	MetricsEnabled bool
	Endpoint       string
	BatchSize      int
	ExportInterval time.Duration
}

// Telemetry holds OpenTelemetry providers
type Telemetry struct {
	tracerProvider *sdktrace.TracerProvider
	meterProvider  *sdkmetric.MeterProvider
	metrics        *Metrics
	logger         *slog.Logger
}

// New creates a new telemetry instance with OpenTelemetry
// Exports traces and metrics to a single endpoint (e.g., Jaeger, OTEL Collector)
func New(ctx context.Context, cfg Config, logger *slog.Logger) (*Telemetry, error) {
	// If both traces and metrics are disabled, return minimal telemetry
	if !cfg.TracesEnabled && !cfg.MetricsEnabled {
		logger.Info("telemetry disabled (traces and metrics)")
		return &Telemetry{
			logger:  logger,
			metrics: NewMetrics(nil),
		}, nil
	}

	// Create resource with service information
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(cfg.ServiceName),
			semconv.ServiceVersionKey.String(cfg.ServiceVersion),
			semconv.DeploymentEnvironmentKey.String(cfg.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	var tracerProvider *sdktrace.TracerProvider
	var meterProvider *sdkmetric.MeterProvider
	var metrics *Metrics

	// Initialize traces if enabled
	if cfg.TracesEnabled {
		// Create OTLP trace exporter (simple gRPC export to endpoint)
		traceExporter, err := otlptracegrpc.New(
			ctx,
			otlptracegrpc.WithEndpoint(cfg.Endpoint),
			otlptracegrpc.WithInsecure(), // Use WithTLSCredentials in production
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create trace exporter: %w", err)
		}

		// Create tracer provider with batch processor
		batchOptions := []sdktrace.BatchSpanProcessorOption{}
		if cfg.BatchSize > 0 {
			batchOptions = append(batchOptions, sdktrace.WithMaxExportBatchSize(cfg.BatchSize))
		}
		if cfg.ExportInterval > 0 {
			batchOptions = append(batchOptions, sdktrace.WithBatchTimeout(cfg.ExportInterval))
		}

		tracerProvider = sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(traceExporter, batchOptions...),
			sdktrace.WithResource(res),
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
		)

		// Set global tracer provider
		otel.SetTracerProvider(tracerProvider)

		// Set global propagator for context propagation (W3C Trace Context)
		otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		))

		logger.Info("traces enabled", "endpoint", cfg.Endpoint)
	}

	// Initialize metrics if enabled
	if cfg.MetricsEnabled {
		// Create OTLP metric exporter (simple gRPC export to endpoint)
		metricExporter, err := otlpmetricgrpc.New(
			ctx,
			otlpmetricgrpc.WithEndpoint(cfg.Endpoint),
			otlpmetricgrpc.WithInsecure(), // Use WithTLSCredentials in production
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create metric exporter: %w", err)
		}

		// Create meter provider with periodic reader
		readerOptions := []sdkmetric.PeriodicReaderOption{}
		if cfg.ExportInterval > 0 {
			readerOptions = append(readerOptions, sdkmetric.WithInterval(cfg.ExportInterval))
		}

		meterProvider = sdkmetric.NewMeterProvider(
			sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter, readerOptions...)),
			sdkmetric.WithResource(res),
		)

		// Set global meter provider
		otel.SetMeterProvider(meterProvider)

		// Create metrics helper
		meter := meterProvider.Meter(cfg.ServiceName)
		metrics = NewMetrics(meter)

		logger.Info("metrics enabled", "endpoint", cfg.Endpoint)
	} else {
		// Metrics disabled, use no-op
		metrics = NewMetrics(nil)
	}

	logger.Info("telemetry initialized",
		"service", cfg.ServiceName,
		"version", cfg.ServiceVersion,
		"traces", cfg.TracesEnabled,
		"metrics", cfg.MetricsEnabled,
		"endpoint", cfg.Endpoint,
	)

	return &Telemetry{
		tracerProvider: tracerProvider,
		meterProvider:  meterProvider,
		metrics:        metrics,
		logger:         logger,
	}, nil
}

// Shutdown gracefully shuts down telemetry providers
func (t *Telemetry) Shutdown(ctx context.Context) error {
	if t.tracerProvider == nil && t.meterProvider == nil {
		return nil
	}

	t.logger.Info("shutting down telemetry")

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var err error
	if t.tracerProvider != nil {
		if shutdownErr := t.tracerProvider.Shutdown(ctx); shutdownErr != nil {
			err = fmt.Errorf("failed to shutdown tracer provider: %w", shutdownErr)
		}
	}

	if t.meterProvider != nil {
		if shutdownErr := t.meterProvider.Shutdown(ctx); shutdownErr != nil {
			if err != nil {
				err = fmt.Errorf("%w; failed to shutdown meter provider: %w", err, shutdownErr)
			} else {
				err = fmt.Errorf("failed to shutdown meter provider: %w", shutdownErr)
			}
		}
	}

	return err
}

// Tracer returns a tracer for the given name
func (t *Telemetry) Tracer(name string) trace.Tracer {
	return otel.Tracer(name)
}

// Meter returns a meter for the given name
func (t *Telemetry) Meter(name string) metric.Meter {
	return otel.Meter(name)
}

// Metrics returns the metrics helper for simplified metric emission
// Always returns a valid Metrics instance (initialized in New())
// Safe to call without nil checks - metric methods no-op when disabled
func (t *Telemetry) Metrics() *Metrics {
	return t.metrics
}
