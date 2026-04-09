// internal/delivery/http/middleware/jwt.go
package middleware

import (
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/port"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/internal/shared/apperrors"
)

const (
	// ClaimsContextKey is the key used in echo.Context store for JWT claims
	ClaimsContextKey = "jwt_claims"
	bearer           = "Bearer "
)

// JWT parses Authorization: Bearer and attaches claims to the context
func JWT(tokens port.TokenService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			raw := c.Request().Header.Get("Authorization")
			if !strings.HasPrefix(raw, bearer) {
				return jsonUnauthorized(c, "missing or invalid Authorization header")
			}
			token := strings.TrimSpace(strings.TrimPrefix(raw, bearer))
			if token == "" {
				return jsonUnauthorized(c, "missing bearer token")
			}
			claims, err := tokens.Parse(token)
			if err != nil {
				return jsonUnauthorized(c, "invalid or expired token")
			}
			c.Set(ClaimsContextKey, claims)
			return next(c)
		}
	}
}

func jsonUnauthorized(c *echo.Context, msg string) error {
	app := apperrors.NewUnauthorizedError(msg)
	return c.JSON(app.StatusCode, map[string]string{"error": app.Message})
}

// ClaimsFromContext returns JWT claims set by JWT middleware
func ClaimsFromContext(c *echo.Context) (*port.TokenClaims, bool) {
	v := c.Get(ClaimsContextKey)
	if v == nil {
		return nil, false
	}
	cl, ok := v.(*port.TokenClaims)
	return cl, ok
}
