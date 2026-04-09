// internal/application/port/token.go
package port

import (
	"github.com/google/uuid"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// TokenClaims is the auth payload exposed to application and delivery layers.
type TokenClaims struct {
	UserID string
	Email  string
	Role   string
}

// TokenService abstracts signing and parsing access tokens (implemented in infrastructure).
type TokenService interface {
	Generate(userID uuid.UUID, email string, role entity.Role) (token string, expiresAt int64, err error)
	Parse(tokenString string) (*TokenClaims, error)
}
