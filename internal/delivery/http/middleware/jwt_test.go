package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/jwt"
)

func TestJWT_MissingHeader(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	tokens := jwt.NewProvider("s", time.Hour)
	next := JWT(tokens)(func(c *echo.Context) error {
		return c.NoContent(http.StatusOK)
	})
	require.NoError(t, next(c))
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestJWT_EmptyBearer(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer ")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	tokens := jwt.NewProvider("s", time.Hour)
	next := JWT(tokens)(func(c *echo.Context) error { return c.NoContent(http.StatusOK) })
	require.NoError(t, next(c))
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestJWT_InvalidToken(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer garbage")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	tokens := jwt.NewProvider("s", time.Hour)
	next := JWT(tokens)(func(c *echo.Context) error { return c.NoContent(http.StatusOK) })
	require.NoError(t, next(c))
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestJWT_SuccessAndClaims(t *testing.T) {
	e := echo.New()
	tokens := jwt.NewProvider("unit-secret", time.Hour)
	uid := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	tok, _, err := tokens.Generate(uid, "admin@test.com", entity.RoleAdmin)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	called := false
	next := JWT(tokens)(func(c *echo.Context) error {
		called = true
		cl, ok := ClaimsFromContext(c)
		require.True(t, ok)
		require.Equal(t, "admin@test.com", cl.Email)
		require.Equal(t, string(entity.RoleAdmin), cl.Role)
		require.Equal(t, uid.String(), cl.UserID)
		return c.NoContent(http.StatusOK)
	})
	require.NoError(t, next(c))
	require.True(t, called)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestClaimsFromContext_Missing(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	cl, ok := ClaimsFromContext(c)
	require.False(t, ok)
	require.Nil(t, cl)
}
