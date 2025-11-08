package telemetry

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Metrics provides a simple API for emitting custom metrics
// Handles nil cases internally - safe to call even when telemetry is disabled
type Metrics struct {
	meter metric.Meter
}

// NewMetrics creates a new Metrics instance
func NewMetrics(meter metric.Meter) *Metrics {
	return &Metrics{
		meter: meter,
	}
}

// Counter increments a counter metric
// name: metric name (e.g., "user.create.requests")
// value: amount to increment (typically 1)
// tags: key-value pairs for attributes (e.g., "operation", "create_user")
// Safe to call even when metrics are disabled - no-ops silently
func (m *Metrics) Counter(ctx context.Context, name string, value int64, tags ...string) {
	if m == nil || m.meter == nil {
		return
	}

	counter, err := m.meter.Int64Counter(name)
	if err != nil {
		return
	}

	attrs := parseTagsToAttributes(tags)
	counter.Add(ctx, value, metric.WithAttributes(attrs...))
}

// Histogram records a value in a histogram metric
// name: metric name (e.g., "user.create.duration")
// value: measured value (e.g., duration in milliseconds)
// tags: key-value pairs for attributes
// Safe to call even when metrics are disabled - no-ops silently
func (m *Metrics) Histogram(ctx context.Context, name string, value float64, tags ...string) {
	if m == nil || m.meter == nil {
		return
	}

	histogram, err := m.meter.Float64Histogram(name)
	if err != nil {
		return
	}

	attrs := parseTagsToAttributes(tags)
	histogram.Record(ctx, value, metric.WithAttributes(attrs...))
}

// Gauge records a gauge value (up/down counter)
// name: metric name (e.g., "database.connections.active")
// value: current value (can be positive or negative delta)
// tags: key-value pairs for attributes
// Safe to call even when metrics are disabled - no-ops silently
func (m *Metrics) Gauge(ctx context.Context, name string, value int64, tags ...string) {
	if m == nil || m.meter == nil {
		return
	}

	gauge, err := m.meter.Int64UpDownCounter(name)
	if err != nil {
		return
	}

	attrs := parseTagsToAttributes(tags)
	gauge.Add(ctx, value, metric.WithAttributes(attrs...))
}

// Timer is a helper for measuring duration
// Returns a function that should be deferred to record the duration
// name: metric name (e.g., "user.create.duration")
// tags: key-value pairs for attributes
// Safe to call even when metrics are disabled - no-ops silently
//
// Example usage:
//
//	defer m.Timer(ctx, "user.create.duration", "operation", "create_user")()
func (m *Metrics) Timer(ctx context.Context, name string, tags ...string) func() {
	if m == nil || m.meter == nil {
		return func() {}
	}

	start := time.Now()
	return func() {
		duration := float64(time.Since(start).Milliseconds())
		m.Histogram(ctx, name, duration, tags...)
	}
}

// parseTagsToAttributes converts variadic string pairs to OTEL attributes
// Input: "key1", "value1", "key2", "value2", ...
// Output: []attribute.KeyValue
func parseTagsToAttributes(tags []string) []attribute.KeyValue {
	if len(tags) == 0 {
		return nil
	}

	attrs := make([]attribute.KeyValue, 0, len(tags)/2)
	for i := 0; i < len(tags)-1; i += 2 {
		key := tags[i]
		value := tags[i+1]
		attrs = append(attrs, attribute.String(key, value))
	}
	return attrs
}
