//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/config"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/database"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/jwt"
	infrarepo "github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/repository"
	httpapi "github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http"
)

func TestIntegration_BookingFlow(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	ctx := context.Background()

	c, err := postgres.Run(ctx, "postgres:16-alpine", postgres.WithDatabase("hotel_integration"))
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = c.Terminate(context.Background())
	})

	endpoint, err := c.PortEndpoint(ctx, "5432/tcp", "")
	require.NoError(t, err)
	host, port, err := net.SplitHostPort(endpoint)
	require.NoError(t, err)

	cfg := &config.Config{
		Server: config.ServerConfig{
			Port:        "0",
			Environment: "development",
		},
		Database: config.DatabaseConfig{
			Host:     host,
			Port:     port,
			User:     "postgres",
			Password: "postgres",
			DBName:   "hotel_integration",
			SSLMode:  "disable",
		},
		JWT: config.JWTConfig{
			Secret:          "integration-test-jwt-secret",
			ExpirationHours: 24,
		},
		Admin: config.AdminConfig{
			Email:    "admin@integration.test",
			Password: "adminpass1",
		},
	}
	require.NoError(t, cfg.Validate())

	var db *database.Database
	require.Eventually(t, func() bool {
		var err error
		db, err = database.NewPostgresDB(&cfg.Database)
		return err == nil
	}, 60*time.Second, time.Second, "postgres should accept connections")

	require.NotNil(t, db)
	t.Cleanup(func() { _ = db.Close() })

	require.NoError(t, db.AutoMigrate())
	require.NoError(t, database.NewSeeder(db, cfg).Run(ctx))

	gormDB := db.DB
	tok := jwt.NewProvider(cfg.JWT.Secret, application.TokenTTL(cfg.JWT.ExpirationHours))
	userRepo := infrarepo.NewUserRepository(gormDB)
	hotelRepo := infrarepo.NewHotelRepository(gormDB)
	roomRepo := infrarepo.NewRoomRepository(gormDB)
	bookingRepo := infrarepo.NewBookingRepository(gormDB)
	deps := httpapi.Deps{
		Config:   cfg,
		Tokens:   tok,
		Auth:     application.NewAuthService(userRepo, tok),
		Hotels:   application.NewHotelService(hotelRepo),
		Rooms:    application.NewRoomService(roomRepo, hotelRepo),
		Bookings: application.NewBookingService(bookingRepo, roomRepo, hotelRepo),
	}

	e := echo.New()
	httpapi.Register(e, deps)
	srv := httptest.NewServer(e)
	t.Cleanup(srv.Close)

	// --- signup & login user ---
	signupBody := dto.SignupRequest{
		Email:     "guest@integration.test",
		Password:  "guestpass1",
		FirstName: "Guest",
		LastName:  "One",
	}
	b, _ := json.Marshal(signupBody)
	res, err := http.Post(srv.URL+"/api/v1/auth/signup", "application/json", bytes.NewReader(b))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var authReg dto.AuthResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&authReg))
	_ = res.Body.Close()
	require.NotEmpty(t, authReg.Token)

	// --- admin login ---
	loginBody := dto.LoginRequest{Email: cfg.Admin.Email, Password: cfg.Admin.Password}
	b, _ = json.Marshal(loginBody)
	res, err = http.Post(srv.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(b))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	var adminAuth dto.AuthResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&adminAuth))
	_ = res.Body.Close()

	// --- create hotel ---
	hotelReq := dto.CreateHotelRequest{
		Name:    "Integration Inn",
		Address: "1 Test St",
		City:    "Testville",
		Country: "TC",
		Rating:  4.5,
	}
	hb, _ := json.Marshal(hotelReq)
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/admin/hotels", bytes.NewReader(hb))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminAuth.Token)
	res, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var hotel dto.HotelResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&hotel))
	_ = res.Body.Close()

	// --- create room ---
	roomReq := dto.CreateRoomRequest{
		RoomNumber:    "101",
		RoomType:      "double",
		PricePerNight: 120,
		Capacity:      2,
	}
	rb, _ := json.Marshal(roomReq)
	req, err = http.NewRequest(http.MethodPost, srv.URL+"/api/v1/admin/hotels/"+hotel.ID+"/rooms", bytes.NewReader(rb))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminAuth.Token)
	res, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var room dto.RoomResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&room))
	_ = res.Body.Close()

	// --- book room ---
	checkIn := time.Now().UTC().Add(96 * time.Hour).Truncate(24 * time.Hour)
	checkOut := checkIn.Add(24 * time.Hour)
	bookReq := dto.CreateBookingRequest{
		RoomID:       room.ID,
		CheckInDate:  checkIn.Format("2006-01-02"),
		CheckOutDate: checkOut.Format("2006-01-02"),
		GuestCount:   2,
	}
	bb, _ := json.Marshal(bookReq)
	req, err = http.NewRequest(http.MethodPost, srv.URL+"/api/v1/bookings", bytes.NewReader(bb))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+authReg.Token)
	res, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var booking dto.BookingResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&booking))
	_ = res.Body.Close()
	require.Equal(t, "confirmed", booking.Status)

	// --- list my bookings ---
	req, err = http.NewRequest(http.MethodGet, srv.URL+"/api/v1/bookings", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+authReg.Token)
	res, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	var list dto.PaginatedResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&list))
	_ = res.Body.Close()
	data, _ := json.Marshal(list.Data)
	var bookings []dto.BookingResponse
	require.NoError(t, json.Unmarshal(data, &bookings))
	require.GreaterOrEqual(t, len(bookings), 1)
}
