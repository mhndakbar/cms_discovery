package domain

import "time"

type TokenService interface {
	// GenerateToken creates a signed JWT for a given user ID and role.
	GenerateToken(userID int64, role UserRole, expiresIn time.Duration) (string, error)

	// ParseToken validates a token and returns the user ID + role if valid.
	ParseToken(token string) (userID int64, role UserRole, err error)
}
