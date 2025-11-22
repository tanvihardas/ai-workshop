package services

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAdminService(t *testing.T) {
	password := "test-password"
	jwtSecret := "test-secret"

	service := NewAdminService(password, jwtSecret)

	assert.NotNil(t, service)
	assert.Equal(t, password, service.password)
	assert.Equal(t, jwtSecret, service.jwtSecret)
}

func TestAdminService_ValidatePassword(t *testing.T) {
	service := NewAdminService("correct-password", "secret")

	tests := []struct {
		name     string
		password string
		expected bool
	}{
		{
			name:     "correct password",
			password: "correct-password",
			expected: true,
		},
		{
			name:     "incorrect password",
			password: "wrong-password",
			expected: false,
		},
		{
			name:     "empty password",
			password: "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.ValidatePassword(tt.password)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAdminService_GenerateToken(t *testing.T) {
	service := NewAdminService("password", "test-secret")

	token, err := service.GenerateToken()

	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// Verify token can be parsed
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte("test-secret"), nil
	})

	require.NoError(t, err)
	assert.True(t, parsedToken.Valid)

	// Verify claims
	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	require.True(t, ok)
	assert.True(t, claims["admin"].(bool))

	// Verify expiration is in the future
	exp, ok := claims["exp"].(float64)
	require.True(t, ok)
	assert.Greater(t, int64(exp), time.Now().Unix())
}

func TestAdminService_ValidateToken(t *testing.T) {
	service := NewAdminService("password", "test-secret")

	// Generate a valid token
	validToken, err := service.GenerateToken()
	require.NoError(t, err)

	tests := []struct {
		name        string
		tokenString string
		expected    bool
	}{
		{
			name:        "valid token",
			tokenString: validToken,
			expected:    true,
		},
		{
			name:        "invalid token",
			tokenString: "invalid-token-string",
			expected:    false,
		},
		{
			name:        "empty token",
			tokenString: "",
			expected:    false,
		},
		{
			name:        "token with wrong secret",
			tokenString: generateTokenWithWrongSecret(t),
			expected:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.ValidateToken(tt.tokenString)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func generateTokenWithWrongSecret(t *testing.T) string {
	claims := jwt.MapClaims{
		"admin": true,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte("wrong-secret"))
	require.NoError(t, err)
	return tokenString
}

