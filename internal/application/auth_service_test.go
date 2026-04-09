package application

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/jwt"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/internal/shared/apperrors"
	"github.com/mjmichael73/echo-hotel-booking-api/tests/mocks"
)

func TestAuthService_Signup(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockUserRepository{}
	tokens := jwt.NewProvider("unit-test-secret", time.Hour)
	svc := NewAuthService(m, tokens)

	m.On("ExistsByEmail", ctx, "new@example.com").Return(false, nil)
	m.On("Create", ctx, mock.MatchedBy(func(u *entity.User) bool {
		return u.Email == "new@example.com" && u.Role == entity.RoleUser
	})).Return(nil)

	res, err := svc.Signup(ctx, &dto.SignupRequest{
		Email:     "new@example.com",
		Password:  "password1",
		FirstName: "New",
		LastName:  "User",
	})
	require.NoError(t, err)
	require.NotEmpty(t, res.Token)
	require.Equal(t, "new@example.com", res.User.Email)
	m.AssertExpectations(t)
}

func TestAuthService_LoginSuccess(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockUserRepository{}
	tokens := jwt.NewProvider("unit-test-secret", time.Hour)
	svc := NewAuthService(m, tokens)

	user, err := entity.NewUser("login@example.com", "correct-password", "L", "U", "", entity.RoleUser)
	require.NoError(t, err)
	user.ID = uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

	m.On("GetByEmail", ctx, "login@example.com").Return(user, nil)

	res, err := svc.Login(ctx, &dto.LoginRequest{
		Email:    "login@example.com",
		Password: "correct-password",
	})
	require.NoError(t, err)
	require.NotEmpty(t, res.Token)
	m.AssertExpectations(t)
}

func TestAuthService_LoginWrongPassword(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockUserRepository{}
	svc := NewAuthService(m, jwt.NewProvider("unit-test-secret", time.Hour))

	user, err := entity.NewUser("login@example.com", "correct-password", "L", "U", "", entity.RoleUser)
	require.NoError(t, err)
	m.On("GetByEmail", ctx, "login@example.com").Return(user, nil)

	_, err = svc.Login(ctx, &dto.LoginRequest{
		Email:    "login@example.com",
		Password: "wrong-password",
	})
	require.Error(t, err)
	require.True(t, apperrors.IsUnauthorized(err))
	m.AssertExpectations(t)
}
