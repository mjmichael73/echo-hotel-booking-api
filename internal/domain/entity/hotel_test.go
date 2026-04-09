// internal/domain/entity/hotel_test.go
package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewHotel(t *testing.T) {
	tests := []struct {
		name        string
		hotelName   string
		description string
		address     string
		city        string
		country     string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid hotel",
			hotelName:   "Grand Hotel",
			description: "A luxurious hotel in the city center",
			address:     "123 Main Street",
			city:        "New York",
			country:     "USA",
			expectError: false,
		},
		{
			name:        "empty name",
			hotelName:   "",
			description: "A hotel",
			address:     "123 Main Street",
			city:        "New York",
			country:     "USA",
			expectError: true,
			errorMsg:    "hotel name is required",
		},
		{
			name:        "empty city",
			hotelName:   "Grand Hotel",
			description: "A hotel",
			address:     "123 Main Street",
			city:        "",
			country:     "USA",
			expectError: true,
			errorMsg:    "hotel city is required",
		},
		{
			name:        "empty country",
			hotelName:   "Grand Hotel",
			description: "A hotel",
			address:     "123 Main Street",
			city:        "New York",
			country:     "",
			expectError: true,
			errorMsg:    "hotel country is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hotel, err := NewHotel(tt.hotelName, tt.description, tt.address, tt.city, tt.country)

			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, hotel)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, hotel)
				assert.Equal(t, tt.hotelName, hotel.Name)
				assert.Equal(t, tt.city, hotel.City)
				assert.Equal(t, tt.country, hotel.Country)
				assert.True(t, hotel.IsActive)
				assert.Equal(t, float64(0), hotel.Rating)
			}
		})
	}
}

func TestHotel_UpdateRating(t *testing.T) {
	hotel, _ := NewHotel("Test Hotel", "Description", "Address", "City", "Country")

	// Valid rating
	err := hotel.UpdateRating(4.5)
	require.NoError(t, err)
	assert.Equal(t, 4.5, hotel.Rating)

	// Invalid rating - too high
	err = hotel.UpdateRating(6.0)
	require.Error(t, err)

	// Invalid rating - negative
	err = hotel.UpdateRating(-1.0)
	require.Error(t, err)
}

func TestHotel_Deactivate_Activate(t *testing.T) {
	hotel, _ := NewHotel("Test Hotel", "Description", "Address", "City", "Country")

	assert.True(t, hotel.IsActive)

	hotel.Deactivate()
	assert.False(t, hotel.IsActive)

	hotel.Activate()
	assert.True(t, hotel.IsActive)
}
