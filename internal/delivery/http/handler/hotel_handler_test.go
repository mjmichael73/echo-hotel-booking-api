package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	httphandler "github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http/handler"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/tests/mocks"
)

func TestHotelHandler_GetPublic_BadUUID(t *testing.T) {
	e := echoTest(t)
	hotels := &mocks.MockHotelRepository{}
	rooms := &mocks.MockRoomRepository{}
	h := httphandler.NewHotelHandler(application.NewHotelService(hotels), application.NewRoomService(rooms, hotels))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPathValues(echo.PathValues{{Name: "id", Value: "x"}})
	err := h.GetPublic(c)
	require.Error(t, err)
}

func TestHotelHandler_SearchPublic(t *testing.T) {
	ctx := context.Background()
	e := echoTest(t)
	repo := &mocks.MockHotelRepository{}
	hid := uuid.New()
	repo.On("Search", ctx, mock.Anything, 0, 20).Return([]*entity.Hotel{{BaseEntity: entity.BaseEntity{ID: hid}, Name: "Inn", IsActive: true}}, int64(1), nil)
	h := httphandler.NewHotelHandler(application.NewHotelService(repo), application.NewRoomService(&mocks.MockRoomRepository{}, repo))
	req := httptest.NewRequest(http.MethodGet, "/hotels?page=1&page_size=20", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	require.NoError(t, h.SearchPublic(c))
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestHotelHandler_ListAvailableRooms(t *testing.T) {
	ctx := context.Background()
	e := echoTest(t)
	hid := uuid.New()
	hotels := &mocks.MockHotelRepository{}
	rooms := &mocks.MockRoomRepository{}
	hotels.On("GetByID", ctx, hid).Return(&entity.Hotel{BaseEntity: entity.BaseEntity{ID: hid}, IsActive: true}, nil)
	rooms.On("GetAvailableRooms", ctx, hid, mock.Anything, mock.Anything, 0, 20).
		Return([]*entity.Room{}, int64(0), nil)
	h := httphandler.NewHotelHandler(application.NewHotelService(hotels), application.NewRoomService(rooms, hotels))
	req := httptest.NewRequest(http.MethodGet, "/?check_in=2030-01-01&check_out=2030-01-05", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPathValues(echo.PathValues{{Name: "id", Value: hid.String()}})
	require.NoError(t, h.ListAvailableRooms(c))
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestHotelHandler_CreateAdmin(t *testing.T) {
	ctx := context.Background()
	e := echoTest(t)
	repo := &mocks.MockHotelRepository{}
	repo.On("Create", ctx, mock.Anything).Return(nil)
	h := httphandler.NewHotelHandler(application.NewHotelService(repo), application.NewRoomService(&mocks.MockRoomRepository{}, repo))
	body := dto.CreateHotelRequest{Name: "HN", Address: "A", City: "C", Country: "K"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/admin/hotels", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	require.NoError(t, h.CreateAdmin(c))
	require.Equal(t, http.StatusCreated, rec.Code)
}
