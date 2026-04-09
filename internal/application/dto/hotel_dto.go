// internal/application/dto/hotel_dto.go
package dto

import (
	"time"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// CreateHotelRequest represents hotel creation data
type CreateHotelRequest struct {
	Name        string  `json:"name" validate:"required,min=2,max=255"`
	Description string  `json:"description" validate:"max=2000"`
	Address     string  `json:"address" validate:"required,max=500"`
	City        string  `json:"city" validate:"required,max=100"`
	Country     string  `json:"country" validate:"required,max=100"`
	Rating      float64 `json:"rating" validate:"omitempty,min=0,max=5"`
	Amenities   string  `json:"amenities"`
	Images      string  `json:"images"`
}

// UpdateHotelRequest represents hotel update data
type UpdateHotelRequest struct {
	Name        string   `json:"name" validate:"omitempty,min=2,max=255"`
	Description string   `json:"description" validate:"omitempty,max=2000"`
	Address     string   `json:"address" validate:"omitempty,max=500"`
	City        string   `json:"city" validate:"omitempty,max=100"`
	Country     string   `json:"country" validate:"omitempty,max=100"`
	Rating      *float64 `json:"rating" validate:"omitempty,min=0,max=5"`
	Amenities   string   `json:"amenities"`
	Images      string   `json:"images"`
	IsActive    *bool    `json:"is_active"`
}

// HotelResponse represents hotel data in API responses
type HotelResponse struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Address     string         `json:"address"`
	City        string         `json:"city"`
	Country     string         `json:"country"`
	Rating      float64        `json:"rating"`
	Amenities   string         `json:"amenities,omitempty"`
	Images      string         `json:"images,omitempty"`
	IsActive    bool           `json:"is_active"`
	CreatedAt   time.Time      `json:"created_at"`
	Rooms       []RoomResponse `json:"rooms,omitempty"`
}

// HotelSearchRequest represents hotel search parameters
type HotelSearchRequest struct {
	City       string  `query:"city"`
	Country    string  `query:"country"`
	MinRating  float64 `query:"min_rating"`
	MaxRating  float64 `query:"max_rating"`
	MinPrice   float64 `query:"min_price"`
	MaxPrice   float64 `query:"max_price"`
	SearchTerm string  `query:"search"`
	Page       int     `query:"page"`
	PageSize   int     `query:"page_size"`
}

// HotelFromEntity converts entity.Hotel to HotelResponse
func HotelFromEntity(hotel *entity.Hotel) HotelResponse {
	response := HotelResponse{
		ID:          hotel.ID.String(),
		Name:        hotel.Name,
		Description: hotel.Description,
		Address:     hotel.Address,
		City:        hotel.City,
		Country:     hotel.Country,
		Rating:      hotel.Rating,
		Amenities:   hotel.Amenities,
		Images:      hotel.Images,
		IsActive:    hotel.IsActive,
		CreatedAt:   hotel.CreatedAt,
	}

	if hotel.Rooms != nil {
		response.Rooms = RoomsFromEntities(hotel.Rooms)
	}

	return response
}

// HotelsFromEntities converts a slice of entity.Hotel to HotelResponse slice
func HotelsFromEntities(hotels []*entity.Hotel) []HotelResponse {
	result := make([]HotelResponse, len(hotels))
	for i, hotel := range hotels {
		result[i] = HotelFromEntity(hotel)
	}
	return result
}
