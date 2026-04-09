// internal/delivery/http/handler/response.go
package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/internal/shared/apperrors"
)

// ErrorPayload is returned for failed requests
type ErrorPayload struct {
	Error   string                 `json:"error"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// JSONError writes an application error with appropriate status
func JSONError(c *echo.Context, err error) error {
	var app *apperrors.AppError
	if errors.As(err, &app) {
		return c.JSON(app.StatusCode, ErrorPayload{Error: app.Message, Details: app.Details})
	}
	var he *echo.HTTPError
	if errors.As(err, &he) {
		code := he.Code
		if code == 0 {
			code = http.StatusInternalServerError
		}
		msg := he.Message
		if msg == "" {
			msg = http.StatusText(code)
		}
		return c.JSON(code, ErrorPayload{Error: fmt.Sprint(msg)})
	}
	code := apperrors.GetStatusCode(err)
	msg := err.Error()
	if msg == "" {
		msg = "request failed"
	}
	return c.JSON(code, ErrorPayload{Error: msg})
}

// JSONPaginated responds with data and pagination meta
func JSONPaginated(c *echo.Context, status int, data interface{}, page, pageSize int, total int64) error {
	pages := int(total) / pageSize
	if pageSize > 0 && int(total)%pageSize != 0 {
		pages++
	}
	if pages < 1 {
		pages = 1
	}
	return c.JSON(status, dto.PaginatedResponse{
		Data: data,
		Meta: dto.PaginatedMeta{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: pages,
		},
	})
}
