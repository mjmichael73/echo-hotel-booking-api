// internal/delivery/http/handler/hotel_handler.go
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

// SearchPublic lists hotels with optional filters (public).
//
// @Summary Search hotels
// @Tags hotels
// @Produce json
// @Param city query string false "Filter by city"
// @Param country query string false "Filter by country"
// @Param min_rating query number false "Minimum rating"
// @Param max_rating query number false "Maximum rating"
// @Param min_price query number false "Minimum nightly room price"
// @Param max_price query number false "Maximum nightly room price"
// @Param search query string false "Search term"
// @Param page query int false "Page (1-based)" default(1)
// @Param page_size query int false "Items per page" default(20)
// @Success 200 {object} dto.HotelPage
// @Failure 400 {object} ErrorPayload
// @Router /hotels [get]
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

// GetPublic returns one hotel by ID (public).
//
// @Summary Get hotel
// @Tags hotels
// @Produce json
// @Param id path string true "Hotel ID" format(uuid)
// @Success 200 {object} dto.HotelResponse
// @Failure 400 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /hotels/{id} [get]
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

// ListRoomsPublic lists rooms for a hotel (public).
//
// @Summary List hotel rooms
// @Tags hotels
// @Produce json
// @Param id path string true "Hotel ID" format(uuid)
// @Param page query int false "Page (1-based)" default(1)
// @Param page_size query int false "Items per page" default(20)
// @Success 200 {object} dto.RoomPage
// @Failure 400 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /hotels/{id}/rooms [get]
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

// ListAvailableRooms lists rooms available for a date range (public).
//
// @Summary List available rooms
// @Tags hotels
// @Produce json
// @Param id path string true "Hotel ID" format(uuid)
// @Param check_in query string true "Check-in date (YYYY-MM-DD)"
// @Param check_out query string true "Check-out date (YYYY-MM-DD)"
// @Param page query int false "Page (1-based)" default(1)
// @Param page_size query int false "Items per page" default(20)
// @Success 200 {object} dto.RoomPage
// @Failure 400 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /hotels/{id}/rooms/available [get]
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

// ListAdmin lists all hotels (admin).
//
// @Security BearerAuth
// @Summary List hotels (admin)
// @Tags admin-hotels
// @Produce json
// @Param page query int false "Page (1-based)" default(1)
// @Param page_size query int false "Items per page" default(20)
// @Success 200 {object} dto.HotelPage
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Router /admin/hotels [get]
func (h *HotelHandler) ListAdmin(c *echo.Context) error {
	page, pageSize := queryPage(c, 1, 20)
	list, total, err := h.hotels.ListAdmin(c.Request().Context(), page, pageSize)
	if err != nil {
		return err
	}
	return JSONPaginated(c, http.StatusOK, dto.HotelsFromEntities(list), page, pageSize, total)
}

// GetAdmin returns one hotel for administration.
//
// @Security BearerAuth
// @Summary Get hotel (admin)
// @Tags admin-hotels
// @Produce json
// @Param id path string true "Hotel ID" format(uuid)
// @Param include_rooms query bool false "When true, embed rooms in the response"
// @Success 200 {object} dto.HotelResponse
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /admin/hotels/{id} [get]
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

// CreateAdmin creates a hotel (admin).
//
// @Security BearerAuth
// @Summary Create hotel
// @Tags admin-hotels
// @Accept json
// @Produce json
// @Param body body dto.CreateHotelRequest true "Hotel"
// @Success 201 {object} dto.HotelResponse
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Router /admin/hotels [post]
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

// UpdateAdmin updates a hotel (admin).
//
// @Security BearerAuth
// @Summary Update hotel
// @Tags admin-hotels
// @Accept json
// @Produce json
// @Param id path string true "Hotel ID" format(uuid)
// @Param body body dto.UpdateHotelRequest true "Fields to update"
// @Success 200 {object} dto.HotelResponse
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /admin/hotels/{id} [put]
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

// DeleteAdmin deletes a hotel (admin).
//
// @Security BearerAuth
// @Summary Delete hotel
// @Tags admin-hotels
// @Param id path string true "Hotel ID" format(uuid)
// @Success 204
// @Failure 400 {object} ErrorPayload
// @Failure 401 {object} ErrorPayload
// @Failure 403 {object} ErrorPayload
// @Failure 404 {object} ErrorPayload
// @Router /admin/hotels/{id} [delete]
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
