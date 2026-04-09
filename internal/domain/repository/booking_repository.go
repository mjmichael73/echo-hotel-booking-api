// internal/domain/repository/booking_repository.go
package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// BookingFilter represents filters for booking search
type BookingFilter struct {
	UserID    uuid.UUID
	HotelID   uuid.UUID
	RoomID    uuid.UUID
	Status    entity.BookingStatus
	StartDate time.Time
	EndDate   time.Time
}

// BookingRepository defines the interface for booking data operations
type BookingRepository interface {
	// Create creates a new booking
	Create(ctx context.Context, booking *entity.Booking) error

	// GetByID retrieves a booking by ID
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Booking, error)

	// GetByIDWithDetails retrieves a booking by ID with user, room, and hotel details
	GetByIDWithDetails(ctx context.Context, id uuid.UUID) (*entity.Booking, error)

	// Update updates an existing booking
	Update(ctx context.Context, booking *entity.Booking) error

	// Delete soft deletes a booking
	Delete(ctx context.Context, id uuid.UUID) error

	// List retrieves bookings with pagination
	List(ctx context.Context, offset, limit int) ([]*entity.Booking, int64, error)

	// ListByUserID retrieves bookings for a specific user
	ListByUserID(ctx context.Context, userID uuid.UUID, offset, limit int) ([]*entity.Booking, int64, error)

	// ListByHotelID retrieves bookings for a specific hotel
	ListByHotelID(ctx context.Context, hotelID uuid.UUID, offset, limit int) ([]*entity.Booking, int64, error)

	// Search searches bookings with filters
	Search(ctx context.Context, filter BookingFilter, offset, limit int) ([]*entity.Booking, int64, error)

	// GetConflictingBookings retrieves bookings that conflict with given dates
	GetConflictingBookings(ctx context.Context, roomID uuid.UUID, checkIn, checkOut time.Time, excludeBookingID *uuid.UUID) ([]*entity.Booking, error)
}
