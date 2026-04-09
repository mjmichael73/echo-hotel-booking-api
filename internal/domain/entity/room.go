// internal/domain/entity/room.go
package entity

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// RoomType represents the type of room
type RoomType string

const (
	RoomTypeSingle    RoomType = "single"
	RoomTypeDouble    RoomType = "double"
	RoomTypeSuite     RoomType = "suite"
	RoomTypeDeluxe    RoomType = "deluxe"
	RoomTypeFamily    RoomType = "family"
	RoomTypeExecutive RoomType = "executive"
)

// Room represents a room in a hotel
type Room struct {
	BaseEntity
	HotelID       uuid.UUID `json:"hotel_id" gorm:"type:uuid;not null;index"`
	Hotel         *Hotel    `json:"hotel,omitempty" gorm:"foreignKey:HotelID"`
	RoomNumber    string    `json:"room_number" gorm:"not null;size:20"`
	RoomType      RoomType  `json:"room_type" gorm:"type:varchar(50);not null"`
	Description   string    `json:"description" gorm:"type:text"`
	PricePerNight float64   `json:"price_per_night" gorm:"type:decimal(10,2);not null"`
	Capacity      int       `json:"capacity" gorm:"not null;default:2"`
	Amenities     string    `json:"amenities" gorm:"type:text"` // JSON array
	Images        string    `json:"images" gorm:"type:text"`    // JSON array
	IsAvailable   bool      `json:"is_available" gorm:"default:true"`
	Bookings      []Booking `json:"bookings,omitempty" gorm:"foreignKey:RoomID"`
}

// TableName specifies the table name for Room
func (Room) TableName() string {
	return "rooms"
}

// NewRoom creates a new room with validation
func NewRoom(hotelID uuid.UUID, roomNumber string, roomType RoomType, description string, pricePerNight float64, capacity int) (*Room, error) {
	room := &Room{
		BaseEntity:    BaseEntity{ID: uuid.New()},
		HotelID:       hotelID,
		RoomNumber:    strings.TrimSpace(roomNumber),
		RoomType:      roomType,
		Description:   strings.TrimSpace(description),
		PricePerNight: pricePerNight,
		Capacity:      capacity,
		IsAvailable:   true,
	}

	if err := room.Validate(); err != nil {
		return nil, err
	}

	return room, nil
}

// Validate validates the room entity
func (r *Room) Validate() error {
	if r.HotelID == uuid.Nil {
		return errors.New("hotel ID is required")
	}

	if r.RoomNumber == "" {
		return errors.New("room number is required")
	}

	validRoomTypes := map[RoomType]bool{
		RoomTypeSingle:    true,
		RoomTypeDouble:    true,
		RoomTypeSuite:     true,
		RoomTypeDeluxe:    true,
		RoomTypeFamily:    true,
		RoomTypeExecutive: true,
	}

	if !validRoomTypes[r.RoomType] {
		return errors.New("invalid room type")
	}

	if r.PricePerNight <= 0 {
		return errors.New("price per night must be greater than 0")
	}

	if r.Capacity <= 0 {
		return errors.New("capacity must be greater than 0")
	}

	return nil
}

// SetAvailability sets the room availability
func (r *Room) SetAvailability(available bool) {
	r.IsAvailable = available
}

// UpdatePrice updates the room price
func (r *Room) UpdatePrice(newPrice float64) error {
	if newPrice <= 0 {
		return errors.New("price must be greater than 0")
	}
	r.PricePerNight = newPrice
	return nil
}
