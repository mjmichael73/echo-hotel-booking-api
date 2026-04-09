package handler_test

import (
	"testing"

	"github.com/labstack/echo/v5"

	httpapi "github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http"
)

func echoTest(t *testing.T) *echo.Echo {
	t.Helper()
	e := echo.New()
	e.Validator = httpapi.NewRequestValidator()
	e.HTTPErrorHandler = httpapi.HTTPErrorHandler
	return e
}
