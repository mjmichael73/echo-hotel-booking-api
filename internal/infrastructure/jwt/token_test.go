package jwt

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

func TestTokenService_GenerateAndParse(t *testing.T) {
	svc := NewProvider("test-secret-key-for-unit-tests", time.Hour)
	id := uuid.New()
	tok, exp, err := svc.Generate(id, "user@example.com", entity.RoleUser)
	require.NoError(t, err)
	require.NotEmpty(t, tok)
	require.Greater(t, exp, time.Now().Unix())

	claims, err := svc.Parse(tok)
	require.NoError(t, err)
	require.Equal(t, id.String(), claims.UserID)
	require.Equal(t, "user@example.com", claims.Email)
	require.Equal(t, string(entity.RoleUser), claims.Role)
}

func TestTokenService_ParseInvalid(t *testing.T) {
	svc := NewProvider("secret-a", time.Hour)
	_, err := svc.Parse("not-a-jwt")
	require.Error(t, err)

	svc2 := NewProvider("secret-b", time.Hour)
	tok, _, err := svc2.Generate(uuid.New(), "x@test.com", entity.RoleAdmin)
	require.NoError(t, err)
	_, err = svc.Parse(tok)
	require.Error(t, err)
}
