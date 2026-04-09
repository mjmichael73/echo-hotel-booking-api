// internal/interfaces/http/handler/booking_handler.go
package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/interfaces/http/middleware"
)

// BookingHandler serves booking endpoints
type BookingHandler struct {
	bookings *application.BookingService
}

// NewBookingHandler constructs BookingHandler
func NewBookingHandler(bookings *application.BookingService) *BookingHandler {
	return &BookingHandler{bookings: bookings}
}

func userIDFromJWT(c *echo.Context) (uuid.UUID, error) {
	claims, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return uuid.Nil, echo.NewHTTPError(http.StatusUnauthorized, "missing claims")
	}
	uid, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid subject")
	}
	return uid, nil
}

// Create POST /bookings
func (h *BookingHandler) Create(c *echo.Context) error {
	userID, err := userIDFromJWT(c)
	if err != nil {
		return err
	}
	var req dto.CreateBookingRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	b, err := h.bookings.CreateForUser(c.Request().Context(), userID, &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, dto.BookingFromEntity(b))
}

// MyBookings GET /bookings
func (h *BookingHandler) MyBookings(c *echo.Context) error {
	userID, err := userIDFromJWT(c)
	if err != nil {
		return err
	}
	page, pageSize := queryPage(c, 1, 20)
	list, total, err := h.bookings.ListForUser(c.Request().Context(), userID, page, pageSize)
	if err != nil {
		return err
	}
	return JSONPaginated(c, http.StatusOK, dto.BookingsFromEntities(list), page, pageSize, total)
}

// AdminList GET /admin/bookings
func (h *BookingHandler) AdminList(c *echo.Context) error {
	page, pageSize := queryPage(c, 1, 20)
	list, total, err := h.bookings.AdminList(c.Request().Context(), page, pageSize)
	if err != nil {
		return err
	}
	return JSONPaginated(c, http.StatusOK, dto.BookingsFromEntities(list), page, pageSize, total)
}

// AdminGet GET /admin/bookings/:id
func (h *BookingHandler) AdminGet(c *echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	b, err := h.bookings.AdminGet(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.BookingFromEntity(b))
}
