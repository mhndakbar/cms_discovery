package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/mhndakbar/cms-discovery/internal/domain"
)

type PasswordComparer interface {
	Hash(plain string) (string, error)
	Compare(hash, plain string) error
}

type TokenIssuer interface {
	GenerateToken(userID int64, role domain.UserRole, expiresInSeconds int64) (string, error)
}

type UserService struct {
	repo     domain.UserRepository
	password PasswordComparer
	tokens   domain.TokenService
}

func NewUserService(r domain.UserRepository, pw PasswordComparer, tk domain.TokenService) *UserService {
	return &UserService{repo: r, password: pw, tokens: tk}
}

func (u *UserService) Register(ctx context.Context, email, plainPassword string, role domain.UserRole) (int64, error) {
	if !validEmail(email) {
		return 0, errors.New("invalid email")
	}

	if len(plainPassword) < 6 {
		return 0, errors.New("password must be at least 6 characters long")
	}

	if role != domain.UserRoleAdmin && role != domain.UserRoleEditor {
		return 0, errors.New("invalid role")
	}

	hash, err := u.password.Hash(plainPassword)
	if err != nil {
		return 0, err
	}

	return u.repo.Create(ctx, &domain.User{
		Email:        strings.ToLower(strings.TrimSpace(email)),
		PasswordHash: hash,
		Role:         role,
	})
}

func (u *UserService) Login(ctx context.Context, email, plainPassword string, ttlSeconds int64) (string, error) {
	user, err := u.repo.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return "", err
	}

	if err := u.password.Compare(user.PasswordHash, plainPassword); err != nil {
		return "", errors.New("invalid credentials")
	}

	return u.tokens.GenerateToken(user.ID, user.Role, secondsToDuration(ttlSeconds))
}

func (u *UserService) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	if id <= 0 {
		return nil, errors.New("user id is required")
	}
	return u.repo.GetByID(ctx, id)
}

func validEmail(s string) bool {
	s = strings.TrimSpace(s)
	return strings.Contains(s, "@") && strings.Contains(s, ".")
}

func secondsToDuration(n int64) (d time.Duration) {
	return time.Duration(n) * time.Second
}
