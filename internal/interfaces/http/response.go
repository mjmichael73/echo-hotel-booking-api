// internal/interfaces/http/response.go
package httpapi

import (
	"github.com/labstack/echo/v5"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/interfaces/http/handler"
)

// HTTPErrorHandler is Echo's centralized error handler
func HTTPErrorHandler(c *echo.Context, err error) {
	if r, _ := echo.UnwrapResponse(c.Response()); r != nil && r.Committed {
		return
	}
	_ = handler.JSONError(c, err)
}
