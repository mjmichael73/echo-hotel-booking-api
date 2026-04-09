// internal/application/dto/booking_dto.go
package dto

import (
	"time"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// CreateBookingRequest represents booking creation data
type CreateBookingRequest struct {
	RoomID          string `json:"room_id" validate:"required,uuid"`
	CheckInDate     string `json:"check_in_date" validate:"required"`
	CheckOutDate    string `json:"check_out_date" validate:"required"`
	GuestCount      int    `json:"guest_count" validate:"required,gt=0"`
	SpecialRequests string `json:"special_requests" validate:"max=1000"`
}

// BookingResponse represents booking data in API responses
type BookingResponse struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	RoomID          string    `json:"room_id"`
	HotelID         string    `json:"hotel_id"`
	CheckInDate     time.Time `json:"check_in_date"`
	CheckOutDate    time.Time `json:"check_out_date"`
	TotalPrice      float64   `json:"total_price"`
	Status          string    `json:"status"`
	GuestCount      int       `json:"guest_count"`
	SpecialRequests string    `json:"special_requests,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	Room            *RoomResponse `json:"room,omitempty"`
	Hotel           *HotelSummary `json:"hotel,omitempty"`
	User            *UserSummary `json:"user,omitempty"`
}

// HotelSummary is a minimal hotel shape for nested booking responses
type HotelSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	City string `json:"city"`
}

// UserSummary is a minimal user shape for admin booking responses
type UserSummary struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// BookingFromEntity converts entity.Booking to BookingResponse
func BookingFromEntity(b *entity.Booking) BookingResponse {
	resp := BookingResponse{
		ID:              b.ID.String(),
		UserID:          b.UserID.String(),
		RoomID:          b.RoomID.String(),
		HotelID:         b.HotelID.String(),
		CheckInDate:     b.CheckInDate,
		CheckOutDate:    b.CheckOutDate,
		TotalPrice:      b.TotalPrice,
		Status:          string(b.Status),
		GuestCount:      b.GuestCount,
		SpecialRequests: b.SpecialRequests,
		CreatedAt:       b.CreatedAt,
	}
	if b.Room != nil {
		r := RoomFromEntity(b.Room)
		resp.Room = &r
	}
	if b.Hotel != nil {
		resp.Hotel = &HotelSummary{
			ID:   b.Hotel.ID.String(),
			Name: b.Hotel.Name,
			City: b.Hotel.City,
		}
	}
	if b.User != nil {
		resp.User = &UserSummary{
			ID:    b.User.ID.String(),
			Email: b.User.Email,
		}
	}
	return resp
}

// BookingsFromEntities converts []*entity.Booking to []BookingResponse
func BookingsFromEntities(bookings []*entity.Booking) []BookingResponse {
	out := make([]BookingResponse, len(bookings))
	for i := range bookings {
		out[i] = BookingFromEntity(bookings[i])
	}
	return out
}
