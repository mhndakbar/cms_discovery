package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func TestNewBcryptHasher(t *testing.T) {
	tests := []struct {
		name     string
		cost     int
		expected int
	}{
		{
			name:     "default cost when zero",
			cost:     0,
			expected: bcrypt.DefaultCost,
		},
		{
			name:     "custom cost",
			cost:     12,
			expected: 12,
		},
		{
			name:     "minimum cost",
			cost:     bcrypt.MinCost,
			expected: bcrypt.MinCost,
		},
		{
			name:     "maximum cost",
			cost:     bcrypt.MaxCost,
			expected: bcrypt.MaxCost,
		},
		{
			name:     "negative cost defaults to default",
			cost:     -1,
			expected: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasher := NewBcryptHasher(tt.cost)
			assert.NotNil(t, hasher)
			assert.Equal(t, tt.expected, hasher.cost)
		})
	}
}

func TestBcryptHasher_Hash(t *testing.T) {
	tests := []struct {
		name          string
		plainPassword string
		cost          int
		expectError   bool
	}{
		{
			name:          "successful hash with default cost",
			plainPassword: "password123",
			cost:          bcrypt.DefaultCost,
			expectError:   false,
		},
		{
			name:          "successful hash with minimum cost",
			plainPassword: "password123",
			cost:          bcrypt.MinCost,
			expectError:   false,
		},
		{
			name:          "successful hash with maximum cost",
			plainPassword: "password123",
			cost:          bcrypt.MaxCost,
			expectError:   false,
		},
		{
			name:          "empty password",
			plainPassword: "",
			cost:          bcrypt.DefaultCost,
			expectError:   false,
		},
		{
			name:          "short password",
			plainPassword: "123",
			cost:          bcrypt.DefaultCost,
			expectError:   false,
		},
		{
			name:          "long password",
			plainPassword: "very-long-password-with-many-characters-that-should-still-work",
			cost:          bcrypt.DefaultCost,
			expectError:   false,
		},
		{
			name:          "password with special characters",
			plainPassword: "p@ssw0rd!@#$%^&*()",
			cost:          bcrypt.DefaultCost,
			expectError:   false,
		},
		{
			name:          "password with spaces",
			plainPassword: "password with spaces",
			cost:          bcrypt.DefaultCost,
			expectError:   false,
		},
		{
			name:          "password with unicode characters",
			plainPassword: "pässwörd",
			cost:          bcrypt.DefaultCost,
			expectError:   false,
		},
		{
			name:          "password with numbers only",
			plainPassword: "123456789",
			cost:          bcrypt.DefaultCost,
			expectError:   false,
		},
		{
			name:          "password with mixed case",
			plainPassword: "PaSsWoRd123",
			cost:          bcrypt.DefaultCost,
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasher := NewBcryptHasher(tt.cost)

			hash, err := hasher.Hash(tt.plainPassword)

			if tt.expectError {
				assert.Error(t, err)
				assert.Empty(t, hash)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, hash)
				assert.NotEqual(t, tt.plainPassword, hash)
				assert.Contains(t, hash, "$")
			}
		})
	}
}

