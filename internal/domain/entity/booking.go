// internal/domain/entity/booking.go
package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// BookingStatus represents the status of a booking
type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusCompleted BookingStatus = "completed"
)

// Booking represents a room booking
type Booking struct {
	BaseEntity
	UserID          uuid.UUID     `json:"user_id" gorm:"type:uuid;not null;index"`
	User            *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
	RoomID          uuid.UUID     `json:"room_id" gorm:"type:uuid;not null;index"`
	Room            *Room         `json:"room,omitempty" gorm:"foreignKey:RoomID"`
	HotelID         uuid.UUID     `json:"hotel_id" gorm:"type:uuid;not null;index"`
	Hotel           *Hotel        `json:"hotel,omitempty" gorm:"foreignKey:HotelID"`
	CheckInDate     time.Time     `json:"check_in_date" gorm:"not null;index"`
	CheckOutDate    time.Time     `json:"check_out_date" gorm:"not null"`
	TotalPrice      float64       `json:"total_price" gorm:"type:decimal(10,2);not null"`
	Status          BookingStatus `json:"status" gorm:"type:varchar(20);default:'pending'"`
	GuestCount      int           `json:"guest_count" gorm:"not null;default:1"`
	SpecialRequests string        `json:"special_requests" gorm:"type:text"`
}

// TableName specifies the table name for Booking
func (Booking) TableName() string {
	return "bookings"
}

// NewBooking creates a new booking with validation
func NewBooking(userID, roomID, hotelID uuid.UUID, checkIn, checkOut time.Time, pricePerNight float64, guestCount int, specialRequests string) (*Booking, error) {
	booking := &Booking{
		BaseEntity:      BaseEntity{ID: uuid.New()},
		UserID:          userID,
		RoomID:          roomID,
		HotelID:         hotelID,
		CheckInDate:     checkIn,
		CheckOutDate:    checkOut,
		GuestCount:      guestCount,
		SpecialRequests: specialRequests,
		Status:          BookingStatusPending,
	}

	// Calculate total price
	nights := int(checkOut.Sub(checkIn).Hours() / 24)
	if nights <= 0 {
		nights = 1
	}
	booking.TotalPrice = pricePerNight * float64(nights)

	if err := booking.Validate(); err != nil {
		return nil, err
	}

	return booking, nil
}

// Validate validates the booking entity
func (b *Booking) Validate() error {
	if b.UserID == uuid.Nil {
		return errors.New("user ID is required")
	}

	if b.RoomID == uuid.Nil {
		return errors.New("room ID is required")
	}

	if b.HotelID == uuid.Nil {
		return errors.New("hotel ID is required")
	}

	if b.CheckInDate.IsZero() {
		return errors.New("check-in date is required")
	}

	if b.CheckOutDate.IsZero() {
		return errors.New("check-out date is required")
	}

	if b.CheckInDate.Before(time.Now().Truncate(24 * time.Hour)) {
		return errors.New("check-in date cannot be in the past")
	}

	if !b.CheckOutDate.After(b.CheckInDate) {
		return errors.New("check-out date must be after check-in date")
	}

	if b.GuestCount <= 0 {
		return errors.New("guest count must be at least 1")
	}

	if b.TotalPrice <= 0 {
		return errors.New("total price must be greater than 0")
	}

	return nil
}

// CalculateNights returns the number of nights for the booking
func (b *Booking) CalculateNights() int {
	nights := int(b.CheckOutDate.Sub(b.CheckInDate).Hours() / 24)
	if nights <= 0 {
		return 1
	}
	return nights
}

// Confirm confirms the booking
func (b *Booking) Confirm() error {
	if b.Status != BookingStatusPending {
		return errors.New("only pending bookings can be confirmed")
	}
	b.Status = BookingStatusConfirmed
	return nil
}

// Cancel cancels the booking
func (b *Booking) Cancel() error {
	if b.Status == BookingStatusCompleted {
		return errors.New("completed bookings cannot be cancelled")
	}
	if b.Status == BookingStatusCancelled {
		return errors.New("booking is already cancelled")
	}
	b.Status = BookingStatusCancelled
	return nil
}

// Complete marks the booking as completed
func (b *Booking) Complete() error {
	if b.Status != BookingStatusConfirmed {
		return errors.New("only confirmed bookings can be completed")
	}
	b.Status = BookingStatusCompleted
	return nil
}

// IsCancellable checks if the booking can be cancelled
func (b *Booking) IsCancellable() bool {
	return b.Status == BookingStatusPending || b.Status == BookingStatusConfirmed
}
