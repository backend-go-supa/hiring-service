package models

import "time"

// User represents a user in the database
type User struct {
	ID        int64     `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// CreateUserParams represents parameters for creating a user
type CreateUserParams struct {
	Email string
	Name  string
}

// UpdateUserParams represents parameters for updating a user
type UpdateUserParams struct {
	ID    int64
	Email *string
	Name  *string
}
