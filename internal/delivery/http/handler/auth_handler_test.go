package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	httphandler "github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http/handler"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/jwt"
	"github.com/mjmichael73/echo-hotel-booking-api/tests/mocks"
)

func TestAuthHandler_Login_InvalidBody(t *testing.T) {
	e := echoTest(t)
	svc := application.NewAuthService(&mocks.MockUserRepository{}, jwt.NewProvider("s", time.Hour))
	h := httphandler.NewAuthHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{"email":`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	err := h.Login(c)
	require.Error(t, err)
	var he *echo.HTTPError
	require.ErrorAs(t, err, &he)
	require.Equal(t, http.StatusBadRequest, he.Code)
}

func TestAuthHandler_Login_ValidationError(t *testing.T) {
	e := echoTest(t)
	svc := application.NewAuthService(&mocks.MockUserRepository{}, jwt.NewProvider("s", time.Hour))
	h := httphandler.NewAuthHandler(svc)
	body := `{"email":"not-an-email","password":"x"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	err := h.Login(c)
	require.Error(t, err)
}

func TestAuthHandler_Login_Success(t *testing.T) {
	ctx := context.Background()
	e := echoTest(t)
	users := &mocks.MockUserRepository{}
	tok := jwt.NewProvider("secret", time.Hour)
	svc := application.NewAuthService(users, tok)
	h := httphandler.NewAuthHandler(svc)
	user, err := entity.NewUser("h@example.com", "password1", "H", "", "", entity.RoleUser)
	require.NoError(t, err)
	users.On("GetByEmail", ctx, "h@example.com").Return(user, nil)
	b, _ := json.Marshal(dto.LoginRequest{Email: "h@example.com", Password: "password1"})
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	require.NoError(t, h.Login(c))
	require.Equal(t, http.StatusOK, rec.Code)
	var out dto.AuthResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&out))
	require.NotEmpty(t, out.Token)
}

func TestAuthHandler_Signup_Success(t *testing.T) {
	ctx := context.Background()
	e := echoTest(t)
	users := &mocks.MockUserRepository{}
	svc := application.NewAuthService(users, jwt.NewProvider("secret", time.Hour))
	h := httphandler.NewAuthHandler(svc)
	users.On("ExistsByEmail", ctx, "s@example.com").Return(false, nil)
	users.On("Create", ctx, mock.MatchedBy(func(u *entity.User) bool {
		return u.Email == "s@example.com"
	})).Return(nil)
	body := dto.SignupRequest{
		Email: "s@example.com", Password: "password1", FirstName: "Sam",
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	require.NoError(t, h.Signup(c))
	require.Equal(t, http.StatusCreated, rec.Code)
}
