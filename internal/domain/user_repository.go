package domain

import "context"

type UserRepository interface {
	// Create a new user and return its ID
	Create(ctx context.Context, user *User) (int64, error)

	// Get a user by email (for login)
	GetByEmail(ctx context.Context, email string) (*User, error)

	// Get a user by ID
	GetByID(ctx context.Context, id int64) (*User, error)
}
