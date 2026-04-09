// internal/domain/repository/room_repository.go
package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// RoomFilter represents filters for room search
type RoomFilter struct {
	HotelID      uuid.UUID
	RoomType     entity.RoomType
	MinPrice     float64
	MaxPrice     float64
	MinCapacity  int
	IsAvailable  *bool
	CheckInDate  time.Time
	CheckOutDate time.Time
}

// RoomRepository defines the interface for room data operations
type RoomRepository interface {
	// Create creates a new room
	Create(ctx context.Context, room *entity.Room) error

	// GetByID retrieves a room by ID
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Room, error)

	// GetByIDWithHotel retrieves a room by ID with its hotel
	GetByIDWithHotel(ctx context.Context, id uuid.UUID) (*entity.Room, error)

	// Update updates an existing room
	Update(ctx context.Context, room *entity.Room) error

	// Delete soft deletes a room
	Delete(ctx context.Context, id uuid.UUID) error

	// ListByHotelID retrieves rooms for a specific hotel
	ListByHotelID(ctx context.Context, hotelID uuid.UUID, offset, limit int) ([]*entity.Room, int64, error)

	// Search searches rooms with filters
	Search(ctx context.Context, filter RoomFilter, offset, limit int) ([]*entity.Room, int64, error)

	// CheckAvailability checks if a room is available for given dates
	CheckAvailability(ctx context.Context, roomID uuid.UUID, checkIn, checkOut time.Time) (bool, error)

	// GetAvailableRooms retrieves available rooms for a hotel during given dates
	GetAvailableRooms(ctx context.Context, hotelID uuid.UUID, checkIn, checkOut time.Time, offset, limit int) ([]*entity.Room, int64, error)
}
