// Package clients provides external service client implementations.
package clients

import (
	"context"
	"log/slog"
)

// ExampleClient defines the interface for external service interactions
type ExampleClient interface {
	// DoSomething performs an example operation
	DoSomething(ctx context.Context, input string) (string, error)
	// Close closes the client and cleans up resources
	Close() error
}

// exampleClient implements the ExampleClient interface
type exampleClient struct {
	baseURL string
	logger  *slog.Logger
}

// NewExampleClient creates a new example client
func NewExampleClient(baseURL string, logger *slog.Logger) ExampleClient {
	return &exampleClient{
		baseURL: baseURL,
		logger:  logger,
	}
}

// DoSomething is an example method that performs an operation
// This is a placeholder implementation
func (c *exampleClient) DoSomething(_ context.Context, input string) (string, error) {
	c.logger.Info("example client call",
		slog.String("url", c.baseURL),
		slog.String("input", input),
	)

	// Implement your external service calls here
	// Example: HTTP call, gRPC call, message queue, etc.

	return "processed: " + input, nil
}

// Close closes the client and cleans up resources
func (c *exampleClient) Close() error {
	c.logger.Info("closing example client")
	return nil
}
