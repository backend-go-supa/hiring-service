package grpc

import (
	"log/slog"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// Server represents the gRPC server
type Server struct {
	server *grpc.Server
	logger *slog.Logger
	port   string
}

// Config holds server configuration
type Config struct {
	Port   string
	Logger *slog.Logger
}

// New creates a new gRPC server
func New(cfg Config) *Server {
	// Create gRPC server with interceptors (middleware)
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			LoggingInterceptor(cfg.Logger),
			RecoveryInterceptor(cfg.Logger),
		),
	)

	// Enable reflection for development (allows tools like grpcurl to work)
	reflection.Register(grpcServer)

	return &Server{
		server: grpcServer,
		logger: cfg.Logger,
		port:   cfg.Port,
	}
}

// GRPCServer returns the underlying gRPC server for service registration
func (s *Server) GRPCServer() *grpc.Server {
	return s.server
}

// Start starts the gRPC server
func (s *Server) Start() error {
	lis, err := net.Listen("tcp", ":"+s.port)
	if err != nil {
		return err
	}

	s.logger.Info("gRPC server starting", "port", s.port)
	return s.server.Serve(lis)
}

// Stop gracefully stops the gRPC server
func (s *Server) Stop() {
	s.logger.Info("gRPC server stopping")
	s.server.GracefulStop()
}
