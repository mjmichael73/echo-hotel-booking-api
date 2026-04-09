package application

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/tests/mocks"
)

func TestBookingService_CreateForUser_GuestExceedsCapacity(t *testing.T) {
	ctx := context.Background()
	br := &mocks.MockBookingRepository{}
	rr := &mocks.MockRoomRepository{}
	svc := NewBookingService(br, rr, &mocks.MockHotelRepository{})

	hotelID := uuid.New()
	roomID := uuid.New()
	userID := uuid.New()
	hotel := &entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}, IsActive: true}
	room := &entity.Room{
		BaseEntity:    entity.BaseEntity{ID: roomID},
		HotelID:       hotelID,
		Hotel:         hotel,
		PricePerNight: 100,
		Capacity:      2,
		IsAvailable:   true,
	}

	rr.On("GetByIDWithHotel", ctx, roomID).Return(room, nil)

	checkIn := time.Now().UTC().Add(72 * time.Hour).Truncate(24 * time.Hour)
	checkOut := checkIn.Add(48 * time.Hour)

	_, err := svc.CreateForUser(ctx, userID, &dto.CreateBookingRequest{
		RoomID:       roomID.String(),
		CheckInDate:  checkIn.Format("2006-01-02"),
		CheckOutDate: checkOut.Format("2006-01-02"),
		GuestCount:   5,
	})
	require.Error(t, err)
	rr.AssertCalled(t, "GetByIDWithHotel", ctx, roomID)
	br.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestBookingService_CreateForUser_SuccessPathMocks(t *testing.T) {
	ctx := context.Background()
	br := &mocks.MockBookingRepository{}
	rr := &mocks.MockRoomRepository{}
	svc := NewBookingService(br, rr, &mocks.MockHotelRepository{})

	hotelID := uuid.New()
	roomID := uuid.New()
	userID := uuid.New()
	hotel := &entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}, IsActive: true, City: "X"}
	room := &entity.Room{
		BaseEntity:    entity.BaseEntity{ID: roomID},
		HotelID:       hotelID,
		Hotel:         hotel,
		RoomNumber:    "1",
		RoomType:      entity.RoomTypeDouble,
		PricePerNight: 100,
		Capacity:      2,
		IsAvailable:   true,
	}

	checkIn := time.Now().UTC().Add(72 * time.Hour).Truncate(24 * time.Hour)
	checkOut := checkIn.Add(48 * time.Hour)

	rr.On("GetByIDWithHotel", ctx, roomID).Return(room, nil)
	rr.On("CheckAvailability", ctx, roomID, mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).Return(true, nil)
	br.On("Create", ctx, mock.MatchedBy(func(b *entity.Booking) bool {
		return b.UserID == userID && b.Status == entity.BookingStatusConfirmed
	})).Return(nil)

	out, err := svc.CreateForUser(ctx, userID, &dto.CreateBookingRequest{
		RoomID:       roomID.String(),
		CheckInDate:  checkIn.Format("2006-01-02"),
		CheckOutDate: checkOut.Format("2006-01-02"),
		GuestCount:   2,
	})
	require.NoError(t, err)
	require.Equal(t, entity.BookingStatusConfirmed, out.Status)
	br.AssertExpectations(t)
	rr.AssertExpectations(t)
}
