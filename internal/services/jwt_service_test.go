package services

import (
	"testing"
	"time"

	"github.com/mhndakbar/cms-discovery/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestJWTService_GenerateToken(t *testing.T) {
	tests := []struct {
		name        string
		userID      int64
		role        domain.UserRole
		expiresIn   time.Duration
		secret      string
		issuer      string
		expectError bool
	}{
		{
			name:        "successful token generation for admin",
			userID:      1,
			role:        domain.UserRoleAdmin,
			expiresIn:   time.Hour,
			secret:      "test-secret-key",
			issuer:      "cms-discovery",
			expectError: false,
		},
		{
			name:        "successful token generation for editor",
			userID:      2,
			role:        domain.UserRoleEditor,
			expiresIn:   30 * time.Minute,
			secret:      "another-secret-key",
			issuer:      "cms-discovery",
			expectError: false,
		},
		{
			name:        "token with long expiration",
			userID:      3,
			role:        domain.UserRoleAdmin,
			expiresIn:   24 * time.Hour,
			secret:      "test-secret-key",
			issuer:      "cms-discovery",
			expectError: false,
		},
		{
			name:        "token with short expiration",
			userID:      4,
			role:        domain.UserRoleEditor,
			expiresIn:   5 * time.Minute,
			secret:      "test-secret-key",
			issuer:      "cms-discovery",
			expectError: false,
		},
		{
			name:        "zero expiration time",
			userID:      5,
			role:        domain.UserRoleAdmin,
			expiresIn:   0,
			secret:      "test-secret-key",
			issuer:      "cms-discovery",
			expectError: false,
		},
		{
			name:        "negative expiration time",
			userID:      6,
			role:        domain.UserRoleEditor,
			expiresIn:   -time.Hour,
			secret:      "test-secret-key",
			issuer:      "cms-discovery",
			expectError: false,
		},
		{
			name:        "large user ID",
			userID:      999999999,
			role:        domain.UserRoleAdmin,
			expiresIn:   time.Hour,
			secret:      "test-secret-key",
			issuer:      "cms-discovery",
			expectError: false,
		},
		{
			name:        "empty secret",
			userID:      1,
			role:        domain.UserRoleAdmin,
			expiresIn:   time.Hour,
			secret:      "",
			issuer:      "cms-discovery",
			expectError: false,
		},
		{
			name:        "empty issuer",
			userID:      1,
			role:        domain.UserRoleAdmin,
			expiresIn:   time.Hour,
			secret:      "test-secret-key",
			issuer:      "",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewJWTService(tt.secret, tt.issuer)

			token, err := service.GenerateToken(tt.userID, tt.role, tt.expiresIn)

			if tt.expectError {
				assert.Error(t, err)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
				assert.Contains(t, token, ".")
			}
		})
	}
}

func TestJWTService_ParseToken(t *testing.T) {
	tests := []struct {
		name         string
		userID       int64
		role         domain.UserRole
		expiresIn    time.Duration
		secret       string
		issuer       string
		tokenToParse string
		expectUserID int64
		expectRole   domain.UserRole
		expectError  bool
	}{
		{
			name:         "successful token parsing",
			userID:       1,
			role:         domain.UserRoleAdmin,
			expiresIn:    time.Hour,
			secret:       "test-secret-key",
			issuer:       "cms-discovery",
			tokenToParse: "", // Will be set in test
			expectUserID: 1,
			expectRole:   domain.UserRoleAdmin,
			expectError:  false,
		},
		{
			name:         "parse editor token",
			userID:       2,
			role:         domain.UserRoleEditor,
			expiresIn:    time.Hour,
			secret:       "test-secret-key",
			issuer:       "cms-discovery",
			tokenToParse: "", // Will be set in test
			expectUserID: 2,
			expectRole:   domain.UserRoleEditor,
			expectError:  false,
		},
		{
			name:         "empty token",
			userID:       1,
			role:         domain.UserRoleAdmin,
			expiresIn:    time.Hour,
			secret:       "test-secret-key",
			issuer:       "cms-discovery",
			tokenToParse: "",
			expectUserID: 0,
			expectRole:   "",
			expectError:  true,
		},
		{
			name:         "invalid token format",
			userID:       1,
			role:         domain.UserRoleAdmin,
			expiresIn:    time.Hour,
			secret:       "test-secret-key",
			issuer:       "cms-discovery",
			tokenToParse: "invalid.token.format",
			expectUserID: 0,
			expectRole:   "",
			expectError:  true,
		},
		{
			name:         "malformed token",
			userID:       1,
			role:         domain.UserRoleAdmin,
			expiresIn:    time.Hour,
			secret:       "test-secret-key",
			issuer:       "cms-discovery",
			tokenToParse: "not.a.valid.jwt.token",
			expectUserID: 0,
			expectRole:   "",
			expectError:  true,
		},
		{
			name:         "token signed with different secret",
			userID:       1,
			role:         domain.UserRoleAdmin,
			expiresIn:    time.Hour,
			secret:       "test-secret-key",
			issuer:       "cms-discovery",
			tokenToParse: "", // Will be set in test with different secret
			expectUserID: 0,
			expectRole:   "",
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewJWTService(tt.secret, tt.issuer)

			var tokenToParse string
			if tt.tokenToParse == "" && !tt.expectError {
				token, err := service.GenerateToken(tt.userID, tt.role, tt.expiresIn)
				assert.NoError(t, err)
				tokenToParse = token
			} else if tt.name == "token signed with different secret" {
				differentService := NewJWTService("different-secret", tt.issuer)
				token, err := differentService.GenerateToken(tt.userID, tt.role, tt.expiresIn)
				assert.NoError(t, err)
				tokenToParse = token
			} else {
				tokenToParse = tt.tokenToParse
			}

			userID, role, err := service.ParseToken(tokenToParse)

			if tt.expectError {
				assert.Error(t, err)
				assert.Equal(t, int64(0), userID)
				assert.Equal(t, domain.UserRole(""), role)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectUserID, userID)
				assert.Equal(t, tt.expectRole, role)
			}
		})
	}
}

