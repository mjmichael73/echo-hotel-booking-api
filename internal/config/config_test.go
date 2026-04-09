// internal/config/config_test.go
package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	// Set up environment variables
	os.Setenv("PORT", "9090")
	os.Setenv("DB_HOST", "testhost")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_USER", "testuser")
	os.Setenv("DB_PASSWORD", "testpass")
	os.Setenv("DB_NAME", "testdb")
	os.Setenv("JWT_SECRET", "testsecret")
	os.Setenv("JWT_EXPIRATION_HOURS", "48")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
		os.Unsetenv("DB_USER")
		os.Unsetenv("DB_PASSWORD")
		os.Unsetenv("DB_NAME")
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("JWT_EXPIRATION_HOURS")
	}()

	config, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "9090", config.Server.Port)
	assert.Equal(t, "testhost", config.Database.Host)
	assert.Equal(t, "5433", config.Database.Port)
	assert.Equal(t, "testuser", config.Database.User)
	assert.Equal(t, "testpass", config.Database.Password)
	assert.Equal(t, "testdb", config.Database.DBName)
	assert.Equal(t, "testsecret", config.JWT.Secret)
	assert.Equal(t, 48, config.JWT.ExpirationHours)
}

func TestDatabaseConfig_GetDSN(t *testing.T) {
	dbConfig := DatabaseConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "secret",
		DBName:   "testdb",
		SSLMode:  "disable",
	}

	dsn := dbConfig.GetDSN()
	expected := "host=localhost port=5432 user=postgres password=secret dbname=testdb sslmode=disable"
	assert.Equal(t, expected, dsn)
}

func TestServerConfig_EnvironmentChecks(t *testing.T) {
	t.Run("development environment", func(t *testing.T) {
		config := ServerConfig{Environment: "development"}
		assert.True(t, config.IsDevelopment())
		assert.False(t, config.IsProduction())
	})

	t.Run("production environment", func(t *testing.T) {
		config := ServerConfig{Environment: "production"}
		assert.False(t, config.IsDevelopment())
		assert.True(t, config.IsProduction())
	})
}

func TestConfig_Validate(t *testing.T) {
	t.Run("valid development config", func(t *testing.T) {
		config := &Config{
			Server: ServerConfig{Environment: "development"},
			Database: DatabaseConfig{Password: "test"},
			JWT: JWTConfig{Secret: "your-secret-key"},
		}
		assert.NoError(t, config.Validate())
	})

	t.Run("invalid production config with default JWT secret", func(t *testing.T) {
		config := &Config{
			Server: ServerConfig{Environment: "production"},
			Database: DatabaseConfig{Password: "test"},
			JWT: JWTConfig{Secret: "your-secret-key"},
		}
		assert.Error(t, config.Validate())
	})

	t.Run("empty database password", func(t *testing.T) {
		config := &Config{
			Server: ServerConfig{Environment: "development"},
			Database: DatabaseConfig{Password: ""},
			JWT: JWTConfig{Secret: "testsecret"},
		}
		assert.Error(t, config.Validate())
	})
}