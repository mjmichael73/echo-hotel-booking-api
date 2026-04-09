// internal/interfaces/http/handler/room_handler.go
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

// CreateAdmin POST /admin/hotels/:hotelID/rooms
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

// ListByHotelAdmin GET /admin/hotels/:hotelID/rooms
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

// GetAdmin GET /admin/rooms/:id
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

// UpdateAdmin PUT /admin/rooms/:id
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

// DeleteAdmin DELETE /admin/rooms/:id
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
