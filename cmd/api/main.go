// cmd/api/main.go
// @title Echo Hotel Booking API
// @version 1.0
// @description REST API for hotel search, room availability, customer bookings, and admin hotel/room management. Customer and admin JWT routes expect `Authorization: Bearer <token>`.
// @BasePath /api/v1

// @contact.name API Support

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT. Value: "Bearer " followed by the token from POST /auth/login or /auth/signup.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/config"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/application"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/database"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/jwt"
	infrarepo "github.com/mjmichael73/echo-hotel-booking-api/internal/infrastructure/repository"
	httpapi "github.com/mjmichael73/echo-hotel-booking-api/internal/delivery/http"

	_ "github.com/mjmichael73/echo-hotel-booking-api/docs/swagger"
)

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	db, err := connectDB(&cfg.Database)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer db.Close()

	if err := db.AutoMigrate(); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	ctx := context.Background()
	if err := database.NewSeeder(db, cfg).Run(ctx); err != nil {
		return fmt.Errorf("seed: %w", err)
	}

	gormDB := db.DB
	userRepo := infrarepo.NewUserRepository(gormDB)
	hotelRepo := infrarepo.NewHotelRepository(gormDB)
	roomRepo := infrarepo.NewRoomRepository(gormDB)
	bookingRepo := infrarepo.NewBookingRepository(gormDB)

	tokenSvc := jwt.NewProvider(cfg.JWT.Secret, application.TokenTTL(cfg.JWT.ExpirationHours))
	authSvc := application.NewAuthService(userRepo, tokenSvc)
	hotelSvc := application.NewHotelService(hotelRepo)
	roomSvc := application.NewRoomService(roomRepo, hotelRepo)
	bookingSvc := application.NewBookingService(bookingRepo, roomRepo, hotelRepo)

	e := echo.New()
	httpapi.Register(e, httpapi.Deps{
		Config:   cfg,
		Tokens:   tokenSvc,
		Auth:     authSvc,
		Hotels:   hotelSvc,
		Rooms:    roomSvc,
		Bookings: bookingSvc,
	})

	addr := ":" + cfg.Server.Port
	slog.Info("starting server", "addr", addr)
	if err := e.Start(addr); err != nil {
		return err
	}
	return nil
}

func connectDB(cfg *config.DatabaseConfig) (*database.Database, error) {
	var lastErr error
	for attempt := 1; attempt <= 10; attempt++ {
		db, err := database.NewPostgresDB(cfg)
		if err == nil {
			return db, nil
		}
		lastErr = err
		slog.Warn("database not ready, retrying", "attempt", attempt, "err", err)
		time.Sleep(time.Duration(attempt) * time.Second)
	}
	return nil, fmt.Errorf("after retries: %w", lastErr)
}
