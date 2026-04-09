// internal/infrastructure/jwt/token.go
package jwt

import (
	"fmt"
	"time"

	jwtgo "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// Claims carries JWT payload for API auth
type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwtgo.RegisteredClaims
}

// TokenService issues and parses access tokens
type TokenService struct {
	secret     []byte
	expiration time.Duration
}

// NewTokenService constructs a TokenService from secret string and expiration duration
func NewTokenService(secret string, expiration time.Duration) *TokenService {
	return &TokenService{
		secret:     []byte(secret),
		expiration: expiration,
	}
}

// Generate returns a signed JWT and Unix expiry (seconds)
func (s *TokenService) Generate(userID uuid.UUID, email string, role entity.Role) (token string, expiresAt int64, err error) {
	now := time.Now().UTC()
	exp := now.Add(s.expiration)
	claims := Claims{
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

// Parse validates tokenString and returns claims
func (s *TokenService) Parse(tokenString string) (*Claims, error) {
	t, err := jwtgo.ParseWithClaims(tokenString, &Claims{}, func(t *jwtgo.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwtgo.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := t.Claims.(*Claims)
	if !ok || !t.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}
