package clients

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"

	"github.com/gosupa/go-template/internal/config"
	"github.com/gosupa/go-template/internal/helper"
	// Import your protobuf event definitions
	// events "github.com/gosupa/schema-registry/proto/kafka/your_domain/gen"
)

// RetryableError indicates an error that should trigger a retry
type RetryableError struct {
	Err error
}

func (e *RetryableError) Error() string {
	return fmt.Sprintf("retryable error: %v", e.Err)
}

// NewRetryableError wraps an error as retryable
func NewRetryableError(err error) error {
	return &RetryableError{Err: err}
}

// IsRetryable checks if an error should trigger a retry
func IsRetryable(err error) bool {
	var retryableErr *RetryableError
	return errors.As(err, &retryableErr)
}

// KafkaClient handles Kafka consumer operations
type KafkaClient struct {
	readers  map[string]*kafka.Reader
	config   config.KafkaConfig
	logger   *slog.Logger
	handlers map[string]MessageHandler

	// Dependencies for message processing (customize based on your needs)
	// scyllaDB *ScyllaDBClient
	// redis    *RedisClient

	// Shutdown coordination
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// MessageHandler is a function that processes Kafka messages
type MessageHandler func(ctx context.Context, message []byte) error

// NewKafkaClient creates a new Kafka consumer client
func NewKafkaClient(cfg config.KafkaConfig, logger *slog.Logger, scyllaDB *ScyllaDBClient) (*KafkaClient, error) {
	logger.Info("Kafka consumer client initialized successfully",
		"brokers", cfg.Brokers,
		"group_id", cfg.GroupID,
	)

	client := &KafkaClient{
		readers:  make(map[string]*kafka.Reader),
		config:   cfg,
		logger:   logger,
		handlers: make(map[string]MessageHandler),
	}

	// Register handlers for all topics
	client.registerHandlers()

	return client, nil
}

// registerHandlers registers message handlers for each topic
func (c *KafkaClient) registerHandlers() {
	// Register your topic handlers here
	c.handlers["your_topic_1"] = c.HandleTopic1
	c.handlers["your_topic_2"] = c.HandleTopic2
	// Add more topics as needed

	c.logger.Info("registered all Kafka handlers",
		"topics", getTopicNames(c.handlers),
	)
}

// Start begins consuming messages from all registered topics
func (c *KafkaClient) Start(ctx context.Context) error {
	c.logger.Info("starting Kafka consumers", "topics", len(c.handlers))

	// Create a cancellable context for consumer goroutines
	consumerCtx, cancel := context.WithCancel(ctx)
	c.cancel = cancel

	// Configure SASL authentication if enabled
	var dialer *kafka.Dialer
	if c.config.SASLEnabled && c.config.Username != "" {
		mechanism := plain.Mechanism{
			Username: c.config.Username,
			Password: c.config.Password,
		}
		dialer = &kafka.Dialer{
			Timeout:       10 * time.Second,
			DualStack:     true,
			SASLMechanism: mechanism,
			TLS:           &tls.Config{}, // Enable TLS for secure connections (e.g., Confluent Cloud)
		}
		c.logger.Info("SASL authentication enabled for Kafka", "username", c.config.Username)
	} else {
		dialer = &kafka.Dialer{
			Timeout:   10 * time.Second,
			DualStack: true,
			TLS:       &tls.Config{}, // Enable TLS even if SASL is not used
		}
	}

	// Create a reader for each topic
	for topic, handler := range c.handlers {
		readerConfig := kafka.ReaderConfig{
			Brokers:               c.config.Brokers,
			GroupID:               c.config.GroupID,
			Topic:                 topic,
			MinBytes:              1e3,  // 1KB
			MaxBytes:              10e6, // 10MB
			SessionTimeout:        c.config.SessionTimeout,
			HeartbeatInterval:     c.config.HeartbeatInterval,
			CommitInterval:        c.config.CommitInterval,
			WatchPartitionChanges: true,
			Dialer:                dialer,
			StartOffset:           kafka.LastOffset,
		}

		reader := kafka.NewReader(readerConfig)
		c.readers[topic] = reader

		// Start consuming in a goroutine for each topic
		c.wg.Add(1)
		go func(t string, r *kafka.Reader, h MessageHandler) {
			defer func() {
				c.wg.Done()
				r.Close()
			}()
			c.consumeTopic(consumerCtx, t, r, h)
		}(topic, reader, handler)
	}

	return nil
}

// consumeTopic consumes messages from a specific topic
func (c *KafkaClient) consumeTopic(ctx context.Context, topic string, reader *kafka.Reader, handler MessageHandler) {
	c.logger.Info("started consuming topic", "topic", topic)

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("Kafka consumer context cancelled", "topic", topic)
			return
		default:
		}

		// Read message with context
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			// Check if context is cancelled (graceful shutdown)
			if ctx.Err() != nil {
				c.logger.Info("Kafka consumer context cancelled", "topic", topic)
				return
			}
			if errors.Is(err, io.EOF) {
				time.Sleep(1 * time.Second)
				continue
			}

			// Handle specific Kafka errors
			if errors.Is(err, context.Canceled) {
				c.logger.Info("context cancelled, stopping consumer", "topic", topic)
				return
			}

			// Authorization errors (e.g., ACL not configured)
			if isAuthorizationError(err) {
				c.logger.Warn("authorization error - check Kafka ACLs",
					"topic", topic,
					"error", err,
				)
				time.Sleep(30 * time.Second) // Backoff before retry
				continue
			}

			// Rebalance errors (normal during consumer group changes)
			if isRebalanceError(err) {
				c.logger.Info("consumer group rebalancing",
					"topic", topic,
					"error", err,
				)
				time.Sleep(1 * time.Second)
				continue
			}

			c.logger.Error("failed to fetch message",
				"topic", topic,
				"error", err,
			)
			time.Sleep(1 * time.Second)
			continue
		}

		// Process message with retry logic
		if err := c.processMessageWithRetry(ctx, topic, msg, handler); err != nil {
			c.logger.Error("failed to process message after retries",
				"topic", topic,
				"partition", msg.Partition,
				"offset", msg.Offset,
				"error", err,
			)
			continue
		}

		// Commit the message
		if err := reader.CommitMessages(ctx, msg); err != nil {
			c.logger.Error("failed to commit message",
				"topic", topic,
				"partition", msg.Partition,
				"offset", msg.Offset,
				"error", err,
			)
		}
	}
}

