// internal/domain/entity/room_test.go
package entity

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRoom(t *testing.T) {
	hotelID := uuid.New()

	tests := []struct {
		name          string
		hotelID       uuid.UUID
		roomNumber    string
		roomType      RoomType
		description   string
		pricePerNight float64
		capacity      int
		expectError   bool
		errorMsg      string
	}{
		{
			name:          "valid room",
			hotelID:       hotelID,
			roomNumber:    "101",
			roomType:      RoomTypeDouble,
			description:   "A comfortable double room",
			pricePerNight: 150.00,
			capacity:      2,
			expectError:   false,
		},
		{
			name:          "valid suite",
			hotelID:       hotelID,
			roomNumber:    "501",
			roomType:      RoomTypeSuite,
			description:   "Luxury suite",
			pricePerNight: 500.00,
			capacity:      4,
			expectError:   false,
		},
		{
			name:          "empty hotel ID",
			hotelID:       uuid.Nil,
			roomNumber:    "101",
			roomType:      RoomTypeDouble,
			description:   "A room",
			pricePerNight: 150.00,
			capacity:      2,
			expectError:   true,
			errorMsg:      "hotel ID is required",
		},
		{
			name:          "empty room number",
			hotelID:       hotelID,
			roomNumber:    "",
			roomType:      RoomTypeDouble,
			description:   "A room",
			pricePerNight: 150.00,
			capacity:      2,
			expectError:   true,
			errorMsg:      "room number is required",
		},
		{
			name:          "invalid room type",
			hotelID:       hotelID,
			roomNumber:    "101",
			roomType:      "invalid",
			description:   "A room",
			pricePerNight: 150.00,
			capacity:      2,
			expectError:   true,
			errorMsg:      "invalid room type",
		},
		{
			name:          "invalid price",
			hotelID:       hotelID,
			roomNumber:    "101",
			roomType:      RoomTypeDouble,
			description:   "A room",
			pricePerNight: 0,
			capacity:      2,
			expectError:   true,
			errorMsg:      "price per night must be greater than 0",
		},
		{
			name:          "invalid capacity",
			hotelID:       hotelID,
			roomNumber:    "101",
			roomType:      RoomTypeDouble,
			description:   "A room",
			pricePerNight: 150.00,
			capacity:      0,
			expectError:   true,
			errorMsg:      "capacity must be greater than 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			room, err := NewRoom(tt.hotelID, tt.roomNumber, tt.roomType, tt.description, tt.pricePerNight, tt.capacity)

			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, room)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, room)
				assert.Equal(t, tt.hotelID, room.HotelID)
				assert.Equal(t, tt.roomNumber, room.RoomNumber)
				assert.Equal(t, tt.roomType, room.RoomType)
				assert.Equal(t, tt.pricePerNight, room.PricePerNight)
				assert.True(t, room.IsAvailable)
			}
		})
	}
}

func TestRoom_UpdatePrice(t *testing.T) {
	room, _ := NewRoom(uuid.New(), "101", RoomTypeDouble, "Description", 100.00, 2)

	// Valid price update
	err := room.UpdatePrice(200.00)
	require.NoError(t, err)
	assert.Equal(t, 200.00, room.PricePerNight)

	// Invalid price
	err = room.UpdatePrice(0)
	require.Error(t, err)

	err = room.UpdatePrice(-50)
	require.Error(t, err)
}

func TestRoom_SetAvailability(t *testing.T) {
	room, _ := NewRoom(uuid.New(), "101", RoomTypeDouble, "Description", 100.00, 2)

	assert.True(t, room.IsAvailable)

	room.SetAvailability(false)
	assert.False(t, room.IsAvailable)

	room.SetAvailability(true)
	assert.True(t, room.IsAvailable)
}
