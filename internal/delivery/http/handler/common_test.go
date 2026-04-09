package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
)

func TestParseDateRange(t *testing.T) {
	a, b, err := parseDateRange("2030-01-01", "2030-01-05")
	require.NoError(t, err)
	require.True(t, b.After(a))

	_, _, err = parseDateRange("bad", "2030-01-05")
	require.Error(t, err)

	_, _, err = parseDateRange("2030-01-01", "not-a-date")
	require.Error(t, err)
}

func TestParseUUIDParam(t *testing.T) {
	e := echo.New()
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPathValues(echo.PathValues{{Name: "id", Value: id.String()}})
	parsed, err := parseUUIDParam(c, "id")
	require.NoError(t, err)
	require.Equal(t, id, parsed)

	c.SetPathValues(echo.PathValues{{Name: "id", Value: "not-uuid"}})
	_, err = parseUUIDParam(c, "id")
	require.Error(t, err)
}

func TestQueryPage(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/?page=2&page_size=15", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	page, size := queryPage(c, 1, 20)
	require.Equal(t, 2, page)
	require.Equal(t, 15, size)

	req = httptest.NewRequest(http.MethodGet, "/?page=0&page_size=abc", nil)
	c = e.NewContext(req, rec)
	page, size = queryPage(c, 3, 7)
	require.Equal(t, 3, page)
	require.Equal(t, 7, size)
}

func TestParseDateRange_UsesUTC(t *testing.T) {
	a, b, err := parseDateRange("2030-06-01", "2030-06-02")
	require.NoError(t, err)
	require.Equal(t, time.UTC, a.Location())
	require.Equal(t, time.UTC, b.Location())
}
