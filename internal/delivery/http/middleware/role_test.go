package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/port"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

func TestRequireRole_NoClaims(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	next := RequireRole(entity.RoleAdmin)(func(c *echo.Context) error {
		return c.NoContent(http.StatusOK)
	})
	require.NoError(t, next(c))
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestRequireRole_WrongRole(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(ClaimsContextKey, &port.TokenClaims{Role: string(entity.RoleUser)})
	next := RequireRole(entity.RoleAdmin)(func(c *echo.Context) error {
		return c.NoContent(http.StatusOK)
	})
	require.NoError(t, next(c))
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestRequireRole_OK(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(ClaimsContextKey, &port.TokenClaims{Role: string(entity.RoleAdmin)})
	next := RequireRole(entity.RoleAdmin)(func(c *echo.Context) error {
		return c.NoContent(http.StatusTeapot)
	})
	require.NoError(t, next(c))
	require.Equal(t, http.StatusTeapot, rec.Code)
}
