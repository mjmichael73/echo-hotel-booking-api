// tests/mocks/hotel_repository_mock.go
package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/repository"
	"github.com/stretchr/testify/mock"
)

// MockHotelRepository is a mock implementation of HotelRepository
type MockHotelRepository struct {
	mock.Mock
}

func (m *MockHotelRepository) Create(ctx context.Context, hotel *entity.Hotel) error {
	args := m.Called(ctx, hotel)
	return args.Error(0)
}

func (m *MockHotelRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Hotel, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Hotel), args.Error(1)
}

func (m *MockHotelRepository) GetByIDWithRooms(ctx context.Context, id uuid.UUID) (*entity.Hotel, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Hotel), args.Error(1)
}

func (m *MockHotelRepository) Update(ctx context.Context, hotel *entity.Hotel) error {
	args := m.Called(ctx, hotel)
	return args.Error(0)
}

func (m *MockHotelRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockHotelRepository) List(ctx context.Context, offset, limit int) ([]*entity.Hotel, int64, error) {
	args := m.Called(ctx, offset, limit)
	return args.Get(0).([]*entity.Hotel), args.Get(1).(int64), args.Error(2)
}

func (m *MockHotelRepository) Search(ctx context.Context, filter repository.HotelFilter, offset, limit int) ([]*entity.Hotel, int64, error) {
	args := m.Called(ctx, filter, offset, limit)
	return args.Get(0).([]*entity.Hotel), args.Get(1).(int64), args.Error(2)
}

func (m *MockHotelRepository) GetCities(ctx context.Context) ([]string, error) {
	args := m.Called(ctx)
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockHotelRepository) GetCountries(ctx context.Context) ([]string, error) {
	args := m.Called(ctx)
	return args.Get(0).([]string), args.Error(1)
}
