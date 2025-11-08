package services

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	apiv1 "github.com/gosupa/go-template/api/v1"
	"github.com/gosupa/go-template/internal/models"
)

// UserService implements the user service
type UserService struct {
	apiv1.UnimplementedUserServiceServer
	logger *slog.Logger
}

// NewUserService creates a new user service
func NewUserService(logger *slog.Logger) *UserService {
	return &UserService{
		logger: logger,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, req *apiv1.CreateUserRequest) (*apiv1.CreateUserResponse, error) {
	if req.Email == "" || req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "email and name are required")
	}

	// TODO: Implement database logic here
	// For now, return a mock user
	user := &apiv1.User{
		Id:        1,
		Email:     req.Email,
		Name:      req.Name,
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
	}

	s.logger.Info("user created", "email", req.Email)

	return &apiv1.CreateUserResponse{
		User: user,
	}, nil
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(ctx context.Context, req *apiv1.GetUserRequest) (*apiv1.GetUserResponse, error) {
	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID")
	}

	// TODO: Implement database lookup
	// For now, return a mock user
	user := &apiv1.User{
		Id:        req.Id,
		Email:     "user@example.com",
		Name:      "Example User",
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
	}

	return &apiv1.GetUserResponse{
		User: user,
	}, nil
}

// ListUsers retrieves all users
func (s *UserService) ListUsers(ctx context.Context, req *apiv1.ListUsersRequest) (*apiv1.ListUsersResponse, error) {
	// TODO: Implement database query with pagination
	// For now, return mock users
	users := []*apiv1.User{
		{
			Id:        1,
			Email:     "user1@example.com",
			Name:      "User One",
			CreatedAt: time.Now().Unix(),
			UpdatedAt: time.Now().Unix(),
		},
		{
			Id:        2,
			Email:     "user2@example.com",
			Name:      "User Two",
			CreatedAt: time.Now().Unix(),
			UpdatedAt: time.Now().Unix(),
		},
	}

	return &apiv1.ListUsersResponse{
		Users:      users,
		TotalCount: int32(len(users)),
	}, nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(ctx context.Context, req *apiv1.UpdateUserRequest) (*apiv1.UpdateUserResponse, error) {
	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID")
	}

	// TODO: Implement database update
	user := &apiv1.User{
		Id:        req.Id,
		Email:     req.Email,
		Name:      req.Name,
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
	}

	s.logger.Info("user updated", "id", req.Id)

	return &apiv1.UpdateUserResponse{
		User: user,
	}, nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(ctx context.Context, req *apiv1.DeleteUserRequest) (*apiv1.DeleteUserResponse, error) {
	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID")
	}

	// TODO: Implement database deletion

	s.logger.Info("user deleted", "id", req.Id)

	return &apiv1.DeleteUserResponse{
		Success: true,
	}, nil
}
