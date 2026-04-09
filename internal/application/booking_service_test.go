package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/internal/shared/apperrors"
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

func TestBookingService_CreateForUser_InvalidRoomID(t *testing.T) {
	ctx := context.Background()
	svc := NewBookingService(&mocks.MockBookingRepository{}, &mocks.MockRoomRepository{}, &mocks.MockHotelRepository{})
	_, err := svc.CreateForUser(ctx, uuid.New(), &dto.CreateBookingRequest{
		RoomID:      "not-a-uuid",
		CheckInDate: "2030-01-01",
		CheckOutDate: "2030-01-03",
		GuestCount:  1,
	})
	require.Error(t, err)
	var app *apperrors.AppError
	require.ErrorAs(t, err, &app)
	require.Equal(t, 400, app.StatusCode)
}

func TestBookingService_CreateForUser_RoomLoadError(t *testing.T) {
	ctx := context.Background()
	br := &mocks.MockBookingRepository{}
	rr := &mocks.MockRoomRepository{}
	svc := NewBookingService(br, rr, &mocks.MockHotelRepository{})
	rid := uuid.New()
	rr.On("GetByIDWithHotel", ctx, rid).Return(nil, apperrors.NewNotFoundError("Room"))

	_, err := svc.CreateForUser(ctx, uuid.New(), &dto.CreateBookingRequest{
		RoomID:       rid.String(),
		CheckInDate:  "2030-01-01",
		CheckOutDate: "2030-01-03",
		GuestCount:   1,
	})
	require.Error(t, err)
}

func TestBookingService_CreateForUser_InactiveHotel(t *testing.T) {
	ctx := context.Background()
	br := &mocks.MockBookingRepository{}
	rr := &mocks.MockRoomRepository{}
	svc := NewBookingService(br, rr, &mocks.MockHotelRepository{})
	hotelID := uuid.New()
	roomID := uuid.New()
	hotel := &entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}, IsActive: false}
	room := &entity.Room{
		BaseEntity: entity.BaseEntity{ID: roomID}, HotelID: hotelID, Hotel: hotel,
		PricePerNight: 10, Capacity: 2, IsAvailable: true,
	}
	rr.On("GetByIDWithHotel", ctx, roomID).Return(room, nil)

	_, err := svc.CreateForUser(ctx, uuid.New(), &dto.CreateBookingRequest{
		RoomID:       roomID.String(),
		CheckInDate:  "2030-01-01",
		CheckOutDate: "2030-01-03",
		GuestCount:   1,
	})
	require.Error(t, err)
	var app *apperrors.AppError
	require.ErrorAs(t, err, &app)
	require.Equal(t, 400, app.StatusCode)
}

func TestBookingService_CreateForUser_RoomUnavailable(t *testing.T) {
	ctx := context.Background()
	br := &mocks.MockBookingRepository{}
	rr := &mocks.MockRoomRepository{}
	svc := NewBookingService(br, rr, &mocks.MockHotelRepository{})
	hotelID := uuid.New()
	roomID := uuid.New()
	hotel := &entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}, IsActive: true}
	room := &entity.Room{
		BaseEntity: entity.BaseEntity{ID: roomID}, HotelID: hotelID, Hotel: hotel,
		PricePerNight: 10, Capacity: 2, IsAvailable: false,
	}
	rr.On("GetByIDWithHotel", ctx, roomID).Return(room, nil)

	_, err := svc.CreateForUser(ctx, uuid.New(), &dto.CreateBookingRequest{
		RoomID:       roomID.String(),
		CheckInDate:  "2030-01-01",
		CheckOutDate: "2030-01-03",
		GuestCount:   1,
	})
	require.Error(t, err)
}

func TestBookingService_CreateForUser_InvalidDates(t *testing.T) {
	ctx := context.Background()
	rr := &mocks.MockRoomRepository{}
	svc := NewBookingService(&mocks.MockBookingRepository{}, rr, &mocks.MockHotelRepository{})
	hotelID := uuid.New()
	roomID := uuid.New()
	hotel := &entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}, IsActive: true}
	room := &entity.Room{
		BaseEntity: entity.BaseEntity{ID: roomID}, HotelID: hotelID, Hotel: hotel,
		PricePerNight: 10, Capacity: 2, IsAvailable: true,
	}
	rr.On("GetByIDWithHotel", ctx, roomID).Return(room, nil)

	_, err := svc.CreateForUser(ctx, uuid.New(), &dto.CreateBookingRequest{
		RoomID:       roomID.String(),
		CheckInDate:  "not-a-date",
		CheckOutDate: "2030-01-03",
		GuestCount:   1,
	})
	require.Error(t, err)
}

func TestBookingService_CreateForUser_CheckAvailabilityError(t *testing.T) {
	ctx := context.Background()
	br := &mocks.MockBookingRepository{}
	rr := &mocks.MockRoomRepository{}
	svc := NewBookingService(br, rr, &mocks.MockHotelRepository{})
	hotelID := uuid.New()
	roomID := uuid.New()
	userID := uuid.New()
	hotel := &entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}, IsActive: true}
	room := &entity.Room{
		BaseEntity: entity.BaseEntity{ID: roomID}, HotelID: hotelID, Hotel: hotel,
		PricePerNight: 10, Capacity: 2, IsAvailable: true,
	}
	checkIn := time.Now().UTC().Add(120 * time.Hour).Truncate(24 * time.Hour)
	checkOut := checkIn.Add(48 * time.Hour)
	rr.On("GetByIDWithHotel", ctx, roomID).Return(room, nil)
	rr.On("CheckAvailability", ctx, roomID, mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).
		Return(false, errors.New("db"))

	_, err := svc.CreateForUser(ctx, userID, &dto.CreateBookingRequest{
		RoomID:       roomID.String(),
		CheckInDate:  checkIn.Format("2006-01-02"),
		CheckOutDate: checkOut.Format("2006-01-02"),
		GuestCount:   1,
	})
	require.ErrorContains(t, err, "db")
}

