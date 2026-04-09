// tests/mocks/booking_repository_mock.go
package mocks

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/repository"
	"github.com/stretchr/testify/mock"
)

// MockBookingRepository is a mock implementation of BookingRepository
type MockBookingRepository struct {
	mock.Mock
}

func (m *MockBookingRepository) Create(ctx context.Context, booking *entity.Booking) error {
	args := m.Called(ctx, booking)
	return args.Error(0)
}

func (m *MockBookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Booking, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Booking), args.Error(1)
}

func (m *MockBookingRepository) GetByIDWithDetails(ctx context.Context, id uuid.UUID) (*entity.Booking, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Booking), args.Error(1)
}

func (m *MockBookingRepository) Update(ctx context.Context, booking *entity.Booking) error {
	args := m.Called(ctx, booking)
	return args.Error(0)
}

func (m *MockBookingRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockBookingRepository) List(ctx context.Context, offset, limit int) ([]*entity.Booking, int64, error) {
	args := m.Called(ctx, offset, limit)
	return args.Get(0).([]*entity.Booking), args.Get(1).(int64), args.Error(2)
}

func (m *MockBookingRepository) ListByUserID(ctx context.Context, userID uuid.UUID, offset, limit int) ([]*entity.Booking, int64, error) {
	args := m.Called(ctx, userID, offset, limit)
	return args.Get(0).([]*entity.Booking), args.Get(1).(int64), args.Error(2)
}

func (m *MockBookingRepository) ListByHotelID(ctx context.Context, hotelID uuid.UUID, offset, limit int) ([]*entity.Booking, int64, error) {
	args := m.Called(ctx, hotelID, offset, limit)
	return args.Get(0).([]*entity.Booking), args.Get(1).(int64), args.Error(2)
}

func (m *MockBookingRepository) Search(ctx context.Context, filter repository.BookingFilter, offset, limit int) ([]*entity.Booking, int64, error) {
	args := m.Called(ctx, filter, offset, limit)
	return args.Get(0).([]*entity.Booking), args.Get(1).(int64), args.Error(2)
}

func (m *MockBookingRepository) GetConflictingBookings(ctx context.Context, roomID uuid.UUID, checkIn, checkOut time.Time, excludeBookingID *uuid.UUID) ([]*entity.Booking, error) {
	args := m.Called(ctx, roomID, checkIn, checkOut, excludeBookingID)
	return args.Get(0).([]*entity.Booking), args.Error(1)
}
