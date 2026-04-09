// internal/delivery/http/router.go
package httpapi

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	echoSwagger "github.com/swaggo/echo-swagger/v2"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/port"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/config"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	httputil "github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http/handler"
	echomw "github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http/middleware"
)

// Deps aggregates services and infrastructure for routing
type Deps struct {
	Config   *config.Config
	Tokens   port.TokenService
	Auth     *application.AuthService
	Hotels   *application.HotelService
	Rooms    *application.RoomService
	Bookings *application.BookingService
}

// Register attaches all routes to the Echo instance
func Register(e *echo.Echo, d Deps) {
	e.Validator = NewRequestValidator()
	e.HTTPErrorHandler = HTTPErrorHandler

	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	v1 := e.Group("/api/v1")

	v1.GET("/health", httputil.Health)

	authH := httputil.NewAuthHandler(d.Auth)
	v1.POST("/auth/login", authH.Login)
	v1.POST("/auth/signup", authH.Signup)

	hotelH := httputil.NewHotelHandler(d.Hotels, d.Rooms)
	v1.GET("/hotels", hotelH.SearchPublic)
	v1.GET("/hotels/:id/rooms/available", hotelH.ListAvailableRooms)
	v1.GET("/hotels/:id/rooms", hotelH.ListRoomsPublic)
	v1.GET("/hotels/:id", hotelH.GetPublic)

	jwtMw := echomw.JWT(d.Tokens)
	bookingH := httputil.NewBookingHandler(d.Bookings)

	userBookings := v1.Group("", jwtMw)
	userBookings.POST("/bookings", bookingH.Create)
	userBookings.GET("/bookings", bookingH.MyBookings)

	admin := v1.Group("/admin", jwtMw, echomw.RequireRole(entity.RoleAdmin))
	admin.GET("/hotels", hotelH.ListAdmin)
	admin.POST("/hotels", hotelH.CreateAdmin)
	admin.GET("/hotels/:id", hotelH.GetAdmin)
	admin.PUT("/hotels/:id", hotelH.UpdateAdmin)
	admin.DELETE("/hotels/:id", hotelH.DeleteAdmin)

	roomH := httputil.NewRoomHandler(d.Rooms)
	admin.POST("/hotels/:hotelID/rooms", roomH.CreateAdmin)
	admin.GET("/hotels/:hotelID/rooms", roomH.ListByHotelAdmin)
	admin.GET("/rooms/:id", roomH.GetAdmin)
	admin.PUT("/rooms/:id", roomH.UpdateAdmin)
	admin.DELETE("/rooms/:id", roomH.DeleteAdmin)

	admin.GET("/bookings", bookingH.AdminList)
	admin.GET("/bookings/:id", bookingH.AdminGet)
}

// HTTPErrorHandler is Echo's centralized error handler
func HTTPErrorHandler(c *echo.Context, err error) {
	if r, _ := echo.UnwrapResponse(c.Response()); r != nil && r.Committed {
		return
	}
	_ = httputil.JSONError(c, err)
}
