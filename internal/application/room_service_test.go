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

func TestRoomService_CreateForHotel(t *testing.T) {
	ctx := context.Background()
	hotelID := uuid.New()
	rooms := &mocks.MockRoomRepository{}
	hotels := &mocks.MockHotelRepository{}
	svc := NewRoomService(rooms, hotels)

	t.Run("hotel not found", func(t *testing.T) {
		hotels.On("GetByID", ctx, hotelID).Return(nil, apperrors.NewNotFoundError("Hotel")).Once()
		_, err := svc.CreateForHotel(ctx, hotelID, &dto.CreateRoomRequest{
			RoomNumber: "1", RoomType: "double", PricePerNight: 10, Capacity: 2,
		})
		require.Error(t, err)
	})

	t.Run("invalid room", func(t *testing.T) {
		hotels.On("GetByID", ctx, hotelID).Return(&entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}}, nil).Once()
		_, err := svc.CreateForHotel(ctx, hotelID, &dto.CreateRoomRequest{
			RoomNumber: "", RoomType: "double", PricePerNight: 10, Capacity: 2,
		})
		require.Error(t, err)
		var app *apperrors.AppError
		require.ErrorAs(t, err, &app)
		require.Equal(t, 400, app.StatusCode)
	})

	t.Run("create error", func(t *testing.T) {
		hotels.On("GetByID", ctx, hotelID).Return(&entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}}, nil).Once()
		rooms.On("Create", ctx, mock.Anything).Return(errors.New("db")).Once()
		_, err := svc.CreateForHotel(ctx, hotelID, &dto.CreateRoomRequest{
			RoomNumber: "1", RoomType: "double", PricePerNight: 10, Capacity: 2,
		})
		require.ErrorContains(t, err, "db")
	})

	t.Run("success", func(t *testing.T) {
		hotels.On("GetByID", ctx, hotelID).Return(&entity.Hotel{BaseEntity: entity.BaseEntity{ID: hotelID}}, nil).Once()
		rooms.On("Create", ctx, mock.Anything).Return(nil).Once()
		r, err := svc.CreateForHotel(ctx, hotelID, &dto.CreateRoomRequest{
			RoomNumber: "9", RoomType: "suite", PricePerNight: 99, Capacity: 2,
		})
		require.NoError(t, err)
		require.Equal(t, "9", r.RoomNumber)
	})
}

func TestRoomService_Update(t *testing.T) {
	ctx := context.Background()
	rooms := &mocks.MockRoomRepository{}
	hotels := &mocks.MockHotelRepository{}
	svc := NewRoomService(rooms, hotels)
	id := uuid.New()
	hid := uuid.New()
	room := &entity.Room{
		BaseEntity:    entity.BaseEntity{ID: id},
		HotelID:       hid,
		RoomNumber:    "1",
		RoomType:      entity.RoomTypeDouble,
		PricePerNight: 50,
		Capacity:      2,
	}

	t.Run("not found", func(t *testing.T) {
		rooms.On("GetByID", ctx, id).Return(nil, apperrors.NewNotFoundError("Room")).Once()
		_, err := svc.Update(ctx, id, &dto.UpdateRoomRequest{RoomNumber: "2"})
		require.Error(t, err)
	})

	t.Run("capacity zero", func(t *testing.T) {
		rooms.On("GetByID", ctx, id).Return(room, nil).Once()
		z := 0
		_, err := svc.Update(ctx, id, &dto.UpdateRoomRequest{Capacity: &z})
		require.Error(t, err)
		var app *apperrors.AppError
		require.ErrorAs(t, err, &app)
		require.Equal(t, 400, app.StatusCode)
	})

	t.Run("success", func(t *testing.T) {
		rooms.On("GetByID", ctx, id).Return(room, nil).Once()
		rooms.On("Update", ctx, mock.MatchedBy(func(r *entity.Room) bool {
			return r.RoomNumber == "2"
		})).Return(nil)
		out, err := svc.Update(ctx, id, &dto.UpdateRoomRequest{RoomNumber: "2"})
		require.NoError(t, err)
		require.Equal(t, "2", out.RoomNumber)
	})
}

