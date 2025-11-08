package app

import (
	"context"

	"github.com/gosupa/go-template/proto/go-template/gen"
)

// ===== User Service Methods =====

// CreateUser creates a new user
func (s *Server) CreateUser(ctx context.Context, req *gen.CreateUserRequest) (*gen.CreateUserResponse, error) {
	s.Logger.Info(
		"creating user",
		"name", req.GetName(),
		"email", req.GetEmail(),
	)

	// Emit custom metrics if telemetry is enabled
	if s.Telemetry != nil && s.Telemetry.Metrics() != nil {
		m := s.Telemetry.Metrics()

		// Track request count
		m.Counter(ctx, "user.create.requests", 1, "operation", "create_user")

		// Track request duration
		defer m.Timer(ctx, "user.create.duration", "operation", "create_user")()
	}

	// TODO: Implement actual user creation logic
	// For now, return a mock response
	user := &gen.User{
		Id:    123,
		Name:  req.GetName(),
		Email: req.GetEmail(),
	}

	return &gen.CreateUserResponse{
		User: user,
	}, nil
}

// GetUser retrieves a user by ID
func (s *Server) GetUser(ctx context.Context, req *gen.GetUserRequest) (*gen.GetUserResponse, error) {
	s.Logger.Info("getting user", "id", req.GetId())

	// Emit custom metrics if telemetry is enabled
	if s.Telemetry != nil && s.Telemetry.Metrics() != nil {
		m := s.Telemetry.Metrics()
		m.Counter(ctx, "user.get.requests", 1, "operation", "get_user")
	}

	// TODO: Implement actual user retrieval logic
	// For now, return a mock response
	user := &gen.User{
		Id:    req.GetId(),
		Name:  "John Doe",
		Email: "john@example.com",
	}

	return &gen.GetUserResponse{
		User: user,
	}, nil
}

// ListUsers retrieves a list of users
func (s *Server) ListUsers(ctx context.Context, req *gen.ListUsersRequest) (*gen.ListUsersResponse, error) {
	s.Logger.Info(
		"listing users",
		"page_size", req.GetPageSize(),
		"page_number", req.GetPageNumber(),
	)

	// TODO: Implement actual user listing logic
	// For now, return mock responses
	users := []*gen.User{
		{
			Id:    1,
			Name:  "John Doe",
			Email: "john@example.com",
		},
		{
			Id:    2,
			Name:  "Jane Smith",
			Email: "jane@example.com",
		},
	}

	return &gen.ListUsersResponse{
		Users:      users,
		TotalCount: int32(len(users)),
	}, nil
}

// UpdateUser updates an existing user
func (s *Server) UpdateUser(ctx context.Context, req *gen.UpdateUserRequest) (*gen.UpdateUserResponse, error) {
	s.Logger.Info(
		"updating user",
		"id", req.GetId(),
		"name", req.GetName(),
		"email", req.GetEmail(),
	)

	// TODO: Implement actual user update logic
	// For now, return a mock response
	user := &gen.User{
		Id:    req.GetId(),
		Name:  req.GetName(),
		Email: req.GetEmail(),
	}

	return &gen.UpdateUserResponse{
		User: user,
	}, nil
}

// DeleteUser deletes a user by ID
func (s *Server) DeleteUser(ctx context.Context, req *gen.DeleteUserRequest) (*gen.DeleteUserResponse, error) {
	s.Logger.Info("deleting user", "id", req.GetId())

	// TODO: Implement actual user deletion logic
	// For now, return success
	return &gen.DeleteUserResponse{
		Success: true,
	}, nil
}
