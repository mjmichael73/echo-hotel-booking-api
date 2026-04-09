// internal/interfaces/http/handler/common.go
package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

const dateLayout = "2006-01-02"

func parseDateRange(checkInStr, checkOutStr string) (checkIn, checkOut time.Time, err error) {
	checkIn, err = time.ParseInLocation(dateLayout, checkInStr, time.UTC)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("invalid check_in (use YYYY-MM-DD)")
	}
	checkOut, err = time.ParseInLocation(dateLayout, checkOutStr, time.UTC)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("invalid check_out (use YYYY-MM-DD)")
	}
	return checkIn, checkOut, nil
}

func parseUUIDParam(c *echo.Context, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		return uuid.Nil, echo.NewHTTPError(http.StatusBadRequest, "invalid "+name)
	}
	return id, nil
}

func queryPage(c *echo.Context, defPage, defSize int) (page, pageSize int) {
	page = defPage
	pageSize = defSize
	if s := c.QueryParam("page"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			page = v
		}
	}
	if s := c.QueryParam("page_size"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			pageSize = v
		}
	}
	return page, pageSize
}
