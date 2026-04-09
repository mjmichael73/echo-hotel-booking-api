// internal/domain/repository/hotel_repository.go
package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// HotelFilter represents filters for hotel search
type HotelFilter struct {
	City       string
	Country    string
	MinRating  float64
	MaxRating  float64
	MinPrice   float64
	MaxPrice   float64
	IsActive   *bool
	SearchTerm string
}

// HotelRepository defines the interface for hotel data operations
type HotelRepository interface {
	// Create creates a new hotel
	Create(ctx context.Context, hotel *entity.Hotel) error

	// GetByID retrieves a hotel by ID
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Hotel, error)

	// GetByIDWithRooms retrieves a hotel by ID with its rooms
	GetByIDWithRooms(ctx context.Context, id uuid.UUID) (*entity.Hotel, error)

	// Update updates an existing hotel
	Update(ctx context.Context, hotel *entity.Hotel) error

	// Delete soft deletes a hotel
	Delete(ctx context.Context, id uuid.UUID) error

	// List retrieves hotels with pagination
	List(ctx context.Context, offset, limit int) ([]*entity.Hotel, int64, error)

	// Search searches hotels with filters
	Search(ctx context.Context, filter HotelFilter, offset, limit int) ([]*entity.Hotel, int64, error)

	// GetCities retrieves unique cities
	GetCities(ctx context.Context) ([]string, error)

	// GetCountries retrieves unique countries
	GetCountries(ctx context.Context) ([]string, error)
}
