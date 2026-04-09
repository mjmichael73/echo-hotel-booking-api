// internal/domain/entity/hotel.go
package entity

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// Hotel represents a hotel in the system
type Hotel struct {
	BaseEntity
	Name        string  `json:"name" gorm:"not null;size:255"`
	Description string  `json:"description" gorm:"type:text"`
	Address     string  `json:"address" gorm:"not null;size:500"`
	City        string  `json:"city" gorm:"not null;size:100;index"`
	Country     string  `json:"country" gorm:"not null;size:100;index"`
	Rating      float64 `json:"rating" gorm:"type:decimal(2,1);default:0"`
	Images      string  `json:"images" gorm:"type:text"`    // JSON array of image URLs
	Amenities   string  `json:"amenities" gorm:"type:text"` // JSON array of amenities
	IsActive    bool    `json:"is_active" gorm:"default:true"`
	Rooms       []Room  `json:"rooms,omitempty" gorm:"foreignKey:HotelID"`
}

// TableName specifies the table name for Hotel
func (Hotel) TableName() string {
	return "hotels"
}

// NewHotel creates a new hotel with validation
func NewHotel(name, description, address, city, country string) (*Hotel, error) {
	hotel := &Hotel{
		BaseEntity:  BaseEntity{ID: uuid.New()},
		Name:        strings.TrimSpace(name),
		Description: strings.TrimSpace(description),
		Address:     strings.TrimSpace(address),
		City:        strings.TrimSpace(city),
		Country:     strings.TrimSpace(country),
		Rating:      0,
		IsActive:    true,
	}

	if err := hotel.Validate(); err != nil {
		return nil, err
	}

	return hotel, nil
}

// Validate validates the hotel entity
func (h *Hotel) Validate() error {
	if h.Name == "" {
		return errors.New("hotel name is required")
	}

	if len(h.Name) < 2 || len(h.Name) > 255 {
		return errors.New("hotel name must be between 2 and 255 characters")
	}

	if h.Address == "" {
		return errors.New("hotel address is required")
	}

	if h.City == "" {
		return errors.New("hotel city is required")
	}

	if h.Country == "" {
		return errors.New("hotel country is required")
	}

	if h.Rating < 0 || h.Rating > 5 {
		return errors.New("hotel rating must be between 0 and 5")
	}

	return nil
}

// UpdateRating updates the hotel rating
func (h *Hotel) UpdateRating(newRating float64) error {
	if newRating < 0 || newRating > 5 {
		return errors.New("rating must be between 0 and 5")
	}
	h.Rating = newRating
	return nil
}

// Deactivate deactivates the hotel
func (h *Hotel) Deactivate() {
	h.IsActive = false
}

// Activate activates the hotel
func (h *Hotel) Activate() {
	h.IsActive = true
}
