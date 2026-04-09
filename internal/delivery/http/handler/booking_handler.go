// internal/delivery/http/handler/booking_handler.go
package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http/middleware"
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

// Create creates a booking for the authenticated user.
//
// @Security BearerAuth
// @Summary Create booking
// @Description User must be authenticated; user id is taken from the JWT.
// @Tags bookings
// @Accept json
// @Produce json
// @Param body body dto.CreateBookingRequest true "Booking"
// @Success 201 {object} dto.BookingResponse
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Failure 409 {object} ErrorPayload
// @Router /bookings [post]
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

// MyBookings lists bookings for the authenticated user.
//
// @Security BearerAuth
// @Summary My bookings
// @Tags bookings
// @Produce json
// @Param page query int false "Page (1-based)" default(1)
// @Param page_size query int false "Items per page" default(20)
// @Success 200 {object} dto.BookingPage
// @Failure 401 {object} ErrorPayload
// @Router /bookings [get]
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

// AdminList lists all bookings (admin).
//
// @Security BearerAuth
// @Summary List bookings (admin)
// @Tags admin-bookings
// @Produce json
// @Param page query int false "Page (1-based)" default(1)
// @Param page_size query int false "Items per page" default(20)
// @Success 200 {object} dto.BookingPage
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Router /admin/bookings [get]
func (h *BookingHandler) AdminList(c *echo.Context) error {
	page, pageSize := queryPage(c, 1, 20)
	list, total, err := h.bookings.AdminList(c.Request().Context(), page, pageSize)
	if err != nil {
		return err
	}
	return JSONPaginated(c, http.StatusOK, dto.BookingsFromEntities(list), page, pageSize, total)
}

// AdminGet returns one booking with related user/room/hotel (admin).
//
// @Security BearerAuth
// @Summary Get booking (admin)
// @Tags admin-bookings
// @Produce json
// @Param id path string true "Booking ID" format(uuid)
// @Success 200 {object} dto.BookingResponse
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /admin/bookings/{id} [get]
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
