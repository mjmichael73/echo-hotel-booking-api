// internal/delivery/http/handler/health.go
package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// Health returns API readiness status.
//
// @Summary Health check
// @Description Liveness/readiness probe for the API process
// @Tags system
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func Health(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
