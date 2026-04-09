// internal/domain/entity/user_test.go
package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUser(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		password    string
		firstName   string
		lastName    string
		phone       string
		role        Role
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid user",
			email:       "test@example.com",
			password:    "password123",
			firstName:   "John",
			lastName:    "Doe",
			phone:       "+1234567890",
			role:        RoleUser,
			expectError: false,
		},
		{
			name:        "valid admin",
			email:       "admin@example.com",
			password:    "adminpass123",
			firstName:   "Admin",
			lastName:    "User",
			phone:       "+0987654321",
			role:        RoleAdmin,
			expectError: false,
		},
		{
			name:        "invalid email",
			email:       "invalid-email",
			password:    "password123",
			firstName:   "John",
			lastName:    "Doe",
			phone:       "+1234567890",
			role:        RoleUser,
			expectError: true,
			errorMsg:    "invalid email format",
		},
		{
			name:        "empty email",
			email:       "",
			password:    "password123",
			firstName:   "John",
			lastName:    "Doe",
			phone:       "+1234567890",
			role:        RoleUser,
			expectError: true,
			errorMsg:    "email is required",
		},
		{
			name:        "short password",
			email:       "test@example.com",
			password:    "123",
			firstName:   "John",
			lastName:    "Doe",
			phone:       "+1234567890",
			role:        RoleUser,
			expectError: true,
			errorMsg:    "password must be at least 6 characters",
		},
		{
			name:        "empty first name",
			email:       "test@example.com",
			password:    "password123",
			firstName:   "",
			lastName:    "Doe",
			phone:       "+1234567890",
			role:        RoleUser,
			expectError: true,
			errorMsg:    "first name is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := NewUser(tt.email, tt.password, tt.firstName, tt.lastName, tt.phone, tt.role)

			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, user)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.email, user.Email)
				assert.Equal(t, tt.firstName, user.FirstName)
				assert.Equal(t, tt.lastName, user.LastName)
				assert.Equal(t, tt.role, user.Role)
				assert.True(t, user.IsActive)
				assert.NotEmpty(t, user.Password) // Password should be hashed
			}
		})
	}
}

func TestUser_CheckPassword(t *testing.T) {
	user, err := NewUser("test@example.com", "password123", "John", "Doe", "", RoleUser)
	require.NoError(t, err)

	// Correct password
	assert.True(t, user.CheckPassword("password123"))

	// Incorrect password
	assert.False(t, user.CheckPassword("wrongpassword"))
	assert.False(t, user.CheckPassword(""))
}

func TestUser_FullName(t *testing.T) {
	tests := []struct {
		firstName string
		lastName  string
		expected  string
	}{
		{"John", "Doe", "John Doe"},
		{"John", "", "John"},
		{"", "Doe", "Doe"},
		{"", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			user := &User{FirstName: tt.firstName, LastName: tt.lastName}
			assert.Equal(t, tt.expected, user.FullName())
		})
	}
}

func TestUser_IsAdmin(t *testing.T) {
	adminUser := &User{Role: RoleAdmin}
	regularUser := &User{Role: RoleUser}

	assert.True(t, adminUser.IsAdmin())
	assert.False(t, regularUser.IsAdmin())
}
