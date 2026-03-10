// Package main is the entry point for the gRPC server application.
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/gosupa/go-telemetry"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/gosupa/hiring-service/internal/app"
	"github.com/gosupa/hiring-service/internal/config"
	"github.com/gosupa/hiring-service/internal/logger"
	"github.com/gosupa/hiring-service/proto/hiring-service/gen"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize logger
	appLogger := logger.NewLogger(cfg.Log.Level, cfg.Log.Format)
	appLogger.Info("starting gRPC server",
		"name", cfg.App.Name,
		"env", cfg.App.Env,
		"port", cfg.App.Port,
	)

	// Initialize telemetry (OpenTelemetry)
	tel, err := telemetry.InitTelemetry(ctx, appLogger.Logger)
	if err != nil {
		return fmt.Errorf("failed to initialize telemetry: %w", err)
	}
	defer func() {
		if err := tel.Shutdown(ctx); err != nil {
			appLogger.Error("failed to shutdown telemetry", "error", err)
		}
	}()

	// Initialize application server with all dependencies
	appServer, err := app.NewServer(cfg, appLogger.Logger, tel)
	if err != nil {
		return fmt.Errorf("failed to initialize server: %w", err)
	}
	defer func() {
		if err := appServer.Close(); err != nil {
			appLogger.Error("failed to close server", "error", err)
		}
	}()

	// Create gRPC server with interceptors
	interceptors := []grpc.UnaryServerInterceptor{
		appServer.RecoveryInterceptor(),
	}

	if cfg.Kafka.Enabled {
		err = appServer.Clients.Kafka.Start(ctx)
		if err != nil {
			return fmt.Errorf("failed to start Kafka consumers: %w", err)
		}
	} else {
		appLogger.Warn("Kafka consumers disabled - service will not process Kafka events")
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(interceptors...),
		tel.GRPCMiddleware(),
	)

	// Enable gRPC reflection for development tools
	reflection.Register(grpcServer)

	// Register health check service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus("hiring-service", grpc_health_v1.HealthCheckResponse_SERVING)

	// Register services
	gen.RegisterUserServiceServer(grpcServer, appServer)

	// Start server in a goroutine
	addr := fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	appLogger.Info("gRPC server listening", "address", addr)

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- grpcServer.Serve(lis)
	}()

	// Listen for shutdown signals
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Block until we receive a signal or an error
	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)
	case sig := <-shutdown:
		appLogger.Info("shutdown signal received", "signal", sig.String())
		grpcServer.GracefulStop()
		appLogger.Info("server stopped gracefully")
	}

	return nil
}
