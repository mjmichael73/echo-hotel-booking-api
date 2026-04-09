// internal/shared/apperrors/errors_test.go
package apperrors

import (
	stderrors "errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAppError_Error(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		err := NewAppError(ErrNotFound, "user not found", http.StatusNotFound)
		assert.Equal(t, "user not found", err.Error())
	})

	t.Run("without custom message", func(t *testing.T) {
		err := &AppError{Err: ErrNotFound, StatusCode: http.StatusNotFound}
		assert.Equal(t, ErrNotFound.Error(), err.Error())
	})
}

func TestNewNotFoundError(t *testing.T) {
	err := NewNotFoundError("Hotel")
	assert.Equal(t, "Hotel not found", err.Message)
	assert.Equal(t, http.StatusNotFound, err.StatusCode)
	assert.True(t, stderrors.Is(err, ErrNotFound))
}

func TestNewBadRequestError(t *testing.T) {
	err := NewBadRequestError("invalid email format")
	assert.Equal(t, "invalid email format", err.Message)
	assert.Equal(t, http.StatusBadRequest, err.StatusCode)
}

func TestNewUnauthorizedError(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		err := NewUnauthorizedError("invalid token")
		assert.Equal(t, "invalid token", err.Message)
	})

	t.Run("with default message", func(t *testing.T) {
		err := NewUnauthorizedError("")
		assert.Equal(t, "unauthorized access", err.Message)
	})
}

func TestGetStatusCode(t *testing.T) {
	tests := []struct {
		err      error
		expected int
	}{
		{ErrNotFound, http.StatusNotFound},
		{ErrAlreadyExists, http.StatusConflict},
		{ErrInvalidInput, http.StatusBadRequest},
		{ErrUnauthorized, http.StatusUnauthorized},
		{ErrForbidden, http.StatusForbidden},
		{stderrors.New("unknown error"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.err.Error(), func(t *testing.T) {
			assert.Equal(t, tt.expected, GetStatusCode(tt.err))
		})
	}
}

func TestIsNotFound(t *testing.T) {
	assert.True(t, IsNotFound(NewNotFoundError("test")))
	assert.True(t, IsNotFound(ErrNotFound))
	assert.False(t, IsNotFound(ErrUnauthorized))
}

func TestWithDetails(t *testing.T) {
	err := NewBadRequestError("validation failed")
	details := map[string]interface{}{
		"email": "invalid format",
		"name":  "required",
	}
	err = err.WithDetails(details)

	assert.Equal(t, details, err.Details)
}

func TestNewForbiddenConflictInternalValidation(t *testing.T) {
	f := NewForbiddenError("")
	assert.Equal(t, http.StatusForbidden, f.StatusCode)
	assert.Equal(t, "access forbidden", f.Message)

	c := NewConflictError("dup")
	assert.Equal(t, http.StatusConflict, c.StatusCode)

	in := NewInternalError(stderrors.New("x"))
	assert.Equal(t, http.StatusInternalServerError, in.StatusCode)

	v := NewValidationError("bad", map[string]interface{}{"k": "v"})
	assert.Equal(t, http.StatusBadRequest, v.StatusCode)
	assert.NotNil(t, v.Details)
}

func TestIsUnauthorized(t *testing.T) {
	assert.True(t, IsUnauthorized(NewUnauthorizedError("x")))
	assert.False(t, IsUnauthorized(NewNotFoundError("r")))
}

func TestGetStatusCode_AppError(t *testing.T) {
	assert.Equal(t, http.StatusTeapot, GetStatusCode(NewAppError(stderrors.New("e"), "msg", http.StatusTeapot)))
}
