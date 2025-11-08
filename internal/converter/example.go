// Package converter provides data transformation functions between different representations.
package converter

import (
	"time"

	"github.com/gosupa/go-template/internal/models"
	"github.com/gosupa/go-template/proto/go-template/gen"
)

// UserToProto converts a domain User model to a protobuf User message
func UserToProto(user *models.User) *gen.User {
	if user == nil {
		return nil
	}

	return &gen.User{
		Id:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt.Unix(),
		UpdatedAt: user.UpdatedAt.Unix(),
	}
}

// ProtoToUser converts a protobuf User message to a domain User model
func ProtoToUser(protoUser *gen.User) *models.User {
	if protoUser == nil {
		return nil
	}

	return &models.User{
		ID:        protoUser.Id,
		Email:     protoUser.Email,
		Name:      protoUser.Name,
		CreatedAt: time.Unix(protoUser.CreatedAt, 0),
		UpdatedAt: time.Unix(protoUser.UpdatedAt, 0),
	}
}

// UsersToProto converts a slice of domain User models to protobuf User messages
func UsersToProto(users []*models.User) []*gen.User {
	if users == nil {
		return nil
	}

	protoUsers := make([]*gen.User, len(users))
	for i, user := range users {
		protoUsers[i] = UserToProto(user)
	}

	return protoUsers
}

// CreateUserRequestToModel converts a CreateUserRequest to model fields
func CreateUserRequestToModel(req *gen.CreateUserRequest) *models.User {
	if req == nil {
		return nil
	}

	now := time.Now()
	return &models.User{
		Email:     req.Email,
		Name:      req.Name,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// UpdateUserRequestToModel converts an UpdateUserRequest to model fields
func UpdateUserRequestToModel(req *gen.UpdateUserRequest) *models.User {
	if req == nil {
		return nil
	}

	return &models.User{
		ID:        req.Id,
		Email:     req.Email,
		Name:      req.Name,
		UpdatedAt: time.Now(),
	}
}