func TestRoomService_ListByHotel_NotFound(t *testing.T) {
	ctx := context.Background()
	hid := uuid.New()
	rooms := &mocks.MockRoomRepository{}
	hotels := &mocks.MockHotelRepository{}
	svc := NewRoomService(rooms, hotels)
	hotels.On("GetByID", ctx, hid).Return(nil, apperrors.NewNotFoundError("Hotel"))

	_, _, err := svc.ListByHotel(ctx, hid, 1, 20)
	require.Error(t, err)
}

func TestRoomService_ListPublicForHotel_Inactive(t *testing.T) {
	ctx := context.Background()
	hid := uuid.New()
	rooms := &mocks.MockRoomRepository{}
	hotels := &mocks.MockHotelRepository{}
	svc := NewRoomService(rooms, hotels)
	hotels.On("GetByID", ctx, hid).Return(&entity.Hotel{
		BaseEntity: entity.BaseEntity{ID: hid},
		IsActive:   false,
	}, nil)

	_, _, err := svc.ListPublicForHotel(ctx, hid, 1, 20)
	require.Error(t, err)
	var app *apperrors.AppError
	require.ErrorAs(t, err, &app)
	require.Equal(t, 404, app.StatusCode)
}

func TestRoomService_AvailableForHotel_InvalidRange(t *testing.T) {
	ctx := context.Background()
	hid := uuid.New()
	rooms := &mocks.MockRoomRepository{}
	hotels := &mocks.MockHotelRepository{}
	svc := NewRoomService(rooms, hotels)
	in := time.Date(2030, 1, 10, 0, 0, 0, 0, time.UTC)
	out := time.Date(2030, 1, 9, 0, 0, 0, 0, time.UTC)

	hotels.On("GetByID", ctx, hid).Return(&entity.Hotel{BaseEntity: entity.BaseEntity{ID: hid}, IsActive: true}, nil)
	_, _, err := svc.AvailableForHotel(ctx, hid, in, out, 1, 20)
	require.Error(t, err)
	var app *apperrors.AppError
	require.ErrorAs(t, err, &app)
	require.Equal(t, 400, app.StatusCode)
}

func TestRoomService_AvailableForHotel_Success(t *testing.T) {
	ctx := context.Background()
	hid := uuid.New()
	rooms := &mocks.MockRoomRepository{}
	hotels := &mocks.MockHotelRepository{}
	svc := NewRoomService(rooms, hotels)
	in := time.Date(2030, 1, 10, 0, 0, 0, 0, time.UTC)
	out := in.Add(48 * time.Hour)

	hotels.On("GetByID", ctx, hid).Return(&entity.Hotel{BaseEntity: entity.BaseEntity{ID: hid}, IsActive: true}, nil)
	rooms.On("GetAvailableRooms", ctx, hid, in, out, 0, 20).
		Return([]*entity.Room{}, int64(0), nil)
	_, _, err := svc.AvailableForHotel(ctx, hid, in, out, 1, 20)
	require.NoError(t, err)
}

func TestRoomService_Delete(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	rooms := &mocks.MockRoomRepository{}
	svc := NewRoomService(rooms, &mocks.MockHotelRepository{})
	rooms.On("Delete", ctx, id).Return(nil)
	require.NoError(t, svc.Delete(ctx, id))
}

func TestRoomService_GetByID_Delegates(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	rooms := &mocks.MockRoomRepository{}
	svc := NewRoomService(rooms, &mocks.MockHotelRepository{})
	rooms.On("GetByID", ctx, id).Return(&entity.Room{BaseEntity: entity.BaseEntity{ID: id}}, nil)
	r, err := svc.GetByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, id, r.ID)
}
