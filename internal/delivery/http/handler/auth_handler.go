// internal/delivery/http/handler/auth_handler.go
package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
)

// AuthHandler exposes login and signup
type AuthHandler struct {
	auth *application.AuthService
}

// NewAuthHandler constructs AuthHandler
func NewAuthHandler(auth *application.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Login authenticates a user and returns a JWT.
//
// @Summary Log in
// @Tags auth
// @Accept json
// @Produce json
// @Param body body dto.LoginRequest true "Credentials"
// @Success 200 {object} dto.AuthResponse
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *echo.Context) error {
	var req dto.LoginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	res, err := h.auth.Login(c.Request().Context(), &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, res)
}

// Signup registers a new user and returns a JWT.
//
// @Summary Sign up
// @Tags auth
// @Accept json
// @Produce json
// @Param body body dto.SignupRequest true "Registration"
// @Success 201 {object} dto.AuthResponse
// @Failure 400 {object} ErrorPayload
// @Failure 409 {object} ErrorPayload
// @Router /auth/signup [post]
func (h *AuthHandler) Signup(c *echo.Context) error {
	var req dto.SignupRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	res, err := h.auth.Signup(c.Request().Context(), &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, res)
}
