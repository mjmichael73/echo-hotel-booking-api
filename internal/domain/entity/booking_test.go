// internal/domain/entity/booking_test.go
package entity

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBooking(t *testing.T) {
	userID := uuid.New()
	roomID := uuid.New()
	hotelID := uuid.New()
	checkIn := time.Now().AddDate(0, 0, 1).Truncate(24 * time.Hour)
	checkOut := time.Now().AddDate(0, 0, 3).Truncate(24 * time.Hour)

	tests := []struct {
		name        string
		userID      uuid.UUID
		roomID      uuid.UUID
		hotelID     uuid.UUID
		checkIn     time.Time
		checkOut    time.Time
		price       float64
		guestCount  int
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid booking",
			userID:      userID,
			roomID:      roomID,
			hotelID:     hotelID,
			checkIn:     checkIn,
			checkOut:    checkOut,
			price:       100.00,
			guestCount:  2,
			expectError: false,
		},
		{
			name:        "empty user ID",
			userID:      uuid.Nil,
			roomID:      roomID,
			hotelID:     hotelID,
			checkIn:     checkIn,
			checkOut:    checkOut,
			price:       100.00,
			guestCount:  2,
			expectError: true,
			errorMsg:    "user ID is required",
		},
		{
			name:        "check-out before check-in",
			userID:      userID,
			roomID:      roomID,
			hotelID:     hotelID,
			checkIn:     checkOut,
			checkOut:    checkIn,
			price:       100.00,
			guestCount:  2,
			expectError: true,
			errorMsg:    "check-out date must be after check-in date",
		},
		{
			name:        "invalid guest count",
			userID:      userID,
			roomID:      roomID,
			hotelID:     hotelID,
			checkIn:     checkIn,
			checkOut:    checkOut,
			price:       100.00,
			guestCount:  0,
			expectError: true,
			errorMsg:    "guest count must be at least 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			booking, err := NewBooking(tt.userID, tt.roomID, tt.hotelID, tt.checkIn, tt.checkOut, tt.price, tt.guestCount, "")

			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, booking)
				assert.Equal(t, BookingStatusPending, booking.Status)
				assert.Equal(t, tt.price*float64(booking.CalculateNights()), booking.TotalPrice)
			}
		})
	}
}

func TestBooking_CalculateNights(t *testing.T) {
	booking := &Booking{
		CheckInDate:  time.Now(),
		CheckOutDate: time.Now().AddDate(0, 0, 5),
	}

	assert.Equal(t, 5, booking.CalculateNights())
}

func TestBooking_StatusTransitions(t *testing.T) {
	userID := uuid.New()
	roomID := uuid.New()
	hotelID := uuid.New()
	checkIn := time.Now().AddDate(0, 0, 1)
	checkOut := time.Now().AddDate(0, 0, 3)

	booking, _ := NewBooking(userID, roomID, hotelID, checkIn, checkOut, 100.00, 2, "")

	// Initial status should be pending
	assert.Equal(t, BookingStatusPending, booking.Status)

	// Confirm booking
	err := booking.Confirm()
	require.NoError(t, err)
	assert.Equal(t, BookingStatusConfirmed, booking.Status)

	// Complete booking
	err = booking.Complete()
	require.NoError(t, err)
	assert.Equal(t, BookingStatusCompleted, booking.Status)

	// Cannot cancel completed booking
	err = booking.Cancel()
	require.Error(t, err)
}

func TestBooking_Cancel(t *testing.T) {
	userID := uuid.New()
	roomID := uuid.New()
	hotelID := uuid.New()
	checkIn := time.Now().AddDate(0, 0, 1)
	checkOut := time.Now().AddDate(0, 0, 3)

	booking, _ := NewBooking(userID, roomID, hotelID, checkIn, checkOut, 100.00, 2, "")

	// Cancel pending booking
	err := booking.Cancel()
	require.NoError(t, err)
	assert.Equal(t, BookingStatusCancelled, booking.Status)

	// Cannot cancel again
	err = booking.Cancel()
	require.Error(t, err)
}

func TestBooking_IsCancellable(t *testing.T) {
	booking := &Booking{Status: BookingStatusPending}
	assert.True(t, booking.IsCancellable())

	booking.Status = BookingStatusConfirmed
	assert.True(t, booking.IsCancellable())

	booking.Status = BookingStatusCompleted
	assert.False(t, booking.IsCancellable())

	booking.Status = BookingStatusCancelled
	assert.False(t, booking.IsCancellable())
}
