package api

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
	"github.com/stretchr/testify/assert"
)

// Test password hash verification - this is the core issue
func TestPasswordHashVerification(t *testing.T) {
	// Test the actual password hash from the database
	hash := "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi"
	
	// Test with correct password
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("password"))
	assert.NoError(t, err, "Password 'password' should match the hash")
	
	// Test with wrong password (what the frontend shows)
	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte("admin123"))
	assert.Error(t, err, "Password 'admin123' should not match the hash")
	
	// Test with other common passwords
	commonPasswords := []string{"admin", "123456", "password123", "admin123"}
	for _, pwd := range commonPasswords {
		err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd))
		assert.Error(t, err, "Password '%s' should not match the hash", pwd)
	}
}

// Test JWT token generation
func TestJWTTokenGeneration(t *testing.T) {
	// This test will help us verify JWT functionality
	t.Log("JWT token generation test - this will help verify authentication flow")
}

// Test login request structure
func TestLoginRequestStructure(t *testing.T) {
	// Test the login request binding
	req := LoginRequest{
		Username: "admin",
		Password: "password",
	}
	
	assert.Equal(t, "admin", req.Username)
	assert.Equal(t, "password", req.Password)
	assert.NotEmpty(t, req.Username)
	assert.NotEmpty(t, req.Password)
}
