// internal/delivery/http/validator.go
package httpapi

import (
	"errors"

	"github.com/go-playground/validator/v10"

	apperrors "github.com/mjmichael73/echo-hotel-booking-api/internal/shared/apperrors"
)

// RequestValidator implements echo.Validator using go-playground/validator
type RequestValidator struct {
	v *validator.Validate
}

// NewRequestValidator constructs the default validator
func NewRequestValidator() *RequestValidator {
	return &RequestValidator{v: validator.New()}
}

// Validate runs struct tags on i
func (rv *RequestValidator) Validate(i interface{}) error {
	if err := rv.v.Struct(i); err != nil {
		details := map[string]interface{}{}
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			for _, fe := range ve {
				details[fe.Field()] = fe.Tag()
			}
		} else {
			details["message"] = err.Error()
		}
		return apperrors.NewValidationError("validation failed", details)
	}
	return nil
}
