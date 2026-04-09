// internal/delivery/http/handler/room_handler.go
package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
)

// RoomHandler serves admin room routes
type RoomHandler struct {
	rooms *application.RoomService
}

// NewRoomHandler constructs RoomHandler
func NewRoomHandler(rooms *application.RoomService) *RoomHandler {
	return &RoomHandler{rooms: rooms}
}

// CreateAdmin adds a room to a hotel (admin).
//
// @Security BearerAuth
// @Summary Create room
// @Tags admin-rooms
// @Accept json
// @Produce json
// @Param hotelID path string true "Hotel ID" format(uuid)
// @Param body body dto.CreateRoomRequest true "Room"
// @Success 201 {object} dto.RoomResponse
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /admin/hotels/{hotelID}/rooms [post]
func (h *RoomHandler) CreateAdmin(c *echo.Context) error {
	hotelID, err := parseUUIDParam(c, "hotelID")
	if err != nil {
		return err
	}
	var req dto.CreateRoomRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	room, err := h.rooms.CreateForHotel(c.Request().Context(), hotelID, &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, dto.RoomFromEntity(room))
}

// ListByHotelAdmin lists rooms for one hotel (admin).
//
// @Security BearerAuth
// @Summary List rooms by hotel (admin)
// @Tags admin-rooms
// @Produce json
// @Param hotelID path string true "Hotel ID" format(uuid)
// @Param page query int false "Page (1-based)" default(1)
// @Param page_size query int false "Items per page" default(20)
// @Success 200 {object} dto.RoomPage
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /admin/hotels/{hotelID}/rooms [get]
func (h *RoomHandler) ListByHotelAdmin(c *echo.Context) error {
	hotelID, err := parseUUIDParam(c, "hotelID")
	if err != nil {
		return err
	}
	page, pageSize := queryPage(c, 1, 20)
	list, total, err := h.rooms.ListByHotel(c.Request().Context(), hotelID, page, pageSize)
	if err != nil {
		return err
	}
	return JSONPaginated(c, http.StatusOK, dto.RoomPointersToResponse(list), page, pageSize, total)
}

// GetAdmin returns one room (admin).
//
// @Security BearerAuth
// @Summary Get room (admin)
// @Tags admin-rooms
// @Produce json
// @Param id path string true "Room ID" format(uuid)
// @Success 200 {object} dto.RoomResponse
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /admin/rooms/{id} [get]
func (h *RoomHandler) GetAdmin(c *echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	room, err := h.rooms.GetByID(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.RoomFromEntity(room))
}

// UpdateAdmin updates a room (admin).
//
// @Security BearerAuth
// @Summary Update room
// @Tags admin-rooms
// @Accept json
// @Produce json
// @Param id path string true "Room ID" format(uuid)
// @Param body body dto.UpdateRoomRequest true "Fields to update"
// @Success 200 {object} dto.RoomResponse
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /admin/rooms/{id} [put]
func (h *RoomHandler) UpdateAdmin(c *echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var req dto.UpdateRoomRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	room, err := h.rooms.Update(c.Request().Context(), id, &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.RoomFromEntity(room))
}

// DeleteAdmin deletes a room (admin).
//
// @Security BearerAuth
// @Summary Delete room
// @Tags admin-rooms
// @Param id path string true "Room ID" format(uuid)
// @Success 204
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /admin/rooms/{id} [delete]
func (h *RoomHandler) DeleteAdmin(c *echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.rooms.Delete(c.Request().Context(), id); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
