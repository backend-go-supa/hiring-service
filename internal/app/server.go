package app

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/gosupa/go-telemetry"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/gosupa/hiring-service/internal/clients"
	"github.com/gosupa/hiring-service/internal/config"
	"github.com/gosupa/hiring-service/proto/hiring-service/gen"
)

// Server holds all application dependencies
type Server struct {
	gen.UnimplementedUserServiceServer

	Config    *config.Config
	Logger    *slog.Logger
	Clients   *Clients
	Telemetry *telemetry.Telemetry
}

// Clients holds all external service clients
type Clients struct {
	Kafka    *clients.KafkaClient
	ScyllaDB *clients.ScyllaDBClient
}

// NewServer creates a new Server instance with all dependencies
func NewServer(cfg *config.Config, logger *slog.Logger, tel *telemetry.Telemetry) (*Server, error) {
	// Initialize ScyllaDB client
	scyllaClient, err := clients.NewScyllaDBClient(cfg.ScyllaDB, logger)
	if err != nil {
		return nil, err
	}

	// Initialize Kafka consumer client with ScyllaDB dependency
	kafkaClient, err := clients.NewKafkaClient(cfg.Kafka, logger, scyllaClient)
	if err != nil {
		return nil, err
	}

	return &Server{
		Config:    cfg,
		Logger:    logger,
		Telemetry: tel,
		Clients: &Clients{
			Kafka:    kafkaClient,
			ScyllaDB: scyllaClient,
		},
	}, nil
}

// Close gracefully closes all clients and cleans up resources
func (s *Server) Close() error {
	s.Logger.Info("closing server resources")
	return nil
}

// ===== gRPC Interceptors =====

// LoggingInterceptor logs gRPC requests and responses
func (s *Server) LoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// Call the handler
		resp, err := handler(ctx, req)

		// Log the request
		duration := time.Since(start)
		code := codes.OK
		if err != nil {
			code = status.Code(err)
		}

		s.Logger.Debug("grpc request",
			slog.String("method", info.FullMethod),
			slog.Duration("duration", duration),
			slog.String("code", code.String()),
		)

		return resp, err
	}
}

// RecoveryInterceptor recovers from panics in gRPC handlers
func (s *Server) RecoveryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				stacktrace := string(debug.Stack())
				s.Logger.Error("panic recovered",
					slog.String("method", info.FullMethod),
					slog.Any("panic", r),
					slog.String("stacktrace", stacktrace),
				)
				err = status.Errorf(codes.Internal, "internal server error")
			}
		}()

		return handler(ctx, req)
	}
}
