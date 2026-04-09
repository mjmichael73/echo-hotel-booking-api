// internal/application/dto/room_dto.go
package dto

import (
	"time"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// CreateRoomRequest represents room creation data
type CreateRoomRequest struct {
	RoomNumber    string  `json:"room_number" validate:"required,max=20"`
	RoomType      string  `json:"room_type" validate:"required,oneof=single double suite deluxe family executive"`
	Description   string  `json:"description" validate:"max=1000"`
	PricePerNight float64 `json:"price_per_night" validate:"required,gt=0"`
	Capacity      int     `json:"capacity" validate:"required,gt=0,lte=10"`
	Amenities     string  `json:"amenities"`
	Images        string  `json:"images"`
}

// UpdateRoomRequest represents room update data
type UpdateRoomRequest struct {
	RoomNumber    string   `json:"room_number" validate:"omitempty,max=20"`
	RoomType      string   `json:"room_type" validate:"omitempty,oneof=single double suite deluxe family executive"`
	Description   string   `json:"description" validate:"omitempty,max=1000"`
	PricePerNight *float64 `json:"price_per_night" validate:"omitempty,gt=0"`
	Capacity      *int     `json:"capacity" validate:"omitempty,gt=0,lte=10"`
	Amenities     string   `json:"amenities"`
	Images        string   `json:"images"`
	IsAvailable   *bool    `json:"is_available"`
}

// RoomResponse represents room data in API responses
type RoomResponse struct {
	ID            string    `json:"id"`
	HotelID       string    `json:"hotel_id"`
	RoomNumber    string    `json:"room_number"`
	RoomType      string    `json:"room_type"`
	Description   string    `json:"description"`
	PricePerNight float64   `json:"price_per_night"`
	Capacity      int       `json:"capacity"`
	Amenities     string    `json:"amenities,omitempty"`
	Images        string    `json:"images,omitempty"`
	IsAvailable   bool      `json:"is_available"`
	CreatedAt     time.Time `json:"created_at"`
}

// AvailableRoomsRequest represents available rooms search parameters
type AvailableRoomsRequest struct {
	CheckInDate  string `query:"check_in" validate:"required"`
	CheckOutDate string `query:"check_out" validate:"required"`
	Page         int    `query:"page"`
	PageSize     int    `query:"page_size"`
}

// RoomFromEntity converts entity.Room to RoomResponse
func RoomFromEntity(room *entity.Room) RoomResponse {
	return RoomResponse{
		ID:            room.ID.String(),
		HotelID:       room.HotelID.String(),
		RoomNumber:    room.RoomNumber,
		RoomType:      string(room.RoomType),
		Description:   room.Description,
		PricePerNight: room.PricePerNight,
		Capacity:      room.Capacity,
		Amenities:     room.Amenities,
		Images:        room.Images,
		IsAvailable:   room.IsAvailable,
		CreatedAt:     room.CreatedAt,
	}
}

// RoomsFromEntities converts a slice of entity.Room to RoomResponse slice
func RoomsFromEntities(rooms []entity.Room) []RoomResponse {
	result := make([]RoomResponse, len(rooms))
	for i, room := range rooms {
		result[i] = RoomFromEntity(&room)
	}
	return result
}

// RoomPointersToResponse converts []*entity.Room to []RoomResponse
func RoomPointersToResponse(rooms []*entity.Room) []RoomResponse {
	result := make([]RoomResponse, len(rooms))
	for i, room := range rooms {
		result[i] = RoomFromEntity(room)
	}
	return result
}
