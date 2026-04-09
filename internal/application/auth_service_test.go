package application

import (
	"context"
	"errors"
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

func TestAuthService_SignupEmailTaken(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockUserRepository{}
	svc := NewAuthService(m, jwt.NewProvider("secret", time.Hour))
	m.On("ExistsByEmail", ctx, "exists@example.com").Return(true, nil)

	_, err := svc.Signup(ctx, &dto.SignupRequest{
		Email:     "exists@example.com",
		Password:  "password1",
		FirstName: "A",
	})
	require.Error(t, err)
	var app *apperrors.AppError
	require.ErrorAs(t, err, &app)
	require.Equal(t, 409, app.StatusCode)
}

func TestAuthService_SignupExistsByEmailError(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockUserRepository{}
	svc := NewAuthService(m, jwt.NewProvider("secret", time.Hour))
	m.On("ExistsByEmail", ctx, "e@example.com").Return(false, errors.New("db down"))

	_, err := svc.Signup(ctx, &dto.SignupRequest{
		Email:     "e@example.com",
		Password:  "password1",
		FirstName: "A",
	})
	require.ErrorContains(t, err, "db down")
}

func TestAuthService_SignupInvalidUserEntity(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockUserRepository{}
	svc := NewAuthService(m, jwt.NewProvider("secret", time.Hour))
	m.On("ExistsByEmail", ctx, "u@example.com").Return(false, nil)

	_, err := svc.Signup(ctx, &dto.SignupRequest{
		Email:     "u@example.com",
		Password:  "x",
		FirstName: "A",
	})
	require.Error(t, err)
	var app *apperrors.AppError
	require.ErrorAs(t, err, &app)
	require.Equal(t, 400, app.StatusCode)
}

func TestAuthService_SignupCreateError(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockUserRepository{}
	svc := NewAuthService(m, jwt.NewProvider("secret", time.Hour))
	m.On("ExistsByEmail", ctx, "n@example.com").Return(false, nil)
	m.On("Create", ctx, mock.Anything).Return(errors.New("insert failed"))

	_, err := svc.Signup(ctx, &dto.SignupRequest{
		Email:     "n@example.com",
		Password:  "password1",
		FirstName: "N",
	})
	require.ErrorContains(t, err, "insert failed")
}

func TestAuthService_LoginUserNotFound(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockUserRepository{}
	svc := NewAuthService(m, jwt.NewProvider("secret", time.Hour))
	m.On("GetByEmail", ctx, "missing@example.com").Return(nil, apperrors.NewNotFoundError("User"))

	_, err := svc.Login(ctx, &dto.LoginRequest{Email: "missing@example.com", Password: "password1"})
	require.Error(t, err)
	require.True(t, apperrors.IsUnauthorized(err))
}

func TestAuthService_LoginRepositoryError(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockUserRepository{}
	svc := NewAuthService(m, jwt.NewProvider("secret", time.Hour))
	m.On("GetByEmail", ctx, "x@example.com").Return(nil, errors.New("timeout"))

	_, err := svc.Login(ctx, &dto.LoginRequest{Email: "x@example.com", Password: "password1"})
	require.ErrorContains(t, err, "timeout")
}

func TestAuthService_LoginInactiveUser(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockUserRepository{}
	svc := NewAuthService(m, jwt.NewProvider("secret", time.Hour))
	user, err := entity.NewUser("in@example.com", "password1", "I", "N", "", entity.RoleUser)
	require.NoError(t, err)
	user.IsActive = false
	m.On("GetByEmail", ctx, "in@example.com").Return(user, nil)

	_, err = svc.Login(ctx, &dto.LoginRequest{Email: "in@example.com", Password: "password1"})
	require.Error(t, err)
	require.True(t, apperrors.IsUnauthorized(err))
}

func TestAuthService_TokenGenerateError(t *testing.T) {
	ctx := context.Background()
	users := &mocks.MockUserRepository{}
	tokens := &mocks.MockTokenService{}
	svc := NewAuthService(users, tokens)

	users.On("ExistsByEmail", ctx, "tok@example.com").Return(false, nil)
	users.On("Create", ctx, mock.Anything).Return(nil)
	tokens.On("Generate", mock.Anything, "tok@example.com", entity.RoleUser).
		Return("", int64(0), errors.New("sign failed"))

	_, err := svc.Signup(ctx, &dto.SignupRequest{
		Email:     "tok@example.com",
		Password:  "password1",
		FirstName: "T",
	})
	require.Error(t, err)
	var app *apperrors.AppError
	require.ErrorAs(t, err, &app)
	require.Equal(t, 500, app.StatusCode)
}
