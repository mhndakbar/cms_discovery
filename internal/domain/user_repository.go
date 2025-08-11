package domain

type UserRepository interface {
	// Create a new user and return its ID
	Create(user *User) (int64, error)

	// Get a user by email (for login)
	GetByEmail(email string) (*User, error)

	// Get a user by ID
	GetByID(id int64) (*User, error)
}
