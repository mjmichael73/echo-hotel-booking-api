// tests/mocks/room_repository_mock.go
package mocks

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/repository"
	"github.com/stretchr/testify/mock"
)

// MockRoomRepository is a mock implementation of RoomRepository
type MockRoomRepository struct {
	mock.Mock
}

func (m *MockRoomRepository) Create(ctx context.Context, room *entity.Room) error {
	args := m.Called(ctx, room)
	return args.Error(0)
}

func (m *MockRoomRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Room, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Room), args.Error(1)
}

func (m *MockRoomRepository) GetByIDWithHotel(ctx context.Context, id uuid.UUID) (*entity.Room, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Room), args.Error(1)
}

func (m *MockRoomRepository) Update(ctx context.Context, room *entity.Room) error {
	args := m.Called(ctx, room)
	return args.Error(0)
}

func (m *MockRoomRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRoomRepository) ListByHotelID(ctx context.Context, hotelID uuid.UUID, offset, limit int) ([]*entity.Room, int64, error) {
	args := m.Called(ctx, hotelID, offset, limit)
	return args.Get(0).([]*entity.Room), args.Get(1).(int64), args.Error(2)
}

func (m *MockRoomRepository) Search(ctx context.Context, filter repository.RoomFilter, offset, limit int) ([]*entity.Room, int64, error) {
	args := m.Called(ctx, filter, offset, limit)
	return args.Get(0).([]*entity.Room), args.Get(1).(int64), args.Error(2)
}

func (m *MockRoomRepository) CheckAvailability(ctx context.Context, roomID uuid.UUID, checkIn, checkOut time.Time) (bool, error) {
	args := m.Called(ctx, roomID, checkIn, checkOut)
	return args.Bool(0), args.Error(1)
}

func (m *MockRoomRepository) GetAvailableRooms(ctx context.Context, hotelID uuid.UUID, checkIn, checkOut time.Time, offset, limit int) ([]*entity.Room, int64, error) {
	args := m.Called(ctx, hotelID, checkIn, checkOut, offset, limit)
	return args.Get(0).([]*entity.Room), args.Get(1).(int64), args.Error(2)
}
