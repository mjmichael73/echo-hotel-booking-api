package httpapi

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/internal/shared/apperrors"
)

func TestRequestValidator_Validate_Success(t *testing.T) {
	v := NewRequestValidator()
	err := v.Validate(&dto.LoginRequest{Email: "a@b.com", Password: "secret12"})
	require.NoError(t, err)
}

func TestRequestValidator_Validate_ValidationErrors(t *testing.T) {
	v := NewRequestValidator()
	err := v.Validate(&dto.LoginRequest{Email: "not-email", Password: "x"})
	require.Error(t, err)
	var app *apperrors.AppError
	require.ErrorAs(t, err, &app)
	require.Equal(t, 400, app.StatusCode)
	require.NotEmpty(t, app.Details)
}
