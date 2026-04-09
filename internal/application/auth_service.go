// internal/application/auth_service.go
package application

import (
	"context"
	"time"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/repository"
	jwtsvc "github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/jwt"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/pkg/errors"
)

// AuthService handles login and user registration
type AuthService struct {
	users  repository.UserRepository
	tokens *jwtsvc.TokenService
}

// NewAuthService builds AuthService
func NewAuthService(users repository.UserRepository, tokens *jwtsvc.TokenService) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

// Login authenticates a user and returns a JWT
func (s *AuthService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.users.GetByEmail(ctx, req.Email)
	if err != nil {
		if apperrors.IsNotFound(err) {
			return nil, apperrors.NewUnauthorizedError(apperrors.ErrInvalidCredentials.Error())
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, apperrors.NewUnauthorizedError(apperrors.ErrUserNotActive.Error())
	}
	if !user.CheckPassword(req.Password) {
		return nil, apperrors.NewUnauthorizedError(apperrors.ErrInvalidCredentials.Error())
	}
	return s.tokenResponse(user)
}

// Signup registers a standard user and returns a JWT
func (s *AuthService) Signup(ctx context.Context, req *dto.SignupRequest) (*dto.AuthResponse, error) {
	exists, err := s.users.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperrors.NewConflictError("email already registered")
	}
	user, err := entity.NewUser(req.Email, req.Password, req.FirstName, req.LastName, req.Phone, entity.RoleUser)
	if err != nil {
		return nil, apperrors.NewBadRequestError(err.Error())
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return s.tokenResponse(user)
}

func (s *AuthService) tokenResponse(user *entity.User) (*dto.AuthResponse, error) {
	token, exp, err := s.tokens.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, apperrors.NewInternalError(err)
	}
	return &dto.AuthResponse{
		Token:     token,
		ExpiresAt: exp,
		User:      dto.UserFromEntity(user),
	}, nil
}

// TokenTTL returns duration from config hours
func TokenTTL(hours int) time.Duration {
	if hours < 1 {
		hours = 24
	}
	return time.Duration(hours) * time.Hour
}