func TestJWTService_TokenExpiration(t *testing.T) {
	tests := []struct {
		name        string
		expiresIn   time.Duration
		waitTime    time.Duration
		expectValid bool
	}{
		{
			name:        "token not expired",
			expiresIn:   time.Hour,
			waitTime:    0,
			expectValid: true,
		},
		{
			name:        "token expired",
			expiresIn:   100 * time.Millisecond,
			waitTime:    200 * time.Millisecond,
			expectValid: false,
		},
		{
			name:        "token just expired",
			expiresIn:   50 * time.Millisecond,
			waitTime:    60 * time.Millisecond,
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewJWTService("test-secret", "cms-discovery")

			token, err := service.GenerateToken(1, domain.UserRoleAdmin, tt.expiresIn)
			assert.NoError(t, err)

			if tt.waitTime > 0 {
				time.Sleep(tt.waitTime)
			}

			userID, role, err := service.ParseToken(token)

			if tt.expectValid {
				assert.NoError(t, err)
				assert.Equal(t, int64(1), userID)
				assert.Equal(t, domain.UserRoleAdmin, role)
			} else {
				assert.Error(t, err)
				assert.Equal(t, int64(0), userID)
				assert.Equal(t, domain.UserRole(""), role)
			}
		})
	}
}

func TestJWTService_TokenClaims(t *testing.T) {
	service := NewJWTService("test-secret", "cms-discovery")

	userID := int64(123)
	role := domain.UserRoleEditor
	expiresIn := time.Hour

	token, err := service.GenerateToken(userID, role, expiresIn)
	assert.NoError(t, err)

	parsedUserID, parsedRole, err := service.ParseToken(token)
	assert.NoError(t, err)
	assert.Equal(t, userID, parsedUserID)
	assert.Equal(t, role, parsedRole)
}

func TestJWTService_DifferentSecrets(t *testing.T) {
	service1 := NewJWTService("secret1", "cms-discovery")
	service2 := NewJWTService("secret2", "cms-discovery")

	token, err := service1.GenerateToken(1, domain.UserRoleAdmin, time.Hour)
	assert.NoError(t, err)

	userID, role, err := service2.ParseToken(token)
	assert.Error(t, err)
	assert.Equal(t, int64(0), userID)
	assert.Equal(t, domain.UserRole(""), role)
}

func TestJWTService_NewJWTService(t *testing.T) {
	tests := []struct {
		name   string
		secret string
		issuer string
	}{
		{
			name:   "normal initialization",
			secret: "test-secret",
			issuer: "cms-discovery",
		},
		{
			name:   "empty secret",
			secret: "",
			issuer: "cms-discovery",
		},
		{
			name:   "empty issuer",
			secret: "test-secret",
			issuer: "",
		},
		{
			name:   "both empty",
			secret: "",
			issuer: "",
		},
		{
			name:   "long secret",
			secret: "very-long-secret-key-that-should-work-fine",
			issuer: "cms-discovery",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewJWTService(tt.secret, tt.issuer)
			assert.NotNil(t, service)
			assert.Equal(t, []byte(tt.secret), service.secret)
			assert.Equal(t, tt.issuer, service.issuer)
		})
	}
}

func TestJWTService_EdgeCases(t *testing.T) {
	service := NewJWTService("test-secret", "cms-discovery")

	t.Run("zero user ID", func(t *testing.T) {
		token, err := service.GenerateToken(0, domain.UserRoleAdmin, time.Hour)
		assert.NoError(t, err)
		assert.NotEmpty(t, token)

		userID, role, err := service.ParseToken(token)
		assert.NoError(t, err)
		assert.Equal(t, int64(0), userID)
		assert.Equal(t, domain.UserRoleAdmin, role)
	})

	t.Run("negative user ID", func(t *testing.T) {
		token, err := service.GenerateToken(-1, domain.UserRoleEditor, time.Hour)
		assert.NoError(t, err)
		assert.NotEmpty(t, token)

		userID, role, err := service.ParseToken(token)
		assert.NoError(t, err)
		assert.Equal(t, int64(-1), userID)
		assert.Equal(t, domain.UserRoleEditor, role)
	})

	t.Run("empty role", func(t *testing.T) {
		token, err := service.GenerateToken(1, "", time.Hour)
		assert.NoError(t, err)
		assert.NotEmpty(t, token)

		userID, role, err := service.ParseToken(token)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), userID)
		assert.Equal(t, domain.UserRole(""), role)
	})
}
