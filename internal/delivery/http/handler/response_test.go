package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/internal/shared/apperrors"
)

func TestJSONError_AppError(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	err := JSONError(c, apperrors.NewNotFoundError("Thing"))
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, rec.Code)
	var body ErrorPayload
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	require.Contains(t, body.Error, "not found")
}

func TestJSONError_HTTPError(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	err := JSONError(c, echo.NewHTTPError(http.StatusTeapot, "short"))
	require.NoError(t, err)
	require.Equal(t, http.StatusTeapot, rec.Code)
}

func TestJSONError_Generic(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	err := JSONError(c, errors.New("boom"))
	require.NoError(t, err)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestJSONPaginated(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	data := []dto.HotelResponse{{Name: "H"}}
	err := JSONPaginated(c, http.StatusOK, data, 1, 10, 25)
	require.NoError(t, err)
	var wrap dto.PaginatedResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&wrap))
	require.Equal(t, int64(25), wrap.Meta.Total)
	require.Equal(t, 3, wrap.Meta.TotalPages)
}
