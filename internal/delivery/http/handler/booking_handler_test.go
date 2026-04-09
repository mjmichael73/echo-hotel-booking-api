package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/port"
	httphandler "github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http/handler"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http/middleware"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/tests/mocks"
)

func TestBookingHandler_Create_MissingClaims(t *testing.T) {
	e := echoTest(t)
	br := &mocks.MockBookingRepository{}
	rr := &mocks.MockRoomRepository{}
	svc := application.NewBookingService(br, rr, &mocks.MockHotelRepository{})
	h := httphandler.NewBookingHandler(svc)
	req := tsReq(t, http.MethodPost, "/", dto.CreateBookingRequest{})
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	err := h.Create(c)
	require.Error(t, err)
}

func TestBookingHandler_Create_Success(t *testing.T) {
	ctx := context.Background()
	e := echoTest(t)
	uid := uuid.New()
	br := &mocks.MockBookingRepository{}
	rr := &mocks.MockRoomRepository{}
	hotelID := uuid.New()
	roomID := uuid.New()
	hotel := &entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}, IsActive: true}
	room := &entity.Room{
		BaseEntity: entity.BaseEntity{ID: roomID}, HotelID: hotelID, Hotel: hotel,
		PricePerNight: 50, Capacity: 2, IsAvailable: true,
	}
	checkIn := time.Now().UTC().Add(120 * time.Hour).Truncate(24 * time.Hour)
	checkOut := checkIn.Add(24 * time.Hour)
	rr.On("GetByIDWithHotel", ctx, roomID).Return(room, nil)
	rr.On("CheckAvailability", ctx, roomID, mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).
		Return(true, nil)
	br.On("Create", ctx, mock.Anything).Return(nil)

	svc := application.NewBookingService(br, rr, &mocks.MockHotelRepository{})
	h := httphandler.NewBookingHandler(svc)
	body := dto.CreateBookingRequest{
		RoomID: roomID.String(), CheckInDate: checkIn.Format("2006-01-02"),
		CheckOutDate: checkOut.Format("2006-01-02"), GuestCount: 1,
	}
	req := tsReq(t, http.MethodPost, "/", body)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(middleware.ClaimsContextKey, &port.TokenClaims{UserID: uid.String()})

	require.NoError(t, h.Create(c))
	require.Equal(t, http.StatusCreated, rec.Code)
}

func TestBookingHandler_MyBookings(t *testing.T) {
	ctx := context.Background()
	e := echoTest(t)
	uid := uuid.New()
	br := &mocks.MockBookingRepository{}
	br.On("ListByUserID", ctx, uid, 0, 20).Return([]*entity.Booking{}, int64(0), nil)
	svc := application.NewBookingService(br, &mocks.MockRoomRepository{}, &mocks.MockHotelRepository{})
	h := httphandler.NewBookingHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/bookings", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(middleware.ClaimsContextKey, &port.TokenClaims{UserID: uid.String()})
	require.NoError(t, h.MyBookings(c))
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestBookingHandler_AdminGet(t *testing.T) {
	ctx := context.Background()
	e := echoTest(t)
	bid := uuid.New()
	br := &mocks.MockBookingRepository{}
	br.On("GetByIDWithDetails", ctx, bid).Return(&entity.Booking{BaseEntity: entity.BaseEntity{ID: bid}}, nil)
	svc := application.NewBookingService(br, &mocks.MockRoomRepository{}, &mocks.MockHotelRepository{})
	h := httphandler.NewBookingHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPathValues(echo.PathValues{{Name: "id", Value: bid.String()}})
	require.NoError(t, h.AdminGet(c))
	require.Equal(t, http.StatusOK, rec.Code)
}

func tsReq(t *testing.T, method, path string, body any) *http.Request {
	t.Helper()
	b, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	return req
}
