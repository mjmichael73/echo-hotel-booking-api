// internal/application/room_service.go
package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/repository"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/pkg/errors"
)

// RoomService coordinates room operations
type RoomService struct {
	rooms  repository.RoomRepository
	hotels repository.HotelRepository
}

// NewRoomService constructs RoomService
func NewRoomService(rooms repository.RoomRepository, hotels repository.HotelRepository) *RoomService {
	return &RoomService{rooms: rooms, hotels: hotels}
}

// CreateForHotel validates hotel and creates a room
func (s *RoomService) CreateForHotel(ctx context.Context, hotelID uuid.UUID, req *dto.CreateRoomRequest) (*entity.Room, error) {
	if _, err := s.hotels.GetByID(ctx, hotelID); err != nil {
		return nil, err
	}
	roomType := entity.RoomType(req.RoomType)
	room, err := entity.NewRoom(hotelID, req.RoomNumber, roomType, req.Description, req.PricePerNight, req.Capacity)
	if err != nil {
		return nil, apperrors.NewBadRequestError(err.Error())
	}
	room.Amenities = req.Amenities
	room.Images = req.Images
	if err := s.rooms.Create(ctx, room); err != nil {
		return nil, err
	}
	return room, nil
}

// Update updates a room (admin)
func (s *RoomService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateRoomRequest) (*entity.Room, error) {
	room, err := s.rooms.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.RoomNumber != "" {
		room.RoomNumber = req.RoomNumber
	}
	if req.RoomType != "" {
		room.RoomType = entity.RoomType(req.RoomType)
	}
	if req.Description != "" {
		room.Description = req.Description
	}
	if req.PricePerNight != nil {
		if err := room.UpdatePrice(*req.PricePerNight); err != nil {
			return nil, apperrors.NewBadRequestError(err.Error())
		}
	}
	if req.Capacity != nil {
		if *req.Capacity <= 0 {
			return nil, apperrors.NewBadRequestError("capacity must be greater than 0")
		}
		room.Capacity = *req.Capacity
	}
	if req.Amenities != "" {
		room.Amenities = req.Amenities
	}
	if req.Images != "" {
		room.Images = req.Images
	}
	if req.IsAvailable != nil {
		room.SetAvailability(*req.IsAvailable)
	}
	if err := room.Validate(); err != nil {
		return nil, apperrors.NewBadRequestError(err.Error())
	}
	if err := s.rooms.Update(ctx, room); err != nil {
		return nil, err
	}
	return room, nil
}

// Delete removes a room
func (s *RoomService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.rooms.Delete(ctx, id)
}

// ListByHotel lists rooms for a hotel (admin)
func (s *RoomService) ListByHotel(ctx context.Context, hotelID uuid.UUID, page, pageSize int) ([]*entity.Room, int64, error) {
	if _, err := s.hotels.GetByID(ctx, hotelID); err != nil {
		return nil, 0, err
	}
	offset, limit := paginationValues(page, pageSize)
	return s.rooms.ListByHotelID(ctx, hotelID, offset, limit)
}

// GetByID returns a room
func (s *RoomService) GetByID(ctx context.Context, id uuid.UUID) (*entity.Room, error) {
	return s.rooms.GetByID(ctx, id)
}

// ListPublicForHotel returns rooms for an active hotel
func (s *RoomService) ListPublicForHotel(ctx context.Context, hotelID uuid.UUID, page, pageSize int) ([]*entity.Room, int64, error) {
	h, err := s.hotels.GetByID(ctx, hotelID)
	if err != nil {
		return nil, 0, err
	}
	if !h.IsActive {
		return nil, 0, apperrors.NewNotFoundError("Hotel")
	}
	offset, limit := paginationValues(page, pageSize)
	return s.rooms.ListByHotelID(ctx, hotelID, offset, limit)
}

// AvailableForHotel lists bookable rooms for date range
func (s *RoomService) AvailableForHotel(ctx context.Context, hotelID uuid.UUID, checkIn, checkOut time.Time, page, pageSize int) ([]*entity.Room, int64, error) {
	h, err := s.hotels.GetByID(ctx, hotelID)
	if err != nil {
		return nil, 0, err
	}
	if !h.IsActive {
		return nil, 0, apperrors.NewNotFoundError("Hotel")
	}
	if !checkOut.After(checkIn) {
		return nil, 0, apperrors.NewBadRequestError("check_out must be after check_in")
	}
	offset, limit := paginationValues(page, pageSize)
	return s.rooms.GetAvailableRooms(ctx, hotelID, checkIn, checkOut, offset, limit)
}
