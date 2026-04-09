// internal/infrastructure/jwt/provider.go
package jwt

import (
	"fmt"
	"time"

	jwtgo "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/port"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// Provider implements port.TokenService using HMAC-SHA256 JWTs.
type Provider struct {
	secret     []byte
	expiration time.Duration
}

var _ port.TokenService = (*Provider)(nil)

// jwtClaims is the signed payload (internal to this package).
type jwtClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwtgo.RegisteredClaims
}

// NewProvider constructs a Provider.
func NewProvider(secret string, expiration time.Duration) *Provider {
	return &Provider{
		secret:     []byte(secret),
		expiration: expiration,
	}
}

// Generate returns a signed JWT and Unix expiry (seconds).
func (s *Provider) Generate(userID uuid.UUID, email string, role entity.Role) (token string, expiresAt int64, err error) {
	now := time.Now().UTC()
	exp := now.Add(s.expiration)
	claims := jwtClaims{
		UserID: userID.String(),
		Email:  email,
		Role:   string(role),
		RegisteredClaims: jwtgo.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwtgo.NewNumericDate(now),
			ExpiresAt: jwtgo.NewNumericDate(exp),
		},
	}
	t := jwtgo.NewWithClaims(jwtgo.SigningMethodHS256, claims)
	signed, err := t.SignedString(s.secret)
	if err != nil {
		return "", 0, err
	}
	return signed, exp.Unix(), nil
}

// Parse validates tokenString and returns claims for upper layers.
func (s *Provider) Parse(tokenString string) (*port.TokenClaims, error) {
	t, err := jwtgo.ParseWithClaims(tokenString, &jwtClaims{}, func(t *jwtgo.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwtgo.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := t.Claims.(*jwtClaims)
	if !ok || !t.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return &port.TokenClaims{
		UserID: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
	}, nil
}
