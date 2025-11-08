package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	apiv1 "github.com/gosupa/go-template/api/v1"
	"github.com/gosupa/go-template/internal/config"
	"github.com/gosupa/go-template/internal/grpc"
	"github.com/gosupa/go-template/internal/logger"
	"github.com/gosupa/go-template/internal/services"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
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

	// Initialize gRPC server
	grpcServer := grpc.New(grpc.Config{
		Port:   fmt.Sprintf("%d", cfg.App.Port),
		Logger: appLogger.Logger,
	})

	// Initialize and register services
	healthService := services.NewHealthService(appLogger.Logger)
	userService := services.NewUserService(appLogger.Logger)

	apiv1.RegisterHealthServiceServer(grpcServer.GRPCServer(), healthService)
	apiv1.RegisterUserServiceServer(grpcServer.GRPCServer(), userService)

	// Start server in a goroutine
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- grpcServer.Start()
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
		grpcServer.Stop()
		appLogger.Info("server stopped gracefully")
	}

	return nil
}
