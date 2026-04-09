package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	httphandler "github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http/handler"
	"github.com/mjmichael73/echo-hotel-booking-api/tests/mocks"
)

func TestRoomHandler_DeleteAdmin(t *testing.T) {
	ctx := context.Background()
	e := echoTest(t)
	rid := uuid.New()
	rooms := &mocks.MockRoomRepository{}
	rooms.On("Delete", ctx, rid).Return(nil)
	hotels := &mocks.MockHotelRepository{}
	h := httphandler.NewRoomHandler(application.NewRoomService(rooms, hotels))
	req := httptest.NewRequest(http.MethodDelete, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPathValues(echo.PathValues{{Name: "id", Value: rid.String()}})
	require.NoError(t, h.DeleteAdmin(c))
	require.Equal(t, http.StatusNoContent, rec.Code)
}
