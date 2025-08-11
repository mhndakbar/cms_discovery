package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mhndakbar/cms-discovery/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) (int64, error) {
	args := m.Called(ctx, user)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

type MockPasswordComparer struct {
	mock.Mock
}

func (m *MockPasswordComparer) Hash(plain string) (string, error) {
	args := m.Called(plain)
	return args.String(0), args.Error(1)
}

func (m *MockPasswordComparer) Compare(hash, plain string) error {
	args := m.Called(hash, plain)
	return args.Error(0)
}

type MockTokenService struct {
	mock.Mock
}

func (m *MockTokenService) GenerateToken(userID int64, role domain.UserRole, expiresIn time.Duration) (string, error) {
	args := m.Called(userID, role, expiresIn)
	return args.String(0), args.Error(1)
}

func (m *MockTokenService) ParseToken(token string) (int64, domain.UserRole, error) {
	args := m.Called(token)
	return args.Get(0).(int64), args.Get(1).(domain.UserRole), args.Error(2)
}

func TestUserService_Register(t *testing.T) {
	tests := []struct {
		name          string
		email         string
		password      string
		role          domain.UserRole
		setupMocks    func(*MockUserRepository, *MockPasswordComparer, *MockTokenService)
		expectedID    int64
		expectedError string
	}{
		{
			name:     "successful registration with admin role",
			email:    "admin@example.com",
			password: "password123",
			role:     domain.UserRoleAdmin,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				pw.On("Hash", "password123").Return("hashed_password", nil)
				repo.On("Create", mock.Anything, &domain.User{
					Email:        "admin@example.com",
					PasswordHash: "hashed_password",
					Role:         domain.UserRoleAdmin,
				}).Return(int64(1), nil)
			},
			expectedID:    1,
			expectedError: "",
		},
		{
			name:     "successful registration with editor role",
			email:    "editor@example.com",
			password: "securepass",
			role:     domain.UserRoleEditor,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				pw.On("Hash", "securepass").Return("hashed_secure", nil)
				repo.On("Create", mock.Anything, &domain.User{
					Email:        "editor@example.com",
					PasswordHash: "hashed_secure",
					Role:         domain.UserRoleEditor,
				}).Return(int64(2), nil)
			},
			expectedID:    2,
			expectedError: "",
		},
		{
			name:     "invalid email format",
			email:    "invalid-email",
			password: "password123",
			role:     domain.UserRoleAdmin,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
			},
			expectedID:    0,
			expectedError: "invalid email or password",
		},
		{
			name:     "password too short",
			email:    "valid@example.com",
			password: "123",
			role:     domain.UserRoleAdmin,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
			},
			expectedID:    0,
			expectedError: "invalid email or password",
		},
		{
			name:     "invalid role",
			email:    "user@example.com",
			password: "password123",
			role:     "invalid_role",
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
			},
			expectedID:    0,
			expectedError: "invalid role",
		},
		{
			name:     "password hashing error",
			email:    "user@example.com",
			password: "password123",
			role:     domain.UserRoleAdmin,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				pw.On("Hash", "password123").Return("", errors.New("hashing failed"))
			},
			expectedID:    0,
			expectedError: "hashing failed",
		},
		{
			name:     "repository create error",
			email:    "user@example.com",
			password: "password123",
			role:     domain.UserRoleAdmin,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				pw.On("Hash", "password123").Return("hashed_password", nil)
				repo.On("Create", mock.Anything, mock.Anything).Return(int64(0), errors.New("database error"))
			},
			expectedID:    0,
			expectedError: "database error",
		},
		{
			name:     "email normalization",
			email:    "  USER@EXAMPLE.COM  ",
			password: "password123",
			role:     domain.UserRoleAdmin,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				pw.On("Hash", "password123").Return("hashed_password", nil)
				repo.On("Create", mock.Anything, &domain.User{
					Email:        "user@example.com",
					PasswordHash: "hashed_password",
					Role:         domain.UserRoleAdmin,
				}).Return(int64(3), nil)
			},
			expectedID:    3,
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			mockPW := new(MockPasswordComparer)
			mockTK := new(MockTokenService)
			tt.setupMocks(mockRepo, mockPW, mockTK)

			service := NewUserService(mockRepo, mockPW, mockTK)

			id, err := service.Register(context.Background(), tt.email, tt.password, tt.role)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Equal(t, int64(0), id)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedID, id)
			}

			mockRepo.AssertExpectations(t)
			mockPW.AssertExpectations(t)
			mockTK.AssertExpectations(t)
		})
	}
}