func TestBookingService_CreateForUser_NotAvailableConflict(t *testing.T) {
	ctx := context.Background()
	br := &mocks.MockBookingRepository{}
	rr := &mocks.MockRoomRepository{}
	svc := NewBookingService(br, rr, &mocks.MockHotelRepository{})
	hotelID := uuid.New()
	roomID := uuid.New()
	userID := uuid.New()
	hotel := &entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}, IsActive: true}
	room := &entity.Room{
		BaseEntity: entity.BaseEntity{ID: roomID}, HotelID: hotelID, Hotel: hotel,
		PricePerNight: 10, Capacity: 2, IsAvailable: true,
	}
	checkIn := time.Now().UTC().Add(120 * time.Hour).Truncate(24 * time.Hour)
	checkOut := checkIn.Add(48 * time.Hour)
	rr.On("GetByIDWithHotel", ctx, roomID).Return(room, nil)
	rr.On("CheckAvailability", ctx, roomID, mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).
		Return(false, nil)

	_, err := svc.CreateForUser(ctx, userID, &dto.CreateBookingRequest{
		RoomID:       roomID.String(),
		CheckInDate:  checkIn.Format("2006-01-02"),
		CheckOutDate: checkOut.Format("2006-01-02"),
		GuestCount:   1,
	})
	require.Error(t, err)
	var app *apperrors.AppError
	require.ErrorAs(t, err, &app)
	require.Equal(t, 409, app.StatusCode)
}

func TestBookingService_CreateForUser_CreateError(t *testing.T) {
	ctx := context.Background()
	br := &mocks.MockBookingRepository{}
	rr := &mocks.MockRoomRepository{}
	svc := NewBookingService(br, rr, &mocks.MockHotelRepository{})
	hotelID := uuid.New()
	roomID := uuid.New()
	userID := uuid.New()
	hotel := &entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}, IsActive: true}
	room := &entity.Room{
		BaseEntity: entity.BaseEntity{ID: roomID}, HotelID: hotelID, Hotel: hotel,
		PricePerNight: 10, Capacity: 2, IsAvailable: true,
	}
	checkIn := time.Now().UTC().Add(120 * time.Hour).Truncate(24 * time.Hour)
	checkOut := checkIn.Add(48 * time.Hour)
	rr.On("GetByIDWithHotel", ctx, roomID).Return(room, nil)
	rr.On("CheckAvailability", ctx, roomID, mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).
		Return(true, nil)
	br.On("Create", ctx, mock.Anything).Return(errors.New("insert"))

	_, err := svc.CreateForUser(ctx, userID, &dto.CreateBookingRequest{
		RoomID:       roomID.String(),
		CheckInDate:  checkIn.Format("2006-01-02"),
		CheckOutDate: checkOut.Format("2006-01-02"),
		GuestCount:   1,
	})
	require.ErrorContains(t, err, "insert")
}

func TestBookingService_ListAndAdmin(t *testing.T) {
	ctx := context.Background()
	br := &mocks.MockBookingRepository{}
	svc := NewBookingService(br, &mocks.MockRoomRepository{}, &mocks.MockHotelRepository{})
	uid := uuid.New()
	bid := uuid.New()

	br.On("ListByUserID", ctx, uid, 0, 20).Return([]*entity.Booking{{BaseEntity: entity.BaseEntity{ID: bid}}}, int64(1), nil)
	list, total, err := svc.ListForUser(ctx, uid, 1, 20)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, list, 1)

	br.On("List", ctx, 0, 20).Return([]*entity.Booking{}, int64(0), nil)
	_, total, err = svc.AdminList(ctx, 1, 20)
	require.NoError(t, err)
	require.Zero(t, total)

	br.On("GetByIDWithDetails", ctx, bid).Return(&entity.Booking{BaseEntity: entity.BaseEntity{ID: bid}}, nil)
	b, err := svc.AdminGet(ctx, bid)
	require.NoError(t, err)
	require.Equal(t, bid, b.ID)
}

func TestBookingService_CreateForUser_NilHotelOnRoom(t *testing.T) {
	ctx := context.Background()
	rr := &mocks.MockRoomRepository{}
	svc := NewBookingService(&mocks.MockBookingRepository{}, rr, &mocks.MockHotelRepository{})
	roomID := uuid.New()
	room := &entity.Room{
		BaseEntity:    entity.BaseEntity{ID: roomID},
		HotelID:       uuid.New(),
		Hotel:         nil,
		PricePerNight: 10,
		Capacity:      2,
		IsAvailable:   true,
	}
	rr.On("GetByIDWithHotel", ctx, roomID).Return(room, nil)

	_, err := svc.CreateForUser(ctx, uuid.New(), &dto.CreateBookingRequest{
		RoomID:       roomID.String(),
		CheckInDate:  "2030-01-01",
		CheckOutDate: "2030-01-03",
		GuestCount:   1,
	})
	require.Error(t, err)
}
