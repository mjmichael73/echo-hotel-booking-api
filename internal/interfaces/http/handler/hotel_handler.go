// internal/interfaces/http/handler/hotel_handler.go
package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
)

// HotelHandler serves public hotel search and admin CRUD
type HotelHandler struct {
	hotels *application.HotelService
	rooms  *application.RoomService
}

// NewHotelHandler constructs HotelHandler
func NewHotelHandler(hotels *application.HotelService, rooms *application.RoomService) *HotelHandler {
	return &HotelHandler{hotels: hotels, rooms: rooms}
}

// SearchPublic GET /hotels
func (h *HotelHandler) SearchPublic(c *echo.Context) error {
	var q dto.HotelSearchRequest
	if err := c.Bind(&q); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid query parameters")
	}
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 20
	}
	list, total, err := h.hotels.SearchPublic(c.Request().Context(), q)
	if err != nil {
		return err
	}
	return JSONPaginated(c, http.StatusOK, dto.HotelsFromEntities(list), q.Page, q.PageSize, total)
}

// GetPublic GET /hotels/:id
func (h *HotelHandler) GetPublic(c *echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	hotel, err := h.hotels.GetPublic(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.HotelFromEntity(hotel))
}

// ListRoomsPublic GET /hotels/:id/rooms
func (h *HotelHandler) ListRoomsPublic(c *echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	page, pageSize := queryPage(c, 1, 20)
	list, total, err := h.rooms.ListPublicForHotel(c.Request().Context(), id, page, pageSize)
	if err != nil {
		return err
	}
	return JSONPaginated(c, http.StatusOK, dto.RoomPointersToResponse(list), page, pageSize, total)
}

// ListAvailableRooms GET /hotels/:id/rooms/available
func (h *HotelHandler) ListAvailableRooms(c *echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var q dto.AvailableRoomsRequest
	if err := c.Bind(&q); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid query parameters")
	}
	if err := c.Validate(&q); err != nil {
		return err
	}
	checkIn, checkOut, perr := parseDateRange(q.CheckInDate, q.CheckOutDate)
	if perr != nil {
		return echo.NewHTTPError(http.StatusBadRequest, perr.Error())
	}
	page, pageSize := q.Page, q.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	list, total, err := h.rooms.AvailableForHotel(c.Request().Context(), id, checkIn, checkOut, page, pageSize)
	if err != nil {
		return err
	}
	return JSONPaginated(c, http.StatusOK, dto.RoomPointersToResponse(list), page, pageSize, total)
}

// --- Admin ---

// ListAdmin GET /admin/hotels
func (h *HotelHandler) ListAdmin(c *echo.Context) error {
	page, pageSize := queryPage(c, 1, 20)
	list, total, err := h.hotels.ListAdmin(c.Request().Context(), page, pageSize)
	if err != nil {
		return err
	}
	return JSONPaginated(c, http.StatusOK, dto.HotelsFromEntities(list), page, pageSize, total)
}

// GetAdmin GET /admin/hotels/:id
func (h *HotelHandler) GetAdmin(c *echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	withRooms := c.QueryParam("include_rooms") == "true"
	hotel, err := h.hotels.GetAdmin(c.Request().Context(), id, withRooms)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.HotelFromEntity(hotel))
}

// CreateAdmin POST /admin/hotels
func (h *HotelHandler) CreateAdmin(c *echo.Context) error {
	var req dto.CreateHotelRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	hotel, err := h.hotels.Create(c.Request().Context(), &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, dto.HotelFromEntity(hotel))
}

// UpdateAdmin PUT /admin/hotels/:id
func (h *HotelHandler) UpdateAdmin(c *echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var req dto.UpdateHotelRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	hotel, err := h.hotels.Update(c.Request().Context(), id, &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.HotelFromEntity(hotel))
}

// DeleteAdmin DELETE /admin/hotels/:id
func (h *HotelHandler) DeleteAdmin(c *echo.Context) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.hotels.Delete(c.Request().Context(), id); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
