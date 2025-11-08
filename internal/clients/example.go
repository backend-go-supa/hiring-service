package clients

import (
	"context"
	"log/slog"
)

// ExampleClient represents a client for an external service
type ExampleClient struct {
	baseURL string
	logger  *slog.Logger
}

// NewExampleClient creates a new example client
func NewExampleClient(baseURL string, logger *slog.Logger) *ExampleClient {
	return &ExampleClient{
		baseURL: baseURL,
		logger:  logger,
	}
}

// DoSomething is an example method for making external calls
func (c *ExampleClient) DoSomething(ctx context.Context) error {
	c.logger.Info("example client call", "url", c.baseURL)
	// Implement your external service calls here
	return nil
}

// Close closes the client and cleans up resources
func (c *ExampleClient) Close() error {
	c.logger.Info("closing example client")
	return nil
}