// processMessageWithRetry processes a message with exponential backoff retry
func (c *KafkaClient) processMessageWithRetry(ctx context.Context, topic string, msg kafka.Message, handler MessageHandler) error {
	maxRetries := 3
	baseDelay := 1 * time.Second

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := handler(ctx, msg.Value)
		if err == nil {
			c.logger.Debug("successfully processed message",
				"topic", topic,
				"partition", msg.Partition,
				"offset", msg.Offset,
				"attempts", attempt,
			)
			return nil
		}

		// Check if error is retryable
		if !IsRetryable(err) {
			c.logger.Error("non-retryable error, skipping message",
				"topic", topic,
				"partition", msg.Partition,
				"offset", msg.Offset,
				"error", err,
			)
			return err // Don't retry
		}

		// Exponential backoff
		if attempt < maxRetries {
			delay := baseDelay * time.Duration(1<<uint(attempt-1))
			c.logger.Warn("retrying message processing",
				"topic", topic,
				"partition", msg.Partition,
				"offset", msg.Offset,
				"attempt", attempt,
				"max_retries", maxRetries,
				"delay", delay,
				"error", err,
			)
			time.Sleep(delay)
		}
	}

	return fmt.Errorf("max retries exceeded")
}

// Close closes all Kafka readers with graceful shutdown
func (c *KafkaClient) Close() error {
	c.logger.Info("shutting down Kafka consumers...")
	c.cancel()
	c.wg.Wait()

	c.logger.Info("Kafka consumer closed")
	return nil
}

// Example message handlers - customize for your topics

// HandleTopic1 processes messages from topic_1
func (c *KafkaClient) HandleTopic1(ctx context.Context, message []byte) error {
	// Example: Unmarshal protobuf event
	// event := &events.YourEvent{}
	// if err := proto.Unmarshal(message, event); err != nil {
	// 	return fmt.Errorf("failed to unmarshal message: %w", err) // Non-retryable
	// }

	// c.logger.Debug("processing topic_1 event",
	// 	"event_id", event.Id,
	// 	"user_id", event.UserId,
	// )

	// TODO: Process the event
	// Example: Insert into database
	// if err := c.scyllaDB.InsertEntity(event.Id, event.UserId); err != nil {
	// 	return NewRetryableError(fmt.Errorf("failed to insert entity: %w", err))
	// }

	return nil
}

// HandleTopic2 processes messages from topic_2
func (c *KafkaClient) HandleTopic2(ctx context.Context, message []byte) error {
	// Similar to HandleTopic1, customize for your event type
	return nil
}

// Helper functions

func getTopicNames(handlers map[string]MessageHandler) []string {
	topics := make([]string, 0, len(handlers))
	for topic := range handlers {
		topics = append(topics, topic)
	}
	return topics
}

func isAuthorizationError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return helper.Contains(errStr, "Group Authorization Failed") ||
		helper.Contains(errStr, "Topic Authorization Failed") ||
		helper.Contains(errStr, "authorization")
}

func isRebalanceError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return helper.Contains(errStr, "rebalance") ||
		helper.Contains(errStr, "RebalanceInProgress") ||
		helper.Contains(errStr, "NOT_COORDINATOR_FOR_GROUP")
}
