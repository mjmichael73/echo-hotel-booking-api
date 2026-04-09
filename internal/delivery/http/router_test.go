package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/config"
	httputil "github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http/handler"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/jwt"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/internal/shared/apperrors"
	"github.com/mjmichael73/echo-hotel-booking-api/tests/mocks"
)

func TestHTTPErrorHandler_AppError(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = HTTPErrorHandler
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	HTTPErrorHandler(c, apperrors.NewBadRequestError("nope"))
	require.Equal(t, http.StatusBadRequest, rec.Code)
	var body httputil.ErrorPayload
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	require.Equal(t, "nope", body.Error)
}

func TestHTTPErrorHandler_UnknownError(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = HTTPErrorHandler
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	HTTPErrorHandler(c, errors.New("fail"))
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func testDeps(t *testing.T) Deps {
	t.Helper()
	cfg := &config.Config{}
	tok := jwt.NewProvider("router-test-secret", time.Hour)
	h := &mocks.MockHotelRepository{}
	r := &mocks.MockRoomRepository{}
	return Deps{
		Config:   cfg,
		Tokens:   tok,
		Auth:     application.NewAuthService(&mocks.MockUserRepository{}, tok),
		Hotels:   application.NewHotelService(h),
		Rooms:    application.NewRoomService(r, h),
		Bookings: application.NewBookingService(&mocks.MockBookingRepository{}, r, h),
	}
}

func TestRegister_Health(t *testing.T) {
	e := echo.New()
	Register(e, testDeps(t))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestRegister_SwaggerDoc(t *testing.T) {
	e := echo.New()
	Register(e, testDeps(t))
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
}