func TestUserService_Login(t *testing.T) {
	tests := []struct {
		name          string
		email         string
		password      string
		ttlSeconds    int64
		setupMocks    func(*MockUserRepository, *MockPasswordComparer, *MockTokenService)
		expectedToken string
		expectedError string
	}{
		{
			name:       "successful login",
			email:      "user@example.com",
			password:   "password123",
			ttlSeconds: 3600,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				user := &domain.User{
					ID:           1,
					Email:        "user@example.com",
					PasswordHash: "hashed_password",
					Role:         domain.UserRoleAdmin,
				}
				repo.On("GetByEmail", mock.Anything, "user@example.com").Return(user, nil)
				pw.On("Compare", "hashed_password", "password123").Return(nil)
				tk.On("GenerateToken", int64(1), domain.UserRoleAdmin, time.Hour).Return("jwt_token", nil)
			},
			expectedToken: "jwt_token",
			expectedError: "",
		},
		{
			name:       "user not found",
			email:      "nonexistent@example.com",
			password:   "password123",
			ttlSeconds: 3600,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				repo.On("GetByEmail", mock.Anything, "nonexistent@example.com").Return(nil, errors.New("user not found"))
			},
			expectedToken: "",
			expectedError: "user not found",
		},
		{
			name:       "invalid password",
			email:      "user@example.com",
			password:   "wrongpassword",
			ttlSeconds: 3600,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				user := &domain.User{
					ID:           1,
					Email:        "user@example.com",
					PasswordHash: "hashed_password",
					Role:         domain.UserRoleAdmin,
				}
				repo.On("GetByEmail", mock.Anything, "user@example.com").Return(user, nil)
				pw.On("Compare", "hashed_password", "wrongpassword").Return(errors.New("password mismatch"))
			},
			expectedToken: "",
			expectedError: "invalid credentials",
		},
		{
			name:       "token generation error",
			email:      "user@example.com",
			password:   "password123",
			ttlSeconds: 3600,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				user := &domain.User{
					ID:           1,
					Email:        "user@example.com",
					PasswordHash: "hashed_password",
					Role:         domain.UserRoleEditor,
				}
				repo.On("GetByEmail", mock.Anything, "user@example.com").Return(user, nil)
				pw.On("Compare", "hashed_password", "password123").Return(nil)
				tk.On("GenerateToken", int64(1), domain.UserRoleEditor, time.Hour).Return("", errors.New("token generation failed"))
			},
			expectedToken: "",
			expectedError: "token generation failed",
		},
		{
			name:       "email normalization",
			email:      "  USER@EXAMPLE.COM  ",
			password:   "password123",
			ttlSeconds: 3600,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				user := &domain.User{
					ID:           1,
					Email:        "user@example.com",
					PasswordHash: "hashed_password",
					Role:         domain.UserRoleAdmin,
				}
				repo.On("GetByEmail", mock.Anything, "user@example.com").Return(user, nil)
				pw.On("Compare", "hashed_password", "password123").Return(nil)
				tk.On("GenerateToken", int64(1), domain.UserRoleAdmin, time.Hour).Return("jwt_token", nil)
			},
			expectedToken: "jwt_token",
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			mockPW := new(MockPasswordComparer)
			mockTK := new(MockTokenService)
			tt.setupMocks(mockRepo, mockPW, mockTK)

			service := NewUserService(mockRepo, mockPW, mockTK)

			token, err := service.Login(context.Background(), tt.email, tt.password, tt.ttlSeconds)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Equal(t, "", token)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedToken, token)
			}

			mockRepo.AssertExpectations(t)
			mockPW.AssertExpectations(t)
			mockTK.AssertExpectations(t)
		})
	}
}

func TestUserService_GetByID(t *testing.T) {
	tests := []struct {
		name          string
		userID        int64
		setupMocks    func(*MockUserRepository, *MockPasswordComparer, *MockTokenService)
		expectedUser  *domain.User
		expectedError string
	}{
		{
			name:   "successful get by ID",
			userID: 1,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				user := &domain.User{
					ID:    1,
					Email: "user@example.com",
					Role:  domain.UserRoleAdmin,
				}
				repo.On("GetByID", mock.Anything, int64(1)).Return(user, nil)
			},
			expectedUser: &domain.User{
				ID:    1,
				Email: "user@example.com",
				Role:  domain.UserRoleAdmin,
			},
			expectedError: "",
		},
		{
			name:   "user not found",
			userID: 999,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
				repo.On("GetByID", mock.Anything, int64(999)).Return(nil, errors.New("user not found"))
			},
			expectedUser:  nil,
			expectedError: "user not found",
		},
		{
			name:   "invalid user ID (zero)",
			userID: 0,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
			},
			expectedUser:  nil,
			expectedError: "user id is required",
		},
		{
			name:   "invalid user ID (negative)",
			userID: -1,
			setupMocks: func(repo *MockUserRepository, pw *MockPasswordComparer, tk *MockTokenService) {
			},
			expectedUser:  nil,
			expectedError: "user id is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			mockPW := new(MockPasswordComparer)
			mockTK := new(MockTokenService)
			tt.setupMocks(mockRepo, mockPW, mockTK)

			service := NewUserService(mockRepo, mockPW, mockTK)

			user, err := service.GetByID(context.Background(), tt.userID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedUser, user)
			}

			mockRepo.AssertExpectations(t)
			mockPW.AssertExpectations(t)
			mockTK.AssertExpectations(t)
		})
	}
}

func TestValidEmail(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		expected bool
	}{
		{"valid email", "user@example.com", true},
		{"valid email with subdomain", "user@sub.example.com", true},
		{"valid email with numbers", "user123@example.com", true},
		{"missing @", "userexample.com", false},
		{"missing domain", "user@", false},
		{"empty string", "", false},
		{"only @", "@", false},
		{"only .", ".", false},
		{"spaces only", "   ", false},
		{"with spaces", " user@example.com ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validEmail(tt.email)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSecondsToDuration(t *testing.T) {
	tests := []struct {
		name     string
		seconds  int64
		expected time.Duration
	}{
		{"zero seconds", 0, 0 * time.Second},
		{"one second", 1, 1 * time.Second},
		{"one minute", 60, 60 * time.Second},
		{"one hour", 3600, 3600 * time.Second},
		{"negative seconds", -1, -1 * time.Second},
		{"large number", 86400, 86400 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := secondsToDuration(tt.seconds)
			assert.Equal(t, tt.expected, result)
		})
	}
}