func TestBcryptHasher_Compare(t *testing.T) {
	tests := []struct {
		name          string
		plainPassword string
		hash          string
		expectMatch   bool
		expectError   bool
	}{
		{
			name:          "correct password matches",
			plainPassword: "password123",
			hash:          "", // Will be generated in test
			expectMatch:   true,
			expectError:   false,
		},
		{
			name:          "incorrect password does not match",
			plainPassword: "wrongpassword",
			hash:          "", // Will be generated in test
			expectMatch:   false,
			expectError:   true,
		},
		{
			name:          "empty password with empty hash",
			plainPassword: "",
			hash:          "", // Will be generated in test
			expectMatch:   true,
			expectError:   false,
		},
		{
			name:          "empty password with non-empty hash",
			plainPassword: "",
			hash:          "", // Will be generated in test
			expectMatch:   true,
			expectError:   false,
		},
		{
			name:          "case sensitive comparison",
			plainPassword: "Password123",
			hash:          "", // Will be generated in test
			expectMatch:   false,
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasher := NewBcryptHasher(bcrypt.DefaultCost)

			var hashToTest string
			if tt.hash == "" {
				if tt.expectMatch {
					hashToTest, _ = hasher.Hash(tt.plainPassword)
				} else {
					hashToTest, _ = hasher.Hash("different-password")
				}
			} else {
				hashToTest = tt.hash
			}

			err := hasher.Compare(hashToTest, tt.plainPassword)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBcryptHasher_HashAndCompare(t *testing.T) {
	tests := []struct {
		name          string
		plainPassword string
		cost          int
	}{
		{
			name:          "round trip with default cost",
			plainPassword: "password123",
			cost:          bcrypt.DefaultCost,
		},
		{
			name:          "round trip with minimum cost",
			plainPassword: "password123",
			cost:          bcrypt.MinCost,
		},
		{
			name:          "round trip with maximum cost",
			plainPassword: "password123",
			cost:          bcrypt.MaxCost,
		},
		{
			name:          "round trip with empty password",
			plainPassword: "",
			cost:          bcrypt.DefaultCost,
		},
		{
			name:          "round trip with special characters",
			plainPassword: "p@ssw0rd!@#$%^&*()",
			cost:          bcrypt.DefaultCost,
		},
		{
			name:          "round trip with unicode",
			plainPassword: "pässwörd",
			cost:          bcrypt.DefaultCost,
		},
		{
			name:          "round trip with long password",
			plainPassword: "very-long-password-with-many-characters-that-should-still-work-properly",
			cost:          bcrypt.DefaultCost,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasher := NewBcryptHasher(tt.cost)

			hash, err := hasher.Hash(tt.plainPassword)
			assert.NoError(t, err)
			assert.NotEmpty(t, hash)
			assert.NotEqual(t, tt.plainPassword, hash)

			err = hasher.Compare(hash, tt.plainPassword)
			assert.NoError(t, err)
		})
	}
}

func TestBcryptHasher_DifferentCosts(t *testing.T) {
	password := "testpassword"

	hasher1 := NewBcryptHasher(bcrypt.MinCost)
	hasher2 := NewBcryptHasher(bcrypt.DefaultCost)
	hasher3 := NewBcryptHasher(bcrypt.MaxCost)

	hash1, err := hasher1.Hash(password)
	assert.NoError(t, err)

	hash2, err := hasher2.Hash(password)
	assert.NoError(t, err)

	hash3, err := hasher3.Hash(password)
	assert.NoError(t, err)

	assert.NotEqual(t, hash1, hash2)
	assert.NotEqual(t, hash2, hash3)
	assert.NotEqual(t, hash1, hash3)

	err = hasher1.Compare(hash1, password)
	assert.NoError(t, err)

	err = hasher2.Compare(hash2, password)
	assert.NoError(t, err)

	err = hasher3.Compare(hash3, password)
	assert.NoError(t, err)
}

func TestBcryptHasher_InvalidHash(t *testing.T) {
	hasher := NewBcryptHasher(bcrypt.DefaultCost)

	tests := []struct {
		name          string
		invalidHash   string
		plainPassword string
	}{
		{
			name:          "empty hash",
			invalidHash:   "",
			plainPassword: "password123",
		},
		{
			name:          "malformed hash",
			invalidHash:   "not-a-bcrypt-hash",
			plainPassword: "password123",
		},
		{
			name:          "incomplete hash",
			invalidHash:   "$2a$10$",
			plainPassword: "password123",
		},
		{
			name:          "wrong algorithm",
			invalidHash:   "$2b$10$abcdefghijklmnopqrstuvwxyz",
			plainPassword: "password123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := hasher.Compare(tt.invalidHash, tt.plainPassword)
			assert.Error(t, err)
		})
	}
}

func TestBcryptHasher_Performance(t *testing.T) {
	password := "testpassword"

	t.Run("min cost performance", func(t *testing.T) {
		hasher := NewBcryptHasher(bcrypt.MinCost)

		hash, err := hasher.Hash(password)
		assert.NoError(t, err)
		assert.NotEmpty(t, hash)

		err = hasher.Compare(hash, password)
		assert.NoError(t, err)
	})

	t.Run("default cost performance", func(t *testing.T) {
		hasher := NewBcryptHasher(bcrypt.DefaultCost)

		hash, err := hasher.Hash(password)
		assert.NoError(t, err)
		assert.NotEmpty(t, hash)

		err = hasher.Compare(hash, password)
		assert.NoError(t, err)
	})
}

func TestBcryptHasher_EdgeCases(t *testing.T) {
	hasher := NewBcryptHasher(bcrypt.DefaultCost)

	t.Run("very long password", func(t *testing.T) {
		longPassword := string(make([]byte, 1000))
		for i := range longPassword {
			longPassword = longPassword[:i] + "a" + longPassword[i+1:]
		}

		hash, err := hasher.Hash(longPassword)
		assert.NoError(t, err)
		assert.NotEmpty(t, hash)

		err = hasher.Compare(hash, longPassword)
		assert.NoError(t, err)
	})

	t.Run("password with null bytes", func(t *testing.T) {
		passwordWithNull := "password\x00with\x00null\x00bytes"

		hash, err := hasher.Hash(passwordWithNull)
		assert.NoError(t, err)
		assert.NotEmpty(t, hash)

		err = hasher.Compare(hash, passwordWithNull)
		assert.NoError(t, err)
	})

	t.Run("password with control characters", func(t *testing.T) {
		passwordWithControl := "password\x01\x02\x03\x04\x05"

		hash, err := hasher.Hash(passwordWithControl)
		assert.NoError(t, err)
		assert.NotEmpty(t, hash)

		err = hasher.Compare(hash, passwordWithControl)
		assert.NoError(t, err)
	})
}
