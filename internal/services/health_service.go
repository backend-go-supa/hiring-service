package services

import (
	"context"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	apiv1 "github.com/gosupa/go-template/api/v1"
)

// HealthService implements the health check service
type HealthService struct {
	apiv1.UnimplementedHealthServiceServer
	logger *slog.Logger
}

// NewHealthService creates a new health service
func NewHealthService(logger *slog.Logger) *HealthService {
	return &HealthService{
		logger: logger,
	}
}

// Check returns the health status of the service
func (s *HealthService) Check(ctx context.Context, req *emptypb.Empty) (*apiv1.HealthCheckResponse, error) {
	return &apiv1.HealthCheckResponse{
		Status:  "ok",
		Message: "Service is healthy",
	}, nil
}

// Ready returns the readiness status of the service
func (s *HealthService) Ready(ctx context.Context, req *emptypb.Empty) (*apiv1.ReadyCheckResponse, error) {
	// Check dependencies here (database, cache, etc.)
	dependencies := map[string]bool{
		// "database": true,
		// "cache": true,
	}

	return &apiv1.ReadyCheckResponse{
		Status:       "ready",
		Message:      "Service is ready",
		Dependencies: dependencies,
	}, nil
}
